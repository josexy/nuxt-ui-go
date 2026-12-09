# Component guide

If you are new to NuxtUI Go, first follow [Getting started](../README.md#getting-started) to open a window. Then use this guide to find what your task needs; there is no need to read it in order.

## Start from your task

| What you want to do | Read |
| --- | --- |
| Set the window theme, or add buttons, cards, or status messages | [Themes and basic components](foundations.md) |
| Accept text, or add labels, checkboxes, or dropdown selects | [Inputs, selection, and fields](inputs.md) |
| Open dialogs or menus, switch views, or show notifications | [Overlays, menus, and navigation](overlays-navigation.md) |
| Validate forms, handle dates, or display tables and trees | [Forms, dates, and data components](forms-data.md) |
| Add a sidebar, command palette, file picker, or chart | [Advanced interaction, charts, and layout](advanced.md) |

Look up common defaults in [Options and defaults](options.md). The [component website](../website/README.md) adds per-component option editors, live previews, and complete programs you can copy.

## How component calls work

Most components take the current context, the theme, the data to edit, and an options struct. This code runs inside a view function, and `app.Name` is a string field the app keeps between builds:

```go
nui.Input(c.Key("name"), theme, &app.Name, nui.InputOptions{
    Label: "Name",
    Placeholder: "Enter your name",
    Clearable: true,
}).FillWidth()
```

| Code | Meaning |
| --- | --- |
| `c *ui.Context` | The context for the window's current build; MyGo passes it in |
| `theme nui.Theme` | The current theme, usually returned by `nui.App(c, config)` |
| `c.Key("name")` | A stable identity that lets MyGo find the same control across rebuilds |
| `&app.Name` | A pointer to app-owned data; the component updates it when the user types |
| `nui.InputOptions{...}` | The component's options; `FillWidth()` on the result makes the control fill the available width |

Throughout the docs, `c` is the context, `theme` or `t` the theme, and `app` and `state` your own model. Code without `package main` is a fragment; the [minimal example](../examples/minimal/main.go) has the full imports and startup code, and the [icon docs](../icons/lucide/README.md) the `lucide` import.

### Where to keep state

MyGo calls the view function repeatedly: during input, after data changes, and while animating. **Keep input values and component state outside the view function**, or every build resets them.

Keep business data, state objects such as `AppConfig`, `SearchState`, and `FormState`, and `ui.Handle` values for focus and geometry in your model, separately for each window. Do not copy a component state after a component has used it.

The `ui.Element` values and parts that components return are valid only during the current build: call methods such as `FillWidth()` on them, or pass them to a Tooltip or Popover, in the same build, but never store them. Never store the `*ui.Context` either; for window services you need later, call `c.Services()`.

In dynamic lists, call `c.Key(businessID)` before each control. The ID must be stable and unique, never an index that changes with sorting or a name users can edit.

### Changing data and running work

Change data and start business operations in callbacks such as `OnClick`, `OnChange`, and `OnSubmit`.

Build callbacks such as `Build`, `Content`, and `Style` may run many times, so use them only to describe the current UI. Never submit a form, change a collection you are iterating over, or send a request from them unconditionally.

Run slow computation and I/O in the background, and return results to the UI thread with `Window.Update` before writing them to the model. Cancel the work when the user leaves the view or closes the window. Components with async tickets also discard stale results; see [Form and QueryState](forms-data.md).

### Unset versus explicit values

Options of type `Optional[T]` tell the default apart from an explicit value. For example, to turn off closing that is on by default:

```go
options := nui.ModalOptions{
    Dismissible: nui.Set(false),
    CloseButton: nui.Set(false),
}
```

`Optional[T]{}` means unset, while `nui.Set(false)` and `nui.Set(0)` mean exactly `false` and `0`. Plain `bool`, numeric, and enum fields are assigned directly. See [Unset, zero, and default values](options.md#unset-zero-and-default-values).

## Terminology

| Term | Meaning in this library |
| --- | --- |
| Part (slot) | A region of a component that can be styled on its own, such as the outer `Root`, the `Label` text, or a popup `Panel`. Available parts vary by component |
| Controlled state | A value the app owns and can change directly, such as `open *bool`, the current page, or a selected ID |
| Builder | A function called during a build to supply content such as a body, a table cell, or other custom UI |
| DIP | Device-independent pixel, a logical size unit the system maps to screen pixels. You normally do not multiply by the display scale yourself |
| LTR / RTL | Left-to-right and right-to-left writing direction. Components that support direction adjust their layout or key handling |

## Component catalog

The 75 components and layouts are grouped by page. For a full signature, run `go doc ./ui Input` from the repository root.

### Themes and basic components

[Themes and basic components](foundations.md): App, Theme, Container, Main, Icon, Button, Toggle, ToggleGroup, Link, Badge, Card, Alert, Avatar, AvatarGroup, Chip, Separator, Kbd, Skeleton, Progress, ProgressGroup, Empty, User.

### Inputs and selection

[Inputs, selection, and fields](inputs.md): Input, Textarea, FormField, FieldGroup, Checkbox, CheckboxGroup, RadioGroup, Switch, Slider, Select, InputMenu, Popover, ScrollArea.

### Overlays and navigation

[Overlays, menus, and navigation](overlays-navigation.md): Tooltip, Modal, Slideover, Toast, DropdownMenu, ContextMenu, Tabs, Collapsible, Accordion, Breadcrumb, Pagination, Stepper, Timeline, Banner, ErrorView.

### Forms and data

[Forms, dates, and data components](forms-data.md): Form, InputNumber, InputTags, PinInput, InputRating, Listbox, SelectMenu, Calendar, InputDate, InputTime, ColorPicker, Table, Tree.

### Advanced interaction and layout

[Advanced interaction, charts, and layout](advanced.md): CommandPalette, NavigationMenu, Drawer, FileUpload, Chart, Carousel, Marquee, Splitter, Sidebar, HeaderLayout, FooterLayout, FooterColumns.

`Error` is a semantic color, so the error component is `ErrorView`; `Header` and `Footer` are part names, so the layouts are `HeaderLayout` and `FooterLayout`. Variants such as `CheckboxTri`, `RangeSlider`, `ToggleGroupMultiple`, `SelectMultiple`, and `InputDateRange` are covered next to their base components.

## Other references

| What you need | Document |
| --- | --- |
| Switching between English and Chinese, and overriding messages | [Internationalization](i18n.md) |
| Lucide icon names and usage | [Icon docs](../icons/lucide/README.md) |
| Platform support, differences from Nuxt UI, IME, and accessibility limits | [Compatibility and known limitations](compatibility.md) |
| Runnable examples and development checks | [Run the examples](../README.md#run-the-examples), [Taskfile.yml](../Taskfile.yml) |
| What a change costs, and benchmarks | [Performance](performance.md) |
| Moving an app from the 0.x API to the run-once API | [Migration guide](migration.md) |
| Version changes and migration notes | [Changelog](../CHANGELOG.md) |
