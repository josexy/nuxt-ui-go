<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Marquee

Continuously scroll display-only text, logos, or badges in a marquee.

- Category: Advanced interaction and layout
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `Marquee`
- Types: `MarqueeOptions`
- Theme key: `nui.ComponentMarquee` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

`Repeat` sets how many copies are rendered (default 4; `0` builds nothing, and `1` may leave a gap). `Speed` defaults to 32 DIP/s and `Gap` to 64 DIP. Keep the content callback display-only.

## Things to know

- The callback runs `Repeat` times per build—do not put interactive controls or side effects inside it.
- Motion pauses automatically on focus, manual pause, `Active: false`, disabled ancestors, offscreen clipping, reduced motion, or animations off.

## API

```go
func Marquee(c *ui.Context, t Theme, s *MarqueeState, o MarqueeOptions, content func()) ui.Element
```

### MarqueeOptions

```go
type MarqueeOptions struct {
	Label              string
	Vertical, Reverse  bool
	Orientation        Orientation
	PauseOnHover       bool
	Speed, Gap, Height float32
	Active             Optional[bool]
	// Repeat is the number of content copies. Unset uses four; explicit zero is empty.
	Repeat Optional[int]
	// Overlay fades the content in and out at both edges; defaults to true.
	Overlay Optional[bool]
	// ContentKey resets the phase when content changes. Children must be presentation-only.
	ContentKey string
	Decoration
}
```

### Related types

```go
type MarqueeState struct {
	// Offset is the content's phase within one period of it and its gap, as
	// of the last build: between builds the content moves in frames that only
	// paint. Set it to move the content there.
	Offset float32
	Paused bool
}
```

Types documented in other references: `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Orientation` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Advanced interaction, charts, and layout

#### Carousel and Marquee

##### Marquee: continuously scrolling content

Marquee scrolls decorative content. It supports Orientation, Reverse, Speed (32 DIP/s), Gap (64 DIP), Height (44 DIP), and Repeat (4 copies; `nui.Set(0)` builds none). Each copy is at least as long as the container, so short content scrolls too. The ends fade into the background unless `Overlay: nui.Set(false)`.

Paused, `Active: false`, focus, a disabled parent, PauseOnHover while hovered, reduced motion, and Off stop it. Changing ContentKey restarts it. Motion follows RTL.

The content moves in frames that only repaint, and Marquee rebuilds about once a second, so `MarqueeState.Offset` is the phase as of the last build. **The content callback runs Repeat times per build: put only display elements in it**, never inputs, buttons, or side effects. Root styles the container and Body each copy. Check how the repeated content is read with your target screen readers.

##### Stopping animation when hidden

Neither component uses timer goroutines or rebuilds on every frame. Both stop when what they show is scrolled out of view, clipped, or kept mounted in a hidden panel. A window out of sight draws no frames, so they stand still until it shows again. Which windows count as out of sight depends on the platform: a window covered by others on Windows or Linux, or any window under Wayland, keeps drawing. Set `Active: false` for content you hide by other means.

#### State and part index (excerpt)

| Component | Persistent state or data | Parts |
| --- | --- | --- |
| Marquee | MarqueeState | Root, Body |

### Compatibility and known limitations

#### Accessibility and motion (excerpt)

| Area | Current limitation |
| --- | --- |
| Marquee | How repeated content is read needs verification |

## Complete example

A runnable program. App state lives in `example`, outside the view, and the view only builds UI.

```go
package main

import (
	"fmt"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type example struct {
	Marquee    nui.MarqueeState
	Generation int
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	ui.Row(c).Wrap().Gap(8).Children(func() {
		nui.Button(c, t, "Pause / resume", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { s.Marquee.Paused = !s.Marquee.Paused })
		nui.Button(c, t, "Replace content", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { s.Generation++ })
	})
	direction := ui.LeftToRight

	var styles nui.Styles

	ui.Column(c.Key("direction")).Direction(direction).Disabled(false).Children(func() {
		nui.Marquee(c.Key("marquee"), t, &s.Marquee, nui.MarqueeOptions{Label: "Technologies", Height: 160, Speed: float32(32), Repeat: nui.Set(int(4)), Orientation: nui.Horizontal, Overlay: nui.Set(true), Active: nui.Set(true), ContentKey: fmt.Sprint(s.Generation), Decoration: nui.Decoration{UI: styles}}, func() {
			nui.Badge(c.Key("release"), t, fmt.Sprintf("Release %d", s.Generation), nui.BadgeOptions{Variant: nui.Soft, Size: nui.LG})
			nui.Badge(c.Key("go"), t, "Go / MyGo", nui.BadgeOptions{Variant: nui.Outline, Size: nui.LG})
		})
	})
	ui.Textf(c, "Paused: %t · Content: %d", s.Marquee.Paused, s.Generation)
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
		mygo.NewWindow(mygo.WindowOptions{Title: "Marquee · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
