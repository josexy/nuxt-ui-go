<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Button

Trigger an action with icons, avatars, loading, and disabled states.

- Category: Themes and basic components
- Functions: `Button`
- Types: `ButtonOptions`
- Theme key: `nui.ComponentButton` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Configure button text and appearance with `nui.Button`, passing `ButtonOptions` or a function returning them, which the button follows as the signals it reads change. Attach `.OnClick(...)` to handle clicks. Keep state such as click counts in signals in the app model. Both `Loading` and `Disabled` block activation.

## Things to know

- A touch tap commits IME text in Input or Textarea before `OnClick`. Use `KeepFocus()` to leave the editor focused. If you replace `ObserveInput` or `OnPress`, use `c.Post` to read the text after the tap.
- Icon-only and avatar-only buttons require `AccessibleLabel` for screen readers.
- Leading icons and leading loaders replace `Avatar`; use `LoadingTrailing` to keep the avatar visible while loading.
- Set loader colors with `s.TextColor` in the `Leading` or `Trailing` slot.
- If no control, shortcut or overlay handles `Escape`, focus stays on the button. The next `Tab` continues from there.

## API

```go
// Button shows label in a Nuxt UI button. label is a string, or a function,
// signal or memo giving one, which it follows; so are props.
func Button[L ui.StringValue, P ButtonProps](t Theme, label L, props P) ui.Element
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
	// Active shows the button chosen, in ActiveColor and ActiveVariant where
	// set, and tells assistive technology it is checked.
	Active        bool
	ActiveColor   Color
	ActiveVariant Variant
	Animate       Optional[bool]
	Decoration
}
```

### Related types

```go
// ButtonProps is what Button takes for its options: options set once, or a
// function giving them, which the button follows as what it reads changes.
type ButtonProps interface {
	ButtonOptions | func() ButtonOptions
}
```

Types documented in other references: `AvatarOptions` → [avatar.md](avatar.md), `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md), `Variant` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Themes and basic components

#### App and theme › Color fields (excerpt)

Neutral Solid Button, Badge, Alert, and Kbd use `InvertedBackground` with `Inverted` text.

#### Style overrides › Styling a single part (excerpt)

Slots a component does not have are ignored. Custom-drawn parts take their color from their slot too: a Button's loading spinner takes the `TextColor` of its `Leading` slot, or of `Trailing` with `LoadingTrailing`. If you customize interaction through the returned element, keep the control's name, role, and focus behavior.

#### Components and parts › Page structure and actions (excerpt)

| Component | Purpose and main options | Parts |
| --- | --- | --- |
| Button | Colors, variants, sizes, icons, an avatar, and loading and disabled states | Root, Label, Leading, Trailing |

#### Components and parts › Buttons and links

Button has six variants: `Solid`, `Outline`, `Soft`, `Subtle`, `Ghost`, and `LinkVariant`. Colors are `Primary`, `Secondary`, `Success`, `Info`, `Warning`, `Error`, and `Neutral` (the older `Neutral bool` field still works). Sizes XS–XL have base heights of 24, 28, 32, 36, and 40 DIP, and grow with taller fonts.

A focused Button shows pressed feedback while Space is held and activates once on release; repeated key downs do not activate it. Unclaimed Enter activates on key down. Disabling the button or starting loading during a Space hold cancels the activation.

`Block` fills the available width and `Square` makes the button square. **Icon-only and avatar-only buttons must set `AccessibleLabel`**, or they panic.

`Loading` blocks clicks and keyboard activation and keeps the label. The spinner replaces the leading icon (or the avatar); `LoadingTrailing` moves it to the end, and `LoadingIcon` changes it. `Avatar` shows a leading avatar when there is no leading icon. `Active`, `ActiveColor`, and `ActiveVariant` style the active state.

Disabled controls default to 50% opacity. A disabled parent also disables its children.

Set Link's `URL` to an external address such as `https://example.com/docs`. For in-app navigation, attach `.OnClick` to the returned element. Its handler replaces the default action even when `URL` is set. Enter activates a link. Use Button if Space should also activate it.

By default, Link passes the URL to the window's `OpenURL`. A scheme needs at least two ASCII characters. It starts with a letter and may also contain digits, `+`, `-` and `.`. The part after the colon must contain a non-whitespace character. MyGo ignores paths, URLs containing ASCII control characters, and the `javascript:`, `vbscript:` and `data:` schemes, regardless of case.

MyGo can still pass `file:` and custom schemes to the system. For untrusted content, set `URL` only if `ui.SafeToOpen(url)` returns true. It accepts only `http:`, `https:` and `mailto:` and also rejects backslashes.

#### Components and parts › Toggle and ToggleGroup (excerpt)

Inactive defaults are `Neutral` / `Ghost`, and pressed defaults are `Primary` / `Soft`, at `MD` size (`ComponentToggle` / `ComponentToggleGroup`). Both controls accept Button's six variants, icons, avatars, loading, `Square`, `Block`, and `Animate: nui.Set(false)`. Unset size inherits from a parent field; standalone `Toggle` also joins `FieldGroup` corners and responds to a `FormField` label.

### Inputs, selection, and fields

#### State, themes, and events › Sizes, variants, and disabled state (excerpt)

Fields do not accept Button's Solid or LinkVariant. Color sets the focus and selection accent; with Neutral, focus and highlight borders use `InvertedBackground`. Field surfaces fade their background, border, and focus ring over `Motion.Transition` when hover, focus, or validity changes.

#### State, themes, and events › Focus and callbacks (excerpt)

Use `PreventScroll` to focus the Input without scrolling and `FocusVisible` to show a keyboard ring on the Button. You can set either or both on any focusable element.

```go
field := nui.Input(theme, app.Name, nui.InputOptions{Label: "Name"})
restore := nui.Button(theme, "Restore focus", nui.ButtonOptions{}).
	OnClick(func() { field.Focus(ui.FocusOptions{PreventScroll: true}) })
ui.Shortcut(ui.Cmd, ui.KeyJ, func() {
	restore.Focus(ui.FocusOptions{FocusVisible: true})
})
```

#### Input and Textarea › Editing and clearing (excerpt)

When a mouse click moves focus from Input or Textarea to a `nui.Button`, the field commits IME text before `OnClick`. A touch tap commits the text on release, also before `OnClick`. A button with `KeepFocus()` leaves the editor focused after the tap. If you replace the button's native `ObserveInput` or `OnPress` handler, use `c.Post` to read the value after the touch event.

#### FormField and FieldGroup › FieldGroup: join several controls (excerpt)

Build runs once for each mounted ID. Pass a new slice, signal or getter to reorder items without losing focus or drafts; bindings inside Build update its content. Change an ID to replace its builder. Each item needs a unique, non-empty ID and a non-nil Build, or FieldGroup panics. The group rounds the outer corners of Input, Textarea, InputMenu, InputTags, Select, SelectMultiple, SelectMenu, Button, and Badge, following the writing direction. Vertical stacks the items.

### Compatibility and known limitations

#### Accessibility and motion (excerpt)

Native Button and Toggle hold their pressed feedback during Space and activate once on release, ignoring repeated key downs. Unclaimed Enter activates on key down. Disabled or loading controls do not activate, including when that state begins during a hold. List-selection shortcuts retain their own behavior.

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
	Clicks *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	nui.Button(theme, "Save changes", nui.ButtonOptions{AccessibleLabel: "Save changes"}).Style(s.AlignSelf(s.Start)).OnClick(func() { app.Clicks.Set(app.Clicks.Peek() + 1) })
	ui.Textf("Clicked %d times", app.Clicks)
}

func main() {
	app := &model{}
	app.Clicks = ui.NewSignal(0)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Button · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
