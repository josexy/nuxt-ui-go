<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Skeleton

Show a loading placeholder before real content arrives.

- Category: Themes and basic components
- Functions: `Skeleton`
- Types: `SkeletonOptions`
- Theme key: `nui.ComponentSkeleton` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Set placeholder dimensions with `Width` and `Height` (160×16 DIP by default, with height following text scale). Add `.Style(s.Width(s.Fill))` to the returned element, as it is made, to span its parent. Your app controls when to swap in real content.

## Things to know

- The pulse animation varies opacity and still runs under reduced motion; set `Animate: nui.Set(false)` or disable animations to keep it static. The pulse changes only the painted opacity; it runs no binding.
- Set the placeholder color with `s.Background` in the `Root` slot or on the returned element; the pulse fades the whole element.

## API

```go
// Skeleton is a loading placeholder, a status named "Loading…". It pulses
// its opacity once per Motion.Pulse, at paint, unless motion is off or
// Animate is false.
func Skeleton[P SkeletonProps](t Theme, props P) ui.Element
```

### SkeletonOptions

```go
type SkeletonOptions struct {
	Width, Height Optional[float32] // Default to 160 DIP and a line of 16 DIP text.
	Animate       Optional[bool]
	Decoration
}
```

### Related types

```go
// SkeletonProps is what Skeleton takes for its options: options set once,
// or a function giving them.
type SkeletonProps interface {
	SkeletonOptions | func() SkeletonOptions
}
```

Types documented in other references: `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Themes and basic components

#### Components and parts › Indicators, separators, and loading (excerpt)

| Component | Purpose and main options | Parts |
| --- | --- | --- |
| Skeleton | A loading placeholder, 160×16 DIP by default | Root |

#### Components and parts › Progress and animation (excerpt)

**Skeleton**'s default height follows the text scale; explicit sizes do not. Add `.Style(s.Width(s.Fill))` to the returned element to fill the parent. The pulse fades the whole placeholder once per `Motion.Pulse`, at paint, running no binding; it continues under reduced motion, and stops with `Animate: nui.Set(false)` or at Off. Set its color with `s.Background` in the `Root` slot, or on the returned element. Your app decides when to show and hide placeholders.

**When animations stop:** color transitions, spinners, the Skeleton pulse and Progress's indicator run at paint and run no binding. Progress's indeterminate indicator is painted, so it asks for no frames while it is out of view, unless it sits in a `ui.Show`, `ui.For` or `ui.DynamicOn`: MyGo paints what those hold out of view too. Spinners and the Skeleton pulse are MyGo animated values: they ask for frames while they play, in view or not, until they unmount, their Loading or Animate is turned off, or the level is Off. No component uses timer goroutines.

### Migrating to the run-once API

#### Components (excerpt)

| Component | Changes |
| --- | --- |
| Skeleton | `Skeleton(theme, props)`. `.Style(s.Width(s.Fill))` in place of `FillWidth()`; the color is `s.Background` in the `Root` slot, in place of `UI[Root].Background` |

### Compatibility and known limitations

#### Accessibility and motion (excerpt)

Under reduced motion, from the system or `Theme.Motion.Reduce`, components stop moving, scaling, sliding, and rotating, and keep fades, color transitions, spinners, and the Skeleton pulse, as Nuxt UI and MyGo do (see [Motion levels](app.md)). Accordion and Collapsible open at once there, where Nuxt UI keeps their height animation. `AppConfig.DisableAnimations` turns nui's animation off; MyGo's scroll glide and caret blink stop only if the app also calls `c.DisableAnimations()`.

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
}

func (app *model) view(theme nui.Theme) {
	nui.Skeleton(theme, nui.SkeletonOptions{Width: nui.Set(float32(240)), Height: nui.Set(float32(72)), Decoration: nui.Decoration{Slots: nui.Slots{nui.Root: s.Radius(float32(6))}}})
}

func main() {
	app := &model{}
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Skeleton · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
