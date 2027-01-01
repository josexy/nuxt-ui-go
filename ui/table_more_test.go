package nui_test

import (
	"cmp"
	"fmt"
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

// rowNames are the names of the body rows made, in order.
func rowNames(tt *ui.Tester, prefix string) []string {
	var names []string
	for _, info := range tt.AccessAll() {
		if info.Role == ui.RoleRow && strings.HasPrefix(info.Name, prefix) {
			names = append(names, info.Name)
		}
	}
	return names
}

func stringColumn(id, title string) nui.TableColumn[string] {
	return nui.TableColumn[string]{ID: id, Title: title, Width: 250, Value: func(v string) string { return v }, Compare: strings.Compare}
}

// AccessNamed finds the cell first because it takes its name from the text.
// Find returns the bounds of the text inside the cell, even when clipped.
// Use it only past the first column: that column's Value also labels the
// row, so Find returns the whole row.
func cellTextBounds(t testing.TB, tt *ui.Tester, text string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(text)
	if !ok || r.Empty() {
		t.Fatalf("missing cell text %q", text)
	}
	return r
}

// Only the rows in view are made, whatever the count; sorting and the
// selection follow the keys.
func TestTableVirtualizesSortsAndKeepsSelection(t *testing.T) {
	for _, count := range []int{100, 10000, 100000} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			rows := make([]string, count)
			for i := range rows {
				rows[i] = fmt.Sprintf("Row %06d", i)
			}
			items := ui.NewSignalFunc(rows, nil)
			selected := ui.NewSet[string]()
			cells := 0
			cols := []nui.TableColumn[string]{{ID: "name", Title: "Name", Width: 300, Compare: strings.Compare, Cell: func(v string) { cells++; ui.Text(v) }}}
			tt := tester(t, func() {
				nui.Table(nui.App(nui.AppConfig{}), items, func(v string) string { return v }, cols, nui.TableOptions{Label: "Records", Height: 320, Selected: selected}).Style(s.Width(400))
			}, 500, 400)
			if cells > 32 {
				t.Fatalf("made %d cells for %d rows", cells, count)
			}
			click(t, tt, "Row 000000")
			click(t, tt, "Name")
			click(t, tt, "Name")
			// The table keeps the row at its top in view as it sorts.
			got := rowNames(tt, "Row ")
			if !slices.IsSortedFunc(got, func(a, b string) int { return strings.Compare(b, a) }) || !selected.PeekHas(rows[0]) {
				t.Fatalf("sorted descending, the rows are %q; Row 000000 chosen: %v", got, selected.PeekHas(rows[0]))
			}
			items.Set(rows[1:])
			tt.Frame()
			if tt.HasText(rows[0]) {
				t.Fatal("a removed row still shows")
			}
			clean(t, tt)
		})
	}
}

// Rows inserted above, a column resized and the rows scrolled keep the
// chosen row; only the resize is the user's change.
func TestTableInsertionResizeAndScrollIdentity(t *testing.T) {
	rows := make([]string, 200)
	for i := range rows {
		rows[i] = fmt.Sprintf("Record %03d", i)
	}
	items := ui.NewSignalFunc(rows, slices.Equal)
	selected := ui.NewSet[string]()
	layout := ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal)
	cols := []nui.TableColumn[string]{{ID: "name", Title: "Name", Width: 250, MinWidth: 150, MaxWidth: 400, Value: func(v string) string { return v }, Compare: strings.Compare}, {ID: "id", Title: "ID", Width: 150, Value: func(v string) string { return v }}}
	sortChanges, changes, activated := 0, 0, ""
	tt := tester(t, func() {
		nui.Table(nui.App(nui.AppConfig{}), items, func(v string) string { return v }, cols, nui.TableOptions{Label: "Table", Caption: "Records caption", Height: 300, Selected: selected, Columns: layout,
			OnSortChange: func([]ui.SortOrder) { sortChanges++ }, OnChange: func() { changes++ }, OnActivate: func(id string) { activated = id }}).Style(s.Width(420))
	}, 500, 400)
	click(t, tt, "Record 000")
	tt.Key(0, ui.KeyEnter)
	if changes != 1 || activated != "Record 000" {
		t.Fatalf("events: %d changes, activated %q", changes, activated)
	}
	items.Set(append([]string{"Inserted"}, rows...))
	tt.Frame()
	if info, _ := tt.AccessByRole(ui.RoleRow, "Record 000"); !info.Selected {
		t.Fatal("the insertion lost the chosen row")
	}
	header := columnHeader(t, tt, "Name")
	x, y := header.X+header.W-2, header.Y+header.H/2
	tt.PressButton(ui.Point{X: x, Y: y}, 0, 1)
	tt.MoveTo(ui.Point{X: x + 30, Y: y})
	tt.ReleaseButton(ui.Point{X: x + 30, Y: y}, 0)
	if layout.Peek().Widths["name"] <= 250 {
		t.Fatalf("the resize: %+v", layout.Peek().Widths)
	}
	tt.Scroll(ui.Point{X: 300, Y: 200}, 0, 3000)
	tt.Frame()
	if !selected.PeekHas("Record 000") || changes != 2 || sortChanges != 0 {
		t.Fatalf("after the resize and the scroll: chosen %v, %d changes, %d sorts", selected.PeekHas("Record 000"), changes, sortChanges)
	}
	clean(t, tt)
}

// Sorting: Descending swaps a comparator's arguments, so one returning
// math.MinInt sorts right; no sort is the latest input order; SortBy's
// later columns break ties and equal rows keep the input order; a
// comparator reading a signal sorts again as it changes; a sort naming no
// sortable column sorts nothing.
func TestTableSortingRules(t *testing.T) {
	items := ui.NewSignalFunc([]string{"c", "b", "a"}, slices.Equal)
	by := ui.NewSignalFunc([]ui.SortOrder{{Column: "name", Descending: true}}, slices.Equal)
	reverse := ui.NewSignal(false)
	changes := 0
	cols := []nui.TableColumn[string]{
		{ID: "name", Title: "Name", Width: 200, Value: func(v string) string { return "row " + v }, Compare: func(a, b string) int {
			if reverse.Get() {
				a, b = b, a
			}
			if a[:1] < b[:1] {
				return math.MinInt
			}
			if a[:1] > b[:1] {
				return 1
			}
			return 0
		}},
		{ID: "id", Title: "ID", Width: 100, Value: func(v string) string { return "#" + v }, Compare: strings.Compare},
		{ID: "plain", Title: "Plain", Width: 100, Value: func(v string) string { return "~" + v }},
	}
	tt := tester(t, func() {
		nui.Table(nui.App(nui.AppConfig{}), items, func(v string) string { return v }, cols, nui.TableOptions{Label: "Sorted", SortBy: by,
			OnChange: func() { changes++ }, OnSortChange: func([]ui.SortOrder) { changes++ }}).Style(s.Width(450))
	}, 500, 400)
	order := func() []string {
		var out []string
		for _, name := range rowNames(tt, "row ") {
			out = append(out, strings.TrimPrefix(name, "row "))
		}
		return out
	}
	expect := func(step string, want ...string) {
		t.Helper()
		tt.Frame()
		if got := order(); !slices.Equal(got, want) {
			t.Fatalf("%s: rows %q, want %q", step, got, want)
		}
	}
	expect("descending", "c", "b", "a")
	items.Set([]string{"b", "a", "c"})
	by.Set([]ui.SortOrder{{Column: "name"}})
	expect("ascending", "a", "b", "c")
	by.Set(nil)
	expect("no sort", "b", "a", "c")
	items.Set([]string{"b2", "a2", "b1", "a1"})
	by.Set([]ui.SortOrder{{Column: "name"}, {Column: "id"}})
	expect("by name, then id", "a1", "a2", "b1", "b2")
	by.Set([]ui.SortOrder{{Column: "name"}})
	expect("equal names keep the input order", "a2", "a1", "b2", "b1")
	reverse.Set(true)
	expect("the comparator's signal", "b2", "b1", "a2", "a1")
	by.Set([]ui.SortOrder{{Column: "plain"}, {Column: "gone"}})
	expect("no sortable column", "b2", "a2", "b1", "a1")
	if changes != 0 {
		t.Fatalf("the app's sorts called the callbacks %d times", changes)
	}
	clean(t, tt)
}

// ManualSorting keeps the app's order while a header click changes the
// sort and tells OnSortChange; a column that is not Sortable does not
// sort.
func TestTableManualSortingAndUnsortableColumns(t *testing.T) {
	sort := ui.NewSignal(ui.SortOrder{Column: "name", Descending: true})
	sorts := 0
	cols := []nui.TableColumn[string]{
		{ID: "name", Title: "Name", Width: 200, Sortable: nui.Set(true), Value: func(v string) string { return "row " + v }},
		{ID: "off", Title: "Off", Width: 100, Sortable: nui.Set(false), Value: func(v string) string { return "-" + v }, Compare: strings.Compare},
	}
	tt := tester(t, func() {
		nui.Table(nui.App(nui.AppConfig{}), []string{"b", "a", "c"}, func(v string) string { return v }, cols,
			nui.TableOptions{Label: "Manual", ManualSorting: true, Sort: sort, OnSortChange: func([]ui.SortOrder) { sorts++ }}).Style(s.Width(350))
	}, 450, 300)
	click(t, tt, "Name")
	if got := rowNames(tt, "row "); sort.Peek().Descending || got[0] != "row b" || sorts != 1 {
		t.Fatalf("manual sort: %+v, rows %q, %d sorts", sort.Peek(), got, sorts)
	}
	click(t, tt, "Off")
	if sort.Peek().Column != "name" || sorts != 1 {
		t.Fatalf("an unsortable column sorted: %+v", sort.Peek())
	}
	defer func() {
		if r := fmt.Sprint(recover()); !strings.Contains(r, "require Compare or ManualSorting") {
			t.Fatalf("a sortable column without Compare: %q", r)
		}
	}()
	ui.NewTester(func() {
		nui.Table(nui.App(nui.AppConfig{}), []string{"a"}, func(v string) string { return v }, cols, nui.TableOptions{})
	}, 300, 300)
	clean(t, tt)
}

// With no rows, the empty content shows under the header; loading,
// BuildLoading replaces it.
func TestTableEmptyAndLoadingContent(t *testing.T) {
	custom := ui.NewSignal(false)
	loading := ui.NewSignal(false)
	tt := tester(t, func() {
		nui.Table(nui.App(nui.AppConfig{}), []string(nil), func(v string) string { return v }, []nui.TableColumn[string]{stringColumn("name", "Name")}, func() nui.TableOptions {
			o := nui.TableOptions{Label: "Empty", Loading: loading.Get(), BuildLoading: func() { ui.Text("Fetching rows") }}
			if custom.Get() {
				o.BuildEmpty = func() { ui.Text("Nothing here") }
			}
			return o
		}).Style(s.Width(400))
	}, 500, 400)
	header, empty := columnHeader(t, tt, "Name"), bounds(t, tt, "No data")
	if empty.Y < header.Y+header.H {
		t.Fatal("the empty content is above the header")
	}
	if info, ok := tt.AccessByRole(ui.RoleStatus, "No data"); !ok || info.Name != "No data" {
		t.Fatalf("the empty text is not a status: %+v", info)
	}
	custom.Set(true)
	tt.Frame()
	if !tt.HasText("Nothing here") || tt.HasText("No data") {
		t.Fatal("empty builder not mounted")
	}
	loading.Set(true)
	tt.Frame()
	if tt.HasText("Nothing here") || !tt.HasText("Fetching rows") || tt.HasText("No data") {
		t.Fatal("BuildLoading did not replace the empty content")
	}
	clean(t, tt)
}

// The app's items changed twice before a frame: the cursor follows its
// record, and Enter activates it only while it is there.
func TestTableActiveRowSurvivesBatchedItems(t *testing.T) {
	for _, tc := range []struct {
		name string
		last []tableFile
		want []string
	}{
		{"remove another record", []tableFile{tableFiles[1], tableFiles[2]}, []string{"b"}},
		{"remove the active record", []tableFile{tableFiles[0], tableFiles[2]}, nil},
		{"clear all records", nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newTableHarness(t)
			click(t, h.Tester, "Beta")
			before := h.counts
			h.items.Set([]tableFile{tableFiles[1], tableFiles[0], tableFiles[2]})
			h.items.Set(tc.last)
			h.Frame()
			h.Frame()
			h.expect("the app's items", before)
			h.Key(0, ui.KeyEnter)
			if !slices.Equal(h.activated, tc.want) {
				t.Fatalf("Enter activated %q, want %q", h.activated, tc.want)
			}
			clean(t, h.Tester)
		})
	}
}

// The documented way to keep a column layout: lend Columns a signal,
// save it from OnChange, and lend the saved layout to the next table.
func TestTableColumnLayoutPersistsThroughOnChange(t *testing.T) {
	var saved ui.TableLayout
	saves := 0
	columns := []nui.TableColumn[tableFile]{
		{ID: "name", Title: "Name", Width: 160, Value: func(f tableFile) string { return f.Name }},
		{ID: "modified", Title: "Modified", Width: 120, Value: func(f tableFile) string { return f.Modified }},
	}
	build := func(layout *ui.Signal[ui.TableLayout]) *ui.Tester {
		return tester(t, func() {
			nui.Table(nui.App(nui.AppConfig{}), tableFiles, tableFileID, columns, nui.TableOptions{Label: "Files", Columns: layout,
				OnChange: func() { saved = layout.Peek(); saves++ }})
		}, 600, 300)
	}
	tt := build(ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal))
	name := columnHeader(t, tt, "Name")
	edge, y := name.X+name.W-2, name.Y+name.H/2
	tt.PressButton(ui.Point{X: edge, Y: y}, 0, 1)
	tt.MoveTo(ui.Point{X: edge + 20, Y: y})
	tt.MoveTo(ui.Point{X: edge + 40, Y: y})
	tt.ReleaseButton(ui.Point{X: edge + 40, Y: y}, 0)
	if saves != 1 || saved.Widths["name"] != 200 {
		t.Fatalf("saved %d times: %+v", saves, saved)
	}
	restored := build(ui.NewSignalFunc(saved, ui.TableLayout.Equal))
	if w := columnHeader(t, restored, "Name").W; w != 200 {
		t.Fatalf("the restored Name is %v wide", w)
	}
	clean(t, tt)
	clean(t, restored)
}

// With Cells, a click on a cell chooses its row and column, one on a row
// header the whole row, and one on the row headers' heading every row,
// without sorting; the app's sort by a row header sorts nothing.
func TestTableRowHeadersKeepNativeCellSelection(t *testing.T) {
	cells := ui.NewSignal(ui.ColumnRange{})
	selected := ui.NewSet[int]()
	sort := ui.NewSignal(ui.SortOrder{})
	changes, sorts := 0, 0
	columns := []nui.TableColumn[int]{
		{ID: "row", Title: "#", Width: 60, RowHeader: true, Sortable: nui.Set(true), Value: func(v int) string { return fmt.Sprintf("Row %d", v) }},
		{ID: "name", Title: "Name", Width: 140, Value: func(v int) string { return fmt.Sprintf("Name %d", v) }},
		{ID: "value", Title: "Value", Width: 140, Value: func(v int) string { return fmt.Sprintf("Value %d", v) }},
	}
	tt := tester(t, func() {
		nui.Table(nui.App(nui.AppConfig{DisableAnimations: true}), []int{0, 1, 2}, func(v int) int { return v }, columns,
			nui.KeyedTableOptions[int]{Label: "Rows", Cells: cells, Selected: selected, Sort: sort, RowHeight: 42, NearEnd: 7,
				OnChange: func() { changes++ }, OnSortChange: func([]ui.SortOrder) { sorts++ }}).Style(s.Width(400))
	}, 450, 400)
	click(t, tt, "Name 1")
	if c := cells.Peek(); c.All || c.Cursor != "name" || !selected.PeekHas(1) {
		t.Fatalf("an ordinary cell: %+v, row 1 chosen %v", c, selected.PeekHas(1))
	}
	header, ok := tt.AccessByRole(ui.RoleRowHeader, "Row 0")
	if !ok {
		t.Fatal("the row header has no row-header role")
	}
	tt.ClickAt(ui.Point{X: header.Bounds.X + header.Bounds.W/2, Y: header.Bounds.Y + header.Bounds.H/2})
	if c := cells.Peek(); !c.All || !slices.Equal(slices.Sorted(slices.Values(selected.PeekKeys())), []int{0}) {
		t.Fatalf("a row header: %+v, rows %v", c, selected.PeekKeys())
	}
	click(t, tt, "#")
	if selected.PeekLen() != 3 || sort.Peek() != (ui.SortOrder{}) || sorts != 0 || changes != 3 {
		t.Fatalf("the row headers' heading: %d rows, sort %+v, %d/%d callbacks", selected.PeekLen(), sort.Peek(), changes, sorts)
	}
	sort.Set(ui.SortOrder{Column: "row", Descending: true})
	tt.Frame()
	if got := rowNames(tt, "Row "); got[0] != "Row 0" || changes != 3 {
		t.Fatalf("the app's sort by a row header sorted %q", got)
	}
	clean(t, tt)
}

func TestTableLastColumnKeepsScrollbarClearance(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprintf("rtl=%v", rtl), func(t *testing.T) {
			rows := ui.NewSignalFunc([]int{1}, slices.Equal)
			changes := 0
			var table *nui.TableElement[int, int]
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{DisableAnimations: true})
				table = nui.Table(th, rows, func(i int) int { return i }, []nui.TableColumn[int]{
					{ID: "file", Title: "File", Width: 120, Value: func(i int) string { return fmt.Sprintf("File %d", i) }},
					{ID: "size", Title: "Size", Align: s.End, Value: func(i int) string { return fmt.Sprintf("%d MB", i) }},
				}, nui.KeyedTableOptions[int]{Height: 160, OnChange: func() { changes++ }})
				table.Style(s.Width(400))
			}, 450, 240)
			if rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			check := func() ui.Rect {
				t.Helper()
				head := columnHeader(t, tt, "Size")
				cell := accessByRole(t, tt, ui.RoleCell, "1 MB").Bounds
				text := cellTextBounds(t, tt, "1 MB")
				body := table.Table.Rows.Bounds()
				track := ui.ScrollbarStyle{}.Resolve(nui.Light().Native()).TrackWidth
				if rtl && head.X < body.X+track || !rtl && head.X+head.W > body.X+body.W-track {
					t.Fatalf("last header %+v overlaps the %v DIP track in %+v", head, track, body)
				}
				if cell.X != head.X || cell.W != head.W {
					t.Fatalf("last cell %v is misaligned with header %v", cell, head)
				}
				if !cell.Contains(text.Center()) || text.X <= cell.X || text.X+text.W >= cell.X+cell.W {
					t.Fatalf("text %v must fit inside the padded last cell %v", text, cell)
				}
				return head
			}
			before := check()
			items := make([]int, 100)
			for i := range items {
				items[i] = i + 1
			}
			rows.Set(items)
			tt.Frame()
			if after := check(); before != after || changes != 0 {
				t.Fatalf("overflow moved header or notified: %+v %+v changes=%d", before, after, changes)
			}
			clean(t, tt)
		})
	}
}

// Menus given to MyGo's table right after Table returns reach the
// headers and the cells.
func TestTablePreservesNativeHeaderAndCellMenus(t *testing.T) {
	header, column := -1, -1
	var row string
	selected := ui.NewSet[string]()
	active := ui.NewSignal("")
	var counts tableCounts
	var table *nui.TableElement[string, string]
	tt := tester(t, func() {
		ui.TextInput(ui.NewSignal("")).Label("Outside")
		tb := nui.Table(nui.App(nui.AppConfig{DisableAnimations: true}), []string{"Alpha", "Beta"}, func(v string) string { return v },
			[]nui.TableColumn[string]{{ID: "name", Title: "Name", Width: 160, Value: func(v string) string { return v }}, {ID: "extra", Title: "Extra", Width: 160, Value: func(v string) string { return "Extra " + v }}},
			nui.TableOptions{Height: 220, Selected: selected, Active: active,
				OnChange: func() { counts.change++ }, OnSortChange: func([]ui.SortOrder) { counts.sort++ }, OnActivate: func(string) { counts.activate++ }})
		table = tb
		tb.Table.HeaderMenu(func(m *ui.Menu, col int) {
			m.Item("Header action").OnClick(func() { header = col })
		}).CellMenu(func(m *ui.Menu, item string, col int) {
			m.Item("Cell action").OnClick(func() { row, column = item, col })
		})
		tb.Style(s.Width(350))
	}, 450, 350)
	if err := tt.RightClick("Extra"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Header action"); err != nil {
		t.Fatal(err)
	}
	if err := tt.RightClick("Extra Beta"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Cell action"); err != nil {
		t.Fatal(err)
	}
	if header != 1 || row != "Beta" || column != 1 || !selected.PeekHas("Beta") {
		t.Fatalf("menus: header %d, cell %q/%d, Beta chosen %v", header, row, column, selected.PeekHas("Beta"))
	}
	click(t, tt, "Outside")
	if !tt.Focused("Outside") || active.Peek() != "Beta" {
		t.Fatal("missing external focus or wrong active row")
	}
	before := counts
	if err := tt.RightClick("Extra Beta"); err != nil {
		t.Fatal(err)
	}
	tt.CloseMenu()
	tt.Frame()
	if !table.Table.Rows.Focused() || active.Peek() != "Beta" || !selected.PeekHas("Beta") || counts != before {
		t.Fatal("secondary click did not restore row focus silently", active.Peek(), counts, before)
	}
	clean(t, tt)
}

// Chosen rows show in the accent while the table has the focus, and in
// the text's own colour otherwise; a cell's own slots stay; a disabled
// table takes no input.
func TestTableSelectionEmphasisFollowsFocus(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprintf("dark=%v", dark), func(t *testing.T) {
			tk := nui.Light()
			if dark {
				tk = nui.Dark()
			}
			tk.Motion.Disabled = true
			marker := s.RGB(206, 41, 159)
			selected := ui.NewSet[string]()
			disabled := ui.NewSignal(false)
			var counts tableCounts
			columns := []nui.TableColumn[string]{
				{ID: "plain", Title: "Plain", Width: 130, Value: func(v string) string { return "Plain " + v }, Compare: strings.Compare},
				{ID: "decorated", Title: "Decorated", Width: 150, Value: func(v string) string { return "Decorated " + v },
					Slots: nui.Slots{nui.Item: s.Background(marker), nui.Label: s.TextColor(s.RGB(255, 255, 255))}},
			}
			tt := tester(t, func() {
				ui.Column().Style(s.Gap(12)).Children(func() {
					ui.TextInput(ui.NewSignal("")).Label("Outside")
					nui.Table(nui.Fixed(tk), []string{"alpha", "bravo"}, func(v string) string { return v }, columns, func() nui.TableOptions {
						return nui.TableOptions{Label: "Rows", Height: 200, Disabled: disabled.Get(), Selected: selected,
							OnChange: func() { counts.change++ }, OnSortChange: func([]ui.SortOrder) { counts.sort++ }, OnActivate: func(string) { counts.activate++ }}
					}).Style(s.Width(560))
				})
			}, 650, 450)
			click(t, tt, "Plain alpha")
			tt.MoveTo(ui.Point{X: 640, Y: 440})
			initial := counts
			check := func(focused bool) {
				t.Helper()
				tt.Frame()
				want := tk.Muted
				if focused {
					want = tk.Native().AccentText
				}
				if countWhere(tt.Image(), bounds(t, tt, "Plain alpha"), func(v color.RGBA) bool { return near(v, rgba(want), 8) }) == 0 {
					t.Fatalf("focused=%v: the chosen row's text is not %v", focused, want)
				}
				if countWhere(tt.Image(), bounds(t, tt, "Decorated alpha"), func(v color.RGBA) bool { return v == rgba(marker) }) == 0 {
					t.Fatal("the focus took the cell's own background away")
				}
				if counts != initial || !selected.PeekHas("alpha") {
					t.Fatalf("the focus changed the choice or called back: %+v", counts)
				}
			}
			check(true)
			if err := tt.Focus("Outside"); err != nil {
				t.Fatal(err)
			}
			check(false)
			if err := tt.Focus("Plain alpha"); err != nil {
				t.Fatal(err)
			}
			check(true)
			disabled.Set(true)
			tt.Frame()
			tt.ClickAt(ui.Point{X: bounds(t, tt, "Plain bravo").X + 4, Y: bounds(t, tt, "Plain bravo").Y + 4})
			tt.Key(0, ui.KeyEnter)
			if counts != initial || !selected.PeekHas("alpha") || selected.PeekHas("bravo") {
				t.Fatalf("a disabled table took input: %+v", counts)
			}
			clean(t, tt)
		})
	}
}

// A root-anchored popup currently makes native table selection inactive.
// If that changes, update docs/compatibility.md, docs/forms-data.md,
// docs/migration.md and the Table catalog notes. KeepAccent is caller-owned.
func TestTableRootPopupSelectionLimitation(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, keepAccent := range []bool{false, true} {
			t.Run(fmt.Sprintf("dark=%v/keepAccent=%v", dark, keepAccent), func(t *testing.T) {
				tk := nui.Light()
				if dark {
					tk = nui.Dark()
				}
				tk.Motion.Disabled = true
				open := ui.NewSignal(false)
				selected := ui.NewSet[string]()
				active := ui.NewSignal("")
				otherSelected := ui.NewSet("separate")
				otherActive := ui.NewSignal("separate")
				var table *nui.TableElement[string, string]
				var counts, otherCounts tableCounts
				activated := ""
				tt := tester(t, func() {
					ui.Column().Style(s.Gap(12)).Children(func() {
						ui.TextInput(ui.NewSignal("")).Label("Outside")
						ui.Row().Style(s.Gap(16)).Children(func() {
							table = nui.Table(nui.Fixed(tk), []string{"alpha", "bravo"}, func(v string) string { return v }, []nui.TableColumn[string]{stringColumn("name", "Name")},
								nui.TableOptions{Selected: selected, Active: active, Height: 180,
									OnChange: func() { counts.change++ }, OnSortChange: func([]ui.SortOrder) { counts.sort++ },
									OnActivate: func(id string) { counts.activate++; activated = id }})
							table.Style(s.Width(340))
							if keepAccent {
								table.Table.Rows.KeepAccent()
							}
							nui.Table(nui.Fixed(tk), []string{"separate"}, func(v string) string { return v }, []nui.TableColumn[string]{stringColumn("other", "Other")},
								nui.TableOptions{Selected: otherSelected, Active: otherActive, Height: 180,
									OnChange: func() { otherCounts.change++ }, OnSortChange: func([]ui.SortOrder) { otherCounts.sort++ },
									OnActivate: func(string) { otherCounts.activate++ }}).Style(s.Width(340))
						})
						ui.PopoverBase(table.Table.Element, open, func(panel ui.Element) {
							panel.Style(s.Padding(8), s.Background(s.Palette.Surface))
							ui.Button("Owned action").AutoFocus()
						})
					})
				}, 760, 420)
				click(t, tt, "alpha")
				initial := counts
				open.Set(true)
				tt.Frame()
				if !tt.Focused("Owned action") {
					t.Fatal("the owned popup did not take focus")
				}
				check := func(emphasized bool) {
					t.Helper()
					want := tk.Muted
					if emphasized {
						want = tk.Native().AccentText
					}
					if countWhere(tt.Image(), bounds(t, tt, "alpha"), func(v color.RGBA) bool { return near(v, rgba(want), 8) }) == 0 {
						t.Fatalf("emphasized=%v: selected row text is not %v; if native popup focus behavior changed, update docs/compatibility.md, docs/forms-data.md, docs/migration.md and the Table catalog", emphasized, want)
					}
					if !selected.PeekHas("alpha") || active.Peek() != "alpha" || counts != initial {
						t.Fatal("focus changed the selection, cursor or callbacks")
					}
					if otherSelected.PeekLen() != 1 || !otherSelected.PeekHas("separate") || otherActive.Peek() != "separate" || otherCounts != (tableCounts{}) {
						t.Fatal("the popup changed another table's selection, cursor or callbacks")
					}
					if countWhere(tt.Image(), bounds(t, tt, "separate"), func(v color.RGBA) bool { return near(v, rgba(tk.Muted), 8) }) == 0 {
						t.Fatal("the unrelated table lost its readable inactive selection text")
					}
				}
				check(keepAccent)
				tt.Key(0, ui.KeyEscape)
				if open.Peek() || !table.Table.Rows.Focused() {
					t.Fatal("closing the popup did not restore the table's focus")
				}
				check(true)
				tt.Key(0, ui.KeyEnter)
				if activated != "alpha" || counts != (tableCounts{change: initial.change, sort: initial.sort, activate: 1}) {
					t.Fatalf("activation after popup close: %q, %+v", activated, counts)
				}
				initial = counts
				if err := tt.Focus("Outside"); err != nil {
					t.Fatal(err)
				}
				check(keepAccent)
				clean(t, tt)
			})
		}
	}
}

// Tab reaches a sortable header, where Enter sorts and Space reverses.
func TestTableSortableHeaderKeyboardActivation(t *testing.T) {
	sort := ui.NewSignal(ui.SortOrder{})
	counts := tableCounts{}
	tt := tester(t, func() {
		nui.Table(nui.App(nui.AppConfig{}), pageRows(20, true), pageRowID, pageColumns, nui.TableOptions{Label: "Rows", Height: 300, RowHeight: 24, Sort: sort,
			OnChange: func() { counts.change++ }, OnSortChange: func([]ui.SortOrder) { counts.sort++ }})
	}, 500, 400)
	for range 4 {
		if info, _ := tt.AccessByRole(ui.RoleColumnHeader, "Name"); info.Focused {
			break
		}
		tt.Key(0, ui.KeyTab)
	}
	if info, ok := tt.AccessByRole(ui.RoleColumnHeader, "Name"); !ok || !info.Focused {
		t.Fatalf("Tab did not reach the sortable header: %+v", info)
	}
	tt.Key(0, ui.KeyEnter)
	if sort.Peek() != (ui.SortOrder{Column: "name"}) || counts != (tableCounts{change: 1, sort: 1}) {
		t.Fatalf("Enter on the header: %+v, %+v", sort.Peek(), counts)
	}
	tt.Key(0, ui.KeySpace)
	if !sort.Peek().Descending || counts != (tableCounts{change: 2, sort: 2}) {
		t.Fatalf("Space on the header: %+v, %+v", sort.Peek(), counts)
	}
	clean(t, tt)
}

// The Label slot styles a cell's text and the Item slot the row holding
// it, the table's and a column's own.
func TestTableCellSlots(t *testing.T) {
	red := s.RGB(220, 0, 0)
	slots := ui.NewSignalFunc[nui.Slots](nil, nil)
	tt := tester(t, func() {
		nui.Table(nui.App(nui.AppConfig{Mode: nui.LightMode, DisableAnimations: true}), []string{"A short cell"}, func(v string) string { return v },
			[]nui.TableColumn[string]{{ID: "id", Title: "ID", Width: 60, Value: func(string) string { return "First" }}, {ID: "text", Title: "Text", Width: 190, Value: func(v string) string { return v }}}, func() nui.TableOptions {
				return nui.TableOptions{Label: "Rows", Slots: slots.Get()}
			}).Style(s.Width(280))
	}, 300, 400)
	before := cellTextBounds(t, tt, "A short cell")
	reds := func() int {
		return countWhere(tt.Image(), ui.Rect{W: 300, H: 400}, func(v color.RGBA) bool { return near(v, rgba(red), 40) })
	}
	if reds() != 0 {
		t.Fatal("red before any slot")
	}
	slots.Set(nui.Slots{nui.Label: s.Of(s.TextColor(red), s.FontWeight(700))})
	tt.Frame()
	if reds() == 0 {
		t.Fatal("the Label slot did not style the text")
	}
	slots.Set(nui.Slots{nui.Item: s.Padding(0, 0, 0, 20)})
	tt.Frame()
	if moved := cellTextBounds(t, tt, "A short cell"); moved.X < before.X+19 {
		t.Fatalf("the Item slot did not pad the cell: %v from %v", moved, before)
	}
	clean(t, tt)
}

func TestTableSeparatorFollowsBoundColor(t *testing.T) {
	for _, scale := range []float32{1, 1.5, 2} {
		t.Run(fmt.Sprint(scale), func(t *testing.T) {
			magenta, cyan := s.RGB(206, 41, 159), s.RGB(20, 191, 203)
			lineColor := ui.NewSignal(magenta)
			changes := 0
			tt := tester(t, func() {
				nui.Table(nui.App(nui.AppConfig{DisableAnimations: true}), []string{"alpha"}, func(v string) string { return v },
					[]nui.TableColumn[string]{stringColumn("name", "Name")}, nui.TableOptions{
						Height: 120, OnChange: func() { changes++ },
						Slots: nui.Slots{nui.SeparatorSlot: s.Background(lineColor)},
					}).Style(s.Width(300))
			}, 400, 200)
			tt.SetScale(scale)
			tt.Frame()
			contains := func(want s.Color) bool {
				img := tt.Image()
				return countWhere(img, ui.Rect{W: float32(img.Bounds().Dx()), H: float32(img.Bounds().Dy())}, func(v color.RGBA) bool {
					return v == rgba(want)
				}) > 0
			}
			if !contains(magenta) {
				t.Fatal("the separator did not show its bound color")
			}
			made := tt.Stats().Made
			lineColor.Set(cyan)
			tt.Frame()
			if !contains(cyan) || contains(magenta) || tt.Stats().Made != made || changes != 0 {
				t.Fatal("the separator color did not update in place silently")
			}
			lineColor.Set(s.Transparent)
			tt.Frame()
			if contains(cyan) {
				t.Fatal("a transparent separator retained its previous color")
			}
			clean(t, tt)
		})
	}
}

// The app's same-key value edits sort again, silently, keeping the
// choice; no sort is the latest input order.
func TestTableItemValuesSortAgainAndRestoreInputOrder(t *testing.T) {
	type row struct {
		id    string
		value int
	}
	items := ui.NewSignalFunc([]row{{"a", 2}, {"b", 1}, {"c", 3}}, slices.Equal)
	sort := ui.NewSignal(ui.SortOrder{Column: "value"})
	selected := ui.NewSet("a")
	changes := 0
	tt := tester(t, func() {
		nui.Table(nui.App(nui.AppConfig{}), items, func(r row) string { return r.id }, []nui.TableColumn[row]{{
			ID: "value", Title: "Value", Value: func(r row) string { return "Row " + r.id }, Compare: func(a, b row) int { return cmp.Compare(a.value, b.value) },
		}}, nui.TableOptions{Label: "Rows", Sort: sort, Selected: selected, OnChange: func() { changes++ }}).Style(s.Width(300))
	}, 400, 300)
	if got := rowNames(tt, "Row "); got[0] != "Row b" {
		t.Fatalf("the first sort: %q", got)
	}
	for _, v := range []int{0, 4, 0} {
		next := slices.Clone(items.Peek())
		next[0].value = v
		items.Set(next)
		tt.Frame()
		got := rowNames(tt, "Row ")
		if v == 0 && got[0] != "Row a" || v == 4 && got[2] != "Row a" {
			t.Fatalf("value %d: rows %q", v, got)
		}
		if !selected.PeekHas("a") || changes != 0 {
			t.Fatal("the app's edit lost the choice or called OnChange")
		}
	}
	sort.Set(ui.SortOrder{})
	tt.Frame()
	if got := rowNames(tt, "Row "); !slices.Equal(got, []string{"Row a", "Row b", "Row c"}) {
		t.Fatalf("no sort: %q", got)
	}
	clean(t, tt)
}

// Integer keys, zero and those past 2^63 among them, reach the callbacks
// whole, and the cursor follows its record as the app reorders and edits
// the items.
func TestTableNumericKeysCallbacksAndFocus(t *testing.T) {
	type row struct {
		id   uint64
		name string
	}
	const high = uint64(1)<<63 + 17
	items := ui.NewSignalFunc([]row{{0, "Zero"}, {high, "High"}, {^uint64(0), "Last"}}, slices.Equal)
	selected := ui.NewSet[uint64]()
	var activated, chosen []uint64
	changes := 0
	tt := tester(t, func() {
		nui.Table(nui.App(nui.AppConfig{}), items, func(r row) uint64 { return r.id }, []nui.TableColumn[row]{{
			ID: "name", Title: "Name", Value: func(r row) string { return r.name }, Compare: func(a, b row) int { return cmp.Compare(a.name, b.name) },
		}}, nui.KeyedTableOptions[uint64]{Label: "Typed rows", Selected: selected,
			OnActivate: func(id uint64) { activated = append(activated, id) },
			OnChange:   func() { chosen = slices.Sorted(slices.Values(selected.PeekKeys())); changes++ },
		}).Style(s.Width(300))
	}, 400, 360)
	click(t, tt, "Zero")
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(activated, []uint64{0}) || !slices.Equal(chosen, []uint64{0}) {
		t.Fatalf("key zero: activated %v, chosen %v", activated, chosen)
	}
	before := changes
	next := slices.Clone(items.Peek())
	slices.Reverse(next)
	next[2].name = "Updated zero"
	items.Set(next)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if activated[len(activated)-1] != 0 || changes != before || !tt.HasText("Updated zero") {
		t.Fatal("the app's reorder and edit moved the cursor, called OnChange, or showed the old name")
	}
	click(t, tt, "High")
	tt.Key(0, ui.KeyEnter)
	if activated[len(activated)-1] != high || !selected.PeekHas(high) {
		t.Fatal("a key past 2^63 was formatted or cut")
	}
	before2 := len(activated)
	items.Set(nil)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if len(activated) != before2 {
		t.Fatal("an empty table activated a record that left")
	}
	clean(t, tt)
}

// Zero RowHeight fits the tallest cell both initially and after a fixed
// height, without remaking the rows.
func TestTableDefaultRowHeightFitsCustomCells(t *testing.T) {
	height := ui.NewSignal(float32(0))
	tt := tester(t, func() {
		nui.Table(nui.App(nui.AppConfig{}), []string{"Tall", "Short"}, func(v string) string { return v }, []nui.TableColumn[string]{
			{ID: "name", Title: "Name", Value: func(v string) string { return v }, Cell: func(v string) {
				if v == "Tall" {
					ui.Box().Style(s.Height(80)).Children(func() { ui.Text(v) })
				} else {
					ui.Text(v)
				}
			}},
		}, func() nui.TableOptions { return nui.TableOptions{Label: "Custom heights", RowHeight: height.Get()} })
	}, 400, 350)
	check := func(fixed bool) {
		t.Helper()
		tall, tallOK := tt.AccessByRole(ui.RoleRow, "Tall")
		short, shortOK := tt.AccessByRole(ui.RoleRow, "Short")
		if !tallOK || !shortOK {
			t.Fatal("custom rows are missing")
		}
		if fixed {
			if tall.Bounds.H != 24 || short.Bounds.H != 24 {
				t.Fatalf("fixed heights: tall %v, short %v", tall.Bounds, short.Bounds)
			}
		} else if tall.Bounds.H < 80 || short.Bounds.H != 32 {
			t.Fatalf("automatic heights must fit the tallest cell with a 32 DIP minimum: tall %v, short %v", tall.Bounds, short.Bounds)
		}
	}
	check(false)
	made := tt.Stats().Made
	height.Set(24)
	tt.Frame()
	check(true)
	height.Set(0)
	tt.Frame()
	check(false)
	if tt.Stats().Made != made {
		t.Fatal("changing row height remade cells")
	}
	clean(t, tt)
}

// A column's Cell makes its cells' content, following the sort.
func TestTableCellMakesCustomContent(t *testing.T) {
	type row struct {
		id    string
		value int
	}
	sort := ui.NewSignal(ui.SortOrder{Column: "value"})
	tt := tester(t, func() {
		nui.Table(nui.App(nui.AppConfig{}), []row{{"a", 2}, {"b", 1}}, func(r row) string { return r.id }, []nui.TableColumn[row]{{
			ID: "value", Title: "Value", Compare: func(a, b row) int { return cmp.Compare(a.value, b.value) },
			Value: func(r row) string { return "not shown" },
			Cell:  func(r row) { ui.Text(fmt.Sprintf("%s:%d", r.id, r.value)) },
		}}, nui.TableOptions{Label: "Custom cells", Sort: sort}).Style(s.Width(300))
	}, 400, 300)
	texts := func() []string {
		var out []string
		for _, text := range tt.Texts() {
			if strings.Contains(text, ":") {
				out = append(out, text)
			}
		}
		return out
	}
	// Value still names the rows: "not shown" is in Texts once a row.
	shown := 0
	for _, text := range tt.Texts() {
		if text == "not shown" {
			shown++
		}
	}
	if got := texts(); !slices.Equal(got, []string{"b:1", "a:2"}) || shown != 2 {
		t.Fatalf("custom cells sorted: %q", got)
	}
	accessByRole(t, tt, ui.RoleRow, "not shown")
	accessByRole(t, tt, ui.RoleCell, "b:1")
	accessByRole(t, tt, ui.RoleCell, "a:2")
	sort.Set(ui.SortOrder{})
	tt.Frame()
	if got := texts(); !slices.Equal(got, []string{"a:2", "b:1"}) {
		t.Fatalf("custom cells in the input order: %q", got)
	}
	clean(t, tt)
}

// The app's edits of a large selection call no callback and copy nothing
// a frame; the user's next choice does.
func TestTableAppSelectionEditsAreSilentWithoutCopying(t *testing.T) {
	const n = 20000
	rows := make([]string, n)
	for i := range rows {
		rows[i] = fmt.Sprintf("Row %05d", i)
	}
	selected := ui.NewSet[string]()
	var reported []int
	tt := tester(t, func() {
		nui.Table(nui.App(nui.AppConfig{}), rows, func(v string) string { return v }, []nui.TableColumn[string]{{ID: "name", Title: "Name", Width: 300, Value: func(v string) string { return v }}},
			nui.TableOptions{Label: "Rows", Selected: selected, OnChange: func() { reported = append(reported, selected.PeekLen()) }}).Style(s.Width(400))
	}, 500, 400)
	selected.Replace(rows[n/2:]...)
	tt.Frame()
	if a := testing.AllocsPerRun(5, tt.Frame); a > 64 {
		t.Fatalf("a steady frame with %d rows chosen allocated %.0f times", selected.PeekLen(), a)
	}
	selected.Replace(rows[:n/2]...)
	tt.Frame()
	if len(reported) != 0 {
		t.Fatalf("the app's edits were told as the user's: %v", reported)
	}
	click(t, tt, "Row 00003")
	if !slices.Equal(reported, []int{1}) || !selected.PeekHas("Row 00003") {
		t.Fatalf("the user's choice after the app's edits: %v", reported)
	}
	clean(t, tt)
}

// The loading bar plays Progress's presets over the same share of its
// track.
func TestTableLoadingSharesProgressPresets(t *testing.T) {
	cols := []nui.TableColumn[string]{{ID: "name", Title: "Name", Width: 300, Value: func(v string) string { return v }}}
	primary := nui.Light().Primary
	for _, preset := range []nui.LoadingAnimation{nui.LoadingCarousel, nui.LoadingCarouselInverse, nui.LoadingSwing, nui.LoadingElastic} {
		t.Run(fmt.Sprint(preset), func(t *testing.T) {
			tt := levelFull.tester(t, func(th nui.Theme) {
				ui.Column().Style(s.Width(300)).Children(func() {
					nui.Table(th, []string{"One"}, func(v string) string { return v }, cols, nui.TableOptions{Label: "Rows", Loading: true, LoadingAnimation: preset, Height: 120})
				})
				ui.Column().Style(s.Width(300)).Children(func() {
					nui.Progress(th, 0, nui.ProgressOptions{Label: "Progress bar", Indeterminate: true, Animation: preset})
				})
			}, 400, 400)
			for range 5 {
				tt.Advance(170 * time.Millisecond)
				tb, pb := bounds(t, tt, "Loading…"), bounds(t, tt, "Progress bar")
				_, _, tn := inkSpan(tt.Image(), tb, primary, false)
				_, _, pn := inkSpan(tt.Image(), pb, primary, false)
				if tf, pf := float64(tn)/float64(tb.W), float64(pn)/float64(pb.W); math.Abs(tf-pf) > .02 {
					t.Fatalf("preset %d covers %.3f of the table's track and %.3f of the progress track", preset, tf, pf)
				}
			}
		})
	}
	if nui.TableLoadingElastic != nui.LoadingElastic || nui.TableLoadingCarouselInverse != nui.LoadingCarouselInverse {
		t.Fatal("the Table presets are not the shared ones")
	}
}

// The Progress half is TestLoadingAnimationValidation in feedback_test.go.
func TestTableLoadingAnimationValidation(t *testing.T) {
	defer func() {
		if got := fmt.Sprint(recover()); got != "nui: invalid table loading animation" {
			t.Fatalf("panic %q", got)
		}
	}()
	ui.NewTester(func() {
		nui.Table(nui.App(nui.AppConfig{}), []string(nil), func(v string) string { return v }, nil, nui.TableOptions{Label: "Rows", LoadingAnimation: nui.TableLoadingElastic + 1})
	}, 300, 200)
}

// At Reduced the loading bar covers the header's foot and pulses.
func TestTableLoadingPulsesAtReduced(t *testing.T) {
	cols := []nui.TableColumn[string]{{ID: "name", Title: "Name", Width: 300, Value: func(v string) string { return v }}}
	tt := level{name: "reduced-desktop", desktop: true}.tester(t, func(th nui.Theme) {
		ui.Column().Style(s.Width(300)).Children(func() {
			nui.Table(th, []string{"One"}, func(v string) string { return v }, cols, nui.TableOptions{Label: "Rows", Loading: true, Height: 120})
		})
	}, 400, 300)
	r := bounds(t, tt, "Loading…")
	at := func() color.RGBA { return tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/2)) }
	first, changed := at(), false
	for range 10 {
		tt.Advance(100 * time.Millisecond)
		im := tt.Image()
		for _, x := range []float32{r.X + 1, r.X + r.W/2, r.X + r.W - 2} {
			if p := im.RGBAAt(int(x), int(r.Y+r.H/2)); p == im.RGBAAt(int(x), int(r.Y+r.H/2)+3) {
				t.Fatalf("the loading bar did not cover the header at x=%v: %v", x, p)
			}
		}
		changed = changed || at() != first
	}
	if !changed {
		t.Fatal("the loading bar did not pulse at Reduced")
	}
	clean(t, tt)
}

// The native styled separator remains visible at one DIP across scale and zoom.
func TestDIPTableHeader(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, font := range []float32{14, 21} {
			tk := nui.Light()
			if dark {
				tk = nui.Dark()
			}
			tk.FontSize, tk.Density = font, .8
			tt := tester(t, func() {
				nui.Table(nui.Fixed(tk), []string{"row"}, func(v string) string { return v }, []nui.TableColumn[string]{{ID: "value", Title: "Value", Value: func(v string) string { return v }}},
					nui.TableOptions{Label: "Records"}).Style(s.Position(s.Absolute), s.Left(10.3), s.Top(10.3), s.Width(330), s.Height(150))
			}, 400, 230)
			dipScales(t, tt, func(t *testing.T, scale, zoom float32) {
				h := columnHeader(t, tt, "Value")
				line := ui.Rect{X: h.X, Y: h.Y + h.H - 1, W: h.W, H: 2}
				lo, hi := int(math.Floor(float64(scale*zoom))), int(math.Ceil(float64(scale*zoom)))
				if got := strokePixels(tt.Image(), line, scale, false, rgba(tk.BorderAccented)); got < lo || got > hi {
					t.Fatalf("dark=%v font=%g scale=%g zoom=%g: the header's one-DIP line is %d pixels, want %d–%d", dark, font, scale, zoom, got, lo, hi)
				}
			})
			clean(t, tt)
		}
	}
}

// A settled frame makes nothing, whatever the rows, columns and choice.
func BenchmarkTableFrames(b *testing.B) {
	for _, columns := range []int{5, 50, 200} {
		for _, chosen := range []bool{false, true} {
			b.Run(fmt.Sprintf("N=100000/Columns=%d/Selected=%v", columns, chosen), func(b *testing.B) {
				rows := make([]int, 100000)
				for i := range rows {
					rows[i] = i
				}
				selected := ui.NewSet[int]()
				if chosen {
					selected.Replace(rows...)
				}
				cols := make([]nui.TableColumn[int], columns)
				for i := range cols {
					cols[i] = nui.TableColumn[int]{ID: fmt.Sprint(i), Title: "Column", Width: 120, Value: func(v int) string { return fmt.Sprint(v) }}
				}
				tableFrames(b, rows, cols, nui.KeyedTableOptions[int]{Height: 320, Selected: selected, OnChange: func() {}})
			})
		}
	}
}

// Default row virtualization still mounts every column of each visible row.
func BenchmarkTableVisibleCells(b *testing.B) {
	for _, columns := range []int{5, 50, 200} {
		b.Run(fmt.Sprintf("Columns=%d", columns), func(b *testing.B) {
			rows := make([]int, 100000)
			for i := range rows {
				rows[i] = i
			}
			built := 0
			cols := make([]nui.TableColumn[int], columns)
			for i := range cols {
				cols[i] = nui.TableColumn[int]{ID: fmt.Sprint(i), Title: "Column", Width: 120, Cell: func(v int) {
					built++
					ui.Text(fmt.Sprint(v))
				}}
			}
			tableFrames(b, rows, cols, nui.KeyedTableOptions[int]{Height: 320})
			b.ReportMetric(float64(built), "mounted-cells")
		})
	}
}

// Cells of text, styled by slots, or made by Cell.
func BenchmarkTableCells(b *testing.B) {
	for _, columns := range []int{5, 50} {
		for _, cells := range []string{"Value", "Label", "Item", "Cell", "Badge"} {
			b.Run(fmt.Sprintf("N=100000/Columns=%d/Cells=%s", columns, cells), func(b *testing.B) {
				rows := make([]int, 100000)
				for i := range rows {
					rows[i] = i
				}
				th := nui.Light()
				cols := make([]nui.TableColumn[int], columns)
				for i := range cols {
					cols[i] = nui.TableColumn[int]{ID: fmt.Sprint(i), Title: "Column", Width: 120, Value: func(v int) string { return fmt.Sprint(v) }}
					switch cells {
					case "Cell":
						cols[i].Cell = func(v int) { ui.Text(fmt.Sprint(v)) }
					case "Badge":
						cols[i].Cell = func(v int) {
							nui.Badge(nui.Fixed(th), fmt.Sprint(v), nui.BadgeOptions{Color: nui.Success, Variant: nui.Soft})
						}
					}
				}
				o := nui.KeyedTableOptions[int]{Height: 320}
				switch cells {
				case "Label":
					o.Slots = nui.Slots{nui.Label: s.TextColor(s.RGB(220, 0, 0))}
				case "Item":
					o.Slots = nui.Slots{nui.Item: s.Padding(0, 2)}
				}
				tableFrames(b, rows, cols, o)
			})
		}
	}
}

// The app gives the same rows again, in a new slice: no row is made anew
// and the cursor stays on its record.
func BenchmarkTableSameItems(b *testing.B) {
	for _, n := range []int{100, 10000, 100000} {
		b.Run(fmt.Sprintf("N=%d", n), func(b *testing.B) {
			rows := make([]int, n)
			for i := range rows {
				rows[i] = i
			}
			items := ui.NewSignalFunc(rows, nil)
			active := ui.NewSignal(-1)
			tt := ui.NewTester(func() {
				nui.Table(nui.App(nui.AppConfig{DisableAnimations: true}), items, func(v int) int { return v },
					[]nui.TableColumn[int]{{ID: "value", Title: "Value", Value: func(v int) string { return fmt.Sprint(v) }}},
					nui.KeyedTableOptions[int]{Active: active, OnActivate: func(int) {}}).Style(s.Width(300))
			}, 400, 350)
			defer tt.Close()
			if err := tt.Focus("0"); err != nil {
				b.Fatal(err)
			}
			tt.Key(0, ui.KeyEnd)
			if active.Peek() != n-1 {
				b.Fatalf("the cursor is on %d, not the last record", active.Peek())
			}
			made := tt.Stats().Made
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				items.Set(slices.Clone(rows))
				tt.Frame()
			}
			b.StopTimer()
			if tt.Stats().Made != made || active.Peek() != n-1 {
				b.Fatalf("the same rows made elements or moved the cursor to %d", active.Peek())
			}
		})
	}
}

// tableFrames times settled frames of a Table of rows.
func tableFrames(b *testing.B, rows []int, cols []nui.TableColumn[int], o nui.KeyedTableOptions[int]) {
	b.Helper()
	o.Label = "Rows"
	tt := ui.NewTester(func() {
		nui.Table(nui.App(nui.AppConfig{DisableAnimations: true}), rows, func(v int) int { return v }, cols, o).Style(s.Width(640))
	}, 700, 400)
	defer tt.Close()
	tt.MoveTo(ui.Point{X: 690, Y: 390})
	tt.Frame()
	made := tt.Stats().Made
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		tt.Frame()
	}
	if tt.Stats().Made != made {
		b.Fatal("a settled frame made elements")
	}
}
