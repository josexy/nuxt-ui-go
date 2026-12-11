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

## Things to know

- A native disabled anchor alone does not close an existing popup. Bind the same application flag to the anchor and PopoverOptions.Disabled.
- The mounted anchor is fixed. Placement, Offset and MatchAnchor are chosen for each opening. Replace an anchor through close/reopen or a keyed remount; ordinary width, height and styling updates stay in place.
- Native MatchAnchor makes the panel match the anchor width. MaxHeight defaults to 320 DIP; compose ScrollArea for overflowing content. Native placement flips or shifts near window edges.
- Closing may unmount local content immediately. Exiting visuals are inert; reopening creates one interactive panel. Full uses a native fade/scale, Reduced omits movement and Off starts no transition. An exit already underway may finish naturally after motion is disabled.
- Hover mode owns the anchor’s native OnHover handler; use one hover behavior per anchor and a close delay to cross the gap. Click mode leaves custom hover handlers intact.
- No modal mode, arrow, portal or virtual anchor is provided.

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

The anchor must remain mounted for the Popover's lifetime. Open is a non-nil signal, and content runs once per opening. Popover returns no panel element; style its Panel slot and build the content with the app's captured theme. When called from inside a FormField or FieldGroup, capture the outer theme for independent popup controls.

**Bind the same disabled/loading flag to both anchor and PopoverOptions.Disabled.** True closes and prevents opening even with `Dismissible: Set(false)`. The native popup does not detect a disabled anchor on its own. Application writes are not user notifications.

Popover is non-modal. Native outside presses dismiss it and continue to their target; Escape outside IME composition dismisses it. Tab follows native order after the anchor. Native dismissal returns focus to a still-valid previous target when appropriate; an outside action can focus its own target. Dismissible false refuses native closing while keeping the mounted content; explicit app close still works.

| Option | Default and update behavior |
| --- | --- |
| Placement | BottomStart; 12 positions. Chosen on each opening |
| Offset | 8 DIP scaled by density. Chosen on each opening |
| MatchAnchor | False; true matches the anchor width. Chosen on each opening |
| Width | Fits content; explicit DIP width updates in place unless MatchAnchor controls it |
| MaxHeight | 320 DIP, updates in place; compose ScrollArea for overflowing content |
| Mode | PopoverClick, or PopoverHover with cancellable OpenDelay/CloseDelay |
| Disabled / Dismissible | Reactive; disabled takes priority over refusal to close |
| Slots | Panel styles the surface, inherited typography and spacing |

The same anchor moving/resizing, panel width/height changes and theme/style changes retain the open editor's draft, selection and focus. Different anchor identity uses close/reopen or a keyed remount. Changes to native Placement, Offset or MatchAnchor take effect at the next opening; they do not silently replace the focused editor. Local state can start fresh after closing; preserve durable drafts in app signals.

Native positioning flips or shifts at the window edge; top/bottom start and end follow writing direction. The panel has 16 DIP padding; override `Slots[Panel]` for custom spacing. Use ScrollArea for content beyond the native available height. Hover mode owns the anchor's native OnHover slot; use one hover behavior per anchor and a close delay to cross the gap. Click mode leaves custom hover handlers intact.

Full uses a basic native fade/scale transition, Reduced only fades and Off starts no transition. Departing visuals are inert and absent from accessibility. An exit already underway when motion turns Off may finish naturally; it cannot hold a live editor or intercept input. Reopening creates at most one interactive panel. Exact old timings and interrupted trajectories are not retained. See native boundaries.

### Options and defaults

#### Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| Popover / Toast | Dismissible=true / native close control, 5-second timeout |

#### Common options by component › Overlays and notifications (excerpt)

| Component | Common options and behavior |
| --- | --- |
| Popover | Mode PopoverClick (default) or PopoverHover; OpenDelay and CloseDelay apply only in hover mode. In hover mode the pointer can cross the gap to the panel |

### Advanced interaction, charts, and layout

#### NavigationMenu and Sidebar › What navigation and layout each handle (excerpt)

The defaults are Primary and Soft (pill); LinkVariant gives the link style. Highlight adds an active indicator line. An active descendant emphasizes its ancestors. In compact mode, tooltips and side popovers are on by default; turn them off with `Tooltip: nui.Set(false)` or `Popover: nui.Set(false)`, and move the popovers with PopupPlacement.

Horizontal children reuse DropdownMenu, including native focus restoration and disabled behavior. Compact panels reuse Popover; their placement is sampled per opening. Tooltip timing and placement are native. A successfully activated leaf, including the current destination, emits one OnNavigate after its cancellable OnSelect. App assignments and presentation changes are silent. There is no shared mega-menu viewport, route matching or sliding indicator.

### Migrating to the run-once API

#### Components › Popover

Use `Popover(theme, anchor, openSignal, optionsOrGetter, func() { ... })`. There is no Context argument or returned transient panel. Style Panel through Slots; capture the outer app theme for controls independent of a FormField/FieldGroup. Content is made once per opening and may unmount at close; retain durable data in signals.

Share the anchor's disabled/loading state explicitly with the new `PopoverOptions.Disabled`, which closes and blocks opening even when dismissal is refused. Disabling the anchor alone does not close the native layer. Native positioning (Placement, Offset, MatchAnchor) is chosen per opening. Applying it to an existing popup or replacing its anchor uses close/reopen or keyed remount; local focus/selection/scroll need not survive. Same-anchor movement and ordinary bound presentation still preserve the editor. MatchAnchor now matches width, instead of setting a minimum.

Use the native transition's settled state instead of old exit trajectories/deadlines or retained local content. Motion Off starts no new transition; already departing visuals may finish naturally and remain inert. Hover mode uses the anchor's native OnHover slot and cancellable delays; add a close delay for crossing the gap. See Popover and native boundaries.

#### Components › Modal, Slideover and Tooltip (excerpt)

Tooltip now calls `Tooltip(theme, anchor, text, props)` and returns nothing. Remove Open, Placement, Offset and DelayDuration from TooltipOptions. Native TooltipBase owns timing, placement and dismissal. Keep Disabled, MaxWidth, Kbds and Slots; a disabled anchor can still show native help unless TooltipOptions.Disabled suppresses it. Use Popover when you need application-controlled opening or placement. See [overlay guidance](tooltip.md).

### Overlays, menus, and navigation

#### Tooltip (excerpt)

Open, Placement, Offset and DelayDuration are removed. There is no tooltip opening scheduler or programmatic open state. A disabled anchor may still show a native explanation; set TooltipOptions.Disabled when that help should be hidden. A tooltip takes no pointer or keyboard input and unmounts with its anchor. For controlled opening, placement or interactive content, use Popover.

### Compatibility and known limitations

#### Popover native boundaries

The native popup does not automatically close when its anchor becomes disabled. Bind the same application disabled/loading flag to the anchor and `PopoverOptions.Disabled`; this closes and prevents opening even with Dismissible false. `TestNativePopoverDisabledAnchorLimitation` guards the upstream behavior so these notes, the input/migration guides and bilingual Popover reference are revisited if it changes.

The mounted anchor and native positioning are fixed for an opening. Placement, Offset and MatchAnchor changes apply on the next opening, or an explicit keyed remount. Same-anchor movement/resizing and bound panel width, max-height, theme and style keep the editor mounted. Anchor replacement is a close/reopen or remount boundary, preserving app-owned signals while local selection, focus and scrolling may start fresh. MatchAnchor uses native equal-width behavior.

#### Native tooltip control (excerpt)

Tooltip uses native hover/keyboard timing, placement and suppression. It has no Open, Placement, Offset or DelayDuration controls. Disabled anchors can show explanatory native help; TooltipOptions.Disabled explicitly suppresses it. Text, maximum width, shortcut labels and styling remain supported. A regression checks disabled-anchor behavior and names these docs if native behavior changes. Use Popover for controlled opening/placement or interactive content.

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
