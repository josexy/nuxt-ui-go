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
- `OnChange` fires only on user selection; clamping after `Total` changes is silent.
- Custom control icons are not automatically mirrored in RTL.
- Page is a *ui.Signal[int]. Total changes silently clamp an out-of-range page; button actions emit OnChange.

## API

```go
func Pagination[P PaginationProps](t Theme, page *ui.Signal[int], props P) ui.Element
```

### PaginationOptions

```go
type PaginationOptions struct {
	Label                                                 string
	Total, PageSize, Siblings                             int
	SiblingCount                                          Optional[int]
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

Pagination binds a `*ui.Signal[int]` that starts at 1. Total is the item count and PageSize (0 or less means 10) the page size. When the total shrinks, the page is clamped without firing OnChange, which fires only when the user changes the page. Load the page's data in OnChange.

Siblings (0 or less means 2, up to 10) sets the pages shown around the current one; for an explicit 0, use `SiblingCount`. ShowEdges defaults to false. See Pagination siblings and appearance.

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
| Pagination | PageSize=10, Siblings=2, ShowEdges=false, ShowControls=true, Size=MD |

#### Selection and pagination › Pagination siblings and appearance

`SiblingCount` takes precedence over the older `Siblings` and accepts 0–10. On page 5 of 10 with no siblings:

| Setting | Display |
| --- | --- |
| ShowEdges=true | `1 … 5 … 10` |
| ShowEdges=false | `5` |

Near the first or last page more pages show, and with few pages there is no ellipsis. ShowControls toggles the previous/next buttons. Size, Color, and Variant style the page buttons; ActiveColor and ActiveVariant the current page.

### Migrating to the run-once API

#### Components › Tabs and navigation (excerpt)

Tabs and Stepper take `(theme, selectedIDSignal, items, optionsOrGetter)`; Pagination takes `(theme, pageSignal, optionsOrGetter)`. Breadcrumb and Timeline take `(theme, items, optionsOrGetter)`. Publish immutable item slices/signals/memos/getters with stable IDs. Items use Decoration.Slots; Content callbacks take only Theme and build once per mounting.

Pagination quietly corrects pages after totals change. Stepper allows previous steps and the next step in Linear mode, with CanSelect evaluated on activation. Unknown step IDs remain unselected. Timeline OnSelect reports an action without changing Current/CurrentID. Native focus moves to a valid current header when mounted content disappears.

## Complete example

A runnable program. App state lives in signals in the model `app`, made outside the view, and the view runs once.

```go
package main

import (
	"fmt"
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
	Page, Changes *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	nui.Pagination(theme, app.Page, func() nui.PaginationOptions {
		return nui.PaginationOptions{Label: "Pages", Total: 100, PageSize: 10, SiblingCount: nui.Set(1), OnChange: func(int) { app.Changes.Set(app.Changes.Peek() + 1) }}
	})
	ui.Text(func() string { return fmt.Sprintf("Page %d", app.Page.Get()) })
	ui.Text(func() string { return fmt.Sprintf("Changes: %d", app.Changes.Get()) })
}

func main() {
	app := &model{}
	app.Page = ui.NewSignal(5)
	app.Changes = ui.NewSignal(0)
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
