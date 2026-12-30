// Package kazari renders framed, syntax-highlighted HTML code blocks
// with full CSS customization via custom properties.
package kazari

import (
	"fmt"
	"html"
	"math"
	"strings"
	"sync"

	"github.com/frostybee/kazari/internal/ansi"
	"github.com/frostybee/kazari/internal/collapsible"
	"github.com/frostybee/kazari/internal/color"
	"github.com/frostybee/kazari/internal/config"
	"github.com/frostybee/kazari/internal/css"
	"github.com/frostybee/kazari/internal/diff"
	"github.com/frostybee/kazari/internal/frame"
	"github.com/frostybee/kazari/internal/js"
	"github.com/frostybee/kazari/internal/link"
	"github.com/frostybee/kazari/internal/locale"
	"github.com/frostybee/kazari/internal/meta"
	"github.com/frostybee/kazari/internal/render"
	"github.com/frostybee/kazari/internal/theme"
)

// Engine is the main entry point for rendering code blocks.
type Engine struct {
	hl          Highlighter
	cfg         *config.Config
	lightColors theme.ThemeColors
	darkColors  theme.ThemeColors

	// Theme pipeline kept for render-time per-block overrides.
	themeAdjustments *ThemeAdjustments
	themeCustomizer  func(string, ThemeInfo) ThemeInfo

	postRenders []func(string, BlockInfo) string

	overrideMu    sync.RWMutex
	overrideCache map[string]overrideEntry
}

// overrideEntry caches the resolved state for one theme= override string.
type overrideEntry struct {
	style         string
	lightEditorFG string
	darkEditorFG  string
	lightEditorBG string
	darkEditorBG  string
	lightBGs      *config.MarkerEffectiveBGs
	darkBGs       *config.MarkerEffectiveBGs
}

// New creates a new Engine with the given options.
func New(opts ...Option) *Engine {
	b := &engineBuilder{cfg: config.DefaultConfig()}

	for _, opt := range opts {
		opt(b)
	}

	// An explicit choice wins over the resolver, whatever the option order.
	if b.fileIcons != nil {
		b.cfg.FileIcons = *b.fileIcons
	} else if b.cfg.FileIconResolver != nil {
		b.cfg.FileIcons = true
	}

	e := &Engine{
		hl:               b.hl,
		cfg:              b.cfg,
		themeAdjustments: b.themeAdjustments,
		themeCustomizer:  b.themeCustomizer,
		postRenders:      b.postRenders,
		overrideCache:    make(map[string]overrideEntry),
	}

	// Extract theme colors at construction time for CSS generation.
	if e.hl != nil {
		if colors, ok := extractThemeColors(e.hl, e.cfg.LightTheme, b.themeAdjustments, b.themeCustomizer); ok {
			e.lightColors = colors
		}
		if e.cfg.DarkTheme != "" {
			if colors, ok := extractThemeColors(e.hl, e.cfg.DarkTheme, b.themeAdjustments, b.themeCustomizer); ok {
				e.darkColors = colors
			}
		}
	}

	if e.cfg.MinContrast > 0 {
		if e.lightColors.EditorBG != "" {
			e.cfg.LightEditorFG = e.lightColors.EditorFG
			e.cfg.LightEditorBG = e.lightColors.EditorBG
			e.cfg.LightMarkerBGs = config.ComputeMarkerBGs(e.lightColors.EditorBG)
		}
		if e.darkColors.EditorBG != "" {
			e.cfg.DarkEditorFG = e.darkColors.EditorFG
			e.cfg.DarkEditorBG = e.darkColors.EditorBG
			e.cfg.DarkMarkerBGs = config.ComputeMarkerBGs(e.darkColors.EditorBG)
		}
	}

	e.cfg.UIStrings = locale.Resolve(e.cfg.Locale, e.cfg.UIStringOverrides)

	return e
}

// extractThemeColors pulls editor colors from a theme, then applies theme
// adjustments and the theme customizer in that order (customizer gets final say).
func extractThemeColors(hl Highlighter, themeName string, adj *ThemeAdjustments, customizer func(string, ThemeInfo) ThemeInfo) (theme.ThemeColors, bool) {
	info, err := hl.GetThemeColors(themeName)
	if err != nil {
		return theme.ThemeColors{}, false
	}
	ti := applyThemeAdjustments(info, adj)
	if customizer != nil {
		ti = customizer(themeName, ti)
	}
	return theme.ThemeColors{
		EditorBG:     ti.BG,
		EditorFG:     ti.FG,
		SelectionBG:  ti.SelectionBG,
		LineNumberFG: ti.LineNumberFG,
		FoldBG:       ti.FoldBG,
	}.WithDefaultText(), true
}

// applyThemeAdjustments tints the selected extracted colors in OKLCH space,
// preserving each color's lightness and alpha.
func applyThemeAdjustments(ti ThemeInfo, adj *ThemeAdjustments) ThemeInfo {
	if adj == nil || (adj.Hue == nil && adj.Chroma == nil) {
		return ti
	}

	tint := func(hex string) string {
		if hex == "" {
			return hex
		}
		l, c, h, err := color.ToOKLCH(hex)
		if err != nil {
			return hex
		}
		if adj.Hue != nil {
			h = *adj.Hue
		}
		if adj.Chroma != nil {
			c = *adj.Chroma
		}
		out := color.FromOKLCH(l, c, h)
		if _, _, _, a, err := color.ParseHex(hex); err == nil && a < 1 {
			out = color.SetAlpha(out, a)
		}
		return out
	}

	targets := adj.Targets
	if targets == 0 {
		targets = AdjustBackgrounds
	}
	if targets&AdjustBackgrounds != 0 {
		ti.BG = tint(ti.BG)
		ti.SelectionBG = tint(ti.SelectionBG)
		ti.FoldBG = tint(ti.FoldBG)
	}
	if targets&AdjustForegrounds != 0 {
		ti.FG = tint(ti.FG)
		ti.LineNumberFG = tint(ti.LineNumberFG)
	}
	return ti
}

// Render renders a code block with structured options.
func (e *Engine) Render(code string, opts Options) (string, error) {
	blockOpts := mapOptionsToBlockOpts(opts)
	lang := e.cfg.ResolveLanguage(opts.Lang)
	resolved := e.cfg.Resolve(lang, blockOpts)
	resolved.LineMarkers = convertLineMarkers(opts.LineMarkers)
	resolved.InlineMarkers = convertInlineMarkers(opts.InlineMarkers)
	resolved.FocusLines = convertRanges(opts.FocusLines)
	resolved.DiffLang = opts.DiffLang

	var spec *config.CollapseSpec
	if opts.Collapse != nil {
		spec = &config.CollapseSpec{
			Enabled:   opts.Collapse.Enabled,
			Disabled:  opts.Collapse.Disabled,
			Ranges:    convertRanges(opts.Collapse.Ranges),
			Style:     convertCollapseStyle(opts.Collapse.Style),
			Threshold: opts.Collapse.Threshold,
		}
	}

	return e.renderResolved(code, resolved, spec, "")
}

// RenderWithMeta parses a meta string and renders the code block.
func (e *Engine) RenderWithMeta(code string, metaStr string) (string, error) {
	parsed := meta.Parse(metaStr)
	lang := e.cfg.ResolveLanguage(parsed.BlockOptions.Lang)
	parsed.BlockOptions.Lang = lang
	resolved := e.cfg.Resolve(lang, &parsed.BlockOptions)
	resolved.LineMarkers = parsed.LineMarkers
	resolved.InlineMarkers = parsed.InlineMarkers
	resolved.FocusLines = parsed.FocusLines
	resolved.DiffLang = parsed.DiffLang
	return e.renderResolved(code, resolved, parsed.Collapse, metaStr)
}

func (e *Engine) renderResolved(code string, resolved *config.ResolvedBlock, collapseSpec *config.CollapseSpec, rawMeta string) (string, error) {
	// Browsers read a lone carriage return as one more line break.
	code = strings.ReplaceAll(code, "\r\n", "\n")

	if e.cfg.MermaidPassThrough && resolved.Lang == "mermaid" {
		return renderMermaidBlock(code), nil
	}

	resolved.DiffLang = e.cfg.ResolveLanguage(resolved.DiffLang)

	code, removedLines := e.preprocess(code, resolved)
	// Line numbers in the options count the lines as written, including a file
	// name comment that became the title. A block that sets its first line
	// number uses the displayed numbers instead.
	if len(removedLines) > 0 && resolved.StartLineNumber == 1 {
		collapseSpec = skipRemovedLines(resolved, collapseSpec, removedLines)
	}

	if resolved.Lang == "diff" && resolved.DiffLang != "" {
		code = e.applyDiffPrefixes(code, resolved)
	}

	lineCount := strings.Count(code, "\n") + 1
	keepExistingLines(resolved, lineCount)

	// Collapse resolution must run on the final code and markers. The steps
	// above can remove lines and mark added and removed lines of a diff.
	e.resolveCollapse(code, resolved, collapseSpec)

	if resolved.Theme != "" && e.hl != nil {
		e.applyThemeOverride(resolved)
	}

	var rendered string
	if resolved.Lang == "ansi" {
		link.ShiftForStripped(resolved.Links, code, ansi.VisibleOffsets)
		lines := ansi.Parse(code)
		rendered = render.RenderBlock(lines, resolved, e.cfg)
	} else {
		if e.expandsTabs(resolved.Lang) {
			link.ShiftForTabs(resolved.Links, code, e.cfg.TabWidth)
		}
		lines, err := e.tokenize(code, resolved.Lang, resolved.Theme)
		if err != nil {
			return "", err
		}
		rendered = render.RenderBlock(lines, resolved, e.cfg)
	}

	if len(e.postRenders) > 0 {
		info := BlockInfo{
			Lang:      resolved.Lang,
			Title:     resolved.Title,
			Frame:     Frame(resolved.Frame),
			RawCode:   resolved.RawCode,
			LineCount: lineCount,
			Theme:     resolved.Theme,
			Meta:      rawMeta,
		}
		for _, fn := range e.postRenders {
			rendered = fn(rendered, info)
		}
	}

	return rendered, nil
}

// applyDiffPrefixes turns the prefixes of a diff into line markers and returns
// the code without them. The block then has the language of the code, and its
// copy button copies the new code.
func (e *Engine) applyDiffPrefixes(code string, resolved *config.ResolvedBlock) string {
	stripped, diffMarkers := diff.ProcessDiffBlock(code)
	link.ShiftForPrefix(resolved.Links, code, stripped)
	resolved.RawCode = e.copyText(diff.NewCode(code, stripped), resolved.Frame)
	resolved.Lang = resolved.DiffLang
	// Diff markers count lines from 1. The renderer uses the displayed line
	// numbers.
	for _, m := range diffMarkers {
		m.Lines = shiftLineRanges(m.Lines, resolved.StartLineNumber-1)
		resolved.LineMarkers = append(resolved.LineMarkers, m)
	}
	return stripped
}

// skipRemovedLines moves markers, focus lines, and collapse ranges to the
// lines they were written for, now that the given lines are gone. It returns
// the adjusted collapse options.
func skipRemovedLines(resolved *config.ResolvedBlock, spec *config.CollapseSpec, removed []int) *config.CollapseSpec {
	adjust := func(ranges []config.LineRange) []config.LineRange {
		var adjusted []config.LineRange
		for _, r := range ranges {
			start, end := r.Start, r.End
			for _, line := range removed {
				if line < r.Start {
					start--
				}
				if line <= r.End {
					end--
				}
			}
			if start <= end {
				adjusted = append(adjusted, config.LineRange{Start: start, End: end})
			}
		}
		return adjusted
	}
	updateLineRanges(resolved, adjust)
	if spec == nil {
		return nil
	}
	adjusted := *spec
	adjusted.Ranges = adjust(spec.Ranges)
	return &adjusted
}

// keepExistingLines cuts markers and focus lines down to the lines that the
// block has, so that counts are right and a huge range costs nothing.
func keepExistingLines(resolved *config.ResolvedBlock, lineCount int) {
	first := resolved.StartLineNumber
	last := first + lineCount - 1
	updateLineRanges(resolved, func(ranges []config.LineRange) []config.LineRange {
		var existing []config.LineRange
		for _, r := range ranges {
			r = config.LineRange{Start: max(r.Start, first), End: min(r.End, last)}
			if r.Start <= r.End {
				existing = append(existing, r)
			}
		}
		return existing
	})
}

// updateLineRanges applies update to the ranges of every line marker and to
// the focus lines. Markers without any line left are dropped.
func updateLineRanges(resolved *config.ResolvedBlock, update func([]config.LineRange) []config.LineRange) {
	var markers []config.LineMarker
	for _, m := range resolved.LineMarkers {
		if m.Lines = update(m.Lines); len(m.Lines) > 0 {
			markers = append(markers, m)
		}
	}
	resolved.LineMarkers = markers
	resolved.FocusLines = update(resolved.FocusLines)
}

// preprocess prepares the code for highlighting. It also returns the numbers
// of the lines that it removed for the title.
func (e *Engine) preprocess(code string, resolved *config.ResolvedBlock) (string, []int) {
	codeLang := resolved.Lang
	if codeLang == "diff" && resolved.DiffLang != "" {
		codeLang = resolved.DiffLang
	}

	var removedLines []int
	if e.cfg.FileNameExtraction && resolved.Title == "" {
		title, modified, removed := frame.SplitFileName(code, codeLang)
		if title != "" {
			resolved.Title = title
			code = modified
			removedLines = removed
		}
	}

	if e.cfg.Links {
		code, resolved.Links = link.ExtractLinks(code)
	}

	if resolved.Frame == config.FrameAuto {
		if e.cfg.FrameDetection && len(removedLines) == 0 {
			resolved.Frame = frame.DetectFrameType(code, resolved.Lang, resolved.Frame)
		} else {
			// A file name comment that became the title marks the code as a file.
			resolved.Frame = config.FrameCode
		}
	}

	if resolved.WithOutput && e.cfg.OutputPanel {
		code = e.splitOutputSection(code, resolved)
	}

	// Highlighters drop the empty line after a final newline, so line counts
	// must not include it.
	code = strings.TrimRight(code, "\n")

	resolved.RawCode = e.copyText(code, resolved.Frame)
	return code, removedLines
}

// copyText returns what the copy button copies for the given code.
func (e *Engine) copyText(code string, frameType int) string {
	if frameType == config.FrameTerminal && e.cfg.TerminalCommentStripping {
		// A block of nothing but comments is meant to be copied as it is.
		if commands := frame.StripTerminalComments(code); strings.TrimSpace(commands) != "" {
			return commands
		}
	}
	return code
}

func (e *Engine) splitOutputSection(code string, resolved *config.ResolvedBlock) string {
	sep := e.cfg.OutputSeparator
	if sep == "" {
		sep = "---output---"
	}
	lines := strings.Split(code, "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) == sep {
			resolved.OutputText = strings.Join(lines[i+1:], "\n")
			return strings.Join(lines[:i], "\n")
		}
	}
	return code
}

func renderMermaidBlock(code string) string {
	return fmt.Sprintf("<pre class=\"mermaid\">%s</pre>\n", html.EscapeString(code))
}

// Tokenize returns raw tokens for consumers building custom HTML.
func (e *Engine) Tokenize(code string, lang string) ([][]Token, error) {
	if e.hl == nil {
		return nil, fmt.Errorf("kazari: no highlighter configured")
	}
	lang = e.cfg.ResolveLanguage(lang)
	return e.hl.Tokenize(code, lang, e.cfg.LightTheme)
}

// CSS returns the full stylesheet for this engine configuration.
func (e *Engine) CSS() string {
	return css.Generate(e.cfg, e.lightColors, e.darkColors)
}

// ThemeCSS returns only theme variables and token switching CSS, without
// structural rules. Use this for secondary engines on multi-engine pages
// where one primary engine provides the full CSS via CSS().
func (e *Engine) ThemeCSS() string {
	return css.GenerateThemeOnly(e.cfg, e.lightColors, e.darkColors)
}

// JS returns the JavaScript module for this engine configuration. It is never
// empty: the script that makes long lines reachable by keyboard is always there.
func (e *Engine) JS() string {
	return js.Generate(e.cfg)
}

// Assets returns CSS and JS with content-hashed filenames.
func (e *Engine) Assets() Assets {
	cssContent := e.CSS()
	jsContent := e.JS()
	return Assets{
		CSS: makeAssetFile(cssContent, "css"),
		JS:  makeAssetFile(jsContent, "js"),
	}
}

// EnableCodeGroups enables code group CSS/JS in engine output.
// Called automatically by kazarimd.CodeGroups(). It mutates the engine
// configuration without synchronization, so call it during setup before
// the engine is shared with concurrent Render, CSS, or JS callers.
func (e *Engine) EnableCodeGroups() {
	e.cfg.CodeGroups = true
}

func (e *Engine) resolveCollapse(code string, resolved *config.ResolvedBlock, spec *config.CollapseSpec) {
	lineCount := strings.Count(code, "\n") + 1

	// Markers, focus lines, and collapse ranges use the displayed line numbers,
	// and so does the renderer. ResolveCollapse counts lines from 1, so shift
	// the numbers on the way in and shift its results back.
	offset := resolved.StartLineNumber - 1
	if spec != nil {
		shifted := *spec
		shifted.Ranges = shiftLineRanges(spec.Ranges, -offset)
		spec = &shifted
	}
	markers := make([]config.LineMarker, len(resolved.LineMarkers))
	for i, m := range resolved.LineMarkers {
		m.Lines = shiftLineRanges(m.Lines, -offset)
		markers[i] = m
	}
	result := collapsible.ResolveCollapse(
		lineCount, spec, e.cfg.Collapsible, code,
		markers, shiftLineRanges(resolved.FocusLines, -offset),
	)
	for i := range result.PreviewSegments {
		result.PreviewSegments[i].Start += offset
		result.PreviewSegments[i].End += offset
	}
	for i := range result.Ranges {
		result.Ranges[i].Start += offset
		result.Ranges[i].End += offset
	}

	resolved.CollapseThreshold = result.Threshold
	resolved.CollapseSegments = result.PreviewSegments
	resolved.CollapseBeyondCap = result.BeyondCapCount
	resolved.CollapseRanges = result.Ranges
	resolved.CollapseConfig = e.cfg.Collapsible
}

// shiftLineRanges returns a copy of ranges with offset added to every line. A
// range can end at any number, such as the largest integer for "to the end".
func shiftLineRanges(ranges []config.LineRange, offset int) []config.LineRange {
	shifted := make([]config.LineRange, len(ranges))
	for i, r := range ranges {
		shifted[i] = config.LineRange{Start: shiftLine(r.Start, offset), End: shiftLine(r.End, offset)}
	}
	return shifted
}

// shiftLine adds offset to a line number and stops at the limits of int.
func shiftLine(line, offset int) int {
	switch {
	case offset > 0 && line > math.MaxInt-offset:
		return math.MaxInt
	case offset < 0 && line < math.MinInt-offset:
		return math.MinInt
	}
	return line + offset
}
