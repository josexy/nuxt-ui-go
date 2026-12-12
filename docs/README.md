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

The library follows Nuxt UI’s appearance while keeping native interaction and lifecycle rules. Some web features and former Go options are intentionally removed; check the [migration guide](migration.md) and [native limitations](compatibility.md) before porting an existing application.

Look up common defaults in [Options and defaults](options.md). The [component website](../website/README.md) adds per-component option editors, live previews, and complete programs you can copy.

## How component calls work

Most components take a theme, bound data and an Options value or getter. This code runs once inside a component, and `app.Name` is a `*ui.Signal[string]` retained by the application:

```go
nui.Input(theme, app.Name, nui.InputOptions{
    Label: "Name",
    Placeholder: "Enter your name",
    Clearable: true,
}).Style(s.Width(s.Fill))
```

| Code | Meaning |
| --- | --- |
| `theme nui.Theme` | Theme returned by `nui.App(config)` |
| `app.Name` | Application signal updated by the native editor |
| `nui.InputOptions{...}` | Fixed options; pass a getter for reactive presentation |
| `.Style(s.Width(s.Fill))` | Native style on the persistent mounted element |

In current examples, `theme` or `t` is a nui Theme and `app` is the application model. A component function runs once when mounted. Code without `package main` is a fragment; see the [minimal example](../examples/minimal/main.go) for startup and [icon docs](../icons/lucide/README.md) for the lucide import.

### Where to keep state

Keep durable values in application signals or sets, separately for each window. Make per-instance state inside the component. Bind changing options with getter functions; use Show, For and DynamicOn for changing structure. A plain if/for in the component body executes only when mounted.

An Element stays valid for its mounted component lifetime, preserving focus and drafts. Use its Focus, Bounds, Ref and Style APIs; never keep an Element in an app model or use it after unmounting. Capture `ui.Current()` while a component is made for its window services and asynchronous callbacks; do not share that Context across windows.

Use stable business IDs as collection keys, never editable labels or filtered indexes. Publish immutable item snapshots when data changes. See [reactive choice data](inputs.md#reactive-items-and-selection) and [migration](migration.md) for retained state shapes and removed APIs.

### Changing data and running work

Change signals from event handlers, the apply step of ui.Watch, or posted callbacks. Read tracked values in bindings, memos or watches; handlers use Peek or ui.Untrack. Build/content callbacks make UI and must not submit forms, start requests or mutate collections.

Run slow work in a goroutine and publish with the captured Context.Post or Window.Update. Cancel work on cleanup and reject obsolete results. ui.NewAsync provides a native alternative; [remote search](forms-data.md#remote-search-reject-stale-results) shows application-owned requests without a library query-ticket scheduler.

### Unset versus explicit values

Options of type `Optional[T]` tell the default apart from an explicit value. For example, to turn off closing that is on by default:

```go
options := nui.PopoverOptions{
    Dismissible: nui.Set(false),
}
```

`Optional[T]{}` means unset, while `nui.Set(false)` and `nui.Set(0)` mean exactly `false` and `0`. Plain `bool`, numeric, and enum fields are assigned directly. See [Unset, zero, and default values](options.md#unset-zero-and-default-values).

## Terminology

| Term | Meaning in this library |
| --- | --- |
| Part (slot) | A region of a component that can be styled on its own, such as the outer `Root`, the `Label` text, or a popup `Panel`. Available parts vary by component |
| Controlled state | A value the app owns and can change directly, such as `open *ui.Signal[bool]`, the current page, or a selected ID |
| Builder | A function called when a region or row mounts to supply content such as a body, a table cell, or other custom UI |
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

`Error` is a semantic color, so the error component is `ErrorView`; `Header` and `Footer` are part names, so the layouts are `HeaderLayout` and `FooterLayout`. Variants such as `CheckboxTri`, `RangeSlider`, `ToggleGroupMultiple`, `SelectMultiple`, `InputMenuMultiple`, `ListboxMultiple`, `SelectMenuMultiple`, `TreeMultiple`, `RangeCalendar` and `InputDateRange` are covered next to their base components.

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
