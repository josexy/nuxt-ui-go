package nui

import (
	"cmp"
	"fmt"
	"reflect"
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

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

// TableKey is a row's key, a string or an integer, by which its row is
// kept as the items change. Numeric zero is a key; an empty string is not.
type TableKey interface {
	~string | ~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}

// TableOptions are the options of a Table keyed by strings.
type TableOptions = KeyedTableOptions[string]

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

// TableProps is what Table takes for its options: options set once, or a
// function giving them, which it follows.
type TableProps[K TableKey] interface {
	KeyedTableOptions[K] | func() KeyedTableOptions[K]
}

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
func Table[T any, K TableKey, I ui.ListValue[T], P TableProps[K]](t Theme, items I, key func(T) K, columns []TableColumn[T], props P) *TableElement[T, K] {
	if key == nil {
		panic("nui: Table requires row keys")
	}
	opts := options[KeyedTableOptions[K]](props)
	first := ui.Untrack(opts)
	checkLoadingAnimation(first.LoadingAnimation, "table")
	native := tableColumns(columns, first.ManualSorting)
	tb := &table[T, K]{t: t, opts: opts, key: key, columns: columns, c: ui.Current()}
	tb.bind(first)
	list := listOf[T](items)
	// One map serves each check, so new items of the same size allocate
	// none.
	seen := map[K]struct{}{}
	checked := ui.NewMemoFunc(func() []T {
		all := list()
		checkTableKeys(all, key, seen)
		return all
	}, nil)
	tb.rows = ui.NewMemoFunc(func() []T { return tb.sorted(checked.Get()) }, nil)
	return tb.make(props, native)
}

// tableColumns returns MyGo's columns of columns, checking their IDs and
// that a sortable column can sort.
func tableColumns[T any](columns []TableColumn[T], manual bool) []ui.TableColumn {
	seen := map[string]bool{}
	native := make([]ui.TableColumn, len(columns))
	for i, col := range columns {
		if col.ID == "" || seen[col.ID] {
			panic(fmt.Sprintf("nui: Table columns require unique non-empty IDs: %q", col.ID))
		}
		seen[col.ID] = true
		sortable := col.sortable()
		if sortable && col.Compare == nil && !manual {
			panic("nui: sortable Table columns require Compare or ManualSorting")
		}
		native[i] = ui.TableColumn{ID: col.ID, Title: col.Title, Width: col.Width, MinWidth: col.MinWidth, MaxWidth: col.MaxWidth,
			Align: col.Align, Sortable: sortable, Fixed: col.Fixed, RowHeader: col.RowHeader}
	}
	return native
}

func (col TableColumn[T]) sortable() bool {
	return !col.RowHeader && valueOr(col.Sortable, col.Compare != nil)
}

// checkTableKeys panics on an empty string key or a repeated one; seen
// is a map to use, emptied first and after.
func checkTableKeys[T any, K TableKey](items []T, key func(T) K, seen map[K]struct{}) {
	clear(seen)
	defer clear(seen)
	text := reflect.TypeFor[K]().Kind() == reflect.String
	var zero K
	for _, item := range items {
		k := key(item)
		if text && k == zero {
			panic("nui: Table rows require non-empty IDs")
		}
		if _, ok := seen[k]; ok {
			panic(fmt.Sprintf("nui: duplicate Table row ID %v", k))
		}
		seen[k] = struct{}{}
	}
}

// tableKeyLabel is a key as text, for a row with no Value to name it.
func tableKeyLabel[K TableKey](k K) string {
	switch v := any(k).(type) {
	case string:
		return v
	case int:
		return strconv.Itoa(v)
	case uint64:
		return strconv.FormatUint(v, 10)
	}
	return fmt.Sprint(k)
}

// table is a Table instance: the bindings it shows, lent or its own.
type table[T any, K TableKey] struct {
	t       Theme
	opts    func() KeyedTableOptions[K]
	key     func(T) K
	columns []TableColumn[T]
	rows    *ui.Memo[[]T]
	c       *ui.Context

	selected *ui.Set[K]
	// cursor is MyGo's: the key the keys move from. active is the app's,
	// lent, which cursor follows and writes back to; nil for none.
	cursor, active *ui.Signal[K]
	sort           *ui.Signal[ui.SortOrder]
	by             *ui.Signal[[]ui.SortOrder]
	layout         *ui.Signal[ui.TableLayout]
	// seen is the cursor's key already told, by OnChange or as the app's:
	// a move from it the user made alone, with Ctrl and the arrows, tells
	// OnChange too.
	seen K
	// told is the sort OnSortChange last heard of, or the app set.
	told []ui.SortOrder
	// changes counts the changes MyGo's table reported as the user's;
	// reported is the count the callbacks told. resorted marks a sort among
	// those not yet told.
	changes  *ui.Signal[int]
	reported int
	resorted bool
}

// tableTold is what the callbacks follow: the user's changes MyGo
// reported, and the cursor.
type tableTold[K TableKey] struct {
	changes int
	cursor  K
}

// bind takes the signals first lends, or makes the table's own.
func (tb *table[T, K]) bind(first KeyedTableOptions[K]) {
	tb.selected = first.Selected
	if tb.selected == nil {
		tb.selected = ui.NewSet[K]()
	}
	tb.active = first.Active
	var start K
	if tb.active != nil {
		start = tb.active.Peek()
	}
	tb.cursor, tb.seen = ui.NewSignal(start), start
	tb.changes = ui.NewSignal(0)
	tb.sort = first.Sort
	if tb.sort == nil {
		tb.sort = ui.NewSignal(ui.SortOrder{})
	}
	tb.by = first.SortBy
	tb.layout = first.Columns
	if tb.layout == nil {
		tb.layout = ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal)
	}
	tb.told = ui.Untrack(tb.orders)
}

// orders returns the sort, followed.
func (tb *table[T, K]) orders() []ui.SortOrder {
	if tb.by != nil {
		return tb.by.Get()
	}
	if o := tb.sort.Get(); o.Column != "" {
		return []ui.SortOrder{o}
	}
	return nil
}

// sorted returns items in the order of the sort: stably by the sortable
// columns it names, or as given with ManualSorting or no such column.
func (tb *table[T, K]) sorted(items []T) []T {
	orders := tb.orders()
	if tb.opts().ManualSorting || len(orders) == 0 {
		return items
	}
	compare := make([]func(T, T) int, 0, len(orders))
	descending := make([]bool, 0, len(orders))
	for _, o := range orders {
		i := slices.IndexFunc(tb.columns, func(c TableColumn[T]) bool { return c.ID == o.Column })
		if i < 0 || !tb.columns[i].sortable() || tb.columns[i].Compare == nil {
			continue
		}
		compare = append(compare, tb.columns[i].Compare)
		descending = append(descending, o.Descending)
	}
	if len(compare) == 0 {
		return items
	}
	order := make([]int, len(items))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int {
		for k, fn := range compare {
			left, right := items[a], items[b]
			if descending[k] {
				left, right = right, left
			}
			if v := fn(left, right); v != 0 {
				return v
			}
		}
		return cmp.Compare(a, b)
	})
	out := make([]T, len(items))
	for i, at := range order {
		out[i] = items[at]
	}
	return out
}

// changed counts a change of the user's that MyGo's table reported as it
// wrote it. The callbacks wait for the gesture's writes to be done: MyGo
// reports a click on a row header twice, for the cells and for the rows.
func (tb *table[T, K]) changed() {
	// The sort is written, and the effect keeping told runs later.
	if !slices.Equal(ui.Untrack(tb.orders), tb.told) {
		tb.resorted = true
	}
	tb.changes.Set(tb.changes.Peek() + 1)
}

// follow keeps the cursor and the app's in step, and calls the callbacks
// once a gesture, for the changes MyGo's table reported and for a move of
// the cursor alone, which it does not report.
func (tb *table[T, K]) follow() {
	// The app's sort is not the user's.
	ui.Effect(func() { tb.told = slices.Clone(tb.orders()) })
	if tb.active != nil {
		ui.Watch(tb.active.Get, func(k, _ K) {
			if tb.cursor.Peek() != k {
				tb.seen = k
				tb.cursor.Set(k)
			}
		})
	}
	ui.Watch(func() tableTold[K] {
		return tableTold[K]{tb.changes.Get(), tb.cursor.Get()}
	}, func(n, _ tableTold[K]) {
		if n.changes == tb.reported && n.cursor == tb.seen {
			return
		}
		tb.reported, tb.seen = n.changes, n.cursor
		if tb.active != nil {
			tb.active.Set(n.cursor)
		}
		o := ui.Untrack(tb.opts)
		if tb.resorted {
			tb.resorted = false
			if o.OnSortChange != nil {
				o.OnSortChange(slices.Clone(ui.Untrack(tb.orders)))
			}
		}
		if o.OnChange != nil {
			o.OnChange()
		}
	})
}
