<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Popover

Open a floating content panel anchored to a button or control.

- Category: Inputs and selection
- Functions: `Popover`
- Types: `PopoverOptions`
- Theme key: `nui.ComponentPopover` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Keep the open flag and durable draft in app-owned signals. Pass a mounted anchor and an Options value/getter to `Popover`; its `func()` content runs once per opening. The anchor click handler toggles open. Share the anchor’s disabled/loading flag with `PopoverOptions.Disabled` so it closes and cannot reopen while disabled.

By default, pressing outside the panel and anchor closes the popover and activates the target underneath. Set `SwallowOutside: true` to consume the press and keep an enclosing dialog open. Each opening reads this setting. `Dismissible` independently controls whether an outside press or Escape can close the panel.

## Things to know

- A native disabled anchor alone does not close an existing popup. Bind the same application flag to the anchor and PopoverOptions.Disabled.
- Mount Popover once with its anchor. Remount both to replace the anchor. Unmounting just the Popover leaves the anchor collapsed and preserves the app’s open signal. Placement, Offset, MatchAnchor and SwallowOutside apply on each opening. Width, height and styling update in place.
- Native MatchAnchor makes the panel match the anchor width. MaxHeight defaults to 320 DIP; compose ScrollArea for overflowing content. Native placement flips or shifts near window edges.
- Closing may unmount local content immediately. Exiting visuals are inert; reopening creates one interactive panel. Full uses a native fade/scale, Reduced omits movement and Off starts no transition. An exit already underway may finish naturally after motion is disabled.
- Both modes preserve the anchor’s OnHover handlers. A close delay lets the pointer cross the gap. Switching to click mode cancels pending hover timers.
- No modal mode, arrow, portal or virtual anchor is provided.
- Pass the inner theme from Form, FormField or FieldGroup. Disabling that container closes the popup silently.

## API

```go
// Popover shows native popup content beside a mounted anchor. Its content runs
// once per opening and may start fresh after close. Keep durable drafts in the
// app's signals. Toggle open in the anchor's click handler. Native positioning
// options take effect on the next opening; ordinary presentation binds in place.
func Popover[P PopoverProps](t Theme, anchor ui.Element, open *ui.Signal[bool], props P, content func())
```

### PopoverOptions

```go
type PopoverOptions struct {
	Label string
	// Native positioning is chosen on each opening. Width and MaxHeight bind in place.
	Placement                Placement
	Width, MaxHeight, Offset Optional[float32]
	MatchAnchor              bool
	Mode                     PopoverMode
	OpenDelay, CloseDelay    time.Duration
	Dismissible              Optional[bool]
	// SwallowOutside stops presses outside the panel and anchor from
	// reaching controls or dialogs underneath, even when Dismissible is
	// false. It defaults to false and is read on each opening.
	SwallowOutside bool
	// Bind the same application flag as the anchor, including loading when applicable.
	Disabled bool
	Decoration
}
```

### Related types

```go
type PopoverProps interface {
	PopoverOptions | func() PopoverOptions
}
```

```go
type Placement uint8

const (
	BottomStart Placement = iota
	BottomEnd
	TopStart
	TopEnd
	RightStart
	LeftStart
	BottomCenter
	TopCenter
	RightCenter
	RightEnd
	LeftCenter
	LeftEnd
)
```

```go
type PopoverMode uint8

const (
	PopoverClick PopoverMode = iota
	PopoverHover
)
```

Types documented in other references: `Decoration` → [theme.md](theme.md), `Mode` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Inputs, selection, and fields

#### Select and InputMenu › Choose an interaction (excerpt)

Select, InputMenu and SelectMenu share Popover settings through `Popup`. Set `Popup: nui.PopoverOptions{SwallowOutside: true}` to close the choices on an outside press without activating the control underneath. The same setting works on their multiple-selection variants.

#### Popover and ScrollArea

##### Popover: show content next to a control

Keep `app.Help` and `app.Disabled` as `*ui.Signal[bool]` in the app model:

```go
anchor := nui.Button(theme, "Help", func() nui.ButtonOptions {
    return nui.ButtonOptions{Variant: nui.Outline, Disabled: app.Disabled.Get()}
}).OnClick(func() { app.Help.Set(!app.Help.Peek()) })
nui.Popover(theme, anchor, app.Help, func() nui.PopoverOptions {
    return nui.PopoverOptions{
        Label: "Help panel", Width: nui.Set(float32(300)),
        Disabled: app.Disabled.Get(),
    }
}, func() {
    ui.Text("Explanation")
    nui.Button(theme, "Close", nui.ButtonOptions{}).
        OnClick(func() { app.Help.Set(false) })
})
```

Mount Popover once with its anchor and control visibility through the non-nil open signal. If you replace the anchor, remount both together. If the anchor outlives the Popover, it reports a collapsed state after unmount and the app keeps its signal value. Content runs once per opening. Popover returns no panel element. Use the Panel slot for styling and the app's captured theme for content. When called from inside a FormField or FieldGroup, capture the outer theme for independent popup controls.

Pass the enclosing Form, FormField or FieldGroup theme to inherit its disabled state. If the anchor has its own disabled or loading flag, bind it to `PopoverOptions.Disabled` too. Disabling the popup closes it even with `Dismissible: Set(false)`.

Popover is non-modal. By default, a press outside both the panel and its anchor closes the panel and reaches the pressed control. Set `SwallowOutside: true` to consume that press. For example, clicking the backdrop of a Modal then closes only the Popover. Pressing the anchor itself still runs its handler.

`Dismissible: nui.Set(false)` independently refuses outside and Escape dismissal, keeping the same content mounted. The outside press still reaches its target unless `SwallowOutside` is true. The application can always close the panel. Escape respects IME composition, and Tab follows native order after the anchor. Dismissal can restore the previous focus or let the outside control take focus.

| Option | Default and update behavior |
| --- | --- |
| Placement | BottomStart; 12 positions. Chosen on each opening |
| Offset | 8 DIP scaled by density. Chosen on each opening |
| MatchAnchor | False; true matches the anchor width. Chosen on each opening |
| SwallowOutside | False by default. Changes apply the next time the panel opens |
| Width | Fits content; explicit DIP width updates in place unless MatchAnchor controls it |
| MaxHeight | 320 DIP, updates in place; compose ScrollArea for overflowing content |
| Mode | PopoverClick, or PopoverHover with cancellable OpenDelay/CloseDelay |
| Disabled / Dismissible | Reactive; disabled takes priority over refusal to close |
| Slots | Panel styles the surface, inherited typography and spacing |

The same anchor moving/resizing, panel width/height changes and theme/style changes retain the open editor's draft, selection and focus. Different anchor identity uses close/reopen or a keyed remount. Changes to native Placement, Offset or MatchAnchor take effect at the next opening; they do not silently replace the focused editor. Local state can start fresh after closing; preserve durable drafts in app signals.

Native positioning flips or shifts at the window edge; top/bottom start and end follow writing direction. The panel has 16 DIP padding; override `Slots[Panel]` for custom spacing. Use ScrollArea for content beyond the native available height. Both modes preserve the anchor's own `OnHover` handlers. Hover mode responds to pointer entry and keyboard focus. A close delay lets the pointer cross the gap. Switching to click mode cancels pending hover timers.

Full uses a basic native fade/scale transition, Reduced only fades and Off starts no transition. Departing visuals are inert and absent from accessibility. An exit already underway when motion turns Off may finish naturally; it cannot hold a live editor or intercept input. Reopening creates at most one interactive panel. See native boundaries.

### Options and defaults

#### Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| Popover / Toast | Dismissible=true / native close control, 5-second timeout |

#### Common options by component › Overlays and notifications (excerpt)

| Component | Common options and behavior |
| --- | --- |
| Popover | PopoverClick by default. In PopoverHover, OpenDelay and CloseDelay let the pointer cross the gap. SwallowOutside defaults to false and applies on the next opening, independently of Dismissible |

### Advanced interaction, charts, and layout

#### NavigationMenu and Sidebar › What navigation and layout each handle (excerpt)

The defaults are Primary and Soft (pill); LinkVariant gives the link style. Highlight adds an active indicator line. An active descendant emphasizes its ancestors. In compact mode, tooltips and side popovers are on by default; turn them off with `Tooltip: nui.Set(false)` or `Popover: nui.Set(false)`, and move the popovers with PopupPlacement.

Horizontal children reuse DropdownMenu, including native focus restoration and disabled behavior. Compact panels reuse Popover and sample placement on opening. They use the same 4 DIP padding as DropdownMenu at default density. Override the `Panel` slot on NavigationMenu to adjust this inset without changing the distance from the trigger. Clicking into a compact panel or selecting a destination moves focus without an outline. Keyboard navigation shows the outline.

### Overlays, menus, and navigation

#### Tooltip (excerpt)

Use `row.TooltipFollowsPointer(s.Horizontal)` for a tip that moves with the pointer. Keep one Tooltip mounted per anchor and bind its text and Disabled option. A disabled anchor may still show a native explanation. Set TooltipOptions.Disabled to hide it. A tooltip takes no pointer or keyboard input and unmounts with its anchor. For controlled opening or interactive content, use Popover.

### Compatibility and known limitations

#### Accessibility and motion › Popover native boundaries

Pass the inner theme from Form, FormField or FieldGroup. Disabling the container closes its popups, even while searching in SelectMenu. Submitting a form also closes them when `LoadingAuto` is enabled. Disabling a native anchor alone can leave its popup open. Bind the same flag to `PopoverOptions.Disabled` or `MenuOptions.Disabled`.

`Placement`, `Offset`, `MatchAnchor` and `SwallowOutside` apply on opening. `MatchAnchor` matches the trigger width. Outside presses pass through by default, even if `Dismissible` is false. Enable `SwallowOutside` to keep them from reaching the underlying control or dialog. Moving or resizing the same anchor, changing panel size or restyling keeps the editor mounted. Replacing the anchor requires reopening or remounting. Application signals survive, but local focus, selection and scroll position can reset.

#### Accessibility and motion › Native tooltip control (excerpt)

MyGo owns tooltip placement and delay. For [pointer-relative help](tooltip.md), configure the anchor with `TooltipAtPointer` or `TooltipFollowsPointer`. Keyboard help stays relative to the anchor. Disabled anchors can show help. Set `TooltipOptions.Disabled` to suppress it. Keep one tooltip per anchor and bind the text, shortcut labels and visibility. Use Popover for interactive content.

## Complete example

A runnable program. App state lives in signals in the model `app`, made outside the view, and the view runs once.

```go
package main

import (
	"log"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
	Open, MotionOff *ui.Signal[bool]
	Draft           *ui.Signal[string]
}

func (app *model) view(theme nui.Theme) {
	popupTheme := theme.Derive(func(tk nui.Tokens) nui.Tokens {
		tk.Motion.Disabled = tk.Motion.Disabled || app.MotionOff.Get()
		return tk
	})
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(16)).Children(func() {
		nui.Switch(popupTheme, app.MotionOff, nui.SwitchOptions{Label: "Disable popup motion"})
		ui.Box().Style(s.Height(100), s.Width(s.Fill)).Children(func() {
			anchor := nui.Button(popupTheme, "Open details", nui.ButtonOptions{}).Style(s.Position(s.Absolute), s.Top(8), s.Left(func() float32 {
				return 0
			})).OnClick(func() { app.Open.Set(!app.Open.Peek()) })
			nui.Popover(popupTheme, anchor, app.Open, func() nui.PopoverOptions {
				return nui.PopoverOptions{Label: "Details panel", Mode: nui.PopoverClick, Placement: nui.BottomStart, OpenDelay: 150 * time.Millisecond, CloseDelay: 200 * time.Millisecond, Width: nui.Set(float32(240)), Decoration: nui.Decoration{}}
			}, func() {
				ui.Text("Additional information")
				nui.Input(popupTheme, app.Draft, nui.InputOptions{Label: "Popover draft"}).Style(s.Width(s.Fill))
				nui.Button(popupTheme, "Close", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { app.Open.Set(false) })
			})
		})
		ui.Textf("Saved draft: %s", app.Draft)
		ui.Textf("Open: %t", app.Open)
	})
}

func main() {
	app := &model{}
	app.Open = ui.NewSignal(false)
	app.MotionOff = ui.NewSignal(false)
	app.Draft = ui.NewSignal("Editable content")
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Popover · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
