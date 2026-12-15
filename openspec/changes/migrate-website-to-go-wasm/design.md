# Design

## Context

The [proposal](proposal.md) describes the motivation and compatibility impact. In the original site, `website/app/components/PreviewFrame.vue` sends settings to `internal/cmd/sitepreview/bridge_js.go`, which validates them, generates source code and updates the example. The iframe also isolates dialogs, focus and failures. Sharing a window between the site and the example changes the website requirements for DOM behavior and local retries.

`internal/gallery/native.go` already manages the directory, command search, palette, quick parameters and example lifecycle. The desktop Gallery uses English labels, supports multiple windows, caches example models per window and includes three composite examples. The website shows only components from `showcase.Catalog()` and retains only editor settings when visitors change components. At planning time, the catalog contained 75 components and 673 quick parameters. Builds and tests derive these counts from the catalog.

The original local preview binary measured about 39.35 MiB, or 8.64 MiB when compressed offline with gzip at level 6. No measurements for the full site were available at planning time. Earlier `js/wasm` compilation checks covered the Gallery, the preview entry point and the Markdown package. Browser interactions require separate verification.

## Goals / Non-Goals

**Goals**

- Use one example definition for the desktop Gallery, the browser and copyable programs. Keep all interactive state in Go and use the browser for platform services.
- Give visitors a clear loading state, preserve existing section links and let them switch examples repeatedly within one application.
- Test state transitions for edits, asynchronous results, navigation and unmounting independently. Preserve drafts and focus when unrelated settings change.

**Non-Goals**

The public API and defaults in `ui/` and upstream MyGo stay unchanged. Desktop window management and the extra composite examples stay in the Gallery. Online Go compilation, server-side search, account synchronization and full emulation of desktop assistive technology are outside the scope of this change.

## Decisions

### D1. Separate shared controls, the website and browser integration

| Location | Responsibilities |
| --- | --- |
| `internal/showcase/` | Keep the catalog, bilingual field descriptions, bindings, validation, source generation and generated `preview.Example`. Extend only shared configuration parsing or validation as needed. |
| `internal/showcaseui/` | Extract the directory, search item builders, palette and quick parameter controls from the Gallery. Accept a theme, data, language and read/write callbacks. Keep complex field editors and the code panel independently usable. |
| `internal/gallery/` | Retain native windows, composite examples, automation hooks, English labels, per-window model caches and cleanup when hidden. |
| `internal/website/` | Own the website session, pages, documentation, editors and active example. Keep routing and state in pure Go for desktop tests and isolate browser adapters in `*_js.go`. |
| `internal/cmd/website/` | Start one MyGo window and mount the website in the browser. Preserve `internal/cmd/sitepreview` for running a single example natively. |
| `website/` | Store the HTML template, basic CSS, startup script and static assets. Put generated output in the ignored `dist/` directory. |

Shared controls depend on `showcase` and `nui`. Each application assembles them independently, keeping the dependencies one-way. Using `examples/gallery` directly as the website entry point would bring in desktop caches, window commands and composite examples with large datasets while still requiring full field editing and documentation. Extract only the shared controls and let each application manage its own pages and lifecycle.

### D2. Generate minimal HTML entry points and component API data

Reuse `internal/cmd/genwebsite` to extract Go declarations, identify field owners, resolve zero values and source locations, and read versions from `go.mod`. Validate the catalog and generate the metadata and API files the application needs.

- Generate `index.html` for each localized home page and component route. Use `html/template` for the title, description, app manifest, localized startup messages, retry action and accessibility hooks. The application owns all navigation and documentation. Generate a small `404.html` with links to both home pages.
- Generate a bilingual API file per component containing only declarations, signatures, fields and source locations. Name files by content hash and provide a compact path index at startup. Load and cache data by the current ID. On failure, offer a retry in the API section. Discard stale responses after navigation.
- Keep the respective generators and consistency tests for `internal/showcase/preview/generated.go` and `field_types_gen.go`. Keep programs and reports used by the full checks in `.work/` and exclude them from deployment.

Read the embedded `showcase.Catalog()` once and index it by ID. Read guides, parameters and examples directly. Load and cache `Schemas()` when the visitor first expands all fields. This avoids decoding the catalog on each navigation and downloading the old generated index of roughly 2.86 MiB a second time. Move the two original JSON translation files into embedded resources in the website Go package. Check keys and placeholders in both languages at build time. The component library continues to own its built-in messages.

Validate catalog guides at build time with the MyGo Markdown parser, checking heading levels, supported constructs and link schemes. Render guides with `ui/markdown` in the application. Treat programs, signatures and user input as plain text. Generate standalone Go programs for compilation checks separately from the HTML.

### D3. Define startup, handoff and recovery

The [runtime specification](specs/website/wasm-runtime/spec.md) separates application startup from example loading. The HTML host provides `#mygo`, a skip link, status messages and a retry control. Read the saved appearance and set the background and `data-mygo-theme` before first paint. Remove the forced value in system mode and use system preferences when storage is unavailable.

1. Start the application on every known route regardless of query parameters. Show a localized loading indicator while it starts. With scripting disabled, explain how to enable JavaScript and retry.
2. Load the `wasm_exec.js` that matches the build's Go toolchain and the binary named by its content hash. Prefer streaming instantiation. If streaming is unavailable or the MIME type is incompatible, fall back to bytes from the same response. Report HTTP failures and module errors directly to avoid starting twice.
3. Reserve the actual viewport size for the mount point so the first frame has nonzero dimensions. Coordinate `OnReadyToShow` and `ShowInactive` with the first-frame notification. Hide the startup controls and reveal the canvas and skip link when the application can accept input on the current route. Completion of `go.run` signals that the application has exited. Readiness requires its own signal.
4. State the 45-second timeout in the loading message. If startup fails, times out or the application exits, hide and disable the canvas, show a localized error and offer retry. Reload the current URL to preserve the language, page and section while discarding the old execution environment. Ignore late readiness notifications after failure.
5. If an individual example fails to initialize, keep the space reserved by `demo.Height`, the parameters, documentation and current route. A local retry rebuilds only that example. Handle configuration errors as described in D6. A full restart guarantees recovery of the address, language and persisted appearance only. In-memory drafts may be lost.

An iframe per component would isolate failures but require copying settings between windows and complicate shared theming, keyboard handling and controls. Start the application once and provide explicit recovery for application failures.

### D4. Use paths for pages and fragments for sections

MyGo's `ui.Router` uses `#/...` for top-level pages and retains adjacent pages. That conflicts with the existing paths, section fragments and single active example. Share pure path parsing and formatting functions between the static generator and the browser. Use `syscall/js` to access the History API in the browser adapter and an in-memory history in tests.

- Strip the full deployment prefix, then recognize the optional `/en` prefix, component ID and five existing sections. Accept routes with or without trailing slashes. Show a not-found page for unknown IDs and generate a static `404.html` with directory links.
- Add one history entry when a visitor chooses a different component, language or section. Use `replaceState` for initial normalization. Combine `popstate` and `hashchange` events for the same address. History traversal, repeated destinations and passive scrolling must leave the history length unchanged.
- Use the component ID as the page identity. Exclude language, section and appearance from the example's mount key. On language changes, update site copy, the app locale, `lang`, the title, description and recovery messages together. Position sections after layout, allowing for the fixed header. When asynchronous API data arrives, adjust the scroll position only if the original request is still current.
- Register and release listeners with the host. Dispatch browser callbacks to the window thread and discard them if the page or window has expired. Build navigation URLs from the language, page and section. Never include editor values.

### D5. Keep page layout and theming independent

Wide screens use a fixed header, a component directory on the left, a scrollable main area and a table of contents on the right. The home page retains the introduction, installation command, Button code, feature summary and five catalog groups. Component pages retain the reading order of breadcrumbs, title, preview card, code, guide, API and adjacent component links. On narrow screens, move the directory into a dismissible navigation panel and make the table of contents collapsible at the top of the main area. Keep the main content mounted across breakpoints to preserve input.

| Page area | Controls and behavior |
| --- | --- |
| Header and directory | Use `nui.HeaderLayout`, `Sidebar`, `NavigationMenu` and `Breadcrumb`. The home page and adjacent component links share the catalog's category order. |
| Search | Use `nui.CommandPalette` for case-insensitive substring matches on names and descriptions in both languages. Group and sort results in catalog order and display them in the selected language. |
| Preview card | Use `nui.Card` for the palette, example, quick parameters, full set of fields and recent events. Expand long forms by group and scroll code and wide tables within their own areas. |
| Code and documentation | Use `nui.Tabs`, MyGo's `ui/syntax`, selectable monospaced text, `ui/markdown` and field tables with multiline descriptions. Show plain source if highlighting fails. |

Call `nui.App` once per window. Use green/slate for the site and apply `Config.Theme()` to the example and its overlays through `Theme.Derive` and `nui.Themed`. Keep primary and neutral palette choices across examples and restrict their effect to previews. Applying the Gallery's window-wide palette would also change navigation and code readability.

The site supports system, light and dark modes. Disable nonessential site transitions when reduced motion is active. Examples honor the component's effective motion preference. Reuse system fonts and verify Chinese text rendering.

### D6. Manage drafts, confirmed settings and live examples separately

| Lifetime | Data | When to discard |
| --- | --- | --- |
| Window | Route, search and navigation state, language, appearance and preview palette | On a full restart. Persist only the appearance preference. |
| Each visited component | Editor draft, last valid parameters and overrides, validation messages | When the component is reset or the session ends. |
| Active example | `preview.Example`, `showcase.Config`, run ID, current code, events and cancellation functions | On a component change, reset, retry or close. |
| Mounted controls | Element references, focus return targets, local editing and scroll state | When the owning view unmounts. |

Use `ui.DynamicOn` to remount the example only when the component ID or run ID changes. Before unmounting on a component change, invalidate old callbacks, call `Deactivate`, cancel work and clear notifications. Reuse the idempotent cleanup registered through `Runtime.Begin` and release remaining resources when the window closes. On return, create a new example from the last valid parameters and current global settings. Restore errors for invalid drafts or revalidate pending edits. Reset clears only the current component's draft, overrides, events and runtime state.

Apply edits in four steps.

1. Copy the changed field paths into the draft, increment the revision and disable copying immediately. Identify each edit by component ID, run ID and revision. Preserve local input drafts and coalesce consecutive text edits where useful.
2. Combine the draft with the current language, appearance mode and palette. Run `Demo.Normalize`, check that visitors can exit the example and run `Demo.Source`. Prepare both the snippet and the complete program. Only the latest successful result may call `Config.Set`, replace both code samples, clear errors and enable copying in a single window callback. Reuse `showcase.Data` collection keys and rebuild only the changed data.
3. On validation or generation failure, retain the last valid preview and code, show the error and keep copying disabled. Language and appearance changes can still use the confirmed configuration independently of an invalid draft. Code tabs only change the visible sample. Use `WriteClipboardThen` to report the actual result of copying the confirmed source verbatim.
4. `SetReport` callbacks may arrive from worker threads. Post them to the UI thread using the context captured at mount, filter by run ID and retain the five most recent events. Check the corresponding request identity for asynchronous file reads, documentation loads and code generation. Write signals only in handlers, the apply callback of `Watch` or posted callbacks.

A single mutable configuration would let invalid edits overwrite confirmed values. Keeping the draft and valid snapshot separate preserves the difference between an omitted key and an explicit clear without inferring editing intent from `Config.Settings()`.

### D7. Build editors from existing field metadata

Use `Demo.Controls` for text, choice, boolean, optional boolean, integer and decimal quick parameters. Use `Input`, `Select`, `Switch`, `InputNumber` and localized labels to convey length limits, bounds and step sizes. Derive the field tree from `Demo.Bindings()` and `showcase.Schemas()`. Convert option expressions into editable values alongside the existing Go parser. This avoids duplicating the string heuristics in `ComponentPlayground.vue` or writing a separate form for every component.

- Identify each field by binding ID and full path. Overrides take precedence over quick parameters and example defaults. Show “Custom” when reverse mapping fails. Changing a quick parameter clears only its bound overrides. Reset removes the key. Preserve explicit `null`, `false` and `0` values.
- Search names, types and descriptions in both languages. Track the active reference path to prevent cycles. Preserve conditions, reference-only guidance and callback presets. Use stable business IDs for list items or assign editor IDs independent of order when none exist. Preserve example-owned builder functions during reordering.
- Retain support for nested objects, pointers, optional values, fixed arrays, lists, maps, style slots, icons, colors, durations, flags and images. Filter slot names by component and remove a slot when its last property is cleared. Open the browser file picker on user action, read images locally and check file size and decoded dimensions. Keep sample files in the FileUpload example.
- Mount large field groups on demand. Preserve edits across collapse, filtering and scrolling. Validate the editable subset separately from the complete reference. Protect application-owned signals, window objects and builder functions from arbitrary replacement.

### D8. Manage window-wide interaction and browser accessibility

The `ui.DialogBase` used in `ui/modal.go` extends its backdrop, focus and input handling across the whole window. Preserve this behavior. Clipping the backdrop would give a misleading impression of a local modal. Check the final configuration for a usable exit before opening a dialog, including nested CommandPalette dialogs. Count example actions such as Save in Modal and Done in Drawer or Slideover. If outside dismissal and Escape are disabled, the close button is hidden or disabled, and no completion action is available, reject the combination and explain why. Define usable exits per example because an arbitrary Footer may have no close action.

- Route the site search shortcut through one dispatcher. Disable automatic shortcut registration in the site's command palette and use the current focus scope and the example's effective shortcuts to determine priority. Respect the modal's keyboard scope and leave IME composition uninterrupted. On refused dismissal, preserve editor focus. On successful keyboard dismissal, restore focus and a visible ring to the trigger. Invalidate pending focus returns when browser navigation leaves the page.
- Mount one `ToastViewport` per window and call `SetHostedToastViewport(true)` to host example notifications. Preserve the Toast example's position, width and slots. Clear old notifications before navigation. Show copy feedback next to the corresponding site button to avoid conflicts.
- MyGo's web backend uses a Canvas and a textarea for input. Its `UpdateAccessibility` does not expose a browser accessibility tree. When the app is ready, make “Skip to content” the first focusable HTML link and transfer focus to the current main area on activation. Keep a live status region for browser announcements.
- Provide localized semantics in Go for the current page, expanded navigation, focused quick parameters and external links. Use the browser adapter to synchronize focused control names and brief status announcements. Announce each new event once and clear stale information on navigation. Set `aria-current` on the browser’s current-page indicator. Test with a keyboard and available screen readers. Record untested cases separately and document the limits of Canvas compared with native HTML.

### D9. Generate and verify a deployable directory with Go

Use `internal/cmd/buildwebsite` to coordinate host-side generation, cross-compilation, static output, verification and local preview. Map the development, check and build tasks to the corresponding Go subcommands. CI can run them directly without installing Node.js. Keeping the command names reduces migration work for developers and documentation authors.

1. Run `genshowcase`, then `genwebsite`, compile the browser application and write the final entry pages. Set `GOOS=js GOARCH=wasm` only for the compiler subprocess. Retain `CGO_ENABLED=0`, `-trimpath`, `mygo_noinspector` and linker flags that reduce binary size. Ordinary Go checks must work before website files have been generated.
2. Copy the loader runtime from the Go toolchain used for the build. Name the binary and related assets by content hash. Stage intermediate files in `.work/website/`. After verification, write only the complete output of the current build to `website/dist/`. Constrain writes to the intended directories and preserve user-owned untracked files. A plain `check` discards the staged site. With an explicit `-out` path, `check` installs that same site only after bundle validation, package tests and all example checks succeed.
3. Use the default root path (`/`) in CI and on the custom domain. Keep `WEBSITE_BASE_PATH` and the legacy `NUXT_APP_BASE_URL` fallback available for separate local builds. Serve only the configured root in development and handle paths, MIME types and caching correctly. Allow long-lived caching for hashed assets and require revalidation for HTML. Compression depends on the static host.
4. Port default program compilation, configuration matrix generation, report reconciliation and `go vet` from `check-snippets.mjs`. Retain checks for stale generated files, translation keys and static asset references. Replace Nuxt-specific type checks with Go tests, a WASM build, static page checks and real browser acceptance tests. Keep `fmt:website` for maintained files and document its coverage.

## Risks / Trade-offs

| Risk | Mitigation and acceptance criteria |
| --- | --- |
| First visits require the Go runtime before content is available | Show the localized loading state immediately. Measure transfer sizes and time to interaction for cold and warm starts, deep links and repeated navigation. Check errors and retry on a slow or interrupted connection. |
| Complex edits can block the browser event loop | Coalesce successive edits, defer large field groups and bound concurrent work. Measure edit latency for the full SelectMenu editor, Table and Tree. A Go goroutine does not guarantee a browser background thread. |
| Work from the previous example can affect a new page in the shared window | Test rapid navigation, repeated resets, browser Back, delayed callbacks and revisits to the same component. Verify one active example, one notification layer, no duplicate actions and no stale focus. |
| Entry metadata or API data can disagree with the application | Verify localized titles and descriptions, API fields and signatures, source lines, default programs and section links against the catalog. |
| The canvas limits browser find and screen reader access | Preserve keyboard navigation, announcements and code selection. Document the limits and record untested scenarios. Verify the shared controls separately in native windows. |

## Migration Plan

1. Record a baseline while the original site is available. Extract shared controls and build the home page, Button, Input and Modal in a separate output directory. Start from deep links and exercise editing, copying, dialogs and recovery.
2. Add the full catalog, field tree, documentation, history and bilingual resources incrementally. Check the [navigation](specs/website/navigation/spec.md), [playground](specs/website/component-playground/spec.md) and [reference](specs/website/component-reference/spec.md) specifications alongside the unchanged home page, appearance and configuration requirements.
3. Once the replacement build and checks cover the original behavior, switch the Task commands and the website workflow. Remove unreferenced Vue, Nuxt, loader and bridge files. Retain the native debugging entry point. Verify a clean checkout works without the previous generated directories.
4. Filter the website workflow by the site assets, Go packages and embedded data used by the build, generators, module files and the workflow file. Keep validation for pull requests that change only related Go tests. Use a single checked build for both events. Only a successful push to `main` may upload and deploy the resulting artifact. Group runs by pull request and serialize production deployments separately. Keep Pages write permissions on the deployment job alone. Record the last working release and deployment root before switching over. Block the merge if deep links fail, overlays cannot be closed, incorrect code can be copied or startup fails. To roll back a deployed site change, merge a revert through the same workflow. Always deploy HTML, runtime, data and binary from the same build.
