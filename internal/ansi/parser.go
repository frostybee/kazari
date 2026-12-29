package ansi

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/frostybee/kazari/internal/config"
	"github.com/frostybee/kazari/internal/text"
)

var standardColors = [16]string{
	"#000000", // 0  black
	"#cc0000", // 1  red
	"#4e9a06", // 2  green
	"#c4a000", // 3  yellow
	"#3465a4", // 4  blue
	"#75507b", // 5  magenta
	"#06989a", // 6  cyan
	"#d3d7cf", // 7  white
	"#555753", // 8  bright black
	"#ef2929", // 9  bright red
	"#8ae234", // 10 bright green
	"#fce94f", // 11 bright yellow
	"#729fcf", // 12 bright blue
	"#ad7fa8", // 13 bright magenta
	"#34e2e2", // 14 bright cyan
	"#eeeeec", // 15 bright white
}

var ansiVarNames = [16]string{
	"--kz-ansi-black", "--kz-ansi-red", "--kz-ansi-green", "--kz-ansi-yellow",
	"--kz-ansi-blue", "--kz-ansi-magenta", "--kz-ansi-cyan", "--kz-ansi-white",
	"--kz-ansi-bright-black", "--kz-ansi-bright-red", "--kz-ansi-bright-green",
	"--kz-ansi-bright-yellow", "--kz-ansi-bright-blue", "--kz-ansi-bright-magenta",
	"--kz-ansi-bright-cyan", "--kz-ansi-bright-white",
}

func standardColorVar(idx int) string {
	return "var(" + ansiVarNames[idx] + ")"
}

type state struct {
	fg        string
	bg        string
	fontStyle int
	dim       bool
	inverse   bool
}

func (s *state) reset() {
	*s = state{}
}

// colors returns the text and background color to show. The editor colors
// stand in for the default ones where an effect needs a color to work with.
func (s *state) colors() (fg, bg string) {
	fg, bg = s.fg, s.bg
	if s.inverse {
		fg, bg = bg, fg
		if fg == "" {
			fg = "var(--kz-editor-bg)"
		}
		if bg == "" {
			bg = "var(--kz-editor-fg)"
		}
	}
	if s.dim {
		if fg == "" {
			fg = "var(--kz-editor-fg)"
		}
		fg = "color-mix(in srgb, " + fg + " 60%, transparent)"
	}
	return fg, bg
}

// Parse converts ANSI-escaped text into token lines for rendering.
// SGR escape codes are parsed into colors and font styles. Other control
// sequences, such as cursor movement, have no meaning in a static block. No
// sequence appears in the output tokens.
func Parse(code string) []config.TokenLine {
	rawLines := text.SplitLines(code)
	lines := make([]config.TokenLine, len(rawLines))
	var st state

	for i, raw := range rawLines {
		lines[i] = parseLine(raw, &st)
	}
	return lines
}

func parseLine(line string, st *state) config.TokenLine {
	var tokens []config.MergedToken
	var buf strings.Builder

	flush := func() {
		if buf.Len() == 0 {
			return
		}
		fg, bg := st.colors()
		tokens = append(tokens, config.MergedToken{
			Content:       buf.String(),
			LightColor:    fg,
			DarkColor:     fg,
			LightBG:       bg,
			DarkBG:        bg,
			FontStyle:     st.fontStyle,
			DarkFontStyle: st.fontStyle,
		})
		buf.Reset()
	}

	pos := 0
	for pos < len(line) {
		if end := sequenceEnd(line, pos); end >= 0 {
			flush()
			params := line[pos+2 : end]
			if line[end] == 'm' && strings.Trim(params, "0123456789;") == "" {
				applyParams(params, st)
			}
			pos = end + 1
		} else {
			buf.WriteByte(line[pos])
			pos++
		}
	}
	flush()

	if len(tokens) == 0 {
		tokens = append(tokens, config.MergedToken{Content: ""})
	}
	return config.TokenLine{Tokens: tokens}
}

// sequenceEnd returns the index of the final byte of the control sequence that
// starts at pos, or -1 when none starts there or it is malformed or cut off.
func sequenceEnd(line string, pos int) int {
	if !strings.HasPrefix(line[pos:], "\x1b[") {
		return -1
	}
	for i := pos + 2; i < len(line); i++ {
		b := line[i]
		if b >= 0x40 && b <= 0x7e {
			return i
		}
		if b < 0x20 || b > 0x3f {
			return -1
		}
	}
	return -1
}

// VisibleOffsets returns, for each byte offset in a line up to and including
// its length, the matching offset in the line without its control sequences.
// Offsets inside a sequence map to the place where the sequence was.
func VisibleOffsets(line string) []int {
	offsets := make([]int, len(line)+1)
	visible := 0
	for pos := 0; pos < len(line); {
		if end := sequenceEnd(line, pos); end >= 0 {
			for ; pos <= end; pos++ {
				offsets[pos] = visible
			}
			continue
		}
		offsets[pos] = visible
		visible++
		pos++
	}
	offsets[len(line)] = visible
	return offsets
}

func applyParams(params string, st *state) {
	if params == "" {
		st.reset()
		return
	}
	codes := strings.Split(params, ";")
	for i := 0; i < len(codes); i++ {
		code, err := strconv.Atoi(codes[i])
		if err != nil {
			continue
		}
		switch {
		case code == 0:
			st.reset()
		case code == 1:
			st.fontStyle |= 2 // bold
		case code == 2:
			st.dim = true
		case code == 3:
			st.fontStyle |= 1 // italic
		case code == 4:
			st.fontStyle |= 4 // underline
		case code == 7:
			st.inverse = true
		case code == 9:
			st.fontStyle |= 8 // strikethrough
		case code == 22:
			st.fontStyle &^= 2
			st.dim = false
		case code == 23:
			st.fontStyle &^= 1
		case code == 24:
			st.fontStyle &^= 4
		case code == 27:
			st.inverse = false
		case code == 29:
			st.fontStyle &^= 8
		case code >= 30 && code <= 37:
			st.fg = standardColorVar(code - 30)
		case code == 38:
			i = applyExtendedColor(codes, i, &st.fg)
		case code == 39:
			st.fg = ""
		case code >= 40 && code <= 47:
			st.bg = standardColorVar(code - 40)
		case code == 48:
			i = applyExtendedColor(codes, i, &st.bg)
		case code == 49:
			st.bg = ""
		case code >= 90 && code <= 97:
			st.fg = standardColorVar(code - 82)
		case code >= 100 && code <= 107:
			st.bg = standardColorVar(code - 92)
		}
	}
}

func applyExtendedColor(codes []string, i int, target *string) int {
	if i+1 >= len(codes) {
		return i
	}
	mode, err := strconv.Atoi(codes[i+1])
	if err != nil {
		return i
	}
	switch mode {
	case 5:
		if i+2 >= len(codes) {
			return i + 1
		}
		n, err := strconv.Atoi(codes[i+2])
		if err != nil || n < 0 || n > 255 {
			return i + 2
		}
		*target = color256(n)
		return i + 2
	case 2:
		if i+4 >= len(codes) {
			return i + 1
		}
		r, err1 := strconv.Atoi(codes[i+2])
		g, err2 := strconv.Atoi(codes[i+3])
		b, err3 := strconv.Atoi(codes[i+4])
		if err1 != nil || err2 != nil || err3 != nil {
			return i + 4
		}
		*target = fmt.Sprintf("#%02x%02x%02x", clamp(r), clamp(g), clamp(b))
		return i + 4
	}
	return i + 1
}

func color256(n int) string {
	if n < 16 {
		return standardColors[n]
	}
	if n < 232 {
		n -= 16
		b := n % 6
		n /= 6
		g := n % 6
		r := n / 6
		return fmt.Sprintf("#%02x%02x%02x", cubeValue(r), cubeValue(g), cubeValue(b))
	}
	v := 8 + (n-232)*10
	return fmt.Sprintf("#%02x%02x%02x", v, v, v)
}

func cubeValue(i int) int {
	if i == 0 {
		return 0
	}
	return 55 + i*40
}

func clamp(v int) int {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return v
}

