package render

import (
	"fmt"
	"html"
	"strings"

	"github.com/frostybee/kazari/internal/collapsible"
	"github.com/frostybee/kazari/internal/config"
	"github.com/frostybee/kazari/internal/locale"
)

func buildCollapseRangeMap(ranges []config.CollapseRange) map[int]int {
	if len(ranges) == 0 {
		return nil
	}
	m := make(map[int]int)
	for i, cr := range ranges {
		for line := cr.Start; line <= cr.End; line++ {
			m[line] = i
		}
	}
	return m
}

func (lctx *lineContext) inCollapseRange(lineNum int) (int, bool) {
	if lctx.collapseRangeMap == nil {
		return 0, false
	}
	idx, ok := lctx.collapseRangeMap[lineNum]
	return idx, ok
}

func (lctx *lineContext) hasVisibleLineAfter(lineNum int) bool {
	for _, seg := range lctx.resolved.CollapseSegments {
		if seg.Start > lineNum {
			return true
		}
	}
	return false
}

func (lctx *lineContext) inCollapseRangeEnd(lineNum int) bool {
	idx, ok := lctx.collapseRangeMap[lineNum]
	if !ok {
		return false
	}
	return lineNum == lctx.resolved.CollapseRanges[idx].End
}

func buildThresholdVisibleSet(segments []config.PreviewSegment) map[int]bool {
	if len(segments) == 0 {
		return nil
	}
	m := make(map[int]bool)
	for _, seg := range segments {
		for line := seg.Start; line <= seg.End; line++ {
			m[line] = true
		}
	}
	return m
}

// startsCollapsed reports whether a threshold block is closed on page load.
func startsCollapsed(resolved *config.ResolvedBlock) bool {
	return resolved.CollapseConfig == nil || resolved.CollapseConfig.DefaultCollapsed
}

// countHiddenLines counts the lines that the threshold preview hides. Lines in
// a collapse range are not counted, because they keep their own summary row.
func countHiddenLines(lineCount int, resolved *config.ResolvedBlock) int {
	visible := buildThresholdVisibleSet(resolved.CollapseSegments)
	if !resolved.CollapseThreshold || visible == nil {
		return 0
	}
	inRange := buildCollapseRangeMap(resolved.CollapseRanges)
	hidden := 0
	for i := 0; i < lineCount; i++ {
		lineNum := resolved.StartLineNumber + i
		if _, ok := inRange[lineNum]; !ok && !visible[lineNum] {
			hidden++
		}
	}
	return hidden
}

// collapseTexts returns the texts of the two buttons that open and close a
// threshold block, so the bar and the toolbar always say the same.
func collapseTexts(resolved *config.ResolvedBlock, cfg *config.Config) (expandText, collapseText string) {
	custom := ""
	collapseText = cfg.UIStrings.CollapseButtonText
	if resolved.CollapseConfig != nil {
		custom = resolved.CollapseConfig.ExpandButtonText
		if resolved.CollapseConfig.CollapseButtonText != "" {
			collapseText = resolved.CollapseConfig.CollapseButtonText
		}
	}
	return locale.ExpandText(cfg.UIStrings, custom, resolved.CollapseHidden, resolved.CollapseBeyondCap), collapseText
}

func renderSummaryLine(sb *strings.Builder, resolved *config.ResolvedBlock, cr config.CollapseRange, cfg *config.Config) {
	sb.WriteString("<summary>")
	sb.WriteString("<div class=\"kz-line\">")
	renderEmptyGutter(sb, resolved)

	indentStyle := ""
	if cr.MinIndent > 0 && resolved.CollapseConfig != nil && resolved.CollapseConfig.PreserveIndent {
		indentStyle = fmt.Sprintf(" style=\"--kz-indent:%dch\"", cr.MinIndent)
	}

	sb.WriteString(fmt.Sprintf("<div class=\"kz-code\"%s>", indentStyle))
	sb.WriteString("<span class=\"expand\" aria-hidden=\"true\"></span>")
	sb.WriteString("<span class=\"collapse\" aria-hidden=\"true\"></span>")
	sb.WriteString(fmt.Sprintf("<span class=\"text\">%s</span>", collapsible.SummaryText(cr.LineCount, cfg.UIStrings)))
	sb.WriteString("</div>")
	sb.WriteString("</div>")
	sb.WriteString("</summary>")
}

func renderCollapseRangeOpen(sb *strings.Builder, resolved *config.ResolvedBlock, cr config.CollapseRange, cfg *config.Config) {
	switch cr.Style {
	case config.CollapseCollapsibleStart, config.CollapseCollapsibleEnd:
		className := "collapsible-start"
		if cr.Style == config.CollapseCollapsibleEnd {
			className = "collapsible-end"
		}
		sb.WriteString(fmt.Sprintf(`<div class="kz-section %s">`, className))
		sb.WriteString("<details>")
		renderSummaryLine(sb, resolved, cr, cfg)
		sb.WriteString("</details>")
		sb.WriteString(`<div class="content-lines">`)

	default:
		sb.WriteString("<details class=\"kz-section\">")
		renderSummaryLine(sb, resolved, cr, cfg)
	}
}

func renderCollapseRangeClose(sb *strings.Builder, cr config.CollapseRange) {
	switch cr.Style {
	case config.CollapseCollapsibleStart, config.CollapseCollapsibleEnd:
		sb.WriteString("</div></div>")
	default:
		sb.WriteString("</details>")
	}
}

func renderEmptyGutter(sb *strings.Builder, resolved *config.ResolvedBlock) {
	if resolved.LineNumbers {
		sb.WriteString(`<div class="kz-gutter"><div class="kz-ln"></div></div>`)
	}
}

func renderGapIndicator(sb *strings.Builder, resolved *config.ResolvedBlock) {
	sb.WriteString("<div class=\"kz-line kz-gap\">")
	renderEmptyGutter(sb, resolved)
	sb.WriteString("<div class=\"kz-code\"><span class=\"kz-gap-indicator\" aria-hidden=\"true\">⋮</span><span class=\"sr-only\">Lines hidden</span></div>")
	sb.WriteString("</div>")
}

func renderHiddenLine(sb *strings.Builder, line TokenLine, lineNum int, lctx *lineContext) {
	classes := "kz-line kz-hidden"
	extraClasses, markerType, _ := resolveMarkerClasses(lineNum, lctx)
	classes += extraClasses

	sb.WriteString(fmt.Sprintf("<div class=\"%s\">", classes))
	if lctx.resolved.LineNumbers {
		sb.WriteString(fmt.Sprintf("<div class=\"kz-gutter\"><div class=\"kz-ln\" aria-hidden=\"true\">%d</div></div>", lineNum))
	}
	sb.WriteString("<div class=\"kz-code\">")
	renderTokens(sb, line.Tokens, lctx, markerType)
	sb.WriteString("</div></div>")
}

func renderCollapseContentStart(sb *strings.Builder, resolved *config.ResolvedBlock) {
	if resolved.CollapseThreshold {
		sb.WriteString("<div class=\"kz-collapse-content\">")
	}
}

func renderCollapseContentEnd(sb *strings.Builder, resolved *config.ResolvedBlock) {
	if resolved.CollapseThreshold {
		sb.WriteString("<div class=\"kz-collapse-gradient\"></div>")
		sb.WriteString("</div>")
	}
}

func renderCollapseBar(sb *strings.Builder, resolved *config.ResolvedBlock, cfg *config.Config) {
	expandText, collapseText := collapseTexts(resolved, cfg)
	expandedAnnouncement := cfg.UIStrings.ExpandedAnnouncement
	collapsedAnnouncement := cfg.UIStrings.CollapsedAnnouncement
	if resolved.CollapseConfig != nil {
		if resolved.CollapseConfig.ExpandedAnnouncement != "" {
			expandedAnnouncement = resolved.CollapseConfig.ExpandedAnnouncement
		}
		if resolved.CollapseConfig.CollapsedAnnouncement != "" {
			collapsedAnnouncement = resolved.CollapseConfig.CollapsedAnnouncement
		}
	}

	expanded := "false"
	buttonText := expandText
	if !startsCollapsed(resolved) {
		expanded = "true"
		buttonText = collapseText
	}

	sb.WriteString("<div class=\"kz-collapse-bar\">")
	sb.WriteString(fmt.Sprintf(
		"<button class=\"kz-collapse-btn\" aria-expanded=\"%s\" data-expand=\"%s\" data-collapse=\"%s\" data-expanded-msg=\"%s\" data-collapsed-msg=\"%s\">%s</button>",
		expanded,
		html.EscapeString(expandText),
		html.EscapeString(collapseText),
		html.EscapeString(expandedAnnouncement),
		html.EscapeString(collapsedAnnouncement),
		html.EscapeString(buttonText),
	))
	sb.WriteString("</div>")
	sb.WriteString("<div class=\"kz-sr-announce\" aria-live=\"polite\"></div>")
}
