---
title: "Theme Gallery"
description: "Visual reference of all 65 bundled syntax highlighting themes."
tags: [theming, highlighter]
sidebar:
  order: 4
# The gallery is for comparing colors, so its blocks show no toolbar buttons.
# The minimum height keeps the title bar from shrinking without them.
head:
  - tag: style
    content: ".sarde-markdown-content .kazari-block .kz-toolbar-right { display: none; } .sarde-markdown-content .kazari-block .kz-toolbar-left { min-height: 1.75rem; }"
---

Nuri ships 65 VS Code themes. Each block below renders the same Go snippet in a single theme so you can compare colors across families. The theme name matches the string you pass to `WithThemes()` or the `theme=` meta token.

### GitHub

:::columns
:::column
**github-dark**

```go wrap title="github-dark" theme="github-dark,github-dark"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::column
**github-light**

```go wrap title="github-light" theme="github-light,github-light"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::

:::columns
:::column
**github-dark-default**

```go wrap title="github-dark-default" theme="github-dark-default,github-dark-default"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::column
**github-light-default**

```go wrap title="github-light-default" theme="github-light-default,github-light-default"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::

:::columns
:::column
**github-dark-dimmed**

```go wrap title="github-dark-dimmed" theme="github-dark-dimmed,github-dark-dimmed"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::column
**github-dark-high-contrast**

```go wrap title="github-dark-high-contrast" theme="github-dark-high-contrast,github-dark-high-contrast"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::

:::columns(cols="1")
:::column
**github-light-high-contrast**

```go wrap title="github-light-high-contrast" theme="github-light-high-contrast,github-light-high-contrast"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::

### Catppuccin

:::columns
:::column
**catppuccin-mocha**

```go wrap title="catppuccin-mocha" theme="catppuccin-mocha,catppuccin-mocha"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::column
**catppuccin-latte**

```go wrap title="catppuccin-latte" theme="catppuccin-latte,catppuccin-latte"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::

:::columns
:::column
**catppuccin-macchiato**

```go wrap title="catppuccin-macchiato" theme="catppuccin-macchiato,catppuccin-macchiato"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::column
**catppuccin-frappe**

```go wrap title="catppuccin-frappe" theme="catppuccin-frappe,catppuccin-frappe"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::

### Gruvbox

:::columns
:::column
**gruvbox-dark-hard**

```go wrap title="gruvbox-dark-hard" theme="gruvbox-dark-hard,gruvbox-dark-hard"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::column
**gruvbox-light-hard**

```go wrap title="gruvbox-light-hard" theme="gruvbox-light-hard,gruvbox-light-hard"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::

:::columns
:::column
**gruvbox-dark-medium**

```go wrap title="gruvbox-dark-medium" theme="gruvbox-dark-medium,gruvbox-dark-medium"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::column
**gruvbox-light-medium**

```go wrap title="gruvbox-light-medium" theme="gruvbox-light-medium,gruvbox-light-medium"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::

:::columns
:::column
**gruvbox-dark-soft**

```go wrap title="gruvbox-dark-soft" theme="gruvbox-dark-soft,gruvbox-dark-soft"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::column
**gruvbox-light-soft**

```go wrap title="gruvbox-light-soft" theme="gruvbox-light-soft,gruvbox-light-soft"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::

### Rose Pine

:::columns
:::column
**rose-pine**

```go wrap title="rose-pine" theme="rose-pine,rose-pine"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::column
**rose-pine-dawn**

```go wrap title="rose-pine-dawn" theme="rose-pine-dawn,rose-pine-dawn"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::

:::columns(cols="1")
:::column
**rose-pine-moon**

```go wrap title="rose-pine-moon" theme="rose-pine-moon,rose-pine-moon"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::

### Ayu

:::columns
:::column
**ayu-dark**

```go wrap title="ayu-dark" theme="ayu-dark,ayu-dark"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::column
**ayu-light**

```go wrap title="ayu-light" theme="ayu-light,ayu-light"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::

:::columns(cols="1")
:::column
**ayu-mirage**

```go wrap title="ayu-mirage" theme="ayu-mirage,ayu-mirage"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::

### Vitesse

:::columns
:::column
**vitesse-dark**

```go wrap title="vitesse-dark" theme="vitesse-dark,vitesse-dark"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::column
**vitesse-light**

```go wrap title="vitesse-light" theme="vitesse-light,vitesse-light"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::

:::columns(cols="1")
:::column
**vitesse-black**

```go wrap title="vitesse-black" theme="vitesse-black,vitesse-black"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::

### Material

:::columns
:::column
**material-theme**

```go wrap title="material-theme" theme="material-theme,material-theme"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::column
**material-theme-lighter**

```go wrap title="material-theme-lighter" theme="material-theme-lighter,material-theme-lighter"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::

:::columns
:::column
**material-theme-darker**

```go wrap title="material-theme-darker" theme="material-theme-darker,material-theme-darker"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::column
**material-theme-ocean**

```go wrap title="material-theme-ocean" theme="material-theme-ocean,material-theme-ocean"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::

:::columns(cols="1")
:::column
**material-theme-palenight**

```go wrap title="material-theme-palenight" theme="material-theme-palenight,material-theme-palenight"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::

### Solarized

:::columns
:::column
**solarized-dark**

```go wrap title="solarized-dark" theme="solarized-dark,solarized-dark"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::column
**solarized-light**

```go wrap title="solarized-light" theme="solarized-light,solarized-light"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::

### Everforest

:::columns
:::column
**everforest-dark**

```go wrap title="everforest-dark" theme="everforest-dark,everforest-dark"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::column
**everforest-light**

```go wrap title="everforest-light" theme="everforest-light,everforest-light"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::

### Kanagawa

:::columns
:::column
**kanagawa-wave**

```go wrap title="kanagawa-wave" theme="kanagawa-wave,kanagawa-wave"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::column
**kanagawa-lotus**

```go wrap title="kanagawa-lotus" theme="kanagawa-lotus,kanagawa-lotus"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::

:::columns(cols="1")
:::column
**kanagawa-dragon**

```go wrap title="kanagawa-dragon" theme="kanagawa-dragon,kanagawa-dragon"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::

### Night Owl

:::columns
:::column
**night-owl**

```go wrap title="night-owl" theme="night-owl,night-owl"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::column
**night-owl-light**

```go wrap title="night-owl-light" theme="night-owl-light,night-owl-light"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::

### Min

:::columns
:::column
**min-dark**

```go wrap title="min-dark" theme="min-dark,min-dark"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::column
**min-light**

```go wrap title="min-light" theme="min-light,min-light"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::

### One

:::columns
:::column
**one-dark-pro**

```go wrap title="one-dark-pro" theme="one-dark-pro,one-dark-pro"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::column
**one-light**

```go wrap title="one-light" theme="one-light,one-light"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::

### Slack

:::columns
:::column
**slack-dark**

```go wrap title="slack-dark" theme="slack-dark,slack-dark"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::column
**slack-ochin**

```go wrap title="slack-ochin" theme="slack-ochin,slack-ochin"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::

### Horizon

:::columns
:::column
**horizon**

```go wrap title="horizon" theme="horizon,horizon"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::column
**horizon-bright**

```go wrap title="horizon-bright" theme="horizon-bright,horizon-bright"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::

### Dracula

:::columns
:::column
**dracula**

```go wrap title="dracula" theme="dracula,dracula"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::column
**dracula-soft**

```go wrap title="dracula-soft" theme="dracula-soft,dracula-soft"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::

### VS Code

:::columns
:::column
**dark-plus**

```go wrap title="dark-plus" theme="dark-plus,dark-plus"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::column
**light-plus**

```go wrap title="light-plus" theme="light-plus,light-plus"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::

### Standalone

:::columns
:::column
**nord**

```go wrap title="nord" theme="nord,nord"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::column
**monokai**

```go wrap title="monokai" theme="monokai,monokai"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::

:::columns
:::column
**tokyo-night**

```go wrap title="tokyo-night" theme="tokyo-night,tokyo-night"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::column
**andromeeda**

```go wrap title="andromeeda" theme="andromeeda,andromeeda"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::

:::columns
:::column
**aurora-x**

```go wrap title="aurora-x" theme="aurora-x,aurora-x"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::column
**houston**

```go wrap title="houston" theme="houston,houston"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::

:::columns
:::column
**laserwave**

```go wrap title="laserwave" theme="laserwave,laserwave"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::column
**plastic**

```go wrap title="plastic" theme="plastic,plastic"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::

:::columns
:::column
**poimandres**

```go wrap title="poimandres" theme="poimandres,poimandres"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::column
**red**

```go wrap title="red" theme="red,red"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::

:::columns
:::column
**snazzy-light**

```go wrap title="snazzy-light" theme="snazzy-light,snazzy-light"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::column
**synthwave-84**

```go wrap title="synthwave-84" theme="synthwave-84,synthwave-84"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::

:::columns(cols="1")
:::column
**vesper**

```go wrap title="vesper" theme="vesper,vesper"
package main

import "fmt"

// Greet returns a greeting for the given name.
func Greet(name string, times int) string {
    if times <= 0 {
        return "Hello, stranger!"
    }
    return fmt.Sprintf("Hello, %s! (%d)", name, times)
}
```
:::
:::
