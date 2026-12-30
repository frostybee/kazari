package kazari

import (
	"regexp"
	"strings"
	"testing"
)

var diffMarkedLine = regexp.MustCompile(`class="kz-line highlight (ins|del|mark)[^"]*"[^>]*><div class="kz-gutter"><div class="kz-ln" aria-hidden="true">(-?\d+)<`)

// markedNumbers lists the marked lines as type and displayed number.
func markedNumbers(html string) string {
	var marked []string
	for _, m := range diffMarkedLine.FindAllStringSubmatch(html, -1) {
		marked = append(marked, m[1]+" "+m[2])
	}
	return strings.Join(marked, ", ")
}

func TestDiffLang_StartLineNumber(t *testing.T) {
	const code = "  a\n+ b\n- c\n  d"
	tests := []struct {
		meta string
		want string
	}{
		{`diff lang="go" showLineNumbers`, "ins 2, del 3"},
		{`diff lang="go" showLineNumbers startLineNumber=2`, "ins 3, del 4"},
		{`diff lang="go" showLineNumbers startLineNumber=10`, "ins 11, del 12"},
		{`diff lang="go" showLineNumbers startLineNumber=0`, "ins 1, del 2"},
		{`diff lang="go" showLineNumbers startLineNumber=10 {13}`, "ins 11, del 12, mark 13"},
	}
	engine := newTestEngine(&mockHighlighter{
		lightTokens: makeMultiLineTokens(4),
		themeInfo:   ThemeInfo{FG: "#24292f", BG: "#ffffff"},
	})
	for _, tt := range tests {
		html, err := engine.RenderWithMeta(code, tt.meta)
		if err != nil {
			t.Fatalf("RenderWithMeta(%q) error: %v", tt.meta, err)
		}
		if got := markedNumbers(html); got != tt.want {
			t.Errorf("%s: marked lines = %q, want %q", tt.meta, got, tt.want)
		}
	}
}
