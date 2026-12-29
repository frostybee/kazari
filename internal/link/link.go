package link

import (
	"net/url"
	"regexp"
	"strings"

	"github.com/frostybee/kazari/internal/config"
)

// The URL can hold pairs of parentheses, as in /wiki/Go_(game). Without a
// matching pair it ends at the first closing parenthesis.
var linkRe = regexp.MustCompile(`@\[([^\]]+)\]\(((?:[^()]|\([^()]*\))+|[^)]+)\)`)

func isSafeURL(raw string) bool {
	trimmed := strings.TrimSpace(raw)
	u, err := url.Parse(trimmed)
	if err != nil {
		return false
	}
	s := strings.ToLower(u.Scheme)
	if s == "http" || s == "https" || s == "mailto" {
		return true
	}
	// Allow absolute paths (/foo) but reject protocol-relative URLs (//evil.com).
	return s == "" && strings.HasPrefix(trimmed, "/") && !strings.HasPrefix(trimmed, "//")
}

// ExtractLinks finds @[text](url) patterns in the source code, removes the
// syntax leaving only the link text, and returns annotations with character
// offsets into the cleaned text.
func ExtractLinks(code string) (string, [][]config.LinkAnnotation) {
	lines := strings.Split(code, "\n")
	allLinks := make([][]config.LinkAnnotation, len(lines))
	for i, line := range lines {
		cleaned, links := extractLineLinks(line)
		lines[i] = cleaned
		if len(links) > 0 {
			allLinks[i] = links
		}
	}
	return strings.Join(lines, "\n"), allLinks
}

// ShiftForTabs moves link offsets to match code whose tabs were each replaced
// by tabWidth spaces. The code passed in still holds the tabs.
func ShiftForTabs(links [][]config.LinkAnnotation, code string, tabWidth int) {
	forEachLinkedLine(links, code, func(line string, l *config.LinkAnnotation) {
		start := l.Start + strings.Count(line[:l.Start], "\t")*(tabWidth-1)
		l.End += strings.Count(line[:l.End], "\t") * (tabWidth - 1)
		l.Start = start
	})
}

// ShiftForPrefix moves link offsets to match lines that lost characters at
// the front, such as the prefix of a diff line.
func ShiftForPrefix(links [][]config.LinkAnnotation, before, after string) {
	stripped := strings.Split(after, "\n")
	for i, line := range strings.Split(before, "\n") {
		if i >= len(links) || i >= len(stripped) {
			return
		}
		links[i] = MoveBack(links[i], len(line)-len(stripped[i]))
	}
}

// ShiftForStripped moves link offsets to match lines that lost invisible
// characters. visibleOffsets returns the new offset for each offset in a line,
// in ascending order. Links without any visible text are dropped.
func ShiftForStripped(links [][]config.LinkAnnotation, code string, visibleOffsets func(string) []int) {
	for i, line := range strings.Split(code, "\n") {
		if i >= len(links) {
			return
		}
		if len(links[i]) == 0 {
			continue
		}
		offsets := visibleOffsets(line)
		var visible []config.LinkAnnotation
		for _, l := range links[i] {
			if l.End > len(line) {
				continue
			}
			l.Start, l.End = offsets[l.Start], offsets[l.End]
			if l.Start < l.End {
				visible = append(visible, l)
			}
		}
		links[i] = visible
	}
}

// MoveBack returns the links moved n characters toward the line start.
func MoveBack(links []config.LinkAnnotation, n int) []config.LinkAnnotation {
	if n <= 0 || len(links) == 0 {
		return links
	}
	moved := make([]config.LinkAnnotation, 0, len(links))
	for _, l := range links {
		l.Start = max(l.Start-n, 0)
		l.End -= n
		if l.End > l.Start {
			moved = append(moved, l)
		}
	}
	return moved
}

func forEachLinkedLine(links [][]config.LinkAnnotation, code string, move func(string, *config.LinkAnnotation)) {
	for i, line := range strings.Split(code, "\n") {
		if i >= len(links) {
			return
		}
		for j := range links[i] {
			if links[i][j].End <= len(line) {
				move(line, &links[i][j])
			}
		}
	}
}

func extractLineLinks(line string) (string, []config.LinkAnnotation) {
	matches := linkRe.FindAllStringSubmatchIndex(line, -1)
	if len(matches) == 0 {
		return line, nil
	}

	var links []config.LinkAnnotation
	var sb strings.Builder
	delta := 0
	prev := 0

	for _, loc := range matches {
		fullStart, fullEnd := loc[0], loc[1]
		textStart, textEnd := loc[2], loc[3]
		urlStart, urlEnd := loc[4], loc[5]

		linkText := line[textStart:textEnd]
		rawURL := line[urlStart:urlEnd]

		if !isSafeURL(rawURL) {
			// Unsafe scheme (e.g. javascript:) — keep original syntax as literal text.
			sb.WriteString(line[prev:fullEnd])
			prev = fullEnd
			continue
		}

		sb.WriteString(line[prev:fullStart])

		cleanStart := fullStart - delta
		cleanEnd := cleanStart + len(linkText)

		links = append(links, config.LinkAnnotation{
			Start: cleanStart,
			End:   cleanEnd,
			URL:   rawURL,
		})

		sb.WriteString(linkText)
		delta += (fullEnd - fullStart) - len(linkText)
		prev = fullEnd
	}

	sb.WriteString(line[prev:])
	return sb.String(), links
}
