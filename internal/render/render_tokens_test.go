package render

import (
	"regexp"
	"strings"
	"testing"

	"github.com/frostybee/kazari/internal/color"
	"github.com/frostybee/kazari/internal/config"
)

const (
	testFG   = "#24292e"
	testFGD  = "#e6edf3"
	testKey  = "#c03441"
	testKeyD = "#ff7b72"
)

func plainTok(content string) MergedToken {
	return MergedToken{Content: content, LightColor: testFG, DarkColor: testFGD}
}

func keyTok(content string) MergedToken {
	return MergedToken{Content: content, LightColor: testKey, DarkColor: testKeyD}
}

// codeHTML returns the content of <code>, including the tag itself.
func codeHTML(t *testing.T, lines []TokenLine, r *config.ResolvedBlock) string {
	t.Helper()
	cfg := defaultCfg()
	cfg.MinContrast = 0
	out := RenderBlock(lines, r, cfg)
	start, end := strings.Index(out, "<code"), strings.Index(out, "</code>")
	if start < 0 || end < 0 {
		t.Fatalf("no <code> in output: %s", out)
	}
	return out[start:end]
}

var tagRE = regexp.MustCompile(`<[^>]*>`)

func assertText(t *testing.T, out, want string) {
	t.Helper()
	if got := tagRE.ReplaceAllString(out, ""); got != want {
		t.Errorf("text changed: got %q, want %q", got, want)
	}
}

func TestTokens_DefaultColorHasNoSpan(t *testing.T) {
	lines := []TokenLine{{Tokens: []MergedToken{
		keyTok("func"), plainTok(" "), plainTok("run"), plainTok("("), plainTok(")"),
		plainTok(" "), keyTok("error"), plainTok(" "), plainTok("{"),
	}}, {Tokens: []MergedToken{plainTok("}")}}}
	out := codeHTML(t, lines, resolved())

	if !strings.Contains(out, `<code style="--kz-fg-light:#24292e;--kz-fg-dark:#e6edf3">`) {
		t.Errorf("default color missing on <code>: %s", out)
	}
	want := `<div class="kz-code"><span style="--sl:#c03441;--sd:#ff7b72">func</span> run() ` +
		`<span style="--sl:#c03441;--sd:#ff7b72">error</span> {</div>`
	if !strings.Contains(out, want) {
		t.Errorf("got %s\nwant it to contain %s", out, want)
	}
}

func TestTokens_SingleTheme(t *testing.T) {
	line := TokenLine{Tokens: []MergedToken{
		{Content: "a", LightColor: testFG}, {Content: "b", LightColor: testKey}, {Content: "c", LightColor: testFG},
	}}
	out := codeHTML(t, []TokenLine{line}, resolved())
	if !strings.Contains(out, `<code style="--kz-fg-light:#24292e">`) {
		t.Errorf("unexpected <code>: %s", out)
	}
	if !strings.Contains(out, `a<span style="--sl:#c03441">b</span>c`) {
		t.Errorf("unexpected spans: %s", out)
	}
}

func TestTokens_JoinsSameStyleNeighbors(t *testing.T) {
	lines := []TokenLine{
		{Tokens: []MergedToken{keyTok(`"`), keyTok("<a>"), keyTok(`"`), plainTok(";")}},
		{Tokens: []MergedToken{plainTok("x")}},
	}
	out := codeHTML(t, lines, resolved())
	if !strings.Contains(out, `<span style="--sl:#c03441;--sd:#ff7b72">&#34;&lt;a&gt;&#34;</span>;`) {
		t.Errorf("neighbors were not joined: %s", out)
	}
}

// A token without a color, or with a color for only one theme, shows the
// inherited color, so the block must not set a default.
func TestTokens_NoDefaultWhenAColorIsMissing(t *testing.T) {
	for name, tok := range map[string]MergedToken{
		"no color":   {Content: "z"},
		"light only": {Content: "z", LightColor: "#111111"},
		"dark only":  {Content: "z", DarkColor: "#eeeeee"},
	} {
		t.Run(name, func(t *testing.T) {
			lines := []TokenLine{{Tokens: []MergedToken{plainTok("a"), keyTok("b"), plainTok("c"), tok}}}
			out := codeHTML(t, lines, resolved())
			if strings.Contains(out, "--kz-fg-") {
				t.Errorf("block must not set a default color: %s", out)
			}
			if !strings.Contains(out, `<span style="--sl:#24292e;--sd:#e6edf3">a</span>`) {
				t.Errorf("colored text lost its span: %s", out)
			}
		})
	}
}

func TestTokens_PlaintextHasNoSpan(t *testing.T) {
	out := codeHTML(t, []TokenLine{{Tokens: []MergedToken{{Content: "a < b"}}}}, resolved())
	if strings.Contains(out, "<span") || !strings.Contains(out, `<div class="kz-code">a &lt; b</div>`) {
		t.Errorf("unexpected plaintext output: %s", out)
	}
}

func TestTokens_StyledTextIsNeverTheDefault(t *testing.T) {
	bold := MergedToken{Content: "b", LightColor: testFG, DarkColor: testFGD, FontStyle: config.FontStyleBold}
	bg := MergedToken{Content: "g", LightColor: testFG, DarkColor: testFGD, LightBG: "#ffff00"}
	lines := []TokenLine{
		{Tokens: []MergedToken{bold, plainTok("x"), bold}},
		{Tokens: []MergedToken{bg, plainTok("y"), bg}},
		{Tokens: []MergedToken{bold}},
	}
	out := codeHTML(t, lines, resolved())
	if n := strings.Count(out, "--sfw:bold"); n != 3 {
		t.Errorf("got %d bold spans, want 3: %s", n, out)
	}
	if n := strings.Count(out, "--slbg:#ffff00"); n != 2 {
		t.Errorf("got %d background spans, want 2: %s", n, out)
	}
	if !strings.Contains(out, "</span>x<span") {
		t.Errorf("plain text kept its span: %s", out)
	}
}

// Text inside markers and links keeps its span: <mark> sets a color of its own.
func TestTokens_MarkersKeepTheirSpans(t *testing.T) {
	r := resolved()
	r.InlineMarkers = []config.InlineMarker{{Text: "b c", Type: config.MarkerMark}}
	lines := []TokenLine{
		{Tokens: []MergedToken{plainTok("a "), plainTok("b"), plainTok(" "), plainTok("c"), plainTok(" d")}},
		{Tokens: []MergedToken{plainTok("e"), keyTok("f")}},
		{Tokens: []MergedToken{plainTok("g")}},
	}
	out := codeHTML(t, lines, r)
	if n := strings.Count(out, `<span style="--sl:#24292e;--sd:#e6edf3">`); n != 3 {
		t.Errorf("got %d spans inside the marker, want 3: %s", n, out)
	}
	if !strings.Contains(out, `<div class="kz-code">a <mark`) || !strings.Contains(out, `</mark> d</div>`) {
		t.Errorf("text around the marker is wrong: %s", out)
	}
	assertText(t, out, "a b c def"+"g")
}

// The contrast adjustment gives a marked line other colors than the rest of
// the block, so its text keeps a span with the adjusted color.
func TestTokens_AdjustedColorOnMarkedLineKeepsSpan(t *testing.T) {
	cfg := defaultCfg()
	cfg.MinContrast = 5.5
	cfg.LightEditorBG = "#ffffff"
	cfg.LightMarkerBGs = &config.MarkerEffectiveBGs{Mark: "#777777", Ins: "#777777", Del: "#777777"}
	r := resolved()
	r.LineMarkers = []config.LineMarker{{Type: config.MarkerMark, Lines: []config.LineRange{{Start: 3, End: 3}}}}
	line := func(s string) TokenLine {
		return TokenLine{Tokens: []MergedToken{{Content: s, LightColor: "#595959"}}}
	}
	out := RenderBlock([]TokenLine{line("one"), line("two"), line("three")}, r, cfg)
	if !strings.Contains(out, `<div class="kz-code">one</div>`) {
		t.Errorf("unmarked line should have no span: %s", out)
	}
	if regexp.MustCompile(`<div class="kz-code">three</div>`).MatchString(out) {
		t.Errorf("marked line lost its adjusted color: %s", out)
	}
}

func TestTokens_KeepsLineNumberWidth(t *testing.T) {
	r := resolved()
	r.LineNumbers = true
	r.StartLineNumber = 1000
	out := codeHTML(t, []TokenLine{
		{Tokens: []MergedToken{plainTok("a")}},
		{Tokens: []MergedToken{plainTok("b")}},
	}, r)
	if !strings.Contains(out, `<code style="--kz-ln-width:4ch;--kz-fg-light:#24292e;--kz-fg-dark:#e6edf3">`) {
		t.Errorf("unexpected <code>: %s", out)
	}
}

// The line that carries a label has a stronger background than the rest of
// its range, so its text needs its own contrast adjustment.
func TestTokens_LabeledLineUsesItsOwnBackground(t *testing.T) {
	cfg := defaultCfg()
	cfg.MinContrast = 5.5
	cfg.LightEditorBG = "#ffffff"
	cfg.LightMarkerBGs = config.ComputeMarkerBGs("#ffffff")
	r := resolved()
	r.LineMarkers = []config.LineMarker{{Type: config.MarkerDel, Label: "Old", Lines: []config.LineRange{{Start: 1, End: 2}}}}
	line := TokenLine{Tokens: []MergedToken{{Content: "x", LightColor: "#777777"}}}
	out := RenderBlock([]TokenLine{line, line}, r, cfg)

	colors := regexp.MustCompile(`--sl:(#[0-9a-f]+)`).FindAllStringSubmatch(out, -1)
	if len(colors) != 2 {
		t.Fatalf("want two colors, got %v in %s", colors, out)
	}
	for i, bg := range []string{cfg.LightMarkerBGs.LabelDel, cfg.LightMarkerBGs.Del} {
		if ratio := color.GetColorContrast(colors[i][1], bg); ratio < 5.5 {
			t.Errorf("line %d: %s on %s has contrast %.2f", i+1, colors[i][1], bg, ratio)
		}
	}
}
