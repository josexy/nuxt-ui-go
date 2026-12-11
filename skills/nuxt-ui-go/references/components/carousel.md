<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Carousel

Navigate one page at a time with buttons, keys, dots or autoplay.

- Category: Advanced interaction and layout
- Functions: `Carousel`
- Types: `CarouselOptions`, `CarouselItem`
- Theme key: `nui.ComponentCarousel` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

`Carousel(theme, index, items, options)` takes a page signal and immutable items with unique IDs. Build receives Theme and runs once when the current page mounts; application signals keep drafts across pages. Paused can be an application signal or remain instance-local.

## Things to know

- CarouselState, WatchDrag and drag/release continuation are removed. Only the current page is built. Full uses a basic native transition; Reduced/Off are immediate. Page navigation unmounts local editors; theme and ordinary presentation changes retain them.
- Active gates autoplay only; Disabled blocks both interaction and autoplay. This example shares one disabled flag with parent and component. Parent Disabled alone does not stop independent native animations/timers.
- OnChange reports only effective user/autoplay navigation; app assignments and data reconciliation stay silent. Buttons, keys and autoplay can Wrap. Offscreen, inactive windows and reduced motion stop autoplay. No free dragging, slide groups or Embla plugins. RTL remounts this example while keeping app drafts.

## API

```go
// Carousel binds its page to index. Only the current business ID is mounted;
// page changes may retain native exit paint, never a live outgoing editor.
func Carousel[I ui.ListValue[CarouselItem], P CarouselProps](t Theme, index *ui.Signal[int], items I, props P) ui.Element
```

### CarouselOptions

```go
type CarouselOptions struct {
	Label              string
	Disabled           bool
	Height             float32
	Active             Optional[bool]
	Autoplay           time.Duration
	Wrap               bool
	Orientation        Orientation
	Arrows             Optional[bool]
	Dots               bool
	Prev, Next         *ButtonOptions
	PrevIcon, NextIcon *ui.SVG
	StopOnInteraction  Optional[bool]
	// Paused may be supplied by the application; nil uses instance-local state.
	Paused   *ui.Signal[bool]
	OnChange func(int)
	Decoration
}
```

### CarouselItem

```go
type CarouselItem struct {
	ID, Label string
	// Build runs once when this page mounts. Keep durable data outside it.
	Build func(Theme)
	Decoration
}
```

### Related types

```go
type CarouselProps interface {
	CarouselOptions | func() CarouselOptions
}
```

Types documented in other references: `ButtonOptions` → [button.md](button.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Orientation` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Advanced interaction, charts, and layout

#### Carousel and Marquee

##### Carousel: switch content page by page

`Carousel(theme, index, items, options)` takes a page signal and immutable items with unique IDs. `CarouselItem.Build` receives Theme and runs once when that item mounts as the current page. Only the current page is constructed; native exit paint can remain briefly without retaining a live outgoing editor. Keep cross-page drafts in application signals. Theme, height and ordinary presentation changes retain the current editor.

| Action or option | Behavior |
| --- | --- |
| Previous / Next, directional keys, Home / End | Navigate by page, following orientation and writing direction |
| Arrows / Dots | Optional buttons and dots; both default to off |
| Wrap | Buttons, keys and autoplay wrap; otherwise navigation clamps and autoplay stops at the end |
| Autoplay / StopOnInteraction | A positive interval enables autoplay; by default manual navigation, including dots, sets Paused=true |
| Paused | Optional application signal borrowed at mount; nil uses instance state |
| Active / Disabled | Active gates autoplay; Disabled blocks both input and autoplay |

OnChange fires once for an effective user or autoplay change. App assignments and clamping after item removal are silent. Removing the focused page moves focus to the viewport. Full uses a basic native page transition, Reduced/Off switch immediately, and turning Off preserves the mounted editor. The accessible value exposes the position without a visible counter. Round navigation buttons sit 16 DIP inside the viewport; leave room for them in page content.

CarouselState, WatchDrag and all drag/release behavior are removed. There are no slide groups, auto-height or Embla plugins, and dots do not implement an ARIA tablist.

##### Stopping activity when disabled or hidden

Both components stop automatic activity outside the viewport or in a hidden/inactive window. Applications must set Active=false for content they cover by other means. No timer goroutine or per-frame component rebuild is needed, and cleanup cancels owned timers/animations.

Native ancestor Disabled blocks input but does not cancel independent animation values or timers. To stop both, share the same application flag with `CarouselOptions.Disabled` or `MarqueeOptions.Disabled`, or bind its inverse to Active. nui form-scope disabling is observed directly. `TestNativeAnimationDoesNotObserveAncestorDisabled` guards this native boundary; revisit this guide, compatibility/migration notes and bilingual references if upstream changes it.

#### State and part index (excerpt)

| Component | Persistent state or data | Parts |
| --- | --- | --- |
| Carousel | Index signal; optional Paused signal | Root, Body, Item, Previous, Next, Actions, List, Indicator, Trigger, EmptySlot |

### Options and defaults

#### Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| Carousel / FileUpload | Arrows=false / Layout=UploadGrid; Dropzone, Interactive, FileDelete, and Preview true; PreviewHeight 320 DIP |

### Migrating to the run-once API

#### Drawer, Carousel and Marquee

- Replace DrawerState with an opening signal: `Drawer(theme, open, options, content)`. Use Extent in DIP for the sheet height (unset is half the available height). SnapPoints, OnSnap, drag thresholds and drag resizing/dismissal are removed. The handle is decorative. Native dialog lifetime, dismissal and focus restoration apply; Header/Footer remain outside the scrolling Body.
- Replace CarouselState.Index with `*ui.Signal[int]` passed to `Carousel(theme, index, items, options)`. Optional `CarouselOptions.Paused` borrows a signal at mount. Publish immutable keyed items; Build takes Theme and runs only when the current page mounts. Keep cross-page drafts in application signals. WatchDrag and release continuation are removed; arrows, keys, dots, orientation, RTL, Wrap and optional autoplay remain.
- Replace MarqueeState with an optional phase signal passed to `Marquee(theme, offset, options, content)` and optional `MarqueeOptions.Paused`. Content mounts once per copy, not once per frame. ContentKey remounts copies and resets phase. The phase accepts normalized assignments and receives snapshots on pause/configuration changes; native paint-time values carry travel between them.
- Share a container's disabling flag with Carousel/Marquee Disabled, or bind its inverse to Active, when automatic activity must stop too. Native ancestor Disabled only blocks input; independent animations/timers keep running. Full permits travel/autoplay; Reduced/Off stop both and reset Marquee to the start. No upstream patch is required.

### Compatibility and known limitations

#### Feature scope › Layout and navigation (excerpt)

| Area | Current behavior and limits |
| --- | --- |
| Carousel / Splitter | Carousel buttons, keys, dots and autoplay can wrap, with basic native page transitions and no dragging. No Embla plugins or ARIA tablist. Splitter has exactly two panes |

#### Native date and time boundaries › Native activity and ancestor disabling (excerpt)

Native ancestor Disabled blocks input but does not stop independent animation values or timers. Carousel and Marquee expose explicit Disabled and Active inputs; share the ancestor's application flag when input and activity must stop together. The native behavior is guarded by TestNativeAnimationDoesNotObserveAncestorDisabled, which names this document and the advanced/migration guides and bilingual references to revisit if it changes. Both components stop automatic activity outside the viewport or in inactive/hidden windows, and Reduced/Off stop travel/autoplay.

Drawer uses a configured height and controlled opening with a decorative handle. Snap points and drag resizing/dismissal are removed. Carousel retains buttons, keys, dots and autoplay, with no dragging or release continuation. Native transitions and closing lifetimes need not reproduce legacy trajectories or retained local editors.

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
	Index, Changes *ui.Signal[int]
	Paused         *ui.Signal[bool]
	Drafts         [3]*ui.Signal[string]
	Hidden         *ui.Signal[[3]bool]
}

func (app *model) view(theme nui.Theme) {
	ids := []string{"one", "two", "three"}
	titles := []string{"Design", "Build", "Share"}
	descriptions := []string{"Start with a focused idea.", "Compose native Go components.", "Publish your work."}
	items := func() []nui.CarouselItem {
		hidden := app.Hidden.Get()
		all := []nui.CarouselItem{}
		for i, id := range ids {
			if hidden[i] {
				continue
			}
			all = append(all, nui.CarouselItem{ID: id, Label: titles[i], Build: func(t nui.Theme) {
				ui.Text(titles[i]).Style(s.FontSize(18))
				ui.Text(descriptions[i])
				nui.Input(t, app.Drafts[i], nui.InputOptions{Label: "Preview " + titles[i] + " draft", Placeholder: "Keep a draft"})
				nui.Button(t, "Remove "+titles[i], nui.ButtonOptions{Variant: nui.Ghost}).OnClick(func() { v := app.Hidden.Peek(); v[i] = true; app.Hidden.Set(v) })
			}})
		}
		return all
	}
	ui.DynamicOn(func() bool { return false }, func(rtl bool) {
		direction := ui.LeftToRight
		if rtl {
			direction = ui.RightToLeft
		}
		ui.Column().Direction(direction).Disabled(func() bool { return false }).Children(func() {
			nui.Carousel(theme, app.Index, items, func() nui.CarouselOptions {
				orientation := nui.Horizontal
				arrows := nui.Optional[bool]{}
				height := float32(220)
				interval := time.Duration(0)
				slots := nui.Slots{}
				if orientation == nui.Vertical {
					height = 360
				}
				if arrows.Set && arrows.Value {
					if orientation == nui.Vertical {
						slots[nui.Item] = s.PaddingY(64)
					} else {
						slots[nui.Item] = s.PaddingX(64)
					}
				}
				return nui.CarouselOptions{Label: "Slides", Height: height, Orientation: orientation, Arrows: arrows, Dots: true, StopOnInteraction: nui.Set(true), Active: nui.Set(true), Paused: app.Paused, Autoplay: interval, Decoration: nui.Decoration{Slots: slots}, OnChange: func(int) { app.Changes.Set(app.Changes.Peek() + 1) }}
			})
		})
	})
	nui.Button(theme, "Restore slides", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { app.Hidden.Set([3]bool{}); app.Index.Set(0) })
	ui.Textf("Index: %d · Changes: %d · Paused: %t", app.Index, app.Changes, app.Paused)
}

func main() {
	app := &model{}
	app.Index, app.Changes = ui.NewSignal(0), ui.NewSignal(0)
	app.Paused = ui.NewSignal(false)
	app.Hidden = ui.NewSignal([3]bool{})
	for i := range app.Drafts {
		app.Drafts[i] = ui.NewSignal("")
	}
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Carousel · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
