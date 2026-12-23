<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Modal

Present an edit form, detail view, or confirmation in a centered modal dialog.

- Category: Overlays and navigation
- Functions: `Modal`
- Types: `ModalOptions`
- Theme key: `nui.ComponentModal` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

`Modal(theme, open, props, content)` takes an opening signal. Content is built once per opening and may unmount at close; keep durable drafts in app signals. ReturnFocus may reference a mounted element in the same component.

## Things to know

- The dialog traps focus and blocks background interaction. During composition, the input method handles editing keys first.
- Set `Dismissible` to false to block `Escape` and backdrop dismissal. `CloseButton` controls the close button independently.
- After `Escape`, the trigger or `ReturnFocus` target shows a focus ring. Clicking Close leaves it off.
- Reopening cancels the previous focus return. Remounted content can lose local selection and scroll position.
- `Full` fades and scales, `Reduced` omits scaling and `Off` skips transitions. Exiting content ignores input and leaves the accessibility tree.

## API

```go
// Modal builds content once per opening. Keep durable data in application
// signals; closing may unmount local content before native exit visuals settle.
func Modal[P ModalProps](t Theme, open *ui.Signal[bool], props P, content func(Theme))
```

### ModalOptions

```go
type ModalOptions struct {
	Title, Description, CloseLabel string
	Width, MaxHeight               Optional[float32]
	Dismissible, CloseButton       Optional[bool]
	Transition                     Optional[bool]
	Close                          *ButtonOptions
	CloseIcon                      *ui.SVG
	// Overlay hides only the backdrop paint; the native modal scope remains.
	Overlay    Optional[bool]
	Fullscreen bool
	// Header and Footer build their content once while that region is mounted.
	Header, Footer          func(Theme)
	OnClose, OnClosePrevent func()
	// ReturnFocus points to a mounted element. Nil uses native restoration.
	ReturnFocus *ui.Element
	Decoration
}
```

### Related types

```go
type ModalProps interface {
	ModalOptions | func() ModalOptions
}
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

#### Part index (excerpt)

| Component | Parts |
| --- | --- |
| Modal / Slideover | Backdrop, Panel, Header, Label, Description, Close, Body, Footer |

### Options and defaults

#### Unset, zero, and default values (excerpt)

For example, `CloseButton: nui.Set(false)` hides the Modal close button, and `SiblingCount: nui.Set(0)` shows no sibling pages, whereas `Siblings: 0` means the default of 2.

#### Common options by component › Overlays and notifications (excerpt)

| Component | Common options and behavior |
| --- | --- |
| Modal / Slideover | CloseButton, Close, and CloseIcon configure the close button; `Transition: nui.Set(false)` skips the animation; OnClosePrevent reports blocked closes |

### Advanced interaction, charts, and layout

#### CommandPalette › Application-owned remote results (excerpt)

Root styles the dialog panel; Editor, BackSlot and Panel style the editor, return button and result region. List, Label, Item, Body, ItemLeadingSlot, ItemLabelSlot, ItemLabelPrefixSlot, ItemLabelSuffixSlot, Description, ItemTrailingSlot, Indicator and EmptySlot style the command list. Per-action Slots override corresponding row parts. Modal.Slots configures the other dialog parts. Use SearchInputOptions for input adornments; there is no separate list loading view.

#### Drawer (excerpt)

Slots cover Backdrop, ContainerSlot, Panel, Thumb (handle hit area), Indicator (bar), Header, Label, Description, Body, Footer and Close. The Width, MaxHeight and Fullscreen fields inherited from Modal do not determine this sheet's size.

### Inputs, selection, and fields

#### Popover and ScrollArea › Popover: show content next to a control (excerpt)

Popover is non-modal. By default, a press outside both the panel and its anchor closes the panel and reaches the pressed control. Set `SwallowOutside: true` to consume that press. For example, clicking the backdrop of a Modal then closes only the Popover. Pressing the anchor itself still runs its handler.

### Compatibility and known limitations

#### Accessibility and motion (excerpt)

`Element.Focus()` preserves the current ring state. Modal and Sidebar normally reveal the return target. Use FocusVisible and PreventScroll to control the ring and scrolling independently.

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
	Value             *ui.Signal[string]
	Closed, Prevented *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	var trigger ui.Element
	nui.Button(theme, "Open dialog", nui.ButtonOptions{}).Ref(&trigger).OnClick(func() { app.Open.Set(true) })
	nui.Modal(theme, app.Open, func() nui.ModalOptions {
		title, description := "Edit project", "Edit and save the project name."
		return nui.ModalOptions{Title: title, Description: description, ReturnFocus: &trigger, OnClose: func() { app.Closed.Set(app.Closed.Peek() + 1) }, OnClosePrevent: func() { app.Prevented.Set(app.Prevented.Peek() + 1) }, Footer: func(inner nui.Theme) {
			nui.Button(inner, "Save", nui.ButtonOptions{}).OnClick(func() { app.Open.Set(false) })
		}}
	}, func(inner nui.Theme) {
		nui.Input(inner, app.Value, nui.InputOptions{Label: "Project name"}).Style(s.Width(s.Fill))
		ui.Text("The body scrolls while the header and footer stay visible.")
		ui.Show(func() bool { return false }, func() {
			for i := range 18 {
				ui.Textf("Detail row %02d", i+1).Style(s.Height(32))
			}
		})
	})
	ui.Textf("Close notifications: %d · Prevented: %d", app.Closed, app.Prevented)
}

func main() {
	app := &model{}
	app.Open = ui.NewSignal(false)
	app.Value = ui.NewSignal("")
	app.Closed, app.Prevented = ui.NewSignal(0), ui.NewSignal(0)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Modal · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
