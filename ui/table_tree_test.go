//go:build nui_legacy

package nui_test

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func TestTreeLazyCompletionAfterCollapseBeforeFrame(t *testing.T) {
	var state nui.TreeState
	state.SetNodes([]nui.TreeNode{{ID: "root", Label: "Root", Lazy: true}})
	state.Outline.Open.Add("root")
	var ticket nui.TreeTicket
	tt := ui.NewTester(func(c *ui.Context) {
		nui.Tree(c, nui.App(c, nui.AppConfig{}), &state, nui.TreeOptions{OnLoad: func(_ string, next nui.TreeTicket) { ticket = next }})
	}, 400, 350)
	state.Outline.Open.Remove("root")
	if state.CompleteLoad(ticket, []nui.TreeNode{{ID: "stale", Label: "Stale"}}, nil) {
		t.Fatal("collapsed request accepted before the next build")
	}
	tt.Frame()
	state.Outline.Open.Add("root")
	tt.Frame()
	if !state.CompleteLoad(ticket, []nui.TreeNode{{ID: "fresh", Label: "Fresh"}}, nil) {
		t.Fatal("new expansion request was not tracked")
	}
	tt.Frame()
	if !tt.HasText("Fresh") || tt.HasText("Stale") {
		t.Fatal("lazy load visibility")
	}
}

func TestTableVirtualizationAndTreeLazy(t *testing.T) {
	for _, count := range []int{100, 10000, 100000} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			var state nui.TableState[string]
			rows := make([]string, count)
			for i := range rows {
				rows[i] = fmt.Sprintf("Row %06d", i)
			}
			state.SetRows(rows, func(v string) string { return v })
			cols := []nui.TableColumn[string]{{ID: "name", Title: "Name", Width: 300, Value: func(v string) string { return v }, Compare: strings.Compare}}
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.App(c, nui.AppConfig{})
				nui.Table(c, th, &state, cols, nui.TableOptions{Label: "Records", Height: 320}).Width(400)
			}, 500, 400)
			if state.CellBuilds > 32 {
				t.Fatalf("built %d for %d rows", state.CellBuilds, count)
			}
			t.Logf("rows=%d cells=%d", count, state.CellBuilds)
			click(t, tt, "Row 000000")
			click(t, tt, "Name")
			click(t, tt, "Name")
			if !state.Sort.Descending || state.Row(0) != rows[count-1] || !state.Selection.Has(rows[0]) {
				t.Fatal("sort/identity")
			}
			state.SetRows(rows[1:], func(v string) string { return v })
			tt.Frame()
			if state.Selection.Has(rows[0]) {
				t.Fatal("removed selection")
			}
		})
	}
	var tree nui.TreeState
	tree.SetNodes([]nui.TreeNode{{ID: "root", Label: "Root", Lazy: true}})
	requests := 0
	var ticket nui.TreeTicket
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Tree(c, th, &tree, nui.TreeOptions{Label: "Files", OnLoad: func(id string, v nui.TreeTicket) { requests++; ticket = v }})
	}, 420, 300)
	click(t, tt, "Root")
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if requests != 1 {
		t.Fatalf("lazy requests %d", requests)
	}
	old := ticket
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	if tree.CompleteLoad(old, nil, nil) {
		t.Fatal("collapsed request accepted")
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if !tree.CompleteLoad(ticket, nil, errors.New("offline")) {
		t.Fatal("load failure")
	}
	tt.Frame()
	click(t, tt, "Retry Root")
	tt.Frame()
	if requests != 3 {
		t.Fatalf("retry %d", requests)
	}
	if !tree.CompleteLoad(ticket, []nui.TreeNode{{ID: "child", Label: "Child"}}, nil) {
		t.Fatal("loaded data")
	}
	tt.Frame()
	if !tt.HasText("Child") {
		t.Fatal("lazy child missing")
	}
}

func TestTableInsertionResizeAndScrollIdentity(t *testing.T) {
	var state nui.TableState[string]
	rows := make([]string, 200)
	for i := range rows {
		rows[i] = fmt.Sprintf("Record %03d", i)
	}
	state.SetRows(rows, func(s string) string { return s })
	cols := []nui.TableColumn[string]{{ID: "name", Title: "Name", Width: 250, MinWidth: 150, MaxWidth: 400, Value: func(s string) string { return s }, Compare: strings.Compare}, {ID: "id", Title: "ID", Width: 150, Value: func(s string) string { return s }}}
	manual, loading := false, false
	sortChanges, selectionChanges := 0, 0
	activated := ""
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Table(c, th, &state, cols, nui.TableOptions{Label: "Table", Caption: "Records caption", Height: 300, ManualSorting: manual, Loading: loading, BuildLoading: func(c *ui.Context, _ nui.Theme) { ui.Text(c, "Fetching rows") }, OnSortChange: func([]ui.SortOrder) { sortChanges++ }, OnChange: func() { selectionChanges++ }, OnActivate: func(id string) { activated = id }}).Width(420)
	}, 500, 400)
	click(t, tt, "Record 000")
	tt.Key(0, ui.KeyEnter)
	if selectionChanges != 1 || activated != "Record 000" {
		t.Fatalf("table events: selection=%d activate=%q", selectionChanges, activated)
	}
	state.SetRows(append([]string{"Inserted"}, rows...), func(s string) string { return s })
	tt.Frame()
	if !state.Selection.Has("Record 000") {
		t.Fatal("insertion lost selection")
	}
	r := bounds(t, tt, "Name")
	table := bounds(t, tt, "Table")
	x, y := table.X+247, r.Y+r.H/2
	tt.Press(x, y)
	tt.Move(x+30, y)
	tt.Release(x+30, y)
	if state.List.Columns.Widths["name"] <= 250 {
		t.Fatalf("column resize: header=%+v table=%+v widths=%+v", r, table, state.List.Columns.Widths)
	}
	tt.Scroll(300, 200, 0, 3000)
	tt.Frame()
	if !state.Selection.Has("Record 000") {
		t.Fatal("scroll changed business selection")
	}
	if selectionChanges != 2 || sortChanges != 0 {
		t.Fatal("the resize did not emit exactly one combined event, or external rows/scrolling emitted one")
	}
	state.SetRows([]string{"c", "b", "a"}, func(s string) string { return s })
	cols[0].Compare = func(a, b string) int {
		if a < b {
			return math.MinInt
		}
		if a > b {
			return 1
		}
		return 0
	}
	state.Sort = ui.SortOrder{Column: "name", Descending: true}
	tt.Frame()
	if state.Row(0) != "c" {
		t.Fatal("descending comparator overflow")
	}
	state.SetRows([]string{"b", "a", "c"}, func(s string) string { return s })
	state.Sort = ui.SortOrder{Column: "name"}
	tt.Frame()
	state.Sort = ui.SortOrder{}
	tt.Frame()
	if state.Row(0) != "b" || state.Row(1) != "a" {
		t.Fatal("clearing sort lost input order")
	}
	state.SetRows([]string{"b2", "a2", "b1", "a1"}, func(s string) string { return s })
	reverse := false
	cols[0].Compare = func(a, b string) int {
		if reverse {
			return strings.Compare(b[:1], a[:1])
		}
		return strings.Compare(a[:1], b[:1])
	}
	cols[1].Compare = strings.Compare
	orders := []ui.SortOrder{{Column: "name"}, {Column: "id"}}
	state.List.SortBy = &orders
	tt.Frame()
	if state.Row(0) != "a1" || state.Row(1) != "a2" || state.Row(2) != "b1" {
		t.Fatal("secondary sort ignored")
	}
	orders = orders[:1]
	tt.Frame()
	if state.Row(0) != "a2" || state.Row(1) != "a1" {
		t.Fatal("equal keys retained a previous sort instead of input order")
	}
	reverse = true
	state.InvalidateSort()
	tt.Frame()
	if state.Row(0) != "b2" {
		t.Fatal("explicit comparator invalidation ignored")
	}
	orders = []ui.SortOrder{{Column: "id"}}
	tt.Frame()
	cols = cols[:1]
	tt.Frame()
	if len(orders) != 0 || state.Sort.Column != "" || state.Row(0) != "b2" {
		t.Fatal("removed sort column remained active")
	}
	if sortChanges != 0 || selectionChanges != 2 {
		t.Fatal("controlled sort changes emitted notifications")
	}
	manual = true
	state.List.SortBy = nil
	state.Sort = ui.SortOrder{Column: "name", Descending: true}
	cols[0].Compare, cols[0].Sortable = nil, nui.Set(true)
	state.SetRows([]string{"b", "a", "c"}, func(s string) string { return s })
	tt.Frame()
	click(t, tt, "Name")
	if state.Sort.Descending || state.Row(0) != "b" || sortChanges != 1 {
		t.Fatalf("manual sort: sort=%+v first=%s events=%d", state.Sort, state.Row(0), sortChanges)
	}
	cols[0].Sortable = nui.Set(false)
	tt.Frame()
	click(t, tt, "Name")
	if state.Sort.Column != "" || sortChanges != 1 {
		t.Fatal("disabled column still sorted")
	}
	state.SetRows(nil, func(s string) string { return s })
	tt.Frame()
	header, empty := bounds(t, tt, "Name"), bounds(t, tt, "No data")
	if empty.Y < header.Y+header.H {
		t.Fatal("empty content precedes the header")
	}
	loading = true
	tt.Frame()
	if !tt.HasText("Fetching rows") || tt.HasText("No data") {
		t.Fatal("loading slot did not replace empty content")
	}
}

func TestTreeVisibleRowWork(t *testing.T) {
	for _, count := range []int{100, 10000, 100000} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			nodes := make([]nui.TreeNode, count)
			for i := range nodes {
				nodes[i] = nui.TreeNode{ID: fmt.Sprint(i), Label: fmt.Sprintf("File %06d", i)}
			}
			var state nui.TreeState
			state.SetNodes(nodes)
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.App(c, nui.AppConfig{})
				nui.Tree(c, th, &state, nui.TreeOptions{Label: "Files", Height: 300})
			}, 400, 400)
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyEnd)
			tt.Key(0, ui.KeySpace)
			tt.Frame()
			if state.RowBuilds > 24 {
				t.Fatalf("built %d rows", state.RowBuilds)
			}
			if !state.Selection.Has(fmt.Sprint(count - 1)) {
				t.Fatal("tree end navigation")
			}
			t.Logf("nodes=%d rows=%d", count, state.RowBuilds)
		})
	}
}

type tableFile struct {
	ID, Name, Modified string
	Size               int
}

var tableFiles = []tableFile{{"a", "Alpha", "Mon", 3}, {"b", "Beta", "Tue", 2}, {"c", "Gamma", "Wed", 1}}

type tableCounts struct{ change, sort, activate int }

type tableHarness struct {
	*ui.Tester
	t         *testing.T
	state     *nui.TableState[tableFile]
	counts    tableCounts
	activated []string
}

func newTableHarness(t *testing.T) *tableHarness {
	h := &tableHarness{t: t, state: &nui.TableState[tableFile]{}}
	h.state.SetRows(tableFiles, func(f tableFile) string { return f.ID })
	columns := []nui.TableColumn[tableFile]{
		{ID: "name", Title: "Name", Width: 160, MinWidth: 40, Value: func(f tableFile) string { return f.Name }},
		{ID: "size", Title: "Size", Width: 100, Value: func(f tableFile) string { return strings.Repeat("■", f.Size) }, Compare: func(a, b tableFile) int { return cmp.Compare(a.Size, b.Size) }},
		{ID: "modified", Title: "Modified", Width: 120, Value: func(f tableFile) string { return f.Modified }},
		{ID: "lock", Title: "Lock", Width: 70, Fixed: true, Value: func(tableFile) string { return "no" }},
	}
	h.Tester = ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Table(c.Key("files"), th, h.state, columns, nui.TableOptions{
			Label:        "Files",
			OnChange:     func() { h.counts.change++ },
			OnSortChange: func([]ui.SortOrder) { h.counts.sort++ },
			OnActivate:   func(id string) { h.counts.activate++; h.activated = append(h.activated, id) },
		})
	}, 700, 360)
	return h
}

// header is the box of a column's header, as assistive technology sees it.
func (h *tableHarness) header(title string) ui.Rect {
	h.t.Helper()
	for _, info := range h.AccessAll() {
		if info.Role == ui.RoleColumnHeader && strings.HasPrefix(info.Name, title) {
			return info.Bounds
		}
	}
	h.t.Fatalf("no %q header among %v", title, accessSummary(h.AccessAll()))
	return ui.Rect{}
}

func (h *tableHarness) expect(step string, want tableCounts) {
	h.t.Helper()
	if h.counts != want {
		h.t.Fatalf("%s: callbacks %+v, want %+v (columns %+v)", step, h.counts, want, h.state.List.Columns)
	}
}

// drag presses at x, moves through the offsets and lets go at the last.
func (h *tableHarness) drag(x, y float32, offsets ...float32) {
	h.Press(x, y)
	for _, d := range offsets {
		h.Move(x+d, y)
	}
	h.Release(x+offsets[len(offsets)-1], y)
}

func (h *tableHarness) order() []string {
	order := h.state.List.Columns.Order
	if len(order) == 0 {
		return []string{"name", "size", "modified", "lock"}
	}
	return order
}

func TestTableColumnGesturesReportOneChangeEach(t *testing.T) {
	h := newTableHarness(t)
	h.Frame()
	h.expect("first builds", tableCounts{})

	name := h.header("Name")
	y := name.Y + name.H/2
	edge := name.X + name.W - 2
	h.Press(edge, y)
	h.Move(edge+30, y)
	h.Move(edge+60, y)
	h.expect("resizing, held", tableCounts{})
	h.Release(edge+60, y)
	h.expect("resized", tableCounts{change: 1})
	if w := h.state.List.Columns.Widths["name"]; w != 220 {
		t.Fatalf("Name is %v wide, want 220", w)
	}

	// Modified dragged before Name.
	modified := h.header("Modified")
	start := modified.X + 20
	distance := start - (h.header("Name").X + 5)
	h.drag(start, y, -5, -distance/3, -2*distance/3, -distance)
	h.expect("moved", tableCounts{change: 2})
	if got := h.order(); !slices.Equal(got[:3], []string{"modified", "name", "size"}) {
		t.Fatalf("the order is %q", got)
	}

	// A header let go where it started changes nothing, and a click still sorts.
	size := h.header("Size")
	h.drag(size.X+20, y, -5, -10, 0)
	h.expect("dragged in place", tableCounts{change: 2})
	h.ClickAt(size.X+20, y)
	h.expect("sorted by a click", tableCounts{change: 3, sort: 1})
	for range 3 {
		h.Frame()
	}
	h.expect("rebuilds after sorting", tableCounts{change: 3, sort: 1})

	// A double click on Name's edge fits it to its cells.
	name = h.header("Name")
	edge = name.X + name.W - 2
	h.ClickAt(edge, y)
	h.ClickAt(edge, y)
	h.expect("fitted", tableCounts{change: 4, sort: 1})
	if w := h.state.List.Columns.Widths["name"]; w >= 220 || w <= 0 {
		t.Fatalf("fitting left Name %v wide", w)
	}

	// The fixed column neither resizes nor moves.
	lock := h.header("Lock")
	h.drag(lock.X+lock.W-1, y, 20, 40)
	h.drag(lock.X+20, y, -5, -60, -200)
	h.Frame()
	if got := h.header("Lock"); got.W != lock.W || h.order()[3] != "lock" {
		t.Fatalf("the fixed column changed: %v, order %q", got, h.order())
	}
	h.expect("fixed column", tableCounts{change: 4, sort: 1})
}

func TestTableActiveRowFollowsItsRecord(t *testing.T) {
	h := newTableHarness(t)
	click(t, h.Tester, "Beta")
	h.expect("choosing Beta", tableCounts{change: 1})
	size := h.header("Size")
	h.ClickAt(size.X+20, size.Y+size.H/2)
	if got := []string{h.state.RowID(0), h.state.RowID(1), h.state.RowID(2)}; !slices.Equal(got, []string{"c", "b", "a"}) {
		t.Fatalf("sorted order %q", got)
	}
	h.Key(0, ui.KeyEnter)
	if h.counts.activate != 1 || !slices.Equal(h.activated, []string{"b"}) {
		t.Fatalf("Enter after sorting activated %q", h.activated)
	}

	// A record that moves: Alpha goes from last to first.
	click(t, h.Tester, "Alpha")
	h.ClickAt(size.X+20, size.Y+size.H/2)
	if h.state.RowID(0) != "a" {
		t.Fatalf("descending order starts with %q", h.state.RowID(0))
	}
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(h.activated, []string{"b", "a"}) {
		t.Fatalf("Enter after re-sorting activated %q", h.activated)
	}

	// The chosen record leaves: nothing is active.
	click(t, h.Tester, "Beta")
	h.state.SetRows([]tableFile{tableFiles[0], tableFiles[2]}, func(f tableFile) string { return f.ID })
	h.Frame()
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(h.activated, []string{"b", "a"}) {
		t.Fatalf("Enter with the chosen record removed activated %q", h.activated)
	}

	// A double click activates once.
	alpha, ok := h.Find("Alpha")
	if !ok {
		t.Fatal("no Alpha row")
	}
	h.ClickAt(alpha.X+alpha.W/2, alpha.Y+alpha.H/2)
	h.ClickAt(alpha.X+alpha.W/2, alpha.Y+alpha.H/2)
	if !slices.Equal(h.activated, []string{"b", "a", "a"}) {
		t.Fatalf("double click activated %q", h.activated)
	}
}

func TestTableActiveRowSurvivesBatchedSnapshots(t *testing.T) {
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
			key := func(f tableFile) string { return f.ID }
			// No build separates these snapshots: the chosen record moves
			// before a later update removes a record from its old position.
			h.state.SetRows([]tableFile{tableFiles[1], tableFiles[0], tableFiles[2]}, key)
			h.state.SetRows(tc.last, key)
			h.Frame()
			h.Frame()
			h.expect("external snapshots", before)
			if h.state.Selection.Has("b") != (len(tc.want) > 0) {
				t.Fatal("selection did not follow Beta's membership")
			}
			h.Key(0, ui.KeyEnter)
			if !slices.Equal(h.activated, tc.want) {
				t.Fatalf("Enter activated %q, want %q", h.activated, tc.want)
			}
		})
	}
}

// The documented way to keep a column layout: save List.Columns from
// OnChange, and restore it before the first build.
func TestTableColumnLayoutPersistsThroughOnChange(t *testing.T) {
	type settings struct{ Columns ui.TableLayout }
	var saved settings
	saves := 0
	build := func(app *nui.TableState[tableFile]) *ui.Tester {
		columns := []nui.TableColumn[tableFile]{
			{ID: "name", Title: "Name", Width: 160, Value: func(f tableFile) string { return f.Name }},
			{ID: "modified", Title: "Modified", Width: 120, Value: func(f tableFile) string { return f.Modified }},
		}
		return ui.NewTester(func(c *ui.Context) {
			th := nui.App(c, nui.AppConfig{})
			nui.Table(c.Key("files"), th, app, columns, nui.TableOptions{
				Label: "Files",
				OnChange: func() {
					saved.Columns = app.List.Columns
					saves++
				},
			})
		}, 600, 300)
	}
	var first nui.TableState[tableFile]
	first.SetRows(tableFiles, func(f tableFile) string { return f.ID })
	h := &tableHarness{Tester: build(&first), t: t, state: &first}
	name := h.header("Name")
	edge, y := name.X+name.W-2, name.Y+name.H/2
	h.drag(edge, y, 20, 40)
	if saves != 1 || saved.Columns.Widths["name"] != 200 {
		t.Fatalf("saved %d times: %+v", saves, saved.Columns)
	}

	var second nui.TableState[tableFile]
	second.SetRows(tableFiles, func(f tableFile) string { return f.ID })
	second.List.Columns = saved.Columns
	restored := &tableHarness{Tester: build(&second), t: t, state: &second}
	if w := restored.header("Name").W; w != 200 {
		t.Fatalf("restored Name is %v wide", w)
	}
}

func TestTableRowHeadersKeepNativeCellSelection(t *testing.T) {
	var state nui.KeyedTableState[int, int]
	state.SetRows([]int{0, 1, 2}, func(v int) int { return v })
	state.List.CellSelect, state.List.FollowEnd, state.List.RowHeight = true, true, 42
	state.List.NearEnd = 7
	changes, sorts, headers := 0, 0, 0
	state.List.HeaderCell = func(e ui.Element, col int) { headers++; e.Description(fmt.Sprintf("Custom header %d", col)) }
	columns := []nui.TableColumn[int]{
		{ID: "row", Title: "#", Width: 60, RowHeader: true, Sortable: nui.Set(true), Value: func(v int) string { return fmt.Sprintf("Row %d", v) }},
		{ID: "name", Title: "Name", Width: 140, Value: func(v int) string { return fmt.Sprintf("Name %d", v) }},
		{ID: "value", Title: "Value", Width: 140, Value: func(v int) string { return fmt.Sprintf("Value %d", v) }},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		nui.Table(c.Key("table"), nui.App(c, nui.AppConfig{DisableAnimations: true}), &state, columns,
			nui.KeyedTableOptions[int]{Label: "Rows", OnChange: func() { changes++ }, OnSortChange: func([]ui.SortOrder) { sorts++ }}).Width(400)
	}, 450, 400)
	click(t, tt, "Name 1")
	if state.List.Cells.All || state.List.Cells.Cursor != "name" || !state.Selection.Has(1) {
		t.Fatal("ordinary cell did not select its column")
	}
	header, ok := tt.AccessByRole(ui.RoleRowHeader, "Row 0")
	if !ok {
		t.Fatal("row header has no native row-header role")
	}
	tt.ClickAt(header.Bounds.X+header.Bounds.W/2, header.Bounds.Y+header.Bounds.H/2)
	if !state.List.Cells.All || state.List.Cells.Cursor == "row" || !slices.Equal(slices.Sorted(state.Selection.All()), []int{0}) || !slices.Equal(state.List.SelectedColumns(), []string{"name", "value"}) {
		t.Fatalf("row header lost whole-row selection: cells=%+v selection=%v", state.List.Cells, slices.Sorted(state.Selection.All()))
	}
	click(t, tt, "#")
	if state.Selection.Len() != 3 || state.Sort != (ui.SortOrder{}) || sorts != 0 || changes != 3 {
		t.Fatalf("row-header heading sorted or emitted wrong changes: selection=%d sort=%+v events=%d/%d", state.Selection.Len(), state.Sort, changes, sorts)
	}
	state.Sort = ui.SortOrder{Column: "row", Descending: true}
	tt.Frame()
	if state.Sort != (ui.SortOrder{}) || state.RowID(0) != 0 || changes != 3 {
		t.Fatal("external row-header sort was not silently discarded")
	}
	if !state.List.CellSelect || !state.List.FollowEnd || state.List.RowHeight != 42 || state.List.NearEnd != 7 || state.List.HeaderCell == nil || headers == 0 {
		t.Fatal("rendering overwrote native ListState configuration")
	}
}

func TestTablePreservesNativeHeaderAndCellMenus(t *testing.T) {
	var state nui.TableState[string]
	state.SetRows([]string{"Alpha", "Beta"}, func(v string) string { return v })
	header, row, column := -1, -1, -1
	state.List.HeaderMenu = func(m *ui.Menu, col int) {
		if m.Item("Header action").Chosen() {
			header = col
		}
	}
	state.List.CellMenu = func(m *ui.Menu, r, col int) {
		if m.Item("Cell action").Chosen() {
			row, column = r, col
		}
	}
	tt := ui.NewTester(func(c *ui.Context) {
		nui.Table(c.Key("table"), nui.App(c, nui.AppConfig{DisableAnimations: true}), &state,
			[]nui.TableColumn[string]{{ID: "name", Title: "Name", Width: 160, Value: func(v string) string { return v }}, {ID: "extra", Title: "Extra", Width: 160, Value: func(v string) string { return "Extra " + v }}}, nui.TableOptions{}).Width(350)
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
	if header != 1 || row != 1 || column != 1 || !state.Selection.Has("Beta") {
		t.Fatalf("native menu mapping: header=%d cell=%d/%d selected=%v", header, row, column, state.Selection.Has("Beta"))
	}
}

func TestTableSelectionEmphasisFollowsFocus(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprintf("dark=%v", dark), func(t *testing.T) {
			var state nui.TableState[string]
			state.SetRows([]string{"alpha", "bravo"}, func(v string) string { return v })
			var table, outside ui.Handle
			var counts tableCounts
			var selected, buildSelected, emphasized bool
			open, disabled, draft := false, false, ""
			th := nui.Light()
			if dark {
				th = nui.Dark()
			}
			th.Motion.Disabled = true
			marker := ui.RGB(206, 41, 159)
			columns := []nui.TableColumn[string]{
				{ID: "plain", Title: "Plain", Width: 130, Value: func(v string) string { return "Plain " + v }, Compare: strings.Compare},
				{ID: "decorated", Title: "Decorated", Width: 150, Value: func(v string) string { return "Decorated " + v }, Decoration: nui.Decoration{UI: nui.Styles{nui.Item: {Background: nui.Set(marker)}, nui.Label: {Foreground: nui.Set(ui.RGB(255, 255, 255))}}}},
				{ID: "custom", Title: "Custom", Width: 130, Cell: func(c *ui.Context, th nui.Theme, v string, chosen bool) {
					if v == "alpha" {
						selected = chosen
					}
					ui.Text(c, "Custom "+v)
				}},
				{ID: "build", Title: "Build", Width: 130, BuildCell: func(c *ui.Context, _ nui.Theme, _ ui.Element, cell nui.TableCell[string]) {
					if cell.Value == "alpha" {
						buildSelected = cell.Selected
					}
					ui.Text(c, "Build "+cell.Value)
				}},
			}
			tt := ui.NewTester(func(c *ui.Context) {
				inner := nui.Window(c, th)
				ui.Column(c).Gap(12).Children(func() {
					ui.TextInput(c.Key("outside"), &draft).Label("Outside").Bind(&outside)
					nui.Table(c.Key("table"), inner, &state, columns, nui.TableOptions{Label: "Rows", Height: 200, Disabled: disabled,
						OnChange: func() { counts.change++ }, OnSortChange: func([]ui.SortOrder) { counts.sort++ }, OnActivate: func(string) { counts.activate++ },
						Decoration: nui.Decoration{Style: func(slot nui.Slot, panel ui.Element) {
							if slot == nui.Panel {
								panel.Bind(&table)
								nui.Popover(c.Key("owned-popup"), inner, panel, &open, nui.PopoverOptions{}, func(inner nui.Theme) {
									nui.Button(c.Key("action"), inner, "Owned action", nui.ButtonOptions{}).AutoFocus()
								})
							}
						}},
					}).Width(560)
				})
				emphasized = state.List.Emphasized(c)
			}, 650, 450)
			click(t, tt, "Plain alpha")
			tt.Move(640, 440)
			initial := counts
			active := *state.List.Selected
			check := func(wantEmphasis bool) {
				t.Helper()
				if emphasized != wantEmphasis || !selected || !buildSelected || !state.Selection.Has("alpha") || *state.List.Selected != active || counts != initial {
					t.Fatalf("focus changed model/callbacks: emphasis=%v selected=%v/%v active=%d counts=%+v, want %v/%d/%+v", emphasized, selected, buildSelected, *state.List.Selected, counts, wantEmphasis, active, initial)
				}
				wantText := th.Muted
				if wantEmphasis {
					wantText = th.Native().AccentText
				}
				if countWhere(tt.Image(), bounds(t, tt, "Plain alpha"), func(v color.RGBA) bool { return v == rgba(wantText) }) == 0 {
					t.Fatalf("default cell did not use readable native text %v", wantText)
				}
				if countWhere(tt.Image(), bounds(t, tt, "Decorated alpha"), func(v color.RGBA) bool { return v == rgba(marker) }) == 0 {
					t.Fatal("focus reset the explicit cell decoration")
				}
			}
			check(true)
			outside.Focus()
			tt.Frame()
			check(false)
			table.Focus()
			tt.Frame()
			check(true)
			open = true
			tt.Frame()
			if !tt.Focused("Owned action") {
				t.Fatal("owned overlay did not take focus")
			}
			check(true)
			open = false
			tt.Frame()
			outside.Focus()
			tt.Frame()
			check(false)
			state.List.KeepAccent = true
			tt.Frame()
			check(true)
			if !state.List.KeepAccent {
				t.Fatal("rebuilding reset native presentation")
			}
			state.List.KeepAccent = false
			state.List.SelectionColor, state.List.SelectionTextColor = ui.RGB(35, 86, 140), ui.RGB(255, 255, 255)
			tt.Frame()
			if !emphasized || state.List.SelectionColor != ui.RGB(35, 86, 140) || state.List.SelectionTextColor != ui.RGB(255, 255, 255) {
				t.Fatal("native selection colors were reset")
			}
			state.List.SelectionColor, state.List.SelectionTextColor = ui.Transparent, ui.Transparent
			disabled = true
			tt.Frame()
			click(t, tt, "Plain bravo")
			tt.Key(0, ui.KeyEnter)
			if counts != initial || !state.Selection.Has("alpha") || state.Selection.Has("bravo") || *state.List.Selected != active {
				t.Fatalf("disabled table changed selection or emitted input: %+v", counts)
			}
		})
	}
}

func TestTableSortableHeaderKeyboardActivation(t *testing.T) {
	h := newPageTable(t, pageRows(20, true), 300, 24, false)
	for range 4 {
		info, _ := h.AccessByRole(ui.RoleColumnHeader, "Name")
		if info.Focused {
			break
		}
		h.Key(0, ui.KeyTab)
	}
	if info, ok := h.AccessByRole(ui.RoleColumnHeader, "Name"); !ok || !info.Focused {
		t.Fatalf("Tab did not reach sortable header: %+v", info)
	}
	h.Key(0, ui.KeyEnter)
	if h.state.Sort.Column != "name" || h.state.Sort.Descending || h.counts != (tableCounts{change: 1, sort: 1}) {
		t.Fatalf("Enter on header: sort=%+v counts=%+v", h.state.Sort, h.counts)
	}
	h.Key(0, ui.KeySpace)
	if !h.state.Sort.Descending || h.counts != (tableCounts{change: 2, sort: 2}) {
		t.Fatalf("Space on header: sort=%+v counts=%+v", h.state.Sort, h.counts)
	}
}

func TestPlainTableCellsMatchDecoratedRendering(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, scale := range []float32{1, 1.25, 2} {
			for _, align := range []ui.Align{ui.Start, ui.Center, ui.End} {
				t.Run(fmt.Sprintf("dark=%v/scale=%g/align=%d", dark, scale, align), func(t *testing.T) {
					var state nui.TableState[string]
					state.SetRows([]string{"A short cell", "中文与 café — a long line that exceeds the column width"}, func(v string) string { return v })
					decorated := false
					var styles nui.Styles
					tt := ui.NewTester(func(c *ui.Context) {
						th := nui.Light()
						if dark {
							th = nui.Dark()
						}
						th.TextScale = scale
						th = nui.App(c, nui.AppConfig{Mode: nui.LightMode, Light: th, DisableAnimations: true})
						o := nui.TableOptions{Label: "Rows", Decoration: nui.Decoration{UI: styles}}
						if decorated {
							o.Style = func(nui.Slot, ui.Element) {}
						}
						nui.Table(c.Key("table"), th, &state, []nui.TableColumn[string]{{ID: "text", Title: "Text", Width: 190, Align: align, Value: func(v string) string { return v }}}, o).Width(220)
					}, 300, 400)
					tt.SetScale(1.25)
					plain := append([]byte(nil), tt.Image().Pix...)
					decorated = true
					tt.Frame()
					if !bytes.Equal(plain, tt.Image().Pix) {
						t.Fatal("plain value cells changed pixels versus the decorated path")
					}
					// Label styling alone keeps the direct text, styled as decorated text.
					styles, decorated = nui.Styles{nui.Label: {Foreground: nui.Set(ui.RGB(220, 0, 0)), Weight: nui.Set(700)}}, false
					tt.Frame()
					label := append([]byte(nil), tt.Image().Pix...)
					if bytes.Equal(plain, label) || redPixels(tt.Image(), ui.Rect{W: 300, H: 400}) == 0 {
						t.Fatal("a Label override did not style direct value cells")
					}
					decorated = true
					tt.Frame()
					if !bytes.Equal(label, tt.Image().Pix) {
						t.Fatal("Label-styled value cells changed pixels versus the decorated path")
					}
					styles, decorated = nui.Styles{nui.Label: {Foreground: nui.Set(ui.RGB(220, 0, 0))}, nui.Item: {PaddingY: nui.Set(float32(3))}}, false
					tt.Frame()
					if bytes.Equal(plain, tt.Image().Pix) || redPixels(tt.Image(), ui.Rect{W: 300, H: 400}) == 0 {
						t.Fatal("adding a part override did not restore decorated rendering")
					}
				})
			}
		}
	}
}

func TestTableCursorSurvivesSameIndexAndMovedRebindings(t *testing.T) {
	for _, borrowed := range []bool{false, true} {
		t.Run(fmt.Sprint(borrowed), func(t *testing.T) {
			var state nui.KeyedTableState[int, int]
			set := func(rows []int) {
				if borrowed {
					state.SetBorrowedRows(rows, func(v int) int { return v })
				} else {
					state.SetRows(rows, func(v int) int { return v })
				}
			}
			set([]int{0, 1, 2})
			var activated []int
			tt := ui.NewTester(func(c *ui.Context) {
				nui.Table(c.Key("table"), nui.App(c, nui.AppConfig{DisableAnimations: true}), &state,
					[]nui.TableColumn[int]{{ID: "id", Title: "ID", Value: func(v int) string { return fmt.Sprintf("Record %d", v) }}},
					nui.KeyedTableOptions[int]{OnActivate: func(id int) { activated = append(activated, id) }}).Width(200)
			}, 300, 350)
			click(t, tt, "Record 0")
			set([]int{0, 2, 1}) // same index, including identity zero
			set([]int{2, 1, 0}) // another update before a build moves that identity
			tt.Frame()
			tt.Key(0, ui.KeyEnter)
			set([]int{2, 1})
			tt.Frame()
			tt.Key(0, ui.KeyEnter)
			if !slices.Equal(activated, []int{0}) {
				t.Fatalf("cursor activated %v", activated)
			}
		})
	}
}

func TestTableCursorChangeKeepsSelection(t *testing.T) {
	var state nui.TableState[string]
	state.SetRows([]string{"a", "b", "c"}, func(v string) string { return v })
	cursor := 0
	state.List.Selected = &cursor
	state.Selection.Add("a")
	changes := 0
	columns := []nui.TableColumn[string]{{ID: "id", Title: "ID", Width: 200, Value: func(v string) string { return v }}}
	tt := ui.NewTester(func(c *ui.Context) {
		nui.Table(c.Key("table"), nui.App(c, nui.AppConfig{DisableAnimations: true}), &state, columns, nui.TableOptions{
			OnChange: func() { changes++ },
		}).Width(300)
	}, 500, 400)
	tt.Key(0, ui.KeyTab)
	changes = 0
	tt.Key(ui.Ctrl, ui.KeyDown)
	if cursor != 1 || state.Selection.Len() != 1 || !state.Selection.Has("a") || changes != 1 {
		t.Fatalf("cursor=%d selected=%v combined=%d", cursor, state.Selection.Has("a"), changes)
	}
}

// RowHeight, EndReached and NearEnd are ui.ListState fields that Table hands
// to the native table through TableState.List; these tests hold Table to them.

type pageRow struct{ ID, Name string }

// pageRows returns rows "Row 00" to "Row n-1", or the reverse with reversed.
func pageRows(n int, reversed bool) []pageRow {
	rows := make([]pageRow, n)
	for i := range rows {
		v := i
		if reversed {
			v = n - 1 - i
		}
		rows[i] = pageRow{strconv.Itoa(v), fmt.Sprintf("Row %02d", v)}
	}
	return rows
}

func pageRowID(r pageRow) string { return r.ID }

var pageColumns = []nui.TableColumn[pageRow]{{ID: "name", Title: "Name", Width: 200, Value: func(r pageRow) string { return r.Name }, Compare: func(a, b pageRow) int { return cmp.Compare(a.Name, b.Name) }}}

type pageTable struct {
	*ui.Tester
	t      *testing.T
	state  *nui.TableState[pageRow]
	calls  []int
	counts tableCounts
}

// newPageTable shows rows in a Table named "Rows" with RowHeight rowHeight;
// height 0 keeps Table's default. With loadMore, it counts EndReached calls
// with NearEnd 5.
func newPageTable(t *testing.T, rows []pageRow, height, rowHeight float32, loadMore bool) *pageTable {
	h := &pageTable{t: t, state: &nui.TableState[pageRow]{}}
	h.state.SetRows(rows, pageRowID)
	h.state.List.RowHeight = rowHeight
	if loadMore {
		h.state.List.NearEnd = 5
		h.state.List.EndReached = func(last int) { h.calls = append(h.calls, last) }
	}
	h.Tester = ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Table(c.Key("rows"), th, h.state, pageColumns, nui.TableOptions{
			Label:        "Rows",
			Height:       height,
			OnChange:     func() { h.counts.change++ },
			OnSortChange: func([]ui.SortOrder) { h.counts.sort++ },
			OnActivate:   func(string) { h.counts.activate++ },
		})
	}, 500, 400)
	h.Frame()
	return h
}

func (h *pageTable) box() ui.Rect {
	h.t.Helper()
	info, ok := h.AccessByRole(ui.RoleTable, "Rows")
	if !ok {
		h.t.Fatalf("no Rows table among %v", accessSummary(h.AccessAll()))
	}
	return info.Bounds
}

func (h *pageTable) header() ui.Rect {
	h.t.Helper()
	for _, info := range h.AccessAll() {
		if info.Role == ui.RoleColumnHeader && strings.HasPrefix(info.Name, "Name") {
			return info.Bounds
		}
	}
	h.t.Fatalf("no Name header among %v", accessSummary(h.AccessAll()))
	return ui.Rect{}
}

// rows are the body rows the table built, in order, including those built
// past its bottom edge.
func (h *pageTable) rows() []ui.AccessInfo {
	var rows []ui.AccessInfo
	for _, info := range h.AccessAll() {
		if info.Role == ui.RoleRow && strings.HasPrefix(info.Name, "Row ") {
			rows = append(rows, info)
		}
	}
	if len(rows) == 0 {
		h.t.Fatalf("no body rows among %v", accessSummary(h.AccessAll()))
	}
	return rows
}

// visible includes partially clipped edge rows, but not zero-area overscan.
func (h *pageTable) visible() []ui.AccessInfo {
	box := h.box()
	var rows []ui.AccessInfo
	for _, r := range h.rows() {
		if r.Bounds.W > 0 && r.Bounds.H > 0 && r.Bounds.Y+r.Bounds.H > box.Y && r.Bounds.Y < box.Y+box.H {
			rows = append(rows, r)
		}
	}
	return rows
}

// checkRowGeometry chooses interior rows by order in the visible viewport,
// independently of their measured height. Accessibility clips the edge rows
// and reports zero area for overscan, so neither measures full row layout.
func (h *pageTable) checkRowGeometry(height float32) (clipped, offscreen int) {
	h.t.Helper()
	visible := h.visible()
	if len(visible) < 4 {
		h.t.Fatalf("only %d visible rows: need at least two complete interior rows", len(visible))
	}
	interior := visible[1 : len(visible)-1]
	for i, row := range interior {
		if row.Bounds.H != height {
			h.t.Fatalf("interior %s is %v high, want %v", row.Name, row.Bounds.H, height)
		}
		if i > 0 && row.Bounds.Y-interior[i-1].Bounds.Y != height {
			h.t.Fatalf("interior row spacing: %s follows %s by %v, want %v", row.Name, interior[i-1].Name, row.Bounds.Y-interior[i-1].Bounds.Y, height)
		}
	}
	for _, row := range h.rows() {
		if row.Offscreen {
			offscreen++
			if row.Bounds.W > 0 && row.Bounds.H > 0 {
				h.t.Fatalf("offscreen %s has visible area: %v", row.Name, row.Bounds)
			}
			continue
		}
		if row.Bounds.H <= 0 || row.Bounds.H > height {
			h.t.Fatalf("visible %s has invalid clipped height %v (full %v)", row.Name, row.Bounds.H, height)
		}
		if row.Bounds.H < height {
			clipped++
			if row.Name != visible[0].Name && row.Name != visible[len(visible)-1].Name {
				h.t.Fatalf("non-edge row %s was clipped", row.Name)
			}
		}
	}
	return clipped, offscreen
}

// lastVisible is the index of the last row in view, as its name gives it.
func (h *pageTable) lastVisible() int {
	h.t.Helper()
	rows := h.visible()
	n, err := strconv.Atoi(strings.TrimPrefix(rows[len(rows)-1].Name, "Row "))
	if err != nil {
		h.t.Fatal(err)
	}
	return n
}

// scrollDown scrolls as the user does, 100 DIPs at a time, until the row at
// index last is in view. Each new EndReached call must name the last row in
// view as that frame laid it out.
func (h *pageTable) scrollDown(last int) {
	h.t.Helper()
	box := h.box()
	for range 100 {
		if h.lastVisible() == last {
			return
		}
		before := len(h.calls)
		h.Scroll(box.X+box.W/2, box.Y+box.H/2, 0, 100)
		if len(h.calls) > before {
			if got, want := h.calls[len(h.calls)-1], h.lastVisible(); got != want {
				h.t.Fatalf("EndReached(%d), but row %d is the last in view", got, want)
			}
		}
	}
	h.t.Fatalf("scrolling never showed row %d", last)
}

func (h *pageTable) expectCalls(step string, want int) {
	h.t.Helper()
	if len(h.calls) != want {
		h.t.Fatalf("%s: EndReached calls %v, want %d", step, h.calls, want)
	}
}

func TestTableRowHeightSizesBodyRows(t *testing.T) {
	type layout struct {
		header, first ui.Rect
		visible       int
	}
	got := map[float32]layout{}
	for _, height := range []float32{0, 24, 48} {
		h := newPageTable(t, pageRows(50, false), 300, height, false)
		rows := h.visible()
		want := height
		if want == 0 {
			want = rows[0].Bounds.H
		}
		if clipped, offscreen := h.checkRowGeometry(want); clipped == 0 || offscreen == 0 {
			t.Fatalf("RowHeight %v did not exercise clipped edges and overscan: clipped=%d offscreen=%d", height, clipped, offscreen)
		}
		// The cell holds its text in the middle of the row.
		text, ok := h.Find(rows[0].Name)
		if !ok {
			t.Fatalf("RowHeight %v: no %s text", height, rows[0].Name)
		}
		if d := (text.Y + text.H/2) - (rows[0].Bounds.Y + rows[0].Bounds.H/2); d < -1 || d > 1 {
			t.Fatalf("RowHeight %v: text %v is %v off the middle of row %v", height, text, d, rows[0].Bounds)
		}
		got[height] = layout{h.header(), rows[0].Bounds, len(h.visible())}
	}
	base := got[0]
	if gap := base.first.Y - (base.header.Y + base.header.H); gap < 0 || gap > 1 {
		t.Fatalf("the first row starts %v below the header %v", gap, base.header)
	}
	for _, height := range []float32{24, 48} {
		if got[height].header != base.header || got[height].first.Y != base.first.Y {
			t.Fatalf("RowHeight %v moved the header to %v and the first row to %v, want %v and %v", height, got[height].header, got[height].first.Y, base.header, base.first.Y)
		}
	}
	if !(got[24].visible > base.visible && base.visible > got[48].visible) {
		t.Fatalf("rows in view for RowHeight 24/0/48: %d/%d/%d", got[24].visible, base.visible, got[48].visible)
	}
}

func TestTableRowHeightSortKeepsRowsAndCallbacks(t *testing.T) {
	h := newPageTable(t, pageRows(50, true), 300, 24, false)
	if first := h.rows()[0].Name; first != "Row 49" {
		t.Fatalf("unsorted first row %q", first)
	}
	header := h.header()
	h.ClickAt(header.X+header.W/2, header.Y+header.H/2)
	for range 3 {
		h.Frame()
	}
	// The list keeps the row that was at its top in view, so check the order
	// rather than which row comes first.
	rows := h.rows()
	h.checkRowGeometry(24)
	for i, r := range rows {
		if i > 0 && r.Name <= rows[i-1].Name {
			t.Fatalf("after sorting %s follows %s", r.Name, rows[i-1].Name)
		}
	}
	if h.counts != (tableCounts{change: 1, sort: 1}) {
		t.Fatalf("callbacks %+v, want one change and one sort", h.counts)
	}
}

func TestTableEndReachedLoadsOncePerApproach(t *testing.T) {
	h := newPageTable(t, pageRows(40, false), 0, 0, true)
	if n := len(h.visible()); n < 8 || n > 10 {
		t.Fatalf("%d rows in view, want about 9", n)
	}
	h.expectCalls("shown", 0)

	h.scrollDown(39)
	h.expectCalls("scrolled to the end", 1)
	if h.calls[0] < 39-5 {
		t.Fatalf("EndReached(%d) outside NearEnd 5", h.calls[0])
	}
	for range 3 {
		h.Frame()
	}
	h.expectCalls("rebuilt at the end", 1)
	box := h.box()
	h.Scroll(box.X+box.W/2, box.Y+box.H/2, 0, 100)
	h.expectCalls("scrolled past the end", 1)

	h.state.SetRows(pageRows(60, false), pageRowID)
	for range 3 {
		h.Frame()
	}
	h.expectCalls("appended 20 rows", 1)

	h.scrollDown(59)
	h.expectCalls("scrolled to the new end", 2)
	if h.calls[1] < 59-5 {
		t.Fatalf("EndReached(%d) outside NearEnd 5 of the new end", h.calls[1])
	}
	if h.counts != (tableCounts{}) {
		t.Fatalf("loading more called Table's callbacks: %+v", h.counts)
	}
}

func TestTableEndReachedIgnoresScrollToEnd(t *testing.T) {
	h := newPageTable(t, pageRows(40, false), 0, 0, true)
	h.state.List.ScrollToEnd()
	for range 3 {
		h.Frame()
	}
	if last := h.lastVisible(); last != 39 {
		t.Fatalf("ScrollToEnd shows row %d last", last)
	}
	h.expectCalls("ScrollToEnd", 0)
}

func TestTableEndReachedShortFirstPage(t *testing.T) {
	h := newPageTable(t, pageRows(5, false), 0, 0, true)
	for range 3 {
		h.Frame()
	}
	box := h.box()
	h.Scroll(box.X+box.W/2, box.Y+box.H/2, 0, 100)
	if last := h.lastVisible(); last != 4 {
		t.Fatalf("short page shows row %d last", last)
	}
	h.expectCalls("short first page", 0)
}

func TestTableSnapshotsUpdateValuesAndRestoreInputOrder(t *testing.T) {
	rows := []tableSnapshotRow{{"a", 2}, {"b", 1}, {"c", 3}}
	var state nui.TableState[tableSnapshotRow]
	state.SetRows(rows, tableSnapshotKey)
	state.Sort = ui.SortOrder{Column: "value"}
	state.Selection.Add("a")
	notices := 0
	tt := ui.NewTester(func(c *ui.Context) {
		nui.Table(c, nui.App(c, nui.AppConfig{}), &state, []nui.TableColumn[tableSnapshotRow]{{
			ID: "value", Title: "Value", Value: func(row tableSnapshotRow) string { return row.id },
			Compare: func(a, b tableSnapshotRow) int { return cmp.Compare(a.value, b.value) },
		}}, nui.TableOptions{Label: "Rows", OnChange: func() { notices++ }}).Width(300)
	}, 400, 300)
	if state.RowID(0) != "b" {
		t.Fatal("initial sort")
	}
	for _, value := range []int{0, 4, 0} {
		rows[0].value = value
		state.SetRows(rows, tableSnapshotKey)
		// Updating the caller's slice after SetRows must not change its copy.
		rows[0].value = 99
		tt.Frame()
		if value == 0 && state.RowID(0) != "a" || value == 4 && state.RowID(2) != "a" {
			t.Fatal("same-ID value update did not invalidate sorting")
		}
		if !state.Selection.Has("a") || notices != 0 {
			t.Fatal("external snapshot lost selection or emitted input notices")
		}
	}
	state.Sort = ui.SortOrder{}
	tt.Frame()
	for index, id := range []string{"a", "b", "c"} {
		if state.RowID(index) != id {
			t.Fatal("clearing sort did not restore the latest input order")
		}
	}
	state.SetRows(rows[1:], tableSnapshotKey)
	tt.Frame()
	_, present := tt.Find("a")
	if state.Selection.Len() != 0 || present {
		t.Fatal("removed row or its selection survived")
	}
}

func TestTableRejectedSnapshotLeavesPreviousRowsAndSelectionIntact(t *testing.T) {
	for _, failure := range []string{"duplicate", "empty", "key-panic", "nil-key"} {
		t.Run(failure, func(t *testing.T) {
			rows := []tableSnapshotRow{{"a", 1}, {"b", 2}, {"c", 3}}
			var state nui.TableState[tableSnapshotRow]
			state.SetRows(rows, tableSnapshotKey)
			state.Selection.Add("b")
			bad := []tableSnapshotRow{{"a", 11}, {"b", 12}, {"new", 13}}
			key := tableSnapshotKey
			switch failure {
			case "duplicate":
				bad[2].id = "a"
			case "empty":
				bad[2].id = ""
			case "key-panic":
				key = func(row tableSnapshotRow) string {
					if row.id == "new" {
						panic("key failed")
					}
					return row.id
				}
			case "nil-key":
				key = nil
			}
			func() {
				defer func() {
					if recover() == nil {
						t.Fatal("invalid snapshot was accepted")
					}
				}()
				state.SetRows(bad, key)
			}()
			for i, want := range rows {
				if state.Row(i) != want || state.RowID(i) != want.id {
					t.Fatal("invalid snapshot partially overwrote the visible rows")
				}
			}
			if state.Selection.Len() != 1 || !state.Selection.Has("b") {
				t.Fatal("invalid snapshot changed selection")
			}
			// A failed validation must not poison a later unchanged-ID update.
			state.Selection.Add("missing")
			rows[1].value = 20
			state.SetRows(rows, tableSnapshotKey)
			if state.Row(1).value != 20 || state.Selection.Len() != 1 || !state.Selection.Has("b") {
				t.Fatal("snapshot or membership cache did not recover")
			}
			state.Selection.Add("also-missing")
			state.SetRows(rows, tableSnapshotKey)
			if state.Selection.Has("also-missing") {
				t.Fatal("unchanged IDs stopped pruning outside selection edits")
			}
		})
	}
}

func TestTableSnapshotStorageDoesNotAllocatePerUpdate(t *testing.T) {
	rows := make([]tableSnapshotRow, 5000)
	for i := range rows {
		rows[i] = tableSnapshotRow{strconv.Itoa(i), i}
	}
	var state nui.TableState[tableSnapshotRow]
	state.SetRows(rows, tableSnapshotKey)
	if allocations := testing.AllocsPerRun(20, func() {
		rows[0].value++
		state.SetRows(rows, tableSnapshotKey)
	}); allocations != 0 {
		t.Fatalf("same-ID update allocated %.0f times", allocations)
	}
	if allocations := testing.AllocsPerRun(20, func() {
		rows[0], rows[len(rows)-1] = rows[len(rows)-1], rows[0]
		state.SetRows(rows, tableSnapshotKey)
	}); allocations > 4 {
		t.Fatalf("reordered snapshot did not reuse validation storage: %.0f allocations", allocations)
	}
}

func TestTableGrowingSnapshotsAmortizeStorage(t *testing.T) {
	rows := make([]tableSnapshotRow, 5200)
	for i := range rows {
		rows[i] = tableSnapshotRow{strconv.Itoa(i), i}
	}
	var state nui.TableState[tableSnapshotRow]
	state.SetRows(rows[:5000], tableSnapshotKey)
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for count := 5001; count <= len(rows); count++ {
		state.SetRows(rows[:count], tableSnapshotKey)
	}
	runtime.ReadMemStats(&after)
	if bytes := after.TotalAlloc - before.TotalAlloc; bytes > 8<<20 {
		t.Fatalf("200 single-row appends allocated %d bytes", bytes)
	}
	if state.RowID(5199) != "5199" {
		t.Fatal("last appended row is missing")
	}
}

func TestBorrowedNumericTableCallbacksAndFocus(t *testing.T) {
	type row struct {
		id   uint64
		name string
	}
	const high = uint64(1)<<63 + 17
	rows := []row{{0, "Zero"}, {high, "High"}, {^uint64(0), "Last"}}
	key := func(r row) uint64 { return r.id }
	var state nui.KeyedTableState[row, uint64]
	state.SetBorrowedRows(rows, key)
	var activated, selected []uint64
	notices := 0
	tester := ui.NewTester(func(c *ui.Context) {
		nui.Table(c.Key("typed"), nui.App(c, nui.AppConfig{}), &state, []nui.TableColumn[row]{{
			ID: "name", Title: "Name", Value: func(r row) string { return r.name }, Compare: func(a, b row) int { return cmp.Compare(a.name, b.name) },
		}}, nui.KeyedTableOptions[uint64]{
			Label:      "Typed rows",
			OnActivate: func(id uint64) { activated = append(activated, id) },
			OnChange: func() {
				selected = slices.Sorted(state.Selection.All())
				notices++
			},
		}).Width(300)
	}, 400, 360)
	click(t, tester, "Zero")
	tester.Key(0, ui.KeyEnter)
	if !slices.Equal(activated, []uint64{0}) || !slices.Equal(selected, []uint64{0}) {
		t.Fatalf("numeric zero callbacks: activated=%v selected=%v", activated, selected)
	}
	before := notices
	slices.Reverse(rows)
	state.SetBorrowedRows(rows, key)
	rows[2].name = "Updated zero"
	state.SetBorrowedRows(rows, key)
	tester.Frame()
	tester.Key(0, ui.KeyEnter)
	if activated[len(activated)-1] != 0 || notices != before || !tester.HasText("Updated zero") {
		t.Fatal("external reorder/value update changed focus, emitted selection, or showed stale values")
	}
	click(t, tester, "High")
	tester.Key(0, ui.KeyEnter)
	if activated[len(activated)-1] != high || !state.Selection.Has(high) {
		t.Fatal("high numeric identity was formatted or truncated")
	}
	bound := state.List.Selection
	state.Selection.Clear()
	tester.Frame()
	if bound != state.List.Selection {
		t.Fatal("selection clear changed the native bound address")
	}
	tester.Key(0, ui.KeyDown)
	if state.Selection.Len() != 1 {
		t.Fatal("selection compaction broke keyboard navigation")
	}
	before = len(activated)
	state.SetBorrowedRows(nil, key)
	tester.Frame()
	tester.Key(0, ui.KeyEnter)
	if len(activated) != before {
		t.Fatal("empty table activated an obsolete record")
	}
}

func TestBorrowedStringTableRetainsLegacyAPI(t *testing.T) {
	rows := []tableSnapshotRow{{"a", 2}, {"b", 1}}
	var state nui.TableState[tableSnapshotRow]
	state.SetBorrowedRows(rows, tableSnapshotKey)
	state.Sort = ui.SortOrder{Column: "value"}
	tester := ui.NewTester(func(c *ui.Context) {
		nui.Table[tableSnapshotRow](c, nui.App(c, nui.AppConfig{}), &state, []nui.TableColumn[tableSnapshotRow]{{
			ID: "value", Value: func(row tableSnapshotRow) string { return row.id }, Compare: func(a, b tableSnapshotRow) int { return cmp.Compare(a.value, b.value) },
		}}, nui.TableOptions{Label: "Borrowed strings"})
	}, 400, 300)
	tester.Frame()
	if state.RowID(0) != "b" || rows[0].id != "a" {
		t.Fatal("legacy string API failed borrowed sorting")
	}
}

func TestTableBuildCellUsesDisplayedIndexAndExistingContainer(t *testing.T) {
	rows := []tableSnapshotRow{{"a", 2}, {"b", 1}}
	var state nui.TableState[tableSnapshotRow]
	state.SetBorrowedRows(rows, tableSnapshotKey)
	state.Selection.Add("b")
	state.Sort = ui.SortOrder{Column: "value"}
	tester := ui.NewTester(func(c *ui.Context) {
		nui.Table(c, nui.App(c, nui.AppConfig{}), &state, []nui.TableColumn[tableSnapshotRow]{{
			ID: "value", Compare: func(a, b tableSnapshotRow) int { return cmp.Compare(a.value, b.value) },
			Cell: func(*ui.Context, nui.Theme, tableSnapshotRow, bool) { t.Fatal("BuildCell did not take precedence") },
			BuildCell: func(c *ui.Context, theme nui.Theme, element ui.Element, cell nui.TableCell[tableSnapshotRow]) {
				element.Background(theme.Elevated)
				ui.Text(c, fmt.Sprintf("%d:%s:%t", cell.Index, cell.Value.id, cell.Selected))
			},
		}}, nui.TableOptions{Label: "Custom cells"})
	}, 400, 300)
	tester.Frame()
	if !tester.HasText("0:b:true") || !tester.HasText("1:a:false") {
		t.Fatal("custom cell lost sorted index, value, or selected state")
	}
	state.Sort = ui.SortOrder{}
	tester.Frame()
	if !tester.HasText("0:a:false") || !tester.HasText("1:b:true") {
		t.Fatal("custom cell did not follow restored input order")
	}
}

func treeTester(s *nui.TreeState, o *nui.TreeOptions) *ui.Tester {
	return ui.NewTester(func(c *ui.Context) {
		nui.Tree(c, nui.App(c, nui.AppConfig{}), s, *o).Width(360)
	}, 400, 400)
}

func treeChosen(t *testing.T, s *nui.TreeState, want ...string) {
	t.Helper()
	got := slices.Sorted(s.Selection.All())
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("selection %v, want %v", got, want)
	}
}

func TestTreeSelectionAndExpansionEvents(t *testing.T) {
	var s nui.TreeState
	s.SetNodes([]nui.TreeNode{{ID: "root", Label: "Root", Children: []nui.TreeNode{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}}})
	selects, toggles, changes, expansions := 0, 0, 0, 0
	var expanded []string
	o := nui.TreeOptions{Label: "Files", OnSelect: func(e *nui.TreeEvent) { selects++ }, OnToggle: func(e *nui.TreeEvent) { toggles++ }, OnChange: func() { changes++ }, OnExpandedChange: func(ids []string) { expansions++; expanded = ids }}
	tt := treeTester(&s, &o)
	click(t, tt, "Root")
	if !tt.HasText("Alpha") || !s.Outline.Open.Has("root") {
		t.Fatal("row click did not expand")
	}
	treeChosen(t, &s, "root")
	tt.Key(0, ui.KeyDown)
	if s.Active != "a" {
		t.Fatalf("highlight %q", s.Active)
	}
	treeChosen(t, &s, "root")
	tt.Key(0, ui.KeySpace)
	treeChosen(t, &s, "a")
	tt.Key(0, ui.KeySpace)
	treeChosen(t, &s)
	if selects != 3 || toggles != 1 || changes != 3 {
		t.Fatalf("callbacks select=%d toggle=%d change=%d", selects, toggles, changes)
	}
	o.SelectionBehavior = nui.SelectionReplace
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyEnter)
	if selects != 5 || changes != 4 {
		t.Fatal("unchanged activation should emit select once, without change")
	}
	tt.Key(0, ui.KeyLeft)
	if s.Active != "root" {
		t.Fatal("left must highlight parent without selecting")
	}
	tt.Key(0, ui.KeyLeft)
	if tt.HasText("Alpha") {
		t.Fatal("left must collapse parent")
	}
	treeChosen(t, &s, "a")
	if expansions != 2 || len(expanded) != 0 {
		t.Fatalf("expansion notification: %d %v", expansions, expanded)
	}
	s.SetExpanded("root", true)
	tt.Frame()
	if expansions != 2 {
		t.Fatal("external expansion emitted a user event")
	}
}

func TestTreePreventDefaultAndNodeHandlers(t *testing.T) {
	var s nui.TreeState
	nodeSelects, globalSelects := 0, 0
	s.SetNodes([]nui.TreeNode{{ID: "p", Label: "Parent", Children: []nui.TreeNode{{ID: "c", Label: "Child"}}, OnSelect: func(e *nui.TreeEvent) { nodeSelects++; e.PreventDefault() }}})
	o := nui.TreeOptions{OnSelect: func(*nui.TreeEvent) { globalSelects++ }, OnToggle: func(e *nui.TreeEvent) { e.PreventDefault() }}
	tt := treeTester(&s, &o)
	click(t, tt, "Parent")
	if nodeSelects != 1 || globalSelects != 0 || s.Outline.Open.Len() != 0 || s.Selection.Len() != 0 {
		t.Fatal("event prevention / node precedence")
	}
	o.OnToggle = nil
	tt.Frame()
	click(t, tt, "Parent")
	if !tt.HasText("Child") || s.Selection.Len() != 0 {
		t.Fatal("preventing selection must not prevent toggle")
	}
	click(t, tt, "Child")
	treeChosen(t, &s, "c")
	// Replacing the indexed model during selection must not let the old click
	// toggle a new node that happens to reuse the same business ID.
	s.SetExpanded("p", false)
	s.SetNodes([]nui.TreeNode{{ID: "p", Label: "Original", Children: []nui.TreeNode{{ID: "old", Label: "Old child"}}}})
	o.OnSelect = func(*nui.TreeEvent) {
		s.SetNodes([]nui.TreeNode{{ID: "p", Label: "Replacement", Children: []nui.TreeNode{{ID: "new", Label: "New child"}}}})
	}
	tt.Frame()
	click(t, tt, "Original")
	if s.Outline.Open.Has("p") {
		t.Fatal("old selection action expanded a replacement node")
	}
}

func TestTreeMultipleRangeDisabledAndLoop(t *testing.T) {
	var s nui.TreeState
	s.SetNodes([]nui.TreeNode{{ID: "a", Label: "Alpha"}, {ID: "x", Label: "Disabled", Disabled: true}, {ID: "b", Label: "Beta"}, {ID: "c", Label: "Charlie"}})
	o := nui.TreeOptions{Label: "Files", Multiple: true, Loop: true}
	changes := 0
	o.OnChange = func() { changes++ }
	tt := treeTester(&s, &o)
	click(t, tt, "Alpha")
	click(t, tt, "Beta")
	treeChosen(t, &s, "a", "b")
	click(t, tt, "Disabled")
	treeChosen(t, &s, "a", "b")
	o.SelectionBehavior = nui.SelectionReplace
	tt.Frame()
	click(t, tt, "Alpha")
	if err := tt.ClickWith(ui.Shift, "Charlie"); err != nil {
		t.Fatal(err)
	}
	treeChosen(t, &s, "a", "b", "c")
	before := changes
	if err := tt.ClickWith(ui.Shift, "Charlie"); err != nil {
		t.Fatal(err)
	}
	if changes != before {
		t.Fatal("unchanged range emitted change")
	}
	if err := tt.ClickWith(ui.Ctrl, "Beta"); err != nil {
		t.Fatal(err)
	}
	treeChosen(t, &s, "a", "c")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyUp)
	if s.Active != "c" {
		t.Fatalf("loop %q", s.Active)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	if s.Active != "b" {
		t.Fatal("disabled row not skipped")
	}
	tt.Type("char")
	if s.Active != "c" {
		t.Fatalf("typeahead %q", s.Active)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	treeChosen(t, &s, "a", "b", "c")
	o.Disabled = true
	tt.Frame()
	click(t, tt, "Alpha")
	tt.Key(0, ui.KeySpace)
	treeChosen(t, &s, "a", "b", "c")
	// Repeated characters cycle; extending a prefix keeps the current match.
	o.Disabled, o.Multiple = false, false
	s.SetNodes([]nui.TreeNode{{ID: "a", Label: "Alpha"}, {ID: "b1", Label: "Bran"}, {ID: "b2", Label: "Bravo"}})
	tt.Frame()
	click(t, tt, "Alpha")
	tt.Advance(2 * time.Second)
	tt.Type("b")
	tt.Type("b")
	if s.Active != "b2" {
		t.Fatal("repeated typeahead character did not cycle")
	}
	tt.Advance(2 * time.Second)
	tt.Type("b")
	tt.Type("r")
	if s.Active != "b1" {
		t.Fatal("extended prefix skipped its current match")
	}
}

func TestTreePropagationAndIndeterminate(t *testing.T) {
	var s nui.TreeState
	s.SetNodes([]nui.TreeNode{{ID: "p", Label: "Parent", DefaultExpanded: true, Children: []nui.TreeNode{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}, {ID: "x", Label: "Disabled", Disabled: true}}}})
	partial := false
	changes := 0
	o := nui.TreeOptions{Multiple: true, PropagateSelect: true, BubbleSelect: true, ExpandOnClick: nui.Set(false), OnChange: func() { changes++ }, Build: func(c *ui.Context, t nui.Theme, item nui.TreeItemState) {
		ui.Text(c, item.Label)
		if item.ID == "p" {
			partial = item.Indeterminate
		}
	}}
	tt := treeTester(&s, &o)
	click(t, tt, "Alpha")
	treeChosen(t, &s, "a")
	if !partial {
		t.Fatal("partial parent missing")
	}
	click(t, tt, "Beta")
	treeChosen(t, &s, "p", "a", "b")
	if partial {
		t.Fatal("fully selected parent is partial")
	}
	click(t, tt, "Parent")
	treeChosen(t, &s)
	click(t, tt, "Parent")
	treeChosen(t, &s, "p", "a", "b")
	if changes != 4 {
		t.Fatalf("cascade changes %d", changes)
	}
	// Application-controlled edits also refresh mixed state.
	s.Selection.Remove("a")
	tt.Frame()
	if !partial {
		t.Fatal("external selection did not update mixed state")
	}
	o.PropagateSelect, o.BubbleSelect = false, false
	tt.Frame()
	if partial {
		t.Fatal("partial state exposed when both linkage modes are disabled")
	}
	o.BubbleSelect = true
	s.Selection.Clear()
	s.Selection.Add("p")
	tt.Frame()
	if partial {
		t.Fatal("bubble-only parent with no selected descendants is partial")
	}
	o.BubbleSelect, o.PropagateSelect = false, true
	tt.Frame()
	if !partial {
		t.Fatal("propagate-only selected parent lost partial state")
	}
	o.Multiple = false
	tt.Frame()
	if partial {
		t.Fatal("single selection exposed a linked partial state")
	}
}

func TestTreeStableIdentityAndDefaults(t *testing.T) {
	var s nui.TreeState
	nodes := []nui.TreeNode{{ID: "p", Label: "Parent", DefaultExpanded: true, Children: []nui.TreeNode{{ID: "a", Label: "Same"}, {ID: "b", Label: "Same"}}}}
	s.SetNodes(nodes)
	o := nui.TreeOptions{Label: "Files"}
	tt := treeTester(&s, &o)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeySpace)
	treeChosen(t, &s, "b")
	nodes[0].Children[1].Label = "Renamed"
	nodes[0].Children = slices.Insert(nodes[0].Children, 0, nui.TreeNode{ID: "z", Label: "Inserted"})
	s.SetNodes(nodes)
	tt.Frame()
	if s.Active != "b" || !tt.Focused("Files") {
		t.Fatal("reordering lost focus identity")
	}
	treeChosen(t, &s, "b")
	s.SetExpanded("p", false)
	tt.Frame()
	if s.Active != "p" || tt.HasText("Renamed") {
		t.Fatal("collapse did not restore parent highlight")
	}
	s.SetNodes(nodes)
	tt.Frame()
	if s.Outline.Open.Has("p") {
		t.Fatal("defaultExpanded reapplied to an existing ID")
	}
	s.SetNodes([]nui.TreeNode{{ID: "new", Label: "New"}})
	tt.Frame()
	treeChosen(t, &s)
	if s.Active != "new" {
		t.Fatal("removed active row not reconciled")
	}
}

func TestTreeLazyAncestorCollapseRetryAndDispose(t *testing.T) {
	var s nui.TreeState
	s.SetNodes([]nui.TreeNode{{ID: "p", Label: "Parent", DefaultExpanded: true, Children: []nui.TreeNode{{ID: "lazy", Label: "Lazy", Lazy: true, DefaultExpanded: true}}}})
	var ticket nui.TreeTicket
	loads := 0
	o := nui.TreeOptions{OnLoad: func(_ string, v nui.TreeTicket) { ticket = v; loads++ }}
	tt := treeTester(&s, &o)
	old := ticket
	s.SetExpanded("p", false)
	s.SetExpanded("p", true)
	tt.Frame()
	if loads != 2 || s.CompleteLoad(old, nil, nil) {
		t.Fatal("ancestor close/reopen accepted stale ticket")
	}
	if !s.CompleteLoad(ticket, nil, errors.New("offline")) {
		t.Fatal("load error rejected")
	}
	tt.Frame()
	click(t, tt, "Retry Lazy")
	if loads != 3 || s.Error("lazy") != "" {
		t.Fatalf("retry loads=%d error=%s", loads, s.Error("lazy"))
	}
	s.Close()
	if s.CompleteLoad(ticket, nil, nil) {
		t.Fatal("disposed ticket accepted")
	}
	tt.Frame()
	if !s.CompleteLoad(ticket, []nui.TreeNode{{ID: "leaf", Label: "Loaded"}}, nil) {
		t.Fatal("fresh request rejected")
	}
	tt.Frame()
	if !tt.HasText("Loaded") {
		t.Fatal("loaded rows not indexed")
	}
	leading := 0
	o.Style = func(slot nui.Slot, _ ui.Element) {
		if slot == nui.Leading {
			leading++
		}
	}
	s.SetNodes([]nui.TreeNode{{ID: "empty", Label: "Empty branch", Lazy: true, DefaultExpanded: true}})
	tt.Frame()
	if leading == 0 {
		t.Fatal("unresolved branch lost its folder icon")
	}
	if !s.CompleteLoad(ticket, nil, nil) {
		t.Fatal("empty result rejected")
	}
	leading = 0
	tt.Frame()
	if leading != 0 || !s.Outline.Open.Has("empty") {
		t.Fatal("empty branch icons or expansion state")
	}
}

func TestTreeRTLHiddenRowsAndInheritedDisabled(t *testing.T) {
	var s nui.TreeState
	s.SetNodes([]nui.TreeNode{
		{ID: "p", Label: "Parent", Children: []nui.TreeNode{{ID: "d", Label: "Disabled child", Disabled: true}}},
		{ID: "q", Label: "Other", Children: []nui.TreeNode{{ID: "c", Label: "Child"}}},
	})
	disabled := false
	accent := ui.RGB(126, 34, 206)
	tt := ui.NewTester(func(c *ui.Context) {
		theme := nui.App(c, nui.AppConfig{})
		theme.InvertedBackground, theme.HighContrast = accent, true
		ui.Column(c).Direction(ui.RightToLeft).Disabled(disabled).Children(func() {
			nui.FormField(c, theme, nui.FormFieldOptions{Label: "Files"}, func(ft nui.Theme) {
				nui.Tree(c, ft, &s, nui.TreeOptions{Color: nui.Neutral, ExpandOnClick: nui.Set(false)}).Width(360)
			})
		})
	}, 400, 400)
	click(t, tt, "Parent")
	if s.Outline.Open.Has("p") {
		t.Fatal("ExpandOnClick false ignored")
	}
	tt.Key(0, ui.KeyLeft)
	if !s.Outline.Open.Has("p") {
		t.Fatal("RTL expand")
	}
	tt.Key(0, ui.KeyLeft)
	if s.Active != "p" {
		t.Fatal("entering disabled children escaped to a different branch")
	}
	if !tt.Focused("Files") {
		t.Fatal("tree did not inherit its field name")
	}
	tt.Advance(200 * time.Millisecond) // the colour transition
	r := bounds(t, tt, "Parent")
	if countWhere(tt.Image(), r, func(v color.RGBA) bool { return v == rgba(accent) }) == 0 {
		t.Fatalf("neutral tree focus missing in %v", r)
	}
	// Same-size external changes must invalidate the visible index too.
	s.Outline.Open.Remove("p")
	s.Outline.Open.Add("q")
	tt.Frame()
	if tt.HasText("Disabled child") || !tt.HasText("Child") {
		t.Fatal("external expansion not reflected")
	}
	disabled = true
	tt.Frame()
	click(t, tt, "Other")
	tt.Key(0, ui.KeySpace)
	treeChosen(t, &s, "p")
}

func TestTreeVirtualHighlightSurvivesUnmount(t *testing.T) {
	var s nui.TreeState
	s.SetNodes([]nui.TreeNode{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}})
	show := true
	tt := ui.NewTester(func(c *ui.Context) {
		theme := nui.App(c, nui.AppConfig{})
		if show {
			nui.Tree(c.Key("files"), theme, &s, nui.TreeOptions{Label: "Files"}).Width(360)
		}
	}, 400, 400)
	click(t, tt, "Beta")
	show = false
	tt.Frame()
	tt.Frame()
	show = true
	tt.Frame()
	tt.Frame()
	treeChosen(t, &s, "b")
	if s.Active != "b" {
		t.Fatal("unmount lost highlight")
	}
}

func TestTreeSelectAllOverlappingBranchesAndDisabledBoundary(t *testing.T) {
	var s nui.TreeState
	s.SetNodes([]nui.TreeNode{{ID: "root", Label: "Root", DefaultExpanded: true, Children: []nui.TreeNode{
		{ID: "branch", Label: "Branch", DefaultExpanded: true, Children: []nui.TreeNode{{ID: "leaf", Label: "Leaf"}}},
		{ID: "disabled", Label: "Disabled", Disabled: true, DefaultExpanded: true, Children: []nui.TreeNode{{ID: "enabled", Label: "Enabled child"}}},
	}}})
	changes := 0
	o := nui.TreeOptions{Multiple: true, PropagateSelect: true, OnChange: func() { changes++ }}
	tt := treeTester(&s, &o)
	tt.Key(0, ui.KeyTab)
	tt.Key(ui.Ctrl, ui.KeyA)
	treeChosen(t, &s, "root", "branch", "leaf", "enabled")
	tt.Key(ui.Ctrl, ui.KeyA)
	if changes != 1 {
		t.Fatalf("select all callbacks %d", changes)
	}
}

func TestTreeNestedGuidesAndModeSwitch(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		for _, dark := range []bool{false, true} {
			t.Run(fmt.Sprintf("rtl=%v/dark=%v", rtl, dark), func(t *testing.T) {
				var s nui.TreeState
				s.SetNodes([]nui.TreeNode{
					{ID: "root", Label: "Root", DefaultExpanded: true, Children: []nui.TreeNode{
						{ID: "branch", Label: "Branch", DefaultExpanded: true, Children: []nui.TreeNode{{ID: "deep", Label: "Deep file"}}},
						{ID: "sibling", Label: "Sibling"},
					}},
					{ID: "tail", Label: "Tail"},
				})
				marker := ui.RGB(255, 0, 255)
				o := nui.TreeOptions{Label: "Files", UI: nui.Styles{nui.Indicator: {BorderColor: nui.Set(marker)}}, Build: func(c *ui.Context, _ nui.Theme, item nui.TreeItemState) {
					ui.Text(c, "Text: "+item.Label).SingleLine().Grow(1).MinWidth(0)
				}}
				theme := nui.Light()
				if dark {
					theme = nui.Dark()
				}
				theme.TextScale = 1.5
				tt := ui.NewTester(func(c *ui.Context) {
					th := nui.App(c, nui.AppConfig{Mode: nui.LightMode, Light: theme})
					direction := ui.LeftToRight
					if rtl {
						direction = ui.RightToLeft
					}
					ui.Column(c).Direction(direction).Children(func() { nui.Tree(c.Key("files"), th, &s, o).Width(360) })
				}, 400, 400)
				click(t, tt, "Deep file")
				tt.Move(390, 390)
				deep := bounds(t, tt, "Text: Deep file")
				columns := treeGuideColumns(tt.Image(), int(deep.Y+deep.H/2), marker)
				if len(columns) != 2 {
					t.Fatalf("nested leaf guide columns %v", columns)
				}
				sibling := bounds(t, tt, "Text: Sibling")
				if got := treeGuideColumns(tt.Image(), int(sibling.Y+sibling.H/2), marker); len(got) != 1 {
					t.Fatalf("sibling guides %v", got)
				}
				tail := bounds(t, tt, "Text: Tail")
				if got := treeGuideColumns(tt.Image(), int(tail.Y+tail.H/2), marker); len(got) != 0 {
					t.Fatalf("guide leaked into next root: %v", got)
				}
				if !rtl && float32(columns[1]) >= deep.X || rtl && float32(columns[0]) <= deep.X+deep.W {
					t.Fatal("guides not on logical start side")
				}
				tt.ClickAt(float32(columns[0]), deep.Y+deep.H/2)
				treeChosen(t, &s, "deep") // Nested ancestor gutters are outside the row's hit area.
				o.Nested = nui.Set(false)
				tt.Frame()
				tt.Advance(200 * time.Millisecond) // the colour transition
				flat := bounds(t, tt, "Text: Deep file")
				if deep != flat {
					t.Fatalf("content moved on mode switch: nested=%v flat=%v", deep, flat)
				}
				if got := treeGuideColumns(tt.Image(), int(flat.Y+flat.H/2), marker); len(got) != 0 {
					t.Fatal("flat mode retained guides")
				}
				if got := tt.Image().RGBAAt(columns[0], int(flat.Y+flat.H/2)); got != rgba(theme.Elevated) {
					t.Fatalf("flat selection does not cover gutter: %v", got)
				}
				if !tt.Focused("Files") || s.Active != "deep" || s.Outline.Open.Len() != 2 {
					t.Fatal("mode switch lost tree state or focus")
				}
				treeChosen(t, &s, "deep")
				tt.ClickAt(float32(columns[0]), flat.Y+flat.H/2)
				treeChosen(t, &s) // Flat rows include the same gutter in their hit area.
				o.Nested = nui.Set(true)
				o.UI[nui.Indicator] = nui.PartStyle{BorderColor: nui.Set(marker), BorderWidth: nui.Set(float32(0))}
				tt.Frame()
				if got := treeGuideColumns(tt.Image(), int(deep.Y+deep.H/2), marker); len(got) != 0 {
					t.Fatal("explicit zero guide width ignored")
				}
			})
		}
	}
}

func treeGuideColumns(im *image.RGBA, y int, marker ui.Color) []int {
	var columns []int
	for x := im.Bounds().Min.X; x < im.Bounds().Max.X; x++ {
		if im.RGBAAt(x, y) == rgba(marker) {
			columns = append(columns, x)
		}
	}
	return columns
}

func TestTreeNestedGuidesWithOffscreenAncestors(t *testing.T) {
	children := make([]nui.TreeNode, 10000)
	for i := range children {
		children[i] = nui.TreeNode{ID: fmt.Sprint(i), Label: fmt.Sprintf("File %d", i)}
	}
	var s nui.TreeState
	s.SetNodes([]nui.TreeNode{{ID: "root", Label: "Root", DefaultExpanded: true, Children: children}})
	marker := ui.RGB(255, 0, 255)
	o := nui.TreeOptions{Label: "Files", Height: 200, UI: nui.Styles{nui.Indicator: {BorderColor: nui.Set(marker)}}}
	tt := treeTester(&s, &o)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeySpace)
	tt.Move(390, 390)
	r := bounds(t, tt, "File 9999")
	if got := treeGuideColumns(tt.Image(), int(r.Y+r.H/2), marker); len(got) != 1 {
		t.Fatalf("offscreen ancestor guide: %v", got)
	}
	if s.RowBuilds > 24 {
		t.Fatalf("nested built %d rows", s.RowBuilds)
	}
	first, last := s.Outline.List.Visible()
	o.Nested = nui.Set(false)
	tt.Frame()
	nextFirst, nextLast := s.Outline.List.Visible()
	if first != nextFirst || last != nextLast || bounds(t, tt, "File 9999").Y != r.Y {
		t.Fatal("mode switch lost scroll position")
	}
	treeChosen(t, &s, "9999")
	if !tt.Focused("Files") {
		t.Fatal("mode switch lost focus")
	}
}

func TestTreeAdjacentSelectionSurfaceGap(t *testing.T) {
	for _, nested := range []bool{false, true} {
		for _, dark := range []bool{false, true} {
			for _, size := range []nui.Size{nui.XS, nui.SM, nui.MD, nui.LG, nui.XL} {
				t.Run(fmt.Sprintf("nested=%v/dark=%v/size=%d", nested, dark, size), func(t *testing.T) {
					var s nui.TreeState
					s.SetNodes([]nui.TreeNode{{ID: "root", Label: "Root", DefaultExpanded: true, Children: []nui.TreeNode{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}, {ID: "c", Label: "Charlie"}}}})
					s.Selection.Add("a")
					s.Selection.Add("b")
					theme := nui.Light()
					if dark {
						theme = nui.Dark()
					}
					marker := ui.RGB(255, 0, 255)
					changes := 0
					tt := ui.NewTester(func(c *ui.Context) {
						th := nui.App(c, nui.AppConfig{Mode: nui.LightMode, Light: theme})
						nui.Tree(c, th, &s, nui.TreeOptions{Label: "Files", Size: size, Multiple: true, Nested: nui.Set(nested), OnChange: func() { changes++ }, UI: nui.Styles{nui.Indicator: {BorderColor: nui.Set(marker)}}}).Width(360)
					}, 400, 400)
					a, b := bounds(t, tt, "Alpha"), bounds(t, tt, "Beta")
					wantHeight := []float32{24, 28, 32, 36, 40}[int(size-nui.XS)]
					if a.H != wantHeight || b.Y != a.Y+a.H {
						t.Fatalf("gap changed row layout: a=%v b=%v", a, b)
					}
					x, y := int(a.X+a.W-24), int(b.Y)
					for _, offset := range []int{-1, 0} {
						if got := tt.Image().RGBAAt(x, y+offset); got != rgba(theme.Background) {
							t.Fatalf("adjacent surfaces touch at offset %d: %v", offset, got)
						}
					}
					for _, offset := range []int{-2, 1} {
						if got := tt.Image().RGBAAt(x, y+offset); got != rgba(theme.Elevated) {
							t.Fatalf("selection missing at offset %d: %v", offset, got)
						}
					}
					if nested {
						for _, offset := range []int{-1, 0} {
							if got := treeGuideColumns(tt.Image(), y+offset, marker); len(got) != 1 {
								t.Fatalf("surface gap interrupted guide: %v", got)
							}
						}
					}
					// The visually empty bottom pixel still belongs to Alpha.
					tt.ClickAt(float32(x), b.Y-.5)
					treeChosen(t, &s, "b")
					if changes != 1 {
						t.Fatalf("gap click notified %d times", changes)
					}
					charlie := bounds(t, tt, "Charlie")
					tt.Move(float32(x), charlie.Y+charlie.H/2)
					tt.Advance(200 * time.Millisecond) // the colour transition
					if got := tt.Image().RGBAAt(x, int(charlie.Y)); got != rgba(theme.Background) {
						t.Fatalf("hover filled top inset: %v", got)
					}
					if got := tt.Image().RGBAAt(x, int(charlie.Y)+1); got == rgba(theme.Background) {
						t.Fatal("hover surface missing")
					}
				})
			}
		}
	}
}

func TestTreeSummaryModesWithCustomParts(t *testing.T) {
	for _, part := range []string{"content", "leading", "trailing"} {
		for _, multiple := range []bool{false, true} {
			t.Run(fmt.Sprintf("Part=%s/UnlinkedMultiple=%v", part, multiple), func(t *testing.T) {
				var state nui.TreeState
				state.SetNodes([]nui.TreeNode{{ID: "root", Label: "Root", Children: []nui.TreeNode{
					{ID: "a", Label: "A"}, {ID: "b", Label: "B"},
					{ID: "disabled", Disabled: true, Children: []nui.TreeNode{{ID: "hidden", Label: "Hidden"}}},
				}}})
				state.Selection.Add("a")
				partial, changes := false, 0
				build := func(c *ui.Context, _ nui.Theme, item nui.TreeItemState) {
					if item.ID == "root" {
						partial = item.Indeterminate
					}
					ui.Text(c.Key("custom"), item.Label)
				}
				o := nui.TreeOptions{Multiple: true, BubbleSelect: true, OnChange: func() { changes++ }}
				switch part {
				case "content":
					o.Build = build
				case "leading":
					o.BuildLeading = build
				case "trailing":
					o.BuildTrailing = build
				}
				tt := ui.NewTester(func(c *ui.Context) {
					nui.Tree(c.Key("tree"), nui.App(c, nui.AppConfig{DisableAnimations: true}), &state, o).Width(300)
				}, 500, 400)
				if !partial {
					t.Fatal("linked root should be mixed")
				}
				o.Multiple, o.BubbleSelect = multiple, false
				tt.Frame()
				if partial {
					t.Fatal("unlinked custom part observed a stale mixed state")
				}
				state.Selection.Clear()
				state.Selection.Add("b")
				state.SetNodes([]nui.TreeNode{{ID: "root", Label: "Changed", Children: []nui.TreeNode{
					{ID: "b", Label: "B"}, {ID: "disabled", Disabled: true, Children: []nui.TreeNode{{ID: "hidden", Label: "Hidden"}}},
				}}})
				tt.Frame()
				o.Multiple, o.BubbleSelect = true, true
				tt.Frame()
				if partial || changes != 0 {
					t.Fatalf("re-entry ignored current data/disabled descendants: mixed=%v changes=%d", partial, changes)
				}
				state.Selection.Clear()
				state.Selection.Add("root")
				o.BubbleSelect, o.PropagateSelect = false, true
				tt.Frame()
				if !partial || changes != 0 {
					t.Fatal("propagation did not recompute its own summary")
				}
			})
		}
	}
}
