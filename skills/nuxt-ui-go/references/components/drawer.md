<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Drawer

Native bottom sheet with controlled opening, configured height and a decorative handle.

- Category: Advanced interaction and layout
- Functions: `Drawer`
- Types: `DrawerOptions`
- Theme key: `nui.ComponentDrawer` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

`Drawer(theme, open, options, content)` accepts an opening signal. Extent is height in DIP; unset uses half the available window height. Inset adds a 16 DIP margin. Content mounts once per opening; store durable drafts in application signals.

## Things to know

- DrawerState, SnapPoints, OnSnap, drag thresholds and drag resize/dismiss are removed. The handle is decorative and has no focus or arrow-key action. Applications own custom snap/gesture interaction.
- Native Dialog owns lifetime, focus return and transitions. Closing unmounts content; rapid reopening does not retain local editor history or scrolling.
- Close is hidden by default unless Close options enable it. Dismissible does not block an explicit close button or app assignment. Header/Footer stay outside the scrolling Body. Inherited Width, MaxHeight and Fullscreen do not size the bottom sheet.

## API

```go
// Drawer is a native bottom sheet. Content mounts once per opening; durable
// data belongs in application signals. The handle is presentation-only.
func Drawer[P DrawerProps](t Theme, open *ui.Signal[bool], props P, content func(Theme))
```

### DrawerOptions

```go
type DrawerOptions struct {
	ModalOptions
	// Extent is the panel height in DIP; unset uses half the available height.
	Extent Optional[float32]
	// Handle shows a decorative bar, without a resize or drag action.
	Handle Optional[bool]
	Inset  bool
}
```

### Related types

```go
type DrawerProps interface {
	DrawerOptions | func() DrawerOptions
}
```

Types documented in other references: `ModalOptions` → [modal.md](modal.md), `Optional` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Advanced interaction, charts, and layout

#### Drawer

`Drawer(theme, open, options, content)` binds a native bottom sheet to an opening signal. `Extent` is its height in DIP; unset uses half the available window height. `Inset` leaves theme-scaled 16 DIP margins. The handle is decorative and has no drag, focus or keyboard action. DrawerState, SnapPoints, OnSnap and drag thresholds are removed; applications needing snap points or gesture physics own that custom interaction.

Content builds once per opening. Keep durable drafts in application signals; closing unmounts local content, and reopening during native exit can create a fresh editor and scroll position. Header and Footer stay outside the scrolling Body. `Dismissible: nui.Set(false)` blocks Escape/backdrop closing and calls OnClosePrevent. An explicit close button still works; it is hidden by default unless Close enables it. OnClose reports user dismissal once, while application assignments stay silent. Focus restoration and Full/Reduced/Off transitions reuse native Dialog behavior.

Slots cover Backdrop, Panel, Thumb (decorative handle container), Indicator (bar), Header, Label, Description, Body, Footer and Close. Width, MaxHeight and Fullscreen are inherited Modal fields that do not determine this sheet's size; use Extent and Inset.

#### State and part index (excerpt)

| Component | Persistent state or data | Parts |
| --- | --- | --- |
| Drawer | Opening signal | Backdrop, Panel, Thumb (decorative area), Indicator (bar), Header, Label, Description, Body, Footer, Close |

### Migrating to the run-once API

#### Drawer, Carousel and Marquee

- Replace DrawerState with an opening signal: `Drawer(theme, open, options, content)`. Use Extent in DIP for the sheet height (unset is half the available height). SnapPoints, OnSnap, drag thresholds and drag resizing/dismissal are removed. The handle is decorative. Native dialog lifetime, dismissal and focus restoration apply; Header/Footer remain outside the scrolling Body.
- Replace CarouselState.Index with `*ui.Signal[int]` passed to `Carousel(theme, index, items, options)`. Optional `CarouselOptions.Paused` borrows a signal at mount. Publish immutable keyed items; Build takes Theme and runs only when the current page mounts. Keep cross-page drafts in application signals. WatchDrag and release continuation are removed; arrows, keys, dots, orientation, RTL, Wrap and optional autoplay remain.
- Replace MarqueeState with an optional phase signal passed to `Marquee(theme, offset, options, content)` and optional `MarqueeOptions.Paused`. Content mounts once per copy, not once per frame. ContentKey remounts copies and resets phase. The phase accepts normalized assignments and receives snapshots on pause/configuration changes; native paint-time values carry travel between them.
- Share a container's disabling flag with Carousel/Marquee Disabled, or bind its inverse to Active, when automatic activity must stop too. Native ancestor Disabled only blocks input; independent animations/timers keep running. Full permits travel/autoplay; Reduced/Off stop both and reset Marquee to the start. No upstream patch is required.

### Overlays, menus, and navigation

#### Modal and Slideover › Slideover: open from an edge (excerpt)

Backdrop Background overrides affect its paint; Overlay false removes only the paint. Backdrop opacity also affects its children. Slideover has no dragging; Drawer also follows the reduced native sheet scope without snap points or drag dismissal.

### Compatibility and known limitations

#### Feature scope › Layout and navigation (excerpt)

| Area | Current behavior and limits |
| --- | --- |
| Drawer | Controlled bottom sheet with a configured DIP height and decorative handle. Native Dialog lifetime and focus return; Header/Footer stay outside the scrolling Body. No snap points or drag resizing/dismissal |

#### Native date and time boundaries › Native activity and ancestor disabling (excerpt)

Drawer uses a configured height and controlled opening with a decorative handle. Snap points and drag resizing/dismissal are removed. Carousel retains buttons, keys, dots and autoplay, with no dragging or release continuation. Native transitions and closing lifetimes need not reproduce legacy trajectories or retained local editors.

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
	Open              *ui.Signal[bool]
	Draft             *ui.Signal[string]
	Closed, Prevented *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	nui.Button(theme, "Open drawer", nui.ButtonOptions{}).OnClick(func() { app.Open.Set(true) })
	nui.Drawer(theme, app.Open, func() nui.DrawerOptions {
		var slots nui.Slots
		return nui.DrawerOptions{ModalOptions: nui.ModalOptions{Title: "Quick actions", CloseButton: nui.Set(false), OnClose: func() { app.Closed.Set(app.Closed.Peek() + 1) }, OnClosePrevent: func() { app.Prevented.Set(app.Prevented.Peek() + 1) }, Decoration: nui.Decoration{Slots: slots}, Footer: func(t nui.Theme) {
			nui.Button(t, "Done", nui.ButtonOptions{}).OnClick(func() { app.Open.Set(false) })
		}}, Handle: nui.Set(true), Extent: nui.Set(float32(320))}
	}, func(t nui.Theme) {
		nui.Input(t, app.Draft, nui.InputOptions{Label: "Drawer draft"})
		ui.Text("A configured bottom sheet; the handle is decorative.")
		for i := range 8 {
			ui.Text(fmt.Sprintf("Review item %02d", i+1))
		}
	})
	ui.Textf("Closed: %d · Prevented: %d", app.Closed, app.Prevented)
}

func main() {
	app := &model{}
	app.Open = ui.NewSignal(false)
	app.Draft = ui.NewSignal("Review build")
	app.Closed, app.Prevented = ui.NewSignal(0), ui.NewSignal(0)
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
