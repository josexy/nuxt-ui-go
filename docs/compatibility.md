# Compatibility and known limitations

NuxtUI Go uses MyGo for native layout, input and drawing. It follows Nuxt UI v4 styling through a Go API. See the [changelog](../CHANGELOG.md) for API and default changes.

## Requirements and platforms

Build with Go **1.27.3 or later** and `CGO_ENABLED=0`. [go.mod](../go.mod) pins MyGo. Native apps need a desktop graphics session. They run without Node.js, Vue or a web view.

- **macOS** requires version 13 or later.
- **Linux** loads GTK 4.6 or later at runtime without cgo. Ubuntu 22.04 and Debian 12 or later provide it. Use GTK 4.14 or later where possible, as in Ubuntu 24.04, Debian 13 and Fedora 40. Before 4.14, window content is not exposed to assistive technology, and GPU frames are copied through memory instead of shared with GTK. Before 4.12, windows round fractional display scales to whole numbers. Only windows displaying web pages need WebKitGTK 6.0.

| Platform | Verified | Still needs testing |
| --- | --- | --- |
| Windows amd64 | Component and race tests, hidden first frame, wide and narrow Gallery windows. Covered focus, menu editing, scrolling, sliders, Table selection and resizing, dialogs and popovers. | System IMEs, native file dialogs, external drops, screen readers, monitor DPI changes, touchpad and touchscreen gestures |
| Linux amd64 | Cross-compilation and headless component tests on Ubuntu | Native window interactions, GTK versions before 4.14 |
| macOS arm64 | Cross-compilation | Running tests and interacting with native windows |
| Browser WASM site | [Website checks](../website/README.md), live editing, keyboard navigation, menus and dialogs in Chromium | Screen readers, real system IMEs, touch and other browsers |

Other architectures remain unverified. NuxtUI Go does not support iOS or Android.

### Browser accessibility

The website requires JavaScript and WebAssembly. MyGo draws one window on a canvas. The browser exposes the current page, navigation announcements and focused parameter names. The first Tab stop skips to the main content. Browser find and screen readers cannot inspect the full canvas content. Use the code panel to select or copy source. Native file dialogs are unavailable in the browser.

Keyboard testing in Chromium covered the skip link, retry, menu focus return and editing. Browser accessibility labels and live regions were inspected separately. Spoken output in Narrator, NVDA, VoiceOver and Orca remains unverified.

### Builds without web views

On Windows, Linux and macOS, use `mygo_nowebview` when every window sets `Content` and the app needs no web views.

```sh
CGO_ENABLED=0 go build -tags mygo_nowebview .
```

This removes the WebView2 or WebKit loader. A window without `Content` panics, `WebViewAvailable` returns false and `Window.NewWebView`, cookie and browsing-data calls fail. Tagged builds compiled for all three desktops. Runtime behavior remains unverified.

Test file selection, cancellation, filters, multiple files, external drops and late results after window close on each target. Apps handle macOS sandbox permissions and bookmarks.

## Canceling IME composition

**Canceling composition over selected text loses the selection’s contents.** Undo restores the text. This affects Input, Textarea, InputMenu, InputTags, PinInput, Listbox and SelectMenu filters, ColorPicker’s HEX field and CommandPalette. Test this flow with the IMEs you support.

During composition the IME receives editing keys first, including Enter, Escape, Tab, Backspace and arrows. Ctrl and Command combinations still reach the app.

On Windows and macOS, InputNumber starts in alphanumeric mode with the IME available and restores the previous mode on blur. Windows password fields suppress composition. InputDate and InputDateRange use a calendar. InputTime accepts numeric keys and touch input.

## Undo and redo notifications

Undo and redo restore the text and selection. Input and Textarea call `OnChange` once when the text changes, even when undoing a clear. Replaying history never repeats `OnClear`. When there is nothing to undo or redo, no callback runs. Application writes stay silent.

- InputNumber reports a changed draft through `OnChange`. It also calls `OnValueChange` when the restored draft changes the committed value.
- PinInput reports edits through `OnChange` without repeating `OnComplete`.
- InputMenu and InputTags report draft edits independently of the selection or tags. Filter fields report restored queries through `OnSearchTermChange`.
- ColorPicker reports a changed color from HEX or RGBA history through its usual throttled `OnChange`.

Use `ui.Watch` on the bound signal to observe every change, including app writes.

## Table popup selection

A popup anchored to `table.Table.Element` can give selected rows inactive colors. Selected keys, the active record and cell text stay intact. Closing restores table focus and the accent. Focus changes alone trigger no selection, sort or activation callbacks.

Try **Open table popup** in the Table example. To keep the accent outside the table, call `table.Table.Rows.KeepAccent()` or style the cells yourself.

## Feature scope

### Appearance, input, and overlays

| Area | Supported | Notes |
| --- | --- | --- |
| Theme and sizing | DIP units, native fonts, XS–XL sizes | No Tailwind or CSS runtime. Fallback fonts can increase line height. Disabled controls use 50% opacity. Some sizes, states, and animations differ from Nuxt UI |
| Color transitions | Nuxt UI's `transition-colors` on interactive surfaces: Button, field and trigger surfaces, option and menu rows, card-style choices, and similar | Fades run at Full and Reduced. A hover that changes only text or icon color shows at once (Link, Breadcrumb, Tabs labels, link-style NavigationMenu, User), where Nuxt UI fades it. Each fade runs at paint and runs no binding |
| Language and input | English, Simplified Chinese, Gregorian dates and regional 12/24-hour clocks | Numeric text inputs use ASCII digits and `.` decimals; native date/time formatting follows regional formats. No other calendar systems or time-range widget |
| Date and time inputs | Native popup date/range choice and hours/minutes editing; time.Time/ui.DateRange signals; Root styling | No date segments, ReadOnly, empty single values, seconds editing, custom steps, business constraints or independent parts. Applications/Form validate business rules |
| ColorPicker | sRGB channels, HEX/HEXA, alpha, swatches, sizes, change throttling | Horizontal tracks; internal parts are not styleable. No HSL/CMYK/Lab or wide-gamut editing |
| Overlays | Tooltip, Popover, Modal, Slideover, menus | Use supported native transitions and mounting lifetimes. Reduced omits spatial movement; Off starts no transition. Departing visuals take no input or accessible focus. Local content may start fresh after close; exact timing and interrupted trajectories are not guaranteed |
| Notifications | Native Toast queue, one action, close button, timeout and pause | Newest three show; hidden entries keep timing. Hiding the window does not promise a timeout pause, and OnClose can run while hidden. Hover or native button focus pauses queue timers. Same-ID replacement may rebuild controls. Notifications can cover modal controls; the application chooses placement or explicitly closes old notices. No countdown, custom limit, per-toast decoration or multiple actions; common Slots belong to ToastViewport |
| Styling a component's element | `.Style(…)` on the element a component returns, over nui's look | A later `s.Dynamic` may start empty. Theme and option changes still apply. Use a part slot to style an inner element |

### Data and files

| Area | Supported | Not provided, or left to the app |
| --- | --- | --- |
| Calendar | Native single-date and range calendars; native keys and regional week starts; 1–3 months for ranges | Native cells/feedback/roles; no month/year picker views, week numbers, custom cells, ReadOnly or date/range restrictions |
| Table / Tree | Virtual lists with stable IDs. Table: multi-column and manual sorting, keyboard-sortable headers, focus-dependent selection colors, change notifications, loading content. Tree: native hierarchy and independent single/multiple selection with application-owned child loading | No TanStack configuration, nui frozen-column API, multi-level headers, grouping, or tree drag and drop. Default Table configuration builds all columns of visible rows |
| Listbox / SelectMenu | String IDs, structural rows, filtering and ranking, cancellable item actions | No arbitrary objects or property paths. Case and diacritic folding, not full locale collation |
| Chart | Six chart types; category, value, and time axes; stacking; interactive legends; RTL; selection | No arbitrary TanStack definitions, dual or logarithmic axes, or brush zoom |
| FileUpload | Native selection and queue; type, size, and count rules; previews you supply; progress and cancel states | Your app handles upload, content validation, image loading, streams, and persistence. The website uses sample files |

### Layout and navigation

| Area | Current behavior and limits |
| --- | --- |
| Drawer | Drag the top handle or use Up/Down and Home/End to resize. Pull past the minimum and release to request dismissal. Native Dialog manages lifetime and focus return. Header/Footer stay outside the scrolling Body. No snap points or velocity gestures |
| Carousel / Splitter | Carousel buttons, keys, dots and autoplay can wrap, with basic native page transitions and no dragging. No Embla plugins or ARIA tablist. Splitter has exactly two panes |
| NavigationMenu / Sidebar | Icon navigation, tooltips, child popovers, resizing, and an overlay below a width breakpoint. Horizontal menus open one native popup per item, without Nuxt UI's shared viewport animation. Routing and persistence are up to your app |
| Layout switching | Crossing a Sidebar breakpoint rebuilds its controls but keeps your model; focus returns to an available entry point. Scroll position and selection inside controls are not kept |
| Landmarks | Main, HeaderLayout, and FooterLayout are the main, banner, and content-information landmarks. A window should have at most one of each, so opt nested ones out with `.Role(ui.RoleGroup)`. NavigationMenu uses the native navigation role and Sidebar the complementary role |
| Tabs | Panels are named after their tab and linked from it with `Controls`; real screen reader output is unverified |
| Other Nuxt UI features | No mega menu, CSS breakpoints, DOM slots, or NuxtLink layer. No Page, Dashboard, AI Chat, Editor, Content, color mode, or LocaleSelect components; use the theme and language APIs directly |

## Accessibility and motion

With reduced motion, Accordion and Collapsible open immediately. Fades, spinners and the Skeleton pulse continue. The window follows the system unless you call `c.SetMotion`. Theme reduction and `AppConfig.DisableAnimations` take precedence. See [Motion levels](foundations.md#motion-levels).

`ui.RoleStatus` is a polite, atomic live region. The library's progress, error, empty, and loading messages keep stable identities, so each is read once when its text changes and stays silent when it first appears, clears, or rebuilds unchanged. CommandPalette and FileUpload also announce their messages once when they appear while exposed, Alert and Banner read a changed title or description once, and Chart announces keyboard selection but not pointer hover. These rules are checked headlessly; what VoiceOver, NVDA, Narrator, and Orca actually say has not been verified.

| Area | Current limitation |
| --- | --- |
| Multi-select lists | MyGo exposes no complete multi-selection metadata |
| Vertical Slider / RangeSlider | Native slider orientation metadata is set; assistive technology behavior still needs platform verification |
| InputRating | A single-focus slider role instead of the web's radio group |
| Toggle / ToggleGroup | Enter activates unless a window or form shortcut claims it; no read-only mode (use Disabled) |
| Input / Textarea | Tab skips the clear button. Clicking it keeps focus in the editor. Keyboard users can select and delete the text. Assistive technology can activate the button by name. |
| Marquee | Presentation copies are hidden from accessibility; the named root supports keyboard pause. Target OS screen-reader behavior still needs platform verification |
| Tree | Native tree roles, levels, selection, active item and expansion actions. Native assistive expansion writes the bound set directly; pointer/key cancellation and notifications belong to the wrapper |

`Element.Focus()` preserves the current ring state. Modal and Sidebar normally reveal the return target. Use [FocusVisible and PreventScroll](inputs.md#focus-and-callbacks) to control the ring and scrolling independently.

Native Button and Toggle hold their pressed feedback during Space and activate once on release, ignoring repeated key downs. Unclaimed Enter activates on key down. Disabled or loading controls do not activate, including when that state begins during a hold. List-selection shortcuts retain their own behavior.

When you supply custom content, keep control names, focus, and interaction semantics intact, and check the contrast of custom colors. Mouse, keyboard, and browser preview tests do not replace screen reader testing on the target system.

### Popover native boundaries

Pass the inner theme from Form, FormField or FieldGroup. Disabling the container closes its popups, even while searching in SelectMenu. Submitting a form also closes them when `LoadingAuto` is enabled. Disabling a native anchor alone can leave its popup open. Bind the same flag to `PopoverOptions.Disabled` or `MenuOptions.Disabled`.

`Placement`, `Offset`, `MatchAnchor` and `SwallowOutside` apply on opening. `MatchAnchor` matches the trigger width. Outside presses pass through by default, even if `Dismissible` is false. Enable `SwallowOutside` to keep them from reaching the underlying control or dialog. Moving or resizing the same anchor, changing panel size or restyling keeps the editor mounted. Replacing the anchor requires reopening or remounting. Application signals survive, but local focus, selection and scroll position can reset.

### Native tooltip control

MyGo owns tooltip placement and delay. For [pointer-relative help](overlays-navigation.md#tooltip), configure the anchor with `TooltipAtPointer` or `TooltipFollowsPointer`. Keyboard help stays relative to the anchor. Disabled anchors can show help. Set `TooltipOptions.Disabled` to suppress it. Keep one tooltip per anchor and bind the text, shortcut labels and visibility. Use Popover for interactive content.

### Native PIN input

The native editor folds full-width letters and digits to ASCII. A full-length paste replaces the entire code. Undo and redo report changed text through `OnChange` without repeating `OnComplete`. One-time code suggestions depend on the platform. A [personal PIN](forms-data.md#pininput) can opt out with `Autofill(ui.AutofillNone)` independently of masking.

The native code widget's Element.ReadOnly method only adds accessibility metadata: typing still edits its value. Use Disabled to prevent editing, or ordinary Input with ReadOnly when selection and copying must remain available.

### Native date and time boundaries

Native Calendar and TimeInput expose `Element.ReadOnly` as metadata only. Use Disabled to block edits. InputTime accepts numeric keys and touch input. It has no text composition, clipboard editing or undo. Regional formats can rebuild time segments. Appearance changes preserve them.

Date popups restore focus and close when disabled directly or by their enclosing nui field. Validate business rules in the app or Form. See [Calendar, InputDate and InputTime](forms-data.md#calendar-inputdate-and-inputtime).

### Native activity and ancestor disabling

An ancestor's Disabled flag blocks input. To stop autoplay or travel as well, bind the same flag to `CarouselOptions.Disabled` or `MarqueeOptions.Disabled`. Both components suspend activity outside the viewport and in inactive or hidden windows. Reduced and Off stop travel and autoplay.

### FileUpload inspection and native disabling

FileUpload retains library-owned metadata inspection and native file selection. FileUpload.Disabled or its nui FormField Disabled cancels pending selection/inspection and rejects late results. Ordinary ancestor Disabled blocks input but does not cancel independent work; share the application flag with FileUpload.Disabled when needed. Unmount cancels inspection and app upload contexts; disabling alone does not cancel app uploads. Native file dialogs cannot be forcibly closed through context cancellation, so their eventual results are discarded.

FileUpload previews are bounded native lists/grids. File metadata changes preserve action identity, and list/grid switches restore action focus by ID. Grid cells follow measured content and text scale. Complete errors stay accessible even when the visible text is limited to two lines. Browser previews use simulated metadata and provide no native OS dialog evidence.
