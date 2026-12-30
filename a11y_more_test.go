package kazari

import (
	"regexp"
	"strings"
	"testing"
)

func renderedBlock(t *testing.T, e *Engine, code, meta string) string {
	t.Helper()
	html, err := e.RenderWithMeta(code, meta)
	if err != nil {
		t.Fatal(err)
	}
	return html
}

// lettersHighlighter tokenizes the lines "a", "b", "c" and so on.
func lettersHighlighter(lines int) *mockHighlighter {
	tokens := make([][]Token, lines)
	for i := range tokens {
		tokens[i] = []Token{{Content: string(rune('a' + i)), Color: "#24292e"}}
	}
	return &mockHighlighter{lightTokens: tokens, themeInfo: ThemeInfo{FG: "#24292e", BG: "#ffffff"}}
}

func TestMarkedLines_NameTheStartOfEachRun(t *testing.T) {
	mock := lettersHighlighter(6)
	word := regexp.MustCompile(`data-kz-mark="([^"]*)"`)
	line := regexp.MustCompile(`<div class="kz-line[^"]*"[^>]*>`)
	code := "a\nb\nc\nd\ne\nf"
	for _, tc := range []struct {
		locale, meta string
		want         []string // one entry per line
	}{
		{"en", "go {1-2,4}", []string{"Highlighted", "", "", "Highlighted", "", ""}},
		{"en", "go ins={1-2} del={3-4}", []string{"Added", "", "Removed", "", "", ""}},
		{"en", `go ins={1-2} ins={"New":3-4}`, []string{"Added", "", "Added", "", "", ""}},
		{"en", "go startLineNumber=5 {5-6}", []string{"Highlighted", "", "", "", "", ""}},
		{"en", "go", []string{"", "", "", "", "", ""}},
		{"fr-FR", "go {1} ins={3} del={5}", []string{"En surbrillance", "", "Ajouté", "", "Supprimé", ""}},
		{"ja-JP", "go {1} ins={3} del={5}", []string{"ハイライト", "", "追加", "", "削除", ""}},
	} {
		html := renderedBlock(t, newTestEngine(mock, WithLocale(tc.locale)), code, tc.meta)
		var got []string
		for _, tag := range line.FindAllString(html, -1) {
			w := ""
			if m := word.FindStringSubmatch(tag); m != nil {
				w = m[1]
			}
			got = append(got, w)
		}
		if strings.Join(got, "|") != strings.Join(tc.want, "|") {
			t.Errorf("%s %s: %q, want %q", tc.locale, tc.meta, got, tc.want)
		}
	}
}

var numberedLine = regexp.MustCompile(`<div class="(kz-line[^"]*)"([^>]*)><div class="kz-gutter"><div class="kz-ln" aria-hidden="true">(-?\d+)<`)

// Lines 4 to 10 are one run. Its word is spoken again after a collapsed range,
// also when the range hides the first lines of the run.
func TestMarkedLines_NameTheRunAgainAfterACollapsedRange(t *testing.T) {
	e := newTestEngine(lettersHighlighter(12))
	code := strings.Repeat("x\n", 11) + "x"
	for _, style := range []string{"github", "collapsible-start", "collapsible-end", "collapsible-auto"} {
		for meta, want := range map[string]string{
			"ins={4-10} collapse={3-6}":                       "4 7",
			"ins={4-10} collapse={6-7}":                       "4 6 8",
			"ins={4-10} collapse={8-10}":                      "4 8",
			"startLineNumber=21 ins={24-30} collapse={23-26}": "24 27",
			"ins={4-10}": "4",
		} {
			meta = "go showLineNumbers " + meta + ` collapseStyle="` + style + `"`
			var words []string
			for _, m := range numberedLine.FindAllStringSubmatch(renderedBlock(t, e, code, meta), -1) {
				if strings.Contains(m[2], `data-kz-mark="Added"`) {
					words = append(words, m[3])
				}
			}
			if got := strings.Join(words, " "); got != want {
				t.Errorf("%s: word on lines %q, want %q", meta, got, want)
			}
		}
	}
}

// In a "Show more" preview, a marked line that follows a hidden line must have
// the word, whatever part of the run the preview shows.
func TestMarkedLines_NameTheRunInACollapsedPreview(t *testing.T) {
	e := newTestEngine(lettersHighlighter(24), WithCollapsible(CollapsibleConfig{LineThreshold: 10, PreviewLines: 5, DefaultCollapsed: true}))
	code := strings.Repeat("x\n", 23) + "x"
	for meta, want := range map[string]int{ // visible marked lines
		"ins={8-9}":                      2,
		"ins={7} ins={9-10}":             3,
		"ins={4-20}":                     8,
		"startLineNumber=21 ins={27-40}": 5,
	} {
		visible, spoken := 0, false // spoken: a visible line has said the word of this run
		for _, m := range numberedLine.FindAllStringSubmatch(renderedBlock(t, e, code, "go showLineNumbers "+meta), -1) {
			if strings.Contains(m[1], "kz-hidden") || !strings.Contains(m[1], " ins") {
				spoken = false
				continue
			}
			visible++
			spoken = spoken || strings.Contains(m[2], "data-kz-mark")
			if !spoken {
				t.Errorf("%s: line %s follows a hidden line without the word", meta, m[3])
			}
		}
		if visible != want {
			t.Errorf("%s: %d visible marked lines, want %d", meta, visible, want)
		}
	}
}

func TestMarkedLines_StayOutOfTheCopiedCode(t *testing.T) {
	mock := lettersHighlighter(2)
	html := renderedBlock(t, newTestEngine(mock, WithCopyButton(true)), "a\nb", "go ins={1}")
	if m := copyPayload.FindStringSubmatch(html); m == nil || strings.Contains(m[1], "Added") {
		t.Errorf("copied code = %q", m)
	}
	if text := tagRe.ReplaceAllString(html, ""); strings.Contains(text, "Added") {
		t.Errorf("the word must not be text of the page: %q", text)
	}
}

func TestANSI_ReadableByDefaultAndRawWithoutMinContrast(t *testing.T) {
	mock := &mockHighlighter{themeInfo: ThemeInfo{FG: "#24292e", BG: "#ffffff"}}
	const code = "\x1b[37mwhite\x1b[0m \x1b[38;2;250;250;250mtrue\x1b[0m \x1b[41;31msame\x1b[0m"

	html := renderedBlock(t, newTestEngine(mock, WithMinContrast(5.5)), code, "ansi")
	if strings.Contains(html, "--sl:var(--kz-ansi-white,#d3d7cf)") || !strings.Contains(html, "--sl:var(--kz-ansi-white,#") {
		t.Errorf("white on white must be corrected and keep its variable: %s", html)
	}
	if strings.Contains(html, "--sl:var(--kz-ansi-red,#cc0000)") {
		t.Errorf("red on red must be corrected: %s", html)
	}

	raw := renderedBlock(t, newTestEngine(mock, WithMinContrast(0)), code, "ansi")
	for _, want := range []string{"--sl:var(--kz-ansi-white,#d3d7cf)", "--sl:#fafafa", "--sl:var(--kz-ansi-red,#cc0000)"} {
		if !strings.Contains(raw, want) {
			t.Errorf("minContrast 0 must keep %s: %s", want, raw)
		}
	}
}

func TestCSS_AccessibilityRules(t *testing.T) {
	css := New(WithMinify(false), WithCollapsible(CollapsibleConfig{})).CSS()
	for name, want := range map[string]string{
		"high contrast":      "@media (forced-colors: active)",
		"added words":        "text-decoration: underline;",
		"removed words":      "text-decoration: line-through;",
		"sign in the label":  `content: var(--kz-ins-indicator) " " attr(data-label);`,
		"focus dimming":      "--kz-focus-dimmed-opacity: 0.7;",
		"hover":              ".kazari-block:hover code.has-focus",
		"keyboard":           ".kazari-block:has(:focus-visible) code.has-focus",
		"copied background":  "--kz-copy-success-bg: #15803d;",
		"copied border":      "--kz-copy-success-border: #15803d;",
		"word before a line": "content: attr(data-kz-mark);",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("%s: no %q in the CSS", name, want)
		}
	}
	if regexp.MustCompile(`\.kz-output-toggle \{[^}]*opacity`).MatchString(css) {
		t.Error("the Output label must not be faded")
	}
}

func TestJS_ShowLessBringsTheBlockBack(t *testing.T) {
	js := New(WithMinify(false), WithCollapsible(CollapsibleConfig{})).JS()
	if !strings.Contains(js, "scrollPaddingTop") || !strings.Contains(js, "scrollIntoView({ behavior: 'instant' })") {
		t.Error("closing a block must scroll to its top without an animation")
	}
}
