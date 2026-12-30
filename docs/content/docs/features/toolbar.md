---
title: "Toolbar"
description: "Copy, fullscreen, wrap toggle, line numbers, and theme toggle buttons."
tags: [client-side-js, accessibility]
sidebar:
  order: 2
---

The toolbar sits at the top of the frame and holds action buttons for interacting with the code block. By default only the copy button is visible, and the others appear on hover or keyboard focus. Six components are available: copy button, fullscreen button, wrap toggle, line numbers button, theme toggle, and language badge.

All toolbar buttons are engine-level options set via `kazari.New()`. The meta string has no toggles for individual buttons, but [`copyOnly`](#only-the-copy-button) removes all of them except copy from one block.

## Copy button

Copies the raw code to the clipboard. Enabled by default.

```go
kazari.WithCopyButton(false)
```

```yaml
copyButton: false
```

After a successful copy, a checkmark icon and "Copied!" tooltip appear for 2 seconds, then reset. Screen readers receive an `aria-live` announcement.

For terminal frames, `WithTerminalCommentStripping(true)` (the default) excludes lines starting with `#` from the copied text, so the reader can paste commands directly. See [Terminal Comment Stripping](/features/terminal-comment-stripping/) for details.

For `diff` blocks with `lang=`, the button copies only the new code. See [Copying](/features/diff-highlighting/#copying).

Frameless blocks (`frame=none`) have the same buttons as other blocks. Without a language badge or title, the buttons float in the top-right corner. They are hidden in print.

## Fullscreen button

Enters native browser fullscreen on the code block wrapper. Enabled by default.

```go
kazari.WithFullscreenButton(false)
```

```yaml
fullscreenButton: false
```

In fullscreen mode, two font size controls appear in the toolbar:

- **Increase**: +0.1 per click, up to a maximum of 5.0
- **Decrease**: -0.1 per click, down to a minimum of 0.6
- **Double-click the decrease button** to reset the font scale to 1.0

The font scale persists in `localStorage` and is restored on subsequent page loads. The font controls are always tied to the fullscreen button; there is no separate option to enable them independently.

## Wrap toggle button

Toggles word wrap on and off at runtime. Enabled by default.

```go
kazari.WithWrapButton(false)
```

```yaml
wrapButton: false
```

The button updates `aria-pressed` to reflect the current state. The initial state matches the `wrap` meta option or engine default. Toggling does not persist across page loads. Wrap layout options (`preserveIndent`, `hangingIndent`) are documented on the [Word Wrap](/features/word-wrap/) page.

## Line numbers button

Hides and shows the line numbers of a block at runtime. Disabled by default.

```go
kazari.WithLineNumbersButton(true)
```

```yaml
lineNumbersButton: true
```

The button appears after the wrap toggle, in every frame type. Only blocks rendered with [line numbers](/features/line-numbers/) get it.

Line numbers start visible. Hiding them also removes the gutter divider and moves the code to the left. In a code group, only the current tab's block changes. The choice carries over into and out of fullscreen, and a page reload shows the numbers again.

The button label changes between "Hide line numbers" and "Show line numbers". To replace these texts, see [Localization](/features/localization/).

## Theme toggle button

Toggles the block between light and dark themes independently of the page-level theme. Disabled by default.

```go
kazari.WithThemeToggle(true)
```

```yaml
themeToggleButton: true
```

The theme toggle button requires a dark theme configured via `WithThemes(light, dark)`. It is silently suppressed when no dark theme is set.

The toggle state persists per block in `localStorage`, keyed by an 8-character hash of the code content. It works with all three dark mode strategies (`SelectorMode`, `MediaQueryMode`, `BothMode`). With `BothMode`, the page counts as dark when either the selector matches or the system prefers dark.

A per-block theme override can also be set directly in the meta string with `theme=`:

````
```go title="dracula.go" theme="dracula"
func main() {
    fmt.Println("different theme")
}
```
````

```go title="dracula.go" theme="dracula"
func main() {
    fmt.Println("different theme")
}
```

→ The code block renders with the Dracula theme colors regardless of the page-level theme.

Full theme configuration is documented on the [Themes & Dark Mode](/styling/themes-and-dark-mode/) page.

## Language badge

Shows the language name in the toolbar area. Enabled by default.

```go
kazari.WithLanguageBadge(false)
```

```yaml
languageBadge: false
```

Display names follow proper casing for known languages: `javascript` renders as "JavaScript", `typescript` as "TypeScript", `css` as "CSS", `html` as "HTML", `json` as "JSON", `yaml` as "YAML", `sql` as "SQL", `graphql` as "GraphQL". Other languages are title-cased.

Language icons (shown alongside or instead of the text label) are configured with `WithLanguageIconMode()`. See the [Icons](/features/icons/) page for details.

## Button visibility

The toolbar stays quiet on pages with many code blocks. Only the copy button is visible, in the top-right corner. The other buttons appear beside it when the pointer is over the block or when keyboard focus is inside it.

To show every button at all times, set the mode to `always`:

```go
kazari.WithToolbarButtons(kazari.ToolbarButtonsAlways)
```

```yaml
toolbarButtons: always
```

| Value | Constant | Behavior |
|---|---|---|
| `always` | `kazari.ToolbarButtonsAlways` | Every button is visible, with copy first |
| `hover` | `kazari.ToolbarButtonsHover` | Copy is visible; the others appear on hover or keyboard focus (default) |

Hidden buttons keep their space, so nothing moves when they appear. Touch devices show every button, because they have no hover state. Fullscreen also shows every button.

The mode applies to the whole engine and has no meta string option. It works with every title bar setting. To control the bar behind the buttons, see [Title bar visibility](/features/frames-and-titles/#title-bar-visibility).

## Only the copy button

Add `copyOnly` to the meta string to leave out the language badge and every button except copy on one block:

````
```go copyOnly
fmt.Println("only a copy button")
```
````

```go copyOnly
fmt.Println("only a copy button")
```

→ A framed block with one copy button in the top-right corner, visible without hovering.

In Go, set `CopyOnly` on the options:

```go
html, err := engine.Render(code, kazari.Options{Lang: "go", CopyOnly: true})
```

The frame, title, file icon, line numbers, output panel, and the expand bar under a collapsed block stay. To remove the frame as well, use `frame=none copyOnly`.

`copyOnly` is off by default and has no engine or config file setting. It does not bring the copy button back when `WithCopyButton(false)` is set.

## Collapse chevron

When collapsible sections are configured via `WithCollapsible`, a chevron button appears in the toolbar for blocks that exceed the line threshold. It syncs with the bottom expand/collapse bar.

The chevron is only rendered in editor frames. Terminal frames show only the bottom bar. See [Collapsible Sections](/features/collapsible-sections/) for configuration details.

## Terminal frames

Terminal frames share the same action buttons (copy, wrap, line numbers, theme toggle, fullscreen) but display them differently. The buttons appear in a `kz-terminal-actions` container on the right side of the header. Terminal frames do not show the language badge, file icons, or the collapse chevron.

## Configuration

| Option | Default | Description |
|---|---|---|
| `WithCopyButton(bool)` | `true` | Show or hide the copy button |
| `WithFullscreenButton(bool)` | `true` | Show or hide the fullscreen button (includes font controls) |
| `WithWrapButton(bool)` | `true` | Show or hide the wrap toggle button |
| `WithLineNumbersButton(bool)` | `false` | Show or hide the line numbers button on blocks with line numbers |
| `WithThemeToggle(bool)` | `false` | Show or hide the per-block theme toggle |
| `WithToolbarButtons(mode)` | `ToolbarButtonsHover` | Show only copy until hover, or every button at all times |
| `WithLanguageBadge(bool)` | `true` | Show or hide the language label |
| `WithTerminalCommentStripping(bool)` | `true` | Strip `#` lines from copied text in terminal frames |

Config file equivalents:

```yaml
copyButton: true
fullscreenButton: true
wrapButton: true
lineNumbersButton: false
themeToggleButton: false
toolbarButtons: hover
languageBadge: true
terminalCommentStripping: true
```

## CSS variables

| Variable | Description |
|---|---|
| `--kz-toolbar-bg` | Toolbar background color |
| `--kz-toolbar-border` | Toolbar bottom border |
| `--kz-toolbar-padding` | Toolbar padding |
| `--kz-copy-fg` | Copy button icon color |
| `--kz-copy-fg-hover` | Copy button icon color on hover |
| `--kz-copy-bg-hover` | Copy button background on hover |
| `--kz-copy-success-bg` | Copy button background on success |
| `--kz-copy-success-fg` | Copy button icon color on success |
| `--kz-copy-success-border` | Copy button border on success |
| `--kz-copy-radius` | Copy button border radius |
| `--kz-tooltip-bg` | Tooltip background |
| `--kz-tooltip-fg` | Tooltip text color |
| `--kz-tooltip-radius` | Tooltip border radius |
| `--kz-lang-fg` | Language badge text color |
| `--kz-lang-font-size` | Language badge font size |
| `--kz-separator-color` | Divider between language badge and title |
| `--kz-fs-font-scale` | Font scale factor in fullscreen mode |

See the [CSS Variables](/reference/css-variables/) reference for the complete list.

## Edge cases

- Font controls are hidden outside of fullscreen mode. They appear only after entering fullscreen.
- Tooltips are hidden on touch devices (`hover: none`) and in print media.
- All toolbar buttons include ARIA labels and keyboard focus support.
