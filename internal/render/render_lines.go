package render

import (
	"fmt"
	"html"
	"strings"

	"github.com/frostybee/kazari/internal/ansi"
	"github.com/frostybee/kazari/internal/color"
	"github.com/frostybee/kazari/internal/config"
	"github.com/frostybee/kazari/internal/link"
	"github.com/frostybee/kazari/internal/locale"
	"github.com/frostybee/kazari/internal/marker"
)

type MergedToken = config.MergedToken
type TokenLine = config.TokenLine

const externalLinkSVG = `<svg class="kz-link-icon" aria-hidden="true" fill="none" stroke="currentColor" viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 6H6a2 2 0 00-2 2v10a2 2 0 002 2h10a2 2 0 002-2v-4M14 4h6m0 0v6m0-6L10 14"/></svg>`

type lineContext struct {
	resolved         *config.ResolvedBlock
	cfg              *config.Config
	dualTheme        bool
	resolvedMarkers  map[int]marker.ResolvedLine
	focusSet         map[int]bool
	hasFocus         bool
	collapseRangeMap map[int]int
	thresholdVisible map[int]bool
	contrastCache    map[string]string
	styleCache       map[styleKey]string
	defaultStyle     string // style that plain text inherits from <code>; "" when there is none
}

func renderPreCode(sb *strings.Builder, lines []TokenLine, resolved *config.ResolvedBlock, cfg *config.Config, dualTheme bool) {
	lctx := &lineContext{
		resolved:         resolved,
		cfg:              cfg,
		dualTheme:        dualTheme,
		resolvedMarkers:  marker.ResolveLineMarkers(resolved.LineMarkers),
		focusSet:         marker.ResolveFocusSet(resolved.FocusLines),
		hasFocus:         len(resolved.FocusLines) > 0,
		collapseRangeMap: buildCollapseRangeMap(resolved.CollapseRanges),
		thresholdVisible: buildThresholdVisibleSet(resolved.CollapseSegments),
		contrastCache:    make(map[string]string),
		styleCache:       make(map[styleKey]string),
	}
	lctx.defaultStyle = findDefaultStyle(lines, lctx)

	preClass := ""
	if resolved.Wrap {
		preClass = " class=\"wrap\""
	}
	sb.WriteString(fmt.Sprintf("<pre%s data-language=\"%s\"%s>", preClass, html.EscapeString(resolved.Lang), scrollLabelAttr(codeName(resolved, cfg), cfg)))

	lnWidth := 0
	if resolved.LineNumbers {
		endNum := resolved.StartLineNumber + len(lines) - 1
		maxDigits := max(digitCount(resolved.StartLineNumber), digitCount(endNum))
		if maxDigits > 2 {
			lnWidth = maxDigits
		}
	}
	renderCodeOpen(sb, lctx, lnWidth)

	for i, line := range lines {
		lineNum := resolved.StartLineNumber + i

		if rangeIdx, inRange := lctx.inCollapseRange(lineNum); inRange {
			cr := resolved.CollapseRanges[rangeIdx]
			if lineNum == cr.Start {
				renderCollapseRangeOpen(sb, resolved, cr, cfg)
			}
			renderLine(sb, line, lineNum, lctx, "")
			// A highlighter can return fewer lines than the code has.
			if lineNum == cr.End || i == len(lines)-1 {
				renderCollapseRangeClose(sb, cr)
			}
			continue
		}

		if resolved.CollapseThreshold && lctx.thresholdVisible != nil {
			if !lctx.thresholdVisible[lineNum] {
				if len(resolved.CollapseSegments) > 1 {
					prevVisible := lctx.thresholdVisible[lineNum-1] || lctx.inCollapseRangeEnd(lineNum-1)
					nextVisibleExists := lctx.hasVisibleLineAfter(lineNum)
					if prevVisible && nextVisibleExists {
						renderGapIndicator(sb, resolved)
					}
				}
				renderLine(sb, line, lineNum, lctx, " kz-hidden")
				continue
			}
		}

		renderLine(sb, line, lineNum, lctx, "")
	}

	sb.WriteString("</code></pre>")
}

// codeName returns what a reader knows the code by: its title or its language.
func codeName(resolved *config.ResolvedBlock, cfg *config.Config) string {
	switch {
	case resolved.Title != "":
		return resolved.Title
	case resolved.Lang != "":
		return displayLang(resolved.Lang)
	default:
		return cfg.UIStrings.CodeGroupFallback
	}
}

// scrollLabelAttr carries the accessible name that the script gives a code
// area while its lines are too long to fit.
func scrollLabelAttr(name string, cfg *config.Config) string {
	return fmt.Sprintf(" data-kz-scroll-label=\"%s\"", html.EscapeString(locale.FormatScrollLabel(cfg.UIStrings, name)))
}

func renderCodeOpen(sb *strings.Builder, lctx *lineContext, lnWidth int) {
	classes := ""
	if lctx.hasFocus {
		classes = " class=\"has-focus\""
	}
	var styles []string
	if lnWidth > 0 {
		styles = append(styles, fmt.Sprintf("--kz-ln-width:%dch", lnWidth))
	}
	if lctx.defaultStyle != "" {
		styles = append(styles, defaultStyleVars.Replace(lctx.defaultStyle))
	}
	if len(styles) > 0 {
		sb.WriteString(fmt.Sprintf("<code%s style=\"%s\">", classes, strings.Join(styles, ";")))
	} else {
		sb.WriteString(fmt.Sprintf("<code%s>", classes))
	}
}

// lineMark is the marker of a line. The line that carries the label of a range
// has a stronger background than the others.
type lineMark struct {
	kind    config.MarkerType
	labeled bool
}

func resolveMarkerClasses(lineNum int, lctx *lineContext) (extraClasses string, mark *lineMark, labelAttr string) {
	if entry, ok := lctx.resolvedMarkers[lineNum]; ok && entry.HasMark {
		extraClasses = " highlight"
		mark = &lineMark{kind: entry.Type, labeled: entry.Label != ""}
		switch entry.Type {
		case config.MarkerMark:
			extraClasses += " mark"
		case config.MarkerDel:
			extraClasses += " del"
		case config.MarkerIns:
			extraClasses += " ins"
		}
		if entry.Label != "" {
			extraClasses += " tm-label"
			labelAttr = fmt.Sprintf(" data-label=\"%s\"", html.EscapeString(entry.Label))
		}
	}
	if lctx.hasFocus && lctx.focusSet[lineNum] {
		extraClasses += " focused"
	}
	return
}

// markWordAttr carries the word that screen readers hear where a run of marked
// lines starts. The stylesheet shows it as generated text, which is never
// selected or copied.
func markWordAttr(lineNum int, mark *lineMark, lctx *lineContext) string {
	if mark == nil {
		return ""
	}
	prev := lctx.resolvedMarkers[lineNum-1]
	section, inSection := lctx.inCollapseRange(lineNum)
	prevSection, prevInSection := lctx.inCollapseRange(lineNum - 1)
	sameSection := inSection == prevInSection && section == prevSection
	if prev.HasMark && prev.Type == mark.kind && !mark.labeled && sameSection {
		return ""
	}
	word := lctx.cfg.UIStrings.MarkedLines
	switch mark.kind {
	case config.MarkerIns:
		word = lctx.cfg.UIStrings.AddedLines
	case config.MarkerDel:
		word = lctx.cfg.UIStrings.RemovedLines
	}
	return fmt.Sprintf(" data-kz-mark=\"%s\"", html.EscapeString(word))
}

// renderLine writes one line. hiddenClass is " kz-hidden" for the lines that a
// collapsed preview hides, and empty for the others.
func renderLine(sb *strings.Builder, line TokenLine, lineNum int, lctx *lineContext, hiddenClass string) {
	classes := "kz-line" + hiddenClass
	extraClasses, mark, labelAttr := resolveMarkerClasses(lineNum, lctx)
	classes += extraClasses

	tokens := line.Tokens
	indentAttr := ""
	indentWS := ""
	if lctx.resolved.Wrap {
		ws, rest := splitLeadingWhitespace(line.Tokens)
		indent := lctx.resolved.HangingIndent
		if lctx.resolved.PreserveIndent {
			indent += len(ws)
		}
		if indent > 0 {
			indentAttr = fmt.Sprintf(" style=\"--kz-indent:%dch\"", indent)
			indentWS = ws
			tokens = rest
		}
	}

	sb.WriteString(fmt.Sprintf("<div class=\"%s\"%s>", classes, markWordAttr(lineNum, mark, lctx)))
	if lctx.resolved.LineNumbers {
		sb.WriteString(fmt.Sprintf("<div class=\"kz-gutter\"><div class=\"kz-ln\" aria-hidden=\"true\">%d</div></div>", lineNum))
	}
	sb.WriteString(fmt.Sprintf("<div class=\"kz-code\"%s%s>", labelAttr, indentAttr))
	if indentWS != "" {
		sb.WriteString(fmt.Sprintf("<span class=\"indent\">%s</span>", indentWS))
	}
	lineIdx := lineNum - lctx.resolved.StartLineNumber
	hasInlineMarkers := len(lctx.resolved.InlineMarkers) > 0
	var links []config.LinkAnnotation
	if lineIdx >= 0 && lineIdx < len(lctx.resolved.Links) {
		// A wrapped line keeps its indentation in a span of its own.
		links = link.MoveBack(lctx.resolved.Links[lineIdx], len(indentWS))
	}
	hasLinks := len(links) > 0

	if hasInlineMarkers || hasLinks {
		var annotated []marker.TokenWithSegments
		switch {
		case hasInlineMarkers && hasLinks:
			annotated = marker.ProcessInlineMarkersAndLinks(tokens, lctx.resolved.InlineMarkers, links)
		case hasLinks:
			annotated = marker.ProcessLinks(tokens, links)
		default:
			annotated = marker.ProcessInlineMarkers(tokens, lctx.resolved.InlineMarkers)
		}
		run := tokenRun{sb: sb, lctx: lctx}
		for _, at := range annotated {
			if at.Token.Content == "" {
				continue
			}
			if !hasInlineMarker(at) {
				run.add(at.Token, mark)
				continue
			}
			run.flush()
			renderAnnotatedToken(sb, at, lctx, mark)
		}
		run.flush()
	} else {
		renderTokens(sb, tokens, lctx, mark)
	}
	sb.WriteString("</div></div>")
}

func splitLeadingWhitespace(tokens []MergedToken) (string, []MergedToken) {
	var ws strings.Builder
	for i, tok := range tokens {
		trimmed := strings.TrimLeft(tok.Content, " \t")
		ws.WriteString(tok.Content[:len(tok.Content)-len(trimmed)])
		if trimmed != "" {
			rest := make([]MergedToken, len(tokens)-i)
			copy(rest, tokens[i:])
			rest[0].Content = trimmed
			return ws.String(), rest
		}
	}
	return ws.String(), nil
}

func markerElement(mtype config.MarkerType) string {
	switch mtype {
	case config.MarkerIns:
		return "ins"
	case config.MarkerDel:
		return "del"
	default:
		return "mark"
	}
}

// markerOpenTag returns the start tag of a marked piece of text. Its classes
// remove the border where the marker goes on in the next piece.
func markerOpenTag(m *marker.InlineAnnotation) string {
	var classes []string
	if m.OpenStart {
		classes = append(classes, "open-start")
	}
	if m.OpenEnd {
		classes = append(classes, "open-end")
	}
	if len(classes) == 0 {
		return "<" + markerElement(m.Type) + ">"
	}
	return fmt.Sprintf("<%s class=\"%s\">", markerElement(m.Type), strings.Join(classes, " "))
}

func hasInlineMarker(at marker.TokenWithSegments) bool {
	for _, seg := range at.Segments {
		if seg.Marker != nil {
			return true
		}
	}
	return false
}

// renderAnnotatedToken writes a token that has at least one inline marker or link.
func renderAnnotatedToken(sb *strings.Builder, at marker.TokenWithSegments, lctx *lineContext, mark *lineMark) {
	allOneSegmentSpanning := len(at.Segments) == 1 && at.Segments[0].Marker != nil &&
		(at.Segments[0].Marker.OpenStart || at.Segments[0].Marker.OpenEnd)

	if allOneSegmentSpanning {
		seg := at.Segments[0]
		isLinkOnly := seg.Marker.Link != "" && seg.Marker.Type == config.MarkerNone
		if isLinkOnly {
			escapedLink := html.EscapeString(seg.Marker.Link)
			sb.WriteString(fmt.Sprintf("<a class=\"kz-link\" href=\"%s\" target=\"_blank\" rel=\"noopener noreferrer\">", escapedLink))
			style := buildTokenStyle(at.Token, lctx, mark)
			if style != "" {
				sb.WriteString(fmt.Sprintf("<span style=\"%s\">", style))
			} else {
				sb.WriteString("<span>")
			}
			sb.WriteString(html.EscapeString(seg.Content))
			sb.WriteString("</span>")
			if !seg.Marker.LinkOpenEnd {
				sb.WriteString(externalLinkSVG)
			}
			sb.WriteString("</a>")
			return
		}
		elem := markerElement(seg.Marker.Type)
		if seg.Marker.Link != "" {
			escapedLink := html.EscapeString(seg.Marker.Link)
			sb.WriteString(fmt.Sprintf("<a class=\"kz-link\" href=\"%s\" target=\"_blank\" rel=\"noopener noreferrer\">", escapedLink))
		}
		sb.WriteString(markerOpenTag(seg.Marker))
		style := buildTokenStyle(at.Token, lctx, mark)
		if style != "" {
			sb.WriteString(fmt.Sprintf("<span style=\"%s\">", style))
		} else {
			sb.WriteString("<span>")
		}
		sb.WriteString(html.EscapeString(seg.Content))
		sb.WriteString("</span>")
		sb.WriteString(fmt.Sprintf("</%s>", elem))
		if seg.Marker.Link != "" {
			if !seg.Marker.LinkOpenEnd {
				sb.WriteString(externalLinkSVG)
			}
			sb.WriteString("</a>")
		}
		return
	}

	style := buildTokenStyle(at.Token, lctx, mark)
	if style != "" {
		sb.WriteString(fmt.Sprintf("<span style=\"%s\">", style))
	} else {
		sb.WriteString("<span>")
	}
	for _, seg := range at.Segments {
		if seg.Marker != nil {
			if seg.Marker.Link != "" && seg.Marker.Type == config.MarkerNone {
				escapedLink := html.EscapeString(seg.Marker.Link)
				sb.WriteString(fmt.Sprintf("<a class=\"kz-link\" href=\"%s\" target=\"_blank\" rel=\"noopener noreferrer\">", escapedLink))
				sb.WriteString(html.EscapeString(seg.Content))
				if !seg.Marker.LinkOpenEnd {
					sb.WriteString(externalLinkSVG)
				}
				sb.WriteString("</a>")
			} else {
				elem := markerElement(seg.Marker.Type)
				if seg.Marker.Link != "" {
					escapedLink := html.EscapeString(seg.Marker.Link)
					sb.WriteString(fmt.Sprintf("<a class=\"kz-link\" href=\"%s\" target=\"_blank\" rel=\"noopener noreferrer\">", escapedLink))
				}
				sb.WriteString(markerOpenTag(seg.Marker))
				sb.WriteString(html.EscapeString(seg.Content))
				sb.WriteString(fmt.Sprintf("</%s>", elem))
				if seg.Marker.Link != "" {
					if !seg.Marker.LinkOpenEnd {
						sb.WriteString(externalLinkSVG)
					}
					sb.WriteString("</a>")
				}
			}
		} else {
			sb.WriteString(html.EscapeString(seg.Content))
		}
	}
	sb.WriteString("</span>")
}

// lightSurface returns the light colors behind the tokens of a line. A theme
// of the block wins over the theme of the page.
func (lctx *lineContext) lightSurface(mark *lineMark) ansi.Surface {
	on := ansi.Surface{EditorFG: lctx.cfg.LightEditorFG, EditorBG: lctx.cfg.LightEditorBG}
	if r := lctx.resolved; r.LightEditorBG != "" {
		on = ansi.Surface{EditorFG: r.LightEditorFG, EditorBG: r.LightEditorBG}
	}
	markers := lctx.cfg.LightMarkerBGs
	if lctx.resolved.LightMarkerBGs != nil {
		markers = lctx.resolved.LightMarkerBGs
	}
	on.LineBG = lineBG(on.EditorBG, markers, mark)
	return on
}

func (lctx *lineContext) darkSurface(mark *lineMark) ansi.Surface {
	on := ansi.Surface{EditorFG: lctx.cfg.DarkEditorFG, EditorBG: lctx.cfg.DarkEditorBG}
	if r := lctx.resolved; r.DarkEditorBG != "" {
		on = ansi.Surface{EditorFG: r.DarkEditorFG, EditorBG: r.DarkEditorBG}
	}
	markers := lctx.cfg.DarkMarkerBGs
	if lctx.resolved.DarkMarkerBGs != nil {
		markers = lctx.resolved.DarkMarkerBGs
	}
	on.LineBG = lineBG(on.EditorBG, markers, mark)
	return on
}

func lineBG(editorBG string, markers *config.MarkerEffectiveBGs, mark *lineMark) string {
	if mark == nil || markers == nil {
		return editorBG
	}
	return markers.BG(mark.kind, mark.labeled)
}

// readableColor corrects the text color of a token. Only the tokens of an ANSI
// block are measured on a background of their own.
func (lctx *lineContext) readableColor(tokenColor, tokenBG string, on ansi.Surface) string {
	if lctx.resolved.Lang != "ansi" {
		if tokenColor == "" || on.LineBG == "" {
			return tokenColor
		}
		return adjustContrast(tokenColor, on.LineBG, lctx.cfg.MinContrast, lctx.contrastCache)
	}
	key := strings.Join([]string{tokenColor, tokenBG, on.EditorBG, on.LineBG}, "|")
	if hit, ok := lctx.contrastCache[key]; ok {
		return hit
	}
	readable := ansi.Readable(tokenColor, tokenBG, on, lctx.cfg.MinContrast)
	lctx.contrastCache[key] = readable
	return readable
}

func computeTokenStyle(tok MergedToken, lctx *lineContext, mark *lineMark) string {
	var parts []string

	lightColor := tok.LightColor
	darkColor := tok.DarkColor

	if lctx.cfg.MinContrast > 0 {
		lightColor = lctx.readableColor(lightColor, tok.LightBG, lctx.lightSurface(mark))
		darkColor = lctx.readableColor(darkColor, tok.DarkBG, lctx.darkSurface(mark))
	}

	if lightColor != "" {
		parts = append(parts, fmt.Sprintf("--sl:%s", lightColor))
	}
	if lctx.dualTheme && darkColor != "" {
		parts = append(parts, fmt.Sprintf("--sd:%s", darkColor))
	}
	if tok.LightBG != "" {
		parts = append(parts, fmt.Sprintf("--slbg:%s", tok.LightBG))
	}
	if lctx.dualTheme && tok.DarkBG != "" {
		parts = append(parts, fmt.Sprintf("--sdbg:%s", tok.DarkBG))
	}

	// The dark theme uses the light theme's font style unless it has its own.
	light := fontStyleValues(tok.FontStyle)
	dark := light
	if lctx.dualTheme {
		dark = fontStyleValues(tok.DarkFontStyle)
	}
	for i, prop := range fontStyleProps {
		if light[i] != "" {
			parts = append(parts, prop.lightVar+":"+light[i])
		}
		if dark[i] == light[i] {
			continue
		}
		if dark[i] == "" {
			dark[i] = prop.initial
		}
		parts = append(parts, prop.darkVar+":"+dark[i])
	}

	return html.EscapeString(strings.Join(parts, ";"))
}

// fontStyleProps lists the variables of a token's font style, weight, and
// decoration, with the value that undoes the light theme's.
var fontStyleProps = [3]struct{ lightVar, darkVar, initial string }{
	{"--sfs", "--sdfs", "normal"},
	{"--sfw", "--sdfw", "normal"},
	{"--std", "--sdtd", "none"},
}

// fontStyleValues returns the CSS values for fontStyleProps, empty when unset.
func fontStyleValues(style int) [3]string {
	var values [3]string
	if style&config.FontStyleItalic != 0 {
		values[0] = "italic"
	}
	if style&config.FontStyleBold != 0 {
		values[1] = "bold"
	}
	var decorations []string
	if style&config.FontStyleUnderline != 0 {
		decorations = append(decorations, "underline")
	}
	if style&config.FontStyleStrikethrough != 0 {
		decorations = append(decorations, "line-through")
	}
	values[2] = strings.Join(decorations, " ")
	return values
}

func adjustContrast(tokenColor, effectiveBG string, minContrast float64, cache map[string]string) string {
	key := tokenColor + "|" + effectiveBG
	if adjusted, ok := cache[key]; ok {
		return adjusted
	}
	adjusted := color.EnsureContrastOnBackground(tokenColor, effectiveBG, minContrast)
	cache[key] = adjusted
	return adjusted
}

func digitCount(n int) int {
	extra := 0
	if n < 0 {
		extra = 1
		n = -n
	}
	if n == 0 {
		return 1 + extra
	}
	count := 0
	for n > 0 {
		count++
		n /= 10
	}
	return count + extra
}

func hasDualTheme(lines []TokenLine) bool {
	for _, line := range lines {
		for _, tok := range line.Tokens {
			if tok.DarkColor != "" {
				return true
			}
		}
	}
	return false
}
