package ansi

import (
	"strings"

	"github.com/frostybee/kazari/internal/color"
)

// Surface holds the theme colors, as hex, that an ANSI token appears on.
type Surface struct {
	EditorFG string
	EditorBG string
	LineBG   string // differs from EditorBG on marked lines
}

const (
	editorFGVar = "var(--kz-editor-fg)"
	editorBGVar = "var(--kz-editor-bg)"

	dimPrefix  = "color-mix(in srgb, "
	dimSuffix  = " 60%, transparent)"
	dimOpacity = 0.6
)

// Readable returns the text color of a token, changed as little as possible to
// reach minContrast on the token's own background or else on its line. fg and
// bg are colors that Parse wrote. A named color keeps its variable, so a value
// that a site sets still wins.
func Readable(fg, bg string, on Surface, minContrast float64) string {
	if on.EditorFG == "" || on.LineBG == "" {
		return fg
	}
	base, opacity := fg, 1.0
	if rest, ok := strings.CutPrefix(fg, dimPrefix); ok {
		base, opacity = strings.TrimSuffix(rest, dimSuffix), dimOpacity
	}
	name, hex := on.resolve(base)
	behind := on.LineBG
	if bg != "" {
		_, behind = on.resolve(bg)
	}

	readable := color.EnsureVisibleContrast(hex, opacity, []string{behind}, minContrast)
	if readable == hex {
		return fg
	}
	if name != "" {
		readable = namedColor(name, readable)
	}
	if opacity < 1 {
		readable = dimPrefix + readable + dimSuffix
	}
	return readable
}

// resolve returns the hex form of a color and, for one of the 16 named colors,
// its variable.
func (on Surface) resolve(c string) (name, hex string) {
	switch c {
	case "", editorFGVar:
		return "", on.EditorFG
	case editorBGVar:
		return "", on.EditorBG
	}
	if inner, ok := strings.CutPrefix(c, "var("); ok {
		name, hex, _ = strings.Cut(strings.TrimSuffix(inner, ")"), ",")
		return name, hex
	}
	return "", c
}

func namedColor(name, hex string) string {
	return "var(" + name + "," + hex + ")"
}
