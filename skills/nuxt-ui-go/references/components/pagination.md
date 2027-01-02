<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Pagination

Navigate paged datasets with page buttons and customizable controls.

- Category: Overlays and navigation
- Functions: `Pagination`
- Types: `PaginationOptions`
- Theme key: `nui.ComponentPagination` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Bind a 1-based `*ui.Signal[int]` for the current page along with `Total` and `PageSize` (defaults to 10). `SiblingCount` controls neighboring page numbers on each side and accepts `nui.Set(0)`.

## Things to know

- `PageSize <= 0` defaults to 10, `Total <= 0` stays on page 1, and siblings clamp to 0–10; ellipses are non-interactive.
- The page uses `*ui.Signal[int]`. An out-of-range assignment or a change in `Total` clamps the page silently. Only user navigation triggers `OnChange`.
- Custom control icons are not automatically mirrored in RTL.

## API

```go
func Pagination[P PaginationProps](t Theme, page *ui.Signal[int], props P) ui.Element
```

### PaginationOptions

```go
type PaginationOptions struct {
	Label                                                 string
	Total, PageSize                                       int
	SiblingCount                                          Optional[int] // Pages on each side of the current one, 0 to 10; 2 when unset.
	ShowControls, ShowEdges                               Optional[bool]
	Color, ActiveColor                                    Color
	Variant, ActiveVariant                                Variant
	Size                                                  Size
	Disabled                                              bool
	FirstIcon, PrevIcon, NextIcon, LastIcon, EllipsisIcon *ui.SVG
	OnChange                                              func(int)
	Decoration
}
```

### Related types

```go
type PaginationProps interface {
	PaginationOptions | func() PaginationOptions
}
```

Types documented in other references: `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md), `Variant` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Overlays, menus, and navigation

#### Breadcrumb, Pagination, Stepper, and Timeline

##### Pagination: control the page

Pagination binds a `*ui.Signal[int]` that starts at 1. Total is the item count and PageSize (0 or less means 10) the page size. The page stays within the available range when the app writes a page or changes the total. Only user navigation fires OnChange. Load the page's data in OnChange.

SiblingCount sets how many pages show on each side of the current one: 2 when unset, from 0 to 10. ShowEdges defaults to false. See Pagination siblings and appearance.

Controls at the bounds are disabled, the ellipsis is not interactive, and the default arrows follow RTL (explicit icons do not). ActiveColor and ActiveVariant (Primary / Solid) style the current page, and other buttons default to Neutral / Outline.

#### Part index (excerpt)

| Component | Parts |
| --- | --- |
| Pagination | Root/List, Item, First, Previous, Next, Last, Ellipsis, Leading, Label |

### Options and defaults

#### Unset, zero, and default values (excerpt)

A Go zero value is not always what a component uses: Pagination treats `PageSize: 0` as 10. Fields that must tell "unset" from an explicit `false` or `0` use `Optional[T]`.

#### Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| Pagination | PageSize=10, SiblingCount=2, ShowEdges=false, ShowControls=true, Size=MD |

#### Selection and pagination › Pagination siblings and appearance

`SiblingCount` accepts 0–10 and is 2 when unset. On page 5 of 10 with no siblings:

| Setting | Display |
| --- | --- |
| ShowEdges=true | `1 … 5 … 10` |
| ShowEdges=false | `5` |

Near the first or last page more pages show, and with few pages there is no ellipsis. ShowControls toggles the previous/next buttons. Size, Color, and Variant style the page buttons; ActiveColor and ActiveVariant the current page.

## Complete example

A runnable program. App state lives in signals in the model `app`, made outside the view, and the view runs once.

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
	Page *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	nui.Pagination(theme, app.Page, func() nui.PaginationOptions {
		return nui.PaginationOptions{Label: "Pages", Total: 100, PageSize: 10, SiblingCount: nui.Set(1)}
	})
	ui.Textf("Page %d", app.Page)
}

func main() {
	app := &model{}
	app.Page = ui.NewSignal(5)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Pagination · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
