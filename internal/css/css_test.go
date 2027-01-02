package css

import (
	"regexp"
	"strings"
	"testing"

	"github.com/frostybee/kazari/internal/config"
	"github.com/frostybee/kazari/internal/theme"
)

func defaultCfg() *config.Config {
	return config.DefaultConfig()
}

func colors() (theme.ThemeColors, theme.ThemeColors) {
	light := theme.ThemeColors{EditorBG: "#ffffff", EditorFG: "#24292f"}
	dark := theme.ThemeColors{EditorBG: "#24292f", EditorFG: "#e6edf3"}
	return light, dark
}

func TestGenerate_BaseCSS(t *testing.T) {
	cfg := defaultCfg()
	light, dark := colors()
	out := Generate(cfg, light, dark)

	for _, sel := range []string{".kazari-block", ".kz-line"} {
		if !strings.Contains(out, sel) {
			t.Errorf("expected base selector %q in output", sel)
		}
	}
}

func TestGenerate_LineNumbersCSS(t *testing.T) {
	cfg := defaultCfg()
	light, dark := colors()
	out := Generate(cfg, light, dark)

	if !strings.Contains(out, ".kz-ln") {
		t.Error("expected line number CSS (.kz-ln) in output")
	}
}

func TestGenerate_MarkersCSS(t *testing.T) {
	cfg := defaultCfg()
	light, dark := colors()
	out := Generate(cfg, light, dark)

	if !strings.Contains(out, ".kz-line.mark") {
		t.Error("expected markers CSS in output")
	}
	if !strings.Contains(out, ".kz-line.ins") {
		t.Error("expected ins marker CSS in output")
	}
}

func TestGenerate_FocusCSS(t *testing.T) {
	cfg := defaultCfg()
	light, dark := colors()
	out := Generate(cfg, light, dark)

	if !strings.Contains(out, "has-focus") {
		t.Error("expected focus CSS in output")
	}
}

func TestGenerate_CollapsibleAlwaysIncluded(t *testing.T) {
	// A meta string collapse={ranges} token renders kz-section markup on
	// any engine, so the collapse stylesheet is never gated on the
	// Collapsible config.
	cfg := defaultCfg()
	light, dark := colors()
	out := Generate(cfg, light, dark)

	if !strings.Contains(out, "kz-collapse-gradient") {
		t.Error("collapsible CSS must be included when Collapsible is nil")
	}

	cfg.Collapsible = &config.CollapsibleConfig{LineThreshold: 10}
	out = Generate(cfg, light, dark)
	if !strings.Contains(out, "kz-collapse-gradient") {
		t.Error("collapsible CSS must be included when Collapsible is set")
	}
}

func TestGenerate_CodeGroupsConditional(t *testing.T) {
	cfg := defaultCfg()
	light, dark := colors()
	out := Generate(cfg, light, dark)

	if strings.Contains(out, "kz-group-tabs") {
		t.Error("code group CSS should not be included when CodeGroups is false")
	}

	cfg.CodeGroups = true
	out = Generate(cfg, light, dark)
	if !strings.Contains(out, "kz-group-tabs") {
		t.Error("code group CSS should be included when CodeGroups is true")
	}
}

func TestGenerate_FileIconsConditional(t *testing.T) {
	cfg := defaultCfg()
	light, dark := colors()

	cfg.FileIcons = false
	out := Generate(cfg, light, dark)
	if strings.Contains(out, "kz-file-icon") {
		t.Error("file icon CSS should not be included when FileIcons is false")
	}

	cfg.FileIcons = true
	out = Generate(cfg, light, dark)
	if !strings.Contains(out, "kz-file-icon") {
		t.Error("file icon CSS should be included when FileIcons is true")
	}
}

func TestGenerate_TerminalDotsColored(t *testing.T) {
	cfg := defaultCfg()
	cfg.TerminalDotStyle = config.DotsColored
	light, dark := colors()
	out := Generate(cfg, light, dark)

	if !strings.Contains(out, "kz-terminal-dots") {
		t.Error("expected terminal dots CSS")
	}
}

func TestGenerate_TerminalDotsMinimal(t *testing.T) {
	cfg := defaultCfg()
	cfg.TerminalDotStyle = config.DotsMinimal
	light, dark := colors()
	out := Generate(cfg, light, dark)

	if !strings.Contains(out, "kz-dots-minimal") {
		t.Error("expected minimal dots CSS")
	}
}

func TestGenerate_CopyButtonCSS(t *testing.T) {
	cfg := defaultCfg()
	light, dark := colors()
	out := Generate(cfg, light, dark)

	if !strings.Contains(out, "kz-copy-btn") {
		t.Error("expected copy button CSS")
	}
}

func TestGenerate_FullscreenCSS(t *testing.T) {
	cfg := defaultCfg()
	light, dark := colors()
	out := Generate(cfg, light, dark)

	if !strings.Contains(out, "kz-fs-btn") {
		t.Error("expected fullscreen button CSS")
	}
}

func TestGenerate_ThemeVariables(t *testing.T) {
	cfg := defaultCfg()
	light, dark := colors()
	out := Generate(cfg, light, dark)

	if !strings.Contains(out, "--kz-") {
		t.Error("expected --kz- CSS variables in output")
	}
	if !strings.Contains(out, ":root") {
		t.Error("expected :root selector for theme variables")
	}
}

func TestGenerate_CustomCSSRoot(t *testing.T) {
	cfg := defaultCfg()
	cfg.ThemeCSSRoot = ".my-scope"
	light, dark := colors()
	out := Generate(cfg, light, dark)

	if !strings.Contains(out, ".my-scope") {
		t.Error("expected custom CSS root .my-scope")
	}
}

func TestGenerate_CascadeLayer(t *testing.T) {
	cfg := defaultCfg()
	cfg.CascadeLayer = "kazari"
	light, dark := colors()
	out := Generate(cfg, light, dark)

	if !strings.Contains(out, "@layer kazari") {
		t.Error("expected @layer kazari wrapper in output")
	}
}

func TestGenerate_MinifyReducesSize(t *testing.T) {
	cfg := defaultCfg()
	light, dark := colors()
	cfg.Minify = false
	unminified := Generate(cfg, light, dark)

	cfg.Minify = true
	minified := Generate(cfg, light, dark)

	if len(minified) >= len(unminified) {
		t.Errorf("minified (%d bytes) should be shorter than unminified (%d bytes)", len(minified), len(unminified))
	}
}

func TestGenerate_StyleResetConditional(t *testing.T) {
	light, dark := colors()

	cfgOff := defaultCfg()
	cfgOff.StyleReset = false
	out := Generate(cfgOff, light, dark)
	if strings.Contains(out, "all: revert") {
		t.Error("style reset should not be included when StyleReset is false")
	}

	cfgOn := defaultCfg()
	cfgOn.StyleReset = true
	out = Generate(cfgOn, light, dark)
	if !strings.Contains(out, "all:") {
		t.Errorf("style reset should be included when StyleReset is true, output length: %d", len(out))
	}
}

// ruleBodies returns the declarations of every rule that ends its selector
// list with this selector.
func ruleBodies(css, selector string) string {
	var bodies strings.Builder
	for _, part := range strings.Split(css, "\n"+selector+" {")[1:] {
		body, _, _ := strings.Cut(part, "}")
		bodies.WriteString(body)
	}
	return bodies.String()
}

func TestGenerate_BarsHaveCodeBackdrop(t *testing.T) {
	cfg := defaultCfg()
	cfg.Minify = false
	cfg.OutputPanel = true
	light, dark := colors()
	out := strings.ReplaceAll(Generate(cfg, light, dark), "\r\n", "\n")

	const terminalBG = "background: var(--kz-terminal-bg, var(--kz-editor-bg));"
	tests := []struct{ selector, want string }{
		{".kazari-block .frame", "background: var(--kz-editor-bg);"},
		{".kazari-block .frame.is-terminal", terminalBG},
		{".kazari-block .frame.is-terminal pre", terminalBG},
		{".kazari-block .kz-no-bar .kz-terminal-header", terminalBG},
		{".kazari-block .kz-toolbar", "background: var(--kz-toolbar-bg);"},
		{".kazari-block .kz-terminal-header", "background: var(--kz-terminal-titlebar-bg, var(--kz-toolbar-bg));"},
	}
	for _, tt := range tests {
		if body := ruleBodies(out, tt.selector); !strings.Contains(body, tt.want) {
			t.Errorf("rule %q should contain %q, got:%s", tt.selector, tt.want, body)
		}
	}
}

// Defaults defined on :root would resolve there, so a terminal with its own
// theme would inherit the colors of the page theme.
func TestGenerate_TerminalDefaultsNotOnRoot(t *testing.T) {
	light, dark := colors()
	out := Generate(defaultCfg(), light, dark)
	for _, name := range []string{"--kz-terminal-bg:", "--kz-terminal-titlebar-bg:"} {
		if strings.Contains(out, name) {
			t.Errorf("%s should be a fallback where it is used, not a root default", name)
		}
	}
}

func TestGenerateThemeOnly_NoStructural(t *testing.T) {
	cfg := defaultCfg()
	light, dark := colors()
	out := GenerateThemeOnly(cfg, light, dark)

	if !strings.Contains(out, "--kz-editor-bg") {
		t.Error("ThemeOnly should contain theme variables")
	}
	if strings.Contains(out, ".kz-toolbar") {
		t.Error("ThemeOnly should not contain structural CSS")
	}
	if strings.Contains(out, ".kz-copy-btn") {
		t.Error("ThemeOnly should not contain structural CSS selectors")
	}
	if strings.Contains(out, "grid-template") {
		t.Error("ThemeOnly should not contain layout CSS")
	}
}

func TestGenerate_ToolbarModesAlwaysIncluded(t *testing.T) {
	light, dark := colors()
	out := Generate(defaultCfg(), light, dark)
	for _, want := range []string{".kz-no-bar", ".kz-no-frame", ".kz-hover-buttons", ".kz-toolbar-more"} {
		if !strings.Contains(out, want) {
			t.Errorf("CSS should always contain %q", want)
		}
	}
}

func TestGenerate_LineNumbersButtonConditional(t *testing.T) {
	light, dark := colors()
	cfg := defaultCfg()
	out := Generate(cfg, light, dark)
	if strings.Contains(out, ".kz-ln-btn") || strings.Contains(out, ".kz-hide-ln") {
		t.Error("line numbers button CSS should be excluded by default")
	}

	cfg.LineNumbersButton = true
	out = Generate(cfg, light, dark)
	for _, want := range []string{".kazari-block .kz-ln-btn", ".kazari-block.kz-hide-ln .kz-gutter"} {
		if !strings.Contains(out, want) {
			t.Errorf("CSS should contain %q when LineNumbersButton is true", want)
		}
	}
}

// These rules only show their effect in a browser, so this guards against
// losing them by accident.
func TestGenerate_DisplayFixRules(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.CodeGroups = true
	cfg.FileIcons = true
	cfg.Minify = false
	css := Generate(cfg, theme.ThemeColors{EditorBG: "#ffffff", EditorFG: "#111111"}, theme.ThemeColors{EditorBG: "#000000", EditorFG: "#eeeeee"})
	for name, want := range map[string]string{
		"group tab color":        "color: var(--kz-group-tab-fg, var(--kz-editor-fg));",
		"inline marker color":    "color: inherit;",
		"icon grows for emoji":   "min-width: min-content;",
		"icon keeps its size":    "box-sizing: content-box !important;",
		"collapse bar corners":   ".kazari-block .kz-collapse-bar:has(~ .kz-output)",
		"closed bar has no row":  ".kazari-block.kz-collapsed .kz-collapse-bar {\n    align-items: flex-end;\n    height: 0;",
		"solid expand button":    "linear-gradient(var(--kz-collapse-btn-bg) 0 0), var(--kz-collapse-gradient-end)",
		"tooltip stays on page":  ".kz-toolbar-right > [data-tooltip]:last-of-type::after",
		"terminal title padding": "padding-inline: 0.5rem;",
		"fade above scrollbar":   "bottom: var(--kz-code-padding-block);",
		"icon centers an emoji":  ".kazari-block .kz-file-icon {\n  display: inline-flex;\n  align-items: center;",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("%s: missing %q", name, want)
		}
	}
	if strings.Contains(css, "--kz-group-tab-fg: inherit") {
		t.Error("the tab color default would block the fallback")
	}
}

// The generated CSS sits in a cascade layer, so a page's own
// `* { box-sizing: border-box }` wins over a normal declaration.
func TestStatic_LineNumberWidthSurvivesBorderBoxReset(t *testing.T) {
	for _, selector := range []string{".kazari-block .kz-gutter {", ".kazari-block .kz-gutter .kz-ln {"} {
		_, rule, _ := strings.Cut(readCSS("line-numbers.css"), selector)
		rule, _, _ = strings.Cut(rule, "}")
		if !strings.Contains(rule, "box-sizing: content-box !important;") {
			t.Errorf("a page reset can shrink %s %s", selector, rule)
		}
	}
}

// The tabs wrapper is a .kazari-block that is never collapsed itself, so it
// must not open the collapsed blocks inside it.
func TestGenerate_CodeGroupDoesNotOpenCollapsedBlocks(t *testing.T) {
	light, dark := colors()
	out := Generate(defaultCfg(), light, dark)
	if strings.Contains(out, ".kazari-block:not(.kz-collapsed) ") {
		t.Error("rules for open blocks must leave out .kz-group")
	}
}

func TestStatic_OpenSectionKeepsItsSummary(t *testing.T) {
	css := readCSS("collapsible.css")
	screen, print, ok := strings.Cut(css, "@media print")
	if !ok {
		t.Fatal("no print rules")
	}
	if regexp.MustCompile(`\[open\] > summary \{\s*display: none`).MatchString(screen) {
		t.Error("an open section must keep the row that closes it")
	}
	if !strings.Contains(print, "details.kz-section[open] > summary") {
		t.Error("print should leave the row of an open section out")
	}
	// display: none would leave the open summary without a name.
	text := regexp.MustCompile(`details\[open\][^{]*\.text \{([^}]*)\}`).FindStringSubmatch(screen)
	if text == nil || strings.Contains(text[1], "display") || !strings.Contains(text[1], "clip-path: inset(50%)") {
		t.Errorf("the summary text should only be hidden visually, got %q", text)
	}
}

func TestStatic_LabelBadgeIsSolid(t *testing.T) {
	css := readCSS("markers.css")
	for _, want := range []string{
		"--cs-label-accent: var(--kz-mark-border);",
		"--cs-label-accent: var(--kz-ins-border);",
		"--cs-label-accent: var(--kz-del-border);",
		"background: rgb(from var(--cs-label-accent) r g b / 1);",
		"color: var(--kz-label-fg, oklch(from var(--cs-label-accent)",
		"color: var(--kz-ins-indicator-color, var(--kz-ins-indicator-auto));",
		"color: var(--kz-del-indicator-color, var(--kz-del-indicator-auto));",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("missing %q", want)
		}
	}
}

func TestStatic_CodeAreaHasFocusRing(t *testing.T) {
	if !strings.Contains(readCSS("base.css"), ".kazari-block pre:focus-visible {\n  outline: 2px solid var(--kz-focus-ring, currentColor);\n  outline-offset: -2px;") {
		t.Error("a focused code area should have a ring that nothing clips")
	}
}
