<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Pagination

Navigate paged datasets with page buttons and customizable controls.

- Category: Overlays and navigation
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `Pagination`
- Types: `PaginationOptions`
- Theme key: `nui.ComponentPagination` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Bind a 1-based `*int` for the current page along with `Total` and `PageSize` (defaults to 10). `SiblingCount` controls neighboring page numbers on each side and accepts `nui.Set(0)`.

## Things to know

- `PageSize <= 0` defaults to 10, `Total <= 0` stays on page 1, and siblings clamp to 0–10; ellipses are non-interactive.
- `OnChange` fires only on user selection; clamping after `Total` changes is silent.
- Custom control icons are not automatically mirrored in RTL.

## API

```go
func Pagination(c *ui.Context, t Theme, page *int, o PaginationOptions) ui.Element
```

### PaginationOptions

```go
type PaginationOptions struct {
	Label                     string
	Total, PageSize, Siblings int
	// SiblingCount overrides legacy Siblings and can explicitly request zero.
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

Types documented in other references: `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md), `Variant` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Overlays, menus, and navigation

#### Breadcrumb, Pagination, Stepper, and Timeline

##### Pagination: control the page

Pagination binds an `*int` that starts at 1. Total is the item count and PageSize (0 or less means 10) the page size. When the total shrinks, the page is clamped without firing OnChange, which fires only when the user changes the page. Load the page's data in OnChange.

Siblings (0 or less means 2, up to 10) sets the pages shown around the current one; for an explicit 0, use `SiblingCount`. ShowEdges defaults to false. See Pagination siblings and appearance.

Controls at the bounds are disabled, the ellipsis is not interactive, and the default arrows follow RTL (explicit icons do not). ActiveColor and ActiveVariant (Primary / Solid) style the current page, and other buttons default to Neutral / Outline.

#### Part index (excerpt)

| Component | Parts |
| --- | --- |
| Pagination | Root/List, Item, First, Previous, Next, Last, Ellipsis, Leading, Label |

### Options and defaults

#### Unset, zero, and default values (excerpt)

A Go zero value is not always what a component uses: Pagination treats `PageSize: 0` as 10. Fields that must tell "unset" from an explicit `false` or `0` use `Optional[T]`.

#### Unset, zero, and default values › Frequently checked defaults (excerpt)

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

## Complete example

A runnable program. App state lives in `example`, outside the view, and the view only builds UI.

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type example struct{ Page, Changes int }

func (s *example) view(c *ui.Context, t nui.Theme) {
	nui.Pagination(c.Key("pagination"), t, &s.Page, nui.PaginationOptions{Label: "Pages", Total: 100, PageSize: 10, SiblingCount: nui.Set(1), OnChange: func(int) { s.Changes++ }})
	ui.Textf(c, "Page %d", s.Page)
	ui.Textf(c, "Changes: %d", s.Changes)
}

func main() {
	s := &example{}

	s.Page = 5
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Pagination · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
