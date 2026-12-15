# Proposal

## Why

The original site runs NuxtUI Go only inside the preview frame, so visitors use Vue controls to search, edit parameters and switch themes while the site synchronizes settings and code across two runtimes. The desktop Gallery already implements most navigation and quick controls in Go, giving the site a way to demonstrate how these components work together.

## What Changes

- Run the home and component pages in one Go WebAssembly application. Use NuxtUI Go for the catalog, search, themes, previews, parameter editors, event log, code and documentation. Reuse the running application across page changes and mount only the active example.
- Share navigation, palette and quick parameter controls with the desktop Gallery. Preserve its multiple windows, composite examples and draft caches. Keep each component's website settings for the duration of the browsing session.
- Use the existing Go data, validation and code generation logic directly in the editor. Retain all examples, editable fields, read-only guidance, bilingual guides, API tables and standalone Go programs.
- Generate minimal HTML in Go for the existing Chinese and English routes. Show loading status, errors and retry controls. Render navigation, examples, code and documentation in the WASM application. Preserve URL formats for navigation, language changes, section links and browser history.
- **BREAKING** Remove the preview iframe and its internal messaging protocol. Example modals cover the application window. Visitors can retry an individual example after a local failure. If the WASM runtime exits, the application must restart. Page content requires JavaScript and WebAssembly. Document the limits of browser find and screen readers on Canvas.
- **BREAKING** Remove Nuxt, Vue, Nuxt UI, Nuxt Content, Tailwind, Shiki, Node.js and pnpm from the website build. Keep `task website:dev`, `task website:check` and `task website:build`. Move the static deployment output to `website/dist/`.

## Capabilities

### New Capabilities

- `website/wasm-runtime` defines how one application instance handles interaction, basic HTML, startup and recovery, and how to build and deploy the static site without a frontend framework.

### Modified Capabilities

- `website/navigation` defines route and section history, language changes, accessible current-page indicators and shortcut priority between search and examples.
- `website/component-playground` distinguishes example failures from application failures and defines state across navigation, overlay scope, event ownership and when edits become confirmed.
- `website/component-reference` defines the component page hierarchy, API loading and retry behavior, and browser limitations for the WASM application.

## Impact

- Most changes affect `website/`, `internal/gallery/`, `internal/showcase/` and `internal/cmd/`. Put shared controls in `internal/showcaseui/` and website logic in `internal/website/`. Keep the native debugging entry point for individual examples.
- Update the Taskfile, developer guides and compatibility notes. Use one website workflow to validate pull requests and publish verified changes to site inputs on `main`. Build the WASM application once per run and retain example compilation, field combination tests and generated file checks.
- Preserve the public component API, Go installation process, MyGo dependency, home page structure and brand colors. Deploy to the custom domain root on GitHub Pages. The static build also supports subdirectories without an application server.
- Before switching over, test interactions and keyboard behavior in browsers, assess screen reader support, measure loading costs and verify shared controls on desktop. See the [design](design.md) and [task list](tasks.md) for the migration sequence, rollback procedure and acceptance criteria.
