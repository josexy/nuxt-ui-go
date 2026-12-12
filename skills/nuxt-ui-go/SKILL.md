---
name: nuxt-ui-go
description: Use NuxtUI Go (github.com/josexy/nuxt-ui-go/ui, Go package `nui`), a native MyGo component library styled after Nuxt UI v4. Use it whenever Go code calls or should call `nui.*` components (Button, Input, Select, SelectMenu, InputMenu, Modal, Toast, DropdownMenu, Tabs, Form, Table, Tree, Calendar, Sidebar, CommandPalette, Chart, FileUpload, …), when building screens, forms, dialogs or data views in a MyGo desktop app with this library, when choosing between similar components, and when theming or styling parts. It has one reference per component (75) with exact Go signatures, Options and state types, pitfalls and a runnable example. Use it even for small component tasks, because the Go API differs from Nuxt UI's Vue props and slots in ways memory gets wrong.
---

# NuxtUI Go components

NuxtUI Go is a native Go library built on MyGo (`github.com/egoist/mygo`). It borrows Nuxt UI v4's component names and looks, but its API is Go: options structs (or functions returning them) instead of props, content functions instead of slots, signals the app owns instead of `v-model`, `Slots` style attributes instead of the `ui` prop, and `Optional[T]` for "unset versus explicit zero". Views run once, as in MyGo: state lives in signals, and a change updates only what reads it. Nuxt UI knowledge tells you what a component is for, not how to call it, so look up the real API before writing code.

## How to work

1. **Pick the components.** Use the [component index](#component-index) and [choosing guide](#choosing-between-similar-components) below.
2. **Read each component's reference before writing code:** `references/components/<id>.md`, for example `references/components/select-menu.md`. Each reference contains:
   - **Usage** and **Things to know**: the intended pattern and its pitfalls.
   - **API**: exact function signatures, Options and state types with field comments, and related types. Types documented in other references are named at the end of this section.
   - **Documentation excerpts**: the library documentation for the component (defaults, keyboard behavior, style parts, limits). Links go to other component references.
   - **Complete example**: a runnable program. Copy its structure: where state lives, how the component is bound, and which callbacks it uses.

   For a long reference, read Usage, Things to know and API first, then search the excerpts for the option you are using.
3. **Wire the app correctly** with `references/app-patterns.md`: window setup, signals and state ownership, reading state where it is followed, lists, handlers versus content, background work, overlays, styling, i18n and tests.
4. **Theming and per-part styling:** `references/components/theme.md` (palettes, `Tokens`, `WithComponent`, `Slots`, override order) and `references/components/app.md`.

## Setup and API compatibility

- Add the library with `go get github.com/josexy/nuxt-ui-go/ui@latest`, import it as `nui "github.com/josexy/nuxt-ui-go/ui"` together with `github.com/egoist/mygo` and `github.com/egoist/mygo/ui`, and build and run with `CGO_ENABLED=0`. A desktop graphics session is required to open windows.
- Component references describe the API without recording library or runtime versions. The app's `go.mod` determines its dependencies; confirm signatures and defaults against those dependencies with `go doc github.com/josexy/nuxt-ui-go/ui <Name>`. When a reference and `go doc` disagree, `go doc` wins.

## Rules that prevent most bugs

Every component call has the same shape: the theme, the label or bound value, then the options, as a value or as a function the component follows.

```go
saving := ui.NewSignal(false)
nui.Button(theme, "Save", func() nui.ButtonOptions {
	return nui.ButtonOptions{Color: nui.Primary, Loading: saving.Get()}
}).OnClick(func() { saving.Set(true) })
```

- **Views run once.** A view and every component run once, when their elements are made; a plain `if` or `for` in them decides once. Make changing structure with `ui.Show`, `ui.For` and `ui.DynamicOn`, and changing values with properties that take a function or a signal. Never wrap a component in `ui.Dynamic` to follow its options: pass an options function instead.
- **Theme:** call `theme := nui.App(config)` once at the top of the view, with `config` an `AppConfig`, a function returning one, or a `*ui.Signal[nui.AppConfig]` in the app model, and pass `theme` to every component. Change the configuration by setting the signal; never rebuild it in the view.
- **State:** values the user edits, open flags and selections are signals (`ui.NewSignal`, `ui.NewSignalFunc` for values `==` cannot compare) or sets (`ui.NewSet`) held in a model that outlives the view, one per window and per component instance. A signal made inside a component belongs to that instance. Each component reference gives the exact state shape.
- **Reads:** read signals and `theme.Get()` only where MyGo follows them: inside functions given to properties and options, `s.Dynamic`, `theme.Style`, memos, `ui.Watch`, and the conditions of `Show`/`For`/`DynamicOn`. A read in a view's body happens once. Handlers read with `Peek`.
- **Writes and side effects:** set signals, submit, start I/O and change collections only in handlers (`OnClick`, `OnChange`, `OnSubmit`, `OnSelect`, …) and in `ui.Watch`'s apply step. Content functions (a Modal's content, a Card's body, row builders) run once per mount and only make UI. Writing a bound signal from the app changes what the component shows without calling its callbacks.
- **Lists:** `ui.For` and every item list take a key: use unique business IDs, never indexes, filtered positions or editable labels. Items in Tabs, Accordion, Breadcrumb, Stepper, Timeline, menus and option lists need non-empty, unique IDs or values (menus: across the whole tree), or the component panics. Display labels may repeat.
- **Lifetime:** elements last as long as their component; never keep an `ui.Element` in the model or use it after its component unmounts. Take the window's services from `ui.Current()` while a component is made and capture that Context in its handlers and goroutines; never store it in a model shared by windows.
- **Background work:** run slow work in a goroutine started from a handler or `ui.Watch`, publish its result with `c.Post(func() { … })` (or `window.Update`), cancel it with `ui.OnCleanup`, and drop stale results with a ticket or sequence number. Form has `FormState.BeginAsync`/`CompleteAsync`. CommandPalette accepts application-owned `CommandResults` signals; request cancellation and generation checks belong to the app.
- **Unset versus zero:** `Optional[T]` fields distinguish "use the default" (omit the field) from an explicit value (`nui.Set(false)`, `nui.Set(0)`). Check the field's type in the reference. Writing `Dismissible: false` does not compile, and leaving an Optional unset keeps the default (often `true`). A zero `nui.XOptions{}` means "no options"; `nil` does not compile.
- **Overlays** take an opening signal. Mount Modal, Slideover, Drawer, Popover and menus once so MyGo can restore focus and manage closing transitions. Keep drafts in app signals. Mount one `nui.ToastViewport` per window.
- **Styling parts:** `Slots` maps a part (`nui.Root`, `nui.Label`, …) to a MyGo style attribute, on an instance (`Decoration: nui.Decoration{Slots: …}`) or for every component of a kind (`theme.WithComponent`). A constant slot style wins in every state; a slot style that changes (a function, `s.When`, `s.Dynamic`, `theme.Style`) applies at rest only, so give a state its value in the slot (`s.Hover(…)`) when it must win there. Slots never remove a part's role, name or keyboard handling.
- **Icons and accessibility:** icons come from `github.com/josexy/nuxt-ui-go/icons/lucide` (`lucide.Check()`). An icon-only button without `AccessibleLabel` panics, and avatar-only buttons need one too. Keep `Label` set even on items with custom content, so search and assistive technology still work.
- **Text:** the library translates its own messages (Clear, Close, empty states, …) in `en` and `zh-Hans` once the app calls `mygo.App.SetLanguages(nui.SupportedLocales()...)`, and a language change translates them in place. Text the app passes in (Label, Title, Placeholder, …) is shown as is; a label the app's catalog said is translated again in place.
- **Sizes** are in DIP. Colors and spacing come from the theme. Do not hard-code pixel scaling or light/dark colors; style app elements from the tokens with `theme.Style(func(t nui.Tokens) s.Attr { … })`.
- **Motion** has three levels: Full, Reduced and Off. Reduced motion (the system setting or `Tokens.Motion.Reduce`) stops only movement; fades, color transitions and spinners keep playing. To turn nui's animation off, set `DisableAnimations` in the configuration (it can change at runtime without losing state). Components already follow these levels, so do not add your own reduced-motion checks around them. See "Motion levels" in `references/components/theme.md`.
- **Tests** with `ui.NewTester(func() { … }, w, h)` run the view once. Set signals, call `tt.Frame()`, and check `tt.Stats().Made` for newly created elements. Check `tt.Untracked()`, `tt.OwnedWrites()` and `tt.StaticEffects()` for lifecycle mistakes. After unmounting a component, check `tt.DisposedMemos()` for continued use of its memos.

## Component index

Reference file: `references/components/<id>.md`, where the id is the component name in kebab case.

| Category | Components → reference id |
| --- | --- |
| Themes and basics | App `app` · Theme, palettes, styling `theme` · Container `container` · Main `main` · Icon `icon` · Button `button` · Toggle `toggle` · ToggleGroup `toggle-group` · Link `link` · Badge `badge` · Card `card` · Alert `alert` · Avatar `avatar` · AvatarGroup `avatar-group` · Chip `chip` · Separator `separator` · Kbd `kbd` · Skeleton `skeleton` · Progress `progress` · ProgressGroup `progress-group` · Empty `empty` · User `user` |
| Inputs and selection | Input `input` · Textarea `textarea` · FormField `form-field` · FieldGroup `field-group` · Checkbox `checkbox` · Switch `switch` · CheckboxGroup `checkbox-group` · RadioGroup `radio-group` · Slider `slider` · Select `select` · InputMenu `input-menu` · Popover `popover` · ScrollArea `scroll-area` |
| Overlays and navigation | Tooltip `tooltip` · Modal `modal` · Slideover `slideover` · Toast `toast` · DropdownMenu `dropdown-menu` · ContextMenu `context-menu` · Tabs `tabs` · Collapsible `collapsible` · Accordion `accordion` · Breadcrumb `breadcrumb` · Pagination `pagination` · Stepper `stepper` · Timeline `timeline` · Banner `banner` · ErrorView `error` |
| Forms and data | Form `form` · InputNumber `input-number` · InputTags `input-tags` · PinInput `pin-input` · InputRating `input-rating` · Listbox `listbox` · SelectMenu `select-menu` · Calendar `calendar` · InputDate `input-date` · InputTime `input-time` · ColorPicker `color-picker` · Table `table` · Tree `tree` |
| Advanced and layout | CommandPalette `command-palette` · NavigationMenu `navigation-menu` · Drawer `drawer` · FileUpload `file-upload` · Chart `chart` · Carousel `carousel` · Marquee `marquee` · Splitter `splitter` · Sidebar `sidebar` · HeaderLayout `header` · FooterLayout `footer` · FooterColumns `footer-columns` |

Functions documented inside another component's reference: `CheckboxTri` → `checkbox`, `RangeSlider` → `slider`, `ToggleGroupMultiple` → `toggle-group`, `SelectMultiple` → `select`, `InputMenuMultiple` and `SearchSelect` → `input-menu`, `ListboxMultiple` → `listbox`, `SelectMenuMultiple` → `select-menu`, `TreeMultiple` → `tree`, `RangeCalendar` → `calendar`, `InputDateRange` → `input-date`, `ToastViewport` and `CloseToast` → `toast`, `ParseNumber` → `input-number`, `AddTags` → `input-tags`, `Initials` → `avatar`, `FormatKey` → `kbd`, `Themed` and `SupportedLocales` → `app`, palettes, `Tokens`, `NewTokens`, `Fixed` and `Theme.Derive` → `theme`.

## Choosing between similar components

| Need | Use |
| --- | --- |
| Pick one or several values from a list after clicking | `select` (`Select` for one value, `SelectMultiple` for several) |
| Type with suggestions, or accept free text | `input-menu` |
| A trigger with a search field in the popup, for large or async lists | `select-menu` (builds on `listbox`) |
| An always-visible selectable list | `listbox` |
| A single on/off value | `checkbox` or `switch`. Tri-state: `CheckboxTri` in `checkbox` |
| A pressable on/off button | `toggle` (`ToggleButtonOptions`, separate from Checkbox/Switch's `ToggleOptions`) |
| A group of single or multiple toggle buttons | `toggle-group` (`ToggleGroup` for one value, `ToggleGroupMultiple` for several) |
| Several values from visible options, or exactly one | `checkbox-group`, `radio-group` |
| Numbers, ranges, stars, codes, tags | `input-number`, `slider` (`RangeSlider`), `input-rating`, `pin-input`, `input-tags` |
| Dates and times | Browse dates or choose a range in `calendar`. Open a picker in `input-date`. Edit time segments in `input-time` |
| Label, help text and error for a control; validation and submission | `form-field` around each control, `form` around the set |
| Visually join controls (an input plus a button) | `field-group` |
| Blocking dialog / side panel / bottom sheet with a draggable handle | `modal` / `slideover` / `drawer` |
| Content anchored to a control / hover hint | `popover` / `tooltip` |
| Action menu from a button / right-click menu / Ctrl+K command search | `dropdown-menu` / `context-menu` / `command-palette` |
| Transient notice / inline message / page-wide bar / error page / nothing to show | `toast` / `alert` / `banner` / `error` / `empty` |
| Switch between views / one expandable region / expandable list | `tabs` / `collapsible` / `accordion` |
| App navigation and its frame | `navigation-menu` inside `sidebar`; `header`, `footer`, `footer-columns`; two resizable panes: `splitter` |
| Location, pages, steps, history | `breadcrumb`, `pagination`, `stepper`, `timeline` |
| Rows and columns / hierarchy / charts | `table` / `tree` / `chart` |

Some Nuxt UI features have no native equivalent: the web mega menu, CSS breakpoints, DOM slots, NuxtLink, and the Page, Dashboard, AI Chat, Editor, Content, color mode and LocaleSelect components. Call the theme and language APIs directly, build the rest from the components above, and do not invent options for them.
