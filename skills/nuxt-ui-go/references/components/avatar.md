<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Avatar

Display a user photo, icon, or name initials.

- Category: Themes and basic components
- Functions: `Avatar`, `Initials`
- Types: `AvatarOptions`
- Theme key: `nui.ComponentAvatar` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

`Avatar` picks content in order: `Image`, `Icon`, `Text`, then initials from `Alt`. Load and decode images outside the component—pass `nil` on failure to fall back automatically. Wrap with `Chip` (`Inset: true`) to add a corner status indicator.

## Things to know

- `Alt` provides the accessible name, falling back to `Text`.
- `XS`–`XL` diameters range from 24 to 40 DIP. Image downloading, caching, and retries belong to your app.

## API

```go
// Avatar shows an image, an icon or text in a round avatar: the first of
// Image, Icon, Text and the initials of Alt that is set. Alt names it to
// assistive technology.
func Avatar[P AvatarProps](t Theme, props P) ui.Element

// Initials returns up to two Unicode initials; a one-word CJK name uses its first two runes.
func Initials(name string) string
```

### AvatarOptions

```go
type AvatarOptions struct {
	Image     *ui.Bitmap
	Icon      *ui.SVG
	Text, Alt string
	Color     Color
	Size      Size
	Decoration
	// contains filtered or unexported fields
}
```

### Related types

```go
// AvatarProps is what Avatar takes for its options: options set once, or a
// function giving them.
type AvatarProps interface {
	AvatarOptions | func() AvatarOptions
}
```

Types documented in other references: `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Themes and basic components

#### Components and parts › Displaying information (excerpt)

`nui.Alert(theme, props)` takes `AlertOptions` or a function returning them. Alert's Avatar takes precedence over Icon; the icon lines up with the title, or is centered beside horizontal actions. Actions sit below the body; `Orientation: nui.Set(nui.Horizontal)` places them beside it. `Actions` runs once each time the actions are made, and they keep their focus and drafts as the orientation, the avatar and the texts change. A close button appears when OnClose or Close is set. OnClose runs once per activation, but **the alert does not hide itself**; your app shows it with `ui.Show` on a signal. The alert is a status named by its title: a changed title or description is read once.

User is a keyboard-activatable button when it is made with `OnActivate`; whether it is one is decided then, so make the User anew to change it. It then scales its avatar by 1.15 on hover and keyboard focus, through painting alone, over `Motion.Transition` at Full and at once otherwise; its name and description change color at once. Without any `AvatarOptions` field set, no avatar is shown; set `Avatar: nui.AvatarOptions{Alt: name}` for initials. `User.Size` overrides the nested avatar and chip sizes. `Leading` and `Body` replace the avatar and the text, and run once each time their part is made. OnActivate does not route or open URLs.

`nui.Empty(theme, props)` takes `EmptyOptions` or a function returning them. Empty's Header replaces the whole default header, Leading only the icon area, and Body the default Actions. Each of these, Actions and Footer runs once each time its part is made; the header, the body and the footer come and go separately, each keeping the others' focus. The leading avatar shows `Avatar.Image`, then `Avatar.Icon`, then the Loading spinner, then `Icon`, then the avatar's text; `s.TextColor` in the `Leading` slot colors the icon and the spinner. Loading changes only the leading icon; it does not disable Actions. The padding is 16, 24 or 32 DIP as the window widens. The default title is a level-2 heading.

#### Components and parts › Indicators, separators, and loading (excerpt)

| Component | Purpose and main options | Parts |
| --- | --- | --- |
| Avatar / AvatarGroup | One avatar, or overlapping avatars with stable IDs and an optional visible limit | Avatar: Root, Body, Label, Leading. Group: Root, Item |

Separator's `Size` maps XS–XL to 1–5 DIP lines, aligned to whole device pixels. `Type` is Solid, Dashed, or Dotted, and `Position` is Center, Start, or End. Content precedence is `Content → Label → Icon → Avatar`. A vertical separator is 48 DIP tall by default; set its length with `.Style(s.Height(…))` or the parent's layout. Set the stroke color with `s.Background` in the `Indicator` slot. `nui.Separator(theme, props)` takes `SeparatorOptions` or a function returning them. `Content` runs once each time the content is made, and the content keeps its focus and selection as `Position` and `Orientation` change: only the lines around it come and go. The line is decorative: MyGo has no static separator role.

#### Components and parts › Buttons and links (excerpt)

`Loading` blocks clicks and keyboard activation and keeps the label. The spinner replaces the leading icon (or the avatar); `LoadingTrailing` moves it to the end, and `LoadingIcon` changes it. `Avatar` shows a leading avatar when there is no leading icon. `Active`, `ActiveColor`, and `ActiveVariant` style the active state.

#### Components and parts › Images, avatars, and icons

`nui.Avatar(theme, props)` takes `AvatarOptions` or a function returning them, and shows the first available of `Image → Icon → Text → initials from Alt`; a change of text restyles it in place, and a change between image, icon and text makes only its content anew. Decode images outside the view with `ui.DecodeBitmap` and pass nil on failure; your app handles downloading, caching, and errors. The image fills the avatar and is center-cropped. Sizes XS–XL are 24–40 DIP. `Alt`, or `Text` without it, names the avatar to assistive technology; with neither it is hidden from it.

`Text` is shown as is, for example `+12`. Otherwise Avatar takes the first character of each of the first two words in Alt. The separate `Initials` helper uses different rules (first and last words, uppercase, two characters for a Chinese name); to use it, pass `Text: nui.Initials(name)`. To add a status badge, wrap the avatar in a Chip with `Inset: true`.

Every AvatarGroup and ProgressGroup item needs a unique, non-empty ID. `nui.AvatarGroup(theme, items, props)` takes the items as a slice, or a function, signal or memo giving one, and keeps each avatar by its ID as they change or reorder. Its positive `Max` limits the visible avatars and adds a `+n` avatar for the rest. `Overlap: nui.Set(0)` turns the overlap off. The separating ring is an outer shadow in the background color: the `Item` slot changes it with `s.Shadow`, and `s.Shadow(s.BoxShadow{})` removes it.

Lucide icons are functions such as `lucide.House()` and `lucide.FileJson2()`. Each returns a shared, read-only SVG; set color and size through the component. Icons are embedded separately, so the linker drops the ones you do not use.

### Advanced interaction, charts, and layout

#### FileUpload and resource ownership › The component handles selection and state; your app handles transfer (excerpt)

`FileUploadState.Files` holds metadata, not open files: Path, Name, MIME, Size, status, Progress (0–1), Error, and an optional Avatar. Add assigns stable IDs and ignores duplicate paths; if you assign Files directly, provide unique IDs yourself. The component does not load preview images.

### Forms, dates, and data components

#### Listbox, SelectMenu, and async search › Listbox: a selectable list shown inline (excerpt)

Leading content is Icon, then Avatar, then Chip; SelectedIcon replaces the check mark, and Build makes an option's content in place of its label and description. An item's Options give it Slots and an OnSelect that can call PreventDefault to cancel the choice. Rows use the option row style.

### Inputs, selection, and fields

#### Input and Textarea › Common options (excerpt)

| Option | Purpose |
| --- | --- |
| Leading / Trailing / Avatar | Icons on either side, and a leading avatar when there is no leading icon or spinner |

#### Select and InputMenu › Select: single selection and empty values (excerpt)

SelectOptions adds Leading and Trailing (ChevronDown by default), Avatar, SelectedIcon (the check mark on the selected row), Loading, Highlight, Popup, and Open to the usual field options. Loading shows a spinner but does not disable selection. Open is an optional persistent `*bool`; without it, `SelectState.Open` is used, and focus returns to the trigger after closing. `Popup.Dismissible: nui.Set(false)` blocks Escape and outside clicks, but setting Open to false still closes it.

### Migrating to the run-once API

#### Components (excerpt)

| Component | Changes |
| --- | --- |
| Avatar | `Avatar(theme, props)`, with `props` an `AvatarOptions` or a function returning one. `Style` gives way to `Slots` |

### Overlays, menus, and navigation

#### DropdownMenu and ContextMenu › Menu items (excerpt)

| MenuItem field | Behavior |
| --- | --- |
| Avatar / Loading | Loading, then Icon, then Avatar. Loading does not disable the item |

#### Toast › IDs, duration, and actions (excerpt)

| Option | Behavior |
| --- | --- |
| Avatar / Icon | Avatar takes precedence. No status icon is added automatically |

#### Tabs, Collapsible, and Accordion › Choose a component and its state (excerpt)

TabItem has ID, Label, Icon, Avatar, Badge, BadgeOptions, Disabled, Content, and UI. Icon takes precedence over Avatar. Badge is a string (`"0"` is shown) with an SM Neutral Outline badge by default.

#### Breadcrumb, Pagination, Stepper, and Timeline › Breadcrumb: show the current location (excerpt)

BreadcrumbItem has ID, Label, Icon, Avatar, Active, Disabled, OnSelect, and UI. Items with OnSelect are links, including the last one: the pointer and Enter activate them, Space does not. Items without it are static text. When Active is unset, only the last item is active.

#### Breadcrumb, Pagination, Stepper, and Timeline › Timeline: display a timeline (excerpt)

TimelineItem has ID, Title, Description, Time, Icon, Color, Avatar, UI, and Content. Timelines are vertical by default; Horizontal places the markers above the text. Time is a string your app formats.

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
	nui.Chip(theme, nui.ChipOptions{Hidden: !false, Inset: true, Color: nui.Success}, func() {
		nui.Avatar(theme, nui.AvatarOptions{Alt: "Ada Lovelace"})
	}).Style(s.AlignSelf(s.Start))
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
		mygo.NewWindow(mygo.WindowOptions{Title: "Avatar · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
