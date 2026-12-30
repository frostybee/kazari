package locale

import "testing"

func TestResolve_EnUS_Defaults(t *testing.T) {
	s := Resolve("en-US", nil)
	if s.CopyLabel != "Copy" {
		t.Errorf("CopyLabel = %q, want %q", s.CopyLabel, "Copy")
	}
	if s.FullscreenLabel != "Fullscreen" {
		t.Errorf("FullscreenLabel = %q, want %q", s.FullscreenLabel, "Fullscreen")
	}
	if s.FontIncreaseLabel != "Increase font size" {
		t.Errorf("FontIncreaseLabel = %q, want %q", s.FontIncreaseLabel, "Increase font size")
	}
	if s.FontDecreaseLabel != "Decrease font size" {
		t.Errorf("FontDecreaseLabel = %q, want %q", s.FontDecreaseLabel, "Decrease font size")
	}
	if s.FontResetLabel != "Double-click to reset" {
		t.Errorf("FontResetLabel = %q, want %q", s.FontResetLabel, "Double-click to reset")
	}
	if s.FullscreenHint != "Press Esc to exit fullscreen" {
		t.Errorf("FullscreenHint = %q, want %q", s.FullscreenHint, "Press Esc to exit fullscreen")
	}
	if s.ExpandButtonText != "Show more" {
		t.Errorf("ExpandButtonText = %q, want %q", s.ExpandButtonText, "Show more")
	}
}

func TestExpandText(t *testing.T) {
	custom := map[string]string{"collapse.expand": "Reveal"}
	own := map[string]string{"collapse.expand": "Reveal", "collapse.expand.plural": "Reveal %d"}
	for _, tc := range []struct {
		name                string
		strings             *UIStrings
		text                string
		hidden, highlighted int
		want                string
	}{
		{"plural", Resolve("en-US", nil), "", 24, 0, "Show 24 more lines"},
		{"singular", Resolve("en-US", nil), "", 1, 0, "Show 1 more line"},
		{"nothing hidden", Resolve("en-US", nil), "", 0, 0, "Show more"},
		{"highlighted", Resolve("en-US", nil), "", 24, 2, "Show 24 more lines (2 highlighted)"},
		{"French", Resolve("fr-FR", nil), "", 24, 2, "Afficher 24 lignes de plus (2 en surbrillance)"},
		{"Japanese", Resolve("ja-JP", nil), "", 24, 2, "残り 24 行を表示 (2 行ハイライト)"},
		{"config text", Resolve("en-US", nil), "Expand", 24, 0, "Expand"},
		{"config text, highlighted", Resolve("en-US", nil), "Expand", 24, 2, "Expand (+2 highlighted)"},
		{"UI string text", Resolve("en-US", custom), "", 24, 0, "Reveal"},
		{"UI string text, one line", Resolve("en-US", custom), "", 1, 0, "Reveal"},
		{"UI string with own count", Resolve("en-US", own), "", 24, 0, "Reveal 24"},
	} {
		if got := ExpandText(tc.strings, tc.text, tc.hidden, tc.highlighted); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestResolve_FrFR(t *testing.T) {
	s := Resolve("fr-FR", nil)
	if s.CopyLabel != "Copier" {
		t.Errorf("CopyLabel = %q, want %q", s.CopyLabel, "Copier")
	}
	if s.CopySuccess != "Copié !" {
		t.Errorf("CopySuccess = %q, want %q", s.CopySuccess, "Copié !")
	}
	if s.FontIncreaseLabel != "Augmenter la taille" {
		t.Errorf("FontIncreaseLabel = %q, want %q", s.FontIncreaseLabel, "Augmenter la taille")
	}
	if s.FullscreenHint != "Appuyez sur Échap pour quitter" {
		t.Errorf("FullscreenHint = %q, want %q", s.FullscreenHint, "Appuyez sur Échap pour quitter")
	}
}

func TestResolve_JaJP(t *testing.T) {
	s := Resolve("ja-JP", nil)
	if s.CopyLabel != "コピー" {
		t.Errorf("CopyLabel = %q, want %q", s.CopyLabel, "コピー")
	}
	if s.FullscreenLabel != "全画面" {
		t.Errorf("FullscreenLabel = %q, want %q", s.FullscreenLabel, "全画面")
	}
	if s.FontDecreaseLabel != "フォントサイズを縮小" {
		t.Errorf("FontDecreaseLabel = %q, want %q", s.FontDecreaseLabel, "フォントサイズを縮小")
	}
}

func TestResolve_UnknownLocaleFallsBack(t *testing.T) {
	s := Resolve("de-DE", nil)
	if s.CopyLabel != "Copy" {
		t.Errorf("unknown locale should fall back to en-US, got CopyLabel=%q", s.CopyLabel)
	}
}

func TestResolve_OverrideSingleKey(t *testing.T) {
	s := Resolve("en-US", map[string]string{"copy.label": "Copy code"})
	if s.CopyLabel != "Copy code" {
		t.Errorf("CopyLabel = %q, want %q", s.CopyLabel, "Copy code")
	}
	if s.CopySuccess != "Copied!" {
		t.Error("non-overridden keys should keep defaults")
	}
}

func TestResolve_OverrideMultipleKeys(t *testing.T) {
	s := Resolve("en-US", map[string]string{
		"copy.label":   "Copy code",
		"copy.success": "Done!",
	})
	if s.CopyLabel != "Copy code" {
		t.Errorf("CopyLabel = %q", s.CopyLabel)
	}
	if s.CopySuccess != "Done!" {
		t.Errorf("CopySuccess = %q", s.CopySuccess)
	}
}

func TestResolve_EmptyOverrideNoOp(t *testing.T) {
	s := Resolve("en-US", map[string]string{})
	if s.CopyLabel != "Copy" {
		t.Error("empty overrides should not change defaults")
	}
}

func TestResolve_OverrideOnLocale(t *testing.T) {
	s := Resolve("fr-FR", map[string]string{"copy.label": "Copier le code"})
	if s.CopyLabel != "Copier le code" {
		t.Errorf("override on fr-FR: CopyLabel = %q", s.CopyLabel)
	}
	if s.FullscreenLabel != "Plein écran" {
		t.Error("non-overridden fr-FR keys should keep French defaults")
	}
}

func TestResolve_OverrideFullscreenHint(t *testing.T) {
	s := Resolve("en-US", map[string]string{"fullscreen.hint": "Hit Escape"})
	if s.FullscreenHint != "Hit Escape" {
		t.Errorf("FullscreenHint = %q, want %q", s.FullscreenHint, "Hit Escape")
	}
}

func TestResolve_OverrideFontLabels(t *testing.T) {
	s := Resolve("en-US", map[string]string{
		"fullscreen.font.increase": "Bigger",
		"fullscreen.font.decrease": "Smaller",
		"fullscreen.font.reset":    "Reset size",
	})
	if s.FontIncreaseLabel != "Bigger" {
		t.Errorf("FontIncreaseLabel = %q, want %q", s.FontIncreaseLabel, "Bigger")
	}
	if s.FontDecreaseLabel != "Smaller" {
		t.Errorf("FontDecreaseLabel = %q, want %q", s.FontDecreaseLabel, "Smaller")
	}
	if s.FontResetLabel != "Reset size" {
		t.Errorf("FontResetLabel = %q, want %q", s.FontResetLabel, "Reset size")
	}
}

func TestFormatCollapsedLines_Singular(t *testing.T) {
	s := Resolve("en-US", nil)
	result := FormatCollapsedLines(s, 1)
	if result != "1 collapsed line" {
		t.Errorf("singular = %q, want %q", result, "1 collapsed line")
	}
}

func TestFormatCollapsedLines_Plural(t *testing.T) {
	s := Resolve("en-US", nil)
	result := FormatCollapsedLines(s, 5)
	if result != "5 collapsed lines" {
		t.Errorf("plural = %q, want %q", result, "5 collapsed lines")
	}
}

func TestFormatCollapsedLines_French(t *testing.T) {
	s := Resolve("fr-FR", nil)
	result := FormatCollapsedLines(s, 3)
	if result != "3 lignes masquées" {
		t.Errorf("french plural = %q, want %q", result, "3 lignes masquées")
	}
}

func TestResolve_LineNumbersLabels(t *testing.T) {
	for loc, want := range map[string][2]string{
		"en-US": {"Hide line numbers", "Show line numbers"},
		"fr-FR": {"Masquer les numéros de ligne", "Afficher les numéros de ligne"},
		"ja-JP": {"行番号を非表示", "行番号を表示"},
	} {
		s := Resolve(loc, nil)
		if got := [2]string{s.LineNumbersHideLabel, s.LineNumbersShowLabel}; got != want {
			t.Errorf("%s: labels = %q, want %q", loc, got, want)
		}
	}

	s := Resolve("fr-FR", map[string]string{"lineNumbers.hide": "Off", "lineNumbers.show": "On"})
	if s.LineNumbersHideLabel != "Off" || s.LineNumbersShowLabel != "On" {
		t.Errorf("overridden labels = %q, %q", s.LineNumbersHideLabel, s.LineNumbersShowLabel)
	}
}

func TestFormatScrollLabel(t *testing.T) {
	for loc, want := range map[string]string{
		"en-US": "main.go, scrollable",
		"fr-FR": "main.go, défilable",
		"ja-JP": "main.go（スクロール可能）",
	} {
		if got := FormatScrollLabel(Resolve(loc, nil), "main.go"); got != want {
			t.Errorf("%s: got %q, want %q", loc, got, want)
		}
	}
	s := Resolve("en-US", map[string]string{"scroll.label": "Code"})
	if got := FormatScrollLabel(s, "main.go"); got != "Code" {
		t.Errorf("override: got %q", got)
	}
}
