package diff

import (
	"regexp"
	"strings"

	"github.com/frostybee/kazari/internal/config"
)

// patchLine matches the lines that git adds to a patch and that are not part
// of the code. The --- and +++ lines need their neighbor to tell them apart
// from code, see patchHeaders.
var patchLine = regexp.MustCompile(`^(@@ .*@@|diff --git |index [0-9a-f]+\.\.[0-9a-f]+|\\ No newline at end of file)`)

// ProcessDiffBlock strips diff prefixes (+/-/space) from each line and returns
// the cleaned code along with line markers derived from the prefixes.
func ProcessDiffBlock(code string) (string, []config.LineMarker) {
	lines := strings.Split(code, "\n")
	stripped := make([]string, len(lines))
	spaceAfterSign, spaceAfterContext := prefixSpaces(lines)

	var insLines, delLines []config.LineRange

	for i, line := range lines {
		lineNum := i + 1
		if len(line) == 0 {
			stripped[i] = ""
			continue
		}

		switch line[0] {
		case '+':
			stripped[i] = stripDiffPrefix(line, spaceAfterSign)
			insLines = append(insLines, config.LineRange{Start: lineNum, End: lineNum})
		case '-':
			stripped[i] = stripDiffPrefix(line, spaceAfterSign)
			delLines = append(delLines, config.LineRange{Start: lineNum, End: lineNum})
		case ' ':
			stripped[i] = stripDiffPrefix(line, spaceAfterContext)
		default:
			stripped[i] = line
		}
	}

	var markers []config.LineMarker
	if len(insLines) > 0 {
		markers = append(markers, config.LineMarker{Type: config.MarkerIns, Lines: insLines})
	}
	if len(delLines) > 0 {
		markers = append(markers, config.LineMarker{Type: config.MarkerDel, Lines: delLines})
	}

	return strings.Join(stripped, "\n"), markers
}

// NewCode returns the code as it is after the change: without removed lines
// and patch headers. If the diff only removes lines, it returns those lines.
// stripped is the result of ProcessDiffBlock for the same code.
func NewCode(code, stripped string) string {
	lines := strings.Split(code, "\n")
	strippedLines := strings.Split(stripped, "\n")
	headers := patchHeaders(lines)

	var kept, removed []string
	for i, line := range lines {
		switch {
		case headers[i]:
		case strings.HasPrefix(line, "-"):
			removed = append(removed, strippedLines[i])
		default:
			kept = append(kept, strippedLines[i])
		}
	}
	result := strings.Join(kept, "\n")
	if strings.TrimSpace(result) == "" && len(removed) > 0 {
		result = strings.Join(removed, "\n")
	}
	return strings.TrimRight(result, "\n")
}

// patchHeaders reports for each line whether it is a header of a patch.
func patchHeaders(lines []string) []bool {
	headers := make([]bool, len(lines))
	for i, line := range lines {
		if patchLine.MatchString(line) {
			headers[i] = true
		}
		if strings.HasPrefix(line, "--- ") && i+1 < len(lines) && strings.HasPrefix(lines[i+1], "+++ ") {
			headers[i], headers[i+1] = true, true
		}
	}
	return headers
}

// prefixSpaces reports whether a space after the first column belongs to the
// prefix, for changed lines and for unchanged lines. Git writes one column in
// front of the code, but people also write "+ code". The whole block decides,
// so that changed lines keep their position relative to the unchanged ones.
func prefixSpaces(lines []string) (afterSign, afterContext bool) {
	headers := patchHeaders(lines)
	signs, context := 0, 0
	least := -1
	signsOdd, contextEven := true, true

	for i, line := range lines {
		if headers[i] || strings.TrimSpace(line) == "" {
			continue
		}
		isSign := line[0] == '+' || line[0] == '-'
		if !isSign && line[0] != ' ' {
			// Unchanged lines without a prefix do not tell where the code
			// starts, so each changed line decides for itself.
			return true, false
		}
		rest := line[1:]
		if strings.TrimSpace(rest) == "" {
			continue
		}
		spaces := len(rest) - len(strings.TrimLeft(rest, " "))
		if least < 0 || spaces < least {
			least = spaces
		}
		if isSign {
			signs++
			signsOdd = signsOdd && spaces%2 == 1
		} else {
			context++
			contextEven = contextEven && spaces%2 == 0
		}
	}

	switch {
	case signs == 0:
		return true, false
	case least == 1:
		return true, true
	case context > 0 && signsOdd && contextEven:
		// Only the changed lines have a space after the prefix.
		return true, false
	default:
		return false, false
	}
}

func stripDiffPrefix(line string, withSpace bool) string {
	rest := line[1:]
	if withSpace {
		rest = strings.TrimPrefix(rest, " ")
	}
	return rest
}
