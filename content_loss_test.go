package kazari

import (
	"errors"
	"regexp"
	"strings"
	"testing"
)

// strictThemeHighlighter fails for themes it does not know, like Nuri does.
type strictThemeHighlighter struct{}

func (strictThemeHighlighter) knows(theme string) bool {
	return theme == "light-theme" || theme == "dark-theme" || theme == "other-theme"
}

func (s strictThemeHighlighter) Tokenize(code, lang, theme string) ([][]Token, error) {
	if !s.knows(theme) {
		return nil, errors.New("theme not found: " + theme)
	}
	var lines [][]Token
	for _, line := range strings.Split(strings.TrimSuffix(code, "\n"), "\n") {
		lines = append(lines, []Token{{Content: line, Color: map[string]string{
			"light-theme": "#111111", "dark-theme": "#eeeeee", "other-theme": "#0000ff",
		}[theme]}})
	}
	return lines, nil
}

func (s strictThemeHighlighter) GetThemeColors(theme string) (ThemeInfo, error) {
	if !s.knows(theme) {
		return ThemeInfo{}, errors.New("theme not found: " + theme)
	}
	return ThemeInfo{FG: "#24292f", BG: "#ffffff"}, nil
}

func (strictThemeHighlighter) GetLoadedLanguages() []string { return []string{"go"} }

func newStrictEngine(opts ...Option) *Engine {
	base := []Option{
		WithHighlighter(strictThemeHighlighter{}),
		WithThemes("light-theme", "dark-theme"),
		WithMinContrast(0),
		WithWarningHandler(func(string) {}),
	}
	return New(append(base, opts...)...)
}

func mustRenderMeta(t *testing.T, e *Engine, code, meta string) string {
	t.Helper()
	html, err := e.RenderWithMeta(code, meta)
	if err != nil {
		t.Fatalf("RenderWithMeta(%q) error: %v", meta, err)
	}
	return html
}

func TestUnknownThemeOverride_KeepsPageTheme(t *testing.T) {
	tests := []struct{ override, light, dark string }{
		{"nope", "--sl:#111111", "--sd:#eeeeee"},
		{"nope,other-theme", "--sl:#111111", "--sd:#eeeeee"},
		{"other-theme,nope", "--sl:#0000ff", "--sd:#eeeeee"},
	}
	for _, tt := range tests {
		html := mustRenderMeta(t, newStrictEngine(), "a := 1", `go theme="`+tt.override+`"`)
		if !strings.Contains(html, tt.light) || !strings.Contains(html, tt.dark) {
			t.Errorf("theme=%q: want %s and %s in:\n%s", tt.override, tt.light, tt.dark, html)
		}
	}
}

func TestUnknownPageTheme_StillFails(t *testing.T) {
	e := newStrictEngine(WithThemes("nope", "dark-theme"))
	if _, err := e.RenderWithMeta("a := 1", "go"); err == nil {
		t.Fatal("an unknown page theme must still return an error")
	}
}

func TestCRLF_RendersLikeLF(t *testing.T) {
	const lf = "// main.go\na := 1\nb := 2\n---output---\nok"
	for _, meta := range []string{"go withOutput", "ansi", "", `diff lang="go"`} {
		e := newStrictEngine(WithOutputPanel(true))
		want := mustRenderMeta(t, e, lf, meta)
		got := mustRenderMeta(t, e, strings.ReplaceAll(lf, "\n", "\r\n"), meta)
		if got != want {
			t.Errorf("meta %q: CRLF output differs from LF output\ngot:  %q\nwant: %q", meta, got, want)
		}
	}
}

func TestCollapseRange_TrailingNewlineClosesDetails(t *testing.T) {
	const code = "a\nb\nc\nd"
	const separator = "\n\n---output---\nok"
	tests := []struct{ name, code, meta string }{
		{"one newline", code + "\n", "go collapse={2-10}"},
		{"two newlines", code + "\n\n", "go collapse={2-10}"},
		{"blank line before output", code + separator, "go withOutput collapse={2-10}"},
		{"diff ending with an added blank line", "+ a\n+ b\n+", `diff lang="go" collapse={2-10}`},
		{"no language", code + "\n", "text collapse={2-10}"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			html := mustRenderMeta(t, newStrictEngine(WithOutputPanel(true)), tt.code, tt.meta)
			opened, closed := strings.Count(html, "<details"), strings.Count(html, "</details>")
			if opened != 1 || closed != opened {
				t.Errorf("opened %d and closed %d details elements:\n%s", opened, closed, html)
			}
		})
	}
}

func TestAutoCollapse_IgnoresTrailingNewline(t *testing.T) {
	e := newStrictEngine(WithCollapsible(CollapsibleConfig{LineThreshold: 10, PreviewLines: 4, DefaultCollapsed: true}))
	html := mustRenderMeta(t, e, strings.Repeat("a\n", 10), "go")
	if strings.Contains(html, "kz-hidden") {
		t.Error("10 lines and a final newline must not pass a threshold of 10")
	}
}

func TestHiddenLines_KeepLineFeatures(t *testing.T) {
	code := strings.Repeat("a\n", 6) + "    see @[docs](https://example.com) for TODO"
	collapsible := WithCollapsible(CollapsibleConfig{LineThreshold: 3, PreviewLines: 2, DefaultCollapsed: true})
	meta := `go wrap showLineNumbers collapse "TODO" {"Note": 7}`
	html := mustRenderMeta(t, newStrictEngine(collapsible, WithLinks(true)), code, meta)

	hidden := regexp.MustCompile(`<div class="kz-line kz-hidden[^"]*tm-label"[^>]*>.*TODO.*`).FindString(html)
	if hidden == "" {
		t.Fatalf("no hidden labeled line in:\n%s", html)
	}
	for _, want := range []string{
		`href="https://example.com"`, `<mark>TODO</mark>`, `data-label="Note"`, `--kz-indent:4ch`, `<span class="indent">    </span>`,
	} {
		if !strings.Contains(hidden, want) {
			t.Errorf("hidden line lacks %s:\n%s", want, hidden)
		}
	}
}
