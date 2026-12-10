# Design

## Context

`go.mod` already pins `github.com/egoist/mygo v0.9.0`, and the build, `task verify` and existing tests pass against it (commit `236a356`). This design covers only the runtime differences from v0.8.3 that reach nui's components. They come from comparing `go doc -all` of `ui`, `ui/chart`, `i18n` and the root package, the `docs/ui/*.md` diffs, and the sources of `ui/input.go`, `ui/ref.go`, `ui/list.go`, `ui/table.go` and `ui/access.go` in the two module directories.

| v0.9.0 change | Where it reaches nui today |
| --- | --- |
| `RoleStatus` is a polite, atomic live region. A status is identified by its element, a status is not read when it first shows, and clearing it reads nothing | 19 `Role(ui.RoleStatus)` sites, most built with `ui.Text(c, …)` and no `c.Key`. Chart's description is a status *and* calls `c.Announce` |
| `Element.Focus` and `Handle.Focus` (via `applyFocusRequests`) reveal the element when focus moves, unless a pointer button is held. `FocusOptions{PreventScroll}` exists on `Element.Focus` only | about 80 focus call sites in 26 files |
| `Element.ReadOnly` on a non-editor reports `aria-readonly` for combo box, check box, switch, slider, stepper, radio group, list box, grid, tree grid, and cells of a grid. It does not report on a `RoleTable` | InputRating (`RoleSlider`), date segments (`RoleStepper`), Calendar grids (`RoleTable`, so ignored) |
| Keyed `ListState.Selected` follows its item and becomes `-1` when the item leaves | Table's `OnActivate` (`data.go`), which already guards `-1` |
| A table's `Changed` reports a committed column move, resize or fit once | Table's `table.OnChange`, which forwards to `TableOptions.OnChange` |
| New roles `RoleMain`, `RoleBanner`, `RoleContentInfo`, `RoleComplementary`, `RoleTabPanel` | `Main` (no role), `HeaderLayout` and `FooterLayout` (no role), Tabs panels (`RoleGroup` named "{name} content") |

## Goals / Non-Goals

**Goals:**
- Make each behavior in `specs/` hold under MyGo v0.9.0, proved by `ui.NewTester` tests that use `UseScreenReader`, `Announcements`, `Access` and `AccessAll`.
- Keep the public Go API unchanged: no new exported symbols or options.
- Keep layout, styling and focus identical except where a spec says otherwise.

**Non-Goals:**
- Adopting the optional v0.9.0 APIs listed under "Not adopted here" in the proposal.
- Giving `NavigationMenu` `RoleNavigation`, or `Sidebar` `RoleComplementary`. `RoleNavigation` predates v0.9.0. Sidebar mostly holds navigation, and choosing between `navigation` and `complementary` needs its own parity review against Nuxt UI.
- Changing Marquee's documented once-a-second build cadence, even though `InView` now schedules frames itself.

## Decisions

### D1. Status messages get a stable key. Messages that appear are announced explicitly
Every status site gets a `c.Key` with a fixed name (for example `"status-searching"`, `"status-error"`, `"empty"`), so siblings that come and go cannot change which status MyGo sees.

The two kinds of message are handled differently:
- **Transient messages:** CommandPalette searching and error, FileUpload reading and error. The component also calls `c.Announce(text)` once on the build where a message goes from absent to present. It keeps a per-message "was shown" bit in the component's existing `ui.Local` memory. MyGo then reads later text changes on its own, and clearing reads nothing.
- **Empty and loading states:** these only get the key, with no announcement on appearance (spec: they are not read when they first appear).

*Alternative considered:* an always-built, initially empty status container whose text later changes. This is the canonical ARIA pattern and needs no `Announce`, but an empty child still takes the parent's `Gap` and would shift layout in Modal and FileUpload bodies. A shared helper (for example `statusText(c, key, text)`) keeps the key and role in one place.

### D2. Chart's description is plain text, not a status
`chart.go` drops `Role(ui.RoleStatus)` from the description line and keeps its reserved `MinHeight`. The keyboard-only `c.Announce` calls in `chart.go` and `chart_selection.go` remain the single source of announcements, and the plot area keeps exposing the description through `Value`.

*Alternative considered:* keep the status and remove `Announce`. That would read pointer hovers, which the spec forbids.

### D3. Landmarks are on by default. Callers opt out through the returned element
`Main` sets `RoleMain`, `HeaderLayout` sets `RoleBanner`, and `FooterLayout` sets `RoleContentInfo`, each on its root. These components already return their root `ui.Element`, so an app replaces the role in the same build with `nui.HeaderLayout(…).Role(ui.RoleGroup)`. That needs no new option and matches Nuxt UI, whose `UMain`, `UHeader` and `UFooter` render `<main>`, `<header>` and `<footer>`.

The Gallery opts out in `pages_foundations.go`, `pages_advanced.go` and `layout_examples.go`. Its own `foundations.go` `Main` stays the window's one main landmark. Website previews need no opt-out: `internal/cmd/sitepreview` opens one window per demo, and each Main, Header or Footer demo builds one instance. Copyable website examples therefore show the default landmark usage. A test checks that a role set after the call wins and that layout is unchanged.

*Alternatives considered:*
- An opt-in `Landmark` option: adds API to three option structs plus the website editors, and `Main` has no options struct.
- Leaving the roles off: forgoes the v0.9.0 benefit.

### D4. Tab panels use `RoleTabPanel`, named by the tab, linked with `Controls`
In `navigation.go`, each rendered panel becomes `Role(ui.RoleTabPanel).Label(it.Label)`. The Tabs build keeps a map from item ID to trigger element, local to that one build call (never persisted). After building a panel it calls `trigger.Controls(body)`. Panels that are not built (no content, or not active without `KeepMounted`) get no `Controls`. Hidden kept-mounted panels stay `Hidden(true)`, and MyGo leaves them out of the accessibility tree.

The default panel name becomes the tab's label. The `contentNamed` message stays in both locale files as a legacy key, following `emptyMessage` in `i18n.go`: if the app's catalog overrides `contentNamed` (its text differs from the bundled one), the panel keeps `namedMessage(c, "contentNamed", it.Label)`. Otherwise it uses `it.Label`. Apps that customized the old panel name keep their text, as with the v0.0.1 empty-state keys.

### D5. Calendar grids become `RoleGrid`
`date_time.go` (day grid) and `calendar_views.go` (month and year grids) change `RoleTable` to `RoleGrid`. Their rows, column headers and cells keep their roles. MyGo turns cells inside a grid into grid cells, which report read-only and selected. This matches Reka UI's `CalendarGrid` (`role="grid"`) and makes the existing `.ReadOnly(o.ReadOnly)` effective. No keyboard handling changes.

### D6. Accept MyGo's focus reveal. Fix only what tests show
Programmatic focus now behaves like the web's `element.focus()`. In nui's flows:
- **Roving focus and Form error focus:** the reveal is what upstream Nuxt UI does.
- **Focus returned from overlays:** MyGo scrolls "as little as shows it", so a target that is already visible does not scroll.
- **Focus kept every frame:** MyGo reveals only when focus moves.

So no blanket `PreventScroll` is applied. The tests in `specs/focus-scrolling` decide. If one fails at a site that holds an `Element`, that site uses `Focus(ui.FocusOptions{PreventScroll: true})`. If it fails at a site that only holds a `*ui.Handle` (Modal and Sidebar `ReturnFocus`, Menu triggers), the site uses `c.Resolve(h).Focus(ui.FocusOptions{PreventScroll: true})` when the handle's element is already built in this pass, and `h.Focus(c)` otherwise. `Handle.Focus` takes no `FocusOptions` in v0.9.0; that gap is recorded in `docs/compatibility.md` rather than worked around with panics or validity checks.

### D7. Table needs no code change, only tests and documentation
`data.go` already re-sorts idempotently in `OnChange`, calls `OnSortChange` and `OnSelectionChange` only on real differences, and guards `*s.List.Selected` against `-1`. So a column gesture calls `TableOptions.OnChange` once and nothing else. Tests pin this down, and the documentation states that `OnChange` now fires on column gestures and shows persisting `TableState.List.Columns` from it.

*Alternative considered:* filtering column-only changes out of `OnChange`. That would hide the only nui-level signal for saving a column layout, and it diverges from MyGo's `Changed`.

### D8. Re-verify the IME-cancel known issue headlessly
A probe test does: select text, `Tester.Compose("x", 1)`, `Tester.Compose("", 0)`, then compare the text. If v0.9.0 keeps the selection, `docs/compatibility.md` drops the known issue but keeps "verify native IMEs on target systems". Otherwise the note stays, reworded for v0.9.0. Either way the probe stays as a regression test.

## Risks / Trade-offs

- **[Risk]** `c.Announce` on appearance (D1) might double up with MyGo on a platform that does read statuses when they first show. → Mitigation: the tests assert exactly one announcement through `Tester.UseScreenReader`. The compatibility docs keep saying real screen-reader output is unverified.
- **[Risk]** Apps that build several Headers or Footers per window (for example inside cards) now expose several banners. → Mitigation: CHANGELOG migration note and component docs show the `.Role(ui.RoleGroup)` opt-out. The skill reference documents it.
- **[Risk]** Changing the Tabs panel name from "{name} content" to "{name}" changes what screen readers say, and how tests that find panels by name address them. → Mitigation: update nui's tests and the Gallery native tests. Call it out in the CHANGELOG.
- **[Risk]** `RoleGrid` could make some screen readers enter application or focus mode on the calendar. → Mitigation: this is the ARIA date-picker pattern Reka uses. Note it in the docs as unverified on real screen readers.
- **[Trade-off]** Accepting the focus reveal means apps see new scrolling in flows nui does not cover. → Mitigation: mark it **BREAKING (behavioral)** in the CHANGELOG, with the `FocusOptions{PreventScroll: true}` escape hatch for app code.

## Migration Plan

1. Land everything in one change under the CHANGELOG's "Unreleased" section, with a "Migration notes" subsection: landmark opt-out, Tabs panel naming, Table `OnChange` on column gestures, focus reveal.
2. No data or format migration is needed. Rollback means reverting the change. MyGo stays at v0.9.0 either way.
