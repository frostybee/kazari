package kazari

import (
	"regexp"
	"strings"
	"testing"
	"time"
)

// styledHighlighter returns one token per line and lets a test pick the font
// style of each theme. It records the last language it was asked for.
type styledHighlighter struct {
	strictThemeHighlighter
	light, dark int
	lang        *string
}

func (h styledHighlighter) Tokenize(code, lang, theme string) ([][]Token, error) {
	if h.lang != nil {
		*h.lang = lang
	}
	lines, err := h.strictThemeHighlighter.Tokenize(code, lang, theme)
	style := h.light
	if theme == "dark-theme" {
		style = h.dark
	}
	for _, line := range lines {
		line[0].FontStyle = style
	}
	return lines, err
}

func numberedLines(n int) string {
	return strings.TrimSuffix(strings.Repeat("line\n", n), "\n")
}

var markedLine = regexp.MustCompile(`<div class="kz-line highlight mark[^"]*"[^>]*>.*?(?:<div class="kz-code"[^>]*>)(.*?)</div>`)

func markedText(html string) string {
	var out []string
	for _, m := range markedLine.FindAllStringSubmatch(html, -1) {
		out = append(out, tagRe.ReplaceAllString(m[1], ""))
	}
	return strings.Join(out, ",")
}

func TestFileNameComment_KeepsLineNumbersOfTheSource(t *testing.T) {
	tests := []struct{ name, code, meta, want string }{
		{"comment", "// main.go\nb\nc\nd", "go {3}", "c"},
		{"comment and blank line", "// main.go\n\nc\nd", "go {3}", "c"},
		{"line before the comment", "a\n// main.go\nc\nd", "go {1,4}", "a,d"},
		{"range over the comment", "a\n// main.go\nc\nd", "go {1-3}", "a,c"},
		{"only the comment", "// main.go\nb\nc", "go {1}", ""},
		{"empty frontmatter", "---\n# a.md\n---\n\ne\nf", "md {5}", "e"},
		{"explicit title", `// main.go` + "\nb\nc", `go title="x" {2}`, "b"},
		{"chosen numbering", "// main.go\nb\nc\nd", "go startLineNumber=10 {11}", "c"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			html := mustRenderMeta(t, newStrictEngine(), tt.code, tt.meta)
			if got := markedText(html); got != tt.want {
				t.Errorf("marked %q, want %q in:\n%s", got, tt.want, html)
			}
		})
	}
}

func TestFileNameComment_KeepsCollapseRangeOfTheSource(t *testing.T) {
	html := mustRenderMeta(t, newStrictEngine(), "// main.go\nb\nc\nd\ne", "go collapse={3-4}")
	summary := strings.Index(html, "2 collapsed lines")
	b, c := strings.Index(html, ">b<"), strings.Index(html, ">c<")
	if summary < 0 || !(b < summary && summary < c) {
		t.Errorf("the section must start at c:\n%s", html)
	}
}

func TestCollapse_NothingToHide(t *testing.T) {
	collapse := WithCollapsible(CollapsibleConfig{LineThreshold: 4, PreviewLines: 8})
	tests := []struct {
		lines int
		meta  string
		want  bool
	}{
		{6, "go", false},
		{3, "go collapse", false},
		{9, "go {9}", false},
		{10, "go collapse={9-10}", false},
		{20, "go", true},
	}
	for _, tt := range tests {
		html := mustRenderMeta(t, newStrictEngine(collapse), numberedLines(tt.lines), tt.meta)
		if got := strings.Contains(html, "kz-collapse-btn"); got != tt.want {
			t.Errorf("%d lines, meta %q: button = %v, want %v", tt.lines, tt.meta, got, tt.want)
		}
	}
}

func TestCollapse_CountsOnlyExistingHighlightedLines(t *testing.T) {
	collapse := WithCollapsible(CollapsibleConfig{LineThreshold: 10, PreviewLines: 4})
	for _, meta := range []string{"go {15-200}", "go focus={15-200}", "go {24-200} startLineNumber=10"} {
		html := mustRenderMeta(t, newStrictEngine(collapse), numberedLines(20), meta)
		if !strings.Contains(html, "(6 highlighted)") {
			t.Errorf("meta %q: want 6 highlighted lines in:\n%s", meta, html)
		}
	}
}

func TestHugeRange_IsFast(t *testing.T) {
	start := time.Now()
	html := mustRenderMeta(t, newStrictEngine(), "a\nb\nc", "go {2-20000000} focus={2-20000000}")
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("rendering three lines took %v", elapsed)
	}
	if got := markedText(html); got != "b,c" {
		t.Errorf("marked %q, want b,c", got)
	}
}

func TestDiffWithLang_ChangedLinesExtendPreview(t *testing.T) {
	code := strings.Repeat(" same\n", 5) + "+added\n" + strings.Repeat(" same\n", 13) + "+late"
	e := newStrictEngine(WithCollapsible(CollapsibleConfig{LineThreshold: 10, PreviewLines: 4}))
	html := mustRenderMeta(t, e, code, `diff lang="go"`)
	if !strings.Contains(html, "(1 highlighted)") {
		t.Errorf("the late added line must be counted:\n%s", html)
	}
	if regexp.MustCompile(`class="[^"]*kz-hidden[^"]*"[^>]*>(?:<div class="kz-code">)?[^/]*added<`).MatchString(html) {
		t.Errorf("the added line near the preview must be visible:\n%s", html)
	}
}

func TestLanguageNames_IgnoreCase(t *testing.T) {
	var lang string
	e := newStrictEngine(
		WithHighlighter(styledHighlighter{lang: &lang}),
		WithLanguageAliases(map[string]string{"MyGo": "go"}),
	)
	for _, meta := range []string{"mygo", "MyGo", `diff lang="Go"`, `diff lang="mygo"`} {
		lang = ""
		mustRenderMeta(t, e, "a := 1", meta)
		if lang != "go" {
			t.Errorf("meta %q: highlighted as %q, want go", meta, lang)
		}
	}
	lang = ""
	if _, err := e.Render("+a", Options{Lang: "diff", DiffLang: "MyGo"}); err != nil || lang != "go" {
		t.Errorf("DiffLang: highlighted as %q (error %v), want go", lang, err)
	}
}

func TestLinks_InAnsiBlocks(t *testing.T) {
	e := newStrictEngine(WithLinks(true))
	code := "\x1b[31mred\x1b[0m see @[docs](https://example.com) \x1b[1mnow\x1b[0m"
	html := mustRenderMeta(t, e, code, "ansi")
	m := regexp.MustCompile(`<a class="kz-link"[^>]*>([^<]*)`).FindAllStringSubmatch(html, -1)
	if len(m) != 1 || m[0][1] != "docs" {
		t.Errorf("want one link on docs, got %q in:\n%s", m, html)
	}
}

func TestDarkTheme_KeepsItsFontStyle(t *testing.T) {
	tests := []struct {
		name        string
		light, dark int
		want        []string
		reject      []string
	}{
		{"dark only", 0, FontStyleItalic | FontStyleBold, []string{"--sdfs:italic", "--sdfw:bold"}, []string{"--sfs:", "--sfw:"}},
		{"light only", FontStyleItalic | FontStyleUnderline, 0, []string{"--sfs:italic", "--sdfs:normal", "--std:underline", "--sdtd:none"}, nil},
		{"same", FontStyleItalic, FontStyleItalic, []string{"--sfs:italic"}, []string{"--sdfs:"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newStrictEngine(WithHighlighter(styledHighlighter{light: tt.light, dark: tt.dark}))
			html := mustRenderMeta(t, e, "a", "go")
			for _, s := range tt.want {
				if !strings.Contains(html, s) {
					t.Errorf("missing %s in:\n%s", s, html)
				}
			}
			for _, s := range tt.reject {
				if strings.Contains(html, s) {
					t.Errorf("unexpected %s in:\n%s", s, html)
				}
			}
			if !regexp.MustCompile(`font-style: ?var\(--sdfs, ?var\(--sfs, ?inherit\)\)`).MatchString(e.CSS()) {
				t.Error("the dark rule must read --sdfs")
			}
		})
	}
}

func TestCollapsedLinesText_CustomWording(t *testing.T) {
	e := newStrictEngine(WithUIStrings(map[string]string{"collapse.summary.plural": "<more> 100%"}))
	html := mustRenderMeta(t, e, numberedLines(5), "go collapse={2-4}")
	if !strings.Contains(html, `<span class="text">&lt;more&gt; 100%</span>`) {
		t.Errorf("custom text must appear as written:\n%s", html)
	}
}

func TestParseConfig_EmptyYAML(t *testing.T) {
	for _, src := range []string{"", "\n", "# nothing set yet\n"} {
		if _, err := ParseConfig([]byte(src), "yaml"); err != nil {
			t.Errorf("ParseConfig(%q) error: %v", src, err)
		}
	}
}

func TestThemesConfig_OmittedKeyKeepsTheme(t *testing.T) {
	tests := []struct{ format, src, light, dark string }{
		{"yaml", "themes:\n  light: nord\n", "nord", "github-dark"},
		{"yaml", "themes:\n  dark: nord\n", "github-light", "nord"},
		{"yaml", "themes:\n  light: nord\n  dark: \"\"\n", "nord", ""},
		{"json", `{"themes":{"light":"nord"}}`, "nord", "github-dark"},
		{"json", `{"themes":{"light":"nord","dark":""}}`, "nord", ""},
	}
	for _, tt := range tests {
		fc, err := ParseConfig([]byte(tt.src), tt.format)
		if err != nil {
			t.Fatalf("ParseConfig(%q) error: %v", tt.src, err)
		}
		opts, err := FileConfigToOptions(fc)
		if err != nil {
			t.Fatal(err)
		}
		e := New(opts...)
		if e.cfg.LightTheme != tt.light || e.cfg.DarkTheme != tt.dark {
			t.Errorf("%q: themes %q and %q, want %q and %q", tt.src, e.cfg.LightTheme, e.cfg.DarkTheme, tt.light, tt.dark)
		}
	}
}

func TestSingleTheme_LooksTheSameInDarkMode(t *testing.T) {
	for _, dm := range []DarkMode{SelectorMode(".dark"), MediaQueryMode(), BothMode(".dark")} {
		e := newStrictEngine(WithThemes("light-theme", ""), WithDarkMode(dm), WithCollapsible(CollapsibleConfig{}))
		for _, rule := range regexp.MustCompile(`(?:\.dark|prefers-color-scheme: ?dark\) ?\{)[^{}]*\{([^}]*)\}`).FindAllStringSubmatch(e.CSS(), -1) {
			if strings.TrimSpace(rule[1]) != "" {
				t.Errorf("%T: dark mode must not change a single theme: %s", dm, rule[0])
			}
		}
	}
	e := newStrictEngine(WithThemes("light-theme", ""), WithThemedStyleOverrides(map[string]StyleValue{
		"--kz-radius": {Light: "1px", Dark: "2px"},
	}))
	if !strings.Contains(strings.ReplaceAll(e.CSS(), " ", ""), "--kz-radius:2px") {
		t.Error("dark style overrides set by the site must stay")
	}
}

func TestCopy_BlockWithOnlyComments(t *testing.T) {
	tests := []struct{ code, want string }{
		{"# id\n# whoami", "# id\x7f# whoami"},
		{"# id\n\n  \n# whoami", "# id\x7f\x7f  \x7f# whoami"},
		{"# note\nls", "ls"},
	}
	for _, tt := range tests {
		html := mustRenderMeta(t, newStrictEngine(), tt.code, "bash")
		if !strings.Contains(html, `data-code="`+tt.want+`"`) {
			t.Errorf("copying %q must give %q:\n%s", tt.code, tt.want, html)
		}
	}
}

func TestWrapButton_KnowsIndentOptions(t *testing.T) {
	button := regexp.MustCompile(`<button class="kz-wrap-btn"[^>]*>`)
	tests := []struct {
		meta         string
		want, reject string
	}{
		{"go", "", "data-kz-"},
		{"go hangingIndent=3", ` data-kz-hanging="3"`, "data-kz-preserve"},
		{"go preserveIndent=false", ` data-kz-preserve="false"`, "data-kz-hanging"},
		{"go wrap hangingIndent=3", "", "data-kz-"},
	}
	for _, tt := range tests {
		got := button.FindString(mustRenderMeta(t, newStrictEngine(), "    a", tt.meta))
		if !strings.Contains(got, tt.want) || strings.Contains(got, tt.reject) {
			t.Errorf("meta %q: %s", tt.meta, got)
		}
	}
	if !strings.Contains(newStrictEngine().JS(), "--kz-indent") {
		t.Error("the wrap button must indent wrapped lines")
	}
}

// wordHighlighter splits fmt.Println(x) the way real grammars do.
type wordHighlighter struct{ strictThemeHighlighter }

func (h wordHighlighter) Tokenize(code, lang, theme string) ([][]Token, error) {
	var line []Token
	for i, word := range regexp.MustCompile(`\w+|\W`).FindAllString(code, -1) {
		line = append(line, Token{Content: word, Color: []string{"#111111", "#222222"}[i%2]})
	}
	return [][]Token{line}, nil
}

func TestLinksAndMarkers_AcrossTokens(t *testing.T) {
	tests := []struct {
		name, code, meta string
		icons            int
		marks            string // text and classes of each piece
	}{
		{"link from mid word to mid word", "fm@[t.Prin](https://a.b)tln(x)", "go", 1, ""},
		{"marker from mid word to mid word", "fmt.Println(x)", `go "t.Prin"`, 0, "t[open-end] .[open-start open-end] Prin[open-start]"},
		{"marker inside one word", "fmt.Println(x)", `go "rint"`, 0, "rint[]"},
		{"marker inside a link", "@[fmt.Println](https://a.b)(x)", `go "t.Prin"`, 1, "t[open-end] .[open-start open-end] Prin[open-start]"},
		{"link inside a marker", "fmt.P@[rint](https://a.b)ln(x)", `go "Println"`, 1, "P[open-end] rint[open-start open-end] ln[open-start]"},
		{"empty matches", "fmt.Println(x)", `go /x*/`, 0, "x[]"},
		{"empty group", "fmt.Println(x)", `go /P(z*)/`, 0, ""},
	}
	piece := regexp.MustCompile(`<mark(?: class="([^"]*)")?>(.*?)</mark>`)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newStrictEngine(WithHighlighter(wordHighlighter{}), WithLinks(true))
			html := mustRenderMeta(t, e, tt.code, tt.meta)
			if n := strings.Count(html, `class="kz-link-icon"`); n != tt.icons {
				t.Errorf("%d link icons, want %d", n, tt.icons)
			}
			var marks []string
			for _, m := range piece.FindAllStringSubmatch(html, -1) {
				marks = append(marks, tagRe.ReplaceAllString(m[2], "")+"["+m[1]+"]")
			}
			if got := strings.Join(marks, " "); got != tt.marks {
				t.Errorf("marks %q, want %q", got, tt.marks)
			}
		})
	}
}
