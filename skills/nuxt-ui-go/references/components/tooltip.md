<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Tooltip

Show a short text and shortcut hint on hover or keyboard focus.

- Category: Overlays and navigation
- Functions: `Tooltip`
- Types: `TooltipOptions`
- Theme key: `nui.ComponentTooltip` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

`Tooltip(theme, anchor, text, props)` registers native help on a mounted element. Text accepts a string, signal or getter; MaxWidth, Kbds and Slots configure appearance.

## Things to know

- MyGo controls opening, placement, warm switching and dismissal. Open, Placement, Offset and DelayDuration have been removed.
- Disabled buttons may still show explanations; set TooltipOptions.Disabled to suppress help.
- Tooltips take no pointer or keyboard input. Use Popover for app-controlled opening/placement or interactive content.
- Full uses basic native transitions, Reduced omits spatial movement, and Off starts no component animation. Legacy exact timing and trajectories are not promised.

## API

```go
// Tooltip supplies passive native hover/keyboard help. A disabled anchor can
// still show an explanation; set TooltipOptions.Disabled to suppress the tip.
func Tooltip[V ui.StringValue, P TooltipProps](t Theme, anchor ui.Element, text V, props P)
```

### TooltipOptions

```go
// TooltipOptions keeps native help presentation; opening, placement and delay
// belong to MyGo. Use Popover for application-controlled interactive content.
type TooltipOptions struct {
	Disabled bool
	MaxWidth Optional[float32]
	Kbds     []string
	Decoration
}
```

### Related types

```go
type TooltipProps interface {
	TooltipOptions | func() TooltipOptions
}
```

Types documented in other references: `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Overlays, menus, and navigation

#### Shared conventions › Styles and callbacks (excerpt)

Use Slots and the usual [override order](theme.md). Modal, Slideover and Tooltip return no transient panel. Apply their part styles through options. User notifications run for their documented actions; app state assignments remain silent.

#### Tooltip

`Tooltip(theme, anchor, text, props)` registers passive help on a mounted anchor using TooltipBase. Text accepts a string, getter, signal or memo. Native behavior determines hover/keyboard timing, placement, warm switching and suppression after a click or Escape. Currently native tips prefer above-center and flip when needed; keyboard focus shows them without the hover delay.

| Option | Supported behavior |
| --- | --- |
| Disabled | Explicitly suppress tooltip content and its tooltip description |
| MaxWidth | Default 320 DIP; text truncates to one line |
| Kbds | Displays formatted shortcut labels; does not install shortcuts |
| Slots | Panel, Label and Trailing appearance |

Open, Placement, Offset and DelayDuration are removed. There is no tooltip opening scheduler or programmatic open state. A disabled anchor may still show a native explanation; set TooltipOptions.Disabled when that help should be hidden. A tooltip takes no pointer or keyboard input and unmounts with its anchor. For controlled opening, placement or interactive content, use [Popover](popover.md).

Full uses basic native transitions, Reduced omits movement and Off starts no component animation. Native hover delay remains independent of animation preference. Exact legacy timer windows and trajectories are not promised.

#### Part index (excerpt)

| Component | Parts |
| --- | --- |
| Tooltip | Panel, Label, Trailing (the shortcut keys) |

### Options and defaults

#### Common options by component › Overlays and notifications (excerpt)

| Component | Common options and behavior |
| --- | --- |
| Tooltip | Native hover/focus timing and placement; only Disabled, MaxWidth, Kbds and Slots remain. Use Popover for controlled opening or positioning |

### Advanced interaction, charts, and layout

#### NavigationMenu and Sidebar › What navigation and layout each handle (excerpt)

The defaults are Primary and Soft (pill); LinkVariant gives the link style. Highlight adds an active indicator line. An active descendant emphasizes its ancestors. In compact mode, tooltips and side popovers are on by default; turn them off with `Tooltip: nui.Set(false)` or `Popover: nui.Set(false)`, and move the popovers with PopupPlacement.

Horizontal children reuse DropdownMenu, including native focus restoration and disabled behavior. Compact panels reuse Popover; their placement is sampled per opening. Tooltip timing and placement are native. A successfully activated leaf, including the current destination, emits one OnNavigate after its cancellable OnSelect. App assignments and presentation changes are silent. There is no shared mega-menu viewport, route matching or sliding indicator.

### Forms, dates, and data components

#### Numbers, tags, PINs, and ratings › RangeSlider (excerpt)

`ReadOnly` retains focus and blocks editing; `Disabled` also removes the endpoints from keyboard navigation. `OnChange(low, high)` runs once per effective user edit; `OnCommit(low, high)` runs after an effective key action or completed drag. Disabling the control or parent, enabling read-only, or moving focus outside the control cancels an active drag without committing. Options and theme changes update the mounted endpoints in place. `Tooltip` uses native timing and placement beside each thumb.

### Inputs, selection, and fields

#### Slider (excerpt)

Disabling the slider or a parent cancels a drag without OnCommit. With `Tooltip: true`, the native tooltip shows the value beside the slider on hover or keyboard focus, using native placement and timing. `Slots[Indicator]` styles the filled track and `Slots[Thumb]` styles the thumb. Set the thumb border explicitly to match a custom track color. `Slots[Root]` padding also adjusts the pointer track area. The same signal can drive several sliders; only the one edited notifies its callbacks. For vertical sliders and their accessibility limits, see [Sliders, tabs, and accordions](slider.md).

### Migrating to the run-once API

#### Components › Modal, Slideover and Tooltip

ModalWithOptions is removed; call `Modal(theme, openSignal, props, func(inner Theme) { ... })`. Slideover uses the same signal/callback shape. Header/Footer take `func(Theme)` without Context. ReturnFocus is `*ui.Element`, usually a local variable filled by Ref. Both overlays return no transient panel. Use Slots to style them and keep app drafts in signals; reopening may create fresh local content.

Tooltip now calls `Tooltip(theme, anchor, text, props)` and returns nothing. Remove Open, Placement, Offset and DelayDuration from TooltipOptions. Native TooltipBase owns timing, placement and dismissal. Keep Disabled, MaxWidth, Kbds and Slots; a disabled anchor can still show native help unless TooltipOptions.Disabled suppresses it. Use Popover when you need application-controlled opening or placement. See overlay guidance.

#### Drawer, Carousel and Marquee › Chart (excerpt)

Use Slots in place of UI/Style callbacks, `[]s.Color` for Colors, and `func(Theme)` for Center. Center runs once per mounted region and reads changing data through bindings. Native Plot retains the area and updates axis labels. Input subscriptions request Repaint; Draw reads snapshots and uses the native painter's animation frame API, with no signal writes or per-frame rebuilding. The native tooltip owns timing/placement under the previously approved Tooltip scope.

### Compatibility and known limitations

#### Accessibility and motion (excerpt)

Native Button and Toggle hold their pressed feedback during Space and activate once on release, ignoring repeated key downs. Unclaimed Enter activates on key down. Disabled or loading controls do not activate, including when that state begins during a hold. List-selection shortcuts retain their own behavior, and nui Tooltip remains suppressed on disabled anchors.

#### Native tooltip control (excerpt)

Tooltip uses native hover/keyboard timing, placement and suppression. It has no Open, Placement, Offset or DelayDuration controls. Disabled anchors can show explanatory native help; TooltipOptions.Disabled explicitly suppresses it. Text, maximum width, shortcut labels and styling remain supported. A regression checks disabled-anchor behavior and names these docs if native behavior changes. Use Popover for controlled opening/placement or interactive content.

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
}

func (app *model) view(theme nui.Theme) {
	anchor := nui.Button(theme, "Hover or focus", nui.ButtonOptions{Variant: nui.Outline})
	nui.Tooltip(theme, anchor, "Search this workspace", func() nui.TooltipOptions {
		var keys []string
		keys = []string{"Ctrl", "K"}
		return nui.TooltipOptions{MaxWidth: nui.Set(float32(240)), Kbds: keys, Decoration: nui.Decoration{}}
	})
	ui.Text("Hover or use Tab for native help. Press Escape to dismiss.")
}

func main() {
	app := &model{}
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Tooltip · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
