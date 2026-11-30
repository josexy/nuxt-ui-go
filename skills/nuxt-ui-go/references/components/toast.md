<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Toast

Show brief non-blocking notifications in a corner of the window.

- Category: Overlays and navigation
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `Toast`, `ToastViewport`, `CloseToast`
- Types: `ToastOptions`, `ToastViewportOptions`, `ToastActionOptions`, `ToastProgressOptions`
- Theme key: `nui.ComponentToast` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Render `ToastViewport` once per window and call `nui.Toast` from actions or UI callbacks. Pass the returned ID to `CloseToast` to dismiss it, or publish with the same ID to update in place and reset the timer.

## Things to know

- Default duration is 5 seconds: `Timeout == 0` uses 5s, while a **negative** value stays open (unlike Nuxt UI where `duration=0` persists).
- MyGo shows up to 3 toasts at once; older queued items keep timing and may appear as slots free up.
- Each toast snapshots its theme and options when published; give `ToastActionOptions` stable `ID`s to keep button focus across updates.

## API

```go
// Toast adds or replaces a notification in this window's native queue. Call from an action.
func Toast(c *ui.Context, t Theme, o ToastOptions) string

func ToastViewport(c *ui.Context, t Theme, o ToastViewportOptions) ui.Element

// CloseToast closes the ID, or all notifications for an empty ID.
func CloseToast(c *ui.Context, id string)
```

### ToastOptions

```go
type ToastOptions struct {
	ID, Title, Description, Action string
	Color                          Color
	Icon                           *ui.SVG
	Avatar                         *AvatarOptions
	Timeout                        time.Duration
	OnAction, OnClose              func()
	UI                             Styles
	Orientation                    Optional[Orientation]
	Close, Progress                Optional[bool]
	CloseOptions                   *ButtonOptions
	CloseIcon                      *ui.SVG
	ProgressOptions                *ToastProgressOptions
	Actions                        []ToastActionOptions
}
```

### ToastViewportOptions

```go
type ToastViewportOptions struct {
	Position ToastPosition
	Width    Optional[float32]
	Limit    int
	Decoration
}
```

### ToastActionOptions

```go
type ToastActionOptions struct {
	ID       string
	Label    string
	OnAction func()
	Close    Optional[bool]
	ButtonOptions
}
```

### ToastProgressOptions

```go
type ToastProgressOptions struct {
	Color Color
	UI    Styles
}
```

### Related types

```go
type ToastPosition uint8

const (
	ToastBottomRight ToastPosition = iota
	ToastBottomLeft
	ToastBottomCenter
	ToastTopRight
	ToastTopLeft
	ToastTopCenter
)
```

Types documented in other references: `AvatarOptions` → [avatar.md](avatar.md), `ButtonOptions` → [button.md](button.md), `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Orientation` → [theme.md](theme.md), `ProgressOptions` → [progress.md](progress.md), `Styles` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Overlays, menus, and navigation

#### Shared conventions › Styles and callbacks (excerpt)

Most components return a `ui.Element`; Toast returns the notification ID. Styles follow the usual [override order](theme.md). Each component's parts are listed in the part index. Use click and selection callbacks for business actions, never Style.

#### Toast

##### Add a notification area and post notifications

Build one ToastViewport per window and call Toast from user actions:

```go
t := nui.App(c, config)
// Put this before other overlays so modal overlays can cover notifications.
nui.ToastViewport(c, t, nui.ToastViewportOptions{})
nui.Button(c, t, "Save", nui.ButtonOptions{}).OnClick(func() {
    previous := state.Value
    state.Value = state.Draft
    nui.Toast(c, t, nui.ToastOptions{
        ID: "saved",
        Title: "Saved",
        Color: nui.Success,
        Action: "Undo",
        OnAction: func() { state.Value = previous },
    })
})
```

**Never call Toast unconditionally in the view**, or every rebuild posts a notification. For background results, write them to the model through `Window.Update`, then post from a UI action or controlled event.

##### IDs, duration, and actions

| Option | Behavior |
| --- | --- |
| ID | Generated when empty. Posting an existing ID replaces that toast entirely (unset fields return to defaults) and restarts its timer, without calling the old OnClose |
| Timeout | 5 seconds; negative makes the toast persistent |
| Action / OnAction | One action that closes the toast |
| Actions | Several ToastActionOptions (XS Solid buttons in the toast's color). Each closes the toast unless it sets `Close: nui.Set(false)`. Give them stable IDs if they change |
| Close / CloseOptions / CloseIcon | `Close: nui.Set(false)` hides the close button; the others configure it |
| Avatar / Icon | Avatar takes precedence. No status icon is added automatically |
| Progress / ProgressOptions | The countdown bar; `Progress: nui.Set(false)` hides it |
| OnClose / CloseToast | The close button, the timeout, and `CloseToast` call OnClose; `CloseToast(c, "")` closes all |

Actions sit below the body; `Orientation: nui.Set(nui.Horizontal)` places them beside it. `UI[Actions]` styles the action container; style each button through its ButtonOptions.UI. The queue keeps the callbacks and each action's ButtonOptions.Style, so they must capture only model data and services, never Elements, parts, or Contexts.

Each toast keeps a copy of the theme and options from when it was posted. To update a visible toast, post it again with the same ID.

##### Position, pausing, and limits

ToastViewport defaults to the bottom right and 384 DIP wide; it also supports bottom left and center, and the three top positions. Positions are physical and are not swapped in RTL. The newest toast is nearest the screen edge.

`Limit` accepts 1–3 (default 3): at most 3 toasts show, and older ones keep counting down in the queue and can reappear when newer ones close. Nuxt UI instead defaults to 5 and discards the oldest.

The timer pauses while the pointer is over the notifications, or while focus is in a toast and the window has focus. It keeps running while the window is in the background. A window out of sight draws no frames, so a toast that expires meanwhile closes, and runs OnClose, when the window shows again. Under reduced motion and at Off the countdown bar moves in 250 ms steps. Toasts fade and slide in over 200 ms (fade only under reduced motion, nothing at Off).

Toasts use RoleStatus, and their buttons are keyboard accessible; real screen reader announcements are unverified. There is no duplicate pulse, collapsed stacking, swipe to dismiss, or arbitrary content slot.

#### Part index (excerpt)

| Component | Parts |
| --- | --- |
| Toast | Root (viewport only), Panel, Body, Leading, Label, Description, Actions, Close. ProgressOptions.UI uses Progress's parts |

### Options and defaults

#### Unset, zero, and default values (excerpt)

For example, `Close: nui.Set(false)` hides the Toast close button, and `SiblingCount: nui.Set(0)` shows no sibling pages, whereas `Siblings: 0` means the default of 2.

#### Unset, zero, and default values › Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| Popover / Toast | Dismissible=true / Close and Progress true |

#### Common options by component › Overlays and notifications (excerpt)

| Component | Common options and behavior |
| --- | --- |
| Toast | Close and Progress toggle the close button and countdown bar. An action with `Close: nui.Set(false)` keeps the toast open |

### Themes and basic components

#### App and theme › Create the config once, use it in the view (excerpt)

`App` sets the window's native theme from the config and the system preferences, so call it before any `Window` or `Themed` call in the same build. You still create windows with `mygo.NewWindow`, and notifications need a separate `ToastViewport`.

### Internationalization

#### What gets translated › Text your app translates (excerpt)

Text you pass, such as `Label`, `Description`, `Placeholder`, `ErrorMessage`, `EmptyText`, `ChooseLabel`, and `CloseLabel`, is shown as is. So are your validation and server errors, Toast titles, menu items, table data, and Timeline dates. An `UploadFile.Error` your app rewrites is treated as your text too.

## Complete example

A runnable program. App state lives in `example`, outside the view, and the view only builds UI.

```go
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type example struct {
	Used, Closed, Published int
	Last                    string
	Reversed                bool
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	nui.ToastViewport(c.Key("viewport"), t, nui.ToastViewportOptions{Position: nui.ToastBottomRight, Width: nui.Set(float32(384)), Limit: int(3)})
	publish := func() {
		var progressUI nui.Styles

		progress := &nui.ToastProgressOptions{UI: progressUI}
		var actions []nui.ToastActionOptions

		actions = []nui.ToastActionOptions{{ID: "keep", Label: "Keep", ButtonOptions: nui.ButtonOptions{AccessibleLabel: "Keep notification"}, Close: nui.Set(false), OnAction: func() { s.Used++ }}, {ID: "done", Label: "Done", ButtonOptions: nui.ButtonOptions{AccessibleLabel: "Done notification"}, OnAction: func() { s.Used++ }}}

		horizontal := false
		if s.Reversed {
			horizontal = !horizontal
			if len(actions) == 2 {
				actions[0], actions[1] = actions[1], actions[0]
			}
		}
		orientation := nui.Vertical
		if horizontal {
			orientation = nui.Horizontal
		}
		id := ""

		id = "example-notification"

		timeout := 4 * time.Second

		s.Last = nui.Toast(c, t, nui.ToastOptions{ID: id, Title: "Saved successfully", Description: "Changes have been saved.", Icon: lucide.Info(), CloseIcon: lucide.X(), Progress: nui.Set(true), ProgressOptions: progress, Orientation: nui.Set(orientation), Actions: actions, Timeout: timeout, OnClose: func() { s.Closed++ }})
		s.Published++
	}
	nui.Button(c.Key("notify"), t, "Show notification", nui.ButtonOptions{}).OnClick(publish)
	nui.Button(c.Key("update"), t, "Update focused notification", nui.ButtonOptions{Variant: nui.Outline}).KeepFocus().OnClick(func() { s.Reversed = !s.Reversed; publish() })
	nui.Button(c.Key("close"), t, "Close latest notification", nui.ButtonOptions{Variant: nui.Outline, Disabled: s.Last == ""}).OnClick(func() { nui.CloseToast(c, s.Last) })
	nui.Button(c.Key("clear"), t, "Clear notifications", nui.ButtonOptions{Variant: nui.Ghost}).OnClick(func() { nui.CloseToast(c, "") })
	ui.Text(c, fmt.Sprintf("Published: %d · Actions: %d · Closed: %d", s.Published, s.Used, s.Closed))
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
		mygo.NewWindow(mygo.WindowOptions{Title: "Toast · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
