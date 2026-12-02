<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Tooltip

Show a short text and shortcut hint on hover or keyboard focus.

- Category: Overlays and navigation
- Functions: `Tooltip`
- Types: `TooltipOptions`
- Theme key: `nui.ComponentTooltip` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Pass an anchor element from the current build to `Tooltip`, along with text and optional `Kbds`. Bind `Open` for programmatic control, and set `DelayDuration` (an `Optional[time.Duration]`; `0` shows immediately).

## Things to know

- Hover delay defaults to 600ms with a 400ms warm-switch window (vs Nuxt UI's 700ms / 300ms).
- Tooltips cannot be hovered or focused and close on pointer leave; use `Popover` for interactive or rich content.

## API

```go
func Tooltip(c *ui.Context, t Theme, anchor ui.Element, text string, o TooltipOptions) ui.Element
```

### TooltipOptions

```go
type TooltipOptions struct {
	Disabled      bool
	MaxWidth      Optional[float32]
	Placement     Optional[Placement]
	Offset        Optional[float32]
	Open          *bool
	Kbds          []string
	DelayDuration Optional[time.Duration]
	Decoration
}
```

### Related types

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

Types documented in other references: `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Overlays, menus, and navigation

#### Tooltip

`Tooltip(c, t, anchor, text, options)` shows a short, non-interactive hint on hover and keyboard focus, and appends its text and Kbds to the anchor's description. Kbds only display shortcuts.

| Behavior | Default |
| --- | --- |
| Position | Below the anchor, centered, 8 DIP away; set with Placement and Offset |
| MaxWidth | 320 DIP; longer text is truncated to one line |
| Hover delay | 600 ms (MyGo's default; Nuxt UI uses 700 ms), with a 400 ms window in which the next tooltip appears at once |
| Keyboard focus | Shows at once |

`DelayDuration` is an `Optional[time.Duration]`; `nui.Set(time.Duration(0))` shows the tooltip immediately. It hides when the pointer leaves, the anchor is clicked, the user presses outside, or Escape is pressed, and when it is Disabled, the anchor is invalid or disabled, or there is no text or Kbds. Open can bind the state; when the app sets it to false, the tooltip does not reopen just because the pointer is still on the anchor.

The tooltip takes no pointer input or focus and has no arrow or arbitrary content. For multiline or clickable content, use Popover. Kbds are always shown; leave room for them in MaxWidth, since only the text is truncated.

#### Part index (excerpt)

| Component | Parts |
| --- | --- |
| Tooltip | Panel, Label, Trailing (the shortcut keys) |

### Options and defaults

#### Common options by component › Overlays and notifications (excerpt)

| Component | Common options and behavior |
| --- | --- |
| Tooltip | Placement and Offset set the position; Open binds the state; DelayDuration sets the hover delay |

### Advanced interaction, charts, and layout

#### NavigationMenu and Sidebar › What navigation and layout each handle (excerpt)

The defaults are Primary and Soft (pill); LinkVariant gives the link style. Highlight adds an active indicator line. An active descendant emphasizes its ancestors. In compact mode, tooltips and side popovers are on by default; turn them off with `Tooltip: nui.Set(false)` or `Popover: nui.Set(false)`, and move the popovers with PopupPlacement.

### Inputs, selection, and fields

#### Slider (excerpt)

Disabling the slider or a parent cancels a drag without OnCommit. With `Tooltip: true`, hovering or focusing the thumb shows the value. `UI[Indicator].Background` sets the filled track and thumb border and `UI[Thumb].Background` the thumb fill; other Indicator and Thumb fields have no effect, and Style receives only Root. For vertical sliders and their accessibility limits, see [Sliders, tabs, and accordions](slider.md).

### Compatibility and known limitations

#### Accessibility and motion (excerpt)

Native Button and Toggle hold their pressed feedback during Space and activate once on release, ignoring repeated key downs. Unclaimed Enter activates on key down. Disabled or loading controls do not activate, including when that state begins during a hold. List-selection shortcuts retain their own behavior, and nui Tooltip remains suppressed on disabled anchors.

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
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type example struct{ open bool }

func (s *example) view(c *ui.Context, t nui.Theme) {
	var delay nui.Optional[time.Duration]

	var keys []string

	keys = []string{"Ctrl", "K"}

	styles := nui.Styles{}

	options := nui.TooltipOptions{Open: &s.open, DelayDuration: delay, MaxWidth: nui.Set(float32(240)), Kbds: keys, Decoration: nui.Decoration{UI: styles}}
	nui.Button(c.Key("toggle"), t, "Toggle tooltip", nui.ButtonOptions{Disabled: options.Open == nil || options.Disabled, Variant: nui.Outline}).OnClick(func() {
		if options.Open != nil {
			*options.Open = !*options.Open
		}
	})
	anchor := nui.Button(c.Key("trigger"), t, "Hover or focus", nui.ButtonOptions{Variant: nui.Outline}).Description("Workspace action")
	nui.Tooltip(c.Key("tooltip"), t, anchor, "Search this workspace", options)
	if options.Open != nil {
		ui.Text(c, fmt.Sprintf("Tooltip open: %t", *options.Open))
	} else {
		ui.Text(c, "Uncontrolled tooltip")
	}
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
		mygo.NewWindow(mygo.WindowOptions{Title: "Tooltip · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
