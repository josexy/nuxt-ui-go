<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Container

Limit content width and add horizontal breathing room.

- Category: Themes and basic components
- Functions: `Container`
- Types: `ContainerOptions`
- Theme key: `nui.ComponentContainer` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Place page content inside `Container`'s callback, which runs once as the container is made, and set `MaxWidth` to cap its width. Leave `Padding` unset for responsive horizontal spacing, or provide a fixed DIP value.

## Things to know

- Default horizontal padding adapts to window width: 16 DIP below 640 DIP, 24 DIP for 640–1023 DIP, and 32 DIP at 1024 DIP or wider (scaled by theme `Density`).
- Use `Padding: nui.Set(0)` to remove padding. When `MaxWidth` is unset, `Tokens.ContainerWidth` (1280 DIP by default) is used.

## API

```go
// Container centers content, made once as the container is, and limits its
// width. Its horizontal padding follows the window's width: 16 DIPs, 24
// from 640 and 32 from 1024, times the density.
func Container[P ContainerProps](t Theme, props P, children func()) ui.Element
```

### ContainerOptions

```go
type ContainerOptions struct {
	// MaxWidth defaults to the tokens' ContainerWidth. Padding is the
	// horizontal padding, which otherwise follows the window's width.
	MaxWidth, Padding Optional[float32]
	Decoration
}
```

### Related types

```go
// ContainerProps is what Container takes for its options: options set
// once, or a function giving them.
type ContainerProps interface {
	ContainerOptions | func() ContainerOptions
}
```

Types documented in other references: `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Themes and basic components

#### Components and parts › Page structure and actions (excerpt)

| Component | Purpose and main options | Parts |
| --- | --- | --- |
| Container | Centers content and limits its width. `MaxWidth` and `Padding` are `Optional[float32]` | Root |

`nui.Container(theme, props, children)` takes `ContainerOptions` or a function returning them, and runs `children` once, as the container is made. Its horizontal padding follows the window width: 16 DIP below 640, 24 DIP below 1024, and 32 DIP above, times Density; crossing a width restyles the container without making anything anew. An explicit `Padding` is fixed, and `nui.Set(0)` removes it. The instance's `Root` slot is over both.

### Migrating to the run-once API

#### Content callbacks (excerpt)

Content callbacks run once each time their region is mounted. Card, Container and ScrollArea use `func()`; Modal, Slideover, Form and FormField use `func(Theme)`. Consult the component signature for other builders. Use `ui.Show`, `ui.For` and bindings inside them for what changes, and `ui.OnCleanup` for work to cancel when the content goes. Use the supplied Theme for scoped controls, or capture the app Theme for a callback without an argument.

#### Components (excerpt)

| Component | Changes |
| --- | --- |
| Container | `Container(theme, props, children)`, with `props` a `ContainerOptions` or a function returning one. `children` runs once, as the container is made |

## Complete example

A runnable program. App state lives in signals in the model `app`, made outside the view, and the view runs once.

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
	Draft *ui.Signal[string]
}

func (app *model) view(theme nui.Theme) {
	nui.Container(theme, nui.ContainerOptions{MaxWidth: nui.Set(float32(480))}, func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(3), theme.Style(func(t nui.Tokens) s.Attr { return s.Background(t.Primary) })).Label("Content boundary")
		nui.Input(theme, app.Draft, nui.InputOptions{Label: "Container draft"}).Style(s.Width(s.Fill))
	}).Label("Container preview")
}

func main() {
	app := &model{}
	app.Draft = ui.NewSignal("A persistent draft")
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Container · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
