<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Drawer

A native bottom sheet with a draggable handle for resizing and pull-down dismissal.

- Category: Advanced interaction and layout
- Functions: `Drawer`
- Types: `DrawerOptions`
- Theme key: `nui.ComponentDrawer` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Bind the opening signal with `Drawer(theme, open, options, content)`. `Extent` sets the height on each opening and defaults to half the available height. Set `MinExtent` and `MaxExtent` to bound the height in DIP. `Inset` adds 16 DIP margins.

## Things to know

- Only the handle resizes the sheet. The body scrolls between a fixed header and footer. Hiding the handle also removes keyboard resizing.
- Reopening or changing `Extent` resets the height. Content mounts once per opening, so store durable drafts in application signals. `Dismissible=false` blocks pull-down, Escape and backdrop dismissal. The close button still works.
- There are no snap points or velocity gestures. The former DrawerState, SnapPoints, OnSnap and drag threshold options are gone. Extent and MaxExtent set the height.

## API

```go
// Drawer is a native bottom sheet. Content mounts once per opening. Dragging
// the handle past the lower limit and releasing requests dismissal.
func Drawer[P DrawerProps](t Theme, open *ui.Signal[bool], props P, content func(Theme))
```

### DrawerOptions

```go
// DrawerOptions are a Drawer's options. Its width follows the window.
type DrawerOptions struct {
	Title, Description, CloseLabel string
	Dismissible, CloseButton       Optional[bool]
	Transition                     Optional[bool]
	Close                          *ButtonOptions
	CloseIcon                      *ui.SVG
	// Overlay hides only the backdrop paint; the native modal scope remains.
	Overlay Optional[bool]
	// Header and Footer build their content once while that region is mounted.
	Header, Footer          func(Theme)
	OnClose, OnClosePrevent func()
	// ReturnFocus points to a mounted element. Nil uses native restoration.
	ReturnFocus *ui.Element
	// Extent sets the starting height in DIP on open and when changed.
	// Unset uses half the available height.
	Extent Optional[float32]
	// MinExtent and MaxExtent bound the height in DIP. The default range
	// runs from 160 DIP (or a smaller initial height) to the available height.
	MinExtent, MaxExtent Optional[float32]
	// Handle defaults to true. Drag or use the arrow keys to resize.
	Handle Optional[bool]
	Inset  bool
	Decoration
}
```

### Related types

```go
type DrawerProps interface {
	DrawerOptions | func() DrawerOptions
}
```

Types documented in other references: `ButtonOptions` → [button.md](button.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Advanced interaction, charts, and layout

#### Drawer

`Drawer(theme, open, options, content)` binds a native bottom sheet to an opening signal. Drag the top handle to resize the sheet. Dragging keeps the current editor and its selection. The body scrolls independently between a fixed header and footer. Tab to the handle and use Up or Down for 10 DIP steps, Home for the minimum or End for the maximum. `Handle: nui.Set(false)` removes the handle and its keyboard actions.

```go
nui.Drawer(theme, open, nui.DrawerOptions{
    Title:     "Review",
    Extent:    nui.Set(float32(320)),
    MinExtent: nui.Set(float32(180)),
    MaxExtent: nui.Set(float32(560)),
}, func(t nui.Theme) {
    ui.Text("Review the changes before saving.")
})
```

Each opening starts at `Extent`, which defaults to half the available height. Changing `Extent` while open also resets a manual resize. `Inset` leaves theme-scaled 16 DIP margins. `MinExtent` defaults to the smaller of 160 DIP and the starting height. `MaxExtent` defaults to the available height. The window always caps the sheet. A small minimum leaves 40 DIP for the grip when the starting height and available space permit it. Supply finite, non-negative heights with `MinExtent <= MaxExtent`.

Pull down 40 DIP past the minimum and release to request dismissal. For a minimum under 80 DIP, pull half that minimum instead. Keyboard resizing stops at the limits. `Dismissible: nui.Set(false)` blocks a pull-down, Escape or backdrop click and calls `OnClosePrevent` once. A blocked pull restores the previous height. An explicit close button still works and is hidden by default unless `Close` enables it. `OnClose` reports user dismissal once. Application assignments stay silent.

Content builds once per opening. Keep durable drafts in application signals. Closing unmounts local content, and reopening during native exit can create a fresh editor and scroll position. Focus restoration and Full/Reduced/Off transitions reuse native Dialog behavior.

Slots cover Backdrop, ContainerSlot, Panel, Thumb (handle hit area), Indicator (bar), Header, Label, Description, Body, Footer and Close.

#### State and part index (excerpt)

| Component | Persistent state or data | Parts |
| --- | --- | --- |
| Drawer | Opening signal | Backdrop, ContainerSlot, Panel, Thumb (handle hit area), Indicator (bar), Header, Label, Description, Body, Footer, Close |

### Overlays, menus, and navigation

#### Modal and Slideover › Slideover: open from an edge (excerpt)

Backdrop Background overrides affect its paint. Overlay false removes only the paint. Backdrop opacity also affects its children. Slideover has no dragging. For a bottom sheet with a resize handle and pull-down dismissal, use Drawer.

### Compatibility and known limitations

#### Feature scope › Layout and navigation (excerpt)

| Area | Current behavior and limits |
| --- | --- |
| Drawer | Drag the top handle or use Up/Down and Home/End to resize. Pull past the minimum and release to request dismissal. Native Dialog manages lifetime and focus return. Header/Footer stay outside the scrolling Body. No snap points or velocity gestures |

## Complete example

A runnable program. App state lives in signals in the model `app`, made outside the view, and the view runs once.

```go
package main

import (
	"fmt"
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
	Open  *ui.Signal[bool]
	Draft *ui.Signal[string]
}

func (app *model) view(theme nui.Theme) {
	nui.Button(theme, "Open drawer", nui.ButtonOptions{}).OnClick(func() { app.Open.Set(true) })
	nui.Drawer(theme, app.Open, func() nui.DrawerOptions {
		var slots nui.Slots
		return nui.DrawerOptions{Title: "Quick actions", CloseButton: nui.Set(false), Decoration: nui.Decoration{Slots: slots}, Footer: func(t nui.Theme) {
			nui.Button(t, "Done", nui.ButtonOptions{}).OnClick(func() { app.Open.Set(false) })
		}, Handle: nui.Set(true), Extent: nui.Set(float32(320))}
	}, func(t nui.Theme) {
		nui.Input(t, app.Draft, nui.InputOptions{Label: "Drawer draft"})
		ui.Text("Drag the top handle to resize. Pull down past the minimum to close.")
		for i := range 8 {
			ui.Text(fmt.Sprintf("Review item %02d", i+1))
		}
	})
}

func main() {
	app := &model{}
	app.Open = ui.NewSignal(false)
	app.Draft = ui.NewSignal("Review build")
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Drawer · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
