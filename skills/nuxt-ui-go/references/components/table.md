<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Table

Display tabular data with virtual scrolling, single/multi-column sorting, and row selection.

- Category: Forms and data
- Functions: `Table`
- Types: `TableOptions`, `TableColumn`, `TableState`, `KeyedTableState`, `KeyedTableOptions`, `TableKey`, `TableCell`
- Theme key: `nui.ComponentTable` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Load data with `TableState.SetRows`, giving each row a stable, unique `ID`. Columns define text via `Value`, local sorting via `Compare`, and custom rendering via `Cell`. Point `List.SortBy` at a persistent slice for multi-column sorting, or enable `ManualSorting` for server-side sorting.

#### Borrowing and typed IDs

Sorting still leaves the application array unchanged. Borrowed rows require caller-validated unique stable IDs and main-thread rebinding after changes; clearing data releases the borrowed view. For numeric IDs, use `KeyedTableState[Request, uint64]`, `SetBorrowedRows(requests, func(row Request) uint64 { return row.ID })`, and `KeyedTableOptions[uint64]`; callbacks keep numeric IDs, including zero and values above 2^63. `TableState[T]` and `TableOptions` retain the existing string API. Use `BuildCell` with `TableCell[T].Index`, `.Value`, `.Selected`, and the separate current-build Element parameter when custom cell decoration needs row context.

#### Native Table migration

OnSelectionChange is removed. OnChange is a combined user notification: Ctrl+Down can move only the cursor, and column gestures can change only layout. Rebuilds and external updates stay silent. Read Selection.Len/Has for simple questions; requesting All or a sorted snapshot explicitly costs O(S) or O(S log S). Strict selection-only observers must own that comparison cost.

Enable Cell selection and First column as row header to try whole-row/table selection. RowHeader never sorts; RowHeight remains a ListState setting with zero keeping native automatic height. Native HeaderCell, HeaderMenu, CellMenu, FollowEnd and paging settings remain available, with their native drag/motion restrictions.

Value cells draw their text directly unless Item styles, Style callbacks, or custom cells need the decorated container; Label styles still apply to that text. All decorated cells and the header divider are preserved. The default configuration virtualizes rows and builds all columns of each visible row: 5/50/200 columns build 55/550/2200 cells in the fixed test viewport.

Select a row, press Focus outside table, then Tab back into the table. Compare active and inactive selection in light and dark mode: selected IDs, cursor, and callback counts stay unchanged. Sortable headers can also receive Tab focus and sort on Enter or Space.

## Things to know

- Headers stay pinned above the virtualized body. `Fixed` locks column reordering and resizing—it does not freeze columns while horizontally scrolling.
- `OnChange` reports cursor, selection, sort and completed column layout; read selected keys explicitly when needed. `OnActivate` fires on `Enter` or double-click (unlike Nuxt UI's single-click `select`).
- Filtering, pagination, and fetching belong to your app (use `List.EndReached` + `NearEnd` for load-more). Frozen columns, grouped headers, row expansion, and aggregation are not supported.
- `SetRows` copies and validates. `SetBorrowedRows` trusts caller-owned data and unique keys; it does not retain a membership map. Never retain the Element supplied to BuildCell.
- Native selection is emphasized while the table or an owned overlay has keyboard focus; otherwise it uses an inactive background and the text's own color. Custom Cell/BuildCell callbacks still receive actual selection. Use selected && state.List.Emphasized(c) for accent-dependent text. Explicit KeepAccent, native selection colors and cell decorations remain app-controlled. Optional native column virtualization is not enabled by this example.

## API

```go
func Table[T any, K TableKey](c *ui.Context, t Theme, s *KeyedTableState[T, K], columns []TableColumn[T], o KeyedTableOptions[K]) ui.Element
```

### TableOptions

```go
// TableOptions preserves the string-keyed table options and callbacks.
type TableOptions = KeyedTableOptions[string]
```

### TableColumn

```go
type TableColumn[T any] struct {
	ID, Title                 string
	Width, MinWidth, MaxWidth float32
	Align                     ui.Align
	Fixed                     bool // Prevents resizing/reordering; it does not freeze a scrolling column.
	// RowHeader uses native whole-row/table selection with List.CellSelect.
	// It never sorts, even when Sortable or Compare is supplied.
	RowHeader bool
	// Sortable defaults to whether Compare is provided. Explicit true without
	// Compare requires ManualSorting; false disables this column's sort UI.
	Sortable Optional[bool]
	Value    func(T) string
	Compare  func(T, T) int
	Cell     func(*ui.Context, Theme, T, bool)
	// BuildCell takes precedence over Cell and Value. The Element parameter is
	// the existing styled content container, valid only during this callback.
	BuildCell func(*ui.Context, Theme, ui.Element, TableCell[T])
	Decoration
}
```

### TableState

```go
// TableState preserves the string-keyed table API.
type TableState[T any] = KeyedTableState[T, string]
```

### KeyedTableState

```go
// KeyedTableState keeps typed row identities, selection, sorting and layout.
// SetRows owns a copy; SetBorrowedRows reads caller-owned data without copying it.
type KeyedTableState[T any, K TableKey] struct {
	List      ui.ListState
	Selection ui.Selection[K]
	Sort      ui.SortOrder

	CellBuilds int
	// contains filtered or unexported fields
}

// ClearSelection releases all chosen identities without changing the native
// bound address, cursor or range anchor. It does not emit user-input callbacks.
func (s *KeyedTableState[T, K]) ClearSelection()

// InvalidateSort requests one new sort after a comparator's captured inputs
// change. SetRows already invalidates sorting when the row data changes.
func (s *KeyedTableState[T, K]) InvalidateSort()

func (s *KeyedTableState[T, K]) Len() int

func (s *KeyedTableState[T, K]) Row(i int) T

func (s *KeyedTableState[T, K]) RowID(i int) K

// SetBorrowedRows binds caller-owned rows without copying their values. It keeps
// one identity snapshot, and reports whether input identities or order changed.
// Call it outside rendering when data changes, including same-ID value changes.
//
// Unlike SetRows, this is a trusted-data binding: the caller must supply unique,
// stable keys (nonempty for strings), and a pure key function. Validate untrusted
// data before binding it. No full membership map or validation scratch is kept.
// The slice must remain valid until the next binding; update it only on the UI
// thread between builds, then rebind before rendering. The table never changes
// the caller's array. Local sorting uses a separate permutation; manual sorting
// reads the supplied order directly. Binding nil releases all borrowed data.
func (s *KeyedTableState[T, K]) SetBorrowedRows(rows []T, key func(T) K) bool

// SetRows copies row values and validates identities once, outside rendering.
// Removed rows are removed from selection; retain the full data separately for filtering.
func (s *KeyedTableState[T, K]) SetRows(rows []T, key func(T) K)
```

### KeyedTableOptions

```go
// KeyedTableOptions configures Table with callbacks using its row identity type.
type KeyedTableOptions[K TableKey] struct {
	Label, EmptyText string
	Caption          string
	Height           float32
	Disabled         bool
	// ManualSorting keeps the SetRows order while headers update sort state.
	ManualSorting                          bool
	Loading                                bool
	LoadingColor                           Color
	LoadingAnimation                       TableLoadingAnimation
	BuildCaption, BuildEmpty, BuildLoading func(*ui.Context, Theme)
	OnSortChange                           func([]ui.SortOrder)
	// OnActivate reports the row ID on Enter or double-click.
	OnActivate func(K)
	// OnChange reports native cursor, selection, sort and column-layout changes.
	// Read Selection explicitly here only when the application needs its keys.
	OnChange func()
	Decoration
}
```

### TableKey

```go
// TableKey is a stable string or integer row identity. Numeric zero is valid.
type TableKey interface {
	~string | ~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}
```

### TableCell

```go
// TableCell describes the displayed row supplied to BuildCell.
type TableCell[T any] struct {
	Value    T
	Index    int
	Selected bool
}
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

Types documented in other references: `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Forms, dates, and data components

#### Table

##### Prepare rows and columns

TableState[T] holds the rows, sorting, selection, and column layout. It is the string-keyed alias of `KeyedTableState[T, K]`, as `TableOptions` is of `KeyedTableOptions[string]`. Call SetRows when the data changes, not on every build:

```go
// Declare the type and state in your app model.
type TaskRow struct {
    ID string
    Title string
}

var tasks nui.TableState[TaskRow]

// Run on initialization or when the data changes.
tasks.SetRows([]TaskRow{
    {ID: "task-1", Title: "Collect requirements"},
    {ID: "task-2", Title: "Review the docs"},
}, func(row TaskRow) string { return row.ID })
```

Define the columns and create the table in the view:

```go
nui.Table(c, theme, &tasks, []nui.TableColumn[TaskRow]{
    {
        ID: "title",
        Title: "Task",
        Width: 240,
        Value: func(row TaskRow) string { return row.Title },
    },
}, nui.TableOptions{Label: "Task list", Height: 320})
```

SetRows copies the rows and checks that each ID is non-empty and unique; data behind pointers in T is still yours. Selected IDs that no longer exist are removed.

##### Sorting, selection, and custom cells

| Field or method | Purpose |
| --- | --- |
| `TableColumn.Compare` | Stable local sorting |
| `TableColumn.Sortable` | Defaults to whether Compare is set; true without Compare requires ManualSorting |
| `TableColumn.Cell` / `BuildCell` | Custom cells. BuildCell decorates the existing cell Element and receives a `TableCell[T]` with Value, displayed Index, and Selected |
| `Selection` / `Sort` | A `ui.Selection` of IDs and a `ui.SortOrder` |
| `state.List.SortBy` | Point at a persistent `[]ui.SortOrder` for multi-column sorting |
| `ManualSorting` / `InvalidateSort` | Your app sorts the data / request a re-sort when a comparator's inputs change |
| `state.List.Columns` | Column widths and order, which you can persist |
| `state.List.RowHeight` | A fixed body row height in DIP (0 keeps the default) |
| `state.List.EndReached` / `NearEnd` | Load more rows near the end; see Filtering and scope |
| `Row` / `RowID` / `Len` | Read rows in the current view |

Columns also take Width, MinWidth, MaxWidth, and Align. Sorting moves rows, so act on business data by RowID or by the IDs in Selection. Clearing the sort restores the input order. A click sorts by a column; Shift-click or Ctrl/Cmd-click adds it to a multi-column sort.

OnChange fires once per user change: a cursor move, selection, sort, or finished column move, resize, or fit. A sort also fires OnSortChange. OnActivate returns the row ID on Enter or double-click. Code changes fire no callbacks. Because OnChange is not selection-specific, prefer `Selection.Len()` or `Selection.Has(id)` over copying the selection there. Save the column layout from OnChange:

```go
nui.Table(c.Key("files"), t, &app.files, columns, nui.TableOptions{
	Label: "Files",
	OnChange: func() {
		app.settings.Columns = app.files.List.Columns
		app.saveSettings()
	},
})
```

Restore it by assigning the saved `ui.TableLayout` to `List.Columns` before the first build. The active row follows its record across sorting and SetRows.

Table sets List.Key, Selection, Sort, and Label itself; do not override them. Other List fields follow MyGo's rules, except that List.MoveAnimation is not supported through Table (nui's motion levels do not govern it). List.CellSelect and DragSelect cannot be combined with row reordering. With CellSelect, a column with `RowHeader: true` selects whole rows.

Selected rows use the native accent while the table or an overlay it owns has keyboard focus. Otherwise they use an inactive background and the text's own color. Losing focus keeps the selection and active row and emits no change, sort, or activation callback. For custom accent-dependent text, use `selected && state.List.Emphasized(c)` before choosing inverted text; `TableCell.Selected` and the `Cell` boolean always describe actual selection. Explicit `List.KeepAccent`, selection colors, and cell decorations remain under app control.

##### Borrowed rows and numeric identities

Use `KeyedTableState[T, K]` and `KeyedTableOptions[K]` for string or integer IDs, including named types, zero, and the full uint64 range. Selection, RowID, and OnActivate use that key type.

`SetBorrowedRows` keeps a reference to your slice instead of copying it, for large trusted data. The keys must be unique, stable, and non-empty (for strings), the key function must be pure, and the slice must stay valid while bound. **It does not check for duplicates**, so validate untrusted input first. Change the data on the main thread between builds, and call SetBorrowedRows again before the next build, even when only values changed. Neither setter belongs in the view.

```go
type Request struct {
    ID uint64
    Path string
}

// Persistent application fields:
var requests []Request
var table nui.KeyedTableState[Request, uint64]

// After loading/filtering, on the main thread:
table.SetBorrowedRows(requests, func(row Request) uint64 { return row.ID })

// During the view build:
nui.Table(c, theme, &table, []nui.TableColumn[Request]{
    {ID: "path", Title: "Path", Value: func(row Request) string { return row.Path }},
}, nui.KeyedTableOptions[uint64]{
    Label: "Requests", ManualSorting: true,
    OnActivate: func(id uint64) { fmt.Println(id) },
})
```

SetBorrowedRows returns whether the IDs or their order changed. Local sorting never reorders your slice. Binding nil releases the data, and `ClearSelection` releases the selection's memory.

##### Filtering and scope

To load more rows while scrolling, set `state.List.EndReached` (and `NearEnd`), start the request in the background, and append the page with SetRows in `Window.Update`. EndReached fires once per approach to the end, only for user scrolling, and fires no Table callbacks.

EmptyText and BuildEmpty set the empty content. Loading shows a loading bar over the existing data (LoadingColor, and LoadingAnimation with Progress's presets); with no data, BuildLoading replaces the empty content. Caption describes the table to assistive technology, and BuildCaption shows a visible title. Height defaults to 320 DIP; the header stays fixed while the body scrolls.

The default configuration virtualizes rows but builds every column of each visible row, so wide tables cost more per row. The native runtime offers optional column virtualization; nui does not enable it by default or in these examples. Plain Value columns without Item styling, Style, or custom cells draw their text directly, which is cheaper.

`Fixed` **only prevents moving and resizing a column**; it does not freeze it while scrolling. The nui column API does not expose frozen columns, multi-level headers, expandable rows, or grouping. Tab reaches sortable headers, where Enter or Space sorts; Enter on a body row retains row activation.

#### Style part index (excerpt)

| Component | Parts |
| --- | --- |
| Table | Root, CaptionSlot, Body, Panel, Item, Label, EmptySlot, LoadingSlot, Indicator, SeparatorSlot (the header divider) |

### Inputs, selection, and fields

#### Popover and ScrollArea › ScrollArea: give content a scrolling region (excerpt)

ScrollArea builds all of its content every time and has no virtualization, edge shadows, or infinite loading. For long lists, use Listbox or Table.

### Compatibility and known limitations

#### Feature scope › Data and files (excerpt)

| Area | Supported | Not provided, or left to the app |
| --- | --- | --- |
| Table / Tree | Virtual lists with stable IDs. Table: multi-column and manual sorting, keyboard-sortable headers, focus-dependent selection colors, change notifications, loading content. Tree: linked selection for loaded nodes | No TanStack configuration, nui frozen-column API, multi-level headers, grouping, or tree drag and drop. Default Table configuration builds all columns of visible rows |

## Complete example

A runnable program. App state lives in `example`, outside the view, and the view only builds UI.

```go
package main

import (
	"cmp"
	"fmt"
	"log"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type example struct {
	Table                     nui.TableState[string]
	Orders                    []ui.SortOrder
	Empty, Multiple, Borrowed bool
	Rows                      []string
	SortChanges, Changes      int
	Activated                 string
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	s.Table.List.CellSelect = false
	s.Table.List.RowHeight = float32(0)
	if s.Empty != false || s.Borrowed != false {
		s.Empty = false
		s.Borrowed = false
		rows := s.Rows
		if s.Empty {
			rows = nil
		}
		if s.Borrowed {
			s.Table.SetBorrowedRows(rows, func(v string) string { return v })
		} else {
			s.Table.SetRows(rows, func(v string) string { return v })
		}
	}

	direction := ui.LeftToRight

	ui.Row(c).Wrap().Gap(8).Children(func() {
		nui.Button(c.Key("sort"), t, "Sort Project descending", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() {
			s.Table.Sort = ui.SortOrder{Column: "name", Descending: true}
			if s.Multiple {
				s.Orders = []ui.SortOrder{s.Table.Sort}
			}
		})
		nui.Button(c.Key("focus-outside"), t, "Focus outside table", nui.ButtonOptions{Variant: nui.Outline})
		nui.Button(c.Key("restore"), t, "Restore input order", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { s.Table.Sort = ui.SortOrder{}; s.Orders = nil })
	})
	ui.Column(c.Key("direction")).Direction(direction).Children(func() {
		nui.Table(c.Key("table"), t, &s.Table, []nui.TableColumn[string]{
			{ID: "name", Title: "Project", Width: 240, MinWidth: 100, Value: func(v string) string { return v }, Compare: func(a, b string) int { return strings.Compare(a, b) }},
			{ID: "length", Title: "Length", Width: 100, MinWidth: 80, Value: func(v string) string { return fmt.Sprint(len(v)) }, Compare: func(a, b string) int { return cmp.Compare(len(a), len(b)) }},
		}, nui.TableOptions{Label: "Projects", Caption: "Project records", Height: float32(240), LoadingAnimation: nui.TableLoadingCarousel, BuildLoading: func(c *ui.Context, _ nui.Theme) { ui.Text(c, "Loading projects") }, OnSortChange: func([]ui.SortOrder) { s.SortChanges++ }, OnChange: func() { s.Changes++ }, OnActivate: func(id string) { s.Activated = id }})
	})
	first := "None"
	if s.Table.Len() > 0 {
		first = s.Table.RowID(0)
	}
	ui.Textf(c, "First: %s · Selected: %d", first, s.Table.Selection.Len())
	ui.Textf(c, "Sort changes: %d · Table changes: %d · Activated: %s", s.SortChanges, s.Changes, s.Activated)
}

func main() {
	s := &example{}

	s.Rows = []string{"NuxtUI Go", "MyGo", "Documentation"}
	s.Table.SetRows(s.Rows, func(v string) string { return v })
	s.Activated = "None"
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Table · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
