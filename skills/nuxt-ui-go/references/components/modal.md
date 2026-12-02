<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Modal

Present an edit form, detail view, or confirmation in a centered modal dialog.

- Category: Overlays and navigation
- Functions: `Modal`, `ModalWithOptions`
- Types: `ModalOptions`
- Theme key: `nui.ComponentModal` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Store visibility in a persistent `bool` and call `ModalWithOptions` on every build—even when closed—so exit animations and focus restoration work. Use `Title` and `Description` for the header, the content callback for a scrollable body, and `Footer` for actions.

## Things to know

- `Overlay: false` hides the backdrop while keeping modal focus trapping; `Dismissible: false` blocks `Escape` and outside clicks and calls `OnClosePrevent`.
- `OnClose` fires only for built-in dismissal, not when custom `Footer` buttons update your state directly.
- Closing returns focus immediately and unmounts dialog content (no keep-mounted mode), so keep drafts in app state.

## API

```go
// Modal is a convenience wrapper; use ModalWithOptions for additional options.
func Modal(c *ui.Context, t Theme, open *bool, title string, content func(Theme)) ui.Element

func ModalWithOptions(c *ui.Context, t Theme, open *bool, o ModalOptions, content func(Theme)) ui.Element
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
	Overlay                        Optional[bool] // Defaults to true; false hides the backdrop, not the modal focus scope.
	Fullscreen                     bool
	Header, Footer                 func(*ui.Context, Theme)
	OnClose                        func()
	OnClosePrevent                 func()
	ReturnFocus                    *ui.Handle
	Decoration
}
```

Types documented in other references: `ButtonOptions` → [button.md](button.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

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

#### Part index (excerpt)

| Component | Parts |
| --- | --- |
| Modal / Slideover | Backdrop, Panel, Header, Label, Description, Close, Body, Footer |

### Options and defaults

#### Common options by component › Overlays and notifications (excerpt)

| Component | Common options and behavior |
| --- | --- |
| Modal / Slideover | CloseButton, Close, and CloseIcon configure the close button; `Transition: nui.Set(false)` skips the animation; OnClosePrevent reports blocked closes |

### Compatibility and known limitations

#### Accessibility and motion (excerpt)

Programmatic focus reveals the target and its focus ring with the minimum scrolling that fits the viewport. Apps can preserve the current scroll offset with `ui.Element.Focus(ui.FocusOptions{PreventScroll: true})` or persistent `ui.Handle.FocusWith(ui.FocusOptions{PreventScroll: true})`. Ordinary `Handle.Focus` and component ReturnFocus options, including Modal and Sidebar, still reveal their target by default.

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
	Value             string
	Closed, Prevented int
	trigger           ui.Handle
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	nui.Button(c.Key("open"), t, "Open dialog", nui.ButtonOptions{}).Bind(&s.trigger).OnClick(func() { s.Open = true })
	title, description := "Edit project", "Edit and save the project name."

	nui.ModalWithOptions(c.Key("modal"), t, &s.Open, nui.ModalOptions{Title: title, Description: description, ReturnFocus: &s.trigger, OnClose: func() { s.Closed++ }, OnClosePrevent: func() { s.Prevented++ }, Footer: func(c *ui.Context, t nui.Theme) {
		nui.Button(c.Key("save"), t, "Save", nui.ButtonOptions{}).OnClick(func() { s.Open = false })
	}}, func(t nui.Theme) {
		nui.Input(c.Key("name"), t, &s.Value, nui.InputOptions{Label: "Project name"})
		ui.Text(c.Key("explanation"), "The body scrolls while the header and footer stay visible.")
	})
	ui.Text(c, fmt.Sprintf("Close notifications: %d · Prevented: %d", s.Closed, s.Prevented))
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
		mygo.NewWindow(mygo.WindowOptions{Title: "Modal · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
