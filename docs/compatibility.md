# Compatibility and known limitations

Check how thoroughly your target platform has been verified, and whether your app needs any of the unsupported features below.

NuxtUI Go uses MyGo for native layout, input, and drawing, and follows the visual style of Nuxt UI v4. You write against this library's Go API: Vue components, CSS classes, Nuxt routing, and browser plugins do not apply. API and default changes are recorded in the [changelog](../CHANGELOG.md).

## Requirements and platforms

You need Go **1.27.3 or later** and build with `CGO_ENABLED=0`. The MyGo version is pinned in [go.mod](../go.mod). Native apps need a desktop graphics session, but no Node.js, Vue, or WebView.

On Linux, MyGo loads the system's GTK 4 at run time, without cgo: apps need **GTK 4.14 or later** (Ubuntu 24.04, Debian 13, Fedora 40 and later). WebKitGTK 6.0 is needed only by windows that show web pages; an app whose windows all show native content, as nui's do, never loads it.

Platforms have not all been verified to the same depth:

| Platform | Verified | Not yet verified |
| --- | --- | --- |
| Windows amd64 | Builds, automated component tests | Native windows with the pinned MyGo version, full system IME workflows, DPI changes across monitors, screen readers, touchscreen scrolling and pinching |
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

The pinned MyGo version has a known issue: **if you select text, start an IME composition, and cancel it, the selected text is lost.** Undo restores it. Headless tests reproduce it with Input, Textarea, and PinInput's text mode, and fail once MyGo fixes it, so that this section gets updated.

Affected: Input, Textarea, InputMenu, InputTags, PinInput in text mode, the Listbox filter field, SelectMenu, ColorPicker's HEX field, and CommandPalette. If your app edits important text, test this flow with the IMEs on your target systems.

Numeric PinInput, InputNumber, InputDate, and InputTime do not enable IME.

While text is composing, keys without Ctrl or Command, such as Enter, Escape, Tab, Backspace, and the arrows, go to the input method: they do not submit a field, change tags, move a highlight, or close an overlay. Chords with Ctrl or Command still reach the app.

## Feature scope

### Appearance, input, and overlays

| Area | Supported | Notes |
| --- | --- | --- |
| Theme and sizing | DIP units, native fonts, XS–XL sizes | No Tailwind or CSS runtime. Fallback fonts can increase line height. Disabled controls use 50% opacity. Some sizes, states, and animations differ from Nuxt UI |
| Color transitions | Nuxt UI's `transition-colors` on interactive surfaces: Button, field and trigger surfaces, option and menu rows, Calendar cells, card-style choices, and similar | Fades run at Full and Reduced. A hover that changes only text or icon color shows at once (Link, Breadcrumb, Tabs labels, link-style NavigationMenu, User), where Nuxt UI fades it. Each fade runs at paint and runs no binding |
| Language and input | English, Simplified Chinese, Gregorian dates, locale segment order, 12- and 24-hour clocks | ASCII digits and `.` decimals only. No locale-aware number input, other calendars, time ranges, or per-segment undo |
| Segmented date and time | Single dates and ranges, steps, bounds, unavailable predicates, time granularity, optional calendar | Date has no time of day; ClockTime no date, milliseconds, or time zone. Build time ranges from two InputTimes |
| ColorPicker | sRGB channels, HEX/HEXA, alpha, swatches, sizes, change throttling | Horizontal tracks; internal parts are not styleable. No HSL/CMYK/Lab or wide-gamut editing |
| Overlays | Tooltip, Popover, Modal, Slideover, menus | Popups scale out and fade over 100 ms as in Nuxt UI; Modal fades out over 200 ms without scaling, because MyGo's dialog holds the panel inside its overlay. Under reduced motion every overlay fades in place. A closed overlay can stay visible for up to 200 ms, but it takes no input, is hidden from assistive technology, and returns focus at once |
| Notifications | Toast queue, actions, timeouts, pausing | At most 3 toasts show at once; queued toasts keep counting down |
| Styling a component's element | `.Style(…)` on the element a component returns, over nui's look | An `s.Dynamic` given there whose function first returns nothing stops MyGo from applying nui's later changes of look to that element, such as a theme or option change. Return at least one attribute from it, or restyle the part through its slot |

### Data and files

| Area | Supported | Not provided, or left to the app |
| --- | --- | --- |
| Calendar | Gregorian dates and ranges, day/month/year views, multi-month layout, range limits | No multi-date selection or separate year-month value. WeekStart defaults to Sunday; week numbers follow it, not locale rules |
| Table / Tree | Virtual lists with stable IDs. Table: multi-column and manual sorting, keyboard-sortable headers, focus-dependent selection colors, change notifications, loading content. Tree: linked selection for loaded nodes | No TanStack configuration, nui frozen-column API, multi-level headers, grouping, or tree drag and drop. Default Table configuration builds all columns of visible rows |
| Listbox / SelectMenu | String IDs, structural rows, filtering and ranking, cancellable item actions | No arbitrary objects or property paths. Case and diacritic folding, not full locale collation |
| Chart | Six chart types; category, value, and time axes; stacking; interactive legends; RTL; selection | No arbitrary TanStack definitions, dual or logarithmic axes, or brush zoom |
| FileUpload | Native selection and queue; type, size, and count rules; previews you supply; progress and cancel states | Your app handles upload, content validation, image loading, streams, and persistence. The website uses sample files |

### Layout and navigation

| Area | Current behavior and limits |
| --- | --- |
| Drawer | Dragged by a bottom handle; the content scrolls as a whole. No other edges, Vaul background scaling, or scroll-linked gestures. SnapPoints are height fractions, and snapping eases over 200 ms instead of a spring |
| Carousel / Splitter | Carousel buttons, keys, and autoplay can wrap, but dragging stops at the ends; jumping several pages slides across one page. No Embla plugins or ARIA tablist. Splitter has exactly two panes |
| NavigationMenu / Sidebar | Icon navigation, tooltips, child popovers, resizing, and an overlay below a width breakpoint. Horizontal menus open one native popup per item, without Nuxt UI's shared viewport animation. Routing and persistence are up to your app |
| Layout switching | Crossing a Sidebar breakpoint rebuilds its controls but keeps your model; focus returns to an available entry point. Scroll position and selection inside controls are not kept |
| Landmarks | Main, HeaderLayout, and FooterLayout are the main, banner, and content-information landmarks. A window should have at most one of each, so opt nested ones out with `.Role(ui.RoleGroup)`. NavigationMenu and Sidebar have no landmark role |
| Tabs | Panels are named after their tab and linked from it with `Controls`; real screen reader output is unverified |
| Other Nuxt UI features | No mega menu, CSS breakpoints, DOM slots, or NuxtLink layer. No Page, Dashboard, AI Chat, Editor, Content, color mode, or LocaleSelect components; use the theme and language APIs directly |

## Accessibility and motion

Components use MyGo's focus, keyboard, and native assistive technology semantics, and respect the system theme and reduced motion settings. The full screen reader experience has not been verified.

Under reduced motion, from the system or `Theme.Motion.Reduce`, components stop moving, scaling, sliding, and rotating, and keep fades, color transitions, spinners, and the Skeleton pulse, as Nuxt UI and MyGo do (see [Motion levels](foundations.md#motion-levels)). Accordion and Collapsible open at once there, where Nuxt UI keeps their height animation. `AppConfig.DisableAnimations` turns nui's animation off; MyGo's scroll glide and caret blink stop only if the app also calls `c.DisableAnimations()`.

`ui.RoleStatus` is a polite, atomic live region. The library's progress, error, empty, and loading messages keep stable identities, so each is read once when its text changes and stays silent when it first appears, clears, or rebuilds unchanged. CommandPalette and FileUpload also announce their messages once when they appear while exposed, Alert and Banner read a changed title or description once, and Chart announces keyboard selection but not pointer hover. These rules are checked headlessly; what VoiceOver, NVDA, Narrator, and Orca actually say has not been verified.

| Area | Current limitation |
| --- | --- |
| Multi-select lists | MyGo exposes no complete multi-selection metadata |
| Vertical Slider / RangeSlider | No orientation metadata |
| InputRating | A single-focus slider role instead of the web's radio group |
| Toggle / ToggleGroup | Enter activates unless a window or form shortcut claims it; no read-only mode (use Disabled) |
| Input / Textarea | The clear button is no stop of Tab and leaves the focus in the field, as MyGo's SearchField's; keyboard users select the text and delete it, and assistive technology presses the button by its name |
| Marquee | How repeated content is read needs verification |
| Tree | Tree roles, levels, selection, and the active item are exposed, but not `ui.Outline`'s expand and collapse actions |

Programmatic focus reveals the target and its focus ring with the minimum scrolling that fits the viewport (see [Focus and callbacks](inputs.md#focus-and-callbacks)). Apps can preserve the current scroll offset with `ui.Element.Focus(ui.FocusOptions{PreventScroll: true})` or persistent `ui.Handle.FocusWith(ui.FocusOptions{PreventScroll: true})`. Ordinary `Handle.Focus` and component ReturnFocus options, including Modal and Sidebar, still reveal their target by default.

Native Button and Toggle hold their pressed feedback during Space and activate once on release, ignoring repeated key downs. Unclaimed Enter activates on key down. Disabled or loading controls do not activate, including when that state begins during a hold. List-selection shortcuts retain their own behavior, and nui Tooltip remains suppressed on disabled anchors.

When you supply custom content, keep control names, focus, and interaction semantics intact, and check the contrast of custom colors. Mouse, keyboard, and browser preview tests do not replace screen reader testing on the target system.
