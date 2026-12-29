package kazari

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"
)

// renderInTime renders a block and fails the test when it takes too long, so
// that an endless loop does not hold up the whole test run.
func renderInTime(t *testing.T, engine *Engine, code, meta string) string {
	t.Helper()
	var out string
	var err error
	done := make(chan struct{})
	go func() {
		defer close(done)
		out, err = engine.RenderWithMeta(code, meta)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatalf("rendering with %q did not finish", meta)
	}
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestExtremeStartLineNumber(t *testing.T) {
	engine := New(
		WithThemes("light-theme", "dark-theme"), WithHighlighter(styledHighlighter{}),
		WithCollapsible(CollapsibleConfig{LineThreshold: 3, PreviewLines: 1, DefaultCollapsed: true}),
	)
	starts := []struct{ start, first int }{
		{math.MaxInt, 1_000_000_000},
		{math.MaxInt - 1, 1_000_000_000},
		{math.MaxInt - 5, 1_000_000_000},
		{1_000_000_001, 1_000_000_000},
		{1_000_000_000, 1_000_000_000},
		{999_999_999, 999_999_999},
		{0, 0},
		{-3, -3},
		{-1_000_000_001, -1_000_000_000},
		{math.MinInt + 1, -1_000_000_000},
		{math.MinInt, -1_000_000_000},
	}
	allLines := fmt.Sprintf("1-%d", math.MaxInt)
	metas := []string{
		"go",
		"go {" + allLines + "}",
		"go focus={" + allLines + "}",
		"go collapse={" + allLines + "}",
		"go collapse {" + allLines + "} focus={" + allLines + "} collapse={" + allLines + "}",
		"diff lang=go {" + allLines + "}",
	}
	code := "+a\n-b\n+c\n d\n+e\n f"
	for _, tc := range starts {
		for _, meta := range metas {
			meta = fmt.Sprintf("%s showLineNumbers startLineNumber=%d", meta, tc.start)
			out := renderInTime(t, engine, code, meta)
			for i := range 6 {
				if number := fmt.Sprintf(`aria-hidden="true">%d</div>`, tc.first+i); strings.Count(out, number) != 1 {
					t.Errorf("%s: line number %d is missing", meta, tc.first+i)
				}
			}
		}
	}

	start := math.MaxInt
	out, err := engine.Render("a\nb", Options{Lang: "go", StartLineNumber: &start})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `data-lines="2"`) {
		t.Errorf("Options.StartLineNumber: unexpected output %s", out)
	}
}

func TestHugeCollapseRangeWithLowStartLineNumber(t *testing.T) {
	engine := New(WithThemes("light-theme", "dark-theme"), WithHighlighter(styledHighlighter{}))
	for _, start := range []int{0, -2} {
		huge := renderInTime(t, engine, numberedLines(6), fmt.Sprintf("go startLineNumber=%d collapse={1-%d}", start, math.MaxInt))
		normal := renderInTime(t, engine, numberedLines(6), fmt.Sprintf("go startLineNumber=%d collapse={1-100}", start))
		if !strings.Contains(normal, "<details") {
			t.Fatal("the block should have a collapsed section")
		}
		if huge != normal {
			t.Errorf("startLineNumber=%d: a huge range end should mean the last line", start)
		}
	}
}

func TestLinkThatCutsEscapeSequence(t *testing.T) {
	engine := New(WithThemes("light-theme", "dark-theme"), WithHighlighter(styledHighlighter{}), WithLinks(true), WithCopyButton(false))
	tests := []struct{ name, code, text, linked string }{
		{"ends after the sequence", "\x1b[3@[1mab](http://x)cd", "abcd", "ab"},
		{"ends inside the sequence", "ab@[cd\x1b[3](http://x)1mef", "abcdef", "cd"},
		{"holds only a part of the sequence", "ab\x1b[@[3](http://x)1mcd", "abcd", ""},
		{"starts and ends inside sequences", "\x1b[3@[1mab\x1b[](http://x)0mcd", "abcd", "ab"},
		{"holds a whole sequence", "@[a\x1b[31mb](http://x)c", "abc", "ab"},
	}
	for _, tc := range tests {
		for _, meta := range []string{"ansi", `ansi "b"`, "ansi wrap", "diff lang=ansi"} {
			out := renderInTime(t, engine, tc.code, meta)
			body := out[strings.Index(out, "<code"):strings.Index(out, "</code>")]
			if text := tagless(body); text != tc.text {
				t.Errorf("%s, %s: text = %q, want %q", tc.name, meta, text, tc.text)
			}
			linked := ""
			for _, part := range strings.Split(body, "<a ")[1:] {
				linked += tagless("<a " + part[:strings.Index(part, "</a>")])
			}
			if linked != tc.linked {
				t.Errorf("%s, %s: linked text = %q, want %q", tc.name, meta, linked, tc.linked)
			}
		}
	}
}

// tagless removes the tags from rendered HTML.
func tagless(html string) string {
	var sb strings.Builder
	inTag := false
	for _, r := range html {
		switch {
		case r == '<':
			inTag = true
		case r == '>':
			inTag = false
		case !inTag:
			sb.WriteRune(r)
		}
	}
	return sb.String()
}
