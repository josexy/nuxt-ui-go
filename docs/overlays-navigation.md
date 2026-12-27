# Overlays, menus, and navigation

Dialogs and notifications support the task at hand; tabs, pagination, and steppers organize content. Choose a component by what the interaction is for:

| What you need | Component |
| --- | --- |
| A task the user finishes before returning to the page | [Modal / Slideover](#modal-and-slideover) |
| A short hint, or extra content next to a control | [Tooltip](#tooltip), [Popover](inputs.md#popover-and-scrollarea) |
| A menu of actions, a context menu, or a notification | [DropdownMenu / ContextMenu](#dropdownmenu-and-contextmenu), [Toast](#toast) |
| Switching between content, or expanding details | [Tabs / Collapsible / Accordion](#tabs-collapsible-and-accordion) |
| A path, pages, a process, a timeline, or an error | [Navigation components](#breadcrumb-pagination-stepper-and-timeline), [Banner / ErrorView](#banner-and-errorview) |

## Shared conventions

Keep opening, selection and drafts in application signals. Mount each controlled overlay once alongside its anchor. An opening owns its local elements and focus targets. Closing can discard that state immediately.

At Full motion, overlays use native transitions. Reduced removes spatial movement and Off starts no new transition. Departing visuals are inert and hidden from assistive technology. Timing varies by platform.

### Styles and callbacks

Use Slots and the usual [override order](foundations.md#override-order). Modal, Slideover and Tooltip return no transient panel. Apply their part styles through options. User notifications run for their documented actions; app state assignments remain silent.

## Modal and Slideover

### Open an edit dialog

Modal centers a native dialog; Slideover aligns one to an edge. Both block background interaction and keep keyboard focus inside while open. With app-owned Open/Draft signals:

```go
var trigger ui.Element
nui.Button(theme, "Edit", nui.ButtonOptions{}).Ref(&trigger).
    OnClick(func() { app.Open.Set(true) })
nui.Modal(theme, app.Open, nui.ModalOptions{
    Title: "Edit project", ReturnFocus: &trigger,
}, func(inner nui.Theme) {
    nui.Input(inner, app.Draft, nui.InputOptions{Label: "Project name"})
})
```

The content and Header/Footer builders receive a Theme and run once per opening or region mount. Dialog content starts a fresh field/group scope while retaining the supplied theme, including native widgets.

| Option | Behavior |
| --- | --- |
| Dismissible | Default true; false refuses native Escape/backdrop dismissal while keeping the live content |
| CloseButton | Default true; independent of Dismissible |
| Close / CloseIcon / CloseLabel | Close button configuration; default MD/Neutral/Ghost, X and localized title-based name |
| OnClose | Once for accepted native dismissal or the component close button; not app writes |
| OnClosePrevent | Once for a refused native dismissal attempt |
| ReturnFocus | Optional `*ui.Element`; native restoration otherwise. Keep the target mounted |

Set both `Dismissible` and `CloseButton` to false to block user dismissal. A Save action can still close the dialog by writing the open signal. Refusing dismissal keeps the editor focused.

Focus normally returns to the opener. For a temporary menu item, set `ReturnFocus` to a control that stays mounted. Escape shows the return target’s ring even after a mouse opening. Clicking Close leaves it off. Reopening or unmounting cancels a pending return.

Tab stays inside the dialog. The IME and nested popups handle Escape first. To focus a field on opening, call its `Focus` method while building the content.

### Content, size, and appearance

| Option | Behavior |
| --- | --- |
| Title / Description | Native accessible name/description and default header text |
| Header / Footer | `func(Theme)` builders; Header replaces title text, Footer builds actions |
| Width / MaxHeight | Modal width defaults to 512 DIP, clamped within window margins; optional height cap |
| Overlay | Default true; false removes backdrop paint while keeping the modal barrier |
| Fullscreen | Modal fills the window without its normal corners/border |
| Transition | Default true; false starts no component enter/exit transition |

Body content scrolls within the available panel, keeping header/footer fixed. Options and theme updates preserve a mounted editor, including selection while resizing or removing a header. Header/Footer callback bodies are construction hooks; change their presence or key the intended subregion to replace content. Keep durable drafts in application signals.

### Slideover: open from an edge

Slideover uses the same native dialog scope and close/content options. Width, MaxHeight and Fullscreen are inherited fields that do not apply; use Side, Extent and Inset:

| Side | Extent |
| --- | --- |
| SideRight (default) / SideLeft | Width, 448 DIP by default |
| SideTop / SideBottom | Height; fits content when unset |

Side is a physical edge and is not swapped in RTL. Extent is constrained by the window. Inset adds a 16-density-scaled-DIP margin and rounded corners. An empty body keeps its padding. Full and Reduced use native fading at the final placement; Off/Transition=false starts no component transition. Reopening may create fresh local state.

Backdrop Background overrides affect its paint. Overlay false removes only the paint. Backdrop opacity also affects its children. Slideover has no dragging. For a bottom sheet with a resize handle and pull-down dismissal, use [Drawer](advanced.md#drawer).

## Tooltip

`Tooltip(theme, anchor, text, props)` registers passive help on a mounted anchor using TooltipBase. Text accepts a string, getter, signal or memo. Native behavior determines hover/keyboard timing, placement, warm switching and suppression after a click or Escape. Currently native tips prefer above-center and flip when needed; keyboard focus shows them without the hover delay.

| Option | Supported behavior |
| --- | --- |
| Disabled | Explicitly suppress tooltip content and its tooltip description |
| MaxWidth | Default 320 DIP; text truncates to one line |
| Kbds | Displays formatted shortcut labels; does not install shortcuts |
| Slots | Panel, Label and Trailing appearance |

For a wide row, use `TooltipAtPointer` on the anchor to keep help at the pointer's position when it appears. Passing `s.Horizontal` uses only the pointer's x coordinate and keeps the tip beside the row. Omit the axis to use both coordinates. Leaving and returning picks a new position. Keyboard focus still places help relative to the anchor.

```go
row := nui.Button(theme, "Quarterly report", nui.ButtonOptions{}).Style(s.Width(s.Fill))
row.TooltipAtPointer(s.Horizontal)
nui.Tooltip(theme, row, "Open the quarterly report", nui.TooltipOptions{})
```

Use `row.TooltipFollowsPointer(s.Horizontal)` for a tip that moves with the pointer. Keep one Tooltip mounted per anchor and bind its text and Disabled option. A disabled anchor may still show a native explanation. Set TooltipOptions.Disabled to hide it. A tooltip takes no pointer or keyboard input and unmounts with its anchor. For controlled opening or interactive content, use [Popover](inputs.md#popover-show-content-next-to-a-control).

Native hover delay is independent of animation preference.

## DropdownMenu and ContextMenu

Closing the menu returns focus to its trigger. Keyboard dismissal shows the focus ring. Clicking a closing action leaves it off. Clicking an action that stays open preserves the search caret.

### Choose the native or rich path

For plain commands use MyGo's `anchor.Menu` or `anchor.ContextMenu`. Items use OnClick handlers; system menus follow platform presentation, while `ui.Current().SetMenuPresentation(ui.PopoverMenus)` selects menus drawn in the window.

```go
anchor.Menu(func(m *ui.Menu) {
    m.Item("Duplicate").ID("duplicate").OnClick(duplicate)
    m.Item("Unavailable").Disabled(true)
    m.Submenu("Export", func(m *ui.Menu) {
        m.Item("CSV").OnClick(exportCSV)
    })
})
```

Use nui menus for filtered, virtualized action lists and component part styles. Pass immutable descriptors with IDs unique across the whole tree. Publish a replacement slice when labels, callbacks, checks or children change.

```go
// Application model, made outside the view:
open := ui.NewSignal(false)
pinned := ui.NewSignal(false)

// Inside the view:
items := ui.NewMemoFunc(func() []nui.MenuItem {
    return []nui.MenuItem{
        {ID: "pin", Label: "Pinned", Checked: nui.Set(pinned.Get()),
            Close: nui.Set(false), OnCheckedChange: pinned.Set},
        {ID: "export", Label: "Export", Children: []nui.MenuItem{
            {ID: "csv", Label: "CSV", OnSelect: exportCSV},
            {ID: "pdf", Label: "PDF", Disabled: true},
        }},
    }
}, nil)
anchor := nui.Button(theme, "Actions", nui.ButtonOptions{})
nui.DropdownMenu(theme, anchor, open, items, nui.MenuOptions{Label: "Document actions"})
// ContextMenu takes the same arguments and keeps the target's ordinary clicks.
```

ContextMenu pointer requests keep their original window point while open. Keyboard requests use MyGo’s point near the current target’s top; opening only through the application signal instead anchors to that target. Placement is chosen when opening, and native collision handling keeps content reachable.

Mount DropdownMenu once with its anchor. It owns the anchor's OnClick and registers keyboard handlers. If you unmount just the menu, the anchor reports a collapsed state and the app keeps its open signal value. Control visibility through the open signal. Passing nil creates instance state. Application writes are silent. Use OnOpenChange for user opening and dismissal.

DropdownMenu and ContextMenu inherit disabling from the supplied form theme. For an independently disabled or loading dropdown trigger, bind the same flag to `MenuOptions.Disabled`. A disabled ContextMenu leaves ordinary clicks on its target intact.

### Items, style and size

| Field | Behavior |
| --- | --- |
| ID / Label / Description / Icon | Stable identity, accessible name, supporting text and icon |
| Kind | MenuAction, MenuLabel or MenuSeparator; every kind requires an ID |
| Shortcut | Displayed key hints, split on `+`; register actual shortcuts separately |
| Avatar / Loading | Loading icon, then Icon, then Avatar; Loading alone does not disable an action |
| Disabled | Prevents activation and keyboard highlighting |
| Color | Tints text, icon and highlight |
| Checked / Radio | Explicit Checked gives checkbox/radio semantics; the app owns the checked value and radio group |
| OnCheckedChange / Close | Reports the proposed checked value once; Close=false keeps the menu open |
| Children / Content | Submenu descriptors, up to 32 levels; Content configures that level |
| Slots / Build | Per-item styling and passive custom content, built once per mounted row; no interactive controls inside Build |
| OnSelect | Leaf action, once; parents only open their submenu |

Rows use the [option style](inputs.md#option-row-appearance). The native virtual list uses a width measured from a bounded prefix of descriptors and the highlighted offscreen target, with a 128 DIP minimum; custom content should set Width or its Panel slot. Height fits measured rows, including custom Build content and headings, up to MaxHeight (320 DIP by default) and the available window space. Filtering or resizing custom content updates the height in place; longer lists scroll. This applies to DropdownMenu, ContextMenu and their submenus, including menus used by horizontal NavigationMenu. Each level builds only visible rows. Mounted rows keep their content across theme, width, size and data updates while the ID, kind and presence of children stay the same. Bind changing values in Build or change the ID to replace custom content.

Dropdown menus default to BottomStart with 8 DIP offset. ContextMenu uses native pointer/keyboard coordinates with a 2 DIP default offset; an application-only opening anchors beside the target. Subsequent native context requests can reposition an already open context menu. Changing from an application opening to a native context request may create fresh content. Submenus open outward in the writing direction. Placement and Offset apply on the next opening; same-anchor movement and bound width/height follow native layout.

### Filtering and navigation

Type a label prefix to move the highlight, including text committed by an input method. A focused editor receives the text first. Set `Filter` to show a search field. Bind `SearchTerm` to keep the query across openings. `OnSearchTermChange` reports typing, undo, redo and Escape clearing after updating the query signal. Application writes stay silent.

`FilterFields` matches case-insensitive substrings in source order. It searches the label by default and also accepts description, ID and shortcut. Set `IgnoreFilter` for app-filtered data and `Content.Filter` for submenu search. The [search worker](inputs.md#search-in-large-lists) cancels obsolete queries and stops on unmount. Pending results cannot activate.

| Input | Behavior |
| --- | --- |
| Up/Down, Home/End, typeahead | Move highlight by business ID and scroll to offscreen targets; Loop wraps at an end |
| Right/Left | Open a submenu or return to its parent, reversed in RTL. Back at the root keeps the menu open |
| Enter/Space | Activate the highlighted item. In the filter, Enter submits and Space inserts text |
| Escape | Clear a nonempty filter first, otherwise close one level |
| Tab / Shift+Tab | Close the menu and return to its trigger |
| Hover | Highlight an available item and open its submenu immediately |

Arrows and hover preserve filter focus. Keyboard opening moves focus into a submenu. Letters and spaces edit the focused filter without triggering window shortcuts or typeahead. IME composition keeps its editing keys.

## Toast

Install `ToastViewport` once in the window view, before posting notifications. Capture the window context while mounting; Toast and CloseToast are action services.

```go
c := ui.Current()
t := nui.App(nui.AppConfig{})
nui.ToastViewport(t, nui.ToastViewportOptions{})
nui.Button(t, "Save", nui.ButtonOptions{}).OnClick(func() {
    nui.Toast(c, t, nui.ToastOptions{
        ID: "saved", Title: "Saved", Description: "Your changes were saved.",
        Color: nui.Success, Action: "Undo",
        OnAction: func() { /* restore application state */ },
    })
})
```

Post from handlers, or from `c.Post` / `Window.Update` for background results. Do not post from a component body, binding or paint. Install the viewport at window scope, rather than in a transient branch.

| Option | Behavior |
| --- | --- |
| ID | Generated when empty. The same ID replaces content and restarts timing without calling the old OnClose. Replacement can rebuild the content and need not retain focus |
| Title / Description | The title uses the theme's `Highlighted` color and the description uses `Muted`. Override them with the viewport's `Label` and `Description` slots |
| Color | Sets the action button color and selects the status icon. Omit it to use the configured Toast color, which defaults to `Primary` |
| Timeout | Zero uses 5 seconds; a negative duration persists until closed |
| Action / OnAction | One action. Native dismissal calls OnClose first, then OnAction once |
| OnClose / CloseToast | Close button, timeout, Escape, action and CloseToast close once; `CloseToast(c, "")` also closes hidden queued entries |

`Success`, `Info`, `Warning` and `Error` show a colored check mark, information symbol, warning triangle and circled X respectively. `Primary`, `Secondary` and `Neutral` leave the space free for text. Use the viewport’s `Leading` slot to style the icon. The icon is decorative, so include the result in the title or description.

The native queue displays the newest three, with the newest nearest the selected screen edge. Hidden older entries keep timing and may reappear as newer ones close. Hovering the viewport or focusing a native action/close button pauses the queue's timers. Background-window behavior follows the native runtime and requires verification on the target desktop. Native notifications can appear above dialogs; choose a position that leaves controls accessible, or close a previous notice before a new modal action. The Settings example uses `CloseToast(c, "")` for this.

ToastViewport defaults to bottom-right and 384 DIP wide; it supports all six physical corner/center positions. RTL does not swap them. Width is constrained by available window width. Position, width, theme and common Slots update existing notifications without replacing their controls. Root styles the viewport. Panel, Leading, Body, Label, Description, Actions and Close style every notification. Use the viewport theme for common appearance; a post does not snapshot that theme.

Full uses a basic fade/scale transition; Reduced fades without spatial motion; Off starts no component animation and still expires notifications. Departing content is inert, and already departing native visuals may finish naturally. Toasts use native status announcements and accessible buttons; real screen readers remain unverified.

Hiding the window is not a timeout pause: native expiry can call OnClose while it is hidden. Keep the callback valid until the owning window closes; do not rely on it waiting for the next visible frame. The headless hidden-window regression checks that expiry closes once; desktop scheduling remains platform-dependent.

For multiple actions, progress or custom content, use a regular application panel.

## Tabs, Collapsible, and Accordion

### Choose a component and its state

| Component | Bound state | Default behavior |
| --- | --- | --- |
| Tabs | `*ui.Signal[string]`, the current item ID | Pill style; only the current content is built. Underline and Vertical are available |
| Collapsible | `*ui.Signal[bool]`, expanded or not | Toggles on click, Enter, or Space; native reveal at Full |
| Accordion | `*ui.Signal[[]string]`, the expanded IDs | One open item at a time, which can be closed again; Multiple allows several |

Tabs, Breadcrumb, Stepper and Timeline accept immutable item slices, signals, memos or getters. Their items use unique nonempty IDs; never key them by labels or display order. Content builders take Theme and run once per mounting.

TabItem has ID, Label, Icon, Avatar, Badge, BadgeOptions, Disabled, Content, and Slots. Icon takes precedence over Avatar. Badge is a string (`"0"` is shown) with an SM Neutral Outline badge by default.

Tabs move with Left/Right or Up/Down depending on orientation, wrapping and skipping disabled items; Left and Right swap in RTL. If the current item is removed or disabled, the selection moves to the first available one. Each panel is a focusable tab panel named after its tab, so Tab enters the panel before its controls. In Accordion, native ↑↓, Home, and End move between enabled headers, stopping at either edge.

Collapsible takes `*ui.Signal[bool]`, Accordion takes `*ui.Signal[[]string]` plus immutable item slices/signals/getters. AccordionItem.Content is `func(Theme)`; per-item Slots replace UI. Single mode shows only the first open ID without rewriting application state.

Tabs.OnChange receives the new ID, Collapsible.OnChange a bool, and Accordion.OnChange nothing (read the ID signal). They fire only for user changes, not for app assignments or corrections. Accordion keeps IDs of items that are temporarily missing, so an item reopens if its ID returns.

Disabled on Collapsible, Accordion, or an AccordionItem affects only the headers. If content with focus closes or is removed, focus returns to an available header or tab. Collapsing content stops receiving input at once. For manual tab activation and Accordion's Collapsible option, see [Sliders, tabs, and accordions](options.md#sliders-tabs-and-accordions).

### Keeping hidden content mounted

By default only open content is built. Closing may release its local controls immediately; any native exit visuals are inert. Reopening builds fresh local state, so put durable drafts in application signals. `KeepMounted: true` keeps all bodies mounted but hidden: no layout, input or accessible focus, while their signal subscriptions remain alive. The content builder runs once per mounting. Changing KeepMounted while a body is open preserves its editor. `Content: nui.Set(false)` builds no tab panels at all. Never start I/O or submit anything from content callbacks.

Collapsible and Accordion use a basic native reveal at Full. Reduced and Off show or hide immediately; already departing native visuals may finish naturally.

### Appearance

In the pill style, the active tab uses its semantic color with inverted text (Neutral uses InvertedBackground). Underline, Nuxt UI's link style, draws a baseline with an indicator line at the bottom, or on the start side when vertical. Horizontal lists fill the width.

`Indicator` styles the active pill or line, a separate surface under the trigger's content; style the trigger itself through `Trigger`. `Trailing` styles the badge. At Full motion the indicator uses native matched movement and resizing; Reduced/Off place it immediately. There are no leading or trailing list slots; put extra actions in a toolbar outside Tabs.

Accordion and Collapsible triggers have no hover background. TrailingIcon defaults to ChevronDown, and an AccordionItem's own icon takes precedence. Empty content creates no body. Nuxt UI's Collapsible takes an app-supplied trigger; Go's Label, Icon, and default header are native extensions.

## Breadcrumb, Pagination, Stepper, and Timeline

### Breadcrumb: show the current location

BreadcrumbItem has ID, Label, Icon, Avatar, Active, Disabled, OnSelect, and Slots. Items with OnSelect are links, including the last one: the pointer and Enter activate them, Space does not. Items without it are static text. When Active is unset, only the last item is active.

Color defaults to Primary. The default separator arrow is mirrored in RTL, and a custom SeparatorIcon is not. The path stays on one line and truncates long text. With `MaxItems` of 2 or more (a native extension), the middle items collapse into a non-interactive ellipsis; there is no dropdown for them.

### Pagination: control the page

Pagination binds a `*ui.Signal[int]` that starts at 1. Total is the item count and PageSize (0 or less means 10) the page size. The page stays within the available range when the app writes a page or changes the total. Only user navigation fires OnChange. Load the page's data in OnChange.

Siblings (0 or less means 2, up to 10) sets the pages shown around the current one; for an explicit 0, use `SiblingCount`. ShowEdges defaults to false. See [Pagination siblings and appearance](options.md#pagination-siblings-and-appearance).

Controls at the bounds are disabled, the ellipsis is not interactive, and the default arrows follow RTL (explicit icons do not). ActiveColor and ActiveVariant (Primary / Solid) style the current page, and other buttons default to Neutral / Outline.

### Stepper: choose a step in a process

Stepper binds the current step ID as a `*ui.Signal[string]`. StepItem has ID, Title, Description, Icon, Disabled, Slots, and Content. An unknown ID means the process has not started. Content builds the current step's body; switching steps unmounts the old one, so keep drafts in your model.

`Linear` (Optional[bool], default true) allows returning to previous steps or advancing to the next step. `nui.Set(false)` allows any available step, and CanSelect can veto a choice.

Tab initially focuses the first enabled header, even if a later step is active. On return, Tab restores the last focused header if still available. Arrow keys skip disabled headers and move focus without changing the active step. Enter, Space, or a click activates a step.

Earlier steps use the completed color and keep their icon or number. Vertical places the text beside the dot. Disabled affects only the step headers. Nuxt UI's next/prev helpers are left to your app.

### Timeline: display a timeline

TimelineItem has ID, Title, Description, Time, Icon, Color, Avatar, Slots, and Content. Timelines are vertical by default; Horizontal places the markers above the text. Time is a string your app formats.

`CurrentID` takes precedence over the zero-based `Current`; with neither, no item is active. Reverse changes which side counts as completed without reordering the data. With OnSelect, items are clickable and keyboard-focusable, but selecting does not change progress.

## Banner and ErrorView

### Banner: an in-page notice

Banner sits in the normal layout where your app puts it; it does not pin itself to the top. It takes `*ui.Signal[bool]`; false hides it. A nil signal uses local visibility, initially open. A close button appears when `open` is bound or Close options are given; `CloseButton: nui.Set(false)` hides it. To keep a banner closed across launches, store that yourself.

Color defaults to Primary. The title and Description stay on one line. Actions is a builder whose Buttons default to Neutral / XS. OnSelect receives activation of the whole banner, while inner buttons act on their own. OnClose fires once when the user closes it; application assignments are silent. Noninteractive banners use a native status region, announcing changed text once. Selectable banners use a focusable group so inner controls remain accessible.

Both components accept options values or getters. Their `Actions func(Theme)` builders run once per mounting. Presentation edits retain mounted controls. Closing Banner or hiding/replacing an actions area releases it; changing Banner selectability also remounts its action structure. Keep durable drafts in application signals.

### ErrorView: an error page

`nui.Error` is a color, so the error page is `ErrorView`. ErrorOptions has Status, Title, Description, RetryLabel, Icon, Clear, Retry, OnRetry, Actions, and Decoration.

An icon shows only when you pass Icon. The default retry button (LG Primary Solid, "Retry") appears only with OnRetry; `Clear: nui.Set(false)` hides it, and Actions replaces the whole action area. The title is a level-2 heading. To embed an ErrorView in part of a page, reduce its font sizes through parts such as `Slots[Label]`. Your app handles the error, navigation, and recovery.

## Part index

| Component | Parts |
| --- | --- |
| Tooltip | Panel, Label, Trailing (the shortcut keys) |
| Modal / Slideover | Backdrop, Panel, Header, Label, Description, Close, Body, Footer |
| Toast | ToastViewport slots include Root, Panel, Leading, Body, Label, Description, Actions and Close |
| DropdownMenu / ContextMenu | Panel, List, LoadingSlot, Header (group label), Item, Body, Leading, Label, Description, Trailing (row end), Indicator, SeparatorSlot, Editor (filter), EmptySlot |
| Tabs | Root, List, Trigger, Leading, Label, Trailing, Indicator, Body |
| Collapsible | Root, Trigger, Leading, Label, Trailing, Body |
| Accordion | Root, Item, Header, Trigger, Leading, Label, Trailing, Body |
| Breadcrumb | Root/List, Item/Trigger, Leading, Label, SeparatorSlot, Ellipsis. Parts joined by a slash are one node |
| Pagination | Root/List, Item, First, Previous, Next, Last, Ellipsis, Leading, Label |
| Stepper | Root, List, Item, Header (dot and line), Trigger (the dot), Indicator, Leading (the icon), SeparatorSlot (the line), Body (the text), Label, Description, Panel (the current body) |
| Timeline | Root, Item, Header, Indicator, SeparatorSlot, Body, DateSlot, Label, Description |
| Banner | Root, Body, Header, Leading, Label, Description, Actions, Trailing, Close |
| ErrorView | Root, Leading, StatusSlot, Label, Description, Actions |

## Examples

The Gallery's **Overlays & menus** and **Navigation & disclosure** pages show these components. The Settings example includes editing, validation, reset confirmation, Toast undo, and notification filtering. For platform and IME limitations, see [Compatibility and known limitations](compatibility.md).
