<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# User

Display a user's avatar, name, and short description.

- Category: Themes and basic components
- Functions: `User`
- Types: `UserOptions`
- Theme key: `nui.ComponentUser` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Set `Name`, `Description`, and `Avatar` to display a user (an empty `Avatar` hides the avatar slot). `Chip` appears only with the default avatar. A User given `OnActivate` as it is made is a focusable, clickable button; whether it is one is decided then.

#### Scale feedback

Motion.Transition sets the duration; a zero or negative duration, Reduce motion and Off show the final scale at once.

## Things to know

- `User.Size` controls both avatar and chip sizes, and `Chip.Inset` is always `true`.
- Keep providing `Name` as an accessible name when combining `Body` with `OnActivate`; handle navigation in the callback.

## API

```go
// User shows a person: an avatar, a name and a description. With
// OnActivate it is a button, which scales its avatar on hover and keyboard
// focus.
func User[P UserProps](t Theme, props P) ui.Element
```

### UserOptions

```go
type UserOptions struct {
	Name, Description string
	Avatar            AvatarOptions
	Chip              *ChipOptions
	Size              Size
	Orientation       Orientation
	// Vertical is the older spelling of Orientation: Vertical.
	Vertical, Disabled bool
	// OnActivate makes the User a button. Whether it is one is decided as
	// the User is made.
	OnActivate func()
	// Leading replaces the avatar, and Body the name and description. They
	// run once, each time their part is made.
	Leading, Body func()
	Decoration
}
```

### Related types

```go
// UserProps is what User takes for its options: options set once, or a
// function giving them.
type UserProps interface {
	UserOptions | func() UserOptions
}
```

Types documented in other references: `AvatarOptions` → [avatar.md](avatar.md), `ChipOptions` → [chip.md](chip.md), `Decoration` → [theme.md](theme.md), `Orientation` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Themes and basic components

#### Components and parts › Displaying information (excerpt)

| Component | Purpose and main options | Parts |
| --- | --- | --- |
| User | Avatar, chip, name, and description. Orientation, Disabled, and OnActivate | Root, Leading, Body, Label, Description |

User is a keyboard-activatable button when it is made with `OnActivate`; whether it is one is decided then, so make the User anew to change it. It then scales its avatar by 1.15 on hover and keyboard focus, through painting alone, over `Motion.Transition` at Full and at once otherwise; its name and description change color at once. Without any `AvatarOptions` field set, no avatar is shown; set `Avatar: nui.AvatarOptions{Alt: name}` for initials. `User.Size` overrides the nested avatar and chip sizes. `Leading` and `Body` replace the avatar and the text, and run once each time their part is made. OnActivate does not route or open URLs.

### Forms, dates, and data components

#### Numbers, tags, PINs, and ratings › RangeSlider (excerpt)

User edits snap to the step and stop at the other endpoint, leaving `Step × MinStepsBetweenThumbs` between them. Thumbs keep their identities when they meet. Application assignments remain silent and are not normalized; keep low ≤ high and the desired minimum gap in your model. Rendering clamps positions to the displayed range.

### Inputs, selection, and fields

#### Slider (excerpt)

The accessible name is Label, then the FormField label, then a localized "Slider". The label is not drawn. User actions snap to multiples of Step from Min without floating-point noise, so 0.2 + 0.1 shows 0.3.

### Migrating to the run-once API

#### Components (excerpt)

| Component | Changes |
| --- | --- |
| User | `User(theme, props)`. Whether it is a button is decided by `OnActivate` when it is made. `Leading` and `Body` run once each time their part is made |

#### Components › Choice controls and sliders (excerpt)

Slider takes `*ui.Signal[float64]`. Presentation changes preserve its focus and current value. It renders an out-of-range assignment at the nearest endpoint without rewriting app state; clamp application values yourself if needed. User edits clamp and snap. The value tooltip follows native placement/timing beside the slider. With Slots, Indicator styles the track and Thumb styles its own fill/border; set both colors explicitly when they should match. Full Switch motion uses the theme transition, Reduced snaps its thumb while fading the track, and Off settles without interpolation.

### Overlays, menus, and navigation

#### Shared conventions › Styles and callbacks (excerpt)

Use Slots and the usual [override order](theme.md). Modal, Slideover and Tooltip return no transient panel. Apply their part styles through options. User notifications run for their documented actions; app state assignments remain silent.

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
	Activated *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	ui.Column().Style(s.Gap(16), s.Align(s.Start)).Children(func() {
		nui.User(theme, nui.UserOptions{Name: "Ada Lovelace", Description: "Maintainer", Avatar: nui.AvatarOptions{Alt: "Ada Lovelace"}})
		nui.User(theme, nui.UserOptions{Name: "Ada Lovelace", Description: "Opens the profile", Avatar: nui.AvatarOptions{Alt: "Ada Lovelace"}, OnActivate: func() { app.Activated.Set(app.Activated.Peek() + 1) }})
	})
	ui.Textf("Activated: %d", app.Activated)
}

func main() {
	app := &model{}
	app.Activated = ui.NewSignal(0)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "User · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
