<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Slideover

Slide a detail or editing panel in from a window edge.

- Category: Overlays and navigation
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `Slideover`
- Types: `SlideoverOptions`
- Theme key: `nui.ComponentSlideover` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Control visibility with a persistent `bool` and keep calling `Slideover` while closing so exit animations and focus return complete. `Side` picks the edge, `Extent` sizes its axis, and `Inset` adds a 16 DIP margin and rounded corners.

## Things to know

- Inherited `Width`, `MaxHeight`, and `Fullscreen` from `ModalOptions` do not apply; use `Side`, `Extent`, and `Inset` instead.
- Left/right panels default to 448 DIP (clamped to window space); top/bottom panels fit content when `Extent` is unset.
- The window becomes interactive and focus returns as soon as closing starts. Keep-mounted and non-modal modes are not supported.

## API

```go
// Slideover is modal while open. As it closes it leaves inert: its modal
// scope goes, so that the window behind takes input at once and focus
// returns then, while the panel slides (or, under reduced motion, fades)
// out and the backdrop fades. Call it every frame, including while open is
// false.
func Slideover(c *ui.Context, t Theme, open *bool, o SlideoverOptions, content func(Theme)) ui.Element
```

### SlideoverOptions

```go
type SlideoverOptions struct {
	ModalOptions
	Side   Side
	Extent Optional[float32]
	Inset  bool
}
```

### Related types

```go
type Side uint8

const (
	SideRight Side = iota
	SideLeft
	SideTop
	SideBottom
)
```

Types documented in other references: `ModalOptions` → [modal.md](modal.md), `Optional` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Overlays, menus, and navigation

#### Modal and Slideover

##### Open an edit dialog

Modal appears in the center and Slideover slides in from an edge. Both are modal: the window behind cannot be used while they are open.

```go
// state stores EditOpen, Draft, and EditTrigger (a ui.Handle) per window.
edit := nui.Button(c, t, "Edit", nui.ButtonOptions{}).
    Bind(&state.EditTrigger).
    OnClick(func() { state.EditOpen = true })
nui.Tooltip(c, t, edit, "Edit the current profile", nui.TooltipOptions{})

// Call this on every build, including when EditOpen is false.
nui.ModalWithOptions(c.Key("edit"), t, &state.EditOpen, nui.ModalOptions{
    Title: "Edit profile",
    Description: "Changes apply only after you save.",
    ReturnFocus: &state.EditTrigger,
    Footer: func(c *ui.Context, inner nui.Theme) {
        nui.Button(c, inner, "Done", nui.ButtonOptions{}).
            OnClick(func() { state.EditOpen = false })
    },
}, func(inner nui.Theme) {
    nui.Input(c, inner, &state.Draft, nui.InputOptions{Label: "Name"})
})
```

Save the data in the app's Done action. For a simple dialog, `Modal(c, t, &open, title, body)` is enough.

##### Closing and focus

| ModalOptions | Behavior |
| --- | --- |
| Dismissible | Optional[bool], default true. False blocks closing by overlay click and Escape |
| CloseButton / CloseLabel | Show or hide the close button, and name it |
| Close / CloseIcon | The close button's ButtonOptions (MD, Neutral, Ghost) and icon (X) |
| OnClose | Called once when the user closes the dialog, not when the app sets open to false |
| OnClosePrevent | Called once when Dismissible=false blocks Escape or an outside click |
| ReturnFocus | The Handle that receives focus after closing |

Dismissible does not affect the close button: to stop the user from closing the dialog, set both Dismissible and CloseButton to `nui.Set(false)`. When a menu item opens a dialog, point ReturnFocus at the menu's trigger, because the item unmounts with the menu.

Tab is trapped in the dialog, and an inner Select or Popover handles Escape first. The first focusable control receives focus, usually the close button; to focus a field instead, focus its Handle in the action that opens the dialog.

##### Content, size, and appearance

| Option | Behavior |
| --- | --- |
| Title / Description | The dialog's name and description, shown in the default header |
| Header / Footer | `func(*ui.Context, Theme)`. Header replaces the title area (the close button stays); Footer builds the right-aligned action area |
| Width / MaxHeight | Optional[float32]. Width defaults to 512 DIP; the panel stays 32 DIP narrower and 64 DIP shorter than the window |
| Overlay | Default true; false hides only the overlay color, and focus is still trapped |
| Fullscreen | Fills the window without corners or border. Modal only |
| Transition | Optional[bool], default true; false skips the animation |

The body scrolls while the header and footer stay in place. Regions without content are not created. Header, body, and footer keep their identities, so removing the header or toggling Fullscreen keeps focus and selection in a body editor. Closing unmounts the content, so keep drafts in your model.

The panel fades in from 95% scale over 200 ms with its overlay (only a fade under reduced motion, nothing at Off). Closing fades panel and overlay out together; unlike Nuxt UI, the panel does not scale out, because MyGo's dialog holds the panel inside its overlay. As the dialog closes, the window behind takes input and focus returns at once.

##### Slideover: open from an edge

Slideover reuses Modal's title, body, footer, and close options; Width, MaxHeight, and Fullscreen do not apply. Side and Extent set its position and size:

| Side | Extent and its default |
| --- | --- |
| SideRight (default) / SideLeft | Width, 448 DIP |
| SideTop / SideBottom | Height; fits the content when unset |

Extent is limited to the window. Side is a physical edge and is not swapped in RTL, and there is no small-screen full-width rule. `Inset: true` adds a 16 DIP margin and rounded corners. Slideover always creates a padded body, even with nil content.

The panel slides over 200 ms; under reduced motion it fades in place, and at Off or with `Transition: nui.Set(false)` it changes at once. As it closes, the window behind takes input and focus returns at once, while the leaving panel keeps its scroll position and local state until it is gone. Drawer and the narrow-window Sidebar leave the same way.

A Backdrop Background override fades in and out too. To hide only the overlay, use `Overlay: nui.Set(false)` or a transparent background, not Backdrop opacity, which also affects the panel. Slideover cannot be resized by dragging; for a draggable bottom sheet, use [Drawer](drawer.md).

#### Part index (excerpt)

| Component | Parts |
| --- | --- |
| Modal / Slideover | Backdrop, Panel, Header, Label, Description, Close, Body, Footer |

### Options and defaults

#### Common options by component › Overlays and notifications (excerpt)

| Component | Common options and behavior |
| --- | --- |
| Modal / Slideover | CloseButton, Close, and CloseIcon configure the close button; `Transition: nui.Set(false)` skips the animation; OnClosePrevent reports blocked closes |

### Advanced interaction, charts, and layout

#### Drawer › Control the open state and height (excerpt)

Drawer is a modal bottom sheet with a drag handle. Your app keeps a DrawerState and controls `Open` and the snap position `Snap`. The title, body, and footer scroll together, so the actions stay reachable at the lowest height. For other edges, use Slideover.

#### Drawer › Dragging and closing (excerpt)

At Full, snap changes ease over 200 ms while a drag follows the pointer; under reduced motion and at Off they are immediate. Opening and closing animate like Slideover. Call Drawer on every build, including when closed. There is no dragging from other edges, spring physics, or touch gestures linked to scrolling.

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
	Open              bool
	Draft             string
	Closed, Prevented int
	trigger           ui.Handle
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	nui.Button(c.Key("open"), t, "Open panel", nui.ButtonOptions{}).Bind(&s.trigger).OnClick(func() { s.Open = true })
	var extent nui.Optional[float32]

	styles := nui.Styles{}

	var body func(nui.Theme)

	body = func(t nui.Theme) {
		nui.Input(c.Key("draft"), t, &s.Draft, nui.InputOptions{Label: "Panel draft"})
		ui.Text(c, "The footer stays visible while the body scrolls.")
	}

	nui.Slideover(c.Key("panel"), t, &s.Open, nui.SlideoverOptions{ModalOptions: nui.ModalOptions{Title: "Project details", ReturnFocus: &s.trigger, Decoration: nui.Decoration{UI: styles}, OnClose: func() { s.Closed++ }, OnClosePrevent: func() { s.Prevented++ }, Footer: func(c *ui.Context, t nui.Theme) {
		nui.Button(c.Key("close"), t, "Done", nui.ButtonOptions{}).OnClick(func() { s.Open = false })
	}}, Side: nui.SideRight, Extent: extent}, body)
	ui.Text(c, fmt.Sprintf("Panel notifications: closed=%d prevented=%d", s.Closed, s.Prevented))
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
		mygo.NewWindow(mygo.WindowOptions{Title: "Slideover · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
