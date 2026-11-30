<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Skeleton

Show a loading placeholder before real content arrives.

- Category: Themes and basic components
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `Skeleton`
- Types: `SkeletonOptions`
- Theme key: `nui.ComponentSkeleton` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Set placeholder dimensions with `Width` and `Height` (160×16 DIP by default, with height following text scale). Call `.FillWidth()` on the returned element to span its parent. Your app controls when to swap in real content.

## Things to know

- The pulse animation varies opacity and still runs under reduced motion; set `Animate: nui.Set(false)` or disable animations to keep it static. Offscreen skeletons stop requesting frames.
- Customize the pulse color via `UI[Root].Background`; `Style.Background` does not replace the drawn pulse color.

## API

```go
func Skeleton(c *ui.Context, t Theme, opts SkeletonOptions) ui.Element
```

### SkeletonOptions

```go
type SkeletonOptions struct {
	Width, Height Optional[float32]
	Animate       Optional[bool]
	Decoration
}
```

Types documented in other references: `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Themes and basic components

#### Style overrides › Styling a single part (excerpt)

Custom-drawn parts, such as loading spinners and the Skeleton pulse, take their color from `UI` (for example `UI[Leading].Foreground`); a `TextColor` or `Background` set in Style does not change it.

#### Components and parts › Indicators, separators, and loading (excerpt)

| Component | Purpose and main options | Parts |
| --- | --- | --- |
| Skeleton | A loading placeholder, 160×16 DIP by default | Root |

#### Components and parts › Progress and animation (excerpt)

**Skeleton**'s default height follows the text scale; explicit sizes do not. Call FillWidth on the returned element to fill the parent. The pulse fades its background once per `Motion.Pulse`, continues under reduced motion, and stops with `Animate: nui.Set(false)` or at Off. Set its color with `UI[Root].Background`. Your app decides when to show and hide placeholders.

### Compatibility and known limitations

#### Accessibility and motion (excerpt)

Under reduced motion, from the system or `Theme.Motion.Reduce`, components stop moving, scaling, sliding, and rotating, and keep fades, color transitions, spinners, and the Skeleton pulse, as Nuxt UI and MyGo do (see [Motion levels](app.md)). Accordion and Collapsible open at once there, where Nuxt UI keeps their height animation. `AppConfig.DisableAnimations` turns nui's animation off; MyGo's scroll glide and caret blink stop only if the app also calls `c.DisableAnimations()`.

## Complete example

A runnable program. App state lives in `example`, outside the view, and the view only builds UI.

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type example struct{}

func (s *example) view(c *ui.Context, t nui.Theme) {
	nui.Skeleton(c.Key("skeleton"), t, nui.SkeletonOptions{Width: nui.Set(float32(240)), Height: nui.Set(float32(72)), Decoration: nui.Decoration{UI: nui.Styles{nui.Root: {Radius: nui.Set(float32(6))}}, Style: func(_ nui.Slot, e ui.Element) {
	}}})
}

func main() {
	s := &example{}

	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Skeleton · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
