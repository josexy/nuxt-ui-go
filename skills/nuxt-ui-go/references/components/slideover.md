<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Slideover

Slide a detail or editing panel in from a window edge.

- Category: Overlays and navigation
- Functions: `Slideover`
- Types: `SlideoverOptions`
- Theme key: `nui.ComponentSlideover` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Slideover composes a native dialog at an edge and binds a `*ui.Signal[bool]`. Side is physical: left/right default to 448 DIP width; top/bottom fit content unless Extent is set. Inset adds margins and corners.

## Things to know

- Full and Reduced use native fading at the final placement; Off/Transition=false starts no component transition.
- Side, Extent and Inset set its placement and size.
- Closing is a content lifetime boundary; reopening may create fresh local state. There is no drag resizing or dismissal.

## API

```go
// Slideover is a native modal panel aligned to a window edge. Side, extent,
// inset and ordinary presentation bind without replacing the open content.
func Slideover[P SlideoverProps](t Theme, open *ui.Signal[bool], props P, content func(Theme))
```

### SlideoverOptions

```go
// SlideoverOptions are a Slideover's options.
type SlideoverOptions struct {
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
	Side        Side
	// Extent is the panel's width in DIP beside SideLeft and SideRight, 448
	// when unset, or its height beside SideTop and SideBottom, where unset
	// fits the content.
	Extent Optional[float32]
	Inset  bool
	Decoration
}
```

### Related types

```go
type SlideoverProps interface {
	SlideoverOptions | func() SlideoverOptions
}
```

```go
type Side uint8

const (
	SideRight Side = iota
	SideLeft
	SideTop
	SideBottom
)
```

Types documented in other references: `ButtonOptions` → [button.md](button.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Overlays, menus, and navigation

#### Shared conventions › Styles and callbacks (excerpt)

Use Slots and the usual [override order](theme.md). Modal, Slideover and Tooltip return no transient panel. Apply their part styles through options. User notifications run for their documented actions; app state assignments remain silent.

#### Modal and Slideover

##### Open an edit dialog

Modal centers a native dialog; Slideover aligns one to an edge. Both block background interaction and keep keyboard focus inside while open. With app-owned Open/Draft signals:

```go
var trigger ui.Element
nui.Button(theme, "Edit", nui.ButtonOptions{}).Ref(&trigger).
    OnClick(func() { app.Open.Set(true) })
nui.Modal(theme, app.Open, nui.ModalOptions{
    Title: "Edit project", ReturnFocus: &trigger,
}, func(inner nui.Theme) {
    nui.Input(inner, app.Draft, nui.InputOptions{Label: "Project name"})
})
```

The content and Header/Footer builders receive a Theme and run once per opening or region mount. Dialog content starts a fresh field/group scope while retaining the supplied theme, including native widgets.

| Option | Behavior |
| --- | --- |
| Dismissible | Default true; false refuses native Escape/backdrop dismissal while keeping the live content |
| CloseButton | Default true; independent of Dismissible |
| Close / CloseIcon / CloseLabel | Close button configuration; default MD/Neutral/Ghost, X and localized title-based name |
| OnClose | Once for accepted native dismissal or the component close button; not app writes |
| OnClosePrevent | Once for a refused native dismissal attempt |
| ReturnFocus | Optional `*ui.Element`; native restoration otherwise. Keep the target mounted |

Set both `Dismissible` and `CloseButton` to false to block user dismissal. A Save action can still close the dialog by writing the open signal. Refusing dismissal keeps the editor focused.

Focus normally returns to the opener. For a temporary menu item, set `ReturnFocus` to a control that stays mounted. Escape shows the return target’s ring even after a mouse opening. Clicking Close leaves it off. Reopening or unmounting cancels a pending return.

Tab stays inside the dialog. The IME and nested popups handle Escape first. To focus a field on opening, call its `Focus` method while building the content.

##### Content, size, and appearance

| Option | Behavior |
| --- | --- |
| Title / Description | Native accessible name/description and default header text |
| Header / Footer | `func(Theme)` builders; Header replaces title text, Footer builds actions |
| Width / MaxHeight | Modal width defaults to 512 DIP, clamped within window margins; optional height cap |
| Overlay | Default true; false removes backdrop paint while keeping the modal barrier |
| Fullscreen | Modal fills the window without its normal corners/border |
| Transition | Default true; false starts no component enter/exit transition |

Body content scrolls within the available panel, keeping header/footer fixed. Options and theme updates preserve a mounted editor, including selection while resizing or removing a header. Header/Footer callback bodies are construction hooks; change their presence or key the intended subregion to replace content. Keep durable drafts in application signals.

##### Slideover: open from an edge

Slideover uses the same native dialog scope and close/content options. Side, Extent and Inset set its placement and size:

| Side | Extent |
| --- | --- |
| SideRight (default) / SideLeft | Width, 448 DIP by default |
| SideTop / SideBottom | Height; fits content when unset |

Side is a physical edge and is not swapped in RTL. Extent is constrained by the window. Inset adds a 16-density-scaled-DIP margin and rounded corners. An empty body keeps its padding. Full and Reduced use native fading at the final placement; Off/Transition=false starts no component transition. Reopening may create fresh local state.

Backdrop Background overrides affect its paint. Overlay false removes only the paint. Backdrop opacity also affects its children. Slideover has no dragging. For a bottom sheet with a resize handle and pull-down dismissal, use [Drawer](drawer.md).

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

#### Splitter, HeaderLayout, FooterLayout, and FooterColumns › HeaderLayout and FooterLayout (excerpt)

HeaderLayout accepts Options or a getter with Title, Description, Leading and Actions. Builders take `func(Theme)` and run once while their region is mounted; use bindings inside for changing content. Adding a leading region or changing title/styles preserves the Actions controls and drafts. A non-empty title is a level-1 heading. It has no home link, sticky positioning, breakpoint menu, or routing; compose a menu button in Actions with Slideover or Sidebar.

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
	Open  *ui.Signal[bool]
	Draft *ui.Signal[string]
}

func (app *model) view(theme nui.Theme) {
	var trigger ui.Element
	nui.Button(theme, "Open panel", nui.ButtonOptions{}).Ref(&trigger).OnClick(func() { app.Open.Set(true) })
	nui.Slideover(theme, app.Open, func() nui.SlideoverOptions {
		return nui.SlideoverOptions{Title: "Project details", ReturnFocus: &trigger, Decoration: nui.Decoration{}, Footer: func(inner nui.Theme) {
			nui.Button(inner, "Done", nui.ButtonOptions{}).OnClick(func() { app.Open.Set(false) })
		}, Side: nui.SideRight}
	}, func(inner nui.Theme) {
		ui.Show(func() bool { return true }, func() {
			nui.Input(inner, app.Draft, nui.InputOptions{Label: "Panel draft"}).Style(s.Width(s.Fill))
			ui.Text("The footer stays visible while the body scrolls.")
		})
	})
}

func main() {
	app := &model{}
	app.Open = ui.NewSignal(false)
	app.Draft = ui.NewSignal("")
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Slideover · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
