package js

import (
	"strings"
	"testing"

	"github.com/frostybee/kazari/internal/config"
	"github.com/frostybee/kazari/internal/minify"
)

func defaultCfg() *config.Config {
	cfg := config.DefaultConfig()
	return cfg
}

func TestGenerate_CopyButtonAlwaysIncluded(t *testing.T) {
	cfg := defaultCfg()
	out := Generate(cfg)
	if !strings.Contains(out, "clipboard") {
		t.Error("expected copy JS to be included by default")
	}
}

func TestGenerate_FullscreenIncluded(t *testing.T) {
	cfg := defaultCfg()
	out := Generate(cfg)
	if !strings.Contains(out, "fullscreen") {
		t.Error("expected fullscreen JS to be included by default")
	}
}

func TestGenerate_CollapsibleConditional(t *testing.T) {
	cfg := defaultCfg()
	out := Generate(cfg)
	if strings.Contains(out, "kz-collapsed") {
		t.Error("collapsible JS should not be included when Collapsible is nil")
	}

	cfg.Collapsible = &config.CollapsibleConfig{LineThreshold: 10}
	out = Generate(cfg)
	if !strings.Contains(out, "kz-collapsed") {
		t.Error("collapsible JS should be included when Collapsible is set")
	}
}

func TestGenerate_CodeGroupsConditional(t *testing.T) {
	cfg := defaultCfg()
	out := Generate(cfg)
	if strings.Contains(out, "kz-group-tabs") {
		t.Error("code group JS should not be included when CodeGroups is false")
	}

	cfg.CodeGroups = true
	out = Generate(cfg)
	if !strings.Contains(out, "kz-group-tabs") {
		t.Error("code group JS should be included when CodeGroups is true")
	}
}

func TestGenerate_MinifyReducesSize(t *testing.T) {
	cfg := defaultCfg()
	cfg.Minify = false
	unminified := Generate(cfg)

	cfg.Minify = true
	minified := Generate(cfg)

	if len(minified) >= len(unminified) {
		t.Errorf("minified (%d bytes) should be shorter than unminified (%d bytes)", len(minified), len(unminified))
	}
}

func TestGenerate_NothingEnabled(t *testing.T) {
	cfg := defaultCfg()
	cfg.CopyButton = false
	cfg.FullscreenButton = false
	cfg.WrapButton = false
	cfg.Collapsible = nil
	cfg.CodeGroups = false

	if out := Generate(cfg); out != readJS("scroll-focus.js") && out != minify.JS(readJS("scroll-focus.js")) {
		t.Errorf("expected only the keyboard scrolling script, got %s", out)
	}
}

func TestGenerate_LineNumbersButtonConditional(t *testing.T) {
	cfg := defaultCfg()
	if strings.Contains(Generate(cfg), "kz-ln-btn") {
		t.Error("line numbers button JS should be excluded by default")
	}

	cfg.LineNumbersButton = true
	out := Generate(cfg)
	for _, want := range []string{"kz-ln-btn", "kz-hide-ln", "data-show", "data-hide"} {
		if !strings.Contains(out, want) {
			t.Errorf("JS should contain %q when LineNumbersButton is true", want)
		}
	}
}

// With both dark mode strategies on, a dark system makes the page dark even
// without the class, so the first click must switch the block to light.
func TestThemeToggle_BothModeChecksTheSystem(t *testing.T) {
	src, err := staticFS.ReadFile("static/theme-toggle.js")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(src), `mode === "both"`) {
		t.Error("isPageDark must handle the both mode")
	}
}
