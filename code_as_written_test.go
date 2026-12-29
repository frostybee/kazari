package kazari

import (
	"html"
	"regexp"
	"strings"
	"testing"
)

var copyPayload = regexp.MustCompile(`data-code="([^"]*)"`)

func copiedText(t *testing.T, rendered string) string {
	t.Helper()
	m := copyPayload.FindStringSubmatch(rendered)
	if m == nil {
		t.Fatalf("no copy button in:\n%s", rendered)
	}
	return strings.ReplaceAll(html.UnescapeString(m[1]), "\x7f", "\n")
}

func TestMarkdownHeading_IsNotAFileName(t *testing.T) {
	tests := []struct {
		name, code, meta string
		title            string
	}{
		{"markdown", "# README.md\n\ntext", "markdown", ""},
		{"md", "# README.md\n\ntext", "md", ""},
		{"mdx", "# README.md\n\ntext", "MDX", ""},
		{"diff of markdown", " # README.md\n+text", `diff lang="md"`, ""},
		{"HTML comment", "<!-- README.md -->\ntext", "markdown", "README.md"},
		{"frontmatter comment", "---\n# README.md\ntitle: a\n---\ntext", "markdown", "README.md"},
		{"heading after frontmatter", "---\n---\n# README.md\ntext", "markdown", ""},
		{"other language", "# config.yaml\na: 1", "yaml", "config.yaml"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var info BlockInfo
			e := newStrictEngine(WithPostRender(func(h string, i BlockInfo) string { info = i; return h }))
			mustRenderMeta(t, e, tt.code, tt.meta)
			if info.Title != tt.title {
				t.Errorf("title = %q, want %q", info.Title, tt.title)
			}
			if kept := strings.Contains(info.RawCode, ".md"); tt.title == "" && !kept {
				t.Errorf("the heading is missing from the code %q", info.RawCode)
			}
		})
	}
}

func TestDiffWithLang_CopiesTheNewCode(t *testing.T) {
	patch := "diff --git a/m.go b/m.go\nindex 1a2b3c4..5d6e7f8 100644\n--- a/m.go\n+++ b/m.go\n@@ -1,2 +1,2 @@ func main() {\n a := 1\n-b := 2\n+b := 3\n\\ No newline at end of file"
	tests := []struct{ name, code, meta, want string }{
		{"changed line", " a := 1\n-b := 2\n+b := 3", `diff lang="go"`, "a := 1\nb := 3"},
		{"blank lines stay", " a\n\n-b\n+\n c", `diff lang="go"`, "a\n\n\nc"},
		{"only removed lines", "-a\n-b", `diff lang="go"`, "a\nb"},
		{"patch headers", patch, `diff lang="go"`, "a := 1\nb := 3"},
		{"removed SQL comment", " a;\n--- old\n+b;", `diff lang="sql"`, "a;\nb;"},
		{"terminal frame", " # note\n-ls\n+ls -a", `diff lang="bash" frame=terminal`, "ls -a"},
		{"plain diff", " a\n-b\n+c", "diff", " a\n-b\n+c"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var info BlockInfo
			e := newStrictEngine(WithPostRender(func(h string, i BlockInfo) string { info = i; return h }))
			if got := copiedText(t, mustRenderMeta(t, e, tt.code, tt.meta)); got != tt.want {
				t.Errorf("copied %q, want %q", got, tt.want)
			}
			if info.RawCode != tt.want {
				t.Errorf("RawCode = %q, want %q", info.RawCode, tt.want)
			}
		})
	}
}

func TestShellBlockWithFileNameComment_GetsEditorFrame(t *testing.T) {
	const code = "# deploy.sh\n# build first\nmake build"
	terminalDefault := WithLanguageDefaults(map[string]BlockDefaults{"bash": {Frame: FrameTerminal}})
	tests := []struct {
		name, code, meta string
		opts             []Option
		terminal         bool
		copied           string
	}{
		{"bash", code, "bash", nil, false, "# build first\nmake build"},
		{"powershell", code, "powershell", nil, false, "# build first\nmake build"},
		{"no comment", "make build", "bash", nil, true, "make build"},
		{"frame option", code, "bash frame=terminal", nil, true, "make build"},
		{"language default", code, "bash", []Option{terminalDefault}, true, "make build"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := mustRenderMeta(t, newStrictEngine(tt.opts...), tt.code, tt.meta)
			if got := strings.Contains(h, "is-terminal"); got != tt.terminal {
				t.Errorf("terminal frame = %v, want %v", got, tt.terminal)
			}
			if got := copiedText(t, h); got != tt.copied {
				t.Errorf("copied %q, want %q", got, tt.copied)
			}
		})
	}
}
