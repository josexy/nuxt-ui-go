# NuxtUI Go

A Go component library for desktop user interfaces. NuxtUI Go is built on [MyGo](https://github.com/egoist/mygo) and provides buttons, inputs, forms, tables, trees, charts, and application layouts styled after Nuxt UI v4.

Native apps do not depend on Vue, Node.js, or a WebView. Components support light, dark, and system appearance, and ship with English and Simplified Chinese messages, 26 color palettes, and 2,015 Lucide icons that are compiled in only when used.

**New to the library? Start with the minimal app below.** To see the components first, [run the Gallery](#run-the-examples). To add components to an existing app, go to the [component guide](docs/README.md).

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/gallery-dark.png">
  <img src="docs/images/gallery.png" alt="Gallery Task browser with team filters, a sorted table of seven tasks, and a notification confirming the selected task was updated">
</picture>

## Getting started

You need **Go 1.27.3 or later** and a desktop graphics session. Build with `CGO_ENABLED=0`. Windows, Linux, and macOS have different levels of verification; see [Requirements and platforms](docs/compatibility.md#requirements-and-platforms).

### 1. Create a project

```sh
mkdir nuxt-ui-demo
cd nuxt-ui-demo
go mod init example.com/nuxt-ui-demo
go get github.com/josexy/nuxt-ui-go/ui@latest
```

Import the `nui` package from `github.com/josexy/nuxt-ui-go/ui`. Check [go.mod](go.mod) for the required toolchain and runtime.

This branch uses the [run-once API](docs/migration.md). If `@latest` still uses a context argument, run `go run ./examples/minimal` from this checkout with `CGO_ENABLED=0` to try the example below.

### 2. Create main.go

This program opens a window and increments a counter each time you click Save. It matches the repository's [minimal example](examples/minimal/main.go).

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func main() {
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		count := ui.NewSignal(0)
		mygo.NewWindow(mygo.WindowOptions{
			Title: "NuxtUI Go minimal", Width: 480, Height: 240,
			Content: ui.View(func() {
				theme := nui.App(nui.DefaultApp())
				nui.Container(theme, nui.ContainerOptions{}, func() {
					ui.Textf("Saved %d times", count)
					nui.Button(theme, "Save", nui.ButtonOptions{}).
						OnClick(func() { count.Update(func(n int) int { return n + 1 }) })
				}).Style(s.PaddingY(24))
			}),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```

Three things to note:

- `count` is a signal created for this window. The view runs once, and the signal keeps its value.
- `nui.App(nui.DefaultApp())` prepares the window theme. Pass the returned `theme` to every component.
- `OnClick` updates the signal; the text that reads it updates in place.

### 3. Run the app

Windows PowerShell:

```powershell
go mod tidy
$env:CGO_ENABLED = '0'
go run .
```

Linux or macOS shell:

```sh
go mod tidy
CGO_ENABLED=0 go run .
```

Once the window opens, read [How component calls work](docs/README.md#how-component-calls-work) to add inputs and other controls.

## Run the examples

Run these commands from the **repository root**. First set `CGO_ENABLED` to `0`: use `$env:CGO_ENABLED = '0'` in PowerShell or `export CGO_ENABLED=0` in a Linux or macOS shell.

| What you want to see | Command | Source |
| --- | --- | --- |
| Every component, theme, and interaction | `go run ./examples/gallery` | [Gallery](examples/gallery/) |
| The smallest window, theme, and button setup | `go run ./examples/minimal` | [Minimal app](examples/minimal/main.go) |
| Form validation, edit dialogs, menus, and notifications | `go run ./examples/settings` | [Settings](examples/settings/) |
| Search, filters, pagination, tables, and trees | `go run ./examples/data-browser` | [Data browser](examples/data-browser/) |
| Application-owned remote command search and cancellation | `go run ./examples/command-search` | [Command search](examples/command-search/) |
| Cancellable background Table sorting | `go run ./examples/table-manual-sorting` | [Manual sorting](examples/table-manual-sorting/) |

## Documentation by task

| Task | Document |
| --- | --- |
| Upgrade an existing app to the run-once API | [Migration guide](docs/migration.md) |
| Find a component and learn the basic state and callback patterns | [Component guide](docs/README.md) |
| Change colors, font sizes, spacing, or a component's style | [Themes and basic components](docs/foundations.md) |
| Look up defaults, or configure multi-select, orientation, loading states, or overlays | [Options and defaults](docs/options.md) |
| Switch languages, override built-in messages, or use icons | [Internationalization](docs/i18n.md), [Lucide icons](icons/lucide/README.md) |
| Check platform support, known issues, and version changes | [Compatibility and known limitations](docs/compatibility.md), [Changelog](CHANGELOG.md) |

The bilingual website runs the directory, search, editors and examples in a single Go WebAssembly application. Run `task website:dev` from the repository root and open the printed address. The browser needs JavaScript and WebAssembly to display the site. See [Local development](website/README.md#local-development) for setup, static builds and GitHub Pages.

## Agent skill

Coding agents can use the [nuxt-ui-go skill](skills/nuxt-ui-go/SKILL.md). It has one reference per component with exact Go signatures, options, pitfalls and a runnable example, plus app patterns. To use it in your own app, copy the `skills/nuxt-ui-go` folder into the directory where your agent loads skills, such as `.agents/skills/`.

## Contributing

Install [Task](https://taskfile.dev/docs/installation) and Python 3.9 or later. Run `task` at the repository root to list [all commands](Taskfile.yml). Task sets `CGO_ENABLED=0`.

| Command | When to use it |
| --- | --- |
| `task test -- ./ui -run TestSelect` | Run matching tests in one package |
| `task test` | Run the Go suite with normal test caching |
| `task verify` | Check formatting, Go tests and vet, MyGo lifecycle rules and generated sources |
| `task verify -- --full` | Reproduce [CI](.github/workflows/check.yml) for release or platform checks with fresh test results and builds for Windows, Linux and macOS |
| `task test:native` | Exercise the Gallery in a desktop session |

Group related edits and run focused tests while developing. Run `task lint:go` and `task verify` once for shared changes or before submitting code. Verification includes the Go test suite. See [checks by change](AGENTS.md#checks-by-change) for details.

For changes affecting the website or published API, run `task website:check`. To test in a browser, use `task website:check -- -out website/dist` instead. This keeps the verified build for [local preview](website/README.md#local-development).

## License

This project is released under the [MIT License](LICENSE). Sources and licenses for Nuxt UI, Lucide/Feather, Tailwind CSS, and MyGo are listed in the [third-party notices](THIRD_PARTY_NOTICES.md).
