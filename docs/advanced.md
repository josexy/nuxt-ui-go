# Advanced interaction, charts, and layout

This page covers command search, app sidebars, bottom sheets, file selection, charts, and resizable layouts. State is stored per window; each section says where to set up data and start background work.

| What you want to build | Where to look |
| --- | --- |
| Command search opened with a shortcut | [CommandPalette](#commandpalette) |
| App navigation, a resizable sidebar, or navigation for narrow windows | [NavigationMenu and Sidebar](#navigationmenu-and-sidebar) |
| A controlled bottom sheet, or file selection and upload status | [Drawer](#drawer), [FileUpload](#fileupload-and-resource-ownership) |
| Charts or rotating content | [Chart](#chart), [Carousel and Marquee](#carousel-and-marquee) |
| Split panes, page headers and footers, and footer links | [Layout components](#splitter-headerlayout-footerlayout-and-footercolumns) |

Styles follow the usual [override order](foundations.md#override-order), and each component's state and parts are in the [state and part index](#state-and-part-index).

## CommandPalette

### Bind commands and the palette

Keep opening and query signals in the application. Actions are immutable data with unique, non-empty IDs across the whole hierarchy (up to 32 levels). Publish a new slice when they change. The component stays mounted while closed for its shortcuts; the native dialog and its search worker are released on close.

```go
open, query := ui.NewSignal(false), ui.NewSignal("")
actions := []nui.CommandAction{{ID: "save", Label: "Save workspace",
    Group: "Workspace", Key: ui.KeyS, Mods: ui.Ctrl, Shortcut: "Ctrl S",
    OnSelect: save}}
nui.CommandPalette(theme, open, query, actions, nui.CommandPaletteOptions{
    Title: "Workspace commands",
})
```

Use one palette per window. You can pass actions as a signal or getter and options as a getter.

- `Ctrl+K` toggles the palette. Configure it with `ShortcutKey`, `ShortcutMods` or `DisableShortcut`.
- Set an action’s `Key` and `Mods` to register its shortcut. `Shortcut` and `Kbds` only display hints. Shortcuts use local actions even when the palette is closed or showing external results.
- Single letters type into a focused editor. They can trigger shortcuts when a button has focus. To run a command while typing, choose an unclaimed `Ctrl` or `Command` combination.

### Search, navigation and activation

| Option or behavior | Description |
| --- | --- |
| FilterFields | Searches label, description, suffix and keywords by default; case-insensitive fuzzy subsequences favor contiguous and word-start matches |
| SearchExecution | Shared choice-search policy: Auto uses a worker above 2,048 candidates; Immediate runs synchronously; Background always uses a worker |
| SearchDelay / IgnoreFilter | Delay local query edits / skip local matching; first search and source or filtering configuration replacement run immediately |
| Limit | 200 by default, capped at 1,000; only visible result rows are built |
| Groups / PreserveGroupOrder | Group results by ranked first occurrence, or preserve the source's group order |
| Children / Back | Enter a nested level; a back button or Backspace on an empty query returns |
| OnParentChange | Reports the parent ID, or empty at the root, including pruning a level removed by local data publication |

Search and style changes preserve the draft and focus. When results for a typed query arrive, the first enabled match is highlighted, including after a search delay or background search. Updating a local parent with the same ID refreshes its title and placeholder in the open level. Use the arrows, Home or End to highlight a result and Enter to run it. During composition the IME handles editing keys first. Hiding `SearchInput` moves focus to the list. Disabling the palette blocks editing, results and shortcuts. Closing keeps the current level until unmount. Search does not support pinyin, segmentation or accent folding.

OnSelectEvent can cancel a leaf command. An action's handler takes precedence over the root handler. A successful activation closes by default and calls the action's OnSelect and the root OnSelect exactly once. CloseOnSelect false keeps the palette open. Changes made by the cancellation handler invalidate the old activation. Repeated activation while open still reports each execution. App assignments and presentation changes are silent. Undo and redo report each changed query through OnSearchTermChange. Use `ui.Watch` on the query signal to include app writes.

### Application-owned remote results

Set `Options.Results` to a `*ui.Signal[nui.CommandResults]`:

```go
results.Set(nui.CommandResults{Query: query.Peek(), Parent: parent,
    Pending: true})
// After your request finishes, publish on the UI thread only if still current:
results.Set(nui.CommandResults{Query: requestedQuery, Parent: requestedParent,
    Items: fetchedActions}) // or Error: "Search unavailable"
```

The library rejects activation while Pending, Error is non-empty, or Query/Parent differs from the current inputs. The application filters these results, cancels obsolete work and rejects old generations **including requests for the same query**. It also cancels on close and unmount. [The standalone remote-search example](../examples/command-search/main.go) demonstrates captured Context.Post, context cancellation, generation checks and cleanup; its tests deliberately deliver canceled requests.

While a query is pending, previous rows remain visible but inactive. An empty message appears only after the search settles. Local source replacement and level changes clear the old view. Results, errors and empty content fit their measured height up to 280 DIP; longer results scroll. The Panel slot can override this limit or request a fixed height. Loading only adds an editor spinner and does not block ready results. The searching status is visually hidden; errors are visible. Both announce once on appearance/change while exposed. Actual screen-reader output remains platform-dependent.

Root styles the dialog panel; Editor, BackSlot and Panel style the editor, return button and result region. List, Label, Item, Body, ItemLeadingSlot, ItemLabelSlot, ItemLabelPrefixSlot, ItemLabelSuffixSlot, Description, ItemTrailingSlot, Indicator and EmptySlot style the command list. Per-action Slots override corresponding row parts. Modal.Slots configures the other dialog parts. Use SearchInputOptions for input adornments; there is no separate list loading view.

## NavigationMenu and Sidebar

### What navigation and layout each handle

`NavigationMenu(theme, active, expanded, items, options)` binds the active ID to `*ui.Signal[string]` and vertical expansion to `*ui.Set[string]` (nil uses instance-local expansion). It accepts immutable item snapshots, signals or getters and Options values/getters. Sidebar provides the frame: title, description, actions, a scrolling body, a footer, and a collapse button. Your app stores the active ID and switches pages in `OnNavigate(id)`; the components parse no URLs.

NavigationItem has a unique ID, text, an icon or avatar, a badge, a status dot, styles, and Children. `LabelOnly` adds a non-interactive heading in horizontal menus and expanded vertical navigation. A parent expands its children instead of navigating. A leaf's OnSelect can PreventDefault navigation; otherwise OnNavigate fires once.

| Mode | How children are shown |
| --- | --- |
| Horizontal | A native menu per item, with Escape and focus restoration |
| Vertical | Levels expand in place; arrows, Home, End, and Tab navigate |
| Vertical compact | Items with an icon or avatar hide their text but keep their accessible names. The host sets the width |

The defaults are Primary and Soft (pill); LinkVariant gives the link style. Highlight adds an active indicator line. An active descendant emphasizes its ancestors. In compact mode, tooltips and side popovers are on by default; turn them off with `Tooltip: nui.Set(false)` or `Popover: nui.Set(false)`, and move the popovers with PopupPlacement.

The expanded set holds vertical state. DefaultOpen only initializes IDs newly introduced to this mounted instance; updating an existing node does not reopen it. `Single: true` allows one open branch per level, and with it `Collapsible: false` keeps the current branch open. OnExpandedChange reports sorted IDs after user changes. Initialization, app writes and removed-ID pruning are silent. Full uses the native collapse and chevron transitions; Reduced/Off immediately settle height and arrow orientation, while native color feedback can still fade under Reduced. Collapsing, switching to compact mode, and removing focused nodes restore focus to a surviving parent or first available root item. Native vertical focus groups wrap Up/Down; horizontal Left/Right clamp at the ends. Home/End and writing direction are supported.

Horizontal children reuse DropdownMenu, including native focus restoration and disabled behavior. Compact panels reuse Popover and sample placement on opening. They use the same 4 DIP padding as DropdownMenu at default density. Override the `Panel` slot on NavigationMenu to adjust this inset without changing the distance from the trigger. Clicking into a compact panel or selecting a destination moves focus without an outline. Keyboard navigation shows the outline.

Non-nil `PopoverOptions` replace the compact defaults in full, including zero delays and click mode. Item options override menu options. `PopupPlacement` takes precedence over both. Enable `PopoverOptions.SwallowOutside` to consume outside presses in compact panels. Tooltip timing and placement are native. A successfully activated leaf, including the current destination, emits one OnNavigate after its cancellable OnSelect. App assignments and presentation changes are silent. There is no shared mega-menu viewport, route matching or sliding indicator.

### Sidebar state and size

Sidebar is 256 DIP wide when expanded and 64 DIP when collapsed. `collapsed *ui.Signal[bool]` holds desktop collapse state. Options accept a value or getter. Initialize an optional application-owned State with `nui.NewSidebarState()` before mounting:

| State | Purpose |
| --- | --- |
| Width (*ui.Signal[Optional[float32]]) | The remembered expanded width, updated when the user resizes. Unset means Options.Width |
| Open (*ui.Signal[bool]) | Whether the narrow-window overlay is open |
| No State passed | Instance-local signals. Pass State to keep data across unmounts; the State binding is borrowed at mount |

Collapsing keeps the remembered width, and double-clicking the handle restores Options.Width. The component never reads or writes the disk. Collapsing animates the width over 200 ms at Full, laying out the content beside it on the way; `Transition: nui.Set(false)` turns that off.

`Resizable: true` enables resizing between MinWidth and MaxWidth (160 and 480 DIP by default). Dragging below the collapsed width plus 4 DIP collapses the sidebar.

| Handle action | Behavior |
| --- | --- |
| Left / Right, with Shift | Move the edge 10 DIP, or 50 DIP |
| Home / End | Collapsed or minimum width / maximum width |
| Enter / double-click | Toggle collapsed / restore the default width |

### Toggles, side, and callbacks

| Option | Default behavior |
| --- | --- |
| Collapsible | true; false stops the user from collapsing it |
| Toggle | true; false hides the built-in button so you can provide your own |
| Disabled | Disables built-in interaction |
| Side | `nui.Set(nui.SideLeft)`: the start side in the reading direction. SideRight is the end side |

In RTL, the border, button icon, handle, and overlay all flip. Place a trailing sidebar after the main content, or use `s.Order` to change sides without replacing its editors. OnResize, OnCollapsedChange, and OnOpenChange fire only for user actions and automatic closes, not for app changes.

### Content regions and narrow windows

HeaderContent, FooterContent, and ToggleContent receive a `SidebarScope` with tracked Collapsed(), Open(), and Mobile() getters, and can call Collapse(bool) and SetOpen(bool). HeaderContent replaces the default title and description and takes precedence over Header; FooterContent takes precedence over Footer. Actions builds an action area when the sidebar is expanded or shown in a narrow window. Builders run once while mounted; read scope getters in bindings or Show. Content must adapt to the compact width itself.

With `Breakpoint: nui.Set(float32(900))`, windows narrower than 900 DIP hide the sidebar and show an open button; unset or 0 always uses the desktop layout.

| Narrow-window Mode | Presentation |
| --- | --- |
| SidebarSlideover (default) | Opens from the side |
| SidebarModal | A full-screen modal |
| SidebarDrawer | A bottom sheet at 85% of the window height |

The overlay is built expanded and behaves like the matching component. NavigationKey takes the current page ID; when it changes, the overlay closes unless `AutoClose` is false. Keep Sidebar mounted while it is closed. If focused content disappears, focus goes to ReturnFocus, or else to a visible built-in button or handle; if you hide all of those, provide an external button and ReturnFocus.

```go
// Store these signals in the application model, outside the view.
collapsed := ui.NewSignal(false)
sidebar := nui.NewSidebarState()
active := ui.NewSignal("overview")
expanded := ui.NewSet[string]()

// Inside the view:
nui.Sidebar(theme, collapsed, func() nui.SidebarOptions {
    return nui.SidebarOptions{
        Title: "Workspace", State: sidebar, Resizable: true,
        Breakpoint: nui.Set(float32(900)), NavigationKey: active.Get(),
        FooterContent: func(t nui.Theme, scope nui.SidebarScope) {
            nui.Button(t, func() string {
                if scope.Collapsed() { return "" }
                return "Account"
            }, nui.ButtonOptions{
                Leading: lucide.User(), AccessibleLabel: "Account",
                Variant: nui.Ghost, Color: nui.Neutral,
            })
        },
    }
}, func(t nui.Theme, compact func() bool) {
    nui.NavigationMenu(t, active, expanded, items, func() nui.NavigationOptions {
        return nui.NavigationOptions{Vertical: true, Compact: compact()}
    })
})
```

Crossing the breakpoint, switching overlay mode, or collapsing to zero width can unmount controls. Application signals preserve drafts; local selection and scroll position are not retained across these unmounts. Ordinary size, theme and side changes keep the mounted editors. NavigationMenu uses the native navigation role and Sidebar the complementary role. ReturnFocus points to a live element owned by the same window; do not store it in a shared application model.

## Drawer

`Drawer(theme, open, options, content)` binds a native bottom sheet to an opening signal. Drag the top handle to resize the sheet. Dragging keeps the current editor and its selection. The body scrolls independently between a fixed header and footer. Tab to the handle and use Up or Down for 10 DIP steps, Home for the minimum or End for the maximum. `Handle: nui.Set(false)` removes the handle and its keyboard actions.

```go
nui.Drawer(theme, open, nui.DrawerOptions{
    Title:     "Review",
    Extent:    nui.Set(float32(320)),
    MinExtent: nui.Set(float32(180)),
    MaxExtent: nui.Set(float32(560)),
}, func(t nui.Theme) {
    ui.Text("Review the changes before saving.")
})
```

Each opening starts at `Extent`, which defaults to half the available height. Changing `Extent` while open also resets a manual resize. `Inset` leaves theme-scaled 16 DIP margins. `MinExtent` defaults to the smaller of 160 DIP and the starting height. `MaxExtent` defaults to the available height. The window always caps the sheet. A small minimum leaves 40 DIP for the grip when the starting height and available space permit it. Supply finite, non-negative heights with `MinExtent <= MaxExtent`.

Pull down 40 DIP past the minimum and release to request dismissal. For a minimum under 80 DIP, pull half that minimum instead. Keyboard resizing stops at the limits. `Dismissible: nui.Set(false)` blocks a pull-down, Escape or backdrop click and calls `OnClosePrevent` once. A blocked pull restores the previous height. An explicit close button still works and is hidden by default unless `Close` enables it. `OnClose` reports user dismissal once. Application assignments stay silent.

Content builds once per opening. Keep durable drafts in application signals. Closing unmounts local content, and reopening during native exit can create a fresh editor and scroll position. Focus restoration and Full/Reduced/Off transitions reuse native Dialog behavior.

Slots cover Backdrop, ContainerSlot, Panel, Thumb (handle hit area), Indicator (bar), Header, Label, Description, Body, Footer and Close. The Width, MaxHeight and Fullscreen fields inherited from Modal do not determine this sheet's size.

## FileUpload and resource ownership

### The component handles selection and state; your app handles transfer

FileUpload provides file selection, rule checks, a file list, and progress display. **Selecting files does not upload them**; your app implements the transfer.

`FileUpload(theme, state, options)` takes a state created outside the view by `NewFileUploadState()` and Options as a value or getter. `FileUploadState.Files` is a `*ui.Signal[[]UploadFile]`, and Error is a string signal. Files holds metadata, not open files: Path, Name, MIME, Size, status, Progress (0–1), Error, and an optional Avatar. Add assigns stable IDs and ignores duplicate paths; when publishing an immutable snapshot with Files.Set, provide unique, non-empty IDs yourself. Keep one State per mounted instance/window; it contains no Context or Element. The component does not load preview images.

| Option | Purpose |
| --- | --- |
| UploadRules.Accept | Extensions, MIME types, or categories such as `.png`, `text/plain`, or `image/*`, comma-separated and case-insensitive. Empty allows everything |
| MaxBytes / MaxFiles | Per-file size and accepted file count; 0 or less means no limit |
| Dialog | The native picker's parent window, multiple selection, and filters |
| Choose(ctx) | Replaces the default file source |
| Variant / Layout / Position | UploadArea or UploadButton / UploadGrid (default) or UploadList / where the list sits |
| Icon / FileIcon / FileImage / FileDelete | The entry icon, file icons, preview accessories, and delete buttons |
| Preview / PreviewHeight | Show the file list (default true); its scrolling height, 320 DIP by default (0 hides it) |

Files that break a rule or cannot be read are listed as Rejected with the reason and do not count toward MaxFiles. FileUpload inherits Disabled, Size, label, and error from its FormField. OnChange fires once with a copy of the list when the user's selection or removal changes it, and OnReject reports new rejections first. Removing a file returns focus to the picker. Keyboard removal shows its focus ring. Clicking Remove leaves the ring off.

`Dialog.Multiple` only lets one dialog return several files; it does not limit the queue. The file list builds only visible rows. Grid cards have a theme/text-scaled minimum height and enlarge to fit measured visible content. Typography, spacing and custom delete-button slots remain supported. Names/status occupy one line and errors at most two; full errors remain accessible and focusable with a native tooltip. Layout changes restore the focused file action by ID.

### How files are checked

By default, choosing calls `mygo.Dialog.Open` in the background and checks each path with `os.Stat`; dropped files go through the same rules. MIME types come from the extension only, and Accept is not converted into dialog filters; validate content yourself if it matters. `Dropzone: false` registers no drop target. An empty Choose result is a cancel; an error sets the State.Error signal. Results arrive through the captured Context.Post without polling; canceled, replaced and unmounted generations cannot publish.

### Start, cancel, and retry uploads

```go
// uploads is the *nui.FileUploadState passed to FileUpload.
options.Dialog = mygo.OpenDialogOptions{Parent: window, Multiple: true}
window.OnClosed(uploads.Dispose) // also safe after automatic component cleanup

// Start the task in your app's upload action; your app implements upload.
ctx, ticket := uploads.Begin(fileID)
go func() {
    err := upload(ctx, path)
    window.Update(func() {
        uploads.Report(ticket, 1, true, err)
    })
}()
```

Begin starts a task, and Report publishes progress, completion, or an error from `Window.Update`; background code must not touch Files. The statuses are `UploadReady`, `UploadRunning`, `UploadDone`, `UploadFailed`, `UploadCanceled` and `UploadRejected`. Call Begin again to retry.

Cancel(id) cancels the task's context and Remove(id) also removes the file; older tickets can no longer report, including tickets that already completed. Close any streams, temporary files, and connections you opened.

### Cleaning up on hide and close

FileUpload automatically calls Dispose on unmount, canceling inspection and app upload contexts while keeping metadata. Dispose also remains available to the application. FileUpload.Disabled or its nui FormField Disabled cancels pending checks; disabling alone does not cancel app upload jobs. A plain native ancestor Disabled only blocks interaction and does not cancel independent work. Bind the same application signal to the ancestor and FileUpload.Disabled when both must stop. Cancellation cannot forcibly close an open native dialog, but its result is discarded. Your app manages macOS sandbox permissions.

## Chart

### Prepare the data, then draw the chart

Chart draws with MyGo's `ui/chart` and adds theming, interactive legends, and animation. Create each chart's own state with `NewChartState()` outside the view. Selected and SelectedSlice are signals; the model stores copied data and visibility by ID, while the mounted component owns elements, pointer state and animation. Do not share mutable state with background code. Call the setters when data is initialized or changes, and check the error:

```go
err := state.Activity.SetCategories([]string{"Jan", "Feb", "Mar"}, []nui.ChartSeries{
    {ID: "build", Label: "Builds", Values: []float64{30, 45, 38}},
    {ID: "review", Label: "Reviews", Values: []float64{12, 19, 16}},
})
if err != nil {
    return err
}
```

Then create the chart in the view:

```go
nui.Chart(theme, state.Activity, nui.ChartOptions{
    Label: "Activity",
    Kind: nui.ChartArea,
    Curve: nui.ChartCurveMonotone,
    Stack: nui.ChartStackStandard,
    Height: 240,
    AnimationDuration: 400 * time.Millisecond,
})
```

### Chart types and data APIs

| Need | API |
| --- | --- |
| Chart kinds | ChartLine, ChartBar, ChartArea, ChartScatter, ChartPie, ChartDonut |
| Numeric / category / time X axis | `SetData(xs, series)`: finite, strictly increasing X. `SetCategories(labels, series)`: unique labels. `SetTimeData(times, series)`: increasing times |
| Pie and donut data | `SetSlices([]ChartSlice)`: finite, non-negative values |
| Curves | ChartCurveLinear, ChartCurveMonotone, ChartCurveStepAfter, ChartCurveStepBefore, ChartCurveStep |
| Stacking (bar and area) | ChartStackNone, ChartStackStandard, ChartStackNormalized, ChartStackCenter |

Each setter validates before copying, so an error keeps the old data. Series and slice IDs must be unique and non-empty, and each series must match the X length; a NaN or Inf Y value marks a gap. One state can hold both kinds of data, and Kind picks which to draw.

### Axes, colors, and stacking

The Y axis always includes 0. Default series colors cycle through Primary, blue, violet, amber, rose, and cyan, fading toward the background on later rounds; set Colors or a series' Color to override. Numbers are formatted with Go (FormatX, FormatY, FormatTime), not browser Intl. XAxis, YAxis, and Grid toggle the axes and grid lines, and XLabel and YLabel add titles. In RTL, the X axis runs right to left.

The plot area is Height tall (300 DIP by default); with Height unset, a positive AspectRatio derives it from the width. The legend and titles add to it. Width follows the parent unless set. `Points: true` shows data points on line charts. A donut's Thickness defaults to 24 DIP, and Center takes `func(Theme)` to build content in its middle once while mounted. Use bindings inside it for changing text.

### Legends and data selection

When Legend is unset, a legend appears only with more than one series or slice. Clicking or pressing Space or Enter on an entry toggles it; OnLegendChange reports user toggles, and SeriesVisible/SetSeriesVisible and SliceVisible/SetSliceVisible query and change visibility. Hiding a series recomputes the axes and stacking. `InteractiveLegend: false` makes the legend display-only.

Cartesian charts select the nearest X row by pointer or with Left, Right, Home, End, and Escape; pie and donut charts select slices. The native tooltip and reserved description line show raw values. TooltipOptions retains its native text styling, Disabled, MaxWidth and shortcut text; native timing and placement apply. OnFocusChange reports effective pointer/key changes of the selected row or slice, and OnSelect reports a click or Enter/Space. Direct assignments to Selected/SelectedSlice, setter updates, and selection normalization are silent. Invalid/out-of-range choices clear without a user callback. `ChartSelection.Index` is the row or slice index, -1 for none. A keyboard selection is announced once; pointer selection is not.

### Animation

Animate is on by default (350 ms), only at the Full level; the first display does not animate. Matching data is interpolated, and structural changes cross-fade. An update mid-animation continues from the current frame. `Animate: nui.Set(false)` shows changes at once. Subscriptions request native Repaint when inputs change; Draw reads snapshots and uses native painter frame requests while a transition runs. Settled, hidden and unmounted charts schedule no ongoing drawing. Reduced/Off, including an Off change mid-animation, settle the target immediately.

### Large data and limits

The sampling width is capped at 2,048 and recomputed only when the data, visibility, size, or geometry changes. Dense series use min-max sampling, so detail within one pixel can be dropped; aggregate business data yourself if you need sums or averages.

Chart is modeled on Nuxt UI's TanStack Charts but uses MyGo's `ui/chart`. There are no dual or logarithmic axes, brush zoom, or touch gestures; compose `ui/chart` directly for custom marks.

## Carousel and Marquee

### Carousel: switch content page by page

`Carousel(theme, index, items, options)` takes a page signal and immutable items with unique IDs. `CarouselItem.Build` receives Theme and runs once when that item mounts as the current page. Only the current page is constructed; native exit paint can remain briefly without retaining a live outgoing editor. Keep cross-page drafts in application signals. Theme, height and ordinary presentation changes retain the current editor.

| Action or option | Behavior |
| --- | --- |
| Previous / Next, directional keys, Home / End | Navigate by page, following orientation and writing direction |
| Arrows / Dots | Optional buttons and dots; both default to off |
| Wrap | Buttons, keys and autoplay wrap; otherwise navigation clamps and autoplay stops at the end |
| Autoplay / StopOnInteraction | A positive interval enables autoplay; by default manual navigation, including dots, sets Paused=true |
| Paused | Optional application signal borrowed at mount; nil uses instance state |
| Active / Disabled | Active gates autoplay; Disabled blocks both input and autoplay |

OnChange fires once for an effective user or autoplay change. App assignments and clamping after item removal are silent. Removing the focused page moves focus to the viewport. Full uses a basic native page transition, Reduced/Off switch immediately, and turning Off preserves the mounted editor. The accessible value exposes the position without a visible counter. Round navigation buttons sit 16 DIP inside the viewport; leave room for them in page content.

Carousel supports buttons, keys, dots and autoplay. It has no drag gesture, slide groups or auto-height. Dots are ordinary buttons.

### Marquee: continuously scrolling content

`Marquee(theme, offset, options, content)` scrolls decorative content. The optional phase signal accepts assignments; the component normalizes them against measured content and publishes snapshots when paused or reconfigured. Native paint-time animation values carry motion between snapshots, without per-frame view or style-binding work. The phase signal is not a per-frame progress feed. Paused is another optional application signal borrowed at mount; nil bindings use instance-local state.

Orientation, Reverse and writing direction control travel. Nonpositive Speed uses 32 DIP/s; Speed must be finite. Defaults are 32 DIP/s speed, a theme-scaled 64 DIP gap, 44 DIP height and four copies. `Repeat: nui.Set(0)` builds no copies; one copy may leave a gap. Each copy is at least as long as the viewport, so short content scrolls too. Overlay defaults to fading both outer thirds into the theme background. Slots style Root and each Body copy.

Content runs once per copy mount. Use presentation-only elements, with no controls or business side effects. Copies are hidden from assistive technology and the root exposes its Label. ContentKey remounts copies and resets phase; ordinary appearance or orientation updates retain them. Paused, focus, optional PauseOnHover, Disabled and Active=false stop travel; Reduced/Off reset it to the start.

### Stopping activity when disabled or hidden

Both components stop automatic activity outside the viewport or in a hidden/inactive window. Applications must set Active=false for content they cover by other means. No timer goroutine or per-frame component rebuild is needed, and cleanup cancels owned timers/animations.

An ancestor's Disabled flag blocks input while independent animation values and timers continue. To stop both, share that flag with `CarouselOptions.Disabled` or `MarqueeOptions.Disabled`, or bind its inverse to Active. Both components observe nui form-scope disabling directly.

## Splitter, HeaderLayout, FooterLayout, and FooterColumns

### Splitter: split two panes

`Splitter(theme, value, options, first, second)` binds a `*ui.Signal[float32]`: the first pane's size in DIP, or with `Percent: true` a 0–100 share of the space. `Orientation: nui.Vertical` (or `Vertical: true`) splits top and bottom, and horizontal splitters mirror in RTL.

Min and Max use the value's unit (0 to 1e7 DIP or 100% by default). OnChange fires once per user change; app assignments are clamped silently by a watch. KeyboardResizeBy sets the arrow-key step (10 DIP by default; 0 disables it), and Home and End go to the bounds. Disabled locks only the divider; disable the parent to disable the panes.

Both panes keep a theme-scaled minimum of 40 DIP; when space runs out the layout shrinks but the model value is kept, so 0 does not mean a collapsed pane. The divider takes 1 DIP with an 8 DIP drag area that overlaps the panes. Pane builders run once; live Options and Slots changes, including orientation changes, preserve their editors. Native pointer capture provides drag and cancellation. Splitter supports two panes and nesting; there is no multi-pane coordination, snapping, or autosave.

### HeaderLayout and FooterLayout

HeaderLayout accepts Options or a getter with Title, Description, Leading and Actions. Builders take `func(Theme)` and run once while their region is mounted; use bindings inside for changing content. Adding a leading region or changing title/styles preserves the Actions controls and drafts. A non-empty title is a level-1 heading. It has no home link, sticky positioning, breakpoint menu, or routing; compose a menu button in Actions with Slideover or Sidebar. The website header example uses an application opening signal and Slideover.

FooterLayout accepts Options or a getter, shows reactive Text and builds Actions once while present. Actions wrap within the available width; text/style changes preserve their controls.

HeaderLayout is the window's banner landmark and FooterLayout its content-information landmark, so a window should have at most one of each. For a header or footer inside the page, such as in a card, replace the role on the returned element: `nui.HeaderLayout(t, o).Role(ui.RoleGroup)`. Neither changes the system title bar. Because Header and Footer are part names, the functions are called HeaderLayout and FooterLayout.

### FooterColumns

FooterColumns accepts immutable column snapshots, a signal or getter plus Options or a getter. Columns have stable, non-empty IDs, and link IDs must be unique within each column. A non-empty Title is a level-3 heading. Links use NavigationItem's ID, Label, Icon, Active, Disabled, OnSelect, and Decoration; other NavigationItem fields are ignored.

Activating a link calls its OnSelect, which can PreventDefault the root OnNavigate. Your app controls Active. Links activate with the pointer and Enter, not Space. MinColumnWidth (160 DIP) sets the column width that drives wrapping. There are no URLs or route matching.

## State and part index

| Component | Persistent state or data | Parts |
| --- | --- | --- |
| CommandPalette | opening/query signals, immutable actions, optional CommandResults signal | Root (modal), Editor, BackSlot, Panel, List, Label, Item, Body, ItemLeadingSlot, ItemLabelSlot, ItemLabelPrefixSlot, ItemLabelSuffixSlot, Description, ItemTrailingSlot, Indicator, EmptySlot |
| NavigationMenu | active-ID signal, expanded-ID set, immutable items | Root, List, Panel, Body, Label, Item, ItemLeadingSlot, ItemLabelSlot, Description, ItemTrailingSlot, Indicator |
| Drawer | Opening signal | Backdrop, ContainerSlot, Panel, Thumb (handle hit area), Indicator (bar), Header, Label, Description, Body, Footer, Close |
| FileUpload | NewFileUploadState() with Files/Error signals | Root, Body, Leading, Label, Description, Trigger, List, Item, ItemLeadingSlot, ItemLabelSlot, StatusSlot, ErrorSlot, ItemTrailingSlot |
| Chart | NewChartState(), selection signals and copied data | Root, Body, Item (legend), Label, Description, EmptySlot, List, Indicator, XAxisSlot, YAxisSlot, CenterSlot |
| Carousel | Index signal; optional Paused signal | Root, Body, Item, Previous, Next, Actions, List, Indicator, Trigger, EmptySlot |
| Marquee | Optional phase and Paused signals | Root, Body |
| Splitter | Size signal | Root, Leading, Trailing (the panes), SeparatorSlot (drag area), Indicator (line) |
| Sidebar | Collapse signal, optional NewSidebarState() | Root, Header, Label, Description, Actions, Trigger, Body, Footer, SeparatorSlot, Indicator; the overlay also has Panel, Backdrop, Close and decorative Thumb in drawer mode |
| HeaderLayout | HeaderOptions | Root, Leading, Body (title text), Label, Description, Actions |
| FooterLayout | FooterOptions | Root, Label, Actions |
| FooterColumns | `[]FooterColumn` | Root, Body (a column), Label (its title), List, Item (a link), ItemLeadingSlot, ItemLabelSlot |

## Examples

The native Gallery has all 75 component pages with an **Example parameters** panel, plus Workspace, Settings and Task browser compositions. It shares the tested examples with the website. Each window owns its models; changing pages preserves drafts and selections while closing transient overlays and canceling page-owned work. The Gallery's directory uses Sidebar and NavigationMenu. A single window-owned Toast viewport follows the Toast example's controls and returns to defaults on other pages.
