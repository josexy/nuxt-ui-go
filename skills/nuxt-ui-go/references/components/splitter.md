<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Splitter

Resize two adjacent panes by dragging their divider or using the keyboard.

- Category: Advanced interaction and layout
- Functions: `Splitter`
- Types: `SplitterOptions`
- Theme key: `nui.ComponentSplitter` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

`Splitter(theme, value, options, first, second)` binds the first pane to `*ui.Signal[float32]`, in DIP or Percent units. Min/Max/KeyboardResizeBy use the same unit; an unset step moves 10 DIP. Content builds once; orientation, constraints, units and style updates retain pane editors.

## Things to know

- Dragging, keyboard steps and style slots remain supported. The divider occupies 1 DIP, with an 8 DIP hit area over pane edges. Panes keep at least 40 DIP when space permits; a narrower viewport shares its available space without rewriting the model.
- Slots SeparatorSlot styles the hit area, Indicator the line, and Leading/Trailing the panes. Disabled locks only the divider.
- Two panes support nesting, without coordinated groups, snapping or automatic persistence. RTL remounts this example while preserving app drafts; ordinary orientation changes update in place.

## API

```go
// Splitter binds the first pane's size in DIP or percent. Its divider uses
// native pointer capture, focus and keyboard events; panes retain their editors
// when orientation, constraints, units or presentation change.
func Splitter[P SplitterProps](t Theme, value *ui.Signal[float32], props P, first, second func()) ui.Element
```

### SplitterOptions

```go
type SplitterOptions struct {
	Label                       string
	Orientation                 Orientation
	Vertical, Percent, Disabled bool
	Min, Max                    Optional[float32]
	KeyboardResizeBy            Optional[float32]
	OnChange                    func(float32)
	Decoration
}
```

### Related types

```go
type SplitterProps interface {
	SplitterOptions | func() SplitterOptions
}
```

Types documented in other references: `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Orientation` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Advanced interaction, charts, and layout

#### Splitter, HeaderLayout, FooterLayout, and FooterColumns

##### Splitter: split two panes

`Splitter(theme, value, options, first, second)` binds a `*ui.Signal[float32]`: the first pane's size in DIP, or with `Percent: true` a 0–100 share of the space. `Orientation: nui.Vertical` (or `Vertical: true`) splits top and bottom, and horizontal splitters mirror in RTL.

Min and Max use the value's unit (0 to 1e7 DIP or 100% by default). OnChange fires once per user change; app assignments are clamped silently by a watch. KeyboardResizeBy sets the arrow-key step (10 DIP by default; 0 disables it), and Home and End go to the bounds. Disabled locks only the divider; disable the parent to disable the panes.

Both panes keep a theme-scaled minimum of 40 DIP; when space runs out the layout shrinks but the model value is kept, so 0 does not mean a collapsed pane. The divider takes 1 DIP with an 8 DIP drag area that overlaps the panes. Pane builders run once; live Options and Slots changes, including orientation changes, preserve their editors. Native pointer capture provides drag and cancellation. Splitter supports two panes and nesting; there is no multi-pane coordination, snapping, or autosave.

#### State and part index (excerpt)

| Component | Persistent state or data | Parts |
| --- | --- | --- |
| Splitter | Size signal | Root, Leading, Trailing (the panes), SeparatorSlot (drag area), Indicator (line) |

### Migrating to the run-once API

#### Drawer, Carousel and Marquee › Sidebar and Splitter

Pass `*ui.Signal[bool]` to Sidebar and `*ui.Signal[float32]` to Splitter; drop Context/Key arguments. Options can be values or getters. Replace UI/Style callbacks with Slots. SidebarState is created with `NewSidebarState()` and contains Width/Open signals only; keep one per instance/window and retain the same State binding while mounted. Clear remembered width with `state.Width.Set(nui.Optional[float32]{})`.

Sidebar builders take Theme and SidebarScope; Collapsed/Open/Mobile are tracked getters, and the content builder receives a compact getter. Read them inside bindings or Show. Use a live Element pointer for ReturnFocus, owned by the mounted view. Resize and collapse controls use native capture, focus and keys; size/style/side changes preserve editors. Breakpoint/mode switches and zero-width collapse can remount content, so durable drafts belong in application signals. Sidebar's drawer handle is decorative.

Splitter still supports drag resizing, Home/End, configured arrow increments, RTL, percentage sizes and per-pane slots. These gestures were not removed with Drawer/Carousel gestures. Both pane builders run once; use bindings for changing content. OnChange only reports an effective user resize, while app assignments and constraint normalization remain silent. Divider Disabled leaves pane controls editable; parent Disabled blocks the whole subtree.

### Compatibility and known limitations

#### Feature scope › Layout and navigation (excerpt)

| Area | Current behavior and limits |
| --- | --- |
| Carousel / Splitter | Carousel buttons, keys, dots and autoplay can wrap, with basic native page transitions and no dragging. No Embla plugins or ARIA tablist. Splitter has exactly two panes |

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
	Ratio, InnerRatio     *ui.Signal[float32]
	Draft, Notes          *ui.Signal[string]
	Changes, InnerChanges *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	ui.Row().Style(s.Wrap(true), s.Gap(8)).Children(func() {
		nui.Button(theme, "External maximum", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { app.Ratio.Set(70) })
		nui.Button(theme, "Reset splitter", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { app.Ratio.Set(40); app.InnerRatio.Set(55); app.Changes.Set(0); app.InnerChanges.Set(0) })
	})
	ui.DynamicOn(func() bool { return false }, func(rtl bool) {
		direction := ui.LeftToRight
		if rtl {
			direction = ui.RightToLeft
		}
		slots := func() nui.Slots {
			return nil
		}
		ui.Column().Direction(direction).Disabled(func() bool { return false }).Children(func() {
			nui.Splitter(theme, app.Ratio, func() nui.SplitterOptions {
				return nui.SplitterOptions{Label: "Panel divider", Percent: true, Min: nui.Set(float32(30)), Max: nui.Set(float32(70)), KeyboardResizeBy: nui.Set(float32(5)), Decoration: nui.Decoration{Slots: slots()}, OnChange: func(float32) { app.Changes.Set(app.Changes.Peek() + 1) }}
			}, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(8)).Children(func() { ui.Text("Files"); nui.Input(theme, app.Draft, nui.InputOptions{Label: "Pane draft"}) })
			}, func() {
				preview := func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(8)).Children(func() { ui.Text("Preview"); ui.Text(app.Draft) })
				}
				ui.Show(func() bool { return true }, func() {
					nui.Splitter(theme, app.InnerRatio, func() nui.SplitterOptions {
						return nui.SplitterOptions{Label: "Nested panel divider", Percent: true, Vertical: nui.Horizontal != nui.Vertical, Min: nui.Set(float32(30)), Max: nui.Set(float32(70)), KeyboardResizeBy: nui.Set(float32(5)), Decoration: nui.Decoration{Slots: slots()}, OnChange: func(float32) { app.InnerChanges.Set(app.InnerChanges.Peek() + 1) }}
					}, preview, func() {
						ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(8)).Children(func() { ui.Text("Notes"); nui.Input(theme, app.Notes, nui.InputOptions{Label: "Pane notes"}) })
					}).Style(s.Width(s.Fill), s.Height(s.Fill))
				}, preview)
			}).Style(s.Height(280), s.Width(s.Fill), theme.Style(func(tk nui.Tokens) s.Attr { return s.Of(s.BorderWidth(1), s.BorderColor(tk.Border)) }))
		})
	})
	ui.Textf("Value: %.0f · Changes: %d", app.Ratio, app.Changes)
	ui.Show(func() bool { return true }, func() { ui.Textf("Nested value: %.0f · Changes: %d", app.InnerRatio, app.InnerChanges) })
}

func main() {
	app := &model{}
	app.Ratio, app.InnerRatio = ui.NewSignal(float32(40)), ui.NewSignal(float32(55))
	app.Draft, app.Notes = ui.NewSignal("Editable panel"), ui.NewSignal("Independent notes")
	app.Changes, app.InnerChanges = ui.NewSignal(0), ui.NewSignal(0)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Splitter · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
