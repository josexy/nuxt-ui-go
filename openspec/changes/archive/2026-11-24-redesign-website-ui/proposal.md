# Proposal

## Why

The library presents itself as "styled after Nuxt UI v4", yet its website looks like a generic hand-built docs page. It is styled by ~1,200 lines of custom CSS with its own `--site-*` color variables. Nuxt UI 4 is installed, but the site uses only `UApp`, `UButton` and `UIcon`, and most controls are unstyled native `<select>`/`<input>` elements. The site misses features visitors expect from a Nuxt UI docs site: a ⌘K search dialog, a table of contents that tracks the current section, previous/next links, highlighted Go code, and a real landing page. Restyling the site with Nuxt UI's own docs layout and design tokens makes it show off the visual language the library copies, and lets later site work reuse maintained components instead of growing the custom stylesheet.

## What Changes

- Rebuild the site shell with Nuxt UI layout and content components (`UHeader`, `UMain`, `UPage`, `UPageAside`, `UContentNavigation`, `UContentSearch`, `UContentToc`, `UContentSurround`, `UFooter`). This replaces the custom header, sidebar filter, mobile drawer and scrim, TOC and footer.
- Move all site colors, radii and surfaces to Nuxt UI's `--ui-*` tokens, driven by `app.config.ts` (primary `green`, neutral `slate`), and remove the `--site-*` variables and most of `app/assets/main.css`.
- Add a ⌘K / Ctrl+K search dialog that finds components by name and by their English and Chinese descriptions, and keep a three-way System / Light / Dark appearance control.
- Pass the active site locale to `UApp` so text built into Nuxt UI components (search placeholder, close buttons, empty states) appears in Simplified Chinese or English.
- Turn the overview page into a landing page: a hero with a call to action, the `go get` install command with a copy button, a short feature row, and the component catalog as cards grouped by category. Component counts come from the catalog data, not from hard-coded text.
- Restyle component pages: `UPageHeader` with breadcrumb and category, a single playground card (palette toolbar, live preview, quick parameters, All fields editor, event log), and a code panel with Snippet/Complete tabs, Go syntax highlighting and a copy button.
- Quick parameters use Nuxt UI form controls (`UFormField`, `USelect`, `USwitch`, `UInputNumber`, `UInput`). The recursive All fields editor keeps native form elements, restyled with the same tokens, because it can render more than a hundred fields per component and needs an empty "None" option.
- Restyle the Usage prose, API signature blocks and field tables, and the browser-preview note (`UAlert`) to match Nuxt UI docs typography.
- Add previous/next component links at the end of each component page, in catalog order.
- Add every new interface string to both `website/i18n/locales/en.json` and `zh.json`.
- Show a color swatch next to each palette name in the preview palette selectors. The website generator adds the swatch colors to the generated catalog data, taken from the same Go palettes the preview paints.
- No change to the Go library, the preview WASM protocol, generated Markdown content, URLs, or the static-hosting model. Preview state is still preserved across palette, appearance and language changes.

## Capabilities

### New Capabilities
- `website/appearance`: Site-wide visual foundation: Nuxt UI design tokens and brand colors, light/dark/system appearance, locale-aware built-in component text, system font stacks, focus visibility and reduced motion, and matching the preview canvas to the page surface.
- `website/navigation`: How visitors move around the site: header, ⌘K component search, categorized sidebar with the current page marked, mobile navigation, breadcrumbs, a section table of contents that tracks scrolling, previous/next links, skip link and footer.
- `website/landing-page`: The overview page: hero and call to action, install command with copy, feature highlights, and the categorized component catalog with counts taken from data.
- `website/component-playground`: The interactive part of a component page: palette toolbar, live preview card and its loading/error/retry states, quick parameters, the All fields editor, event log, and the synchronized Snippet/Complete code panel with highlighting and copy.
- `website/component-reference`: The reading part of a component page: page header, Usage prose, API signatures and field tables, and the browser-preview note.

### Modified Capabilities
<!-- None. Existing specs cover Go component behavior only. -->

## Impact

- **Code**: `website/app/app.vue`, `website/app/app.config.ts`, `website/app/assets/main.css` (mostly removed), `website/app/layouts/default.vue`, `website/app/pages/index.vue`, `website/app/pages/components/[id].vue`, `website/app/components/ComponentPlayground.vue`, `PreviewFrame.vue`, `ValueEditor.vue`, `ConfigurationField.vue`, and new small presentational components (for example a code panel).
- **i18n**: New and renamed keys in `website/i18n/locales/en.json` and `zh.json`. `heroDescription` and `count` become parameterized so the component count comes from data.
- **Generator**: `internal/cmd/genwebsite` adds a `swatches` map (palette name → CSS color) to the generated `website/app/data/catalog.json`. The existing `primary` and `neutral` arrays keep their shape. Because this is Go code, the Go checks run too.
- **Dependencies**: The site adds `shiki` (already in the lockfile at 4.6.0 through `@nuxt/content`) as a direct dependency for client-side Go highlighting of the code that changes with the options. No Go dependency changes.
- **Unchanged**: The `ui` package and other public Go packages, `internal/showcase`, the preview page `website/preview/index.html` and its messaging, the generated Markdown content, the prerendered routes and base-path handling, and the GitHub Pages workflow.
- **Docs**: `website/README.md` gets a short update if it describes interface details that change (for example search). Library docs and the skill are unaffected.
- **Verification**: `task website:check`, `task website:build`, and a browser pass over the affected interactions in both languages and both color modes, at desktop and mobile widths, with screenshots in `.work/`.
