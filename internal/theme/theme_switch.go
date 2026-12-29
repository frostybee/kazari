package theme

import (
	"fmt"
	"strings"

	"github.com/frostybee/kazari/internal/config"
)

// TokenSwitchingCSS generates the color switching rules for token spans.
func TokenSwitchingCSS(cfg *config.Config) string {
	var sb strings.Builder

	sb.WriteString(lightTokenRule(".kazari-block"))
	sb.WriteString(defaultColorRule(".kazari-block", "--kz-fg-light"))
	sb.WriteString(themedLightRule(cfg))

	if cfg.DarkTheme == "" {
		return sb.String()
	}

	darkRules := darkTokenRule(".kazari-block") +
		defaultColorRule(".kazari-block", "--kz-fg-dark") +
		themedDarkRule(cfg)

	switch cfg.DarkMode.Kind {
	case config.DarkModeSelectorKind:
		writeScopedRules(&sb, cfg.DarkMode.Selector, darkRules)

	case config.DarkModeMediaQueryKind:
		sb.WriteString("@media (prefers-color-scheme: dark) {\n")
		sb.WriteString(darkRules)
		sb.WriteString("}\n")

	case config.DarkModeBothKind:
		sb.WriteString("@media (prefers-color-scheme: dark) {\n")
		sb.WriteString(darkRules)
		sb.WriteString("}\n")
		writeScopedRules(&sb, cfg.DarkMode.Selector, darkRules)
	}

	return sb.String()
}

// writeScopedRules prefixes each rule line with the dark mode selector.
func writeScopedRules(sb *strings.Builder, selector, rules string) {
	for _, line := range strings.Split(strings.TrimRight(rules, "\n"), "\n") {
		sb.WriteString(selector + " " + line + "\n")
	}
}

// lightTokenRule and darkTokenRule color the token spans under a selector. The
// dark theme uses the light theme's font style unless a token has its own.
func lightTokenRule(selector string) string {
	return tokenRule(selector, "var(--sl, inherit)", "var(--slbg, transparent)",
		"var(--sfs, inherit)", "var(--sfw, inherit)", "var(--std, inherit)")
}

func darkTokenRule(selector string) string {
	return tokenRule(selector, "var(--sd, inherit)", "var(--sdbg, transparent)",
		"var(--sdfs, var(--sfs, inherit))", "var(--sdfw, var(--sfw, inherit))", "var(--sdtd, var(--std, inherit))")
}

func tokenRule(selector, color, background, style, weight, decoration string) string {
	return fmt.Sprintf(
		"%s .kz-line span[style^=\"--\"] { color: %s; background-color: %s; font-style: %s; font-weight: %s; text-decoration: %s; }\n",
		selector, color, background, style, weight, decoration,
	)
}

// defaultColorRule colors the text that has no span, using the block's default
// token color from <code>. Collapse summaries and gap rows are not code, so
// they keep the editor foreground.
func defaultColorRule(selector, colorVar string) string {
	return fmt.Sprintf(
		"%s .kz-line:not(.kz-gap):not(summary *) .kz-code { color: var(%s, inherit); }\n",
		selector, colorVar,
	)
}

func writeThemedRule(selector, varTemplate string, includeGradient bool, cfg *config.Config) string {
	var sb strings.Builder
	sb.WriteString(selector)
	sb.WriteString(" { ")
	for _, name := range overridableVarNames(cfg) {
		suffix := strings.TrimPrefix(name, "--kz-")
		sb.WriteString(fmt.Sprintf(varTemplate, name, suffix, suffix))
	}
	if includeGradient && cfg.Collapsible != nil {
		sb.WriteString(collapseGradientDecl)
	}
	sb.WriteString("}\n")
	return sb.String()
}

func themedLightRule(cfg *config.Config) string {
	return writeThemedRule(".kazari-block.kz-themed", lightVarTemplate, true, cfg)
}

// themedDarkRule must stay on a single line because writeScopedRules prefixes
// each line with the dark mode selector. No gradient re-declaration here
// because it is emitted inside the scoped wrapper.
func themedDarkRule(cfg *config.Config) string {
	return writeThemedRule(".kazari-block.kz-themed", darkVarTemplate, false, cfg)
}
