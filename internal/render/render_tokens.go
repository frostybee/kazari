package render

import (
	"fmt"
	"html"
	"strings"

	"github.com/frostybee/kazari/internal/config"
)

// defaultStyleVars renames the token color variables of a block's default
// style to the ones that <code> carries. The names must differ: a token
// without a color of its own would otherwise inherit --sl or --sd.
var defaultStyleVars = strings.NewReplacer("--sl:", "--kz-fg-light:", "--sd:", "--kz-fg-dark:")

// styleKey identifies everything that a token's style depends on.
type styleKey struct {
	token  config.MergedToken // Content is always empty
	marked bool
	mark   lineMark
}

// buildTokenStyle returns the escaped inline style of a token, or "" when it has none.
func buildTokenStyle(tok MergedToken, lctx *lineContext, mark *lineMark) string {
	tok.Content = ""
	key := styleKey{token: tok}
	if mark != nil {
		key.marked = true
		key.mark = *mark
	}
	if style, ok := lctx.styleCache[key]; ok {
		return style
	}
	style := computeTokenStyle(tok, lctx, mark)
	if lctx.styleCache != nil {
		lctx.styleCache[key] = style
	}
	return style
}

// tokenRun joins neighboring tokens that have the same style, so that they
// share one span. Text in the block's default style gets no span at all.
type tokenRun struct {
	sb    *strings.Builder
	lctx  *lineContext
	style string
	open  bool
}

func (r *tokenRun) add(tok MergedToken, mark *lineMark) {
	style := buildTokenStyle(tok, r.lctx, mark)
	if !r.open || style != r.style {
		r.flush()
		r.style = style
		r.open = true
		if style != r.lctx.defaultStyle {
			if style != "" {
				r.sb.WriteString(fmt.Sprintf("<span style=\"%s\">", style))
			} else {
				r.sb.WriteString("<span>")
			}
		}
	}
	r.sb.WriteString(html.EscapeString(tok.Content))
}

func (r *tokenRun) flush() {
	if r.open && r.style != r.lctx.defaultStyle {
		r.sb.WriteString("</span>")
	}
	r.open = false
}

// renderTokens writes a line's tokens without inline markers or links.
func renderTokens(sb *strings.Builder, tokens []MergedToken, lctx *lineContext, mark *lineMark) {
	run := tokenRun{sb: sb, lctx: lctx}
	for _, tok := range tokens {
		if tok.Content != "" {
			run.add(tok, mark)
		}
	}
	run.flush()
}

// findDefaultStyle returns the color-only style that most runs of the block
// share. It is written once on <code>, and plain text inherits it.
//
// It returns "" when any token lacks a color, because that token shows the
// inherited color and would change with a default in place.
func findDefaultStyle(lines []TokenLine, lctx *lineContext) string {
	counts := make(map[string]int)
	best := ""
	for i, line := range lines {
		_, mark, _ := resolveMarkerClasses(lctx.resolved.StartLineNumber+i, lctx)
		prev := ""
		for _, tok := range line.Tokens {
			if tok.Content == "" {
				continue
			}
			if tok.LightColor == "" || (lctx.dualTheme && tok.DarkColor == "") {
				return ""
			}
			style := buildTokenStyle(tok, lctx, mark)
			if style == prev {
				continue
			}
			prev = style
			if tok.LightBG != "" || tok.DarkBG != "" || tok.FontStyle > 0 || tok.DarkFontStyle > 0 {
				continue
			}
			counts[style]++
			if counts[style] > counts[best] {
				best = style
			}
		}
	}
	if counts[best] < 2 {
		return ""
	}
	return best
}
