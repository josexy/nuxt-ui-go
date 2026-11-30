<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Drawer

Bottom sheet drawer with a drag handle and customizable snap heights.

- Category: Advanced interaction and layout
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `Drawer`
- Types: `DrawerOptions`, `DrawerState`
- Theme key: `nui.ComponentDrawer` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Keep `DrawerState` persistent, controlling visibility with `Open` and height stop with `Snap`. `SnapPoints` are ascending fractions of available height (e.g. `0.5`, `0.85`). Keep calling `Drawer` while closed for exit animation and focus return.

## Things to know

- Opens from the bottom only and drags via its handle. `SnapPoints` accepts fractions in `(0, 1]` (default `0.5`, `0.85`), not pixel strings.
- `DismissDistance` and `DismissVelocity` are native dismissal thresholds (`0` uses defaults). `Overlay: false` hides the backdrop while keeping modal focus trapping.
- Inherited `Width`, `MaxHeight`, and `Fullscreen` from `ModalOptions` do not apply.

## API

```go
// Drawer is a bottom sheet. Only its handle drags; scrolling body content cannot dismiss it.
// Call every frame, including while closed, as for Slideover.
func Drawer(c *ui.Context, t Theme, s *DrawerState, o DrawerOptions, content func(Theme)) ui.Element
```

### DrawerOptions

```go
type DrawerOptions struct {
	ModalOptions
	Handle Optional[bool]
	Inset  bool
	// SnapPoints are ascending fractions of available window height, in (0,1].
	SnapPoints                       []float32
	DismissDistance, DismissVelocity float32
	OnSnap                           func(int)
}
```

### DrawerState

```go
type DrawerState struct {
	Open bool
	Snap int
	// contains filtered or unexported fields
}
```

Types documented in other references: `ModalOptions` → [modal.md](modal.md), `Optional` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Advanced interaction, charts, and layout

#### Drawer

##### Control the open state and height

Drawer is a modal bottom sheet with a drag handle. Your app keeps a DrawerState and controls `Open` and the snap position `Snap`. The title, body, and footer scroll together, so the actions stay reachable at the lowest height. For other edges, use Slideover.

SnapPoints default to 50% and 85% of the window height; they must be strictly increasing fractions in `(0, 1]`. `Inset: true` adds a 16 DIP margin.

##### Dragging and closing

Only the handle drags. On release, a snap point is chosen from the height and velocity. The drawer closes below half the lowest snap point, or when flung down more than DismissDistance (80 DIP) faster than DismissVelocity (900 DIP/s); 0 keeps the defaults.

`Dismissible: nui.Set(false)` blocks closing by drag, overlay click, and Escape, and fires OnClosePrevent. The close button is off by default but appears when you pass Close options. The handle is focusable: Up/Down switch snap points and Home/End go to the ends. OnSnap and OnClose report user actions only.

At Full, snap changes ease over 200 ms while a drag follows the pointer; under reduced motion and at Off they are immediate. Opening and closing animate like Slideover. Call Drawer on every build, including when closed. There is no dragging from other edges, spring physics, or touch gestures linked to scrolling.

#### State and part index (excerpt)

| Component | Persistent state or data | Parts |
| --- | --- | --- |
| Drawer | DrawerState | Backdrop, Panel, ContainerSlot, Thumb (handle area), Indicator (handle bar), Header, Label, Description, Body, Footer, Close |

### Overlays, menus, and navigation

#### Modal and Slideover › Slideover: open from an edge (excerpt)

The panel slides over 200 ms; under reduced motion it fades in place, and at Off or with `Transition: nui.Set(false)` it changes at once. As it closes, the window behind takes input and focus returns at once, while the leaving panel keeps its scroll position and local state until it is gone. Drawer and the narrow-window Sidebar leave the same way.

A Backdrop Background override fades in and out too. To hide only the overlay, use `Overlay: nui.Set(false)` or a transparent background, not Backdrop opacity, which also affects the panel. Slideover cannot be resized by dragging; for a draggable bottom sheet, use Drawer.

### Compatibility and known limitations

#### Feature scope › Layout and navigation (excerpt)

| Area | Current behavior and limits |
| --- | --- |
| Drawer | Dragged by a bottom handle; the content scrolls as a whole. No other edges, Vaul background scaling, or scroll-linked gestures. SnapPoints are height fractions, and snapping eases over 200 ms instead of a spring |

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

type example struct {
	Drawer                   nui.DrawerState
	Opener                   ui.Handle
	Draft                    string
	Snaps, Closed, Prevented int
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	var parts nui.Styles

	nui.Button(c.Key("open"), t, "Open drawer", nui.ButtonOptions{}).Bind(&s.Opener).OnClick(func() { s.Drawer.Open = true })
	nui.Drawer(c.Key("drawer"), t, &s.Drawer, nui.DrawerOptions{ModalOptions: nui.ModalOptions{Title: "Quick actions", CloseButton: nui.Set(false), ReturnFocus: &s.Opener, OnClose: func() { s.Closed++ }, OnClosePrevent: func() { s.Prevented++ }, Decoration: nui.Decoration{UI: parts}, Footer: func(c *ui.Context, t nui.Theme) {
		nui.Button(c.Key("close"), t, "Done", nui.ButtonOptions{}).OnClick(func() { s.Drawer.Open = false })
		ui.Textf(c, "Snap: %d · Changes: %d · Closed: %d · Prevented: %d", s.Drawer.Snap, s.Snaps, s.Closed, s.Prevented)
	}}, Handle: nui.Set(true), SnapPoints: []float32{0.5, 0.8}, OnSnap: func(int) { s.Snaps++ }}, func(t nui.Theme) {
		nui.Input(c.Key("draft"), t, &s.Draft, nui.InputOptions{Label: "Drawer draft"})
		ui.Text(c, "Drag the bottom drawer handle.")
		for i := range 8 {
			ui.Textf(c, "Review item %02d", i+1)
		}
	})
	ui.Textf(c, "Snap: %d · Changes: %d · Closed: %d · Prevented: %d", s.Drawer.Snap, s.Snaps, s.Closed, s.Prevented)
}

func main() {
	s := &example{}

	s.Draft = "Review build"
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Drawer · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
