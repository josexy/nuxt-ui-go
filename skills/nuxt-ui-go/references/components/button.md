<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Button

Trigger an action with icons, avatars, loading, and disabled states.

- Category: Themes and basic components
- Functions: `Button`
- Types: `ButtonOptions`
- Theme key: `nui.ComponentButton` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Configure button text and appearance with `nui.Button`, then attach `.OnClick(...)` to handle clicks. Keep state such as click counts outside the view function. Both `Loading` and `Disabled` block activation.

## Things to know

- Icon-only and avatar-only buttons require `AccessibleLabel` for screen readers.
- Leading icons and leading loaders replace `Avatar`; use `LoadingTrailing` to keep the avatar visible while loading.
- Set loader colors via `UI[Leading].Foreground` or `UI[Trailing].Foreground`; `Style`'s `TextColor` does not affect custom-drawn loaders.

## API

```go
func Button(c *ui.Context, t Theme, label string, opts ButtonOptions) ui.Element
```

### ButtonOptions

```go
type ButtonOptions struct {
	Variant Variant
	Color   Color
	Size    Size
	// Neutral selects the neutral palette; Color: Neutral is preferred.
	Neutral, Disabled, Loading, Block, Square bool
	AccessibleLabel                           string
	Leading, Trailing                         *ui.SVG
	Avatar                                    *AvatarOptions // Used when no leading icon or leading loading indicator is shown.
	LoadingIcon                               *ui.SVG
	LoadingTrailing                           bool // Place loading at the trailing edge unless Leading is set.
	Active                                    bool
	ActiveColor                               Color
	ActiveVariant                             Variant
	Animate                                   Optional[bool]
	UI                                        Styles
	Style                                     func(root, label, leading, trailing ui.Element)
}
```

Types documented in other references: `AvatarOptions` → [avatar.md](avatar.md), `Color` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Styles` → [theme.md](theme.md), `Theme` → [theme.md](theme.md), `Variant` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Themes and basic components

#### App and theme › Color fields (excerpt)

Neutral Solid Button, Badge, Alert, and Kbd use `InvertedBackground` with `Inverted` text.

#### Style overrides › Styling a single part (excerpt)

Button takes `Style(root, label, leading, trailing ui.Element)` and the text inputs `Style(root, editor, leading, trailing)` instead; parts that were not created arrive as zero Elements. Style configures only the current build, so never keep the Elements, parts, or Context. If you customize interaction, keep the control's name, role, and focus behavior.

#### Components and parts › Page structure and actions (excerpt)

| Component | Purpose and main options | Parts |
| --- | --- | --- |
| Button | Colors, variants, sizes, icons, an avatar, and loading and disabled states | Root, Label, Leading, Trailing |

#### Components and parts › Buttons and links

Button has six variants: `Solid`, `Outline`, `Soft`, `Subtle`, `Ghost`, and `LinkVariant`. Colors are `Primary`, `Secondary`, `Success`, `Info`, `Warning`, `Error`, and `Neutral` (the older `Neutral bool` field still works). Sizes XS–XL have base heights of 24, 28, 32, 36, and 40 DIP, and grow with taller fonts.

A focused Button shows pressed feedback while Space is held and activates once on release; repeated key downs do not activate it. Unclaimed Enter activates on key down. Disabling the button or starting loading during a Space hold cancels the activation.

`Block` fills the available width and `Square` makes the button square. **Icon-only and avatar-only buttons must set `AccessibleLabel`**, or they panic.

`Loading` blocks clicks and keyboard activation and keeps the label. The spinner replaces the leading icon (or the avatar); `LoadingTrailing` moves it to the end, and `LoadingIcon` changes it. `Avatar` shows a leading avatar when there is no leading icon. `Active`, `ActiveColor`, and `ActiveVariant` style the active state.

MyGo draws disabled controls at 50% opacity. A child with `Disabled: false` cannot re-enable itself under a disabled parent.

When Link's URL is set, activation opens it through `Services.OpenURL`; otherwise use `.OnClick` on the returned element for in-app navigation. As on the web, Enter activates a link and Space does not; use Button where Space should work too.

#### Components and parts › Toggle and ToggleGroup (excerpt)

Inactive defaults are `Neutral` / `Ghost`, and pressed defaults are `Primary` / `Soft`, at `MD` size (`ComponentToggle` / `ComponentToggleGroup`). Both controls accept Button's six variants, icons, avatars, loading, `Square`, `Block`, and `Animate: nui.Set(false)`. Unset size inherits from a parent field; standalone `Toggle` also joins `FieldGroup` corners and responds to a `FormField` label.

### Inputs, selection, and fields

#### State, themes, and events › Sizes, variants, and disabled state (excerpt)

Fields do not accept Button's Solid or LinkVariant. Color sets the focus and selection accent; with Neutral, focus and highlight borders use `InvertedBackground`. Field surfaces fade their background, border, and focus ring over `Motion.Transition` when hover, focus, or validity changes.

#### FormField and FieldGroup › FieldGroup: join several controls (excerpt)

Each item needs a unique, non-empty ID and a non-nil Build, or FieldGroup panics. The group rounds the outer corners of Input, Textarea, InputMenu, InputTags, Select, SelectMultiple, SelectMenu, Button, and Badge, following the writing direction. Vertical stacks the items.

### Compatibility and known limitations

#### Accessibility and motion (excerpt)

Native Button and Toggle hold their pressed feedback during Space and activate once on release, ignoring repeated key downs. Unclaimed Enter activates on key down. Disabled or loading controls do not activate, including when that state begins during a hold. List-selection shortcuts retain their own behavior, and nui Tooltip remains suppressed on disabled anchors.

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

type example struct{ Clicks int }

func (s *example) view(c *ui.Context, t nui.Theme) {
	nui.Button(c.Key("button"), t, "Save changes", nui.ButtonOptions{AccessibleLabel: "Save changes"}).AlignSelf(ui.Start).OnClick(func() { s.Clicks++ })
	ui.Textf(c, "Clicked %d times", s.Clicks)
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
		mygo.NewWindow(mygo.WindowOptions{Title: "Button · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
