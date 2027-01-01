# NuxtUI Go website

One Go WebAssembly application renders the bilingual directory, command palette, editors, guides, API reference and live components in a MyGo window. Each HTML entry point provides page metadata, a mount point and localized startup and recovery controls. The browser needs JavaScript, WebAssembly and the Go toolchain’s matching `wasm_exec.js`.

## Local development

Use the Go toolchain from [go.mod](../go.mod) and run these commands from the repository root. Task sets `CGO_ENABLED=0`. Set the same variable for direct Go commands. Linux checks use Pango and the fonts listed in the [website workflow](../.github/workflows/website.yml).

```sh
task website:dev
```

Open the printed local URL. The default is `http://127.0.0.1:4173/`. To change the port use `task website:dev -- -addr 127.0.0.1:4174`. After editing, run `task website:build` in a second terminal and refresh. The development server reads the new distribution on the next request. There is no hot reload.

| Previous frontend script | Current command | Result |
| --- | --- | --- |
| `install` | No frontend install | The Go module supplies dependencies |
| `dev` | `task website:dev` | Build and serve the local site |
| `prepare:site` and `generate` | `task website:build` | Update generated Go files and assemble `website/dist/` |
| `preview` | `go run ./internal/cmd/buildwebsite serve` | Serve an existing output with its build prefix |
| `check`, `typecheck` and `test:snippets` | `task website:check` | Check formatting, Go code, generated files, references and programs, then verify the WebAssembly bundle |
| `format` | `task fmt:website` | Format website Go sources, indent locale JSON and normalize trailing whitespace in the HTML, CSS, SVG and loading script |

For development without Task use `go run ./internal/cmd/buildwebsite` followed by `dev`, `check`, `build`, `serve` or `fmt`. Put flags before the subcommand. Run `go run ./internal/cmd/sitepreview button` for the native version of one example.

## Generating and checking the site

1. [genshowcase](../internal/cmd/genshowcase/) reads the public component types and catalog and generates `internal/showcase/field_types_gen.go`.
2. [genwebsite](../internal/cmd/genwebsite/) writes `internal/showcase/preview/generated.go`. It extracts declarations, signatures, fields and source lines from [ui](../ui/). It reads the footer version from [go.mod](../go.mod). Both generated Go files belong in Git.
3. [buildwebsite](../internal/cmd/buildwebsite/) builds [the browser entry](../internal/cmd/website/) for `js/wasm` with `mygo_noinspector`. It stages the HTML, stylesheet, [favicon](favicon.svg), binary, matching runtime, loader and per-component bilingual API files under `.work/website/`. Each asset URL includes a content hash. The build verifies resource links before installing `website/dist/`. Local changes inside a generated release prevent automatic replacement. Keep custom files outside it.
4. `task website:check` verifies both checked-in files without overwriting them. It compiles every default program printed by the generator. The live configuration tests write supported fields, collection data, cleared and nested examples, and black primary variants to `SHOWCASE_SNIPPETS_DIR` in a temporary directory. The command checks both reports against the catalog and runs `go vet` on the programs. If either Go file is stale, run `go run ./internal/cmd/genshowcase` then `go run ./internal/cmd/genwebsite` to update both without building WASM. Review the diff and rerun the check.
5. A plain check discards its temporary site and leaves `website/dist/` alone. To keep the verified build, run `task website:check -- -out website/dist`. This is the same command CI runs via `go run ./internal/cmd/buildwebsite -out website/dist check`. It installs the staged site only after all checks pass. Preview it with `go run ./internal/cmd/buildwebsite serve` to avoid recompiling WASM.

## Startup and navigation

Each route starts the same application. While the binary loads, the page shows a localized loading indicator in the saved appearance. A startup failure or timeout shows an explanation and a retry action. With scripting disabled, the page asks visitors to enable JavaScript. Once the application is ready, the first Tab stop skips to the main content. See [browser accessibility](../docs/compatibility.md#browser-accessibility).

The Chinese overview lives at `/` and the English overview at `/en/`. Each has a `components/{id}/` path. Existing links to `#preview`, `#parameters`, `#code`, `#usage` and `#api` still work. `#code` opens the Code tab of the preview card. Opening a section creates a browser history entry. Scrolling only updates its highlight. The URL contains no editor values. Query parameters do not change how the page renders.

## Shared controls and state

[showcaseui](../internal/showcaseui/) supplies the shared directory, search actions, palette choices, quick inputs and notification options. The desktop Gallery caches each window’s example models. It also has desktop-only compositions. The [website](../internal/website/app/) keeps one active example and separate settings per component. Both hosts install one Toast viewport.

- The website retains an input draft or a button count while changing language, appearance, palette or parameters. Leaving a component cancels transient work. Returning creates a fresh example with its saved settings. Reset clears only that component’s edits and event log.
- Invalid input leaves the previous verified preview and code visible. Copy stays disabled until the edit is corrected or reset. A failed example can be retried locally. A failed application startup, a 45-second timeout or an unexpected exit offers a restart at the current address. If an API file fails to load, retry that section independently. Restart restores the URL and saved appearance. In-memory edits can be lost.
- FileUpload uses sample files. Image options can read a local PNG, JPEG or GIF up to 2,000,000 bytes and 4096 pixels on each axis. The browser sends no image to a server. Browser fonts, input methods and assistive technology can differ from desktop. Search work shares the browser event loop.

## Editing examples

[Catalog entries](../internal/showcase/catalog.json) define bilingual descriptions, Markdown guides, optional notes and the Go example. [API notes](../internal/showcase/api-notes.json) describe fields. Keep matching keys and placeholders in both [site locales](../internal/website/locales/).

1. Give each entry a stable ID and public symbols. Define signals in `state`, initialization in `setup` and editable collections in `data`. List allowed choices for every control. An entry with more than six controls names up to six in `quick`, in reading order, to show beside the preview. The rest appear under All fields. Put the view in `body` and keep references to elements and contexts local to mounted views.
2. Each `{{parameter}}` becomes a validated literal in copied code and a reactive configuration read in the preview. Use it in a component Options literal, as a whole call argument such as a label, or in a tracked getter such as `theme.Style`. A plain `if` in the view runs once. The generator rejects untracked placeholders.
3. Start each guide with a short basic usage section. The page shows only that section and keeps the remaining sections, the note and the browser limits under More details.
4. The preview is as tall as its content. `height` sizes the Gallery and the native preview.
5. Show the current value or the result of an action in the preview, not how often a callback ran. Visitors watch callbacks by setting them to record events under All fields. Tests count them the same way, through `record` in the preview tests. Button keeps its click count as the sample of app state.
6. All fields can edit supported options and list literals directly or through an unambiguous variable or getter. The example owns borrowed signals, table state and content builders. FieldGroup items can be reordered or removed. New builders require Go code. `data` runs again only when its own collections change.
7. Slots are filtered by component in [slots.go](../internal/showcase/slots.go). Set colors by hex or choose a theme token such as `Info`. Clearing the final property removes that slot from the live component and copied source.
8. Cancel work with `ui.OnCleanup` or the example’s generated disposal callback. Update both languages, run `task website:check -- -out website/dist` and verify the affected interactions in a browser using the checked build.

## Browser smoke test

Try Button twice and edit its label, open the Code tab and return to Preview to confirm the count remains, then search for Input and type a draft. Change language and appearance, follow a section link and use Back. Verify the draft remains until the component changes. In Modal turn off dismissal and the close button, edit the project name, press Escape, then use Tab and Enter on Save. Check the returned focus ring. Repeat at phone width. Block the WASM download, open a nested component URL, then unblock the download and retry. Confirm the requested language, component and section are restored. Check FileUpload with sample files, Table column resizing and Tree cancellation.

## Deployment and rollback

Serve the contents of `website/dist/` together. Use `application/wasm` for the binary, immutable caching for hashed assets and revalidation for HTML. Static hosts can compress the assets. Where Cache Storage is available, the loader keeps one successfully started, content-hashed binary per deployment prefix. If storage is blocked or full, the browser can still fetch the binary. Directory indexes and the generated `404.html` work without a server-side application or rewrite rules.

GitHub Pages serves [nuxtuigo.gofunc.site](https://nuxtuigo.gofunc.site/) at the domain root (`/`). The build defaults to this path. No deployment input is required.

The [website workflow](../.github/workflows/website.yml) watches site assets and code, the showcase, UI components, icons, API extraction, generators, build tools, Go module files and the workflow itself. Changes confined to Markdown, OpenSpec or the desktop Gallery skip website CI. The [library checks](../.github/workflows/check.yml) run independently.

- Pull requests that touch watched inputs, including Go tests, run the checked build. A newer run for the same pull request cancels the older one. Pull requests skip upload and deployment.
- Pushes to `main` use the same path filters with one additional exclusion for Go tests. A matching push runs the checked build, verifies that the tracked generated files are unchanged and uploads `website/dist/`. The deployment job publishes that exact artifact to GitHub Pages. A failed check or build leaves the live site unchanged.

To preview the production layout locally, run `task website:dev` with the default settings. For a separate installation under a subdirectory, the local build still accepts `WEBSITE_BASE_PATH` and falls back to `NUXT_APP_BASE_URL`.

To roll back a site change, revert it through a pull request and keep the website workflow in place. Merging the revert into `main` publishes a complete replacement. Verify both home pages, a nested component URL, a refresh and an interaction. Keep HTML, scripts, styles, data and the WASM binary from the same build.

For a pre-migration recovery, the last locally verified revision is `bf6f7cd912e25099293d746e148f49fe47c03747`. Build that revision in its own checkout using its original commands and lockfile, and use the entire `website/.output/public/` distribution at the domain root.
