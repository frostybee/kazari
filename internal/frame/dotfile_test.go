package frame

import "testing"

func TestIsFilePath_LeadingDot(t *testing.T) {
	files := []string{
		".gitignore", ".env.local", ".github/workflows/ci.yml", "./src/main.go", "../Makefile",
		"./scripts/run", "../../.npmrc", ".config/fish",
	}
	for _, s := range files {
		if !isFilePath(s) {
			t.Errorf("isFilePath(%q) = false, want true", s)
		}
	}
	for _, s := range []string{".", "..", "...", "....", "./...", "../..", "./", ".5", "...rest"} {
		if isFilePath(s) {
			t.Errorf("isFilePath(%q) = true, want false", s)
		}
	}
}

func TestExtractFileName_KeepsElidedCodeComment(t *testing.T) {
	for _, code := range []string{"// ...\nfoo()", "# ...\nfoo()", "/* ... */\nfoo()"} {
		if title, got := ExtractFileName(code, "go"); title != "" || got != code {
			t.Errorf("ExtractFileName(%q) = %q, %q", code, title, got)
		}
	}
}
