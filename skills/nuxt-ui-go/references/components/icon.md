<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Icon

Display a built-in Lucide vector icon.

- Category: Themes and basic components
- Functions: `Icon`
- Types: `IconOptions`
- Theme key: `nui.ComponentIcon` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Pick an icon from `icons/lucide` (such as `lucide.Check()`) and pass its SVG, or a function or signal returning one, to `nui.Icon`. Use `Size` to set dimensions, and provide a `Label` for standalone icons that convey meaning to screen readers.

## Things to know

Icon sizes are in DIP. Functions in `icons/lucide` return shared SVGs, so customize color and size through component options rather than mutating the SVG.

## API

```go
// Icon shows svg, a 20 DIP icon by default in the text's colour.
func Icon[V ui.SVGValue, P IconProps](t Theme, svg V, props P) ui.Element
```

### IconOptions

```go
type IconOptions struct {
	Size  Optional[float32]
	Color Optional[s.Color]
	Label string
	Decoration
}
```

### Related types

```go
// IconProps is what Icon takes for its options: options set once, or a
// function giving them.
type IconProps interface {
	IconOptions | func() IconOptions
}
```

Types documented in other references: `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Themes and basic components

#### Components and parts › Page structure and actions (excerpt)

| Component | Purpose and main options | Parts |
| --- | --- | --- |
| Icon | Displays a `*ui.SVG` with a size, color, and Label. Without a Label it is decorative | Root |

#### Components and parts › Displaying information (excerpt)

`nui.Alert(theme, props)` takes `AlertOptions` or a function returning them. Alert's Avatar takes precedence over Icon; the icon lines up with the title, or is centered beside horizontal actions. Actions sit below the body; `Orientation: nui.Set(nui.Horizontal)` places them beside it. `Actions` runs once each time the actions are made, and they keep their focus and drafts as the orientation, the avatar and the texts change. A close button appears when OnClose or Close is set. OnClose runs once per activation, but **the alert does not hide itself**; your app shows it with `ui.Show` on a signal. The alert is a status named by its title: a changed title or description is read once.

`nui.Empty(theme, props)` takes `EmptyOptions` or a function returning them. Empty's Header replaces the whole default header, Leading only the icon area, and Body the default Actions. Each of these, Actions and Footer runs once each time its part is made; the header, the body and the footer come and go separately, each keeping the others' focus. The leading avatar shows `Avatar.Image`, then `Avatar.Icon`, then the Loading spinner, then `Icon`, then the avatar's text; `s.TextColor` in the `Leading` slot colors the icon and the spinner. Loading changes only the leading icon; it does not disable Actions. The padding is 16, 24 or 32 DIP as the window widens. The default title is a level-2 heading.

#### Components and parts › Indicators, separators, and loading (excerpt)

Separator's `Size` maps XS–XL to 1–5 DIP lines, aligned to whole device pixels. `Type` is Solid, Dashed, or Dotted, and `Position` is Center, Start, or End. Content precedence is `Content → Label → Icon → Avatar`. A vertical separator is 48 DIP tall by default; set its length with `.Style(s.Height(…))` or the parent's layout. Set the stroke color with `s.Background` in the `Indicator` slot. `nui.Separator(theme, props)` takes `SeparatorOptions` or a function returning them. `Content` runs once each time the content is made, and the content keeps its focus and selection as `Position` and `Orientation` change: only the lines around it come and go. The line is decorative: MyGo has no static separator role.

#### Components and parts › Buttons and links (excerpt)

`Block` fills the available width and `Square` makes the button square. **Icon-only and avatar-only buttons must set `AccessibleLabel`**, or they panic.

#### Components and parts › Images, avatars, and icons

`nui.Avatar(theme, props)` takes `AvatarOptions` or a function returning them, and shows the first available of `Image → Icon → Text → initials from Alt`; a change of text restyles it in place, and a change between image, icon and text makes only its content anew. Decode images outside the view with `ui.DecodeBitmap` and pass nil on failure; your app handles downloading, caching, and errors. The image fills the avatar and is center-cropped. Sizes XS–XL are 24–40 DIP. `Alt`, or `Text` without it, names the avatar to assistive technology; with neither it is hidden from it.

`Text` is shown as is, for example `+12`. Otherwise Avatar takes the first character of each of the first two words in Alt. The separate `Initials` helper uses different rules (first and last words, uppercase, two characters for a Chinese name); to use it, pass `Text: nui.Initials(name)`. To add a status badge, wrap the avatar in a Chip with `Inset: true`.

Every AvatarGroup and ProgressGroup item needs a unique, non-empty ID. `nui.AvatarGroup(theme, items, props)` takes the items as a slice, or a function, signal or memo giving one, and keeps each avatar by its ID as they change or reorder. Its positive `Max` limits the visible avatars and adds a `+n` avatar for the rest. `Overlap: nui.Set(0)` turns the overlap off. The separating ring is an outer shadow in the background color: the `Item` slot changes it with `s.Shadow`, and `s.Shadow(s.BoxShadow{})` removes it.

Lucide icons are functions such as `lucide.House()` and `lucide.FileJson2()`. Each returns a shared, read-only SVG; set color and size through the component. Icons are embedded separately, so the linker drops the ones you do not use.

#### Components and parts › Progress and animation (excerpt)

**ProgressGroup** shows several segments on one track. `nui.ProgressGroup(theme, segments, props)` takes the segments as a slice, or a function, signal or memo giving one, and keeps each segment and its legend row by its ID as values change and segments move. Each value is clamped to 0–Max, and segments are shortened proportionally if their total exceeds Max. A legend appears once any item has a Label, Icon, or Build; Build replaces that item's whole legend row and runs once each time the row is made, and HideLegend removes the legend. Each item's Slots style its Segment, Item, Leading, Label and Trailing over the group's. There is no per-segment role or click event.

### Advanced interaction, charts, and layout

#### FileUpload and resource ownership › The component handles selection and state; your app handles transfer (excerpt)

| Option | Purpose |
| --- | --- |
| Icon / FileIcon / FileImage / FileDelete | The entry icon, file icons, preview accessories, and delete buttons |

#### Splitter, HeaderLayout, FooterLayout, and FooterColumns › FooterColumns (excerpt)

FooterColumns accepts immutable column snapshots, a signal or getter plus Options or a getter. Columns have stable, non-empty IDs, and link IDs must be unique within each column. A non-empty Title is a level-3 heading. Links use NavigationItem's ID, Label, Icon, Active, Disabled, OnSelect, and Decoration; other NavigationItem fields are ignored.

### Forms, dates, and data components

#### Numbers, tags, PINs, and ratings › InputNumber (excerpt)

Horizontal orientation places minus/plus on logical start/end; Vertical stacks them at logical end. Increment/Decrement control visibility; hiding them keeps the editor text centered. Their Options, Icon and Disabled fields customize the buttons. FocusOnChange defaults to returning focus to the editor. Use Slots for Root, Editor, Leading, Trailing, IncrementSlot and DecrementSlot; button-local Slots apply after the component's step-button slots. Accessories and the clear button reserve their own space beside the step buttons.

#### Listbox, SelectMenu, and async search › Listbox: a selectable list shown inline (excerpt)

Leading content is Icon, then Avatar, then Chip; SelectedIcon replaces the check mark, and Build makes an option's content in place of its label and description. An item's Options give it Slots and an OnSelect that can call PreventDefault to cancel the choice. Rows use the [option row style](select.md).

### Inputs, selection, and fields

#### Checkbox, CheckboxGroup, RadioGroup, and Switch › Options and keyboard (excerpt)

| Option | Values |
| --- | --- |
| CheckedIcon / Option.Icon | Replaces the check mark; with the indicator hidden, an explicit icon shows above the label |

#### Select and InputMenu › Choose an interaction (excerpt)

`Option[T]` holds Value, Label, Description, Disabled, Icon and `Build func(Theme)`. Values are unique, reflexive typed identities; labels never replace keys. Supply Label even with Build, for search and accessibility. Build runs for visible rows and overscan, so it must not perform business operations.

#### Select and InputMenu › Option row appearance (excerpt)

| Size | XS | SM | MD | LG | XL |
| --- | --- | --- | --- | --- | --- |
| Icon size (DIP) | 16 | 16 | 20 | 20 | 24 |

### Migrating to the run-once API

#### Components (excerpt)

| Component | Changes |
| --- | --- |
| Icon | `Icon(theme, svg, props)`: `svg` an `*ui.SVG` or a function, signal or memo returning one |

#### Components › Toast (excerpt)

Removed: Progress/ProgressOptions and ToastProgressOptions, Limit, Actions/ToastActionOptions, Avatar/Icon, Orientation, Close/CloseOptions/CloseIcon and per-toast UI/Style/Decoration. Put common Slots on ToastViewport. Native queuing, newest-three display, pause, expiry and callbacks are used directly; there is no countdown or replacement queue. Put richer interactive content in application UI.

### Overlays, menus, and navigation

#### DropdownMenu and ContextMenu › Items, style and size (excerpt)

| Field | Behavior |
| --- | --- |
| ID / Label / Description / Icon | Stable identity, accessible name, supporting text and icon |

#### Toast (excerpt)

Removed: countdown/progress and ToastProgressOptions, custom Limit, multiple Actions/ToastActionOptions, Avatar/Icon, Orientation, per-toast Close/CloseOptions/CloseIcon and decoration. Use a regular application panel for richer content. The library keeps no parallel metadata registry, queue or timer.

#### Tabs, Collapsible, and Accordion › Choose a component and its state (excerpt)

TabItem has ID, Label, Icon, Avatar, Badge, BadgeOptions, Disabled, Content, and Slots. Icon takes precedence over Avatar. Badge is a string (`"0"` is shown) with an SM Neutral Outline badge by default.

#### Tabs, Collapsible, and Accordion › Appearance (excerpt)

Accordion and Collapsible triggers have no hover background. TrailingIcon defaults to ChevronDown, and an AccordionItem's own icon takes precedence. Empty content creates no body. Nuxt UI's Collapsible takes an app-supplied trigger; Go's Label, Icon, and default header are native extensions.

#### Breadcrumb, Pagination, Stepper, and Timeline › Breadcrumb: show the current location (excerpt)

BreadcrumbItem has ID, Label, Icon, Avatar, Active, Disabled, OnSelect, and Slots. Items with OnSelect are links, including the last one: the pointer and Enter activate them, Space does not. Items without it are static text. When Active is unset, only the last item is active.

#### Breadcrumb, Pagination, Stepper, and Timeline › Stepper: choose a step in a process (excerpt)

Stepper binds the current step ID as a `*ui.Signal[string]`. StepItem has ID, Title, Description, Icon, Disabled, Slots, and Content. An unknown ID means the process has not started. Content builds the current step's body; switching steps unmounts the old one, so keep drafts in your model.

#### Breadcrumb, Pagination, Stepper, and Timeline › Timeline: display a timeline (excerpt)

TimelineItem has ID, Title, Description, Time, Icon, Color, Avatar, Slots, and Content. Timelines are vertical by default; Horizontal places the markers above the text. Time is a string your app formats.

#### Banner and ErrorView › ErrorView: an error page (excerpt)

`nui.Error` is a color, so the error page is `ErrorView`. ErrorOptions has Status, Title, Description, RetryLabel, Icon, Clear, Retry, OnRetry, Actions, and Decoration.

An icon shows only when you pass Icon. The default retry button (LG Primary Solid, "Retry") appears only with OnRetry; `Clear: nui.Set(false)` hides it, and Actions replaces the whole action area. The title is a level-2 heading. To embed an ErrorView in part of a page, reduce its font sizes through parts such as `Slots[Label]`. Your app handles the error, navigation, and recovery.

## Complete example

A runnable program. App state lives in signals in the model `app`, made outside the view, and the view runs once.

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
}

func (app *model) view(theme nui.Theme) {
	nui.Icon(theme, lucide.Check(), nui.IconOptions{Size: nui.Set(float32(40)), Label: "Example icon"}).Style(s.AlignSelf(s.Start))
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
		mygo.NewWindow(mygo.WindowOptions{Title: "Icon · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
