package locale

import (
	"strconv"
	"strings"
)

type UIStrings struct {
	CopyLabel             string
	CopyTitle             string
	CopySuccess           string
	FullscreenLabel       string
	FontIncreaseLabel     string
	FontDecreaseLabel     string
	FontResetLabel        string
	FullscreenHint        string
	WrapEnableLabel       string
	WrapDisableLabel      string
	LineNumbersHideLabel  string
	LineNumbersShowLabel  string
	ExpandButtonText      string
	ExpandLinesSingular   string // expand button text for one hidden line; empty = ExpandButtonText
	ExpandLinesPlural     string // expand button text with a %d line count; empty = ExpandButtonText
	HiddenHighlighted     string // note for highlighted lines that stay hidden, with a %d count
	CollapseButtonText    string
	ExpandedAnnouncement  string
	CollapsedAnnouncement string
	CollapsedLineSingular string
	CollapsedLinePlural   string
	CodeGroupFallback        string
	TerminalWindowLabel      string
	ThemeToggleLabel         string
	ThemeToggleAnnouncement  string
	OutputLabel              string
	MarkedLines              string // spoken where a run of highlighted lines starts
	AddedLines               string // spoken where a run of inserted lines starts
	RemovedLines             string // spoken where a run of deleted lines starts
	ScrollLabel              string // name of a code area that scrolls sideways, with %s for the title or language
}

var locales = map[string]UIStrings{
	"en-US": {
		CopyLabel:             "Copy",
		CopyTitle:             "Copy to clipboard",
		CopySuccess:           "Copied!",
		FullscreenLabel:       "Fullscreen",
		FontIncreaseLabel:     "Increase font size",
		FontDecreaseLabel:     "Decrease font size",
		FontResetLabel:        "Double-click to reset",
		FullscreenHint:        "Press Esc to exit fullscreen",
		WrapEnableLabel:       "Enable word wrap",
		WrapDisableLabel:      "Disable word wrap",
		LineNumbersHideLabel:  "Hide line numbers",
		LineNumbersShowLabel:  "Show line numbers",
		ExpandButtonText:      "Show more",
		ExpandLinesSingular:   "Show 1 more line",
		ExpandLinesPlural:     "Show %d more lines",
		HiddenHighlighted:     "%d highlighted",
		CollapseButtonText:    "Show less",
		ExpandedAnnouncement:  "Code block expanded",
		CollapsedAnnouncement: "Code block collapsed",
		CollapsedLineSingular: "1 collapsed line",
		CollapsedLinePlural:   "%d collapsed lines",
		CodeGroupFallback:        "Code",
		TerminalWindowLabel:      "Terminal window",
		ThemeToggleLabel:         "Toggle theme",
		ThemeToggleAnnouncement:  "Theme toggled",
		OutputLabel:              "Output",
		MarkedLines:              "Highlighted",
		AddedLines:               "Added",
		RemovedLines:             "Removed",
		ScrollLabel:              "%s, scrollable",
	},
	"fr-FR": {
		CopyLabel:             "Copier",
		CopyTitle:             "Copier dans le presse-papiers",
		CopySuccess:           "Copié !",
		FullscreenLabel:       "Plein écran",
		FontIncreaseLabel:     "Augmenter la taille",
		FontDecreaseLabel:     "Réduire la taille",
		FontResetLabel:        "Double-cliquez pour réinitialiser",
		FullscreenHint:        "Appuyez sur Échap pour quitter",
		WrapEnableLabel:       "Activer le retour à la ligne",
		WrapDisableLabel:      "Désactiver le retour à la ligne",
		LineNumbersHideLabel:  "Masquer les numéros de ligne",
		LineNumbersShowLabel:  "Afficher les numéros de ligne",
		ExpandButtonText:      "Afficher plus",
		ExpandLinesSingular:   "Afficher 1 ligne de plus",
		ExpandLinesPlural:     "Afficher %d lignes de plus",
		HiddenHighlighted:     "%d en surbrillance",
		CollapseButtonText:    "Afficher moins",
		ExpandedAnnouncement:  "Bloc de code déplié",
		CollapsedAnnouncement: "Bloc de code réduit",
		CollapsedLineSingular: "1 ligne masquée",
		CollapsedLinePlural:   "%d lignes masquées",
		CodeGroupFallback:        "Code",
		TerminalWindowLabel:      "Fenêtre de terminal",
		ThemeToggleLabel:         "Basculer le thème",
		ThemeToggleAnnouncement:  "Thème basculé",
		OutputLabel:              "Sortie",
		MarkedLines:              "En surbrillance",
		AddedLines:               "Ajouté",
		RemovedLines:             "Supprimé",
		ScrollLabel:              "%s, défilable",
	},
	"ja-JP": {
		CopyLabel:             "コピー",
		CopyTitle:             "クリップボードにコピー",
		CopySuccess:           "コピーしました",
		FullscreenLabel:       "全画面",
		FontIncreaseLabel:     "フォントサイズを拡大",
		FontDecreaseLabel:     "フォントサイズを縮小",
		FontResetLabel:        "ダブルクリックでリセット",
		FullscreenHint:        "Escで全画面を終了",
		WrapEnableLabel:       "折り返しを有効にする",
		WrapDisableLabel:      "折り返しを無効にする",
		LineNumbersHideLabel:  "行番号を非表示",
		LineNumbersShowLabel:  "行番号を表示",
		ExpandButtonText:      "もっと見る",
		ExpandLinesSingular:   "残り 1 行を表示",
		ExpandLinesPlural:     "残り %d 行を表示",
		HiddenHighlighted:     "%d 行ハイライト",
		CollapseButtonText:    "閉じる",
		ExpandedAnnouncement:  "コードブロックを展開しました",
		CollapsedAnnouncement: "コードブロックを折りたたみました",
		CollapsedLineSingular: "1 行を折りたたみ",
		CollapsedLinePlural:   "%d 行を折りたたみ",
		CodeGroupFallback:        "コード",
		TerminalWindowLabel:      "ターミナルウィンドウ",
		ThemeToggleLabel:         "テーマ切替",
		ThemeToggleAnnouncement:  "テーマを切り替えました",
		OutputLabel:              "出力",
		MarkedLines:              "ハイライト",
		AddedLines:               "追加",
		RemovedLines:             "削除",
		ScrollLabel:              "%s（スクロール可能）",
	},
}

// Resolve returns UI strings for the given locale with optional key overrides.
// Falls back to en-US for unknown locales.
func Resolve(loc string, overrides map[string]string) *UIStrings {
	base, ok := locales[loc]
	if !ok {
		base = locales["en-US"]
	}
	s := base
	for key, val := range overrides {
		applyOverride(&s, key, val)
	}
	// A site that replaced the expand text keeps it exactly as written, so the
	// built in line count wording steps aside unless it was replaced as well.
	if _, custom := overrides["collapse.expand"]; custom {
		if _, ok := overrides["collapse.expand.singular"]; !ok {
			s.ExpandLinesSingular = ""
		}
		if _, ok := overrides["collapse.expand.plural"]; !ok {
			s.ExpandLinesPlural = ""
		}
	}
	return &s
}

func applyOverride(s *UIStrings, key, val string) {
	switch key {
	case "copy.label":
		s.CopyLabel = val
	case "copy.title":
		s.CopyTitle = val
	case "copy.success":
		s.CopySuccess = val
	case "fullscreen.label":
		s.FullscreenLabel = val
	case "fullscreen.font.increase":
		s.FontIncreaseLabel = val
	case "fullscreen.font.decrease":
		s.FontDecreaseLabel = val
	case "fullscreen.font.reset":
		s.FontResetLabel = val
	case "fullscreen.hint":
		s.FullscreenHint = val
	case "wrap.enable":
		s.WrapEnableLabel = val
	case "wrap.disable":
		s.WrapDisableLabel = val
	case "lineNumbers.hide":
		s.LineNumbersHideLabel = val
	case "lineNumbers.show":
		s.LineNumbersShowLabel = val
	case "collapse.expand":
		s.ExpandButtonText = val
	case "collapse.expand.singular":
		s.ExpandLinesSingular = val
	case "collapse.expand.plural":
		s.ExpandLinesPlural = val
	case "collapse.expand.highlighted":
		s.HiddenHighlighted = val
	case "collapse.collapse":
		s.CollapseButtonText = val
	case "collapse.expanded":
		s.ExpandedAnnouncement = val
	case "collapse.collapsed":
		s.CollapsedAnnouncement = val
	case "collapse.summary.singular":
		s.CollapsedLineSingular = val
	case "collapse.summary.plural":
		s.CollapsedLinePlural = val
	case "codegroup.fallback":
		s.CodeGroupFallback = val
	case "terminal.label":
		s.TerminalWindowLabel = val
	case "theme.toggle":
		s.ThemeToggleLabel = val
	case "theme.toggle.announcement":
		s.ThemeToggleAnnouncement = val
	case "output.label":
		s.OutputLabel = val
	case "marker.mark":
		s.MarkedLines = val
	case "marker.ins":
		s.AddedLines = val
	case "marker.del":
		s.RemovedLines = val
	case "scroll.label":
		s.ScrollLabel = val
	}
}

// ExpandText returns the expand button text for a number of hidden lines and
// for the highlighted lines among them that the preview leaves out. A non
// empty custom text replaces the line count but keeps the highlighted note.
func ExpandText(s *UIStrings, custom string, hidden, highlighted int) string {
	text := s.ExpandButtonText
	counted := false
	switch {
	case custom != "":
		text = custom
	case hidden == 1 && s.ExpandLinesSingular != "":
		text, counted = s.ExpandLinesSingular, true
	case hidden > 1 && s.ExpandLinesPlural != "":
		text, counted = withCount(s.ExpandLinesPlural, hidden), true
	}
	if highlighted > 0 {
		// Without a line count, the plus sign says that these are extra lines.
		sign := "+"
		if counted {
			sign = ""
		}
		text += " (" + sign + withCount(s.HiddenHighlighted, highlighted) + ")"
	}
	return text
}

// withCount fills in the count. It leaves a text without %d unchanged, since
// sites can supply their own.
func withCount(text string, count int) string {
	return strings.ReplaceAll(text, "%d", strconv.Itoa(count))
}

// FormatCollapsedLines returns the summary text for a collapsed section.
func FormatCollapsedLines(s *UIStrings, count int) string {
	if count == 1 {
		return s.CollapsedLineSingular
	}
	return withCount(s.CollapsedLinePlural, count)
}

// FormatScrollLabel returns the accessible name of a code area that scrolls
// sideways. name is what the reader knows it by, such as its title.
func FormatScrollLabel(s *UIStrings, name string) string {
	return strings.ReplaceAll(s.ScrollLabel, "%s", name)
}
