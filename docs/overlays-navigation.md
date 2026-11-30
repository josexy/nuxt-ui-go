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

### Open state and stable IDs

Your app stores whether an overlay is open, the current selection, and other state. Call `c.Key(...)` before each instance, and never keep the Elements and parts of a build. A zero Element returned on close means there is no panel.

**Keep calling overlay components while they are closed**, so they can finish exit animations, clean up, and restore focus. Do not wrap the whole call in `if open`.

Item IDs must be non-empty and unique, or the component panics: within their list for Tabs, Accordion, Breadcrumb, Stepper, and Timeline, and across the whole tree for menus. Labels can repeat. Required state pointers must not be nil, except Banner's, where nil means "always shown".

### Styles and callbacks

Most components return a `ui.Element`; Toast returns the notification ID. Styles follow the usual [override order](foundations.md#override-order). Each component's parts are listed in the [part index](#part-index). Use click and selection callbacks for business actions, never Style.

## Modal and Slideover

### Open an edit dialog

Modal appears in the center and Slideover slides in from an edge. Both are modal: the window behind cannot be used while they are open.

```go
// state stores EditOpen, Draft, and EditTrigger (a ui.Handle) per window.
edit := nui.Button(c, t, "Edit", nui.ButtonOptions{}).
    Bind(&state.EditTrigger).
    OnClick(func() { state.EditOpen = true })
nui.Tooltip(c, t, edit, "Edit the current profile", nui.TooltipOptions{})

// Call this on every build, including when EditOpen is false.
nui.ModalWithOptions(c.Key("edit"), t, &state.EditOpen, nui.ModalOptions{
    Title: "Edit profile",
    Description: "Changes apply only after you save.",
    ReturnFocus: &state.EditTrigger,
    Footer: func(c *ui.Context, inner nui.Theme) {
        nui.Button(c, inner, "Done", nui.ButtonOptions{}).
            OnClick(func() { state.EditOpen = false })
    },
}, func(inner nui.Theme) {
    nui.Input(c, inner, &state.Draft, nui.InputOptions{Label: "Name"})
})
```

Save the data in the app's Done action. For a simple dialog, `Modal(c, t, &open, title, body)` is enough.

### Closing and focus

| ModalOptions | Behavior |
| --- | --- |
| Dismissible | Optional[bool], default true. False blocks closing by overlay click and Escape |
| CloseButton / CloseLabel | Show or hide the close button, and name it |
| Close / CloseIcon | The close button's ButtonOptions (MD, Neutral, Ghost) and icon (X) |
| OnClose | Called once when the user closes the dialog, not when the app sets open to false |
| OnClosePrevent | Called once when Dismissible=false blocks Escape or an outside click |
| ReturnFocus | The Handle that receives focus after closing |

Dismissible does not affect the close button: to stop the user from closing the dialog, set both Dismissible and CloseButton to `nui.Set(false)`. When a menu item opens a dialog, point ReturnFocus at the menu's trigger, because the item unmounts with the menu.

Tab is trapped in the dialog, and an inner Select or Popover handles Escape first. The first focusable control receives focus, usually the close button; to focus a field instead, focus its Handle in the action that opens the dialog.

### Content, size, and appearance

| Option | Behavior |
| --- | --- |
| Title / Description | The dialog's name and description, shown in the default header |
| Header / Footer | `func(*ui.Context, Theme)`. Header replaces the title area (the close button stays); Footer builds the right-aligned action area |
| Width / MaxHeight | Optional[float32]. Width defaults to 512 DIP; the panel stays 32 DIP narrower and 64 DIP shorter than the window |
| Overlay | Default true; false hides only the overlay color, and focus is still trapped |
| Fullscreen | Fills the window without corners or border. Modal only |
| Transition | Optional[bool], default true; false skips the animation |

The body scrolls while the header and footer stay in place. Regions without content are not created. Header, body, and footer keep their identities, so removing the header or toggling Fullscreen keeps focus and selection in a body editor. Closing unmounts the content, so keep drafts in your model.

The panel fades in from 95% scale over 200 ms with its overlay (only a fade under reduced motion, nothing at Off). Closing fades panel and overlay out together; unlike Nuxt UI, the panel does not scale out, because MyGo's dialog holds the panel inside its overlay. As the dialog closes, the window behind takes input and focus returns at once.

### Slideover: open from an edge

Slideover reuses Modal's title, body, footer, and close options; Width, MaxHeight, and Fullscreen do not apply. Side and Extent set its position and size:

| Side | Extent and its default |
| --- | --- |
| SideRight (default) / SideLeft | Width, 448 DIP |
| SideTop / SideBottom | Height; fits the content when unset |

Extent is limited to the window. Side is a physical edge and is not swapped in RTL, and there is no small-screen full-width rule. `Inset: true` adds a 16 DIP margin and rounded corners. Slideover always creates a padded body, even with nil content.

The panel slides over 200 ms; under reduced motion it fades in place, and at Off or with `Transition: nui.Set(false)` it changes at once. As it closes, the window behind takes input and focus returns at once, while the leaving panel keeps its scroll position and local state until it is gone. Drawer and the narrow-window Sidebar leave the same way.

A Backdrop Background override fades in and out too. To hide only the overlay, use `Overlay: nui.Set(false)` or a transparent background, not Backdrop opacity, which also affects the panel. Slideover cannot be resized by dragging; for a draggable bottom sheet, use [Drawer](advanced.md#drawer).

## Tooltip

`Tooltip(c, t, anchor, text, options)` shows a short, non-interactive hint on hover and keyboard focus, and appends its text and Kbds to the anchor's description. Kbds only display shortcuts.

| Behavior | Default |
| --- | --- |
| Position | Below the anchor, centered, 8 DIP away; set with Placement and Offset |
| MaxWidth | 320 DIP; longer text is truncated to one line |
| Hover delay | 600 ms (MyGo's default; Nuxt UI uses 700 ms), with a 400 ms window in which the next tooltip appears at once |
| Keyboard focus | Shows at once |

`DelayDuration` is an `Optional[time.Duration]`; `nui.Set(time.Duration(0))` shows the tooltip immediately. It hides when the pointer leaves, the anchor is clicked, the user presses outside, or Escape is pressed, and when it is Disabled, the anchor is invalid or disabled, or there is no text or Kbds. Open can bind the state; when the app sets it to false, the tooltip does not reopen just because the pointer is still on the anchor.

The tooltip takes no pointer input or focus and has no arrow or arbitrary content. For multiline or clickable content, use Popover. Kbds are always shown; leave room for them in MaxWidth, since only the text is truncated.

## DropdownMenu and ContextMenu

### Choose the native or rich path

For plain commands, MyGo's `anchor.Menu` and `anchor.ContextMenu` are enough. They look like the platform's menus and support disabled and checked items, shortcut labels, and submenus:

```go
anchor.Menu(func(m *ui.Menu) {
    if m.Item("Duplicate").ID("duplicate").Chosen() {
        state.Duplicate()
    }
    m.Item("Unavailable").Disabled(true)
})
// For the same commands on secondary click or Shift+F10:
// anchor.ContextMenu(buildCommands)
```

Use DropdownMenu or ContextMenu for filtering, an app-controlled open state, custom row content, or part styles.

### Create an action menu

DropdownMenu opens from a button. ContextMenu opens from a focusable area with a right-click, the Menu key, or Shift+F10.

```go
// In app setup. Submit again whenever an item changes, as Pin does.
var submit func()
submit = func() {
    state.Menu.SetItems([]nui.MenuItem{
        {ID: "pin", Label: "Pin", Checked: nui.Set(state.Pinned),
            OnSelect: func() { state.Pinned = !state.Pinned; submit() }},
        {ID: "export", Label: "Export", Children: []nui.MenuItem{
            {ID: "csv", Label: "CSV", OnSelect: state.ExportCSV},
            {ID: "pdf", Label: "PDF", Disabled: true},
        }},
    })
}
submit()

// In the view:
anchor := nui.Button(c, t, "Actions", nui.ButtonOptions{})
nui.DropdownMenu(c.Key("actions"), t, anchor, &state.Menu,
    nui.MenuOptions{Label: "Document actions"})
```

Submit items with `MenuState.SetItems` during setup and whenever a label, state, structure, or callback changes (see [Submitted data and SelectionState](inputs.md#submitted-data-and-selectionstate)). Keep one MenuState per window and trigger; your app can read and write `Open`.

A ContextMenu opens at the pointer position in window coordinates; another right-click only moves it. The Menu key and Shift+F10 open it at the target's bottom-left corner.

### Menu items

| MenuItem field | Behavior |
| --- | --- |
| ID / Label / Description / Icon | Identity (unique across the tree), name, description, and icon |
| Kind | MenuAction (default), MenuLabel, or MenuSeparator; labels and separators need IDs too |
| Shortcut | Shown at the row's end, split on `+` into keys; not registered |
| Avatar / Loading | Loading, then Icon, then Avatar. Loading does not disable the item |
| Disabled | Prevents focus and activation |
| Color | A non-Neutral color tints the text, icon, and highlight |
| Checked / Radio | An explicitly set Checked gives checkbox semantics. Radio, a native extension, is used together with Checked; your app keeps the group mutually exclusive |
| OnCheckedChange / Close | A checked leaf reports its new value once. `Close: nui.Set(false)` keeps the menu open |
| Children / Content | A submenu, up to 32 levels; Content overrides its size, position, looping, filtering, and parts |
| UI / Build | Per-item parts, and custom row content (Label is still required; do not embed inputs or buttons) |
| OnSelect | A leaf closes the menu, returns focus to the trigger, then reports the selection. A parent only opens its submenu |

Menus use the [option row style](inputs.md#option-row-appearance). Width follows the visible rows (at least 128 DIP), so set Width for a fixed width. MaxHeight defaults to 320 DIP, and a menu never extends past the window, so every item can be reached by scrolling. DropdownMenu opens at BottomStart with an 8 DIP offset and ContextMenu at RightStart with 2 DIP; submenus open outward in the reading direction.

Each open level is virtualized: Build and Style run only for visible rows, so they must not perform actions.

### Filtering and controlled state

`Filter: true` shows a search Input that receives focus when the menu opens. SearchTerm can bind a persistent string; otherwise `MenuState.Query` is used. FilterFields defaults to label and also accepts `description`, `id`, and `shortcut`. Matching is a case-insensitive substring match in the original order; IgnoreFilter shows the items as passed so your app can filter. Submenus filter only with their own `Content.Filter`. For background filtering, see [Search in large lists](inputs.md#search-in-large-lists).

In the filter input, Escape first clears the query and then closes one level at a time, Enter activates the highlighted or first result, and Up and Down move focus into the results. (Nuxt UI keeps focus in the input with aria-activedescendant.) OnSearchTermChange reports user edits only.

Disabled closes the menu. DropdownMenu also disables its trigger; ContextMenu leaves the target's own input alone. OnOpenChange reports only root open and close changes caused by the user.

### Keyboard and pointer

| Action | Behavior |
| --- | --- |
| ↑↓ / Home / End | Move among available items; Loop (default false) wraps around |
| → / ← | Open a submenu / return to the parent; swapped in RTL |
| Enter / Space | Activate the current item |
| Escape | Close the current level; closing the root restores focus to the anchor |
| Tab / Shift+Tab | Close the menu and continue the normal focus order |
| Typing | Case-insensitive prefix search; repeating a letter cycles matches |

Hovering an item for 180 ms opens its submenu. There is no diagonal pointer tolerance and no touch long-press, because MyGo input does not distinguish touch from mouse; provide a menu button or set `MenuState.Open` instead.

DropdownMenu adds an OnClick to the anchor without replacing its existing callback, so do not also toggle `Open` there. ContextMenu takes over the target's HandleInput. Menus are non-modal: an outside click closes the menu and still reaches its target.

## Toast

### Add a notification area and post notifications

Build one ToastViewport per window and call Toast from user actions:

```go
t := nui.App(c, config)
// Put this before other overlays so modal overlays can cover notifications.
nui.ToastViewport(c, t, nui.ToastViewportOptions{})
nui.Button(c, t, "Save", nui.ButtonOptions{}).OnClick(func() {
    previous := state.Value
    state.Value = state.Draft
    nui.Toast(c, t, nui.ToastOptions{
        ID: "saved",
        Title: "Saved",
        Color: nui.Success,
        Action: "Undo",
        OnAction: func() { state.Value = previous },
    })
})
```

**Never call Toast unconditionally in the view**, or every rebuild posts a notification. For background results, write them to the model through `Window.Update`, then post from a UI action or controlled event.

### IDs, duration, and actions

| Option | Behavior |
| --- | --- |
| ID | Generated when empty. Posting an existing ID replaces that toast entirely (unset fields return to defaults) and restarts its timer, without calling the old OnClose |
| Timeout | 5 seconds; negative makes the toast persistent |
| Action / OnAction | One action that closes the toast |
| Actions | Several ToastActionOptions (XS Solid buttons in the toast's color). Each closes the toast unless it sets `Close: nui.Set(false)`. Give them stable IDs if they change |
| Close / CloseOptions / CloseIcon | `Close: nui.Set(false)` hides the close button; the others configure it |
| Avatar / Icon | Avatar takes precedence. No status icon is added automatically |
| Progress / ProgressOptions | The countdown bar; `Progress: nui.Set(false)` hides it |
| OnClose / CloseToast | The close button, the timeout, and `CloseToast` call OnClose; `CloseToast(c, "")` closes all |

Actions sit below the body; `Orientation: nui.Set(nui.Horizontal)` places them beside it. `UI[Actions]` styles the action container; style each button through its ButtonOptions.UI. The queue keeps the callbacks and each action's ButtonOptions.Style, so they must capture only model data and services, never Elements, parts, or Contexts.

Each toast keeps a copy of the theme and options from when it was posted. To update a visible toast, post it again with the same ID.

### Position, pausing, and limits

ToastViewport defaults to the bottom right and 384 DIP wide; it also supports bottom left and center, and the three top positions. Positions are physical and are not swapped in RTL. The newest toast is nearest the screen edge.

`Limit` accepts 1–3 (default 3): at most 3 toasts show, and older ones keep counting down in the queue and can reappear when newer ones close. Nuxt UI instead defaults to 5 and discards the oldest.

The timer pauses while the pointer is over the notifications, or while focus is in a toast and the window has focus. It keeps running while the window is in the background. A window out of sight draws no frames, so a toast that expires meanwhile closes, and runs OnClose, when the window shows again. Under reduced motion and at Off the countdown bar moves in 250 ms steps. Toasts fade and slide in over 200 ms (fade only under reduced motion, nothing at Off).

Toasts use RoleStatus, and their buttons are keyboard accessible; real screen reader announcements are unverified. There is no duplicate pulse, collapsed stacking, swipe to dismiss, or arbitrary content slot.

## Tabs, Collapsible, and Accordion

### Choose a component and its state

| Component | Bound state | Default behavior |
| --- | --- | --- |
| Tabs | `*string`, the current item ID | Pill style; only the current content is built. Underline and Vertical are available |
| Collapsible | `*bool`, expanded or not | Toggles on click, Enter, or Space; animates over 200 ms |
| Accordion | `*[]string`, the expanded IDs | One open item at a time, which can be closed again; Multiple allows several |

TabItem has ID, Label, Icon, Avatar, Badge, BadgeOptions, Disabled, Content, and UI. Icon takes precedence over Avatar. Badge is a string (`"0"` is shown) with an SM Neutral Outline badge by default.

Tabs move with Left/Right or Up/Down depending on orientation, wrapping and skipping disabled items; Left and Right swap in RTL. If the current item is removed or disabled, the selection moves to the first available one. Each panel is a focusable tab panel named after its tab, so Tab enters the panel before its controls. In Accordion, ↑↓, Home, and End move between headers.

Tabs.OnChange receives the new ID, Collapsible.OnChange a bool, and Accordion.OnChange nothing (read the ID list). They fire only for user changes, not for app assignments or corrections. Accordion keeps IDs of items that are temporarily missing, so an item reopens if its ID returns.

Disabled on Collapsible, Accordion, or an AccordionItem affects only the headers. If content with focus closes or is removed, focus returns to an available header or tab. Collapsing content stops receiving input at once. For manual tab activation and Accordion's Collapsible option, see [Sliders, tabs, and accordions](options.md#sliders-tabs-and-accordions).

### Keeping hidden content mounted

By default only the active tab's content is built, and collapsed content unmounts after its animation, which loses local editor state such as selection and undo history. `KeepMounted: true` keeps all content mounted but hidden: hidden content takes no part in layout or focus, but its callbacks still run. `Content: nui.Set(false)` builds no tab panels at all. Never start I/O or submit anything from content callbacks.

Under reduced motion, height changes complete at once. The default animation uses MyGo's 200 ms interpolation rather than Nuxt UI's CSS animation.

### Appearance

In the pill style, the active tab uses its semantic color with inverted text (Neutral uses InvertedBackground). Underline, Nuxt UI's link style, draws a baseline with an indicator line at the bottom, or on the start side when vertical. Horizontal lists fill the width.

`Indicator` styles the active pill or line, a separate surface under the trigger's content; style the trigger itself through `Trigger`. `Trailing` styles the badge. At Full motion the indicator slides between triggers over 200 ms, with the labels changing color in step; otherwise it moves at once. There are no leading or trailing list slots; put extra actions in a toolbar outside Tabs.

Accordion and Collapsible triggers have no hover background. TrailingIcon defaults to ChevronDown, and an AccordionItem's own icon takes precedence. Empty content creates no body. Nuxt UI's Collapsible takes an app-supplied trigger; Go's Label, Icon, and default header are native extensions.

## Breadcrumb, Pagination, Stepper, and Timeline

### Breadcrumb: show the current location

BreadcrumbItem has ID, Label, Icon, Avatar, Active, Disabled, OnSelect, and UI. Items with OnSelect are links, including the last one: the pointer and Enter activate them, Space does not. Items without it are static text. When Active is unset, only the last item is active.

Color defaults to Primary. The default separator arrow is mirrored in RTL, and a custom SeparatorIcon is not. The path stays on one line and truncates long text. With `MaxItems` of 2 or more (a native extension), the middle items collapse into a non-interactive ellipsis; there is no dropdown for them.

### Pagination: control the page

Pagination binds an `*int` that starts at 1. Total is the item count and PageSize (0 or less means 10) the page size. When the total shrinks, the page is clamped without firing OnChange, which fires only when the user changes the page. Load the page's data in OnChange.

Siblings (0 or less means 2, up to 10) sets the pages shown around the current one; for an explicit 0, use `SiblingCount`. ShowEdges defaults to false. See [Pagination siblings and appearance](options.md#pagination-siblings-and-appearance).

Controls at the bounds are disabled, the ellipsis is not interactive, and the default arrows follow RTL (explicit icons do not). ActiveColor and ActiveVariant (Primary / Solid) style the current page, and other buttons default to Neutral / Outline.

### Stepper: choose a step in a process

Stepper binds the current step ID as a `*string`. StepItem has ID, Title, Description, Icon, Disabled, UI, and Content. An unknown ID means the process has not started. Content builds the current step's body; switching steps unmounts the old one, so keep drafts in your model.

`Linear` (Optional[bool], default true) allows moving only to an adjacent step; `nui.Set(false)` allows any available step, and CanSelect can veto a choice. Arrow keys move focus; Enter, Space, or a click activates. The component does not skip disabled steps automatically.

Earlier steps use the completed color and keep their icon or number. Vertical places the text beside the dot. Disabled affects only the step headers. Nuxt UI's next/prev helpers are left to your app.

### Timeline: display a timeline

TimelineItem has ID, Title, Description, Time, Icon, Color, Avatar, UI, and Content. Timelines are vertical by default; Horizontal places the markers above the text. Time is a string your app formats.

`CurrentID` takes precedence over the zero-based `Current`; with neither, no item is active. Reverse changes which side counts as completed without reordering the data. With OnSelect, items are clickable and keyboard-focusable, but selecting does not change progress.

## Banner and ErrorView

### Banner: an in-page notice

Banner sits in the normal layout where your app puts it; it does not pin itself to the top. `open=false` hides it, and a nil pointer means always shown. A close button appears when `open` is bound or Close options are given; `CloseButton: nui.Set(false)` hides it. To keep a banner closed across launches, store that yourself.

Color defaults to Primary. The title and Description stay on one line. Actions is a builder whose Buttons default to Neutral / XS. OnSelect receives activation of the whole banner, while inner buttons act on their own. OnClose fires once when the user closes it.

### ErrorView: an error page

`nui.Error` is a color, so the error page is `ErrorView`. ErrorOptions has Status, Title, Description, RetryLabel, Icon, Clear, Retry, OnRetry, Actions, and Decoration.

An icon shows only when you pass Icon. The default retry button (LG Primary Solid, "Retry") appears only with OnRetry; `Clear: nui.Set(false)` hides it, and Actions replaces the whole action area. The title is a level-2 heading. To embed an ErrorView in part of a page, reduce its font sizes through parts such as `UI[Label]`. Your app handles the error, navigation, and recovery.

## Part index

| Component | Parts |
| --- | --- |
| Tooltip | Panel, Label, Trailing (the shortcut keys) |
| Modal / Slideover | Backdrop, Panel, Header, Label, Description, Close, Body, Footer |
| Toast | Root (viewport only), Panel, Body, Leading, Label, Description, Actions, Close. ProgressOptions.UI uses Progress's parts |
| DropdownMenu / ContextMenu | Panel, Header (group label), Item, Body, Leading, Label, Description, Trailing (row end), Indicator, SeparatorSlot, Editor (filter), EmptySlot |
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
