package kazari

import (
	"regexp"
	"strings"
	"testing"
)

var shownLine = regexp.MustCompile(`class="kz-line( kz-hidden)?[^"]*"[^>]*><div class="kz-gutter"><div class="kz-ln" aria-hidden="true">(-?\d+)<`)

// visibleNumbers lists the displayed numbers of the lines that are not hidden.
func visibleNumbers(html string) string {
	var numbers []string
	for _, m := range shownLine.FindAllStringSubmatch(html, -1) {
		if m[1] == "" {
			numbers = append(numbers, m[2])
		}
	}
	return strings.Join(numbers, " ")
}

func renderCollapsedFrom(t *testing.T, start int, opts Options) string {
	t.Helper()
	engine := newTestEngine(
		&mockHighlighter{lightTokens: makeMultiLineTokens(20), themeInfo: ThemeInfo{FG: "#24292f", BG: "#ffffff"}},
		WithCollapsible(CollapsibleConfig{LineThreshold: 10, PreviewLines: 4, DefaultCollapsed: true}),
	)
	numbered := true
	opts.Lang = "go"
	opts.LineNumbers = &numbered
	opts.StartLineNumber = &start
	html, err := engine.Render(strings.Repeat("line\n", 19)+"line", opts)
	if err != nil {
		t.Fatalf("Render() error: %v", err)
	}
	return html
}

func TestCollapse_StartLineNumber_Preview(t *testing.T) {
	for start, want := range map[int]string{
		1:  "1 2 3 4",
		3:  "3 4 5 6",
		10: "10 11 12 13",
		0:  "0 1 2 3",
	} {
		html := renderCollapsedFrom(t, start, Options{})
		if got := visibleNumbers(html); got != want {
			t.Errorf("start %d: visible lines = %q, want %q", start, got, want)
		}
		if hidden := strings.Count(html, `class="kz-line kz-hidden`); hidden != 16 {
			t.Errorf("start %d: hidden lines = %d, want 16", start, hidden)
		}
	}
}

func TestCollapse_StartLineNumber_Marker(t *testing.T) {
	// Line 16 is the 7th line, so it is close enough to extend the preview.
	markers := []LineMarker{{Type: MarkerMark, Lines: []Range{{Start: 16, End: 16}}}}
	html := renderCollapsedFrom(t, 10, Options{LineMarkers: markers})
	if got, want := visibleNumbers(html), "10 11 12 13 15 16 17"; got != want {
		t.Errorf("visible lines = %q, want %q", got, want)
	}
	if markers[0].Lines[0].Start != 16 {
		t.Error("rendering should not change the caller's markers")
	}
}

func TestCollapse_StartLineNumber_Range(t *testing.T) {
	html := renderCollapsedFrom(t, 30, Options{Collapse: &CollapseOptions{Disabled: true, Ranges: []Range{{Start: 32, End: 34}}}})
	section := regexp.MustCompile(`(?s)<details class="kz-section">(.*?)</details>`).FindStringSubmatch(html)
	if section == nil {
		t.Fatal("the range should be collapsed")
	}
	if !strings.Contains(section[1], "3 collapsed lines") {
		t.Error("the summary should count 3 lines")
	}
	if got, want := visibleNumbers(section[1]), "32 33 34"; got != want {
		t.Errorf("collapsed lines = %q, want %q", got, want)
	}
}
