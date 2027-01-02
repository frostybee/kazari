---
title: "Changelog"
description: "Release notes and version history for Kazari."
sidebar:
  order: 10
---

Every released version of Kazari and what changed in it. Entries follow [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and version numbers follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

The canonical copy lives in [`CHANGELOG.md`](https://github.com/frostybee/kazari/blob/main/CHANGELOG.md) at the repository root. Downloadable archives and release notes are on the [GitHub releases page](https://github.com/frostybee/kazari/releases).

## v1.4.1

Released 2027-01-01.

### Fixed

- **Line number alignment:** Line numbers are now right-aligned, and the gutter line no longer moves at line 10 or on long lines, on pages with a `* { box-sizing: border-box }` reset. See [Line Numbers](/docs/features/line-numbers/#gutter-width).

## v1.4.0

Released 2026-12-30.

### Added

- **Blocks with only a copy button:** `copyOnly` in the meta string, `Options.CopyOnly`, or `copyonly="true"` in a Hugo fence leaves out the language badge and every button except copy on one block. The frame and title stay. For Hugo, replace your site's copy of the render hook with the new `integrations/hugo/render-codeblock.html`. See [Only the Copy Button](/docs/features/toolbar/#only-the-copy-button).

### Changed

- **`frame=none` hides only the frame:** These blocks now keep the language badge, the title, and every toolbar button, and follow `toolbarButtons` like other blocks. The title bar, terminal dots, border, and shadow stay hidden. Existing `frame=none` blocks become one row taller. Their HTML now has a `<figure class="frame kz-no-bar kz-no-frame">`, so check custom CSS that relied on the missing `.frame`. To keep only the copy button, use `frame=none copyOnly`. See [No Frame](/docs/features/frames-and-titles/#no-frame).
- **Readable line numbers and diff signs:** Line numbers and the `+` and `-` signs now reach a contrast of 4.5:1 with every bundled theme, in light and dark. Most of them become darker or lighter than before. Colors you set with `--kz-ln-fg`, `--kz-ins-indicator-color`, or `--kz-del-indicator-color` still win, and `minContrast: 0` keeps the theme's own colors. The two sign variables no longer have a default value, so custom CSS that reads them needs a fallback. The default of `--kz-ln-highlight-opacity` is now `0.9`.
- **Readable range labels:** The badge of a labeled range is now a solid color with dark or white text, whichever is easier to read. It uses the solid form of `--kz-mark-border`, `--kz-ins-border`, or `--kz-del-border`. `--kz-label-fg` still sets the text color, but no longer has a default value. See [Labeled Ranges](/docs/features/line-markers/#labeled-ranges).
- **Readable terminal colors:** Text in `ansi` blocks now reaches `minContrast` in light and dark, also on its own background color. Many of the 16 named colors change, such as bright yellow on a white background, which becomes olive. The `--kz-ansi-*` variables still set these colors but no longer have a default value, so custom CSS that reads them needs a fallback. `minContrast: 0` keeps the original colors. See [ANSI Rendering](/docs/features/ansi-rendering/#contrast).
- **Lighter dimming of unfocused lines:** `--kz-focus-dimmed-opacity` is now `0.7` instead of `0.35`, and the whole block shows at full opacity while it is hovered or has keyboard focus. To restore the previous dimming, set the variable to `0.35`. See [Focus Lines](/docs/features/focus-lines/).
- **Added and removed words:** Inline `ins` markers are now underlined and `del` markers are struck through, so they differ by more than color. To remove the lines, set `text-decoration: none` on `.kazari-block ins` and `.kazari-block del`.
- **Signs on labeled ranges:** The label of an `ins` or `del` range now starts with `+` or `-`. Before, the label replaced the sign.
- **Darker green after copying:** `--kz-copy-success-bg` and `--kz-copy-success-border` are now `#15803d`, so the white check mark is easier to see.
- **`JS()` is never empty:** It always contains the script that lets the keyboard scroll long lines. A page that left the script out because all buttons were off needs it for that.

### Fixed

- **Scrolling long lines with the keyboard:** A code area or output panel that is wider than its block can now be reached with Tab and scrolled with the arrow keys. It has a visible focus ring, and a label for screen readers with the title or language. Blocks that fit are not extra tab stops. Change the label with the `scroll.label` UI string key. See [Localization](/docs/features/localization/#ui-string-keys).
- **Closing a `collapse={N-M}` section again:** With the default `github` style, the row disappeared when a section opened. The section could not be closed, and keyboard focus was lost. The row now stays as a slim line with a collapse icon. See [Collapse Styles](/docs/features/collapsible-sections/#collapse-styles).
- **Names of open sections:** Screen readers now announce the text of an open section, such as "5 collapsed lines", in every collapse style.
- **Windows high contrast mode:** Only the selected code group tab is underlined. Marked and focused lines have a bar, and range labels, marked words, tooltips, and the collapse icons are visible.
- **Marked lines in screen readers:** Each run of marked lines now starts with "Highlighted", "Added", or "Removed". The word is not visible or copied. It comes from a new `data-kz-mark` attribute on the line and is drawn with `::before`, so check custom CSS that uses `.kz-line::before`. Change it with the `marker.mark`, `marker.ins`, and `marker.del` UI string keys.
- **Position after "Show less":** Closing a long block no longer leaves the reader far below it. If the top of the block is above the screen, the page moves to it. `scroll-padding-top` on the page is respected.
- **Contrast of the Output label:** The label of the output panel is no longer faded.
- **Contrast on labeled lines:** The code on the first line of a labeled range is now measured against the stronger background of that line, so it meets `minContrast` too.
- **Themes without a text color:** A block with `theme=` set to a theme such as Chroma's `github` lost all colors of that theme. It now gets a dark or light text color that suits the background.
- **File names on `frame=none` blocks:** A first line such as `// main.go` was removed from the code without being shown anywhere. It now appears as the title.

## v1.3.1

Released 2026-12-29.

### Fixed

- **Links across color codes in `ansi` blocks:** With links turned on, an `@[text](url)` link that starts or ends inside an escape sequence such as `\x1b[31m` no longer stops the program with a panic. The link covers the visible part of its text. If no part is visible, the link is left out.
- **Huge `startLineNumber` values:** A value near the largest integer no longer makes rendering run forever. Start line numbers are now limited to the range from -1000000000 to 1000000000, and a number outside it uses the nearest limit. See [Line Numbers](/docs/features/line-numbers/).
- **Huge `collapse` ranges with a low `startLineNumber`:** In a block whose line numbers start at 0 or below, a `collapse={N-M}` range that ends at the largest integer is no longer ignored.

## v1.3.0

Released 2026-12-29.

### Added

- **Title bar visibility:** `titleBar` in the config file, or `WithTitleBar`, sets when framed blocks draw the bar behind the language badge, title, and buttons: `auto` (default) for only titled blocks and terminal frames, `always`, or `never`. A block overrides it with `titleBar=` in its meta string, `Options.TitleBar`, or `titlebar` in a Hugo fence. If your site has its own copy of the Hugo render hook, replace it with the new `integrations/hugo/render-codeblock.html` first. The badge, title, terminal dots, and buttons stay when the bar is hidden. See [Title Bar Visibility](/docs/features/frames-and-titles/#title-bar-visibility).
- **Toolbar button visibility:** `toolbarButtons` in the config file, or `WithToolbarButtons`, sets when the buttons are visible: `hover` (default) keeps the copy button visible in the top-right corner and shows the other buttons when the block is hovered or has keyboard focus, and `always` shows every button. Touch devices and fullscreen always show every button. See [Button Visibility](/docs/features/toolbar/#button-visibility).
- **Line numbers button:** `lineNumbersButton: true` in the config file, or `WithLineNumbersButton(true)`, adds a toolbar button that lets readers hide and show the line numbers of a block. It appears on editor and terminal frames that have line numbers, and is off by default. Its labels are translated for the bundled locales; override them with the `lineNumbers.hide` and `lineNumbers.show` UI string keys. See [Line Numbers](/docs/features/line-numbers/).

### Changed

- **Quieter code blocks by default:** Existing sites look different after upgrading. Editor blocks without a title no longer draw a title bar; titled blocks and terminal frames keep theirs. The copy button moves to the far right and stays visible, on frameless blocks too. The other buttons appear on hover or keyboard focus, and are always visible on touch devices. To restore the previous look, set `titleBar: always` and `toolbarButtons: always` in the config file, or pass `WithTitleBar(TitleBarAlways)` and `WithToolbarButtons(ToolbarButtonsAlways)`. Check any custom CSS or JavaScript that relies on the button order, on the buttons being direct children of `.kz-toolbar-right` or `.kz-terminal-actions`, or on the bar being drawn.
- **Smaller HTML for highlighted code:** Neighboring pieces of code with the same style now share one `<span>`, and text in the block's most common color has none, so code blocks have far fewer elements. Colors and copied text stay the same. Check any custom CSS or post-render callback that expects a `<span>` around every token.
- **File icons are off by default:** Kazari no longer adds an empty icon slot before the title of editor blocks, which showed as a gap on sites that did not fill it. If your stylesheet fills `.kz-file-icon`, set `fileIcons: true` in the config file, or pass `WithFileIcons(true)`, to keep your icons. Setting `WithFileIconResolver` turns file icons on, unless `fileIcons: false` or `WithFileIcons(false)` turns them off. See [Icons](/docs/features/icons/).
- **Clearer expand button on collapsed blocks:** The button now sits over the last faded lines instead of in an empty row below them, and says how many lines are hidden, such as "Show 24 more lines". It has an arrow, a solid background, and more contrast, in colors taken from the code theme. "Show less" stays below the open code. A custom button text (`expandButtonText`, `ExpandButtonText`, or the `collapse.expand` UI string) is kept without a line count, and now also shows on the toolbar chevron. To restore the previous text, set `expandButtonText: "Show more"` under `collapsible` in the config file. The new texts are translated for the bundled locales; override them with the `collapse.expand.singular`, `collapse.expand.plural`, and `collapse.expand.highlighted` UI string keys. The `--kz-collapse-btn-*` variables work as before, with new defaults, and `--kz-collapse-btn-icon` sets the arrow. See [Collapsible Sections](/docs/features/collapsible-sections/).
- **Shorter title bars:** Editor and terminal title bars now have the same height, 35px instead of 43px and 51px. Their buttons are slightly smaller, except on touch screens, where the bar is 39px. The `--kz-toolbar-padding` and `--kz-terminal-header-padding` variables now default to `0.125rem 1rem`. To restore the previous heights, set them to `0.375rem 1rem` and `0.625rem 1rem`.
- **Headings in Markdown blocks:** In `markdown`, `md`, and `mdx` blocks, a first line such as `# README.md` stays in the code instead of becoming the title. Code group tabs no longer use it as their label. Use `<!-- README.md -->` or `title=` to set a title. See [Frames and Titles](/docs/features/frames-and-titles/).
- **Copying `diff` blocks with `lang=`:** The copy button now copies only the new code, without `+` and `-` signs, removed lines, and patch headers. If a block has only removed lines, it copies those. `BlockInfo.RawCode` holds the same text. Plain `diff` blocks are still copied as written. See [Diff Highlighting](/docs/features/diff-highlighting/#copying).
- **Shell blocks with a file name comment:** A block that starts with a comment such as `# deploy.sh` now gets an editor frame, as documented, and its other comments are copied. Set `frame=terminal` on the block or as a language default to keep the terminal frame.
- **Alignment in `diff` blocks with `lang=`:** Added and removed lines now line up with the unchanged lines around them. Before, code indented with spaces moved one column to the left on changed lines.

### Fixed

- **Title bar color on contrasting pages:** The page background no longer shows through title bars and output panels, so a dark code theme on a light page keeps a dark bar with a readable language label. Bars shift slightly on other pages too, because they now blend with the code background instead of the page. `--kz-toolbar-bg` and `--kz-terminal-titlebar-bg` work as before.
- **Terminal colors with a per-block theme:** Terminal frames with `theme=` now use that theme's title bar and code background instead of the page theme's. `--kz-terminal-bg` and `--kz-terminal-titlebar-bg` still override them, but are no longer defined by default, so custom CSS that reads them needs a fallback such as `var(--kz-terminal-bg, var(--kz-editor-bg))`.
- **Code group tab labels:** Inactive tab labels now use the code theme's text color instead of the page's, so they stay readable with a dark code theme on a light page. `--kz-group-tab-fg` still overrides the color, but is no longer defined by default, so custom CSS that reads it needs a fallback such as `var(--kz-group-tab-fg, var(--kz-editor-fg))`.
- **Inline marker text color:** Text marked with an inline marker keeps its syntax color instead of turning black in browsers that color `<mark>`.
- **Link positions:** Links made with `@[text](url)` now cover the right text on lines indented with tabs, on wrapped lines with indentation, and in diff blocks with `lang=`.
- **File icon size and position:** An emoji icon no longer overlaps the title and is level with it, and a site-wide `box-sizing: border-box` reset no longer shrinks file icons.
- **Corners of collapsed blocks:** The expand bar at the bottom of a collapsible block now has rounded corners that match the block.
- **Blocks that start open:** With `defaultCollapsed: false`, the button below the code now says "Show less" on page load instead of "Show more".
- **Collapsed blocks with `startLineNumber`:** A collapsed block whose line numbers start above 1 now shows its full preview instead of hiding some or all of it. `collapse={N-M}` ranges and nearby marked lines also follow the displayed line numbers in these blocks.
- **Diff blocks with `startLineNumber`:** A `diff` block that uses `lang=` now marks the right added and removed lines when its line numbers do not start at 1.
- **Copying from files with Windows line endings:** Code in Markdown files saved with CRLF line endings no longer gets a blank line after every line when copied.
- **Text lost by `kazari process`:** Captions, paragraphs, and additional code blocks inside a wrapper such as `<figure class="highlight">` now stay on the page. A `<pre>` with one `<code>` element per line keeps all its lines, and a `<pre>` that mixes `<code>` elements with other text is left untouched. See [Overview](/docs/cli/overview/#text-around-code-blocks).
- **Unknown per-block theme:** A `theme=` name that the highlighter does not know no longer makes the page fail to render. The block keeps the page theme, and Kazari logs a warning.
- **`// ...` read as a file name:** A comment such as `// ...` or `# ...` in the first four lines stays in the code instead of becoming the title.
- **Collapse ranges with a trailing newline:** `Render` and `RenderWithMeta` now ignore newlines at the end of the code. A collapse range that reached the last line could produce broken HTML that showed a plain "Details" row instead of the "collapsed lines" row, and automatic collapse could start one line early.
- **`:::` inside code groups:** A `:::` line inside a fenced code block no longer ends the code group.
- **Hidden lines of collapsed blocks:** Lines shown by the expand button now keep their links, inline markers, labels, and wrap indentation.
- **Line numbers in blocks with a file name comment:** `{4}`, `focus=`, `collapse=`, and Hugo's `hl_lines` now count the lines as you wrote them, including a comment such as `// main.go` that becomes the title. Before, they were off by one line or more. If you adjusted numbers to work around this, change them back. Blocks with `startLineNumber` keep using the displayed line numbers.
- **Collapsed blocks inside code groups:** Long blocks in tabs now start collapsed, and the button hides and shows their lines.
- **Expand button with nothing to show:** A block whose preview already shows every line no longer gets a "Show more" button.
- **Highlighted lines in collapsed blocks:** The count on the expand button no longer includes lines past the end of the block, and it includes the added and removed lines of `diff` blocks with `lang=`. Markers outside the block have no effect, and huge ranges no longer slow down rendering.
- **Dark theme font styles:** Italic, bold, and underlined code in dark mode now follows the dark theme instead of the light theme.
- **Meta string values:** An unquoted value with a slash, such as `title=src/main.go`, no longer swallows the options after it. Quoted numbers such as `startLineNumber="5"` and `showLineNumbers=true` work, and a regex at the start is no longer taken as the language.
- **Language names:** `languageAliases` keys match in any case, as documented, and `lang=` on `diff` blocks ignores case and accepts aliases.
- **Themes in the config file:** Setting only `themes.light` or only `themes.dark` no longer clears the other one. Use `dark: ""` for a single theme.
- **Single theme:** `kazari process` now follows `dark: ""` in the config file instead of adding `github-dark`. With a single theme, the title bar, buttons, and line numbers also keep their light colors in dark mode, in the library too.
- **Empty config file:** A YAML config file that is empty or has only comments no longer causes an error.
- **Links:** `@[text](url)` accepts URLs with parentheses, such as Wikipedia links, and covers the right words in `ansi` blocks.
- **Terminal output:** `ansi` blocks show dim and inverse text, and no longer show control sequences such as `\x1b[K` as text. See [ANSI Rendering](/docs/features/ansi-rendering/).
- **Code group tab labels without a language:** A tab for a block that starts with an option, such as `{1}`, is labeled with its title or "Code" instead of the option.
- **Custom text for collapsed lines:** A `collapse.summary.plural` text without `%d` no longer ends in `%!(EXTRA int=3)`, and special characters in it are escaped.
- **Toolbar tooltips:** The tooltip of the last toolbar button lines up with the edge of the button, so it no longer makes narrow pages scroll sideways.
- **Terminal titles:** Long terminal titles keep a gap from the window dots and the buttons, and no longer run under the dots with `terminalDotStyle: minimal`.
- **Pages without `<head>` or `<body>` tags:** `kazari process` now adds the stylesheet after the doctype instead of before it, where it switched browsers to their old layout rules. For pages that already have the link in the wrong place, rebuild the site and process it again.
- **Theme button on dark systems:** With `BothMode`, the first click on a block's theme button now works when only the system is dark.
- **Copying comment-only terminal blocks:** The copy button now copies a terminal block in which every line starts with `#`, such as root prompts. Before, it did nothing.
- **Wrap button indentation:** Lines wrapped with the toolbar button now keep their indentation, as in blocks that start with `wrap`.
- **Links and markers inside words:** A link shows one external link icon, a highlight that starts or ends inside a word has no seams, and a regex that matches empty text no longer draws empty boxes.
- **Scrollbar of collapsed blocks:** The fade at the end of a collapsed block no longer covers the horizontal scrollbar.

## v1.2.2

Released 2026-12-24.

### Changed

- **Nuri v1.2.0:** Kazari now requires Nuri v1.2.0 instead of v1.0.1. With the Nuri highlighter, code blocks get the token output fixes and the refreshed grammars and themes of Nuri 1.1.0 and 1.2.0, so colors change for some grammars, and the first block in a language renders faster. A project that already requires a newer Nuri sees no change.

## v1.2.1

Released 2026-08-09.

### Fixed

- **Toolbar overflow on narrow viewports.** Code block toolbars could extend beyond the block boundary on small screens. The toolbar now stays contained within the code block at all viewport widths.

## v1.2.0

Released 2026-08-06.

### Added

- **`kazari process` CLI.** `kazari process [dir]` walks a folder of built HTML files and upgrades plain code blocks in place to framed, syntax-highlighted Kazari blocks with copy buttons, line numbers, and dual themes. It works on the output of any static site generator, including Hugo, Jekyll, Eleventy, mdBook, Sphinx, Zola, and Astro, with no Markdown pipeline integration. `--check` reports pending changes without writing and exits 1 when any exist. See [Overview](/docs/cli/overview/).
- **The `process` package.** The engine behind the CLI is importable as `github.com/frostybee/kazari/process`, so Go programs can run the same post-build upgrade without shelling out.
- **Goldmark-parity source recovery.** Code recovered from built HTML, whether plain blocks or highlighted markup from Chroma, Rouge, Prism, or Pygments, renders byte-identical to the same source going through the Goldmark path. Hugo `hl_lines` classes translate to Kazari line markers.
- **Hugo render hook.** A `render-codeblock.html` template, shipped at `integrations/hugo/render-codeblock.html`, stashes the full Kazari meta string in a `data-kz-meta` attribute so per-block options survive the build instead of falling back to config defaults. See [Render Hooks](/docs/cli/render-hooks/).
- **Example Hugo site.** `examples/hugo` is a complete, runnable Hugo site demonstrating the render hook, an annotated config file, and a site-wide dark mode switch. A [live version](/examples/hugo/) is deployed alongside these docs. See [Hugo Integration](/docs/cli/hugo-integration/).
- **Documented tier limits.** Meta-string-only features (focus lines, labeled ranges, explicit collapse ranges, hybrid diff, per-block overrides, output panel controls) require the render hook; hook-less pipelines still get frames, copy buttons, line numbers, and dual themes with zero configuration. Inline text markers and regex markers cannot be expressed in a Hugo fence at all, since Hugo parses only `key="value"` pairs inside the brace group.

### Fixed

- **Unstyled collapse sections without `WithCollapsible`.** A `collapse={N-M}` meta token renders a `<details>` section on any engine, but the collapse stylesheet and its `--kz-collapse-*` variable defaults, including the expand and collapse icons, were only emitted when `WithCollapsible` was configured. The section rendered with browser default styling and no icons. Both are now always part of `CSS()`. The collapse JavaScript stays conditional, since only threshold-based collapse needs it and threshold markup never renders without the config. See [Collapsible Sections](/docs/features/collapsible-sections/).

## v1.1.0

Released 2026-07-24.

### Added

- **Output panel.** The `withOutput` meta key plus a `---output---` separator line split a code block into a syntax-highlighted command section and a plain-text output panel below it. The panel is collapsible and carries its own toggle. See [Output Panel](/docs/features/output-panel/).
- **Output panel keys in file-based config.** `outputPanel`, `outputDefaultCollapsed`, and `outputSeparator` are now recognized in `kazari.config.yaml` and `kazari.config.json`. See [File-Based Config](/docs/reference/file-based-config/#output-panel).
- **`WithPostRender` callback.** Register one or more callbacks that run after each block is rendered. Each receives the HTML string and a `BlockInfo` struct describing the block, and returns the HTML to use. Enables wrapping blocks, injecting elements, and adding attributes that built-in features and CSS cannot reach. See [Post-Render Callbacks](/docs/plugins/post-render-callbacks/).
- **`BlockInfo` type.** Metadata passed to `WithPostRender` callbacks.
- **External link affordances.** Clickable code annotations created with `@[text](url)` now render an external link icon and open in a new browser tab. See [Links](/docs/features/links/).

### Changed

- The `not-content` class is now applied to every rendered block unconditionally. It previously required `WithContentExclusion` to be enabled. See [Content Exclusion](/docs/features/content-exclusion/).
- Scrollbars inside code blocks were restyled with a floating thumb, giving them a thinner appearance.
- The output panel chevron-to-label gap increased from `0.35em` to `0.5em`.

### Fixed

- Threshold-based auto-collapse is now suppressed when any line marker carries a label. Labeled ranges exist to guide the reader through specific sections, so collapsing them by default defeated their purpose. An explicit `collapse` meta key still overrides the guard. See [Collapsible Sections](/docs/features/collapsible-sections/).
- Per-block theme overrides now produce the correct toolbar background color, remap theme variables across all chrome variables, and no longer double-fade line numbers in themes that use alpha colors.
- The per-block theme toggle now overrides terminal background variables, so terminal-framed blocks respond to it correctly.
- An empty language string is treated as plaintext without emitting a warning.

### Documentation

- Added a [Syntax Highlighting](/docs/features/syntax-highlighting/) page, an ANSI rendering showcase, and cross-links between related pages.

## v1.0.1

Released 2026-06-25.

### Fixed

- The collapsible section icon color now resolves through `currentColor`, so it inherits the surrounding text color instead of using a fixed value.
- Demo: the no-frame example uses a Go snippet rather than a mismatched sample.
- Demo: the dark theme switched from `github-dark` to `github-dark-default`.

## v1.0.0

Released 2026-06-24. Initial release.

### Added

- **Frames and chrome.** Editor and terminal frames with macOS-style dots (colored or minimal), automatic frame detection from the language, title bars with file icons and language badges, and file name extraction from code comments. See [Frames and Titles](/docs/features/frames-and-titles/) and [Icons](/docs/features/icons/).
- **Toolbar.** Copy to clipboard, word wrap toggle, fullscreen with font size controls, and a per-block theme toggle. See [Toolbar](/docs/features/toolbar/).
- **Line markers.** Highlight, insertion, and deletion markers with colored backgrounds and gutter accents, range syntax (`{3, 5-8}`), labeled ranges (`{"API":3-7}`), and documented overlap resolution. See [Line Markers](/docs/features/line-markers/).
- **Inline markers.** Literal text markers, regex markers with capture groups, and inline `ins=` and `del=` variants that span multiple tokens. See [Inline Markers](/docs/features/inline-markers/).
- **Focus lines.** `focus={N-M}` dims every line outside the focused range. See [Focus Lines](/docs/features/focus-lines/).
- **Line numbers.** Engine-wide, per-language, and per-block control, with `startLineNumber=N` and an auto-width gutter. See [Line Numbers](/docs/features/line-numbers/).
- **Word wrap.** `wrap`, `preserveIndent`, and `hangingIndent=N`. See [Word Wrap](/docs/features/word-wrap/).
- **Collapsible sections.** Threshold-based auto-collapse with a preview and expand button, plus range-based `collapse={N-M}`, across four collapse styles. See [Collapsible Sections](/docs/features/collapsible-sections/).
- **Code groups.** `:::code-group` tabbed containers with tab labels, ARIA tab panel semantics, and cross-group tab sync. See [Code Groups](/docs/features/code-groups/).
- **Diff highlighting.** `diff lang="go"` strips diff prefixes, generates ins and del markers, and applies syntax highlighting to the cleaned source. See [Diff Highlighting](/docs/features/diff-highlighting/).
- **ANSI rendering.** SGR escape sequences including the standard 16 colors, the 256-color palette, RGB true color, and text attributes. See [ANSI Rendering](/docs/features/ansi-rendering/).
- **Mermaid pass-through.** `lang="mermaid"` emits a `<pre class="mermaid">` block for client-side rendering. See [Mermaid Pass-Through](/docs/features/mermaid-pass-through/).
- **Inline links.** `@[text](url)` renders clickable links inside code, with URL scheme validation. See [Links](/docs/features/links/).
- **Dual-theme rendering.** Light and dark token colors are baked into the HTML as CSS custom properties. Theme switching is pure CSS with no flash on toggle or page load. See [Dual-Theme Rendering](/docs/architecture/dual-theme-rendering/).
- **Theme configuration.** `WithThemes`, three dark mode strategies (selector, media query, both), per-block `theme=` override, a theme customizer callback, and OKLCH hue and chroma adjustments. See [Themes and Dark Mode](/docs/styling/themes-and-dark-mode/).
- **Accessibility.** Per-token WCAG contrast enforcement with a configurable minimum ratio, ARIA labels, live regions, and screen reader announcements.
- **Style isolation.** An `all: revert` reset, an optional `@layer kazari` cascade layer, and a `not-content` class for Tailwind Typography. See [CSS Custom Properties](/docs/styling/css-custom-properties/).
- **CSS custom properties.** Over 90 `--kz-*` variables covering every visual property, overridable from a stylesheet or through `WithStyleOverrides` and `WithThemedStyleOverrides`. See [CSS Variables](/docs/reference/css-variables/).
- **Pluggable highlighter.** A `Highlighter` interface with adapters for Nuri and Chroma, plus an optional `DualThemeTokenizer` interface that halves dual-theme tokenization cost. See [Custom Highlighters](/docs/plugins/custom-highlighters/).
- **Goldmark extension.** `kazarimd.New(engine)` for fenced code blocks and `kazarimd.CodeGroups(engine)` for `:::code-group` support. See [Goldmark Extension](/docs/integrations/goldmark-extension/).
- **File-based configuration.** Auto-discovery of `kazari.config.yaml`, `.yml`, and `.json` with unknown-field rejection. See [File-Based Config](/docs/reference/file-based-config/).
- **Localization.** Built-in `en-US`, `fr-FR`, and `ja-JP` locales with per-string overrides. See [Localization](/docs/features/localization/).
