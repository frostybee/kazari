package render

import (
	"strings"
	"testing"

	"github.com/frostybee/kazari/internal/config"
	"github.com/frostybee/kazari/internal/locale"
)

func defaultCfg() *config.Config {
	cfg := config.DefaultConfig()
	cfg.UIStrings = locale.Resolve("en-US", nil)
	return cfg
}

func simpleLine(content, lightColor string) TokenLine {
	return TokenLine{Tokens: []MergedToken{{Content: content, LightColor: lightColor}}}
}

func dualLine(content, lightColor, darkColor string) TokenLine {
	return TokenLine{Tokens: []MergedToken{{Content: content, LightColor: lightColor, DarkColor: darkColor}}}
}

func resolved() *config.ResolvedBlock {
	return &config.ResolvedBlock{
		Lang:            "go",
		Frame:           config.FrameCode,
		StartLineNumber: 1,
		RawCode:         "hello",
	}
}

// --- Frame tests ---

func TestRenderBlock_EditorFrame(t *testing.T) {
	cfg := defaultCfg()
	r := resolved()
	r.Title = "main.go"
	lines := []TokenLine{simpleLine("hello", "#aaa")}

	out := RenderBlock(lines, r, cfg)

	for _, want := range []string{
		`class="frame has-title"`,
		"kz-toolbar",
		`kz-title`,
		"main.go",
		"kz-lang",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in editor frame output", want)
		}
	}
}

func TestRenderBlock_EditorFrame_NoTitle(t *testing.T) {
	cfg := defaultCfg()
	r := resolved()
	lines := []TokenLine{simpleLine("hello", "#aaa")}

	out := RenderBlock(lines, r, cfg)

	if !strings.Contains(out, `class="frame"`) {
		t.Error("expected frame class without has-title")
	}
	if strings.Contains(out, "has-title") {
		t.Error("should not have has-title when no title set")
	}
}

func TestRenderBlock_TerminalFrame(t *testing.T) {
	cfg := defaultCfg()
	r := resolved()
	r.Frame = config.FrameTerminal
	r.Title = "Terminal"
	lines := []TokenLine{simpleLine("echo hi", "#aaa")}

	out := RenderBlock(lines, r, cfg)

	for _, want := range []string{
		"is-terminal",
		"kz-terminal-header",
		"kz-terminal-dots",
		"Terminal",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in terminal frame output", want)
		}
	}
}

func TestRenderBlock_TerminalFrame_MinimalDots(t *testing.T) {
	cfg := defaultCfg()
	cfg.TerminalDotStyle = config.DotsMinimal
	r := resolved()
	r.Frame = config.FrameTerminal
	lines := []TokenLine{simpleLine("echo hi", "#aaa")}

	out := RenderBlock(lines, r, cfg)

	if !strings.Contains(out, "kz-dots-minimal") {
		t.Error("expected kz-dots-minimal class")
	}
	if strings.Contains(out, "kz-terminal-dots") {
		t.Error("should not have colored dot spans in minimal mode")
	}
}

func TestRenderBlock_TerminalFrame_SrOnlyLabel(t *testing.T) {
	cfg := defaultCfg()
	r := resolved()
	r.Frame = config.FrameTerminal
	r.Title = ""
	lines := []TokenLine{simpleLine("echo hi", "#aaa")}

	out := RenderBlock(lines, r, cfg)

	if !strings.Contains(out, "sr-only") {
		t.Error("expected sr-only label for untitled terminal frame")
	}
}

func TestRenderBlock_FrameNone(t *testing.T) {
	cfg := defaultCfg()
	r := resolved()
	r.Frame = config.FrameNone
	lines := []TokenLine{simpleLine("hello", "#aaa")}

	out := RenderBlock(lines, r, cfg)

	for _, want := range []string{
		`<figure class="frame kz-no-bar kz-no-frame" data-lang="go">`,
		`<span class="kz-lang">Go</span>`,
		"kz-wrap-btn", "kz-fs-btn", "<pre",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("frame none should contain %q", want)
		}
	}
}

func TestRenderBlock_FrameNone_CopyButton(t *testing.T) {
	cfg := defaultCfg()
	r := resolved()
	r.Frame = config.FrameNone
	r.RawCode = "hello"
	lines := []TokenLine{simpleLine("hello", "#aaa")}

	out := RenderBlock(lines, r, cfg)

	if !strings.Contains(out, "kz-copy-btn") {
		t.Error("frame none should have copy button when cfg.CopyButton is true")
	}
}

func TestRenderBlock_FrameNone_NoCopyButton_WhenDisabled(t *testing.T) {
	cfg := defaultCfg()
	cfg.CopyButton = false
	r := resolved()
	r.Frame = config.FrameNone
	lines := []TokenLine{simpleLine("hello", "#aaa")}

	out := RenderBlock(lines, r, cfg)

	if strings.Contains(out, "kz-copy-btn") {
		t.Error("frame none should not have copy button when cfg.CopyButton is false")
	}
}

// --- Line numbers ---

func TestRenderBlock_LineNumbers(t *testing.T) {
	cfg := defaultCfg()
	r := resolved()
	r.LineNumbers = true
	lines := []TokenLine{simpleLine("line1", "#aaa"), simpleLine("line2", "#bbb")}

	out := RenderBlock(lines, r, cfg)

	if !strings.Contains(out, `class="kz-gutter"`) {
		t.Error("expected gutter div")
	}
	if !strings.Contains(out, `aria-hidden="true"`) {
		t.Error("expected aria-hidden on line numbers")
	}
	if !strings.Contains(out, ">1</div>") {
		t.Error("expected line number 1")
	}
	if !strings.Contains(out, ">2</div>") {
		t.Error("expected line number 2")
	}
}

func TestRenderBlock_LineNumbers_CustomStart(t *testing.T) {
	cfg := defaultCfg()
	r := resolved()
	r.LineNumbers = true
	r.StartLineNumber = 10
	lines := []TokenLine{simpleLine("line", "#aaa")}

	out := RenderBlock(lines, r, cfg)

	if !strings.Contains(out, ">10</div>") {
		t.Error("expected line number starting at 10")
	}
}

func TestRenderBlock_LineNumbers_DynamicWidth(t *testing.T) {
	cfg := defaultCfg()
	r := resolved()
	r.LineNumbers = true
	r.StartLineNumber = 1
	lines := make([]TokenLine, 100)
	for i := range lines {
		lines[i] = simpleLine("x", "#aaa")
	}

	out := RenderBlock(lines, r, cfg)

	if !strings.Contains(out, "--kz-ln-width:3ch") {
		t.Error("expected dynamic width 3ch for 100 lines")
	}
}

// --- Token styling ---

func TestRenderBlock_TokenColors(t *testing.T) {
	cfg := defaultCfg()
	r := resolved()
	lines := []TokenLine{dualLine("hello", "#aaa", "#bbb")}

	out := RenderBlock(lines, r, cfg)

	if !strings.Contains(out, "--sl:#aaa") {
		t.Error("expected --sl light color")
	}
	if !strings.Contains(out, "--sd:#bbb") {
		t.Error("expected --sd dark color")
	}
}

func TestRenderBlock_TokenBackground(t *testing.T) {
	cfg := defaultCfg()
	r := resolved()
	lines := []TokenLine{{Tokens: []MergedToken{{
		Content: "hi", LightColor: "#aaa", DarkColor: "#bbb",
		LightBG: "#eee", DarkBG: "#222",
	}}}}

	out := RenderBlock(lines, r, cfg)

	if !strings.Contains(out, "--slbg:#eee") {
		t.Error("expected --slbg light background")
	}
	if !strings.Contains(out, "--sdbg:#222") {
		t.Error("expected --sdbg dark background")
	}
}

func TestRenderBlock_FontStyle(t *testing.T) {
	cfg := defaultCfg()
	r := resolved()
	lines := []TokenLine{{Tokens: []MergedToken{{
		Content: "hi", LightColor: "#aaa", FontStyle: 1 | 2,
	}}}}

	out := RenderBlock(lines, r, cfg)

	if !strings.Contains(out, "--sfs:italic") {
		t.Error("expected --sfs:italic")
	}
	if !strings.Contains(out, "--sfw:bold") {
		t.Error("expected --sfw:bold")
	}
}

// --- Markers ---

func TestRenderBlock_LineMarkers(t *testing.T) {
	cfg := defaultCfg()
	r := resolved()
	r.LineMarkers = []config.LineMarker{
		{Type: config.MarkerMark, Lines: []config.LineRange{{Start: 1, End: 1}}},
		{Type: config.MarkerIns, Lines: []config.LineRange{{Start: 2, End: 2}}},
		{Type: config.MarkerDel, Lines: []config.LineRange{{Start: 3, End: 3}}},
	}
	lines := []TokenLine{simpleLine("a", "#aaa"), simpleLine("b", "#aaa"), simpleLine("c", "#aaa")}

	out := RenderBlock(lines, r, cfg)

	if !strings.Contains(out, "highlight mark") {
		t.Error("expected mark class")
	}
	if !strings.Contains(out, "highlight ins") {
		t.Error("expected ins class")
	}
	if !strings.Contains(out, "highlight del") {
		t.Error("expected del class")
	}
}

func TestRenderBlock_LabeledRange(t *testing.T) {
	cfg := defaultCfg()
	r := resolved()
	r.LineMarkers = []config.LineMarker{
		{Type: config.MarkerIns, Lines: []config.LineRange{{Start: 1, End: 1}}, Label: "Added"},
	}
	lines := []TokenLine{simpleLine("x", "#aaa")}

	out := RenderBlock(lines, r, cfg)

	if !strings.Contains(out, "tm-label") {
		t.Error("expected tm-label class")
	}
	if !strings.Contains(out, `data-label="Added"`) {
		t.Error("expected data-label attribute")
	}
}

// --- Focus ---

func TestRenderBlock_FocusLines(t *testing.T) {
	cfg := defaultCfg()
	r := resolved()
	r.FocusLines = []config.LineRange{{Start: 2, End: 2}}
	lines := []TokenLine{simpleLine("a", "#aaa"), simpleLine("b", "#aaa"), simpleLine("c", "#aaa")}

	out := RenderBlock(lines, r, cfg)

	if !strings.Contains(out, "has-focus") {
		t.Error("expected has-focus class on code element")
	}
	if !strings.Contains(out, "focused") {
		t.Error("expected focused class on focused line")
	}
}

// --- Copy and fullscreen buttons ---

func TestRenderBlock_CopyButton(t *testing.T) {
	cfg := defaultCfg()
	r := resolved()
	r.RawCode = "hello\nworld"
	lines := []TokenLine{simpleLine("hello", "#aaa"), simpleLine("world", "#aaa")}

	out := RenderBlock(lines, r, cfg)

	if !strings.Contains(out, "kz-copy-btn") {
		t.Error("expected copy button")
	}
	if !strings.Contains(out, "data-code=") {
		t.Error("expected data-code attribute")
	}
}

func TestRenderBlock_FullscreenButton(t *testing.T) {
	cfg := defaultCfg()
	r := resolved()
	lines := []TokenLine{simpleLine("hello", "#aaa")}

	out := RenderBlock(lines, r, cfg)

	if !strings.Contains(out, "kz-fs-btn") {
		t.Error("expected fullscreen button")
	}
	if !strings.Contains(out, "kz-fs-exit-icon") {
		t.Error("expected exit fullscreen icon for icon switching")
	}
	if !strings.Contains(out, `aria-expanded="false"`) {
		t.Error("expected aria-expanded on fullscreen button")
	}
}

func TestRenderBlock_FullscreenFontControls(t *testing.T) {
	cfg := defaultCfg()
	r := resolved()
	lines := []TokenLine{simpleLine("hello", "#aaa")}

	out := RenderBlock(lines, r, cfg)

	for _, want := range []string{"kz-font-controls", "kz-font-inc", "kz-font-dec"} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in output", want)
		}
	}
}

func TestRenderBlock_NoFullscreenNoFontControls(t *testing.T) {
	cfg := defaultCfg()
	cfg.FullscreenButton = false
	r := resolved()
	lines := []TokenLine{simpleLine("hello", "#aaa")}

	out := RenderBlock(lines, r, cfg)

	for _, absent := range []string{"kz-font-controls", "kz-font-inc", "kz-font-dec", "kz-fs-btn"} {
		if strings.Contains(out, absent) {
			t.Errorf("should not contain %q when fullscreen disabled", absent)
		}
	}
}

func TestRenderBlock_TerminalFullscreenFontControls(t *testing.T) {
	cfg := defaultCfg()
	r := resolved()
	r.Frame = config.FrameTerminal
	lines := []TokenLine{simpleLine("$ echo hi", "#aaa")}

	out := RenderBlock(lines, r, cfg)

	for _, want := range []string{"kz-font-controls", "kz-font-inc", "kz-font-dec", "kz-fs-btn"} {
		if !strings.Contains(out, want) {
			t.Errorf("terminal frame: expected %q in output", want)
		}
	}
}

// --- Wrap ---

func TestRenderBlock_Wrap(t *testing.T) {
	cfg := defaultCfg()
	r := resolved()
	r.Wrap = true
	lines := []TokenLine{simpleLine("hello", "#aaa")}

	out := RenderBlock(lines, r, cfg)

	if !strings.Contains(out, `class="wrap"`) {
		t.Error("expected wrap class on pre")
	}
}

// --- Data-lines ---

func TestRenderBlock_DataLines(t *testing.T) {
	cfg := defaultCfg()
	r := resolved()
	lines := []TokenLine{simpleLine("a", "#aaa"), simpleLine("b", "#aaa"), simpleLine("c", "#aaa")}

	out := RenderBlock(lines, r, cfg)

	if !strings.Contains(out, `data-lines="3"`) {
		t.Error("expected data-lines attribute with count 3")
	}
}

func TestRenderBlock_DataLines_Disabled(t *testing.T) {
	cfg := defaultCfg()
	cfg.DataLineCount = false
	r := resolved()
	lines := []TokenLine{simpleLine("a", "#aaa")}

	out := RenderBlock(lines, r, cfg)

	if strings.Contains(out, "data-lines") {
		t.Error("data-lines should not be present when disabled")
	}
}

// --- File icons ---

func TestRenderBlock_FileIcon(t *testing.T) {
	cfg := defaultCfg()
	cfg.FileIcons = true
	r := resolved()
	r.Title = "main.go"
	lines := []TokenLine{simpleLine("hello", "#aaa")}

	out := RenderBlock(lines, r, cfg)

	if !strings.Contains(out, `data-ext="go"`) {
		t.Error("expected file icon with data-ext=go")
	}
}

func TestRenderBlock_FileIcon_CustomResolver(t *testing.T) {
	cfg := defaultCfg()
	cfg.FileIcons = true
	cfg.FileIconResolver = func(ext string) string {
		return "<img src=\"" + ext + ".svg\">"
	}
	r := resolved()
	r.Title = "app.py"
	lines := []TokenLine{simpleLine("hello", "#aaa")}

	out := RenderBlock(lines, r, cfg)

	if !strings.Contains(out, "py.svg") {
		t.Error("expected custom resolver output")
	}
}

// --- Collapsible ---

func TestRenderBlock_CollapseThreshold(t *testing.T) {
	cfg := defaultCfg()
	cfg.Collapsible = &config.CollapsibleConfig{
		DefaultCollapsed: true,
	}
	r := resolved()
	r.CollapseThreshold = true
	r.CollapseSegments = []config.PreviewSegment{{Start: 1, End: 3}}
	lines := make([]TokenLine, 20)
	for i := range lines {
		lines[i] = simpleLine("x", "#aaa")
	}

	out := RenderBlock(lines, r, cfg)

	if !strings.Contains(out, "kz-collapsed") {
		t.Error("expected kz-collapsed class on wrapper")
	}
	if !strings.Contains(out, "kz-collapse-gradient") {
		t.Error("expected gradient overlay")
	}
	if !strings.Contains(out, "kz-collapse-btn") {
		t.Error("expected collapse button")
	}
	if !strings.Contains(out, "kz-hidden") {
		t.Error("expected hidden lines")
	}
}

// The count on the buttons has to match the lines that are really hidden, also
// with several preview segments and lines that sit in a collapse range.
func TestRenderBlock_CollapseHiddenLineCount(t *testing.T) {
	cfg := defaultCfg()
	r := resolved()
	r.CollapseThreshold = true
	r.CollapseSegments = []config.PreviewSegment{{Start: 1, End: 3}, {Start: 8, End: 9}}
	r.CollapseRanges = []config.CollapseRange{{Start: 12, End: 14, LineCount: 3}}
	lines := make([]TokenLine, 20)
	for i := range lines {
		lines[i] = simpleLine("x", "#aaa")
	}

	out := RenderBlock(lines, r, cfg)

	if hidden := strings.Count(out, `class="kz-line kz-hidden`); hidden != 12 {
		t.Fatalf("hidden lines = %d, want 12", hidden)
	}
	if n := strings.Count(out, `data-expand="Show 12 more lines"`); n != 2 {
		t.Errorf("bar and toolbar buttons should both say 12 lines, got %d matches", n)
	}
}

func TestRenderBlock_CollapseStartsOpen(t *testing.T) {
	cfg := defaultCfg()
	r := resolved()
	r.CollapseThreshold = true
	r.CollapseConfig = &config.CollapsibleConfig{DefaultCollapsed: false}
	r.CollapseSegments = []config.PreviewSegment{{Start: 1, End: 1}}
	lines := []TokenLine{simpleLine("a", "#aaa"), simpleLine("b", "#aaa"), simpleLine("c", "#aaa")}

	out := RenderBlock(lines, r, cfg)

	if !strings.Contains(out, `class="kz-collapse-btn" aria-expanded="true"`) || !strings.Contains(out, ">Show less</button>") {
		t.Error("the button of a block that starts open should offer to close it")
	}
}

func TestRenderBlock_CollapseRange_GitHub(t *testing.T) {
	cfg := defaultCfg()
	r := resolved()
	r.CollapseRanges = []config.CollapseRange{
		{Start: 2, End: 3, LineCount: 2, Style: config.CollapseGithub},
	}
	lines := []TokenLine{simpleLine("a", "#aaa"), simpleLine("b", "#aaa"), simpleLine("c", "#aaa"), simpleLine("d", "#aaa")}

	out := RenderBlock(lines, r, cfg)

	if !strings.Contains(out, "<details class=\"kz-section\"") {
		t.Error("expected <details> for github collapse style")
	}
	if !strings.Contains(out, "<summary>") {
		t.Error("expected <summary> element")
	}
}

// --- Helpers ---

func TestDisplayLang(t *testing.T) {
	cases := []struct{ in, want string }{
		{"javascript", "JavaScript"},
		{"typescript", "TypeScript"},
		{"css", "CSS"},
		{"go", "Go"},
		{"python", "Python"},
		{"", ""},
	}
	for _, tc := range cases {
		if got := displayLang(tc.in); got != tc.want {
			t.Errorf("displayLang(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestFileExt(t *testing.T) {
	cases := []struct{ in, want string }{
		{"main.go", "go"},
		{"app.config.js", "js"},
		{"Makefile", ""},
		{"", ""},
		{"file.", ""},
	}
	for _, tc := range cases {
		if got := fileExt(tc.in); got != tc.want {
			t.Errorf("fileExt(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestDigitCount(t *testing.T) {
	cases := []struct {
		n    int
		want int
	}{
		{0, 1},
		{1, 1},
		{9, 1},
		{10, 2},
		{99, 2},
		{100, 3},
		{-1, 2},
		{-10, 3},
	}
	for _, tc := range cases {
		if got := digitCount(tc.n); got != tc.want {
			t.Errorf("digitCount(%d) = %d, want %d", tc.n, got, tc.want)
		}
	}
}

func TestEncodeForDataCode(t *testing.T) {
	got := encodeForDataCode("line1\nline2\nline3")
	if strings.Contains(got, "\n") {
		t.Error("encoded output should not contain newlines")
	}
	if !strings.Contains(got, "\x7f") {
		t.Error("encoded output should contain DEL characters")
	}
}

// --- Per-block theme override tests ---

func TestRenderBlock_ThemeOverrideWrapper(t *testing.T) {
	cfg := defaultCfg()
	cfg.ToolbarButtons = config.ToolbarButtonsAlways
	r := resolved()
	r.ThemeOverrideStyle = "--kz-ovl-editor-bg:#282a36;--kz-ovl-editor-fg:#f8f8f2"
	lines := []TokenLine{simpleLine("hello", "#aaa")}

	out := RenderBlock(lines, r, cfg)

	if !strings.Contains(out, `class="kazari-block kz-themed not-content"`) {
		t.Error("wrapper should carry the kz-themed class")
	}
	if !strings.Contains(out, `style="--kz-ovl-editor-bg:#282a36;--kz-ovl-editor-fg:#f8f8f2"`) {
		t.Error("wrapper should carry the inline override style")
	}
}

func TestRenderBlock_ThemeOverrideWrapper_ComposesWithDataLinesAndCollapse(t *testing.T) {
	cfg := defaultCfg()
	cfg.ToolbarButtons = config.ToolbarButtonsAlways
	cfg.DataLineCount = true
	r := resolved()
	r.ThemeOverrideStyle = "--kz-ovl-editor-bg:#282a36"
	r.CollapseThreshold = true
	r.CollapseConfig = &config.CollapsibleConfig{DefaultCollapsed: true}
	lines := []TokenLine{simpleLine("hello", "#aaa")}

	out := RenderBlock(lines, r, cfg)

	if !strings.Contains(out, `class="kazari-block kz-themed kz-collapsed not-content"`) {
		t.Errorf("wrapper classes should compose, got output start %q", out[:120])
	}
	if !strings.Contains(out, `data-lines="1"`) {
		t.Error("data-lines should still be emitted")
	}
	if !strings.Contains(out, `style="--kz-ovl-editor-bg:#282a36"`) {
		t.Error("style attribute should still be emitted")
	}
}

func TestRenderBlock_NoThemeOverride_NoThemedClass(t *testing.T) {
	cfg := defaultCfg()
	r := resolved()
	lines := []TokenLine{simpleLine("hello", "#aaa")}

	out := RenderBlock(lines, r, cfg)

	if strings.Contains(out, "kz-themed") {
		t.Error("wrapper should not carry kz-themed without an override")
	}
	if strings.Contains(out, `<div class="kazari-block" style=`) {
		t.Error("wrapper should not carry a style attribute without an override")
	}
}

func TestRenderBlock_NotContentClass_AlwaysPresent(t *testing.T) {
	cfg := defaultCfg()
	cfg.ToolbarButtons = config.ToolbarButtonsAlways
	r := resolved()
	lines := []TokenLine{simpleLine("hello", "#aaa")}

	out := RenderBlock(lines, r, cfg)

	if !strings.Contains(out, `class="kazari-block not-content"`) {
		t.Error("wrapper should always carry the not-content class")
	}
}

func TestRenderBlock_NotContentClass_ComposesWithOtherClasses(t *testing.T) {
	cfg := defaultCfg()
	cfg.ToolbarButtons = config.ToolbarButtonsAlways
	r := resolved()
	r.ThemeOverrideStyle = "--kz-ovl-editor-bg:#282a36"
	r.CollapseThreshold = true
	r.CollapseConfig = &config.CollapsibleConfig{DefaultCollapsed: true}
	lines := []TokenLine{simpleLine("hello", "#aaa")}

	out := RenderBlock(lines, r, cfg)

	if !strings.Contains(out, `class="kazari-block kz-themed kz-collapsed not-content"`) {
		t.Errorf("wrapper classes should compose in order, got output start %q", out[:150])
	}
}

func TestBuildTokenStyle_PrefersResolvedMarkerBGs(t *testing.T) {
	cfg := defaultCfg()
	cfg.MinContrast = 5.5
	cfg.LightMarkerBGs = &config.MarkerEffectiveBGs{Mark: "#ffffff", Ins: "#ffffff", Del: "#ffffff"}

	baseResolved := resolved()
	overrideResolved := resolved()
	overrideResolved.LightMarkerBGs = &config.MarkerEffectiveBGs{Mark: "#000000", Ins: "#000000", Del: "#000000"}

	mark := &lineMark{kind: config.MarkerMark}
	tok := MergedToken{Content: "x", LightColor: "#888888"}

	pageStyle := buildTokenStyle(tok, &lineContext{
		resolved: baseResolved, cfg: cfg, contrastCache: map[string]string{},
	}, mark)
	overrideStyle := buildTokenStyle(tok, &lineContext{
		resolved: overrideResolved, cfg: cfg, contrastCache: map[string]string{},
	}, mark)

	if pageStyle == overrideStyle {
		t.Errorf("contrast adjustment should differ between page and override marker backgrounds, both produced %q", pageStyle)
	}
}

// --- Theme toggle button ---

func TestRenderBlock_ThemeToggleButton(t *testing.T) {
	cfg := defaultCfg()
	cfg.ThemeToggle = true
	r := resolved()
	lines := []TokenLine{simpleLine("hello", "#aaa")}

	out := RenderBlock(lines, r, cfg)

	if !strings.Contains(out, "kz-theme-toggle-btn") {
		t.Error("expected theme toggle button when ThemeToggle is enabled")
	}
	if !strings.Contains(out, `data-kz-dark-selector=".dark"`) {
		t.Error("expected data-kz-dark-selector attribute on toggle button")
	}
	if !strings.Contains(out, `data-kz-dark-mode="selector"`) {
		t.Error("expected data-kz-dark-mode attribute on toggle button")
	}
	if !strings.Contains(out, "kz-theme-toggle-light-icon") {
		t.Error("expected light icon SVG in toggle button")
	}
	if !strings.Contains(out, "kz-theme-toggle-dark-icon") {
		t.Error("expected dark icon SVG in toggle button")
	}
}

func TestRenderBlock_ThemeToggleButton_Disabled(t *testing.T) {
	cfg := defaultCfg()
	cfg.ThemeToggle = false
	r := resolved()
	lines := []TokenLine{simpleLine("hello", "#aaa")}

	out := RenderBlock(lines, r, cfg)

	if strings.Contains(out, "kz-theme-toggle-btn") {
		t.Error("should not contain theme toggle button when ThemeToggle is disabled")
	}
}

func TestRenderBlock_ThemeToggleButton_NoDarkTheme(t *testing.T) {
	cfg := defaultCfg()
	cfg.ThemeToggle = true
	cfg.DarkTheme = ""
	r := resolved()
	lines := []TokenLine{simpleLine("hello", "#aaa")}

	out := RenderBlock(lines, r, cfg)

	if strings.Contains(out, "kz-theme-toggle-btn") {
		t.Error("should not contain theme toggle button when no dark theme")
	}
}

func TestRenderBlock_ThemeToggle_BlockID(t *testing.T) {
	cfg := defaultCfg()
	cfg.ThemeToggle = true
	r := resolved()
	r.RawCode = "hello world"
	lines := []TokenLine{simpleLine("hello world", "#aaa")}

	out := RenderBlock(lines, r, cfg)

	if !strings.Contains(out, "data-kz-id=") {
		t.Error("expected data-kz-id attribute when ThemeToggle is enabled")
	}
}

func TestRenderBlock_ThemeToggle_NoBlockID_WhenDisabled(t *testing.T) {
	cfg := defaultCfg()
	cfg.ThemeToggle = false
	r := resolved()
	lines := []TokenLine{simpleLine("hello", "#aaa")}

	out := RenderBlock(lines, r, cfg)

	if strings.Contains(out, "data-kz-id=") {
		t.Error("should not have data-kz-id when ThemeToggle is disabled")
	}
}

func TestRenderBlock_ThemeToggle_MediaQueryMode(t *testing.T) {
	cfg := defaultCfg()
	cfg.ThemeToggle = true
	cfg.DarkMode.Kind = config.DarkModeMediaQueryKind
	r := resolved()
	lines := []TokenLine{simpleLine("hello", "#aaa")}

	out := RenderBlock(lines, r, cfg)

	if !strings.Contains(out, `data-kz-dark-mode="media"`) {
		t.Error("expected data-kz-dark-mode=media for media query strategy")
	}
}

func TestRenderBlock_ThemeToggle_TerminalFrame(t *testing.T) {
	cfg := defaultCfg()
	cfg.ThemeToggle = true
	r := resolved()
	r.Frame = config.FrameTerminal
	lines := []TokenLine{simpleLine("$ echo hi", "#aaa")}

	out := RenderBlock(lines, r, cfg)

	if !strings.Contains(out, "kz-theme-toggle-btn") {
		t.Error("expected theme toggle button in terminal frame")
	}
}

func TestBlockID_Deterministic(t *testing.T) {
	a := blockID("hello world")
	b := blockID("hello world")
	if a != b {
		t.Error("blockID should be deterministic")
	}
	c := blockID("different code")
	if a == c {
		t.Error("blockID should differ for different content")
	}
}

// --- Title bar and hover buttons ---

func TestRenderBlock_TitleBar(t *testing.T) {
	tests := []struct {
		name     string
		mode     int
		frame    int
		title    string
		wantsBar bool
	}{
		{"always without title", config.TitleBarAlways, config.FrameCode, "", true},
		{"auto without title", config.TitleBarAuto, config.FrameCode, "", false},
		{"auto with title", config.TitleBarAuto, config.FrameCode, "main.go", true},
		{"auto terminal without title", config.TitleBarAuto, config.FrameTerminal, "", true},
		{"never with title", config.TitleBarNever, config.FrameCode, "main.go", false},
		{"never terminal", config.TitleBarNever, config.FrameTerminal, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := resolved()
			r.TitleBar, r.Frame, r.Title = tt.mode, tt.frame, tt.title
			out := RenderBlock([]TokenLine{simpleLine("hello", "#aaa")}, r, defaultCfg())
			if got := !strings.Contains(out, "kz-no-bar"); got != tt.wantsBar {
				t.Errorf("title bar shown = %v, want %v", got, tt.wantsBar)
			}
			if tt.title != "" && !strings.Contains(out, `<span class="kz-title">main.go</span>`) {
				t.Error("the title should stay when the bar is hidden")
			}
			if tt.frame == config.FrameTerminal && !strings.Contains(out, "kz-terminal-dots") {
				t.Error("the terminal dots should stay when the bar is hidden")
			}
		})
	}
}

func TestRenderBlock_TitleBar_FrameNone(t *testing.T) {
	for _, mode := range []int{config.TitleBarAlways, config.TitleBarAuto, config.TitleBarNever} {
		r := resolved()
		r.Lang = "bash"
		r.Title = "setup.sh"
		r.Frame = config.FrameNone
		r.TitleBar = mode
		out := RenderBlock([]TokenLine{simpleLine("hello", "#aaa")}, r, defaultCfg())
		if !strings.Contains(out, "kz-no-bar") {
			t.Errorf("title bar mode %d: frame none should never have a bar", mode)
		}
		if !strings.Contains(out, `<span class="kz-title">setup.sh</span>`) {
			t.Errorf("title bar mode %d: the title should stay", mode)
		}
		if strings.Contains(out, "kz-terminal") {
			t.Errorf("title bar mode %d: frame none should have no terminal header", mode)
		}
	}
}

func TestRenderBlock_FrameNone_Float(t *testing.T) {
	r := resolved()
	r.Frame = config.FrameNone
	r.Lang = ""
	if !strings.Contains(RenderBlock([]TokenLine{simpleLine("hello", "#aaa")}, r, defaultCfg()), "kz-toolbar-float") {
		t.Error("frame none without a label or title should float its buttons")
	}
}

func TestRenderBlock_FrameNone_CollapsedWithOutput(t *testing.T) {
	r := resolved()
	r.Frame = config.FrameNone
	r.CollapseThreshold = true
	r.OutputText = "done"
	out := RenderBlock([]TokenLine{simpleLine("hello", "#aaa")}, r, defaultCfg())
	last := -1
	for _, part := range []string{"kz-collapse-toggle", "kz-collapse-content", "kz-collapse-bar", "kz-output", "</figure>"} {
		at := strings.Index(out, part)
		if at <= last {
			t.Errorf("%q is missing or out of order", part)
		}
		last = at
	}
}

func TestRenderBlock_KeepsFrameClass(t *testing.T) {
	for _, frame := range []int{config.FrameCode, config.FrameTerminal} {
		r := resolved()
		r.Frame = frame
		r.TitleBar = config.TitleBarNever
		if strings.Contains(RenderBlock([]TokenLine{simpleLine("hello", "#aaa")}, r, defaultCfg()), "kz-no-frame") {
			t.Error("titleBar=never should keep the frame")
		}
	}
}

func TestRenderBlock_ToolbarFloat(t *testing.T) {
	lines := []TokenLine{simpleLine("hello", "#aaa")}
	r := resolved()
	r.TitleBar = config.TitleBarAuto
	if strings.Contains(RenderBlock(lines, r, defaultCfg()), "kz-toolbar-float") {
		t.Error("a block with a language label should keep its label row")
	}
	r.Lang = ""
	if !strings.Contains(RenderBlock(lines, r, defaultCfg()), "kz-toolbar-float") {
		t.Error("a block without a label or title should float its buttons")
	}
	r.TitleBar = config.TitleBarAlways
	if strings.Contains(RenderBlock(lines, r, defaultCfg()), "kz-toolbar-float") {
		t.Error("buttons should not float while the title bar is shown")
	}
}

func TestRenderBlock_HoverButtons(t *testing.T) {
	cfg := defaultCfg()
	cfg.ToolbarButtons = config.ToolbarButtonsHover
	for _, frame := range []int{config.FrameCode, config.FrameTerminal} {
		r := resolved()
		r.Frame = frame
		r.CollapseThreshold = frame == config.FrameCode
		out := RenderBlock([]TokenLine{simpleLine("hello", "#aaa")}, r, cfg)

		if !strings.Contains(out, "kz-hover-buttons") {
			t.Error("missing hover class on the wrapper")
		}
		_, more, found := strings.Cut(out, `<div class="kz-toolbar-more">`)
		if !found {
			t.Fatal("missing group for the hidden buttons")
		}
		wrap, fullscreen := strings.Index(more, "kz-wrap-btn"), strings.Index(more, "kz-fs-btn")
		copyButton := strings.Index(more, "kz-copy-btn")
		if wrap < 0 || fullscreen < wrap || copyButton < fullscreen {
			t.Error("copy should follow the group that holds the other buttons")
		}
		if r.CollapseThreshold {
			if toggle := strings.Index(more, "kz-collapse-toggle"); toggle < 0 || toggle > copyButton {
				t.Error("the collapse toggle should join the hidden buttons")
			}
		}
	}
}

func TestRenderBlock_HoverButtons_CopyOnly(t *testing.T) {
	cfg := defaultCfg()
	cfg.ToolbarButtons = config.ToolbarButtonsHover
	cfg.WrapButton, cfg.FullscreenButton = false, false
	out := RenderBlock([]TokenLine{simpleLine("hello", "#aaa")}, resolved(), cfg)
	if strings.Contains(out, "kz-toolbar-more") {
		t.Error("no group is needed when copy is the only button")
	}
	if !strings.Contains(out, "kz-copy-btn") {
		t.Error("missing copy button")
	}
}

func TestRenderBlock_ClassicToolbar(t *testing.T) {
	cfg := defaultCfg()
	cfg.TitleBar = config.TitleBarAlways
	cfg.ToolbarButtons = config.ToolbarButtonsAlways
	for _, tt := range []struct {
		frame     int
		container string
	}{
		{config.FrameCode, "kz-toolbar-right"},
		{config.FrameTerminal, "kz-terminal-actions"},
	} {
		frame := tt.frame
		r := cfg.Resolve("go", &config.BlockOptions{Frame: &frame})
		out := RenderBlock([]TokenLine{simpleLine("hello", "#aaa")}, r, cfg)
		for _, unwanted := range []string{"kz-no-bar", "kz-toolbar-float", "kz-hover-buttons", "kz-toolbar-more"} {
			if strings.Contains(out, unwanted) {
				t.Errorf("classic output should not contain %q", unwanted)
			}
		}
		if !strings.Contains(out, `<div class="`+tt.container+`"><button class="kz-copy-btn"`) {
			t.Errorf("copy should come first in %s", tt.container)
		}
	}
}

// --- Copy only blocks ---

func TestRenderBlock_CopyOnly(t *testing.T) {
	unwanted := []string{
		"kz-lang", "kz-toolbar-more", "kz-wrap-btn", "kz-fs-btn", "kz-font-controls",
		"kz-ln-btn", "kz-theme-toggle-btn", "kz-collapse-toggle",
	}
	for _, buttons := range []int{config.ToolbarButtonsHover, config.ToolbarButtonsAlways} {
		for _, frame := range []int{config.FrameCode, config.FrameTerminal, config.FrameNone} {
			for _, title := range []string{"", "main.go"} {
				cfg := defaultCfg()
				cfg.ToolbarButtons = buttons
				cfg.LineNumbersButton, cfg.ThemeToggle, cfg.DarkTheme = true, true, "dark"
				cfg.FileIcons, cfg.LangIconMode = true, config.LangIconAndText
				r := resolved()
				r.CopyOnly, r.Frame, r.Title, r.TitleBar = true, frame, title, config.TitleBarAuto
				r.LineNumbers, r.CollapseThreshold, r.OutputText = true, true, "done"
				out := RenderBlock([]TokenLine{simpleLine("hello", "#aaa")}, r, cfg)

				for _, class := range unwanted {
					if strings.Contains(out, class) {
						t.Errorf("buttons %d, frame %d, title %q: unexpected %q", buttons, frame, title, class)
					}
				}
				wants := []string{"kz-copy-btn", `data-lang="go"`, "kz-collapse-bar", "kz-output", "kz-ln"}
				if title != "" {
					wants = append(wants, `<span class="kz-title">main.go</span>`)
					if frame != config.FrameTerminal {
						wants = append(wants, "kz-file-icon")
					}
				}
				if frame == config.FrameTerminal {
					wants = append(wants, "kz-terminal-dots")
				}
				for _, want := range wants {
					if !strings.Contains(out, want) {
						t.Errorf("buttons %d, frame %d, title %q: missing %q", buttons, frame, title, want)
					}
				}
				wantFloat := title == "" && frame != config.FrameTerminal
				if got := strings.Contains(out, "kz-toolbar-float"); got != wantFloat {
					t.Errorf("buttons %d, frame %d, title %q: float = %v, want %v", buttons, frame, title, got, wantFloat)
				}
			}
		}
	}
}

func TestRenderBlock_CopyOnly_TitleBarAlways(t *testing.T) {
	r := resolved()
	r.CopyOnly, r.TitleBar = true, config.TitleBarAlways
	out := RenderBlock([]TokenLine{simpleLine("hello", "#aaa")}, r, defaultCfg())
	want := `<div class="kz-toolbar"><div class="kz-toolbar-left"></div><div class="kz-toolbar-right"><button class="kz-copy-btn"`
	if strings.Contains(out, "kz-no-bar") || !strings.Contains(out, want) {
		t.Errorf("the bar should stay with only the copy button: %s", out)
	}
}

func TestRenderBlock_CopyOnly_CopyButtonOff(t *testing.T) {
	cfg := defaultCfg()
	cfg.CopyButton = false
	for _, frame := range []int{config.FrameCode, config.FrameTerminal, config.FrameNone} {
		r := resolved()
		r.CopyOnly, r.Frame = true, frame
		out := RenderBlock([]TokenLine{simpleLine("hello", "#aaa")}, r, cfg)
		for _, class := range []string{"<button", "kz-terminal-actions", "kz-toolbar-more"} {
			if strings.Contains(out, class) {
				t.Errorf("frame %d: unexpected %q", frame, class)
			}
		}
	}
}

// --- Line numbers button ---

func TestRenderBlock_LineNumbersButton(t *testing.T) {
	tests := []struct {
		name        string
		enabled     bool
		lineNumbers bool
		frame       int
		wantsButton bool
	}{
		{"editor", true, true, config.FrameCode, true},
		{"terminal", true, true, config.FrameTerminal, true},
		{"option off", false, true, config.FrameCode, false},
		{"option off in terminal", false, true, config.FrameTerminal, false},
		{"block without numbers", true, false, config.FrameCode, false},
		{"terminal without numbers", true, false, config.FrameTerminal, false},
		{"frame none", true, true, config.FrameNone, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := defaultCfg()
			cfg.LineNumbersButton = tt.enabled
			r := resolved()
			r.LineNumbers, r.Frame = tt.lineNumbers, tt.frame
			out := RenderBlock([]TokenLine{simpleLine("hello", "#aaa")}, r, cfg)
			if got := strings.Contains(out, "kz-ln-btn"); got != tt.wantsButton {
				t.Errorf("button rendered = %v, want %v", got, tt.wantsButton)
			}
		})
	}
}

func TestRenderBlock_LineNumbersButton_Markup(t *testing.T) {
	cfg := defaultCfg()
	cfg.LineNumbersButton = true
	cfg.UIStrings = locale.Resolve("en-US", map[string]string{"lineNumbers.show": `Show "all"`})
	r := resolved()
	r.LineNumbers = true
	out := RenderBlock([]TokenLine{simpleLine("hello", "#aaa")}, r, cfg)

	want := `<button class="kz-ln-btn" aria-label="Hide line numbers" data-tooltip="Hide line numbers" data-hide="Hide line numbers" data-show="Show &#34;all&#34;">` + lineNumbersSVG + `</button>`
	if !strings.Contains(out, want) {
		t.Errorf("missing button markup %q in %s", want, out)
	}
	if strings.Contains(out, "kz-hide-ln") {
		t.Error("line numbers should start visible")
	}
}

func TestRenderBlock_LineNumbersButton_Position(t *testing.T) {
	for _, mode := range []int{config.ToolbarButtonsHover, config.ToolbarButtonsAlways} {
		for _, frame := range []int{config.FrameCode, config.FrameTerminal} {
			cfg := defaultCfg()
			cfg.LineNumbersButton = true
			cfg.ToolbarButtons = mode
			r := resolved()
			r.LineNumbers, r.Frame = true, frame
			out := RenderBlock([]TokenLine{simpleLine("hello", "#aaa")}, r, cfg)

			if !strings.Contains(out, wrapOffSVG+`</button><button class="kz-ln-btn"`) {
				t.Errorf("mode %d, frame %d: button should directly follow the wrap button", mode, frame)
			}
			if mode != config.ToolbarButtonsHover {
				continue
			}
			more := strings.Index(out, `<div class="kz-toolbar-more">`)
			button, copyButton := strings.Index(out, "kz-ln-btn"), strings.Index(out, "kz-copy-btn")
			if more < 0 || button < more || copyButton < button {
				t.Errorf("frame %d: button should sit in the hover group, before copy", frame)
			}
		}
	}
}

func TestRenderBlock_LineNumbersButton_OnlyTerminalButton(t *testing.T) {
	cfg := defaultCfg()
	cfg.CopyButton, cfg.WrapButton, cfg.FullscreenButton = false, false, false
	cfg.LineNumbersButton = true
	r := resolved()
	r.Frame = config.FrameTerminal
	lines := []TokenLine{simpleLine("hello", "#aaa")}

	r.LineNumbers = true
	out := RenderBlock(lines, r, cfg)
	if !strings.Contains(out, `<div class="kz-terminal-actions"><div class="kz-toolbar-more"><button class="kz-ln-btn"`) {
		t.Error("the terminal header should hold the button when no other button is enabled")
	}

	r.LineNumbers = false
	if strings.Contains(RenderBlock(lines, r, cfg), "kz-terminal-actions") {
		t.Error("a terminal without any button should not have an actions container")
	}
}

func TestRenderBlock_ScrollLabel(t *testing.T) {
	cfg := defaultCfg()
	cfg.OutputPanel = true
	for _, tt := range []struct{ title, lang, want string }{
		{`a "b".go`, "go", "a &#34;b&#34;.go, scrollable"},
		{"", "go", "Go, scrollable"},
		{"", "", "Code, scrollable"},
	} {
		r := resolved()
		r.Title, r.Lang, r.OutputText = tt.title, tt.lang, "done"
		out := RenderBlock([]TokenLine{simpleLine("x", "#000000")}, r, cfg)
		if want := `data-language="` + tt.lang + `" data-kz-scroll-label="` + tt.want + `">`; !strings.Contains(out, want) {
			t.Errorf("missing %s in %s", want, out)
		}
		if want := `<pre class="kz-output-pre" data-kz-scroll-label="Output, scrollable">`; !strings.Contains(out, want) {
			t.Errorf("missing %s in %s", want, out)
		}
		if strings.Contains(out, "tabindex") {
			t.Errorf("only the script may add a tab stop: %s", out)
		}
	}
}
