<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Table

Display tabular data with virtual scrolling, single/multi-column sorting, and row selection.

- Category: Forms and data
- Functions: `Table`
- Types: `TableOptions`, `KeyedTableOptions`, `TableColumn`, `TableKey`, `TableElement`
- Theme key: `nui.ComponentTable` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Give `nui.Table` the items (a slice, or a function, signal or memo of one), a key function and the columns. Every key must be unique, and string keys non-empty: a row is kept by its key as the items change, and made anew only when its item changed. A column shows `Value` as text, or makes its cells with `Cell`; `Compare` sorts by it, stably, and `ManualSorting` leaves the order to the app.

#### State and callbacks

Lend the table the app's signals in its options: `Selected` (a `*ui.Set[K]`), `Active`, `Sort`, `SortBy`, `Columns` and `Cells`. It shows them and writes the user's changes to them; one left nil the table keeps to itself. They are read as the table is made: to lend others, make it anew, as this example does with `ui.DynamicOn` for cell selection and multi-column sorting. OnChange takes no arguments and runs once per change of the user's; read the signals there. The app's writes are silent. For numeric keys, use `KeyedTableOptions[uint64]`: the callbacks keep the key's type.

#### Scrolling and loading more

`RowHeight` gives every body row one height, and 0 sizes rows to their cells. `EndReached` runs as the user scrolls within `NearEnd` rows of the end, once per approach. `Table` returns MyGo's table as `.Table`: scroll it with `.Table.Rows.ScrollTo` and `ScrollToEnd`, and give it menus with `HeaderMenu` and `CellMenu`.

#### Cells and row headers

Turn on `Cell selection` to choose blocks of cells, and `First column as row header` to choose whole rows from its cells; a row header never sorts. Choose a row, press `Focus outside table`, then Tab back: the chosen rows show in the accent color only while the table has the focus, and the selection and callback counts stay as they were. Sortable headers also take the focus with Tab, and sort with Enter or Space.

#### Native popup selection

Choose a project and press `Open table popup`. `PreventScroll` keeps the list in place as it receives focus. While the popup has focus, selected rows use inactive colors. Press `Escape` or `Close table popup` to restore focus and the accent. Selected keys, the active record and callback counts stay unchanged.

## Things to know

- Headers stay above the virtualized body. Both reserve the same width for the vertical scrollbar. `Fixed` locks column order and width while allowing horizontal scrolling.
- Each cell takes its accessible name from its content. Label icon-only controls in a custom `Cell`.
- `OnChange` fires once per user selection, cursor move, sort, column move, resize or fit. App writes and focus changes alone are silent.
- `Enter` or a double-click fires `OnActivate`. Opening a row menu with a right-click returns focus to the list.
- The table binds signals and sets at creation. Removed rows keep their keys in `Selected`.
- Selected rows use inactive colors when focus leaves the table, including for a popup anchored to `.Table.Element`. Call `.Table.Rows.KeepAccent()` to retain the accent.
- Handle filtering, paging and fetching in the app. Pair `EndReached` with `NearEnd` for incremental loading. Frozen columns, grouped headers, row expansion and aggregation are unsupported.

## API

### TableOptions

```go
// TableOptions are the options of a Table keyed by strings.
type TableOptions = KeyedTableOptions[string]
```

### KeyedTableOptions

```go
// KeyedTableOptions are a Table's options, for rows keyed by K.
//
// Selected, Active, Sort, SortBy, Columns and Cells lend the table signals
// of the app's, which it shows and writes the user's changes to; nil keeps
// one in the table. They are read as the table is made: to lend others,
// make the table anew.
type KeyedTableOptions[K TableKey] struct {
	Label, EmptyText string
	// Caption describes the table to assistive technology; BuildCaption
	// shows a title above it.
	Caption  string
	Height   float32
	Disabled bool
	// Selected holds the keys of the rows chosen. Keys of rows that leave
	// stay in it.
	Selected *ui.Set[K]
	// Active holds the key of the row the keys move from, which Enter
	// activates.
	Active *ui.Signal[K]
	// Sort is the order the rows are sorted in, which a click on a
	// sortable header changes.
	Sort *ui.Signal[ui.SortOrder]
	// SortBy holds the columns the rows are sorted by, the first first:
	// with it a Shift-click, or Cmd-click, adds a column to the sort.
	SortBy *ui.Signal[[]ui.SortOrder]
	// Columns holds the order and the widths the user gives the columns,
	// to restore and save them.
	Columns *ui.Signal[ui.TableLayout]
	// Cells holds the block of cells chosen: with it the user chooses
	// cells rather than rows.
	Cells *ui.Signal[ui.ColumnRange]
	// ManualSorting shows the items in the order given while the headers
	// still change the sort: the app sorts them.
	ManualSorting bool
	// RowHeight gives every body row that height in DIPs; 0 sizes rows to
	// their cells, at least the default height.
	RowHeight float32
	// EndReached runs as the user scrolls the rows within NearEnd rows of
	// the end, with the index of the last row in view: once per approach,
	// and never for the app's scrolling.
	EndReached func(last int)
	NearEnd    int
	// Loading shows a loading bar under the header; with no rows,
	// BuildLoading replaces the empty content.
	Loading                                bool
	LoadingColor                           Color
	LoadingAnimation                       TableLoadingAnimation
	BuildCaption, BuildEmpty, BuildLoading func()
	// OnSortChange runs as the user changes the sort, with the new order.
	OnSortChange func([]ui.SortOrder)
	// OnActivate runs with the key of the row Enter or a double click
	// activates.
	OnActivate func(K)
	// OnChange runs once for each change of the user's: a row chosen, the
	// cursor moved, a sort, or a column moved, resized or fitted.
	OnChange func()
	Decoration
}
```

### TableColumn

```go
// TableColumn describes a column of a Table of T.
type TableColumn[T any] struct {
	// ID tells the column apart: the sort and the column layout name it.
	ID, Title                 string
	Width, MinWidth, MaxWidth float32
	Align                     s.Alignment
	// Fixed keeps the user from moving or resizing the column; it does not
	// freeze it as the table scrolls sideways.
	Fixed bool
	// RowHeader makes the column's cells name their rows, and in a table
	// choosing cells (Cells) a click on them chooses whole rows. It never
	// sorts, even with Sortable or Compare.
	RowHeader bool
	// Sortable defaults to whether Compare is set. True without Compare
	// needs ManualSorting; false hides the column's sort.
	Sortable Optional[bool]
	// Value is the text of the column's cells and, for the first column,
	// the rows' names.
	Value   func(T) string
	Compare func(T, T) int
	// Cell makes the content of the column's cells in place of Value's
	// text, once for each row as it shows, and anew as its item changes.
	Cell func(T)
	Decoration
}
```

### TableKey

```go
// TableKey is a row's key, a string or an integer, by which its row is
// kept as the items change. Numeric zero is a key; an empty string is not.
type TableKey interface {
	~string | ~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}
```

### TableElement

```go
// TableElement is a Table: its outer element, and MyGo's table inside,
// whose Rows scroll it (ScrollTo, ScrollToEnd) and which takes menus
// (HeaderMenu, CellMenu) given right after Table returns.
type TableElement[T any, K comparable] struct {
	ui.Element
	Table *ui.TableElement[T, K]
}

// Table shows items under a header of columns, a row for each keyed by
// key, made only while it shows. items are a slice, or a function, signal
// or memo giving one; a row is kept by its key as the items change, and
// made anew only when its item changed. Keys must be unique, and string
// keys non-empty.
//
// A click on a sortable header sorts the rows by the column's Compare,
// stably, and another reverses it; ManualSorting leaves the order to the
// app. The user chooses rows as in a list, with Shift and Cmd/Ctrl for
// several, and moves, resizes and fits the columns by their headers.
// OnChange hears the user's changes only: the app's writes to the items
// and to the signals it lends are silent.
func Table[T any, K TableKey, I ui.ListValue[T], P TableProps[K]](t Theme, items I, key func(T) K, columns []TableColumn[T], props P) *TableElement[T, K]
```

### Related types

```go
// LoadingAnimation is how an indeterminate bar moves, as Nuxt UI's Progress
// animation presets: Progress's indicator and Table's loading bar.
type LoadingAnimation uint8

const (
	// LoadingCarousel slides a half-length indicator from the start to the end.
	LoadingCarousel LoadingAnimation = iota
	// LoadingCarouselInverse slides it from the end to the start.
	LoadingCarouselInverse
	// LoadingSwing swings it to the end and back.
	LoadingSwing
	// LoadingElastic grows it from the middle to the whole track and back.
	LoadingElastic
)
```

```go
// TableLoadingAnimation is the LoadingAnimation of Table's loading bar.
type TableLoadingAnimation = LoadingAnimation
```

```go
// TableProps is what Table takes for its options: options set once, or a
// function giving them, which it follows.
type TableProps[K TableKey] interface {
	KeyedTableOptions[K] | func() KeyedTableOptions[K]
}
```

Types documented in other references: `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Forms, dates, and data components

#### Table

##### Prepare rows and columns

Table takes items, a key function, columns and options. Items may be a slice, a function, a signal or a memo of a slice. Every key must be unique; string keys must also be non-empty. String and integer keys, including named types, zero and the full uint64 range, are supported.

```go
type TaskRow struct {
    ID string
    Title string
}

tasks := ui.NewSignalFunc([]TaskRow{
    {ID: "task-1", Title: "Collect requirements"},
    {ID: "task-2", Title: "Review the docs"},
}, slices.Equal)
selected := ui.NewSet[string]()

// In the view:
table := nui.Table(theme, tasks, func(row TaskRow) string { return row.ID }, []nui.TableColumn[TaskRow]{
    {ID: "title", Title: "Task", Width: 240, Value: func(row TaskRow) string { return row.Title }},
}, nui.TableOptions{Label: "Task list", Height: 320, Selected: selected})
```

Replace the slice from a handler, without mutating a slice already published to the signal. Rows whose keys and items stay the same keep their elements, focus and selection. A changed item remounts that row's cells. Keys no longer present in the items remain in the selected set; remove them explicitly when the application needs that policy.

##### Sorting, selection, and custom cells

Each cell takes its accessible name from its content. A plain cell uses the text returned by `TableColumn.Value`. For a custom `Cell`, give icon-only controls a label so the cell has a meaningful name. The first column's `Value` still names the row when provided.

| Option or column field | Purpose |
| --- | --- |
| `TableColumn.Compare` | Stable local sorting, without changing the input slice |
| `TableColumn.Sortable` | Defaults to whether Compare is set; true without Compare requires ManualSorting |
| `TableColumn.Cell` | Makes custom content once per mounted cell, receiving its item |
| `Selected` / `Active` | A `*ui.Set[K]` of selected keys and a `*ui.Signal[K]` for the active record |
| `Sort` / `SortBy` | A `*ui.Signal[ui.SortOrder]` or a `*ui.Signal[[]ui.SortOrder]` for multi-column sorting |
| `ManualSorting` | Preserves the input order while headers update the sort signals |
| `Columns` | A `*ui.Signal[ui.TableLayout]` holding column widths and order |
| `Cells` | A `*ui.Signal[ui.ColumnRange]` enabling native cell-block selection |
| `RowHeight` | Fixed body-row height in DIP; 0 fits each row to its tallest cell, with the default minimum height |
| `EndReached` / `NearEnd` | Requests more rows after user scrolling approaches the end |

The table reads the signal and set pointers when it is made; their values remain reactive. Leave a pointer nil to keep that state inside the instance. To bind a different signal, mount a new table. Other changing options can be returned from an options function, including Height, RowHeight, Disabled, Loading and ManualSorting.

A click sorts by a column; Shift-click or Ctrl/Cmd-click adds a column when SortBy is supplied. Clearing the sort restores input order. Comparators may read signals to follow external sort inputs. Columns also accept Width, MinWidth, MaxWidth and Align. Numeric keys use `KeyedTableOptions[K]`; `TableOptions` is the string-keyed alias.

OnChange runs once per user gesture: a cursor move, selection, sort, or completed column move, resize or fit. Sorting also calls OnSortChange once. OnActivate receives the row key on Enter or double-click. App writes to the items, selection, sort and layout are silent. Read `Selected.PeekLen()` or `Selected.PeekHas(key)` in handlers when only a selection summary is needed.

```go
layout := ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal)
// Load a saved layout into this signal before making the table.
nui.Table(theme, tasks, func(row TaskRow) string { return row.ID }, columns, nui.TableOptions{
    Label: "Tasks", Columns: layout,
    OnChange: func() { saveLayout(layout.Peek()) },
})
```

The returned `TableElement` embeds the outer element and exposes the native table through `.Table`. Configure native HeaderMenu, CellMenu and selection presentation there. Use `.Table.Rows.ScrollTo(key)` and `.Table.Rows.ScrollToEnd()` from handlers to scroll. The active row follows its key across sorting and item replacement; removing it prevents Enter from activating another record. With Cells, clicking a `RowHeader` column selects whole rows; row-header columns never sort.

In row selection mode, a plain click selects one row. Ctrl-click (Cmd-click on macOS) toggles a row and Shift-click extends the range. To toggle a row without holding a modifier, call `table.Table.Toggles()` just after creating the table. To limit toggling to a region, use `ToggleAt` instead. This example uses the leftmost 28 DIP of each row, measured from the physical left edge even in RTL.

```go
table.Table.ToggleAt(func(_ TaskRow, at ui.Point) bool {
    return at.X < 28
})
```

Outside that region a plain click selects only the clicked row. Shift-click still extends the range in both modes. With `Cells` enabled, toggling also affects clicks on row headers inside the toggle region. Leave row headers outside that region if clicking one should replace the previous selection.

The header and body reserve the same space for the vertical scrollbar, on the left in RTL. Right-clicking a row to open its menu returns focus to the list. Focus changes alone trigger no callbacks. Typing to edit is off by default.

In row selection mode, hovering over an unselected row fills it with `Elevated` at 50% opacity. Selected rows keep their selection color and use the accent while the table has focus. A popup on the table root can temporarily dim selection. Call `.Table.Rows.KeepAccent()` to keep the accent outside the table. Custom cells inherit the selection style unless explicitly styled.

##### Filtering and scope

Compute filtered or paged items in a memo or publish them to a signal. EndReached runs once per approach to the end, after the frame's layout, with the last visible row index. NearEnd 0 means the last row alone. Initial display, resizing, re-sorting, appending items and app-driven scrolling do not invoke it. Start loading in its handler, cancel pending work on unmount and publish results with a captured context's `Post`.

EmptyText and BuildEmpty set the empty content. Loading shows a loading bar over existing data; LoadingColor and LoadingAnimation configure it using Progress's presets. With no data, BuildLoading replaces the empty content. Caption supplies an accessible description and BuildCaption makes a visible title. Content callbacks run once per mount. Height defaults to 320 DIP; the header stays above the scrolling body and is unaffected by RowHeight changes.

Slots styles Root, CaptionSlot, Body, Panel, Item, Label, EmptySlot, LoadingSlot, Indicator and SeparatorSlot. Set `s.Background` in SeparatorSlot for the header divider; a column's Item and Label slots override the table's corresponding slots. Native headers and whole rows are not separate nui slots.

Rows are virtualized, but every column of a visible row is built by default. The returned native table offers optional column virtualization. Local sorting runs on the UI thread; large collections should use background or remote sorting with ManualSorting. `Fixed` prevents moving and resizing a column; it does not freeze it during horizontal scrolling. The nui column API does not expose frozen columns, multi-level headers, row expansion or grouping. Sortable headers take Tab focus and sort with Enter or Space.

It publishes through the mounting context's `Post`, rejects obsolete results, and cancels on unmount.

#### Style part index (excerpt)

| Component | Parts |
| --- | --- |
| Table | Root, CaptionSlot, Body, Panel, Item, Label, EmptySlot, LoadingSlot, Indicator, SeparatorSlot (the header divider) |

### Inputs, selection, and fields

#### Popover and ScrollArea › ScrollArea: give content a scrolling region (excerpt)

ScrollArea builds its content once and has no virtualization, edge shadows, or infinite loading. For long lists, use Listbox or Table.

### Compatibility and known limitations

#### Table popup selection

A popup anchored to `table.Table.Element` can give selected rows inactive colors. Selected keys, the active record and cell text stay intact. Closing restores table focus and the accent. Focus changes alone trigger no selection, sort or activation callbacks.

Try **Open table popup** in the Table example. To keep the accent outside the table, call `table.Table.Rows.KeepAccent()` or style the cells yourself.

#### Feature scope › Data and files (excerpt)

| Area | Supported | Not provided, or left to the app |
| --- | --- | --- |
| Table / Tree | Virtual lists with stable IDs. Table: multi-column and manual sorting, keyboard-sortable headers, focus-dependent selection colors, change notifications, loading content. Tree: native hierarchy and independent single/multiple selection with application-owned child loading | No TanStack configuration, nui frozen-column API, multi-level headers, grouping, or tree drag and drop. Default Table configuration builds all columns of visible rows |

## Complete example

A runnable program. App state lives in signals in the model `app`, made outside the view, and the view runs once.

```go
package main

import (
	"cmp"
	"fmt"
	"log"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
	Items                *ui.Signal[[]string]
	Selected             *ui.Set[string]
	Sort                 *ui.Signal[ui.SortOrder]
	Orders               *ui.Signal[[]ui.SortOrder]
	Cells                *ui.Signal[ui.ColumnRange]
	SortChanges, Changes *ui.Signal[int]
	Activated            *ui.Signal[string]
}

func (app *model) view(theme nui.Theme) {
	columns := []nui.TableColumn[string]{
		{ID: "name", Title: "Project", Width: 240, MinWidth: 100, Value: func(v string) string { return v }, Compare: strings.Compare},
		{ID: "length", Title: "Length", Width: 100, MinWidth: 80, Value: func(v string) string { return fmt.Sprint(len(v)) }, Compare: func(a, b string) int { return cmp.Compare(len(a), len(b)) }},
	}
	type tableShape struct{ cells, multiple, rowHeader, caption, rtl bool }
	ui.Row().Style(s.Wrap(true), s.Gap(8)).Children(func() {
		nui.Button(theme, "Sort Project descending", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() {
			order := ui.SortOrder{Column: "name", Descending: true}
			app.Sort.Set(order)
			app.Orders.Set([]ui.SortOrder{order})
		})
		nui.Button(theme, "Restore input order", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() {
			app.Sort.Set(ui.SortOrder{})
			app.Orders.Set(nil)
		})
		nui.Button(theme, "Add a project", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() {
			items := app.Items.Peek()
			app.Items.Set(append(slices.Clone(items), fmt.Sprintf("Project %d", len(items)+1)))
		})
		nui.Button(theme, "Focus outside table", nui.ButtonOptions{Variant: nui.Outline})
	})
	ui.DynamicOn(func() tableShape {
		return tableShape{}
	}, func(shape tableShape) {
		cols := slices.Clone(columns)
		cols[0].RowHeader = shape.rowHeader
		var orders *ui.Signal[[]ui.SortOrder]
		if shape.multiple {
			orders = app.Orders
		}
		var cells *ui.Signal[ui.ColumnRange]
		if shape.cells {
			cells = app.Cells
		}
		var caption func()
		if shape.caption {
			caption = func() { ui.Text("Project records").Style(s.FontWeight(600)) }
		}
		direction := ui.LeftToRight
		if shape.rtl {
			direction = ui.RightToLeft
		}
		ui.Column().Direction(direction).Children(func() {
			popup := ui.NewSignal(false)
			table := nui.Table(theme, func() []string {
				return app.Items.Get()
			}, func(v string) string { return v }, cols, nui.TableOptions{Label: "Projects", Caption: "Project records", Height: float32(240), LoadingAnimation: nui.TableLoadingCarousel, RowHeight: float32(0), Selected: app.Selected, Sort: app.Sort, SortBy: orders, Cells: cells, BuildCaption: caption, BuildLoading: func() { ui.Text("Loading projects") }, OnSortChange: func(next []ui.SortOrder) {
				app.SortChanges.Set(app.SortChanges.Peek() + 1)
				app.Orders.Set(next)
			}, OnChange: func() { app.Changes.Set(app.Changes.Peek() + 1) }, OnActivate: func(id string) { app.Activated.Set(id) }})
			nui.Button(theme, "Open table popup", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() {
				table.Table.Rows.Focus(ui.FocusOptions{PreventScroll: true})
				popup.Set(true)
			})
			ui.PopoverBase(table.Table.Element, popup, func(panel ui.Element) {
				panel.Style(s.Padding(12), s.Background(s.Palette.Surface), s.Radius(8))
				nui.Button(theme, "Close table popup", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { popup.Set(false) }).AutoFocus()
			})
		})
	})
	ui.Text(func() string {
		sort := "none"
		if o := app.Sort.Get(); o.Column != "" {
			sort = o.Column
			if o.Descending {
				sort += " descending"
			}
		}
		return fmt.Sprintf("Sort: %s · Selected: %d", sort, app.Selected.Len())
	})
	ui.Textf("Sort changes: %d · Table changes: %d · Activated: %s", app.SortChanges, app.Changes, app.Activated)
}

func main() {
	app := &model{}
	app.Items = ui.NewSignalFunc([]string{"NuxtUI Go", "MyGo", "Documentation"}, slices.Equal)
	app.Selected = ui.NewSet[string]()
	app.Sort = ui.NewSignal(ui.SortOrder{})
	app.Orders = ui.NewSignalFunc([]ui.SortOrder(nil), slices.Equal)
	app.Cells = ui.NewSignal(ui.ColumnRange{})
	app.SortChanges, app.Changes = ui.NewSignal(0), ui.NewSignal(0)
	app.Activated = ui.NewSignal("None")
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Table · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
