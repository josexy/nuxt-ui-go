<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Marquee

Continuously scroll display-only text, logos, or badges in a marquee.

- Category: Advanced interaction and layout
- Functions: `Marquee`
- Types: `MarqueeOptions`
- Theme key: `nui.ComponentMarquee` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

`Marquee(theme, offset, options, content)` accepts an optional phase signal and optional application Paused signal. Repeat defaults to 4; 0 builds nothing and 1 may leave a gap. Speed defaults to 32 DIP/s and Gap to 64 DIP. Content runs once per copy mount; changing ContentKey rebuilds copies and resets phase.

## Things to know

- Content is presentation-only: no inputs, buttons or business side effects. Copies are hidden from assistive technology; the root supplies the accessible name.
- Native paint-time animation values move the content without per-frame rebuilding or style bindings. offset accepts normalized phase assignments and receives snapshots on pause/configuration changes; it is not a per-frame progress feed.
- Paused, Active=false, Disabled, focus, optional hover pause and offscreen/inactive windows stop activity. Reduced/Off reset to the start. Ancestor Disabled alone does not stop independent native animation; share the same disabling signal.
- RTL remounts this example; other presentation options retain copy identity.

## API

```go
// Marquee scrolls presentation-only content with native paint-time poses.
// offset accepts phase assignments and receives a snapshot when the motion
// configuration changes or pauses; it is not a per-frame progress feed. Nil
// offset and Paused use instance-local signals. Content runs once per copy mount.
func Marquee[P MarqueeProps](t Theme, offset *ui.Signal[float32], props P, content func()) ui.Element
```

### MarqueeOptions

```go
type MarqueeOptions struct {
	Label              string
	Vertical, Reverse  bool
	Orientation        Orientation
	PauseOnHover       bool
	Speed, Gap, Height float32
	Active             Optional[bool]
	Disabled           bool
	Paused             *ui.Signal[bool]
	// Repeat defaults to four; explicit zero mounts no copies.
	Repeat  Optional[int]
	Overlay Optional[bool]
	// ContentKey remounts presentation copies and resets their phase.
	ContentKey string
	Decoration
}
```

### Related types

```go
type MarqueeProps interface {
	MarqueeOptions | func() MarqueeOptions
}
```

Types documented in other references: `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Orientation` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Advanced interaction, charts, and layout

#### Carousel and Marquee

##### Marquee: continuously scrolling content

`Marquee(theme, offset, options, content)` scrolls decorative content. The optional phase signal accepts assignments; the component normalizes them against measured content and publishes snapshots when paused or reconfigured. Native paint-time animation values carry motion between snapshots, without per-frame view or style-binding work. The phase signal is not a per-frame progress feed. Paused is another optional application signal borrowed at mount; nil bindings use instance-local state.

Orientation, Reverse and writing direction control travel. Nonpositive Speed uses 32 DIP/s; Speed must be finite. Defaults are 32 DIP/s speed, a theme-scaled 64 DIP gap, 44 DIP height and four copies. `Repeat: nui.Set(0)` builds no copies; one copy may leave a gap. Each copy is at least as long as the viewport, so short content scrolls too. Overlay defaults to fading both outer thirds into the theme background. Slots style Root and each Body copy.

Content runs once per copy mount. Use presentation-only elements, with no controls or business side effects. Copies are hidden from assistive technology and the root exposes its Label. ContentKey remounts copies and resets phase; ordinary appearance or orientation updates retain them. Paused, focus, optional PauseOnHover, Disabled and Active=false stop travel; Reduced/Off reset it to the start.

##### Stopping activity when disabled or hidden

Both components stop automatic activity outside the viewport or in a hidden/inactive window. Applications must set Active=false for content they cover by other means. No timer goroutine or per-frame component rebuild is needed, and cleanup cancels owned timers/animations.

Native ancestor Disabled blocks input but does not cancel independent animation values or timers. To stop both, share the same application flag with `CarouselOptions.Disabled` or `MarqueeOptions.Disabled`, or bind its inverse to Active. nui form-scope disabling is observed directly. `TestNativeAnimationDoesNotObserveAncestorDisabled` guards this native boundary; revisit this guide, compatibility/migration notes and bilingual references if upstream changes it.

#### State and part index (excerpt)

| Component | Persistent state or data | Parts |
| --- | --- | --- |
| Marquee | Optional phase and Paused signals | Root, Body |

### Migrating to the run-once API

#### Drawer, Carousel and Marquee

- Replace DrawerState with an opening signal: `Drawer(theme, open, options, content)`. Use Extent in DIP for the sheet height (unset is half the available height). SnapPoints, OnSnap, drag thresholds and drag resizing/dismissal are removed. The handle is decorative. Native dialog lifetime, dismissal and focus restoration apply; Header/Footer remain outside the scrolling Body.
- Replace CarouselState.Index with `*ui.Signal[int]` passed to `Carousel(theme, index, items, options)`. Optional `CarouselOptions.Paused` borrows a signal at mount. Publish immutable keyed items; Build takes Theme and runs only when the current page mounts. Keep cross-page drafts in application signals. WatchDrag and release continuation are removed; arrows, keys, dots, orientation, RTL, Wrap and optional autoplay remain.
- Replace MarqueeState with an optional phase signal passed to `Marquee(theme, offset, options, content)` and optional `MarqueeOptions.Paused`. Content mounts once per copy, not once per frame. ContentKey remounts copies and resets phase. The phase accepts normalized assignments and receives snapshots on pause/configuration changes; native paint-time values carry travel between them.
- Share a container's disabling flag with Carousel/Marquee Disabled, or bind its inverse to Active, when automatic activity must stop too. Native ancestor Disabled only blocks input; independent animations/timers keep running. Full permits travel/autoplay; Reduced/Off stop both and reset Marquee to the start. No upstream patch is required.

### Compatibility and known limitations

#### Accessibility and motion (excerpt)

| Area | Current limitation |
| --- | --- |
| Marquee | Presentation copies are hidden from accessibility; the named root supports keyboard pause. Target OS screen-reader behavior still needs platform verification |

#### Native date and time boundaries › Native activity and ancestor disabling (excerpt)

Native ancestor Disabled blocks input but does not stop independent animation values or timers. Carousel and Marquee expose explicit Disabled and Active inputs; share the ancestor's application flag when input and activity must stop together. The native behavior is guarded by TestNativeAnimationDoesNotObserveAncestorDisabled, which names this document and the advanced/migration guides and bilingual references to revisit if it changes. Both components stop automatic activity outside the viewport or in inactive/hidden windows, and Reduced/Off stop travel/autoplay.

## Complete example

A runnable program. App state lives in signals in the model `app`, made outside the view, and the view runs once.

```go
package main

import (
	"fmt"
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
	Offset     *ui.Signal[float32]
	Paused     *ui.Signal[bool]
	Generation *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	ui.Row().Style(s.Wrap(true), s.Gap(8)).Children(func() {
		nui.Button(theme, "Pause / resume", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { app.Paused.Set(!app.Paused.Peek()) })
		nui.Button(theme, "Replace content", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { app.Generation.Set(app.Generation.Peek() + 1) })
	})
	ui.DynamicOn(func() bool { return false }, func(rtl bool) {
		direction := ui.LeftToRight
		if rtl {
			direction = ui.RightToLeft
		}
		ui.Column().Direction(direction).Disabled(func() bool { return false }).Children(func() {
			nui.Marquee(theme, app.Offset, func() nui.MarqueeOptions {
				var slots nui.Slots
				return nui.MarqueeOptions{Label: "Technologies", Height: 160, Speed: float32(32), Repeat: nui.Set(int(4)), Overlay: nui.Set(true), Active: nui.Set(true), Paused: app.Paused, ContentKey: fmt.Sprint(app.Generation.Get()), Decoration: nui.Decoration{Slots: slots}}
			}, func() {
				nui.Badge(theme, func() string { return fmt.Sprintf("Release %d", app.Generation.Get()) }, nui.BadgeOptions{Variant: nui.Soft, Size: nui.LG})
				nui.Badge(theme, "Go / MyGo", nui.BadgeOptions{Variant: nui.Outline, Size: nui.LG})
			})
		})
	})
	ui.Textf("Paused: %t · Content: %d", app.Paused, app.Generation)
}

func main() {
	app := &model{}
	app.Offset = ui.NewSignal(float32(0))
	app.Paused = ui.NewSignal(false)
	app.Generation = ui.NewSignal(0)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Marquee · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
