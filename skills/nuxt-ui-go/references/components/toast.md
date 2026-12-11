<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Toast

Show brief non-blocking notifications in a corner of the window.

- Category: Overlays and navigation
- Functions: `Toast`, `ToastViewport`, `CloseToast`
- Types: `ToastOptions`, `ToastViewportOptions`
- Theme key: `nui.ComponentToast` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Install `ToastViewport(theme, options)` once in the window view. Capture `ui.Current()` while mounting, then call `Toast(c, theme, options)` from handlers or `c.Post`. Pass its returned ID to `CloseToast`.

## Things to know

- Default is 5 seconds; zero uses the default and negative persists.
- The native queue shows the newest three; hidden older entries keep timing and can reappear as newer ones close. Hovering the viewport or focusing native action/close buttons pauses queue timers.
- One action and the native close control are supported. There is no countdown, custom limit, avatar/icon, multiple actions or orientation. Common Slots live on the viewport and follow the current theme.
- Same-ID replacement may rebuild content and need not retain button focus. Hiding the window does not promise to pause expiry: OnClose may run while hidden, so it must not depend on the window becoming visible again. A headless regression checks expiry once; real desktop scheduling and screen readers still need target-platform verification.
- Native notifications can cover modal controls. Choose a suitable position or explicitly close old notices before starting a new modal action.

## API

```go
// Toast posts from an action on c's window thread. Zero Timeout uses five
// seconds; a negative duration persists until closed. Capture c while mounting.
// Reposting an ID replaces its content and timer without the old OnClose.
func Toast(c *ui.Context, t Theme, o ToastOptions) string

// ToastViewport installs the window's native toast presentation. Call it once
// in the window view, before posting notifications, not in a transient branch.
// The native toast buttons preserve expiry pausing while they have focus.
func ToastViewport[P ToastViewportProps](t Theme, props P)

// CloseToast closes one native notification, or all of them for an empty ID.
func CloseToast(c *ui.Context, id string)
```

### ToastOptions

```go
// ToastOptions is one native notification. Appearance belongs to its window's
// ToastViewport; the queue, replacement, expiry and pause behavior belong to MyGo.
type ToastOptions struct {
	ID, Title, Description, Action string
	Color                          Color
	Timeout                        time.Duration
	OnAction, OnClose              func()
}
```

### ToastViewportOptions

```go
// ToastViewportOptions configures all native notifications in this window.
// The native queue displays its newest three; there is no separate nui limit.
type ToastViewportOptions struct {
	Position ToastPosition
	Width    Optional[float32]
	Decoration
}
```

### Related types

```go
type ToastViewportProps interface {
	ToastViewportOptions | func() ToastViewportOptions
}
```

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

Types documented in other references: `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Overlays, menus, and navigation

#### Toast

Install `ToastViewport` once in the window view, before posting notifications. Capture the window context while mounting; Toast and CloseToast are action services.

```go
c := ui.Current()
t := nui.App(nui.AppConfig{})
nui.ToastViewport(t, nui.ToastViewportOptions{})
nui.Button(t, "Save", nui.ButtonOptions{}).OnClick(func() {
    nui.Toast(c, t, nui.ToastOptions{
        ID: "saved", Title: "Saved", Description: "Your changes were saved.",
        Color: nui.Success, Action: "Undo",
        OnAction: func() { /* restore application state */ },
    })
})
```

Post from handlers, or from `c.Post` / `Window.Update` for background results. Do not post from a component body, binding or paint. Install the viewport at window scope, rather than in a transient branch.

| Option | Behavior |
| --- | --- |
| ID | Generated when empty. The same ID replaces content and restarts timing without calling the old OnClose. Replacement can rebuild the content and need not retain focus |
| Title / Description / Color | Notification text and semantic color; omitted Color uses the configured Toast default |
| Timeout | Zero uses 5 seconds; a negative duration persists until closed |
| Action / OnAction | One action. Native dismissal calls OnClose first, then OnAction once |
| OnClose / CloseToast | Close button, timeout, Escape, action and CloseToast close once; `CloseToast(c, "")` also closes hidden queued entries |

The native queue displays the newest three, with the newest nearest the selected screen edge. Hidden older entries keep timing and may reappear as newer ones close. Hovering the viewport or focusing a native action/close button pauses the queue's timers. Background-window behavior follows the native runtime and requires verification on the target desktop. Native notifications can appear above dialogs; choose a position that leaves controls accessible, or close a previous notice before a new modal action.

ToastViewport defaults to bottom-right and 384 DIP wide; it supports all six physical corner/center positions. RTL does not swap them. Width is constrained by available window width. Position, width, theme and common Slots update existing notifications without replacing their controls. Root styles the viewport; Panel, Body, Label, Description, Actions and Close style every notification. Use the viewport theme for common appearance; a post does not snapshot that theme.

Full uses a basic fade/scale transition; Reduced fades without spatial motion; Off starts no component animation and still expires notifications. Departing content is inert, and already departing native visuals may finish naturally. Toasts use native status announcements and accessible buttons; real screen readers remain unverified.

Hiding the window is not a timeout pause: native expiry can call OnClose while it is hidden. Keep the callback valid until the owning window closes; do not rely on it waiting for the next visible frame. The headless hidden-window regression checks that expiry closes once; desktop scheduling remains platform-dependent.

Removed: countdown/progress and ToastProgressOptions, custom Limit, multiple Actions/ToastActionOptions, Avatar/Icon, Orientation, per-toast Close/CloseOptions/CloseIcon and decoration. Use a regular application panel for richer content. The library keeps no parallel metadata registry, queue or timer.

#### Part index (excerpt)

| Component | Parts |
| --- | --- |
| Toast | ToastViewport Slots: Root, Panel, Body, Label, Description, Actions, Close |

### Options and defaults

#### Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| Popover / Toast | Dismissible=true / native close control, 5-second timeout |

#### Common options by component › Overlays and notifications (excerpt)

| Component | Common options and behavior |
| --- | --- |
| Toast | One native action closes before OnAction; the native close button is always available. Common styling belongs to ToastViewport Slots |

### Advanced interaction, charts, and layout

#### Examples (excerpt)

Each window owns its models; changing pages preserves drafts and selections while closing transient overlays and canceling page-owned work. A single window-owned Toast viewport follows the Toast example's controls and returns to defaults on other pages.

### Themes and basic components

#### App and theme › Create the config once, give it to App (excerpt)

`App` sets the window's native theme from the configuration and the desktop's preferences, so MyGo's own widgets and `s.Palette` take the same colors. You still create windows with `mygo.NewWindow`, and notifications need a separate `ToastViewport`.

### Migrating to the run-once API

#### Components › Toast

Install `ToastViewport(theme, optionsOrGetter)` once per window; it has no Context argument or returned handle. `Toast(c, theme, options)` and `CloseToast(c, id)` remain action services using the Context captured while mounting. ID/title/description/color/timeout, one Action/OnAction and OnClose remain. Native same-ID replacement may rebuild content.

Removed: Progress/ProgressOptions and ToastProgressOptions, Limit, Actions/ToastActionOptions, Avatar/Icon, Orientation, Close/CloseOptions/CloseIcon and per-toast UI/Style/Decoration. Put common Slots on ToastViewport. Native queuing, newest-three display, pause, expiry and callbacks are used directly; there is no countdown or replacement queue. Put richer interactive content in application UI.

### Internationalization

#### What gets translated › Text your app translates (excerpt)

Text you pass, such as `Label`, `Description`, `Placeholder`, `ErrorMessage`, `EmptyText`, `ChooseLabel`, and `CloseLabel`, is shown as is. So are your validation and server errors, Toast titles, menu items, table data, and Timeline dates. An `UploadFile.Error` your app rewrites is treated as your text too.

## Complete example

A runnable program. App state lives in signals in the model `app`, made outside the view, and the view runs once.

```go
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
	Used, Closed, Published *ui.Signal[int]
	Last                    *ui.Signal[string]
}

func (app *model) view(theme nui.Theme) {
	c := ui.Current()
	nui.ToastViewport(theme, nui.ToastViewportOptions{Position: nui.ToastBottomRight, Width: nui.Set(float32(384))})
	publish := func() {
		ui.Untrack(func() bool {
			app.Last.Set(nui.Toast(c, theme, nui.ToastOptions{
				ID: func() string {
					return "example-notification"
				}(),
				Title: "Saved successfully", Description: "Changes have been saved.",
				Action: func() string {
					return "Undo"
				}(),
				Timeout: func() time.Duration {
					return 4 * time.Second
				}(),
				OnAction: func() { app.Used.Set(app.Used.Peek() + 1) }, OnClose: func() { app.Closed.Set(app.Closed.Peek() + 1) },
			}))
			app.Published.Set(app.Published.Peek() + 1)
			return true
		})
	}
	nui.Button(theme, "Show notification", nui.ButtonOptions{}).OnClick(publish)
	nui.Button(theme, "Close latest notification", func() nui.ButtonOptions {
		return nui.ButtonOptions{Variant: nui.Outline, Disabled: app.Last.Get() == ""}
	}).OnClick(func() { nui.CloseToast(c, app.Last.Peek()) })
	nui.Button(theme, "Clear notifications", nui.ButtonOptions{Variant: nui.Ghost}).OnClick(func() { nui.CloseToast(c, "") })
	ui.Text(func() string {
		return fmt.Sprintf("Published: %d · Actions: %d · Closed: %d", app.Published.Get(), app.Used.Get(), app.Closed.Get())
	})
}

func main() {
	app := &model{}
	app.Used = ui.NewSignal(0)
	app.Closed = ui.NewSignal(0)
	app.Published = ui.NewSignal(0)
	app.Last = ui.NewSignal("")
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Toast · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
