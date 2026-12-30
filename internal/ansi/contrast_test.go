package ansi

import (
	"regexp"
	"strings"
	"testing"

	"github.com/frostybee/kazari/internal/color"
)

var (
	onWhite = Surface{EditorFG: "#24292e", EditorBG: "#ffffff", LineBG: "#ffffff"}
	onBlack = Surface{EditorFG: "#e1e4e8", EditorBG: "#24292e", LineBG: "#24292e"}
	hexRE   = regexp.MustCompile(`#[0-9a-f]{6}`)
)

const wanted = 5.5

func TestReadable_NamedColorsReachTheContrast(t *testing.T) {
	for _, on := range []Surface{onWhite, onBlack} {
		for i, name := range ansiVarNames {
			got := Readable(standardColorVar(i), "", on, wanted)
			if !strings.HasPrefix(got, "var("+name+",#") {
				t.Fatalf("%s must keep its variable, got %q", name, got)
			}
			if ratio := color.VisibleContrast(hexRE.FindString(got), 1, on.EditorBG); ratio < wanted {
				t.Errorf("%s on %s: contrast %.2f", got, on.EditorBG, ratio)
			}
		}
	}
}

func TestReadable_MeasuresOnTheBackgroundOfTheToken(t *testing.T) {
	red := standardColorVar(1)
	for _, bg := range []string{red, "#cc0000", "#ffff00", "#0000ff", editorFGVar} {
		for _, fg := range []string{"", red, "#cc0000", editorBGVar} {
			got := Readable(fg, bg, onWhite, wanted)
			_, behind := onWhite.resolve(bg)
			_, text := onWhite.resolve(got)
			if ratio := color.VisibleContrast(text, 1, behind); ratio < wanted {
				t.Errorf("%q on %q became %q with contrast %.2f", fg, bg, got, ratio)
			}
		}
	}
}

func TestReadable_KeepsColorsThatAreFine(t *testing.T) {
	for _, fg := range []string{"", standardColorVar(1), "#005f00", editorFGVar} {
		if got := Readable(fg, "", onWhite, wanted); got != fg {
			t.Errorf("Readable(%q) = %q, want it unchanged", fg, got)
		}
	}
}

func TestReadable_DimTextStaysDim(t *testing.T) {
	got := Readable(dimPrefix+standardColorVar(3)+dimSuffix, "", onWhite, wanted)
	if !strings.HasPrefix(got, dimPrefix+"var(--kz-ansi-yellow,#") || !strings.HasSuffix(got, dimSuffix) {
		t.Fatalf("dim yellow = %q", got)
	}
	if ratio := color.VisibleContrast(hexRE.FindString(got), dimOpacity, "#ffffff"); ratio < wanted {
		t.Errorf("dim yellow has contrast %.2f", ratio)
	}
}

func TestReadable_NeedsAThemeBackground(t *testing.T) {
	if got := Readable(standardColorVar(7), "", Surface{}, wanted); got != standardColorVar(7) {
		t.Errorf("got %q", got)
	}
}
