# Compatibility and known limitations

Check how thoroughly your target platform has been verified, and whether your app needs any of the unsupported features below.

NuxtUI Go uses MyGo for native layout, input, and drawing, and follows the visual style of Nuxt UI v4. You write against this library's Go API: Vue components, CSS classes, Nuxt routing, and browser plugins do not apply. API and default changes are recorded in the [changelog](../CHANGELOG.md).

## Requirements and platforms

You need Go **1.27.3 or later** and build with `CGO_ENABLED=0`. The MyGo version is pinned in [go.mod](../go.mod). Native apps need a desktop graphics session, but no Node.js, Vue, or WebView.

On Linux, MyGo loads the system's GTK 4 at run time, without cgo: apps need **GTK 4.14 or later** (Ubuntu 24.04, Debian 13, Fedora 40 and later). WebKitGTK 6.0 is needed only by windows that show web pages; an app whose windows all show native content, as nui's do, never loads it.

Platforms have not all been verified to the same depth:

| Platform | Verified | Not yet verified |
| --- | --- | --- |
| Windows amd64 | Builds, automated component tests; Table selection and popup dismissal/focus restoration in native light/dark windows, silent appends in a light window | The latest dynamic Table separator in a native window, other native component interactions, full system IME workflows, DPI changes across monitors, screen readers, touchscreen scrolling and pinching |
| Linux amd64 | Builds, automated component tests | Native windows on GTK 4.14 or later, full desktop interaction, system IME, distributions other than those listed above |
| macOS arm64 | Cross-compilation | Running and interacting on the desktop |
| Browser WASM preview | The [website previews and checks](../website/README.md) | Native file dialogs and the full assistive technology experience |
| Phones (iOS, Android) | Not supported | MyGo builds these targets with cgo, through Xcode or the Android NDK |
| Other architectures | No records | Check in the target environment |

On Windows, MyGo's `mygo_nowebview` build tag leaves WebView2 out of the executable. nui shows every component as native content, so an app whose windows all set `Content` and that opens no web view can use it:

```sh
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -tags mygo_nowebview .
```

With the tag, a window without `Content` panics and `Window.NewWebView` returns an error; other platforms ignore the tag. The library and examples cross-build with it, but such a build has not been run on Windows.

Check native file selection on each target system: cancellation, multiple selection, filters, drag and drop between apps, and results that arrive after the window closes. Your app handles macOS sandbox permissions and bookmarks.

## Canceling IME composition

The pinned MyGo version has a known issue: **if you select text, start an IME composition, and cancel it, the selected text is lost.** Undo restores it. Headless tests reproduce it with Input, Textarea, and PinInput's native editor, and fail once MyGo fixes it, so that this section gets updated.

Affected: Input, Textarea, InputMenu, InputTags, PinInput, the Listbox filter field, SelectMenu, ColorPicker's HEX field, and CommandPalette. If your app edits important text, test this flow with the IMEs on your target systems.

InputNumber and PinInput retain native text composition. InputDate/InputDateRange select from a calendar and have no text editor. InputTime uses native numeric keys/touch input and ignores text composition.

While text is composing, keys without Ctrl or Command, such as Enter, Escape, Tab, Backspace, and the arrows, go to the input method: they do not submit a field, change tags, move a highlight, or close an overlay. Chords with Ctrl or Command still reach the app.

## Undo and redo notifications

Native text undo and redo restore Input/Textarea values, caret and history, but currently **do not call OnChange**. This also applies when undoing a clear. Typing, accepted paste, cutting and clearing still report their effective edits, and application assignments remain silent. Controls using the same native text change path inherit this limitation. ColorPicker RGBA channels synchronize quietly; its native HEX field observes its draft separately, so HEX history can emit the picker’s color-change notification. InputNumber restores its draft and valid numeric value without OnChange or OnValueChange; selection/submission callbacks of other controls have their own contracts.

If application logic must observe every value change, read the bound signal in `ui.Watch`; this also observes application assignments and is not a user-edit notification. The library keeps native editing and does not synthesize callbacks from signal changes. A limitation regression covers commands and keyboard shortcuts in both appearances and names the documentation to revisit when native behavior changes.

## Table popup selection

A popup anchored to a Table's native root (`table.Table.Element`) currently makes selected rows use inactive selection colors, even though the popup belongs to that table. Selected keys, the active record and readable cell text stay intact; closing the popup restores table focus and its normal focused appearance. Focus changes do not emit selection, sort or activation callbacks or affect another table.

This is a native presentation limitation. The library does not force accent colors while focus is elsewhere. Applications can explicitly call `table.Table.Rows.KeepAccent()` when they want selection emphasized even outside the table, or supply their own cell decorations. The Table website example's **Open table popup** action demonstrates the default behavior. A light/dark regression guards this limitation and identifies the documentation to update when native behavior changes.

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
| Styling a component's element | `.Style(…)` on the element a component returns, over nui's look | An `s.Dynamic` given there whose function first returns nothing stops MyGo from applying nui's later changes of look to that element, such as a theme or option change. Return at least one attribute from it, or restyle the part through its slot |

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
| Drawer | Controlled bottom sheet with a configured DIP height and decorative handle. Native Dialog lifetime and focus return; Header/Footer stay outside the scrolling Body. No snap points or drag resizing/dismissal |
| Carousel / Splitter | Carousel buttons, keys, dots and autoplay can wrap, with basic native page transitions and no dragging. No Embla plugins or ARIA tablist. Splitter has exactly two panes |
| NavigationMenu / Sidebar | Icon navigation, tooltips, child popovers, resizing, and an overlay below a width breakpoint. Horizontal menus open one native popup per item, without Nuxt UI's shared viewport animation. Routing and persistence are up to your app |
| Layout switching | Crossing a Sidebar breakpoint rebuilds its controls but keeps your model; focus returns to an available entry point. Scroll position and selection inside controls are not kept |
| Landmarks | Main, HeaderLayout, and FooterLayout are the main, banner, and content-information landmarks. A window should have at most one of each, so opt nested ones out with `.Role(ui.RoleGroup)`. NavigationMenu uses the native navigation role and Sidebar the complementary role |
| Tabs | Panels are named after their tab and linked from it with `Controls`; real screen reader output is unverified |
| Other Nuxt UI features | No mega menu, CSS breakpoints, DOM slots, or NuxtLink layer. No Page, Dashboard, AI Chat, Editor, Content, color mode, or LocaleSelect components; use the theme and language APIs directly |

## Accessibility and motion

Components use MyGo's focus, keyboard, and native assistive technology semantics, and respect the system theme and reduced motion settings. The full screen reader experience has not been verified.

Under reduced motion, from the system or `Theme.Motion.Reduce`, components stop moving, scaling, sliding, and rotating, and keep fades, color transitions, spinners, and the Skeleton pulse, as Nuxt UI and MyGo do (see [Motion levels](foundations.md#motion-levels)). Accordion and Collapsible open at once there, where Nuxt UI keeps their height animation. `AppConfig.DisableAnimations` turns nui's animation off; MyGo's scroll glide and caret blink stop only if the app also calls `c.DisableAnimations()`.

`ui.RoleStatus` is a polite, atomic live region. The library's progress, error, empty, and loading messages keep stable identities, so each is read once when its text changes and stays silent when it first appears, clears, or rebuilds unchanged. CommandPalette and FileUpload also announce their messages once when they appear while exposed, Alert and Banner read a changed title or description once, and Chart announces keyboard selection but not pointer hover. These rules are checked headlessly; what VoiceOver, NVDA, Narrator, and Orca actually say has not been verified.

| Area | Current limitation |
| --- | --- |
| Multi-select lists | MyGo exposes no complete multi-selection metadata |
| Vertical Slider / RangeSlider | Native slider orientation metadata is set; assistive technology behavior still needs platform verification |
| InputRating | A single-focus slider role instead of the web's radio group |
| Toggle / ToggleGroup | Enter activates unless a window or form shortcut claims it; no read-only mode (use Disabled) |
| Input / Textarea | The clear button is no stop of Tab and leaves the focus in the field, as MyGo's SearchField's; keyboard users select the text and delete it, and assistive technology presses the button by its name |
| Marquee | Presentation copies are hidden from accessibility; the named root supports keyboard pause. Target OS screen-reader behavior still needs platform verification |
| Tree | Native tree roles, levels, selection, active item and expansion actions. Native assistive expansion writes the bound set directly; pointer/key cancellation and notifications belong to the wrapper |

Programmatic focus reveals the target and its focus ring with the minimum scrolling that fits the viewport (see [Focus and callbacks](inputs.md#focus-and-callbacks)). Apps can preserve the current scroll offset with `ui.Element.Focus(ui.FocusOptions{PreventScroll: true})`. Ordinary `Element.Focus` and component ReturnFocus options, including Modal and Sidebar, still reveal their target by default.

Native Button and Toggle hold their pressed feedback during Space and activate once on release, ignoring repeated key downs. Unclaimed Enter activates on key down. Disabled or loading controls do not activate, including when that state begins during a hold. List-selection shortcuts retain their own behavior, and nui Tooltip remains suppressed on disabled anchors.

When you supply custom content, keep control names, focus, and interaction semantics intact, and check the contrast of custom colors. Mouse, keyboard, and browser preview tests do not replace screen reader testing on the target system.

## Popover native boundaries

The native popup does not automatically close when its anchor becomes disabled. Bind the same application disabled/loading flag to the anchor and `PopoverOptions.Disabled`; this closes and prevents opening even with Dismissible false. `TestNativePopoverDisabledAnchorLimitation` guards the upstream behavior so these notes, the input/migration guides and bilingual Popover reference are revisited if it changes.

The mounted anchor and native positioning are fixed for an opening. Placement, Offset and MatchAnchor changes apply on the next opening, or an explicit keyed remount. Same-anchor movement/resizing and bound panel width, max-height, theme and style keep the editor mounted. Anchor replacement is a close/reopen or remount boundary, preserving app-owned signals while local selection, focus and scrolling may start fresh. MatchAnchor uses native equal-width behavior.

## Native tooltip control

Tooltip uses native hover/keyboard timing, placement and suppression. It has no Open, Placement, Offset or DelayDuration controls. Disabled anchors can show explanatory native help; TooltipOptions.Disabled explicitly suppresses it. Text, maximum width, shortcut labels and styling remain supported. A regression checks disabled-anchor behavior and names these docs if native behavior changes. Use Popover for controlled opening/placement or interactive content.

## Native PIN input

PinInput uses the native code editor and renderer, with Root as its style part. Variant, Placeholder, ReadOnly and separate cell/label/separator styles are removed. Group separators are native dashes; full-length pastes replace the whole code and full-width Latin/digit input is folded to ASCII. Native selection, caret, composition and platform autofill remain authoritative. Application assignments are silent; undo/redo does not notify OnChange or OnComplete.

The native code widget's Element.ReadOnly method only adds accessibility metadata: typing still edits its value. Use Disabled to prevent editing, or ordinary Input with ReadOnly when selection and copying must remain available. `TestPinNativeReadOnlyMetadataDoesNotBlockEdits` reproduces this limitation and names the documentation to update when a genuine native read-only mode exists.

## Native date and time boundaries

Calendar, RangeCalendar, InputDate, InputDateRange and InputTime use native date/range/time interaction with Root styling. Native Calendar and TimeInput do not enforce Element.ReadOnly; their current read-only metadata behavior is guarded by TestNativeDateTimeReadOnlyMetadataBoundary. nui removes that option and uses Disabled for interaction blocking. InputTime uses numeric keys and touch input, ignores text composition and does not offer clipboard editing or undo. Regional format changes can rebuild native time segments; ordinary appearance changes keep them mounted.

Date popup choice keeps native focus restoration and closes when its explicit or enclosing nui disabled flag changes. Business date/time restrictions belong to application/Form validation; no unsupported restriction is accepted as an ignored option. See [forms and data](forms-data.md#calendar-inputdate-and-inputtime) and the bilingual examples for the retained API and migration alternatives. No upstream patch or replacement calendar/editor is used.

### Native activity and ancestor disabling

Native ancestor Disabled blocks input but does not stop independent animation values or timers. Carousel and Marquee expose explicit Disabled and Active inputs; share the ancestor's application flag when input and activity must stop together. The native behavior is guarded by TestNativeAnimationDoesNotObserveAncestorDisabled, which names this document and the advanced/migration guides and bilingual references to revisit if it changes. Both components stop automatic activity outside the viewport or in inactive/hidden windows, and Reduced/Off stop travel/autoplay.

Drawer uses a configured height and controlled opening with a decorative handle. Snap points and drag resizing/dismissal are removed. Carousel retains buttons, keys, dots and autoplay, with no dragging or release continuation. Native transitions and closing lifetimes need not reproduce legacy trajectories or retained local editors.

### FileUpload inspection and native disabling

FileUpload retains library-owned metadata inspection and native file selection. FileUpload.Disabled or its nui FormField Disabled cancels pending selection/inspection and rejects late results. Ordinary ancestor Disabled blocks input but does not cancel independent work; share the application flag with FileUpload.Disabled when needed. TestUploadNativeAncestorDisabledOnlyBlocksInteraction guards this boundary and names these documents if it changes. Unmount cancels inspection and app upload contexts; disabling alone does not cancel app uploads. Native file dialogs cannot be forcibly closed through context cancellation, so their eventual results are discarded.

FileUpload previews are bounded native lists/grids. File metadata changes preserve action identity, and list/grid switches restore action focus by ID. Native grid height can grow to fit measured content. Complete errors stay accessible even when the visible text is limited to two lines. Browser previews use simulated metadata and provide no native OS dialog evidence.
