<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Popover

Open a floating content panel anchored to a button or control.

- Category: Inputs and selection
- Functions: `Popover`
- Types: `PopoverOptions`
- Theme key: `nui.ComponentPopover` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Create an anchor control and pass it with a persistent `*bool` open state to `Popover`.

## Things to know

- Unset `Width` fits content; `MaxHeight` defaults to 320 DIP without automatic scrolling (wrap content in `ScrollArea` if needed).
- Window edge collision uses a 4 DIP margin, and panel height is clipped to available space on the open side.
- `modal`, `arrow`, `portal`, and virtual anchors are not supported. Clicking an outside button keeps focus on that button.
- Motion Off removes a departing copy on the next frame, including its accessible content. The hidden copy accepts no input and cancelling it does not stop other components or scroll animations.

## API

```go
// Popover is non-modal: outside presses dismiss it and continue to their target.
// The anchor and panel are build values; open is caller-owned window state.
func Popover(c *ui.Context, t Theme, anchor ui.Element, open *bool, opts PopoverOptions, content func(Theme)) ui.Element
```

### PopoverOptions

```go
type PopoverOptions struct {
	Label                    string
	Placement                Placement
	Width, MaxHeight, Offset Optional[float32]
	MatchAnchor              bool
	Mode                     PopoverMode
	OpenDelay, CloseDelay    time.Duration
	Dismissible              Optional[bool]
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

```go
anchor := nui.Button(c, theme, "Help", nui.ButtonOptions{Variant: nui.Outline}).
    OnClick(func() { app.Help = !app.Help })
nui.Popover(c, theme, anchor, &app.Help, nui.PopoverOptions{
    Label: "Help panel",
    Width: nui.Set(float32(300)),
    Placement: nui.BottomStart,
}, func(inner nui.Theme) {
    ui.Text(c, "Explanation").TextColor(inner.Muted)
    nui.Button(c, inner, "Close", nui.ButtonOptions{}).
        OnClick(func() { app.Help = false })
})
```

The anchor must be an element from the current build, and `open` a non-nil pointer you keep. The popover closes if the anchor is invalid or disabled. It returns this build's panel, or a zero Element when closed. Build the content with the Theme passed to the callback.

Popover is non-modal: an outside click closes it and still reaches its target, Escape closes it and returns focus, and Tab is not trapped.

| Option | Default behavior |
| --- | --- |
| Placement | BottomStart; start, center, or end on each side (12 positions) |
| Width / MatchAnchor | Follows the content; set a width or match the anchor |
| MaxHeight | 320 DIP. Limits the height but does not add scrolling |
| Offset | 8 DIP from the anchor |
| Mode | PopoverClick, or PopoverHover with OpenDelay and CloseDelay |
| Decoration | Style the panel through the Panel part |

For top and bottom placements, start and end follow the text direction; side placements are physical. The panel stays inside the window and never covers its anchor, so content taller than the available room is cut off. The panel has 16 DIP of padding; set `UI[Panel]` padding to 0 for edge-to-edge content. Changing the anchor or panel size keeps the content's identity, drafts, selection, and keyboard focus. Closing returns focus to the current anchor under the existing dismissal policy; an outside click keeps focus on its target.

As in Nuxt UI, it fades in from 95% scale over 100 ms, scaling from the side nearest the anchor, and closes with the reverse through a copy that takes no input, so focus returns and clicks reach what is underneath at once. Under reduced motion it only fades; at Off it appears and disappears at once. Switching motion Off during exit removes that popup's departing copy on the next frame, including accessible content, without cancelling unrelated motion. Restoring motion and reopening creates one interactive panel.

### Options and defaults

#### Unset, zero, and default values › Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| Popover / Toast | Dismissible=true / Close and Progress true |

#### Common options by component › Overlays and notifications (excerpt)

| Component | Common options and behavior |
| --- | --- |
| Popover | Mode PopoverClick (default) or PopoverHover; OpenDelay and CloseDelay apply only in hover mode. In hover mode the pointer can cross the gap to the panel |

### Advanced interaction, charts, and layout

#### NavigationMenu and Sidebar › What navigation and layout each handle (excerpt)

The defaults are Primary and Soft (pill); LinkVariant gives the link style. Highlight adds an active indicator line. An active descendant emphasizes its ancestors. In compact mode, tooltips and side popovers are on by default; turn them off with `Tooltip: nui.Set(false)` or `Popover: nui.Set(false)`, and move the popovers with PopupPlacement.

### Overlays, menus, and navigation

#### Modal and Slideover › Closing and focus (excerpt)

Tab is trapped in the dialog, and an inner Select or Popover handles Escape first. The first focusable control receives focus, usually the close button; to focus a field instead, focus its Handle in the action that opens the dialog.

#### Tooltip (excerpt)

The tooltip takes no pointer input or focus and has no arrow or arbitrary content. For multiline or clickable content, use Popover. Kbds are always shown; leave room for them in MaxWidth, since only the text is truncated.

## Complete example

A runnable program. App state lives in `example`, outside the view, and the view only builds UI.

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type example struct {
	Open, MotionOff bool
	Draft           string
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	t.Motion.Disabled = t.Motion.Disabled || s.MotionOff
	t.Motion.Reduce = t.Motion.Reduce || false
	parts := nui.Styles{}

	options := nui.PopoverOptions{Width: nui.Set(float32(240)), Decoration: nui.Decoration{UI: parts}}
	ui.Column(c.Key("popover-stage")).Fill().Center().Children(func() {
		nui.Switch(c.Key("motion"), t, &s.MotionOff, nui.SwitchOptions{Label: "Disable popup motion"})
		var first ui.Element
		ui.Row(c.Key("anchors")).Gap(8).Wrap().Children(func() {
			first = nui.Button(c.Key("trigger"), t, "Open details", nui.ButtonOptions{AccessibleLabel: "Open details"}).OnClick(func() {
				if options.Mode == nui.PopoverClick {
					s.Open = !s.Open
				}
			})
			nui.Button(c.Key("alternate"), t, "Alternate anchor", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() {
				if options.Mode == nui.PopoverClick {
					s.Open = !s.Open
				}
			})
		})
		anchor := first

		nui.Popover(c.Key("popover"), t, anchor, &s.Open, options, func(inner nui.Theme) {
			ui.Text(c, "Additional information")
			nui.Input(c.Key("draft"), inner, &s.Draft, nui.InputOptions{Label: "Popover draft"}).FillWidth()
			nui.Button(c.Key("close"), inner, "Close", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { s.Open = false })
			nui.Button(c.Key("close-off"), inner, "Close without motion", nui.ButtonOptions{Variant: nui.Soft}).OnClick(func() { s.Open = false; s.MotionOff = true })
		})
	})
}

func main() {
	s := &example{}

	s.Draft = "Editable content"
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Popover · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
