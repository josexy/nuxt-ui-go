<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# User

Display a user's avatar, name, and short description.

- Category: Themes and basic components
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `User`
- Types: `UserOptions`
- Theme key: `nui.ComponentUser` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Set `Name`, `Description`, and `Avatar` to display a user (an empty `Avatar` hides the avatar slot). `Chip` appears only with the default avatar. Passing `OnActivate` turns the component into a focusable, clickable button.

#### Scale feedback

Enable interaction (User) or hover a star (InputRating). Scale feedback uses native AnimatePose: the target change can build once, while later animation ticks only paint. Motion.Transition controls duration; zero/negative duration, Reduced and Off show the final scale immediately. Disabling motion during a pose stops its remaining ticks without losing focus or activation.

## Things to know

- `User.Size` controls both avatar and chip sizes, and `Chip.Inset` is always `true`.
- Keep providing `Name` as an accessible name when combining `Body` with `OnActivate`; handle navigation in the callback.

## API

```go
func User(c *ui.Context, t Theme, opts UserOptions) ui.Element
```

### UserOptions

```go
type UserOptions struct {
	Name, Description  string
	Avatar             AvatarOptions
	Chip               *ChipOptions
	Size               Size
	Orientation        Orientation
	Vertical, Disabled bool
	OnActivate         func()
	Leading, Body      func()
	Decoration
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

User acts as a keyboard-activatable button only with `OnActivate`, and then scales its avatar on hover and focus. Without any `AvatarOptions` field set, no avatar is shown; set `Avatar: nui.AvatarOptions{Alt: name}` for initials. `User.Size` overrides the nested avatar and chip sizes. OnActivate does not route or open URLs.

### Inputs, selection, and fields

#### Slider (excerpt)

The accessible name is Label, then the FormField label, then a localized "Slider". The label is not drawn. User actions snap to multiples of Step from Min without floating-point noise, so 0.2 + 0.1 shows 0.3.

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

type example struct{ Activated int }

func (s *example) view(c *ui.Context, t nui.Theme) {
	avatar := nui.AvatarOptions{}

	avatar.Alt = "Ada Lovelace"

	nui.User(c.Key("user"), t, nui.UserOptions{Name: "Ada Lovelace", Description: "Maintainer", Avatar: avatar})
	ui.Textf(c, "Activated: %d", s.Activated)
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
		mygo.NewWindow(mygo.WindowOptions{Title: "User · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
