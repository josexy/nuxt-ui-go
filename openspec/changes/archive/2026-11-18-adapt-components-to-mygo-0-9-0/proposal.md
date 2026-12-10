# Proposal

## Why

Commit `236a356` moved NuxtUI Go from MyGo v0.8.3 to v0.9.0 and fixed DIP line rendering, but it did not address several other v0.9.0 changes. These change what nui's components already do without any change to nui's code. A comparison of the public `ui` API and of MyGo's `docs/ui` between the two versions found the following:

- `ui.RoleStatus` is now a polite, atomic live region.
- Programmatic `Focus` and `Handle.Focus` now scroll the newly focused element into view.
- `Element.ReadOnly` is now reported on custom controls.
- A keyed `ListState.Selected` now follows its item.
- A table's `Changed` now reports column moves and resizes.

v0.9.0 also adds landmark and tab-panel roles that nui's layout and Tabs components should use. Nothing here breaks the build. The changes are observable, though: duplicate screen-reader announcements, unexpected scrolling, and extra callbacks. They should be adapted and documented before the next release.

## What Changes

- **Live status regions.** Audit nui's 19 `RoleStatus` sites:
  - Chart's selection description stops being a live region, so a keyboard selection is no longer read twice (status plus `c.Announce`) and pointer hover is no longer read aloud.
  - Status messages that appear, disappear or change (CommandPalette searching and error, FileUpload reading and error, the Listbox and InputMenu status rows, the Select, Tree and Chart empty states) get stable keys and one persistent status element each. Each message is then read exactly once when it appears or changes.
- **Landmark and tab-panel roles.**
  - `Main` becomes `ui.RoleMain`, `HeaderLayout` becomes `ui.RoleBanner`, and `FooterLayout` becomes `ui.RoleContentInfo`.
  - Tabs content becomes `ui.RoleTabPanel`, named after its tab, and each tab trigger points at its panel with `Controls`.
  - The Gallery and website previews that nest these components opt out through the returned element.
- **Read-only semantics.** The Calendar and RangeCalendar day grid changes from `RoleTable` to `RoleGrid`, so its existing `ReadOnly(o.ReadOnly)` is reported, as Reka UI's `role="grid"` is. InputRating and the date/time segments already pass `ReadOnly`; they now report it, and regression tests will cover that.
- **Programmatic focus scrolling.** nui accepts MyGo's new scroll-on-focus behavior. Where nui moves focus (Form's first invalid field, roving focus in Tabs, Menu, NavigationMenu, Tree, date segments, focus returning from overlays), the focused control now scrolls into view as little as needed. Tests will check that focus restoration does not move a scroll container when the target is already visible. **BREAKING (behavioral):** apps that relied on focus never scrolling now see it scroll.
- **Table change reporting.**
  - `TableOptions.OnChange` now also fires once per finished column move, resize or double-click fit, because MyGo's table `Changed` reports those. This will be documented and tested; apps persist `TableState.List.Columns` from it.
  - The `OnActivate` row now follows its record across sorting, since the list's choice follows its key.
- **Documentation.** Update CHANGELOG, compatibility notes (re-verify the IME-cancel known issue; minimized windows on Windows/X11 no longer draw), and the bilingual website docs and API notes for the affected components. Regenerate the nuxt-ui-go skill references.
- **Not adopted here (follow-ups).** `ScrollbarStyle` for ScrollArea, Chart log/symlog scales, `OnUnmount`, `ListRow.Hovered/Pressed`, `RowClicked`, `ReplaceText`, `TruncateMiddle`, `FillEqually`, `SplitButton`, menu `Panel`, `DisableAutoDimming`, `Theme.WithAccent/WithPreferences`, and simplifying Marquee's visibility polling now that `InView` schedules frames.

## Capabilities

### New Capabilities

- `accessibility/live-status-announcements`: which component messages are live regions, when each is read out, and that nothing is announced twice.
- `accessibility/structural-roles`: landmark roles for the app shell components, tab panels tied to their tabs, and how an app opts a nested instance out.
- `accessibility/read-only-reporting`: read-only controls report read-only to assistive technology, including the Calendar day grid.
- `focus-scrolling`: how components that move focus programmatically scroll the focused control into view, and when they do not.
- `table-change-reporting`: which user actions fire Table's `OnChange` and `OnActivate`, including column layout gestures and an active row that follows sorting.

### Modified Capabilities

None. `openspec/specs/` has no existing capabilities.

## Impact

- **Code:** `chart.go`, `chart_selection.go`, `command_palette.go`, `command_parts.go`, `file_upload.go`, `listbox.go`, `listbox_parts.go`, `select.go`, `tree_view.go`, `menu.go` (empty status), `layout.go` (`Main`), `shell.go` (`HeaderLayout`, `FooterLayout`), `navigation.go` (Tabs), `date_time.go` and `calendar_views.go` (grid role), `data.go` (Table docs and tests only), focus call sites in `form.go`, `modal.go`, `popover.go`, `menu.go`, `sidebar.go`, `navigation.go` and `shell.go` (audit; changes only where a test shows a problem).
- **Locales:** possibly retire `contentNamed` (tab panels take their tab's name), following the catalog's compatibility practice for removed keys, in both `en.json` and `zh-Hans.json`.
- **Tests:** new `ui.NewTester` regression tests using v0.9.0's `Tester.UseScreenReader`, `Announcements`, `AccessAll` and `Access`.
- **Examples and website:** Gallery pages (`internal/gallery/pages_foundations.go`, `pages_advanced.go`, `layout_examples.go`, `foundations.go`), `internal/showcase` previews and API notes, bilingual docs under `website/`, `docs/*.md`, `CHANGELOG.md`, and the regenerated `.agents/skills/nuxt-ui-go/references/components/*.md`.
- **Public API:** no new exported symbols. Observable changes are the accessibility roles, live-region announcements, focus scrolling, and `Table.OnChange` firing on column gestures.
- **Dependencies:** none. MyGo stays at v0.9.0.
