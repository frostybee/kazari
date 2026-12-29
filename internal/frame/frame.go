package frame

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/frostybee/kazari/internal/config"
)

var terminalLanguages = map[string]bool{
	"ansi": true, "bash": true, "bat": true, "batch": true, "cmd": true,
	"console": true, "fish": true, "nu": true, "nushell": true,
	"powershell": true, "ps": true, "ps1": true, "psd1": true, "psm1": true,
	"sh": true, "shell": true, "shellscript": true, "shellsession": true, "zsh": true,
}

// markdownLanguages are the languages in which a line that starts with # is a
// heading, except in frontmatter.
var markdownLanguages = map[string]bool{"markdown": true, "md": true, "mdx": true}

var knownExtensions = map[string]bool{
	".go": true, ".js": true, ".ts": true, ".jsx": true, ".tsx": true,
	".py": true, ".rb": true, ".rs": true, ".c": true, ".h": true,
	".cpp": true, ".hpp": true, ".java": true, ".kt": true, ".swift": true,
	".cs": true, ".fs": true, ".php": true, ".lua": true, ".zig": true,
	".css": true, ".scss": true, ".sass": true, ".less": true,
	".html": true, ".htm": true, ".xml": true, ".svg": true,
	".json": true, ".jsonc": true, ".yaml": true, ".yml": true, ".toml": true,
	".md": true, ".mdx": true, ".txt": true, ".csv": true,
	".sh": true, ".bash": true, ".zsh": true, ".fish": true, ".ps1": true, ".bat": true, ".cmd": true,
	".sql": true, ".graphql": true, ".gql": true, ".proto": true,
	".Dockerfile": true, ".dockerfile": true,
	".env": true, ".ini": true, ".conf": true, ".cfg": true,
	".vue": true, ".svelte": true, ".astro": true,
	".wasm": true, ".tf": true, ".hcl": true, ".nix": true,
	".r": true, ".R": true, ".jl": true, ".ex": true, ".exs": true,
	".dart": true, ".groovy": true, ".scala": true, ".clj": true,
	".ml": true, ".mli": true, ".hs": true, ".elm": true,
	".makefile": true, ".mk": true,
}

// dotPath matches dotfiles (.gitignore) and relative paths (./cmd/run). It
// leaves out comments that only stand for omitted code, such as "...".
var dotPath = regexp.MustCompile(`^(\.[A-Za-z_]|(\.\.?[/\\])+\.?[^./\\])`)

func isTerminalLanguage(lang string) bool {
	return terminalLanguages[strings.ToLower(lang)]
}

// DetectFrameType determines the frame type for a code block.
func DetectFrameType(code, lang string, frameDefault int) int {
	if frameDefault != config.FrameAuto {
		return frameDefault
	}
	if !isTerminalLanguage(lang) {
		return config.FrameCode
	}
	if hasFileIndicator(code) {
		return config.FrameCode
	}
	return config.FrameTerminal
}

// ExtractFileName scans the first 4 lines for a comment containing a file path.
// Returns the extracted title and modified code (with comment line removed).
// If no file name is found, returns ("", original code).
func ExtractFileName(code, lang string) (string, string) {
	title, modified, _ := SplitFileName(code, lang)
	return title, modified
}

// SplitFileName does the same as ExtractFileName and also returns the numbers
// of the removed lines, counted from 1 in ascending order.
func SplitFileName(code, lang string) (string, string, []int) {
	lines := strings.Split(code, "\n")
	isMarkdown := markdownLanguages[strings.ToLower(lang)]
	limit := 4
	if len(lines) < limit {
		limit = len(lines)
	}

	for i := 0; i < limit; i++ {
		trimmed := strings.TrimSpace(lines[i])
		if isMarkdown && strings.HasPrefix(trimmed, "#") && !inFrontmatter(lines, i) {
			continue
		}
		if title := extractFromComment(trimmed); title != "" {
			removed := fileNameLines(lines, i)
			kept := make([]string, 0, len(lines))
			for j, line := range lines {
				if !slices.Contains(removed, j+1) {
					kept = append(kept, line)
				}
			}
			return title, strings.Join(kept, "\n"), removed
		}
	}

	return "", code, nil
}

// inFrontmatter reports whether the line at the given index is inside a
// frontmatter block at the top of the code.
func inFrontmatter(lines []string, index int) bool {
	delim := strings.TrimSpace(lines[0])
	if index == 0 || (delim != "---" && delim != "+++") {
		return false
	}
	return !slices.ContainsFunc(lines[1:index], func(line string) bool {
		return strings.TrimSpace(line) == delim
	})
}

// fileNameLines returns the numbers of the lines that go away with the file
// name comment at the given index: the comment, one blank line after it, and a
// frontmatter block at the top that is empty without the comment, together
// with one blank line after that block.
func fileNameLines(lines []string, comment int) []int {
	isBlank := func(i int) bool { return strings.TrimSpace(lines[i]) == "" }

	removed := []int{comment + 1}
	if comment+1 < len(lines) && isBlank(comment+1) {
		removed = append(removed, comment+2)
	}

	var top []int // indexes of the first three lines that are left
	for i := 0; i < len(lines) && len(top) < 3; i++ {
		if !slices.Contains(removed, i+1) {
			top = append(top, i)
		}
	}
	if len(top) >= 2 {
		delim := strings.TrimSpace(lines[top[0]])
		if (delim == "---" || delim == "+++") && strings.TrimSpace(lines[top[1]]) == delim {
			removed = append(removed, top[0]+1, top[1]+1)
			if len(top) == 3 && isBlank(top[2]) {
				removed = append(removed, top[2]+1)
			}
		}
	}
	slices.Sort(removed)
	return removed
}

func hasFileIndicator(code string) bool {
	lines := strings.Split(code, "\n")
	limit := 4
	if len(lines) < limit {
		limit = len(lines)
	}
	for i := 0; i < limit; i++ {
		trimmed := strings.TrimSpace(lines[i])
		if strings.HasPrefix(trimmed, "#!") {
			return true
		}
		if extractFromComment(trimmed) != "" {
			return true
		}
	}
	return false
}

func extractFromComment(line string) string {
	var content string

	switch {
	case strings.HasPrefix(line, "//"):
		content = strings.TrimSpace(line[2:])
	case strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "#!"):
		content = strings.TrimSpace(line[1:])
	case strings.HasPrefix(line, "<!--"):
		content = strings.TrimSpace(line[4:])
		content = strings.TrimSuffix(content, "-->")
		content = strings.TrimSpace(content)
	case strings.HasPrefix(line, "/*"):
		content = strings.TrimSpace(line[2:])
		content = strings.TrimSuffix(content, "*/")
		content = strings.TrimSpace(content)
	default:
		return ""
	}

	if content == "" {
		return ""
	}

	content = stripOptionalPrefix(content)

	if isFilePath(content) {
		return content
	}
	return ""
}

func stripOptionalPrefix(content string) string {
	lc := strings.ToLower(content)
	for _, prefix := range []string{"file name:", "filename:", "example:"} {
		if strings.HasPrefix(lc, prefix) {
			return strings.TrimSpace(content[len(prefix):])
		}
	}
	return content
}

func isFilePath(s string) bool {
	if s == "" {
		return false
	}
	// Reject URLs
	if strings.Contains(s, "://") {
		return false
	}
	// Reject strings with spaces (likely a sentence, not a path)
	if strings.Contains(s, " ") {
		return false
	}

	if strings.HasPrefix(s, ".") && dotPath.MatchString(s) {
		return true
	}

	// Check for known extension
	ext := filepath.Ext(s)
	if ext != "" {
		if knownExtensions[ext] || knownExtensions[strings.ToLower(ext)] {
			return true
		}
		// Also match Makefile, Dockerfile etc. by name
		base := filepath.Base(s)
		if knownExtensions["."+strings.ToLower(base)] {
			return true
		}
	}

	// Files like "Makefile", "Dockerfile" without extension
	base := filepath.Base(s)
	switch strings.ToLower(base) {
	case "makefile", "dockerfile", "rakefile", "gemfile", "procfile", "cmakelists.txt":
		return true
	}

	return false
}

// StripTerminalComments removes lines whose first non-whitespace character is '#'.
func StripTerminalComments(code string) string {
	lines := strings.Split(code, "\n")
	kept := make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || !strings.HasPrefix(trimmed, "#") {
			kept = append(kept, line)
		}
	}
	result := strings.Join(kept, "\n")
	return strings.TrimRight(result, "\n")
}
