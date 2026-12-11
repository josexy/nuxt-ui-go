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
- Inherited Width, MaxHeight and Fullscreen do not apply; use Side, Extent and Inset.
- Closing is a content lifetime boundary; reopening may create fresh local state. There is no drag resizing or dismissal.

## API

```go
// Slideover is a native modal panel aligned to a window edge. Side, extent,
// inset and ordinary presentation bind without replacing the open content.
func Slideover[P SlideoverProps](t Theme, open *ui.Signal[bool], props P, content func(Theme))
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

Types documented in other references: `ModalOptions` → [modal.md](modal.md), `Optional` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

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

ModalWithOptions is folded into Modal. Options may be a value or getter. The content and Header/Footer builders receive a Theme and run once per opening or region mount. Dialog content starts a fresh field/group scope while retaining the supplied theme, including native widgets.

| Option | Behavior |
| --- | --- |
| Dismissible | Default true; false refuses native Escape/backdrop dismissal while keeping the live content |
| CloseButton | Default true; independent of Dismissible |
| Close / CloseIcon / CloseLabel | Close button configuration; default MD/Neutral/Ghost, X and localized title-based name |
| OnClose | Once for accepted native dismissal or the component close button; not app writes |
| OnClosePrevent | Once for a refused native dismissal attempt |
| ReturnFocus | Optional `*ui.Element`; native restoration otherwise. Keep the target mounted |

To remove user closing actions, set both Dismissible and CloseButton false. A footer Save action can still close by writing the app signal. When opening from a temporary menu item, point ReturnFocus to a durable mounted trigger. Native dismissal restores its saved target, then a configured valid target is focused after teardown. Reopening cancels an obsolete return request.

Tab stays within the native dialog. Nested popups/dialogs handle their own Escape first; IME composition receives its editing keys before overlay dismissal. To focus a new field initially, call its Focus method while constructing the content.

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

Full uses native fade/scale for Modal. Reduced removes spatial movement; Off starts no component transition. Departing visuals are inert and expose no accessible content. They settle independently of live content lifetime. Exact timings, trajectories and intermediate click-through ordering are not compatibility guarantees.

##### Slideover: open from an edge

Slideover uses the same native dialog scope and close/content options. Width, MaxHeight and Fullscreen are inherited fields that do not apply; use Side, Extent and Inset:

| Side | Extent |
| --- | --- |
| SideRight (default) / SideLeft | Width, 448 DIP by default |
| SideTop / SideBottom | Height; fits content when unset |

Side is a physical edge and is not swapped in RTL. Extent is constrained by the window. Inset adds a 16-density-scaled-DIP margin and rounded corners. An empty body keeps its padding. Full and Reduced use native fading at the final placement; Off/Transition=false starts no component transition. Reopening may create fresh local state.

Backdrop Background overrides affect its paint; Overlay false removes only the paint. Backdrop opacity also affects its children. Slideover has no dragging; [Drawer](drawer.md) also follows the reduced native sheet scope without snap points or drag dismissal.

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

### Migrating to the run-once API

#### Content callbacks (excerpt)

Content callbacks run once each time their region is mounted. Card, Container and ScrollArea use `func()`; Modal, Slideover, Form and FormField use `func(Theme)`. Consult the component signature for other builders. Use `ui.Show`, `ui.For` and bindings inside them for what changes, and `ui.OnCleanup` for work to cancel when the content goes. Use the supplied Theme for scoped controls, or capture the app Theme for a callback without an argument.

#### Components › Modal, Slideover and Tooltip

ModalWithOptions is removed; call `Modal(theme, openSignal, props, func(inner Theme) { ... })`. Slideover uses the same signal/callback shape. Header/Footer take `func(Theme)` without Context. ReturnFocus is `*ui.Element`, usually a local variable filled by Ref. Both overlays return no transient panel. Use Slots to style them and keep app drafts in signals; reopening may create fresh local content.

Tooltip now calls `Tooltip(theme, anchor, text, props)` and returns nothing. Remove Open, Placement, Offset and DelayDuration from TooltipOptions. Native TooltipBase owns timing, placement and dismissal. Keep Disabled, MaxWidth, Kbds and Slots; a disabled anchor can still show native help unless TooltipOptions.Disabled suppresses it. Use Popover when you need application-controlled opening or placement. See [overlay guidance](tooltip.md).

#### Tree hierarchy and application-owned loading › Navigation and header/footer layouts (excerpt)

HeaderLayout/FooterLayout builders now take `func(Theme)` and run once per mounted region. Use signals inside their bindings so title, styles and optional sibling regions preserve action editors. FooterColumns accepts snapshots/signals/getters and Options values/getters; columns and links retain their IDs. Replace UI/Style with Slots throughout. The header demo composes Slideover directly; Sidebar retains its separate layout example. See [advanced layouts](header.md).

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
	Open              *ui.Signal[bool]
	Draft             *ui.Signal[string]
	Closed, Prevented *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	var trigger ui.Element
	nui.Button(theme, "Open panel", nui.ButtonOptions{}).Ref(&trigger).OnClick(func() { app.Open.Set(true) })
	nui.Slideover(theme, app.Open, func() nui.SlideoverOptions {
		return nui.SlideoverOptions{ModalOptions: nui.ModalOptions{Title: "Project details", ReturnFocus: &trigger, Decoration: nui.Decoration{}, OnClose: func() { app.Closed.Set(app.Closed.Peek() + 1) }, OnClosePrevent: func() { app.Prevented.Set(app.Prevented.Peek() + 1) }, Footer: func(inner nui.Theme) {
			nui.Button(inner, "Done", nui.ButtonOptions{}).OnClick(func() { app.Open.Set(false) })
		}}, Side: nui.SideRight}
	}, func(inner nui.Theme) {
		ui.Show(func() bool { return true }, func() {
			nui.Input(inner, app.Draft, nui.InputOptions{Label: "Panel draft"}).Style(s.Width(s.Fill))
			ui.Text("The footer stays visible while the body scrolls.")
		})
	})
	ui.Textf("Panel notifications: closed=%d prevented=%d", app.Closed, app.Prevented)
}

func main() {
	app := &model{}
	app.Open = ui.NewSignal(false)
	app.Draft = ui.NewSignal("")
	app.Closed, app.Prevented = ui.NewSignal(0), ui.NewSignal(0)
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
