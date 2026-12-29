package kazari

import (
	"strings"

	"github.com/frostybee/kazari/internal/config"
)

func WithCopyButton(enabled bool) Option {
	return func(b *engineBuilder) { b.cfg.CopyButton = enabled }
}

func WithFullscreenButton(enabled bool) Option {
	return func(b *engineBuilder) { b.cfg.FullscreenButton = enabled }
}

func WithWrapButton(enabled bool) Option {
	return func(b *engineBuilder) { b.cfg.WrapButton = enabled }
}

// WithLineNumbersButton adds a toolbar button that lets readers hide and show
// the line numbers of a block. Only framed blocks rendered with line numbers
// get the button. Off by default.
func WithLineNumbersButton(enabled bool) Option {
	return func(b *engineBuilder) { b.cfg.LineNumbersButton = enabled }
}

func WithThemeToggle(enabled bool) Option {
	return func(b *engineBuilder) { b.cfg.ThemeToggle = enabled }
}

func WithLineNumbers(enabled bool) Option {
	return func(b *engineBuilder) {
		b.cfg.Defaults.LineNumbers = enabled
	}
}

func WithFrameDetection(enabled bool) Option {
	return func(b *engineBuilder) { b.cfg.FrameDetection = enabled }
}

func WithFileNameExtraction(enabled bool) Option {
	return func(b *engineBuilder) { b.cfg.FileNameExtraction = enabled }
}

func WithLanguageBadge(enabled bool) Option {
	return func(b *engineBuilder) { b.cfg.LanguageBadge = enabled }
}

func WithThemedScrollbars(enabled bool) Option {
	return func(b *engineBuilder) { b.cfg.ThemedScrollbars = enabled }
}

func WithThemedSelectionColors(enabled bool) Option {
	return func(b *engineBuilder) { b.cfg.ThemedSelection = enabled }
}

// Deprecated: the "not-content" class is now always present on rendered
// block wrappers. This option is a no-op kept for backward compatibility.
func WithContentExclusion(enabled bool) Option {
	return func(b *engineBuilder) { b.cfg.ContentExclusion = enabled }
}

func WithCollapsible(c CollapsibleConfig) Option {
	return func(b *engineBuilder) {
		b.cfg.Collapsible = &config.CollapsibleConfig{
			LineThreshold:         c.LineThreshold,
			PreviewLines:          c.PreviewLines,
			DefaultCollapsed:      c.DefaultCollapsed,
			PreserveIndent:        c.PreserveIndent,
			Style:                 config.CollapseStyle(c.Style),
			ExpandButtonText:      c.ExpandButtonText,
			CollapseButtonText:    c.CollapseButtonText,
			ExpandedAnnouncement:  c.ExpandedAnnouncement,
			CollapsedAnnouncement: c.CollapsedAnnouncement,
		}
	}
}

func WithTerminalDotStyle(style TerminalDotStyle) Option {
	return func(b *engineBuilder) { b.cfg.TerminalDotStyle = int(style) }
}

func WithMermaidPassThrough(enabled bool) Option {
	return func(b *engineBuilder) { b.cfg.MermaidPassThrough = enabled }
}

func WithTerminalCommentStripping(enabled bool) Option {
	return func(b *engineBuilder) { b.cfg.TerminalCommentStripping = enabled }
}

func WithMinContrast(ratio float64) Option {
	return func(b *engineBuilder) { b.cfg.MinContrast = ratio }
}

func WithDataLineCount(enabled bool) Option {
	return func(b *engineBuilder) { b.cfg.DataLineCount = enabled }
}

func WithLanguageIconMode(mode LangIconMode) Option {
	return func(b *engineBuilder) { b.cfg.LangIconMode = int(mode) }
}

// WithTitleBar sets when framed blocks draw their title bar. A block can
// override it with titleBar= in its meta string.
func WithTitleBar(mode TitleBarMode) Option {
	return func(b *engineBuilder) { b.cfg.TitleBar = int(mode) }
}

// WithToolbarButtons sets when the toolbar buttons are visible.
func WithToolbarButtons(mode ToolbarButtonsMode) Option {
	return func(b *engineBuilder) { b.cfg.ToolbarButtons = int(mode) }
}

func WithLinks(enabled bool) Option {
	return func(b *engineBuilder) { b.cfg.Links = enabled }
}

// WithFileIcons adds an empty icon slot before the title of editor frames, for
// a stylesheet to fill. Off by default, because an unfilled slot is a gap.
// WithFileIcons(false) also turns off the icons of WithFileIconResolver.
func WithFileIcons(enabled bool) Option {
	return func(b *engineBuilder) { b.fileIcons = &enabled }
}

// WithFileIconResolver supplies the icon HTML and turns file icons on, unless
// WithFileIcons or the config file turns them off.
func WithFileIconResolver(f func(ext string) string) Option {
	return func(b *engineBuilder) { b.cfg.FileIconResolver = f }
}

func normalizeVarName(name string) string {
	if strings.HasPrefix(name, "--") {
		return name
	}
	return "--kz-" + name
}

func WithStyleOverrides(overrides map[string]string) Option {
	return func(b *engineBuilder) {
		if b.cfg.StyleOverrides == nil {
			b.cfg.StyleOverrides = make(map[string]config.StyleValue)
		}
		for k, v := range overrides {
			b.cfg.StyleOverrides[normalizeVarName(k)] = config.StyleValue{Value: v}
		}
	}
}

func WithThemedStyleOverrides(overrides map[string]StyleValue) Option {
	return func(b *engineBuilder) {
		if b.cfg.StyleOverrides == nil {
			b.cfg.StyleOverrides = make(map[string]config.StyleValue)
		}
		for k, v := range overrides {
			b.cfg.StyleOverrides[normalizeVarName(k)] = config.StyleValue{
				Value: v.Value,
				Dark:  v.Dark,
				Light: v.Light,
			}
		}
	}
}

func WithOutputPanel(enabled bool) Option {
	return func(b *engineBuilder) { b.cfg.OutputPanel = enabled }
}

func WithOutputCollapsed(collapsed bool) Option {
	return func(b *engineBuilder) { b.cfg.OutputDefaultCollapsed = collapsed }
}

func WithOutputSeparator(sep string) Option {
	return func(b *engineBuilder) { b.cfg.OutputSeparator = sep }
}
