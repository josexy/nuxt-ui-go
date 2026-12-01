# Advanced interaction, charts, and layout

This page covers command search, app sidebars, bottom sheets, file selection, charts, and resizable layouts. State is stored per window; each section says where to set up data and start background work.

| What you want to build | Where to look |
| --- | --- |
| Command search opened with a shortcut | [CommandPalette](#commandpalette) |
| App navigation, a resizable sidebar, or navigation for narrow windows | [NavigationMenu and Sidebar](#navigationmenu-and-sidebar) |
| A draggable bottom sheet, or file selection and upload status | [Drawer](#drawer), [FileUpload](#fileupload-and-resource-ownership) |
| Charts or rotating content | [Chart](#chart), [Carousel and Marquee](#carousel-and-marquee) |
| Split panes, page headers and footers, and footer links | [Layout components](#splitter-headerlayout-footerlayout-and-footercolumns) |

Styles follow the usual [override order](foundations.md#override-order), and each component's state and parts are in the [state and part index](#state-and-part-index).

## CommandPalette

### Create commands and show the palette

CommandPalette is a modal, searchable command list that opens and closes with Ctrl+K by default. Create a CommandIndex and hand it to a CommandPaletteState that you keep:

```go
// Run on initialization or when the commands change; do not create the index on every build.
state.Commands.SetIndex(nui.NewCommandIndex([]nui.CommandAction{
    {
        ID: "save",
        Label: "Save workspace",
        Group: "Workspace",
        Key: ui.KeyS,
        Mods: ui.Ctrl,
        Shortcut: "Ctrl S",
        OnSelect: save,
    },
}))
```

Call the component in the view on every build, including when it is closed:

```go
nui.CommandPalette(c, theme, &state.Commands, nui.CommandPaletteOptions{
    Title: "Workspace commands",
})
```

Register cleanup with `window.OnClosed(state.Commands.Close)`, and call Close yourself if the component stops appearing. One state serves one window.

IDs in the command tree must be unique and non-empty, up to 32 levels deep. NewCommandIndex copies its input; replace the index with SetIndex when commands change.

### Shortcuts and search

| Option or behavior | Description |
| --- | --- |
| ShortcutKey / ShortcutMods / DisableShortcut | Change or turn off the shortcut that opens the palette |
| An action's Key / Mods | Register a shortcut that runs the action; Shortcut is display only |
| Label / Description / Suffix / Keywords | Searched by default (FilterFields chooses). Case-insensitive subsequence matching that favors contiguous and word-start matches |
| Groups and children | Results are grouped; PreserveGroupOrder keeps the index order. Backspace on an empty query goes back a level |
| SearchDelay / IgnoreFilter | Delay the search / skip the built-in matching |
| Result count | 200 by default, up to 1,000; the list is virtualized |

The scope where you call the component is the shortcut's scope; resolve conflicts with your own shortcuts. Search does not handle pinyin, word segmentation, or accent folding.

In the input, Down moves into the list, and Enter activates. OnSelectEvent runs before a leaf command and can PreventDefault it; then the action's OnSelect and the root OnSelect run, and the palette closes unless `CloseOnSelect` is false. Disabled blocks input, results, and shortcuts together.

### Background search and closing

The built-in search scans the immutable index in the background, keeps only the top results, and cannot write back once stale. The build after Open becomes false cancels it, and Close cancels it at once.

To use your own search, provide `Search(ctx, ticket, query, parent)`, start the work yourself, and call `state.Results.Complete(ticket, matches, err)` in `Window.Update`. After replacing the Search closure, call Refresh. `Searching()` covers both the delay and a running request.

Query edits keep the last completed results or empty view visible until the next request completes, while blocking pointer and keyboard activation; `BuildEmpty` receives that completed result's query. Refresh, index replacement, and level changes clear the old view. Results, errors, and empty content share a 280 DIP region so searching does not shift the dialog.

Typing does not show a loading icon or loading screen. Set `Loading` or `SearchInputOptions.Loading` explicitly for an input spinner; it does not hide results or block ready commands.

The searching message (visually hidden) and errors (visible) are polite status regions, each read once when it appears or changes. The query field is affected by the [IME cancel issue](compatibility.md#canceling-ime-composition).

## NavigationMenu and Sidebar

### What navigation and layout each handle

NavigationMenu displays navigation items; Sidebar provides the frame: title, description, actions, a scrolling body, a footer, and a collapse button. Your app stores the active ID and switches pages in `OnNavigate(id)`; the components parse no URLs.

NavigationItem has a unique ID, text, an icon or avatar, a badge, a status dot, styles, and Children. A parent expands its children instead of navigating. A leaf's OnSelect can PreventDefault navigation; otherwise OnNavigate fires once.

| Mode | How children are shown |
| --- | --- |
| Horizontal | A native menu per item, with Escape and focus restoration |
| Vertical | Levels expand in place; arrows, Home, End, and Tab navigate |
| Vertical compact | Items with an icon or avatar hide their text but keep their accessible names. The host sets the width |

The defaults are Primary and Soft (pill); LinkVariant gives the link style. Highlight adds an active indicator line. An active descendant emphasizes its ancestors. In compact mode, tooltips and side popovers are on by default; turn them off with `Tooltip: nui.Set(false)` or `Popover: nui.Set(false)`, and move the popovers with PopupPlacement.

`NavigationState.Expanded` holds the vertical expansion state; DefaultOpen only initializes new nodes. `Single: true` allows one open branch per level, and with it `Collapsible: false` keeps the current branch open. OnExpandedChange reports user changes. Vertical children expand over 200 ms at Full, as Collapsible does, and their chevron turns.

Horizontal menus have no shared mega-menu viewport, route matching, or sliding indicator.

### Sidebar state and size

Sidebar is 256 DIP wide when expanded and 64 DIP when collapsed. `collapsed *bool` holds the desktop state, and `Options.State` can take a SidebarState:

| State | Purpose |
| --- | --- |
| Width (Optional[float32]) | The remembered expanded width, updated when the user resizes. Unset means Options.Width |
| Open (bool) | Whether the narrow-window overlay is open |
| No State passed | Local state under the current Key. Pass State to keep it across unmounts or save it |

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

In RTL, the border, button icon, handle, and overlay all flip; you still place a right-side sidebar after the main content. OnResize, OnCollapsedChange, and OnOpenChange fire only for user actions and automatic closes, not for app changes.

### Content regions and narrow windows

HeaderContent, FooterContent, and ToggleContent receive a `SidebarScope` with Collapsed, Open, and Mobile, and can call Collapse(bool) and SetOpen(bool). HeaderContent replaces the default title and description, and takes precedence over the older Header and Footer callbacks. Actions builds an action area when the sidebar is expanded or shown in a narrow window. Content must adapt to the compact width itself.

With `Breakpoint: nui.Set(float32(900))`, windows narrower than 900 DIP hide the sidebar and show an open button; unset or 0 always uses the desktop layout.

| Narrow-window Mode | Presentation |
| --- | --- |
| SidebarSlideover (default) | Opens from the side |
| SidebarModal | A full-screen modal |
| SidebarDrawer | A bottom sheet at 85% of the window height |

The overlay is built expanded and behaves like the matching component. NavigationKey takes the current page ID; when it changes, the overlay closes unless `AutoClose` is false. Keep calling Sidebar while it is closed. If focused content disappears, focus goes to ReturnFocus, or else to a visible built-in button or handle; if you hide all of those, provide an external button and ReturnFocus.

```go
// state stores Collapsed bool, Sidebar nui.SidebarState,
// Active string, and Navigation nui.NavigationState.
nui.Sidebar(c.Key("workspace-sidebar"), theme, &state.Collapsed,
    nui.SidebarOptions{
        Title: "Workspace",
        State: &state.Sidebar,
        Resizable: true,
        Breakpoint: nui.Set(float32(900)),
        NavigationKey: state.Active,
        FooterContent: func(c *ui.Context, t nui.Theme, scope nui.SidebarScope) {
            label := "Account"
            if scope.Collapsed {
                label = ""
            }
            nui.Button(c, t, label, nui.ButtonOptions{
                Leading: lucide.User(),
                AccessibleLabel: "Account",
                Variant: nui.Ghost,
                Color: nui.Neutral,
            })
        },
    }, func(c *ui.Context, t nui.Theme, compact bool) {
        nui.NavigationMenu(c.Key("navigation"), t, &state.Active,
            &state.Navigation, items,
            nui.NavigationOptions{Vertical: true, Compact: compact})
    })
```

Crossing the breakpoint rebuilds the controls: your model is kept, but local scroll state inside controls is not. MyGo has no navigation or complementary landmark role, so NavigationMenu uses the Group role and Sidebar is not a landmark.

## Drawer

### Control the open state and height

Drawer is a modal bottom sheet with a drag handle. Your app keeps a DrawerState and controls `Open` and the snap position `Snap`. The title, body, and footer scroll together, so the actions stay reachable at the lowest height. For other edges, use Slideover.

SnapPoints default to 50% and 85% of the window height; they must be strictly increasing fractions in `(0, 1]`. `Inset: true` adds a 16 DIP margin.

### Dragging and closing

Only the handle drags. On release, a snap point is chosen from the height and velocity. The drawer closes below half the lowest snap point, or when flung down more than DismissDistance (80 DIP) faster than DismissVelocity (900 DIP/s); 0 keeps the defaults.

`Dismissible: nui.Set(false)` blocks closing by drag, overlay click, and Escape, and fires OnClosePrevent. The close button is off by default but appears when you pass Close options. The handle is focusable: Up/Down switch snap points and Home/End go to the ends. OnSnap and OnClose report user actions only.

At Full, snap changes ease over 200 ms while a drag follows the pointer; under reduced motion and at Off they are immediate. Opening and closing animate like Slideover. Call Drawer on every build, including when closed. There is no dragging from other edges, spring physics, or touch gestures linked to scrolling.

## FileUpload and resource ownership

### The component handles selection and state; your app handles transfer

FileUpload provides file selection, rule checks, a file list, and progress display. **Selecting files does not upload them**; your app implements the transfer.

`FileUploadState.Files` holds metadata, not open files: Path, Name, MIME, Size, status, Progress (0–1), Error, and an optional Avatar. Add assigns stable IDs and ignores duplicate paths; if you assign Files directly, provide unique IDs yourself. The component does not load preview images.

| Option | Purpose |
| --- | --- |
| UploadRules.Accept | Extensions, MIME types, or categories such as `.png`, `text/plain`, or `image/*`, comma-separated and case-insensitive. Empty allows everything |
| MaxBytes / MaxFiles | Per-file size and accepted file count; 0 or less means no limit |
| Dialog | The native picker's parent window, multiple selection, and filters |
| Choose(ctx) | Replaces the default file source |
| Variant / Layout / Position | UploadArea or UploadButton / UploadGrid (default) or UploadList / where the list sits |
| Icon / FileIcon / FileImage / FileDelete | The entry icon, file icons, preview accessories, and delete buttons |
| Preview / PreviewHeight | Show the file list (default true); its scrolling height, 320 DIP by default (0 hides it) |

Files that break a rule or cannot be read are listed as Rejected with the reason and do not count toward MaxFiles. FileUpload inherits Disabled, Size, label, and error from its FormField. OnChange fires once with a copy of the list when the user's selection or removal changes it, and OnReject reports new rejections first. After a removal, focus returns to the picker.

`Dialog.Multiple` only lets one dialog return several files; it does not limit the queue. The file list builds only visible rows. Grid cards have a fixed height, so overrides that change fonts or spacing switch the grid to list rows.

### How files are checked

By default, choosing calls `mygo.Dialog.Open` in the background and checks each path with `os.Stat`; dropped files go through the same rules. MIME types come from the extension only, and Accept is not converted into dialog filters; validate content yourself if it matters. `Dropzone: false` registers no drop target. An empty Choose result is a cancel; an error sets State.Error.

### Start, cancel, and retry uploads

```go
// After creating the window, set the parent window and register cleanup.
options.Dialog = mygo.OpenDialogOptions{Parent: window, Multiple: true}
window.OnClosed(state.Files.Dispose)

// Start the task in your app's upload action; your app implements upload.
ctx, ticket := state.Files.Begin(fileID)
go func() {
    err := upload(ctx, path)
    window.Update(func() {
        state.Files.Report(ticket, 1, true, err)
    })
}()
```

Begin starts a task, and Report publishes progress, completion, or an error from `Window.Update`; background code must not touch Files. The statuses are Ready, Uploading, Complete, Failed, Canceled, and Rejected. Call Begin again to retry.

Cancel(id) cancels the task's context and Remove(id) also removes the file; older tickets can no longer report. Close any streams, temporary files, and connections you opened.

### Cleaning up on hide and close

Call Dispose when the component unmounts or the window closes. Disabling the field cancels pending checks. Cancelling cannot close an open native dialog, but its result is discarded. Your app manages macOS sandbox permissions.

## Chart

### Prepare the data, then draw the chart

Chart draws with MyGo's `ui/chart` and adds theming, interactive legends, and animation. Give each chart its own ChartState, and do not share it with background code. Call the setters when data is initialized or changes, and check the error:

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
nui.Chart(c, theme, &state.Activity, nui.ChartOptions{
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

The plot area is Height tall (300 DIP by default); with Height unset, a positive AspectRatio derives it from the width. The legend and titles add to it. Width follows the parent unless set. `Points: true` shows data points on line charts. A donut's Thickness defaults to 24 DIP, and Center builds content in its middle.

### Legends and data selection

When Legend is unset, a legend appears only with more than one series or slice. Clicking or pressing Space or Enter on an entry toggles it; OnLegendChange reports user toggles, and SeriesVisible/SetSeriesVisible and SliceVisible/SetSliceVisible query and change visibility. Hiding a series recomputes the axes and stacking. `InteractiveLegend: false` makes the legend display-only.

Cartesian charts select the nearest X row by pointer or with Left, Right, Home, End, and Escape; pie and donut charts select slices. The tooltip (TopCenter, no delay) and the description line show raw values. OnFocusChange reports changes of the selected row or slice, and OnSelect a click or Enter/Space. `ChartSelection.Index` is the row or slice index, -1 for none. A keyboard selection is announced once; pointer selection is not.

### Animation

Animate is on by default (350 ms), only at the Full level; the first display does not animate. Matching data is interpolated, and structural changes cross-fade. An update mid-animation continues from the current frame. `Animate: nui.Set(false)` shows changes at once.

### Large data and limits

The sampling width is capped at 2,048 and recomputed only when the data, visibility, size, or geometry changes. Dense series use min-max sampling, so detail within one pixel can be dropped; aggregate business data yourself if you need sums or averages.

Chart is modeled on Nuxt UI's TanStack Charts but uses MyGo's `ui/chart`. There are no dual or logarithmic axes, brush zoom, or touch gestures; compose `ui/chart` directly for custom marks.

## Carousel and Marquee

### Carousel: switch content page by page

CarouselItem has a stable ID, a Label, and a Build; your app can control `CarouselState.Index` and `Paused`. The current item and its neighbors are built, so never start business operations in Build.

| Action or option | Behavior |
| --- | --- |
| Dragging | Follows the pointer; moving more than 20% of the viewport, or faster than 600 DIP/s, changes the page |
| Page changes | At Full, slide over 200 ms in the direction of travel; a jump of several pages slides across one page. Otherwise immediate |
| Previous / Next, arrow keys, Home / End | Navigate by page |
| Arrows / Dots | Show the buttons and dot navigation |
| Wrap | Buttons, keys, and autoplay wrap; dragging stops at the ends |
| WatchDrag | Default true; false disables dragging |
| Autoplay / StopOnInteraction | A positive interval enables autoplay. By default, manual navigation pauses it (`Paused = true`) |

Autoplay also stops while hovered or focused, disabled, inactive (`Active: false`), invisible, in an inactive window, under reduced motion, or at Off. The position is exposed to assistive technology as a value such as "Slide 1 of 3", with no visible counter. Index is positional, and removing items clamps it. OnChange fires when the user or autoplay changes the index. The default buttons sit 16 DIP inside the viewport, so leave room for them.

There are no Embla free dragging, slide groups, auto height, or plugins, and dots are not a full ARIA tablist.

### Marquee: continuously scrolling content

Marquee scrolls decorative content. It supports Orientation, Reverse, Speed (32 DIP/s), Gap (64 DIP), Height (44 DIP), and Repeat (4 copies; `nui.Set(0)` builds none). Each copy is at least as long as the container, so short content scrolls too. The ends fade into the background unless `Overlay: nui.Set(false)`.

Paused, `Active: false`, focus, a disabled parent, PauseOnHover while hovered, reduced motion, and Off stop it. Changing ContentKey restarts it. Motion follows RTL.

The content moves in frames that only repaint, and Marquee rebuilds about once a second, so `MarqueeState.Offset` is the phase as of the last build. **The content callback runs Repeat times per build: put only display elements in it**, never inputs, buttons, or side effects. Root styles the container and Body each copy. Check how the repeated content is read with your target screen readers.

### Stopping animation when hidden

Neither component uses timer goroutines or rebuilds on every frame. Both stop when what they show is scrolled out of view, clipped, or kept mounted in a hidden panel. A window out of sight draws no frames, so they stand still until it shows again. Which windows count as out of sight depends on the platform: a window covered by others on Windows or Linux, or any window under Wayland, keeps drawing. Set `Active: false` for content you hide by other means.

## Splitter, HeaderLayout, FooterLayout, and FooterColumns

### Splitter: split two panes

Splitter binds a `*float32`: the first pane's size in DIP, or with `Percent: true` a 0–100 share of the space. `Orientation: nui.Vertical` (or `Vertical: true`) splits top and bottom, and horizontal splitters mirror in RTL.

Min and Max use the value's unit (0 to 1e7 DIP or 100% by default). OnChange fires once per user change; app assignments are clamped silently on the next build. KeyboardResizeBy sets the arrow-key step (10 DIP by default; 0 disables it), and Home and End go to the bounds. Disabled locks only the divider; disable the parent to disable the panes.

Both panes keep a native minimum of 40 DIP; when space runs out the layout shrinks but the model value is kept, so 0 does not mean a collapsed pane. The divider takes 1 DIP with an 8 DIP drag area that overlaps the panes. Splitter supports two panes and nesting; there is no multi-pane coordination, snapping, or autosave.

### HeaderLayout and FooterLayout

HeaderLayout is an app header with Title, Description, Leading, and Actions. A non-empty title is a level-1 heading. It has no home link, sticky positioning, breakpoint menu, or routing; the Gallery combines a menu button in Actions with Sidebar for that.

FooterLayout shows Text and builds Actions, which wrap within the available width.

HeaderLayout is the window's banner landmark and FooterLayout its content-information landmark, so a window should have at most one of each. For a header or footer inside the page, such as in a card, replace the role on the returned element: `nui.HeaderLayout(c, t, o).Role(ui.RoleGroup)`. Neither changes the system title bar. Because Header and Footer are part names, the functions are called HeaderLayout and FooterLayout.

### FooterColumns

FooterColumns takes columns with stable, non-empty IDs, and link IDs must be unique within each column. A non-empty Title is a level-3 heading. Links use NavigationItem's ID, Label, Icon, Active, Disabled, OnSelect, and Decoration; other NavigationItem fields are ignored.

Activating a link calls its OnSelect, which can PreventDefault the root OnNavigate. Your app controls Active. Links activate with the pointer and Enter, not Space. MinColumnWidth (160 DIP) sets the column width that drives wrapping. There are no URLs or route matching.

## State and part index

| Component | Persistent state or data | Parts |
| --- | --- | --- |
| CommandPalette | CommandPaletteState, CommandIndex | Root (modal), Editor, BackSlot, Panel, List, Label, Item, Body, ItemLeadingSlot, ItemLabelSlot, ItemLabelPrefixSlot, ItemLabelSuffixSlot, Description, ItemTrailingSlot, Indicator, EmptySlot |
| NavigationMenu | NavigationState, active ID `*string` | Root, List, Panel, Body, Label, Item, ItemLeadingSlot, ItemLabelSlot, Description, ItemTrailingSlot, Indicator |
| Drawer | DrawerState | Backdrop, Panel, ContainerSlot, Thumb (handle area), Indicator (handle bar), Header, Label, Description, Body, Footer, Close |
| FileUpload | FileUploadState | Root, Body, Leading, Label, Description, Trigger, List, Item, ItemLeadingSlot, ItemLabelSlot, StatusSlot, ErrorSlot, ItemTrailingSlot |
| Chart | ChartState | Root, Body, Item (legend), Label, Description, EmptySlot, List, Indicator, XAxisSlot, YAxisSlot, CenterSlot |
| Carousel | CarouselState | Root, Body, Item, Previous, Next, Actions, List, Indicator, Trigger, EmptySlot |
| Marquee | MarqueeState | Root, Body |
| Splitter | `*float32` | Root, Leading, Trailing (the panes), SeparatorSlot (drag area), Indicator (line) |
| Sidebar | `*bool` collapsed, optional SidebarState | Root, Header, Label, Description, Actions, Trigger, Body, Footer, SeparatorSlot; the overlay also has Panel, Backdrop, Close |
| HeaderLayout | HeaderOptions | Root, Leading, Body (title text), Label, Description, Actions |
| FooterLayout | FooterOptions | Root, Label, Actions |
| FooterColumns | `[]FooterColumn` | Root, Body (a column), Label (its title), List, Item (a link), ItemLeadingSlot, ItemLabelSlot |

## Examples

The Gallery's **Advanced interactions**, **Activity & attachments**, and **Application layout** pages show these components, and **Props & behavior** and **Orientation** show their options. The Gallery's own navigation is a Sidebar with a NavigationMenu.
