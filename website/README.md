# NuxtUI Go website

The bilingual component website is built with Nuxt 4, Nuxt UI 4, and Nuxt Content, and its live previews run this repository's Go components compiled to WASM. It has English and Chinese pages for 75 components and layouts, editors for every Options field, API tables, and complete Go examples you can copy.

The output is a static site: neither visitors nor the host need Go or Node, and Go users install the library as usual.

## Local development

Install the Go version required by the root `go.mod`, Node.js 24, and pnpm 10.33.3. Then, from the repository root, run:

```sh
pnpm --dir website install --frozen-lockfile
pnpm --dir website dev
```

Open the printed address. Vue and CSS changes reload automatically; after changing the Go library, the example registry, or the API descriptions, run `pnpm --dir website prepare:site` in another terminal and refresh.

## Formatting

From the repository root, run `task fmt:website` to format the frontend and `task fmt:go` to format Go code with goimports. You can also format the frontend directly:

```sh
pnpm --dir website format
pnpm --dir website format:check
```

Prettier formats Vue, TypeScript, JavaScript, CSS, HTML, and JSON. Generated pages, indexes, preview assets, and build output are not formatted; edit their sources instead. `check` includes the format check.

## Checks and static builds

```sh
pnpm --dir website check
pnpm --dir website generate
pnpm --dir website preview
```

- `check`: checks formatting, generated data, and WASM; type-checks TypeScript; compiles the 75 default examples; and type-checks the 3,000+ standalone examples generated from every field configuration with `go vet`, which is much faster than compiling them.
- `generate`: writes `website/.output/public/`, which you can deploy to any static host.
- `preview`: serves the static output at `http://127.0.0.1:4173/`.

Run the example regression tests with `CGO_ENABLED=0 go test ./internal/showcase/...` (in PowerShell, set `$env:CGO_ENABLED='0'` first), and view one example natively with `go run ./internal/cmd/sitepreview button`. Library checks still use `task lint:go` and `task verify`.

The regression tests render every enum, toggle, numeric bound, and empty text the editors offer, and check that input survives, actions are counted, menus, forms, and dialogs work, and narrow layouts keep their content in bounds. Keep option ranges to what each component supports; for example, inputs support `outline / soft / subtle / ghost / none`, not Button's `solid / link`. `test:snippets` runs these tests, compiles the default examples, and type-checks the configured ones.

## Where examples and docs come from

`internal/showcase/catalog.json` is the single source for examples: bilingual descriptions, option definitions, persistent state, setup code, and view templates. In a template, `{{parameter}}` becomes an expression that reads the live configuration in the preview, and a validated Go literal in the copyable code.

Each component's `description` states its purpose, `guide` is Markdown with basic usage and preview steps, and `note`, when non-empty, appears under "Things to know" with limitations and easy mistakes. Update both languages together, check button names, options, and preview results, and do not present example settings as component defaults.

`internal/cmd/genshowcase` generates the configuration types and enum registry from the sources and examples; a field coverage test catches anything missing. Data setup reruns only when the data configuration changes.

`internal/showcase/api-notes.json` holds bilingual API field descriptions. `internal/cmd/genwebsite` extracts public functions and Options from `ui/`, and the API tables tell Go zero values apart from effective defaults instead of guessing them. It also writes palette `swatches` into the generated `app/data/catalog.json`, taken from the Go palettes (shade 500, and the light primary of `WithBlackPrimary` for `black`), so the pickers match what the preview paints.

To add an example:

1. Add a registry entry with a stable ID, fill in the English and Chinese text, and list every allowed value for each option.
2. Put app state in `state`, collection setup in `setup`, and the synchronous view in `body`. Do not keep `ui.Element` or `*ui.Context` values.
3. Run `pnpm --dir website prepare:site` to update the compiled views, pages, and API, then run the checks.
4. If the example runs background tasks, cancel them in the generator's `Dispose` and add matching regression tests.

`internal/showcase/preview/generated.go` and `internal/showcase/field_types_gen.go` are generated; commit them with the example changes, and a test checks that they match the templates. The website's Markdown pages, JSON indexes, WASM, loader, and build output are generated too; do not edit or commit them.

Shared Options fields that do not apply to a component show a "does not apply" hint, and Go-native extensions are labeled. Field descriptions follow the component that uses them, not the type alias.

## GitHub Pages

The manual **Publish component website** workflow deploys the site. Set Settings → Pages → build source to GitHub Actions first; the verification workflow never publishes.

The base path defaults to `/<repository-name>/`; set the workflow's `base_path` to `/` to deploy at the domain root.

To verify the same path locally (PowerShell):

```powershell
$env:NUXT_APP_BASE_URL='/nuxt-ui-go/'
pnpm --dir website generate
pnpm --dir website preview
```

Then open `http://127.0.0.1:4173/nuxt-ui-go/`; the variable must be set for both commands. WASM file names include a content hash, and the host must serve them as `application/wasm`.

## Known limits

- Every public Options field is configurable, including nested objects, lists, UI/Style, icons, images, pointers, and callbacks (from presets). Arbitrary Go code cannot be compiled online.
- Unset fields keep the example's behavior, and reset removes overrides. An explicit `null` clears a value or unsets an Optional, while `false` and `0` stay explicit.
- Lists hold at most 100 items, and images are limited to 2 MB and 4096 pixels. Invalid options show an error and keep the last valid preview, and out-of-sync code cannot be copied.
- Changing color, size, or language keeps the preview's input and selections; switching components or resetting starts a new example. Editors keep each component's configuration for the browsing session.
- Previews run on MyGo's Web backend. File dialogs, assistive technology, fonts, and system input are limited by the browser, and FileUpload uses sample files.
- Background choice search runs in batches on the JavaScript event loop, not in Web Workers, so native timings do not describe browser performance.
- The page and option tables are keyboard-accessible HTML, but the Canvas preview is no substitute for accessibility testing on the desktop.
- Only one WASM instance loads, for the current example. If it fails, the description, API, and code stay readable, with a retry option.
