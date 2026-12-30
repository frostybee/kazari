package theme

import (
	"strings"
	"testing"

	"github.com/frostybee/kazari/internal/color"
	"github.com/frostybee/kazari/internal/config"
)

func testConfig() *config.Config {
	cfg := config.DefaultConfig()
	cfg.DarkMode = config.DarkModeConfig{
		Kind:     config.DarkModeSelectorKind,
		Selector: ".dark",
	}
	return cfg
}

var lightColors = ThemeColors{EditorBG: "#ffffff", EditorFG: "#24292f"}
var darkColors = ThemeColors{EditorBG: "#1e1e1e", EditorFG: "#d4d4d4"}

// --- GenerateVars dark mode strategies ---

func TestGenerateVars_SelectorMode(t *testing.T) {
	cfg := testConfig()
	css := GenerateVars(cfg, lightColors, darkColors)

	if !strings.Contains(css, ":root {") {
		t.Error("should contain :root block")
	}
	if !strings.Contains(css, ":root.dark {") {
		t.Error("should contain :root.dark block")
	}
	if strings.Contains(css, "@media (prefers-color-scheme: dark)") {
		t.Error("selector mode should not contain media query")
	}
}

func TestGenerateVars_MediaQueryMode(t *testing.T) {
	cfg := testConfig()
	cfg.DarkMode.Kind = config.DarkModeMediaQueryKind
	css := GenerateVars(cfg, lightColors, darkColors)

	if !strings.Contains(css, "@media (prefers-color-scheme: dark)") {
		t.Error("should contain media query")
	}
	if strings.Contains(css, ":root.dark {") {
		t.Error("media query mode should not contain .dark selector")
	}
}

func TestGenerateVars_BothMode(t *testing.T) {
	cfg := testConfig()
	cfg.DarkMode.Kind = config.DarkModeBothKind
	css := GenerateVars(cfg, lightColors, darkColors)

	if !strings.Contains(css, "@media (prefers-color-scheme: dark)") {
		t.Error("should contain media query")
	}
	if !strings.Contains(css, ":root.dark {") {
		t.Error("should contain .dark selector")
	}
}

// --- Conditional features ---

func TestGenerateVars_CollapsibleEnabled(t *testing.T) {
	cfg := testConfig()
	cfg.Collapsible = &config.CollapsibleConfig{LineThreshold: 15}
	css := GenerateVars(cfg, lightColors, darkColors)

	if !strings.Contains(css, "--kz-collapse-btn-bg") {
		t.Error("should contain collapsible CSS variables")
	}
}

func TestCollapseButtonVars(t *testing.T) {
	cfg := testConfig()
	cfg.Collapsible = &config.CollapsibleConfig{LineThreshold: 15}
	for name, tc := range map[string]ThemeColors{
		"light":           {EditorBG: "#ffffff", EditorFG: "#24292f"},
		"dark":            {EditorBG: "#0d1117", EditorFG: "#e6edf3"},
		"solarized light": {EditorBG: "#fdf6e3", EditorFG: "#657b83"},
		"no text color":   {EditorBG: "#ffffff"},
	} {
		got := map[string]string{}
		for _, v := range blockOverridableVars(tc, cfg) {
			got[v.name] = v.value
		}
		fg := got["--kz-collapse-btn-fg"]
		for _, bg := range []string{"--kz-collapse-btn-bg", "--kz-collapse-btn-hover-bg"} {
			if ratio := color.GetColorContrast(fg, got[bg]); ratio < textContrast {
				t.Errorf("%s: text on %s has contrast %.2f, want at least %.1f", name, bg, ratio, textContrast)
			}
			if got[bg] == tc.EditorBG {
				t.Errorf("%s: %s should differ from the code background", name, bg)
			}
		}
	}
}

func TestGenerateVars_CollapsibleNil(t *testing.T) {
	// Collapse variable defaults ship on every engine because meta collapse
	// ranges render kz-section markup without WithCollapsible. The section
	// icon variables are the load bearing ones for that path.
	cfg := testConfig()
	cfg.Collapsible = nil
	css := GenerateVars(cfg, lightColors, darkColors)

	if !strings.Contains(css, "--kz-collapse-expand-icon") {
		t.Error("collapse section variables must be present when Collapsible is nil")
	}
	if !strings.Contains(css, "--kz-collapse-btn-bg") {
		t.Error("collapse variable defaults must be present when Collapsible is nil")
	}
}

func TestGenerateVars_CodeGroups(t *testing.T) {
	cfg := testConfig()
	cfg.CodeGroups = true
	css := GenerateVars(cfg, lightColors, darkColors)

	if !strings.Contains(css, "--kz-group-tab-bg") {
		t.Error("should contain code group CSS variables")
	}
}

func TestGenerateVars_DotsMinimal(t *testing.T) {
	cfg := testConfig()
	cfg.TerminalDotStyle = config.DotsMinimal
	css := GenerateVars(cfg, lightColors, darkColors)

	if !strings.Contains(css, "--kz-terminal-dots-opacity") {
		t.Error("should contain minimal dots CSS variables")
	}
}

// --- buildThemeVars luminance detection ---

func TestBuildThemeVars_LightBG(t *testing.T) {
	cfg := testConfig()
	vars := buildThemeVars(ThemeColors{EditorBG: "#ffffff", EditorFG: "#24292f"}, cfg)

	varMap := make(map[string]string)
	for _, v := range vars {
		varMap[v.name] = v.value
	}
	if varMap["--kz-gutter-border-color"] != "rgba(0,0,0,0.1)" {
		t.Errorf("light BG gutter border = %q, want rgba(0,0,0,0.1)", varMap["--kz-gutter-border-color"])
	}
}

func TestBuildThemeVars_DarkBG(t *testing.T) {
	cfg := testConfig()
	vars := buildThemeVars(ThemeColors{EditorBG: "#1e1e1e", EditorFG: "#d4d4d4"}, cfg)

	varMap := make(map[string]string)
	for _, v := range vars {
		varMap[v.name] = v.value
	}
	if varMap["--kz-gutter-border-color"] != "rgba(255,255,255,0.1)" {
		t.Errorf("dark BG gutter border = %q, want rgba(255,255,255,0.1)", varMap["--kz-gutter-border-color"])
	}
}

func TestBuildThemeVars_CustomLineNumberFG(t *testing.T) {
	cfg := testConfig()
	vars := buildThemeVars(ThemeColors{EditorBG: "#ffffff", EditorFG: "#24292f", LineNumberFG: "#custom"}, cfg)

	varMap := make(map[string]string)
	for _, v := range vars {
		varMap[v.name] = v.value
	}
	if varMap["--kz-ln-fg"] != "#custom" {
		t.Errorf("custom LineNumberFG should be used, got %q", varMap["--kz-ln-fg"])
	}
}

func TestBuildThemeVars_SelectionBG(t *testing.T) {
	cfg := testConfig()

	withSelection := buildThemeVars(ThemeColors{EditorBG: "#ffffff", EditorFG: "#24292f", SelectionBG: "#abc123"}, cfg)
	found := false
	for _, v := range withSelection {
		if v.name == "--kz-selection-bg" {
			found = true
			if v.value != "#abc123" {
				t.Errorf("SelectionBG = %q, want #abc123", v.value)
			}
		}
	}
	if !found {
		t.Error("should include --kz-selection-bg when set")
	}

	withoutSelection := buildThemeVars(ThemeColors{EditorBG: "#ffffff", EditorFG: "#24292f"}, cfg)
	for _, v := range withoutSelection {
		if v.name == "--kz-selection-bg" {
			t.Error("should not include --kz-selection-bg when empty")
		}
	}
}

// --- TokenSwitchingCSS ---

func TestTokenSwitchingCSS_NoDarkTheme(t *testing.T) {
	cfg := testConfig()
	cfg.DarkTheme = ""
	css := TokenSwitchingCSS(cfg)

	if !strings.Contains(css, "color: var(--sl, inherit)") {
		t.Error("should contain light color rule")
	}
	if strings.Contains(css, "var(--sd, inherit)") {
		t.Error("should not contain dark color rule when no dark theme")
	}
}

func TestTokenSwitchingCSS_SelectorMode(t *testing.T) {
	cfg := testConfig()
	css := TokenSwitchingCSS(cfg)

	if !strings.Contains(css, ".dark .kazari-block") {
		t.Error("should contain .dark selector rule")
	}
	if !strings.Contains(css, "var(--sd, inherit)") {
		t.Error("should contain dark color variable")
	}
}

func TestTokenSwitchingCSS_MediaQueryMode(t *testing.T) {
	cfg := testConfig()
	cfg.DarkMode.Kind = config.DarkModeMediaQueryKind
	css := TokenSwitchingCSS(cfg)

	if !strings.Contains(css, "@media (prefers-color-scheme: dark)") {
		t.Error("should contain media query")
	}
}

func TestTokenSwitchingCSS_BothMode(t *testing.T) {
	cfg := testConfig()
	cfg.DarkMode.Kind = config.DarkModeBothKind
	css := TokenSwitchingCSS(cfg)

	if !strings.Contains(css, "@media (prefers-color-scheme: dark)") {
		t.Error("should contain media query")
	}
	if !strings.Contains(css, ".dark .kazari-block") {
		t.Error("should contain .dark selector rule")
	}
}

// --- Per-block theme override ---

func TestBlockOverrideStyle_DualTheme(t *testing.T) {
	cfg := testConfig()
	style := BlockOverrideStyle(cfg, darkColors, lightColors)

	if !strings.Contains(style, "--kz-ovl-editor-bg:#1e1e1e") {
		t.Error("should emit light slot editor bg from the override theme")
	}
	if !strings.Contains(style, "--kz-ovl-editor-fg:#d4d4d4") {
		t.Error("should emit light slot editor fg")
	}
	if !strings.Contains(style, "--kz-ovd-editor-bg:#ffffff") {
		t.Error("should emit dark slot editor bg")
	}
	if !strings.Contains(style, "--kz-ovl-toolbar-bg:") {
		t.Error("should emit toolbar vars")
	}
	if !strings.Contains(style, "--kz-ovl-ln-fg:") {
		t.Error("should emit line number fg")
	}
	if strings.HasSuffix(style, ";") {
		t.Error("style should not end with a trailing semicolon")
	}
}

func TestBlockOverrideStyle_SingleThemeEngine(t *testing.T) {
	cfg := testConfig()
	cfg.DarkTheme = ""
	style := BlockOverrideStyle(cfg, darkColors, ThemeColors{})

	if !strings.Contains(style, "--kz-ovl-editor-bg:#1e1e1e") {
		t.Error("should emit light slot vars")
	}
	if strings.Contains(style, "--kz-ovd-") {
		t.Error("single theme engine should not emit dark slot vars")
	}
}

func TestBlockOverrideStyle_UnusableLight(t *testing.T) {
	cfg := testConfig()
	if style := BlockOverrideStyle(cfg, ThemeColors{}, darkColors); style != "" {
		t.Errorf("unusable light colors should produce empty style, got %q", style)
	}
}

func TestBlockOverrideStyle_FeatureGates(t *testing.T) {
	cfg := testConfig()
	cfg.Collapsible = nil
	cfg.ThemedScrollbars = false
	style := BlockOverrideStyle(cfg, darkColors, lightColors)
	if strings.Contains(style, "collapse-btn") || strings.Contains(style, "scrollbar-thumb") {
		t.Error("gated clusters should be absent when features are off")
	}

	cfg.Collapsible = &config.CollapsibleConfig{LineThreshold: 10}
	cfg.ThemedScrollbars = true
	style = BlockOverrideStyle(cfg, darkColors, lightColors)
	if !strings.Contains(style, "--kz-ovl-collapse-btn-fg:") {
		t.Error("collapse button vars should be present when collapsible is enabled")
	}
	if !strings.Contains(style, "--kz-ovl-scrollbar-thumb:") {
		t.Error("scrollbar vars should be present when themed scrollbars are enabled")
	}
}

func TestTokenSwitchingCSS_ThemedMapping(t *testing.T) {
	cfg := testConfig()
	css := TokenSwitchingCSS(cfg)

	if !strings.Contains(css, ".kazari-block.kz-themed { --kz-editor-bg: var(--kz-ovl-editor-bg);") {
		t.Error("should contain light kz-themed mapping rule")
	}
	if strings.Contains(css, "--kz-collapse-gradient-end") {
		t.Error("gradient end re declaration should be absent when collapsible is disabled")
	}
	if !strings.Contains(css, ".dark .kazari-block.kz-themed { --kz-editor-bg: var(--kz-ovd-editor-bg, var(--kz-ovl-editor-bg));") {
		t.Error("dark mapping should be selector scoped with ovl fallbacks")
	}

	cfg.Collapsible = &config.CollapsibleConfig{LineThreshold: 10}
	css = TokenSwitchingCSS(cfg)
	if !strings.Contains(css, "--kz-collapse-gradient-end: var(--kz-editor-bg);") {
		t.Error("light mapping must re declare the collapse gradient end when collapsible is enabled")
	}
}

func TestTokenSwitchingCSS_ThemedMapping_DarkRuleSingleLine(t *testing.T) {
	cfg := testConfig()
	rule := themedDarkRule(cfg)
	if strings.Count(rule, "\n") != 1 || !strings.HasSuffix(rule, "}\n") {
		t.Errorf("dark mapping rule must be a single line for writeScopedRules, got %q", rule)
	}
}

func TestTokenSwitchingCSS_ThemedMapping_NoDarkTheme(t *testing.T) {
	cfg := testConfig()
	cfg.DarkTheme = ""
	css := TokenSwitchingCSS(cfg)

	if !strings.Contains(css, ".kazari-block.kz-themed { --kz-editor-bg: var(--kz-ovl-editor-bg);") {
		t.Error("light mapping must be present for single theme engines")
	}
	if strings.Contains(css, "--kz-ovd-") {
		t.Error("dark mapping should be absent when no dark theme is configured")
	}
}

func TestTokenSwitchingCSS_ThemedMapping_MediaQueryMode(t *testing.T) {
	cfg := testConfig()
	cfg.DarkMode.Kind = config.DarkModeMediaQueryKind
	css := TokenSwitchingCSS(cfg)

	mediaIdx := strings.Index(css, "@media (prefers-color-scheme: dark)")
	darkMapIdx := strings.Index(css, "var(--kz-ovd-editor-bg, var(--kz-ovl-editor-bg))")
	if mediaIdx < 0 || darkMapIdx < 0 || darkMapIdx < mediaIdx {
		t.Error("dark mapping should appear inside the media query block")
	}
}

// --- Style overrides ---

func TestGenerateVars_StyleOverrides_Universal(t *testing.T) {
	cfg := testConfig()
	cfg.StyleOverrides = map[string]config.StyleValue{
		"--kz-radius": {Value: "1rem"},
	}
	css := GenerateVars(cfg, lightColors, darkColors)

	rootIdx := strings.Index(css, ":root {")
	darkIdx := strings.Index(css, ":root.dark {")
	rootBlock := css[rootIdx:darkIdx]
	darkBlock := css[darkIdx:]

	if !strings.Contains(rootBlock, "  --kz-radius: 1rem;\n") {
		t.Error("universal override should appear in :root block")
	}
	if !strings.Contains(darkBlock, "  --kz-radius: 1rem;\n") {
		t.Error("universal override should also appear in dark block to override theme vars")
	}
}

func TestGenerateVars_StyleOverrides_Themed(t *testing.T) {
	cfg := testConfig()
	cfg.StyleOverrides = map[string]config.StyleValue{
		"--kz-shadow": {Dark: "none", Light: "0 2px 8px rgba(0,0,0,0.1)"},
	}
	css := GenerateVars(cfg, lightColors, darkColors)

	rootIdx := strings.Index(css, ":root {")
	darkIdx := strings.Index(css, ":root.dark {")
	rootBlock := css[rootIdx:darkIdx]
	darkBlock := css[darkIdx:]

	if !strings.Contains(rootBlock, "  --kz-shadow: 0 2px 8px rgba(0,0,0,0.1);\n") {
		t.Error("themed override should emit light value in :root block")
	}
	if !strings.Contains(darkBlock, "  --kz-shadow: none;\n") {
		t.Error("themed override should emit dark value in dark block")
	}
}

func TestGenerateVars_StyleOverrides_Empty(t *testing.T) {
	cfg := testConfig()
	cssWithout := GenerateVars(cfg, lightColors, darkColors)

	cfg.StyleOverrides = map[string]config.StyleValue{}
	cssWith := GenerateVars(cfg, lightColors, darkColors)

	if cssWithout != cssWith {
		t.Error("empty style overrides should produce identical CSS")
	}
}

func TestGenerateVars_StyleOverrides_MediaQuery(t *testing.T) {
	cfg := testConfig()
	cfg.DarkMode.Kind = config.DarkModeMediaQueryKind
	cfg.StyleOverrides = map[string]config.StyleValue{
		"--kz-radius": {Value: "0.5rem"},
		"--kz-shadow": {Dark: "none", Light: "0 1px 4px rgba(0,0,0,0.1)"},
	}
	css := GenerateVars(cfg, lightColors, darkColors)

	rootIdx := strings.Index(css, ":root {")
	mediaIdx := strings.Index(css, "@media (prefers-color-scheme: dark)")
	rootBlock := css[rootIdx:mediaIdx]
	darkBlock := css[mediaIdx:]

	if !strings.Contains(rootBlock, "  --kz-radius: 0.5rem;\n") {
		t.Error("universal override should appear in :root block")
	}
	if !strings.Contains(rootBlock, "  --kz-shadow: 0 1px 4px rgba(0,0,0,0.1);\n") {
		t.Error("themed light value should appear in :root block")
	}
	if !strings.Contains(darkBlock, "  --kz-radius: 0.5rem;\n") {
		t.Error("universal override should also appear in dark media query block to override theme vars")
	}
	if !strings.Contains(darkBlock, "  --kz-shadow: none;\n") {
		t.Error("themed dark value should appear in media query block")
	}
}

func TestGenerateVars_StyleOverrides_BothMode(t *testing.T) {
	cfg := testConfig()
	cfg.DarkMode.Kind = config.DarkModeBothKind
	cfg.StyleOverrides = map[string]config.StyleValue{
		"--kz-shadow": {Dark: "none", Light: "0 2px 8px rgba(0,0,0,0.1)"},
	}
	css := GenerateVars(cfg, lightColors, darkColors)

	mediaIdx := strings.Index(css, "@media (prefers-color-scheme: dark)")
	selectorIdx := strings.LastIndex(css, ":root.dark {")
	mediaBlock := css[mediaIdx:selectorIdx]
	selectorBlock := css[selectorIdx:]

	if !strings.Contains(mediaBlock, "  --kz-shadow: none;\n") {
		t.Error("dark override should appear in media query block")
	}
	if !strings.Contains(selectorBlock, "  --kz-shadow: none;\n") {
		t.Error("dark override should appear in selector block")
	}
}

func TestGenerateVars_StyleOverrides_DeterministicOrder(t *testing.T) {
	cfg := testConfig()
	cfg.StyleOverrides = map[string]config.StyleValue{
		"--kz-z-radius": {Value: "1rem"},
		"--kz-a-font":   {Value: "monospace"},
		"--kz-m-shadow": {Value: "none"},
	}
	css := GenerateVars(cfg, lightColors, darkColors)

	aIdx := strings.Index(css, "--kz-a-font")
	mIdx := strings.Index(css, "--kz-m-shadow")
	zIdx := strings.Index(css, "--kz-z-radius")

	if aIdx < 0 || mIdx < 0 || zIdx < 0 {
		t.Fatal("all overrides should be present in CSS")
	}
	if !(aIdx < mIdx && mIdx < zIdx) {
		t.Error("overrides should be emitted in alphabetical key order")
	}
}

func TestGenerateVars_StyleOverrides_CustomRoot(t *testing.T) {
	cfg := testConfig()
	cfg.ThemeCSSRoot = ".my-app"
	cfg.StyleOverrides = map[string]config.StyleValue{
		"--kz-radius": {Value: "0.5rem"},
	}
	css := GenerateVars(cfg, lightColors, darkColors)

	if !strings.Contains(css, ".my-app {") {
		t.Error("should use custom root selector")
	}
	if !strings.Contains(css, "  --kz-radius: 0.5rem;\n") {
		t.Error("override should appear in custom root block")
	}
}

// --- Differential theme emission ---

func TestGenerateVars_DifferentialEmission_IdenticalVarsOmitted(t *testing.T) {
	cfg := testConfig()
	same := ThemeColors{EditorBG: "#ffffff", EditorFG: "#24292f"}
	css := GenerateVars(cfg, same, same)

	darkIdx := strings.Index(css, ":root.dark {")
	if darkIdx < 0 {
		t.Fatal("should contain dark block")
	}
	darkBlock := css[darkIdx:]

	if strings.Contains(darkBlock, "--kz-editor-bg") {
		t.Error("identical editor-bg should be omitted from dark block")
	}
	if strings.Contains(darkBlock, "--kz-editor-fg") {
		t.Error("identical editor-fg should be omitted from dark block")
	}
}

func TestGenerateVars_DifferentialEmission_DifferingVarsEmitted(t *testing.T) {
	cfg := testConfig()
	css := GenerateVars(cfg, lightColors, darkColors)

	darkIdx := strings.Index(css, ":root.dark {")
	if darkIdx < 0 {
		t.Fatal("should contain dark block")
	}
	darkBlock := css[darkIdx:]

	if !strings.Contains(darkBlock, "--kz-editor-bg") {
		t.Error("differing editor-bg should be emitted in dark block")
	}
	if !strings.Contains(darkBlock, "--kz-editor-fg") {
		t.Error("differing editor-fg should be emitted in dark block")
	}
}

func TestGenerateVars_DifferentialEmission_IdenticalThemes(t *testing.T) {
	cfg := testConfig()
	same := ThemeColors{EditorBG: "#ffffff", EditorFG: "#24292f"}
	css := GenerateVars(cfg, same, same)

	darkIdx := strings.Index(css, ":root.dark {")
	closingIdx := strings.Index(css[darkIdx:], "}")
	darkBlock := css[darkIdx : darkIdx+closingIdx]

	if strings.Contains(darkBlock, "--kz-") {
		t.Error("identical themes should produce no vars in dark block")
	}
}

// --- Per-block theme toggle ---

func TestThemeToggleCSS_NoDarkTheme(t *testing.T) {
	cfg := testConfig()
	cfg.DarkTheme = ""
	cfg.ThemeToggle = true
	css := ThemeToggleCSS(cfg, lightColors, darkColors)

	if css != "" {
		t.Error("should return empty string when no dark theme configured")
	}
}

func TestThemeToggleCSS_ForceDarkTokens(t *testing.T) {
	cfg := testConfig()
	cfg.ThemeToggle = true
	css := ThemeToggleCSS(cfg, lightColors, darkColors)

	if !strings.Contains(css, `[data-kz-theme="dark"] .kz-line span[style^="--"]`) {
		t.Error("should contain force-dark token rule")
	}
	if !strings.Contains(css, "color: var(--sd, inherit)") {
		t.Error("force-dark token rule should use --sd variable")
	}
}

func TestThemeToggleCSS_ForceLightTokens(t *testing.T) {
	cfg := testConfig()
	cfg.ThemeToggle = true
	css := ThemeToggleCSS(cfg, lightColors, darkColors)

	if !strings.Contains(css, `[data-kz-theme="light"] .kz-line span[style^="--"]`) {
		t.Error("should contain force-light token rule")
	}
	if !strings.Contains(css, "color: var(--sl, inherit)") {
		t.Error("force-light token rule should use --sl variable")
	}
}

func TestThemeToggleCSS_ForceDarkChromeVars(t *testing.T) {
	cfg := testConfig()
	cfg.ThemeToggle = true
	css := ThemeToggleCSS(cfg, lightColors, darkColors)

	if !strings.Contains(css, `[data-kz-theme="dark"] { --kz-editor-bg: #1e1e1e;`) {
		t.Error("should emit dark editor-bg on force-dark block")
	}
}

func TestThemeToggleCSS_ForceLightChromeVars(t *testing.T) {
	cfg := testConfig()
	cfg.ThemeToggle = true
	css := ThemeToggleCSS(cfg, lightColors, darkColors)

	if !strings.Contains(css, `[data-kz-theme="light"] { --kz-editor-bg: #ffffff;`) {
		t.Error("should emit light editor-bg on force-light block")
	}
}

func TestThemeToggleCSS_ThemedToggleDark(t *testing.T) {
	cfg := testConfig()
	cfg.ThemeToggle = true
	css := ThemeToggleCSS(cfg, lightColors, darkColors)

	if !strings.Contains(css, `.kz-themed[data-kz-theme="dark"]`) {
		t.Error("should contain kz-themed + force-dark combo rule")
	}
	if !strings.Contains(css, "var(--kz-ovd-editor-bg, var(--kz-ovl-editor-bg))") {
		t.Error("kz-themed + force-dark should remap ovd vars with ovl fallback")
	}
}

func TestThemeToggleCSS_ThemedToggleLight(t *testing.T) {
	cfg := testConfig()
	cfg.ThemeToggle = true
	css := ThemeToggleCSS(cfg, lightColors, darkColors)

	if !strings.Contains(css, `.kz-themed[data-kz-theme="light"]`) {
		t.Error("should contain kz-themed + force-light combo rule")
	}
	if !strings.Contains(css, "var(--kz-ovl-editor-bg)") {
		t.Error("kz-themed + force-light should remap ovl vars")
	}
}

func TestThemeToggleCSS_CollapsibleGradient(t *testing.T) {
	cfg := testConfig()
	cfg.ThemeToggle = true
	cfg.Collapsible = &config.CollapsibleConfig{LineThreshold: 10, PreviewLines: 3}
	css := ThemeToggleCSS(cfg, lightColors, darkColors)

	count := strings.Count(css, "--kz-collapse-gradient-end: var(--kz-editor-bg)")
	if count < 4 {
		t.Errorf("expected gradient-end redeclaration in all 4 toggle rules, got %d", count)
	}
}

func TestGenerateVars_ANSIPaletteVars(t *testing.T) {
	cfg := testConfig()
	css := GenerateVars(cfg, lightColors, darkColors)

	checks := []struct {
		varName  string
		expected string
	}{
		{"--kz-ansi-red", "#cc0000"},
		{"--kz-ansi-green", "#4e9a06"},
		{"--kz-ansi-bright-white", "#eeeeec"},
		{"--kz-ansi-black", "#000000"},
	}
	for _, c := range checks {
		needle := c.varName + ": " + c.expected
		if !strings.Contains(css, needle) {
			t.Errorf("CSS should contain %q", needle)
		}
	}
}

// --- Readable line numbers and diff signs ---

func TestReadableVars_FollowMinContrast(t *testing.T) {
	cfg := testConfig()
	tc := ThemeColors{EditorBG: "#ffffff", EditorFG: "#24292e", LineNumberFG: "#1b1f234d"}
	vars := func() map[string]string {
		got := map[string]string{}
		for _, v := range blockOverridableVars(tc, cfg) {
			got[v.name] = v.value
		}
		return got
	}

	on := vars()
	if ratio := color.VisibleContrast(on["--kz-ln-fg"], 1, tc.EditorBG); ratio < textContrast {
		t.Errorf("line numbers have contrast %.2f", ratio)
	}
	if ratio := color.VisibleContrast(on["--kz-ins-indicator-auto"], 1, config.ComputeMarkerBGs(tc.EditorBG).Ins); ratio < textContrast {
		t.Errorf("plus sign has contrast %.2f", ratio)
	}

	cfg.MinContrast = 0
	off := vars()
	for name, want := range map[string]string{
		"--kz-ln-fg":              tc.LineNumberFG,
		"--kz-ln-highlight-fg":    "#24292f",
		"--kz-ins-indicator-auto": insSignColor,
		"--kz-del-indicator-auto": delSignColor,
	} {
		if off[name] != want {
			t.Errorf("minContrast 0: %s = %s, want %s", name, off[name], want)
		}
	}
}

// A default for these would hide the computed colors, and a site that sets
// them must win on blocks with their own theme too.
func TestGenerateVars_LeavesSiteColorsUnset(t *testing.T) {
	cfg := testConfig()
	css := GenerateVars(cfg, lightColors, darkColors) + TokenSwitchingCSS(cfg) + BlockOverrideStyle(cfg, darkColors, lightColors)
	for _, name := range []string{"--kz-label-fg:", "ins-indicator-color:", "del-indicator-color:"} {
		if strings.Contains(css, name) {
			t.Errorf("%s should have no default", name)
		}
	}
	if !strings.Contains(css, "--kz-ovd-ins-indicator-auto:") {
		t.Error("a per block theme should bring its own sign colors")
	}
}

func TestWithDefaultText(t *testing.T) {
	for _, tt := range []struct{ bg, fg, want string }{
		{"#f7f7f7", "", "#24292f"},
		{"#0d1117", "", "#e6edf3"},
		{"#0d1117", "#abcdef", "#abcdef"},
		{"", "", ""},
	} {
		if got := (ThemeColors{EditorBG: tt.bg, EditorFG: tt.fg}).WithDefaultText().EditorFG; got != tt.want {
			t.Errorf("bg %q, fg %q: got %q, want %q", tt.bg, tt.fg, got, tt.want)
		}
	}
}
