package theme

import (
	"fmt"
	"sort"
	"strings"

	"github.com/frostybee/kazari/internal/color"
	"github.com/frostybee/kazari/internal/config"
)

// ThemeColors holds colors extracted from a syntax theme.
type ThemeColors struct {
	EditorBG     string
	EditorFG     string
	SelectionBG  string
	LineNumberFG string
	FoldBG       string
}

// Text colors for a theme that has none of its own.
const (
	defaultLightFG = "#24292f"
	defaultDarkFG  = "#e6edf3"
)

// WithDefaultText returns the colors with a text color that suits the editor
// background when the theme does not set one.
func (tc ThemeColors) WithDefaultText() ThemeColors {
	if tc.EditorFG == "" && tc.EditorBG != "" {
		tc.EditorFG = defaultDarkFG
		if color.IsLight(tc.EditorBG) {
			tc.EditorFG = defaultLightFG
		}
	}
	return tc
}

func GenerateVars(cfg *config.Config, light, dark ThemeColors) string {
	var sb strings.Builder

	staticVars := buildStaticVars(cfg)

	// Light theme variables.
	lightVars := buildThemeVars(light, cfg)
	// Dark theme variables (only those that differ from light). A single theme
	// has none and looks the same in dark mode.
	var darkVars []struct{ name, value string }
	if cfg.DarkTheme != "" {
		darkVars = buildThemeVars(dark, cfg)
	}
	lightMap := make(map[string]string, len(lightVars))
	for _, v := range lightVars {
		lightMap[v.name] = v.value
	}
	var darkDiffVars []struct{ name, value string }
	for _, v := range darkVars {
		if lightMap[v.name] != v.value {
			darkDiffVars = append(darkDiffVars, v)
		}
	}

	root := cfg.ThemeCSSRoot
	if root == "" {
		root = ":root"
	}

	switch cfg.DarkMode.Kind {
	case config.DarkModeSelectorKind:
		sb.WriteString(fmt.Sprintf("%s {\n", root))
		writeVarLines(&sb, staticVars)
		writeVarLines(&sb, lightVars)
		writeStyleOverrides(&sb, cfg.StyleOverrides, false)
		sb.WriteString("}\n")
		sb.WriteString(fmt.Sprintf("%s%s {\n", root, cfg.DarkMode.Selector))
		writeVarLines(&sb, darkDiffVars)
		writeStyleOverrides(&sb, cfg.StyleOverrides, true)
		sb.WriteString("}\n")

	case config.DarkModeMediaQueryKind:
		sb.WriteString(fmt.Sprintf("%s {\n", root))
		writeVarLines(&sb, staticVars)
		writeVarLines(&sb, lightVars)
		writeStyleOverrides(&sb, cfg.StyleOverrides, false)
		sb.WriteString("}\n")
		sb.WriteString(fmt.Sprintf("@media (prefers-color-scheme: dark) {\n%s {\n", root))
		writeVarLines(&sb, darkDiffVars)
		writeStyleOverrides(&sb, cfg.StyleOverrides, true)
		sb.WriteString("}\n}\n")

	case config.DarkModeBothKind:
		sb.WriteString(fmt.Sprintf("%s {\n", root))
		writeVarLines(&sb, staticVars)
		writeVarLines(&sb, lightVars)
		writeStyleOverrides(&sb, cfg.StyleOverrides, false)
		sb.WriteString("}\n")
		sb.WriteString(fmt.Sprintf("@media (prefers-color-scheme: dark) {\n%s {\n", root))
		writeVarLines(&sb, darkDiffVars)
		writeStyleOverrides(&sb, cfg.StyleOverrides, true)
		sb.WriteString("}\n}\n")
		sb.WriteString(fmt.Sprintf("%s%s {\n", root, cfg.DarkMode.Selector))
		writeVarLines(&sb, darkDiffVars)
		writeStyleOverrides(&sb, cfg.StyleOverrides, true)
		sb.WriteString("}\n")
	}

	return sb.String()
}

func buildThemeVars(tc ThemeColors, cfg *config.Config) []struct{ name, value string } {
	vars := blockOverridableVars(tc, cfg)

	if tc.SelectionBG != "" {
		vars = append(vars, nv("--kz-selection-bg", tc.SelectionBG))
	}

	// Collapse section colors derived from the theme's fold background.
	// Emitted after the static defaults, so they win the cascade. Not gated
	// on cfg.Collapsible because meta collapse ranges render sections on
	// any engine.
	if tc.FoldBG != "" {
		vars = append(vars,
			nv("--kz-collapse-closed-bg", color.SetAlpha(tc.FoldBG, 0.2)),
			nv("--kz-collapse-closed-border", color.SetAlpha(tc.FoldBG, 0.5)),
		)
	}

	// Code group tab colors derived from theme luminance.
	if cfg.CodeGroups {
		if color.IsLight(tc.EditorBG) {
			vars = append(vars,
				nv("--kz-group-tab-active-bg", "rgba(255,255,255,0.8)"),
				nv("--kz-group-tab-active-fg", "#24292f"),
				nv("--kz-group-border", "rgba(0,0,0,0.1)"),
			)
		} else {
			vars = append(vars,
				nv("--kz-group-tab-active-bg", "rgba(255,255,255,0.1)"),
				nv("--kz-group-tab-active-fg", "#e6edf3"),
				nv("--kz-group-border", "rgba(255,255,255,0.1)"),
			)
		}
	}

	return vars
}

// blockOverridableVars returns the theme variables that participate in
// per block theme overrides via the theme= meta token. buildThemeVars layers
// the page only extras (selection, fold colors, group tabs) on top of this
// list. BlockOverrideStyle and the kz-themed switching rules derive from the
// same list so the inline emitter and the CSS mappings stay in lockstep.
func blockOverridableVars(tc ThemeColors, cfg *config.Config) []struct{ name, value string } {
	vars := []struct{ name, value string }{
		{"--kz-editor-bg", tc.EditorBG},
		{"--kz-editor-fg", tc.EditorFG},
	}
	lineNumberFG, highlightFG := tc.LineNumberFG, defaultDarkFG
	if color.IsLight(tc.EditorBG) {
		highlightFG = defaultLightFG
		if lineNumberFG == "" {
			lineNumberFG = "#6e7781"
		}
	} else if lineNumberFG == "" {
		lineNumberFG = "#6e7681"
	}
	vars = append(vars, readableVars(tc.EditorBG, lineNumberFG, highlightFG, cfg)...)

	if color.IsLight(tc.EditorBG) {
		vars = append(vars,
			nv("--kz-gutter-border-color", "rgba(0,0,0,0.1)"),
			nv("--kz-toolbar-bg", "rgba(229, 231, 235, 0.15)"),
			nv("--kz-toolbar-border", "rgba(209, 213, 219, 0.5)"),
			nv("--kz-lang-fg", "#4b5563"),
			nv("--kz-copy-fg", "#4b5563"),
			nv("--kz-copy-fg-hover", "#111827"),
			nv("--kz-copy-bg-hover", "rgba(156, 163, 175, 0.2)"),
		)
		if cfg.Collapsible != nil {
			vars = append(vars, collapseButtonVars(tc, "#24292f", 0.13, 0.28)...)
		}
		if cfg.ThemedScrollbars {
			vars = append(vars,
				nv("--kz-scrollbar-thumb", "rgba(0, 0, 0, 0.2)"),
				nv("--kz-scrollbar-thumb-hover", "rgba(0, 0, 0, 0.35)"),
			)
		}
	} else {
		vars = append(vars,
			nv("--kz-gutter-border-color", "rgba(255,255,255,0.1)"),
			nv("--kz-toolbar-bg", "rgba(39, 39, 42, 0.6)"),
			nv("--kz-toolbar-border", "rgba(63, 63, 70, 0.4)"),
			nv("--kz-lang-fg", "#a1a1aa"),
			nv("--kz-copy-fg", "#d4d4d8"),
			nv("--kz-copy-fg-hover", "#ffffff"),
			nv("--kz-copy-bg-hover", "rgba(63, 63, 70, 0.8)"),
		)
		if cfg.Collapsible != nil {
			vars = append(vars, collapseButtonVars(tc, "#e6edf3", 0.18, 0.32)...)
		}
		if cfg.ThemedScrollbars {
			vars = append(vars,
				nv("--kz-scrollbar-thumb", "rgba(255, 255, 255, 0.15)"),
				nv("--kz-scrollbar-thumb-hover", "rgba(255, 255, 255, 0.3)"),
			)
		}
	}

	// Minimal terminal dots color derived from theme luminance.
	if cfg.TerminalDotStyle == config.DotsMinimal {
		if color.IsLight(tc.EditorBG) {
			vars = append(vars, nv("--kz-terminal-dots-fg", "#24292f"))
		} else {
			vars = append(vars, nv("--kz-terminal-dots-fg", "#e6edf3"))
		}
	}

	return vars
}

// textContrast is the WCAG AA contrast ratio for normal text.
const textContrast = 4.5

// Colors of the diff signs before any contrast correction.
const (
	insSignColor = "rgba(46,160,67,0.8)"
	delSignColor = "rgba(248,81,73,0.8)"
)

// readableVars returns the colors of line numbers and diff signs. Unless
// contrast correction is off, they are readable on the lines they appear on.
func readableVars(editorBG, lineNumberFG, highlightFG string, cfg *config.Config) []struct{ name, value string } {
	insSign, delSign := insSignColor, delSignColor
	if cfg.MinContrast > 0 && editorBG != "" {
		bgs := config.ComputeMarkerBGs(editorBG)
		lineNumberFG = color.EnsureVisibleContrast(lineNumberFG, 1, []string{editorBG}, textContrast)
		highlightFG = color.EnsureVisibleContrast(highlightFG, lineNumberHighlightOpacity, bgs.All(), textContrast)
		insSign = readableSign(insSign, bgs.Ins)
		delSign = readableSign(delSign, bgs.Del)
	}
	return []struct{ name, value string }{
		{"--kz-ln-fg", lineNumberFG},
		{"--kz-ln-highlight-fg", highlightFG},
		{"--kz-ins-indicator-auto", insSign},
		{"--kz-del-indicator-auto", delSign},
	}
}

// readableSign starts from the solid color when the translucent one is too
// faint, which keeps the green and red vivid.
func readableSign(rgba, lineBG string) string {
	hex, err := color.RGBAToHex(rgba)
	if err != nil || color.VisibleContrast(hex, 1, lineBG) >= textContrast {
		return rgba
	}
	return color.EnsureContrastOnBackground(color.OnBackground(color.SetAlpha(hex, 1), lineBG), lineBG, textContrast)
}

// collapseButtonVars derives the expand button colors from the theme, so the
// button suits any theme and stays opaque over the faded code. fill and edge
// say how much of the text color goes into the background and the border.
func collapseButtonVars(tc ThemeColors, defaultFG string, fill, edge float64) []struct{ name, value string } {
	fg := tc.EditorFG
	if _, _, _, _, err := color.ParseHex(fg); err != nil {
		fg = defaultFG
	}
	blend := func(amount float64) string { return color.Mix(tc.EditorBG, fg, amount) }
	hoverBG := blend(fill + 0.08)
	return []struct{ name, value string }{
		// The hover background is the closer of the two to the text color, so
		// text that is readable there is readable on both.
		{"--kz-collapse-btn-fg", color.EnsureContrastOnBackground(fg, hoverBG, textContrast)},
		{"--kz-collapse-btn-bg", blend(fill)},
		{"--kz-collapse-btn-hover-bg", hoverBG},
		{"--kz-collapse-btn-border", blend(edge)},
		{"--kz-collapse-btn-border-hover", blend(edge + 0.12)},
	}
}

// overridableVarNames returns the variable names eligible for per block theme
// overrides. The set depends only on the config, never on theme colors, so a
// placeholder theme is enough to enumerate it.
func overridableVarNames(cfg *config.Config) []string {
	vars := blockOverridableVars(ThemeColors{EditorBG: "#ffffff", EditorFG: "#000000"}, cfg)
	names := make([]string, len(vars))
	for i, v := range vars {
		names[i] = v.name
	}
	return names
}

// BlockOverrideStyle builds the inline style declarations for a per block
// theme override. Light values are emitted as --kz-ovl-* and dark values as
// --kz-ovd-*; the kz-themed rules generated by TokenSwitchingCSS map them
// back onto the regular --kz-* variables. Returns an empty string when the
// light theme colors are unusable.
func BlockOverrideStyle(cfg *config.Config, light, dark ThemeColors) string {
	if light.EditorBG == "" || light.EditorFG == "" {
		return ""
	}
	var sb strings.Builder
	writeOverridePrefixed(&sb, "--kz-ovl-", blockOverridableVars(light, cfg))
	if cfg.DarkTheme != "" && dark.EditorBG != "" && dark.EditorFG != "" {
		writeOverridePrefixed(&sb, "--kz-ovd-", blockOverridableVars(dark, cfg))
	}
	return strings.TrimSuffix(sb.String(), ";")
}

func writeOverridePrefixed(sb *strings.Builder, prefix string, vars []struct{ name, value string }) {
	for _, v := range vars {
		if v.value == "" {
			continue
		}
		sb.WriteString(prefix)
		sb.WriteString(strings.TrimPrefix(v.name, "--kz-"))
		sb.WriteString(":")
		sb.WriteString(v.value)
		sb.WriteString(";")
	}
}

const collapseGradientDecl = "--kz-collapse-gradient-end: var(--kz-editor-bg); "

const (
	lightVarTemplate = "%[1]s: var(--kz-ovl-%[2]s); "
	darkVarTemplate  = "%[1]s: var(--kz-ovd-%[2]s, var(--kz-ovl-%[3]s)); "
)

func nv(name, value string) struct{ name, value string } {
	return struct{ name, value string }{name, value}
}

func writeVarLines(sb *strings.Builder, vars []struct{ name, value string }) {
	for _, v := range vars {
		if v.value != "" {
			sb.WriteString(fmt.Sprintf("  %s: %s;\n", v.name, v.value))
		}
	}
}

func writeStyleOverrides(sb *strings.Builder, overrides map[string]config.StyleValue, isDark bool) {
	if len(overrides) == 0 {
		return
	}
	keys := make([]string, 0, len(overrides))
	for k := range overrides {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		sv := overrides[k]
		var v string
		if isDark {
			v = sv.DarkValue()
		} else {
			v = sv.LightValue()
		}
		if v != "" {
			sb.WriteString(fmt.Sprintf("  %s: %s;\n", k, v))
		}
	}
}
