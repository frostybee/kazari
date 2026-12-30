package kazarinuri

import (
	"io/fs"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/frostybee/kazari"
	"github.com/frostybee/kazari/internal/color"
	"github.com/frostybee/kazari/internal/config"
	"github.com/frostybee/nuri/bundle/core"
)

// pageVars returns the custom properties that a stylesheet sets on the page.
// The theme comes after the defaults, so the last value of a name counts.
func pageVars(css string) map[string]string {
	css, _, _ = strings.Cut(css, ".kazari-block")
	vars := map[string]string{}
	for _, m := range regexp.MustCompile(`(--kz-[\w-]+): ([^;]+);`).FindAllStringSubmatch(css, -1) {
		vars[m[1]] = m[2]
	}
	return vars
}

func signHex(t *testing.T, value string) string {
	t.Helper()
	if value[0] == '#' {
		return value
	}
	hex, err := color.RGBAToHex(value)
	if err != nil {
		t.Fatal(err)
	}
	return hex
}

// Line numbers and diff signs must reach 4.5:1 on every bundled theme, on the
// background that a reader sees them on.
func TestLineNumbersAndDiffSignsAreReadable(t *testing.T) {
	hl, _, cleanup := setup(t)
	defer cleanup()
	themes, err := fs.ReadDir(core.FS(), "themes")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range themes {
		name := strings.TrimSuffix(entry.Name(), ".json")
		engine := kazari.New(kazari.WithHighlighter(hl), kazari.WithThemes(name, ""), kazari.WithMinify(false))
		vars := pageVars(engine.CSS())
		bg := vars["--kz-editor-bg"]
		bgs := config.ComputeMarkerBGs(bg)
		opacity, err := strconv.ParseFloat(vars["--kz-ln-highlight-opacity"], 64)
		if err != nil {
			t.Fatal(err)
		}
		for what, got := range map[string]float64{
			"line number":         color.VisibleContrast(vars["--kz-ln-fg"], 1, bg),
			"marked line number":  color.VisibleContrast(vars["--kz-ln-highlight-fg"], opacity, bgs.Mark, bgs.Ins, bgs.Del),
			"labeled line number": color.VisibleContrast(vars["--kz-ln-highlight-fg"], opacity, bgs.LabelMark, bgs.LabelIns, bgs.LabelDel),
			"plus sign":           color.VisibleContrast(signHex(t, vars["--kz-ins-indicator-auto"]), 1, bgs.Ins),
			"minus sign":          color.VisibleContrast(signHex(t, vars["--kz-del-indicator-auto"]), 1, bgs.Del),
		} {
			if got < 4.5 {
				t.Errorf("%s: %s has contrast %.2f (editor %s)", name, what, got, bg)
			}
		}
	}
}
