# Spec Delta

## Purpose

The component site demonstrates NuxtUI Go throughout a browsing session. This capability defines how visitors enter and recover the interactive application and how maintainers deliver it on a static host.

## ADDED Requirements

### Requirement: One interactive application serves a browsing session
The interactive site SHALL use the Go components being demonstrated for navigation, search, appearance, controls, examples and documentation in one WebAssembly application per document. A route change within the application SHALL keep that instance running. The host page SHALL limit its role to startup, browser integration, accessibility and recovery.

#### Scenario: Browse from the overview to two examples
- **WHEN** a visitor opens the overview, searches for Button, edits a parameter and selects Input from the directory
- **THEN** all three pages share one running application and the browser does not start or download another application for either example
- **AND** the visitor operates the controls and the live example in the same application without a separate preview frame

#### Scenario: No parallel frontend
- **WHEN** a maintainer inspects the deployed files and a browser trace of those interactions
- **THEN** the site loads no separate frontend framework, client-side documentation engine or script that owns a second copy of the editor state

### Requirement: Every valid route starts the WASM application
Each entry URL SHALL provide localized page metadata, a loading indicator and a mount point for Go WebAssembly. Startup SHALL respect the language and stored appearance and reveal the requested page only when it can accept input. The application SHALL render the catalog, examples, documentation and API reference. The HTML host SHALL omit duplicate page content and alternate reading controls.

#### Scenario: Cold start on a slow connection
- **GIVEN** a stored dark appearance and a delayed application download
- **WHEN** a visitor opens an English component URL with a section fragment
- **THEN** the first view has dark surfaces and an English loading message
- **AND** the application opens at the requested section with the loading controls hidden

#### Scenario: Scripting is unavailable
- **WHEN** a visitor opens any valid entry with JavaScript disabled
- **THEN** the host explains the JavaScript requirement in the requested language and offers a retry
- **AND** the page shows no endless loading indicator or component content

#### Scenario: A shared link includes a query string
- **WHEN** a visitor follows a link containing query parameters and a supported section fragment
- **THEN** the same WASM application starts at the requested page and section regardless of the query parameters

### Requirement: Application failure has a bounded recovery path
An unavailable startup asset, unsupported environment, expired startup timeout or unexpected application exit SHALL leave a localized explanation and a retry action. Once the fault clears, retry SHALL start a fresh application at the current address. A failed attempt SHALL never replace a later successful attempt.

#### Scenario: Startup times out
- **WHEN** loading exceeds the advertised timeout or the application binary cannot be fetched or instantiated
- **THEN** the host replaces the loading indicator with an error and a retry action
- **AND** after the fault clears, retry opens the same language, page and section with only one interactive instance

#### Scenario: Runtime stops after navigation
- **GIVEN** the visitor opened Button and then navigated to the English Table API section
- **WHEN** the running application exits unexpectedly
- **THEN** the recovery view offers a restart at the English Table API section
- **AND** the error message warns that unsaved edits may be lost

### Requirement: A single static distribution works at both deployment depths
The documented website development, check and build tasks SHALL work without a JavaScript package installation or Node.js toolchain. The build SHALL produce a self-contained static site with content-addressed application assets, an entry for each language and catalog route, and no application server or route rewrites required. Checks SHALL preserve verification of the published example programs.

#### Scenario: Build from a clean checkout
- **WHEN** a maintainer runs the website checks and build with the documented Go and repository tools and no frontend package manager
- **THEN** the default copyable programs compile, configured examples are type-checked, and missing catalog entries or stale tracked generated files fail verification
- **AND** the output can be served directly as static files

#### Scenario: Serve at the domain root and below a repository path
- **WHEN** a maintainer builds separately for `/` and `/nuxt-ui-go/` and opens a nested English component route in each deployment
- **THEN** local links and assets stay under the configured base, the binary is served as `application/wasm`, and the page works on refresh
- **AND** changed binary content has a new asset URL and the same build reuses one binary URL across entry pages

### Requirement: Verified website changes publish automatically
One website workflow SHALL validate pull requests and deploy the verified static site to the root of the configured custom domain when a push to `main` changes a website build input or the workflow itself. Deployment SHALL require no manual trigger or path input. Each run SHALL compile the WASM application once and verify the resulting bundle. Pull requests touching the watched paths or their Go tests SHALL run the same checks without uploading a Pages artifact or deploying.

#### Scenario: A website change reaches main
- **WHEN** a push to `main` changes a component, catalog entry, site asset, build dependency or website workflow and passes website checks, the build and the generated file comparison
- **THEN** the workflow uploads the verified `website/dist/` without rebuilding it and deploys that artifact to GitHub Pages even if the push also changes unrelated files
- **AND** component URLs and assets resolve from `/` without a repository-name prefix

#### Scenario: An unrelated change skips website CI
- **WHEN** a pull request or push to `main` changes only documentation, OpenSpec files or desktop Gallery code
- **THEN** the website workflow does not run

#### Scenario: Only website tests change
- **WHEN** a pull request changes only Go tests in the watched packages
- **THEN** the website checks run on the pull request and the merge to `main` skips publication

#### Scenario: A pull request or failed build leaves the site unchanged
- **WHEN** the workflow validates a pull request or any required website check fails on `main`
- **THEN** the workflow skips artifact upload and deployment, leaving the live site unchanged
