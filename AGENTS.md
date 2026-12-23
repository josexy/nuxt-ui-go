# AGENTS.md

This guide applies throughout the repository. Current task instructions take precedence. More specific guidance in a subdirectory applies within that directory.

## Project overview

NuxtUI Go is a native Go component library built on MyGo and styled after Nuxt UI v4. The module is `github.com/josexy/nuxt-ui-go`. Import `github.com/josexy/nuxt-ui-go/ui` as `nui`. In this guide, `ui` refers to MyGo.

Start with [README.md](README.md) for setup, [go.mod](go.mod) for the toolchain and dependencies, and [compatibility](docs/compatibility.md) for platform support and known limitations. Read only what the task needs.

| Area | Where to work |
| --- | --- |
| Components, themes, state and regression tests | [ui/](ui/) |
| API guides and built-in messages | [docs/](docs/README.md), [ui/locales/](ui/locales/) |
| Bilingual Go WASM website, shared controls and examples | [website guide](website/README.md), [internal/website/](internal/website/), [internal/showcaseui/](internal/showcaseui/), [internal/showcase/](internal/showcase/) |
| Runnable apps and private implementations | [examples/](examples/), [internal/](internal/) |
| Commands and CI | [Taskfile.yml](Taskfile.yml), [scripts/](scripts/), [workflows](.github/workflows/) |
| Icons, pinned assets and licenses | [Lucide](icons/lucide/README.md), [third_party/](third_party/) |
| Distributable component guidance | [nuxt-ui-go skill](skills/nuxt-ui-go/SKILL.md) |

## Scope and dependencies

- Inspect the working tree and relevant code first. Preserve existing edits and untracked files. Never reset the workspace to start clean.
- Follow existing package, Options and state conventions. Change public APIs, defaults or dependencies only as required. Update affected examples and docs in the same change.
- Keep installation reproducible with plain `go get`. Never commit a local `replace` directive or a personal `go.work` file.
- Check MyGo APIs in the pinned source. Run `go mod download -json github.com/egoist/mygo`, use its `Dir` field and read `ui/doc.go` plus the relevant implementation. For upgrades, review migration notes, lifecycle changes, platform behavior and license notices.
- Keep the MyGo version in `go.mod`. The website footer reads it there. Only the changelog and historical “since MyGo” notes should name versions in prose. Keep version metadata out of component references. Guard known runtime limitations with tests that name the docs to revisit when behavior changes.
- Before deleting a file, check code, scripts and docs for references. Use the Git-ignored `.work/` directory for verification artifacts and any temporary backups you need.

## Git and commits

- Get explicit user permission before committing, pushing, tagging or releasing. Permission to commit does not authorize a push.
- Keep each commit focused on one logical change. Review `git diff --cached` and exclude unrelated edits without disturbing the user's staged work.
- Follow Conventional Commits. Use `type(scope): summary` or `type: summary` when no single scope fits. Common types include `feat`, `fix`, `refactor`, `test`, `docs`, `perf`, `build` and `chore`.
- Write a concise, imperative subject in English. Name the affected component or feature and the specific change, e.g. `fix(ui): show the menu trigger's focus ring after Escape`. Avoid vague subjects such as `fix(ui): fix issues`.
- If the subject alone leaves out important details, add a body after a blank line. Explain why the change was needed, what changed and how it affects users or maintainers. Cover each significant part of the staged diff without listing every file.
- For breaking changes, add `!` before the colon and explain the impact and migration in the body.

## MyGo lifecycle and interaction

### State and ownership

- Views and components run once per mount. Plain `if` and `for` statements decide once. Keep app data in the window model and per-instance state in the component. Use `ui.NewSignal` for comparable values and `ui.NewSignalFunc` otherwise.
- Read signals, `Theme.Get()` and tracked context values (`Locale`, `Theme`, `Preferences`, `Direction`) in property bindings, `s.Dynamic`, `Theme.Style`, memos, `ui.Watch` or reactive conditions and keys. Handlers use `Peek` or `ui.Untrack`.
- Bind changing options directly. Use `ui.Show`, `ui.For` and `ui.DynamicOn` for structural changes. Key lists by unique business IDs independent of labels and order. Key `DynamicOn` by a comparable value so only the affected subtree remounts. Never wrap a component in `ui.Dynamic` to follow options.
- Write signals only from handlers, the apply step of `ui.Watch` or `c.Post` callbacks. Keep bindings, memos, paint and component bodies free of writes. Every effect must track a dependency.
- Capture the window’s `*ui.Context` with `ui.Current()` during construction. Keep it out of shared models. Start I/O, collection changes and submissions from handlers, `ui.Watch` or `ui.NewAsync`. Run slow work in a goroutine and publish through `c.Post` or `Window.Update`. Cancel work with `ui.OnCleanup` and reject results after data changes or window closure.

### Focus and input

- Prefer native widgets and Base APIs such as `ui.ButtonBase` and `ui.TextInputBase`. Preserve accessible names, inherited disabled state, focus, drafts and selections.
- Use mounted elements for `Ref`, `Focus`, `Focused` and `Bounds`. Never store elements in app models or use them after unmount. Fix lifetime errors at the source without validity guards or panic recovery.
- `Focus()` preserves the current ring state. For a handled key after a click, use [showKeyboardFocus](ui/focus.go) on the focused control or request `FocusVisible` when moving focus. Use `PreventScroll` independently. Preserve pointer behavior and let nested editors keep focus.
- Return focus according to how an overlay closed. A refused close or stale request must preserve editor focus. Give editable fields priority over single-letter shortcuts and respect IME composition. See [focus and callbacks](docs/inputs.md#focus-and-callbacks) and [overlays](docs/overlays-navigation.md).

## Components, themes, and internationalization

- Preserve global, local and instance precedence through `Theme`, `ComponentTheme`, `Decoration` and part slots. Use `Optional[T]` and `Set` to distinguish omission from explicit `false` or `0`.
- `BaseStyle` accepts constants only. Use `.Style(s.Dynamic(…))` for theme-dependent styles. State layers such as `s.Hover`, `s.Pressed` and `s.FocusVisible` take constants, override plain attributes and merge in MyGo’s fixed order. Nesting states panics.
- Pass a cached `*ui.Transition` to `ui.Animate` and give `ui.LivePose` directly to `Style`. Use DIP and account for text scale, light and dark themes, writing direction and the window’s [effective motion preference](docs/foundations.md#motion-levels).
- Add built-in messages to [en.json](ui/locales/en.json) and [zh-Hans.json](ui/locales/zh-Hans.json) with identical ICU parameter names and types. Leave app-supplied text unchanged. See [i18n](docs/i18n.md).
- Document differences from Nuxt UI using observed native behavior. State platform and accessibility limits explicitly.

## Website synchronization

For changes to component APIs, defaults, behavior or appearance, update affected demos, option editors, bilingual docs and copyable Go examples. Edit [catalog.json](internal/showcase/catalog.json) for examples and guides, [api-notes.json](internal/showcase/api-notes.json) for field descriptions, [internal/website/](internal/website/) for the interactive site and localization, and [website/](website/) for the HTML template, loading script and CSS. Follow the [website guide](website/README.md) for setup and generated output. If the site needs no change, explain why in the summary.

## Formatting and verification

Run Task commands from the repository root. Task sets `CGO_ENABLED=0`. Use the same setting for direct Go commands, except for race checks that require cgo. Verification and native tasks require Python 3.9+, formatting uses goimports, and linting uses golangci-lint v2. See [CI](.github/workflows/check.yml) for Linux packages.

### Tests

- Group tests by component or behavior in existing `*_test.go` files. Prefer descriptive names such as `menu_test.go` over release or migration suffixes. Separate tests when package boundaries, build tags or distinct fixtures warrant it.
- Test observable behavior. Use table-driven subtests for variants. When merging cases, retain distinct assertions and update references to the old names. Preserve platform-specific and lifecycle regressions.
- Use `ui.NewTester` and call `clean(t, tt)` to catch `Untracked`, `OwnedWrites` and `StaticEffects`. Exercise relevant pointer and keyboard paths, disabled and read-only states, controlled values, callback counts, identity and unmounting.
- For focus regressions, assert both the focus owner and the visible ring after the actual input sequence. `Tester.Focus` requests keyboard focus and can mask a missing ring.

### Checks by change

Batch related edits before testing. During iteration, run related tests together, e.g. `task test -- ./ui -run '^Test(Button|Select)'`. The filter limits execution, but Go still compiles the whole test package when its inputs change. Check that the filter matched the intended tests.

Apply the relevant rows below once the change is ready. Reuse passing checks while their inputs are unchanged, including when preparing a commit. After a fix, rerun failed checks and any checks affected by the fix.

| Change | Local checks |
| --- | --- |
| Docs or comments only | Check links, commands, examples, configuration and any affected generated references. Skip full tests, site builds and native windows. |
| Isolated Go implementation or test changes | Check formatting and run focused tests in the affected packages. For MyGo lifecycle changes, check the affected directory, e.g. `go tool mygo vet ./ui`. |
| Shared or cross-package logic, public APIs, dependencies, generators, build tools or scripts | Run `task lint:go` and `task verify` once for the batch. Apply the same checks before a code commit or PR. Verification already covers `task test` and MyGo vet. |
| Changes affecting the website, demos or published API | Run `task website:check`. If interactions or appearance change, use `task website:check -- -out website/dist` instead, run `go run ./internal/cmd/buildwebsite serve` and verify the affected flows in a browser. Skip site builds for tests and internal changes with no site impact. |
| Layout or platform interaction | Inspect rendered output and exercise native behavior on the target desktop. `task test:native` runs Gallery interactions. `task test:native -- --hidden-smoke` checks only the first frame. Both need a desktop session. |
| Shared state or concurrency | Run race checks on the affected packages where supported. |
| Scripts | Use the Python standard library, Python 3.9 syntax and LF endings. Pass argument lists to subprocesses. Account for path case, `.exe` suffixes, socket path limits and platform signals. Run `python3 scripts/test-native.py --help` in addition to verification. |

`task verify` checks Python syntax, gofmt, Go tests with `-vet=all`, MyGo lifecycle rules and files produced by `go generate ./...`. [CI](.github/workflows/check.yml) runs the full check with fresh test results and builds for Windows amd64, Linux amd64 and macOS arm64. Run `task verify -- --full` locally in place of `task verify` only for explicit requests, release validation or cross-platform issues.

Reuse the configured Go build cache across runs. Use `-count=1` only when fresh test results matter, such as when investigating a flaky test. Do not clear shared caches or change global Go settings unless the user asks.

Use `task --list` for all commands and `task modernize` to preview Go updates. `task fmt`, `task fmt:website`, `task lint:go -- --fix` and `task modernize:fix` edit files. Review the diff for unrelated changes. Report skipped or unavailable checks and why. Never claim an unexecuted check passed.

## Generated files and assets

Edit sources or pinned inputs and regenerate. Never edit generated files by hand.

| Output | How to regenerate |
| --- | --- |
| `ui/palette_gen.go`, generated Go files in `icons/lucide/`, `internal/showcase/field_types_gen.go` | `go generate ./...` runs `genpalettes`, `genicons` and `genshowcase`. These are the outputs checked for drift by `task verify`. |
| `internal/showcase/field_types_gen.go` and `internal/showcase/preview/generated.go` | To refresh stale Go files without building WASM, run `go run ./internal/cmd/genshowcase` then `go run ./internal/cmd/genwebsite`. Review and include changed Go outputs. The website check verifies both files and builds WASM. A separate `task website:build` is unnecessary. Keep generated site assets out of Git. |
| `skills/nuxt-ui-go/references/components/*.md` | After changes to component APIs, component guides or the catalog, run `go run ./internal/cmd/genskill` and `go run ./internal/cmd/genskill -check` separately from `task verify`. |

- Keep the distributable skill self-contained. Link only to files within the skill and omit repository paths.
- Keep palette and icon generation offline, deterministic and gofmt-clean. Review generated diffs and run relevant tests. Upgrade SVGs, manifest and license together. Preserve copyright notices and update [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) whenever a source or asset version changes.
