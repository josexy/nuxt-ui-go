package nui_test

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type tableFile struct {
	ID, Name, Modified string
	Size               int
}

var tableFiles = []tableFile{{"a", "Alpha", "Mon", 3}, {"b", "Beta", "Tue", 2}, {"c", "Gamma", "Wed", 1}}

func tableFileID(f tableFile) string { return f.ID }

type tableCounts struct{ change, sort, activate int }

// tableHarness is a Table of tableFiles named "Files", whose items,
// selection, cursor, sort and layout are the app's signals, and whose
// options follow label and the theme mode.
type tableHarness struct {
	*ui.Tester
	t         *testing.T
	items     *ui.Signal[[]tableFile]
	selected  *ui.Set[string]
	active    *ui.Signal[string]
	sort      *ui.Signal[ui.SortOrder]
	layout    *ui.Signal[ui.TableLayout]
	label     *ui.Signal[string]
	dark      *ui.Signal[bool]
	counts    tableCounts
	activated []string
}

func newTableHarness(t *testing.T) *tableHarness {
	h := &tableHarness{t: t, items: ui.NewSignalFunc(slices.Clone(tableFiles), slices.Equal), selected: ui.NewSet[string](),
		active: ui.NewSignal(""), sort: ui.NewSignal(ui.SortOrder{}), layout: ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal),
		label: ui.NewSignal("Files"), dark: ui.NewSignal(false)}
	columns := []nui.TableColumn[tableFile]{
		{ID: "name", Title: "Name", Width: 160, MinWidth: 40, Value: func(f tableFile) string { return f.Name }},
		{ID: "size", Title: "Size", Width: 100, Value: func(f tableFile) string { return strings.Repeat("■", f.Size) }, Compare: func(a, b tableFile) int { return cmp.Compare(a.Size, b.Size) }},
		{ID: "modified", Title: "Modified", Width: 120, Value: func(f tableFile) string { return f.Modified }},
		{ID: "lock", Title: "Lock", Width: 70, Fixed: true, Value: func(tableFile) string { return "no" }},
	}
	h.Tester = tester(t, func() {
		th := nui.App(func() nui.AppConfig {
			mode := nui.LightMode
			if h.dark.Get() {
				mode = nui.DarkMode
			}
			return nui.AppConfig{Mode: mode}
		})
		nui.Table(th, h.items, tableFileID, columns, func() nui.TableOptions {
			return nui.TableOptions{
				Label: h.label.Get(), Selected: h.selected, Active: h.active, Sort: h.sort, Columns: h.layout,
				OnChange:     func() { h.counts.change++ },
				OnSortChange: func([]ui.SortOrder) { h.counts.sort++ },
				OnActivate:   func(id string) { h.counts.activate++; h.activated = append(h.activated, id) },
			}
		})
	}, 700, 360)
	return h
}

// header is the box of a column's header, as assistive technology sees it.
func (h *tableHarness) header(title string) ui.Rect {
	h.t.Helper()
	return columnHeader(h.t, h.Tester, title)
}

func columnHeader(t *testing.T, tt *ui.Tester, title string) ui.Rect {
	t.Helper()
	for _, info := range tt.AccessAll() {
		if info.Role == ui.RoleColumnHeader && strings.HasPrefix(info.Name, title) {
			return info.Bounds
		}
	}
	t.Fatalf("no %q header among %v", title, accessNames(tt.AccessAll()))
	return ui.Rect{}
}

func accessNames(all []ui.AccessInfo) []string {
	out := make([]string, 0, len(all))
	for _, info := range all {
		out = append(out, fmt.Sprintf("%v:%s", info.Role, info.Name))
	}
	return out
}

func (h *tableHarness) expect(step string, want tableCounts) {
	h.t.Helper()
	if h.counts != want {
		h.t.Fatalf("%s: callbacks %+v, want %+v (layout %+v)", step, h.counts, want, h.layout.Peek())
	}
}

// drag presses at x, moves through the offsets and lets go at the last.
func (h *tableHarness) drag(x, y float32, offsets ...float32) {
	h.PressButton(ui.Point{X: x, Y: y}, 0, 1)
	for _, d := range offsets {
		h.MoveTo(ui.Point{X: x + d, Y: y})
	}
	h.ReleaseButton(ui.Point{X: x + offsets[len(offsets)-1], Y: y}, 0)
}

func (h *tableHarness) clickAt(x, y float32) { h.ClickAt(ui.Point{X: x, Y: y}) }

func (h *tableHarness) order() []string {
	if order := h.layout.Peek().Order; len(order) > 0 {
		return order
	}
	return []string{"name", "size", "modified", "lock"}
}

// rowOrder is the keys of the rows in the order they show.
func (h *tableHarness) rowOrder() []string {
	h.t.Helper()
	var ids []string
	byName := map[string]string{"Alpha": "a", "Beta": "b", "Gamma": "c"}
	for _, info := range h.AccessAll() {
		if id, ok := byName[info.Name]; ok && info.Role == ui.RoleRow {
			ids = append(ids, id)
		}
	}
	return ids
}

// Scenarios "Resize a column", "Reorder columns", "Drag that ends where it
// started", "Fit a column to its cells", "Fixed column", and "Sort by a
// header": later option and theme changes call neither again.
func TestTableColumnGesturesReportOneChangeEach(t *testing.T) {
	h := newTableHarness(t)
	h.Frame()
	h.expect("first frames", tableCounts{})

	name := h.header("Name")
	y := name.Y + name.H/2
	edge := name.X + name.W - 2
	h.PressButton(ui.Point{X: edge, Y: y}, 0, 1)
	h.MoveTo(ui.Point{X: edge + 30, Y: y})
	h.MoveTo(ui.Point{X: edge + 60, Y: y})
	h.expect("resizing, held", tableCounts{})
	h.ReleaseButton(ui.Point{X: edge + 60, Y: y}, 0)
	h.expect("resized", tableCounts{change: 1})
	if w := h.layout.Peek().Widths["name"]; w != 220 {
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
	h.clickAt(size.X+20, y)
	h.expect("sorted by a click", tableCounts{change: 3, sort: 1})
	h.label.Set("Renamed files")
	h.dark.Set(true)
	for range 3 {
		h.Frame()
	}
	h.expect("new options and theme after sorting", tableCounts{change: 3, sort: 1})

	// A double click on Name's edge fits it to its cells.
	name = h.header("Name")
	edge = name.X + name.W - 2
	h.clickAt(edge, y)
	h.ClickCount(ui.Point{X: edge, Y: y}, 2)
	h.expect("fitted", tableCounts{change: 4, sort: 1})
	if w := h.layout.Peek().Widths["name"]; w >= 220 || w <= 0 {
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
	clean(t, h.Tester)
}

// Scenarios "Sort after choosing a row", "Chosen record removed" and
// "Double-click activation".
func TestTableActiveRowFollowsItsRecord(t *testing.T) {
	h := newTableHarness(t)
	click(t, h.Tester, "Beta")
	h.expect("choosing Beta", tableCounts{change: 1})
	size := h.header("Size")
	h.clickAt(size.X+20, size.Y+size.H/2)
	if got := h.rowOrder(); !slices.Equal(got, []string{"c", "b", "a"}) {
		t.Fatalf("sorted order %q", got)
	}
	h.Key(0, ui.KeyEnter)
	if h.counts.activate != 1 || !slices.Equal(h.activated, []string{"b"}) {
		t.Fatalf("Enter after sorting activated %q", h.activated)
	}

	// A record that moves: Alpha goes from last to first.
	click(t, h.Tester, "Alpha")
	h.clickAt(size.X+20, size.Y+size.H/2)
	if got := h.rowOrder(); got[0] != "a" {
		t.Fatalf("descending order %q", got)
	}
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(h.activated, []string{"b", "a"}) {
		t.Fatalf("Enter after re-sorting activated %q", h.activated)
	}

	// The chosen record leaves: nothing is active.
	click(t, h.Tester, "Beta")
	h.items.Set([]tableFile{tableFiles[0], tableFiles[2]})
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
	h.clickAt(alpha.X+alpha.W/2, alpha.Y+alpha.H/2)
	h.ClickCount(ui.Point{X: alpha.X + alpha.W/2, Y: alpha.Y + alpha.H/2}, 2)
	if !slices.Equal(h.activated, []string{"b", "a", "a"}) {
		t.Fatalf("double click activated %q", h.activated)
	}
	clean(t, h.Tester)
}

// Scenario "App writes are silent": the app's rows, selection, cursor,
// sort and layout show, and call no callback.
func TestTableAppWritesAreSilent(t *testing.T) {
	h := newTableHarness(t)
	h.Frame()
	h.items.Set(append(slices.Clone(tableFiles), tableFile{"d", "Delta", "Thu", 4}))
	h.selected.Replace("c")
	h.active.Set("c")
	h.sort.Set(ui.SortOrder{Column: "size", Descending: true})
	h.layout.Set(ui.TableLayout{Order: []string{"size", "name", "modified", "lock"}, Widths: map[string]float32{"name": 200}})
	for range 3 {
		h.Frame()
	}
	h.expect("the app's writes", tableCounts{})
	byName := map[string]string{"Alpha": "a", "Beta": "b", "Gamma": "c", "Delta": "d"}
	var order []string
	for _, info := range h.AccessAll() {
		if id, ok := byName[info.Name]; ok && info.Role == ui.RoleRow {
			order = append(order, id)
		}
	}
	if !slices.Equal(order, []string{"d", "a", "b", "c"}) {
		t.Fatalf("rows %q, want the app's sort by size, descending", order)
	}
	if size, name := h.header("Size"), h.header("Name"); size.X >= name.X || name.W != 200 {
		t.Fatalf("the app's layout: Size at %v, Name %v", size, name)
	}
	if info, _ := h.AccessByRole(ui.RoleRow, "Gamma"); !info.Selected {
		t.Fatal("the app's selection did not show")
	}
	// Enter activates the app's cursor.
	if err := h.Focus("Gamma"); err != nil {
		t.Fatal(err)
	}
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(h.activated, []string{"c"}) {
		t.Fatalf("Enter on the app's cursor activated %q", h.activated)
	}
	h.expect("Enter", tableCounts{activate: 1})
	clean(t, h.Tester)
}

// Scenario "Move the cursor without changing the selection".
func TestTableCursorChangeKeepsSelection(t *testing.T) {
	h := newTableHarness(t)
	h.selected.Replace("a")
	h.active.Set("a")
	h.Frame()
	if err := h.Focus("Alpha"); err != nil {
		t.Fatal(err)
	}
	h.expect("focused", tableCounts{})
	h.Key(ui.Ctrl, ui.KeyDown)
	if h.active.Peek() != "b" || h.selected.PeekLen() != 1 || !h.selected.PeekHas("a") || h.counts != (tableCounts{change: 1}) {
		t.Fatalf("cursor %q, selected a=%v of %d, callbacks %+v", h.active.Peek(), h.selected.PeekHas("a"), h.selected.PeekLen(), h.counts)
	}
	clean(t, h.Tester)
}

func TestTableRowClickTogglesAreOptIn(t *testing.T) {
	for _, tc := range []struct {
		name      string
		configure func(*ui.TableElement[tableFile, string])
		second    string
		again     string
		outside   string
	}{
		{"default", nil, "b", "a", "c"},
		{"whole row", func(table *ui.TableElement[tableFile, string]) { table.Toggles() }, "ab", "b", "bc"},
		{"left edge", func(table *ui.TableElement[tableFile, string]) {
			table.ToggleAt(func(_ tableFile, at ui.Point) bool { return at.X < 28 })
		}, "ab", "b", "c"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			selected, active := ui.NewSet[string](), ui.NewSignal("")
			changes := 0
			tt := tester(t, func() {
				columns := []nui.TableColumn[tableFile]{{ID: "name", Title: "Name", Width: 240, Value: func(f tableFile) string { return f.Name }}}
				table := nui.Table(nui.App(nui.AppConfig{}), tableFiles, tableFileID, columns, nui.TableOptions{
					Label: "Files", Selected: selected, Active: active, OnChange: func() { changes++ },
				})
				if tc.configure != nil {
					tc.configure(table.Table)
				}
			}, 360, 340)
			defer clean(t, tt)
			press := func(file tableFile, x float32, want string) {
				t.Helper()
				row := fullyVisibleBounds(t, tt, ui.RoleRow, file.Name)
				before := changes
				tt.ClickAt(ui.Point{X: row.X + x, Y: row.Center().Y})
				if got := strings.Join(chosen(selected), ""); got != want || active.Peek() != file.ID || changes != before+1 {
					t.Fatalf("click %s at %g: selected %q, active %q, changes %d, want %q, %q, 1", file.Name, x, got, active.Peek(), changes-before, want, file.ID)
				}
			}
			press(tableFiles[0], 10, "a")
			press(tableFiles[1], 10, tc.second)
			press(tableFiles[0], 10, tc.again)
			press(tableFiles[2], 90, tc.outside)
			tt.HoldModifiers(ui.Shift)
			press(tableFiles[0], 10, "abc")
			tt.HoldModifiers(0)
		})
	}
}

func TestTableRowHoverKeepsSelection(t *testing.T) {
	h := newTableHarness(t)
	defer clean(t, h.Tester)
	tk := nui.Light()
	r := popupBounds(t, h.Tester, ui.RoleRow, "Beta")
	p := ui.Point{X: r.X + 120, Y: r.Center().Y}
	idle := pixel(h.Tester, p)
	h.MoveTo(r.Center())
	if got, want := pixel(h.Tester, p), over(tk.Elevated.Alpha(.5), tk.Background); !near(got, rgba(want), 2) {
		t.Errorf("row hover %v, want %v", got, want)
	}
	h.MoveTo(ui.Point{X: 500, Y: 280})
	if pixel(h.Tester, p) != idle || h.selected.PeekLen() != 0 || h.counts != (tableCounts{}) {
		t.Fatal("hover did not restore the row or changed selection")
	}
	h.selected.Replace("b")
	h.Frame()
	for _, focused := range []bool{false, true} {
		if focused {
			if err := h.Focus("Beta"); err != nil {
				t.Fatal(err)
			}
		}
		selected := pixel(h.Tester, p)
		h.MoveTo(p)
		if got := pixel(h.Tester, p); got != selected || got == idle {
			t.Errorf("focused=%v: hover changed selection color from %v to %v", focused, selected, got)
		}
		h.MoveTo(ui.Point{X: 500, Y: 280})
	}
}

// The cursor follows its record, numeric zero included, as the app's
// items move under it, and nothing is active once it leaves.
func TestTableCursorSurvivesMovedItems(t *testing.T) {
	items := ui.NewSignalFunc([]int{0, 1, 2}, slices.Equal)
	var activated []int
	tt := tester(t, func() {
		nui.Table(nui.App(nui.AppConfig{DisableAnimations: true}), items, func(v int) int { return v },
			[]nui.TableColumn[int]{{ID: "id", Title: "ID", Value: func(v int) string { return fmt.Sprintf("Record %d", v) }}},
			nui.KeyedTableOptions[int]{OnActivate: func(id int) { activated = append(activated, id) }}).Style(s.Width(200))
	}, 300, 350)
	click(t, tt, "Record 0")
	items.Set([]int{0, 2, 1})
	items.Set([]int{2, 1, 0})
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	items.Set([]int{2, 1})
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(activated, []int{0}) {
		t.Fatalf("the cursor activated %v", activated)
	}
	clean(t, tt)
}

// Scenario "Rows appended": the chosen, focused row stays so, and no row
// already shown is made anew.
func TestTableRowsAppended(t *testing.T) {
	items := ui.NewSignalFunc(pageRows(20, false), slices.Equal)
	selected := ui.NewSet[string]()
	tt := tester(t, func() {
		nui.Table(nui.App(nui.AppConfig{DisableAnimations: true}), items, pageRowID, pageColumns, nui.TableOptions{Label: "Rows", Selected: selected})
	}, 500, 400)
	click(t, tt, "Row 01")
	if !selected.PeekHas("1") {
		t.Fatal("the click chose nothing")
	}
	made := tt.Stats().Made
	items.Set(append(slices.Clone(items.Peek()), pageRows(40, false)[20:]...))
	tt.Frame()
	if n := tt.Stats().Made - made; n != 0 {
		t.Errorf("appending made %d elements", n)
	}
	if info, _ := tt.AccessByRole(ui.RoleRow, "Row 01"); !info.Selected || !selected.PeekHas("1") {
		t.Fatal("appending lost the chosen row")
	}
	if !tt.Focused("Row 01") {
		t.Fatal("appending lost the focus")
	}
	clean(t, tt)
}

// Scenario "Duplicate keys": a repeated key panics naming it, and an empty
// string key is refused the same way.
func TestTableDuplicateKeys(t *testing.T) {
	for _, tc := range []struct {
		items []pageRow
		want  string
	}{
		{[]pageRow{{"a", "A"}, {"a", "B"}}, `duplicate Table row ID a`},
		{[]pageRow{{"", "A"}}, `non-empty IDs`},
	} {
		func() {
			defer func() {
				if r := fmt.Sprint(recover()); !strings.Contains(r, tc.want) {
					t.Fatalf("%v: panicked with %q, want %q", tc.items, r, tc.want)
				}
			}()
			tt := ui.NewTester(func() {
				nui.Table(nui.App(nui.AppConfig{}), tc.items, pageRowID, pageColumns, nui.TableOptions{})
			}, 300, 300)
			tt.Close()
		}()
	}
}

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

// pageTable is a Table named "Rows" of the app's items, whose RowHeight
// and label follow signals, counting EndReached calls.
type pageTable struct {
	*ui.Tester
	t         *testing.T
	items     *ui.Signal[[]pageRow]
	rowHeight *ui.Signal[float32]
	label     *ui.Signal[string]
	selected  *ui.Set[string]
	element   *nui.TableElement[pageRow, string]
	calls     []int
	counts    tableCounts
}

// newPageTable shows rows with RowHeight rowHeight; height 0 keeps
// Table's default. With loadMore, it counts EndReached calls with NearEnd
// 5.
func newPageTable(t *testing.T, rows []pageRow, height, rowHeight float32, loadMore bool) *pageTable {
	h := &pageTable{t: t, items: ui.NewSignalFunc(rows, slices.Equal), rowHeight: ui.NewSignal(rowHeight), label: ui.NewSignal("Rows"), selected: ui.NewSet[string]()}
	h.Tester = tester(t, func() {
		th := nui.App(nui.AppConfig{})
		h.element = nui.Table(th, h.items, pageRowID, pageColumns, func() nui.TableOptions {
			o := nui.TableOptions{
				Label: "Rows", Caption: h.label.Get(), Height: height, RowHeight: h.rowHeight.Get(), Selected: h.selected,
				OnChange:     func() { h.counts.change++ },
				OnSortChange: func([]ui.SortOrder) { h.counts.sort++ },
				OnActivate:   func(string) { h.counts.activate++ },
			}
			if loadMore {
				o.NearEnd = 5
				o.EndReached = func(last int) { h.calls = append(h.calls, last) }
			}
			return o
		})
	}, 500, 400)
	h.Frame()
	return h
}

func (h *pageTable) box() ui.Rect {
	h.t.Helper()
	info, ok := h.AccessByRole(ui.RoleTable, "Rows")
	if !ok {
		h.t.Fatalf("no Rows table among %v", accessNames(h.AccessAll()))
	}
	return info.Bounds
}

func (h *pageTable) header() ui.Rect { h.t.Helper(); return columnHeader(h.t, h.Tester, "Name") }

// rows are the body rows the table made, in order, including those made
// past its bottom edge.
func (h *pageTable) rows() []ui.AccessInfo {
	var rows []ui.AccessInfo
	for _, info := range h.AccessAll() {
		if info.Role == ui.RoleRow && strings.HasPrefix(info.Name, "Row ") {
			rows = append(rows, info)
		}
	}
	if len(rows) == 0 {
		h.t.Fatalf("no body rows among %v", accessNames(h.AccessAll()))
	}
	return rows
}

// visible includes partly clipped edge rows, but not zero-area overscan.
func (h *pageTable) visible() []ui.AccessInfo {
	box := h.box()
	var rows []ui.AccessInfo
	for _, r := range h.rows() {
		if !r.Offscreen && !r.Bounds.Intersect(box).Empty() {
			rows = append(rows, r)
		}
	}
	return rows
}

// Measure layout even at clipped edges. Interior rows must show in full.
func (h *pageTable) checkRowGeometry(height float32) {
	h.t.Helper()
	visible := h.visible()
	if len(visible) < 4 {
		h.t.Fatalf("only %d visible rows: need at least two complete interior rows", len(visible))
	}
	for i, row := range visible {
		box := row.UnclippedBounds
		if box.H != height || i > 0 && i < len(visible)-1 && row.Bounds.H != height {
			h.t.Fatalf("%s height: layout %v, visible %v, want %v", row.Name, box.H, row.Bounds.H, height)
		}
		if i > 0 && box.Y-visible[i-1].UnclippedBounds.Y != height {
			h.t.Fatalf("row spacing: %s follows %s by %v, want %v", row.Name, visible[i-1].Name, box.Y-visible[i-1].UnclippedBounds.Y, height)
		}
	}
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
// index last is in view. Each new EndReached call, which MyGo makes once
// the frame is laid out, must name the last row in view in that frame.
func (h *pageTable) scrollDown(last int) {
	h.t.Helper()
	box := h.box()
	for range 100 {
		if h.lastVisible() == last {
			return
		}
		before := len(h.calls)
		h.Scroll(ui.Point{X: box.X + box.W/2, Y: box.Y + box.H/2}, 0, 100)
		// The call comes after the frame that laid the rows out.
		h.Frame()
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

// Scenarios "Denser rows", "Taller rows", "Default height" and "Header
// with a fixed row height".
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
			if want != 32 {
				t.Fatalf("the default row is %v high, want 32", want)
			}
		}
		h.checkRowGeometry(want)
		// The cell holds its text in the middle of the row.
		text, ok := h.Find(rows[0].Name)
		if !ok {
			t.Fatalf("RowHeight %v: no %s text", height, rows[0].Name)
		}
		if d := (text.Y + text.H/2) - (rows[0].Bounds.Y + rows[0].Bounds.H/2); d < -1 || d > 1 {
			t.Fatalf("RowHeight %v: text %v is %v off the middle of row %v", height, text, d, rows[0].Bounds)
		}
		got[height] = layout{h.header(), rows[0].Bounds, len(h.visible())}
		clean(t, h.Tester)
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

// Scenario "Density changed while running": the rows take the new height
// in place, keeping the chosen row.
func TestTableDensityChangedWhileRunning(t *testing.T) {
	h := newPageTable(t, pageRows(50, false), 300, 0, false)
	click(t, h.Tester, "Row 01")
	made := h.Stats().Made
	h.rowHeight.Set(24)
	h.Frame()
	h.checkRowGeometry(24)
	if info, _ := h.AccessByRole(ui.RoleRow, "Row 01"); !info.Selected || !h.selected.PeekHas("1") {
		t.Fatal("the new density lost the chosen row")
	}
	if h.Stats().Made-made > 20 {
		t.Errorf("the new density made %d elements", h.Stats().Made-made)
	}
	h.rowHeight.Set(0)
	h.Frame()
	h.checkRowGeometry(32)
	clean(t, h.Tester)
}

// Scenario "Sorting with a fixed row height".
func TestTableRowHeightSortKeepsRowsAndCallbacks(t *testing.T) {
	h := newPageTable(t, pageRows(50, true), 300, 24, false)
	if first := h.rows()[0].Name; first != "Row 49" {
		t.Fatalf("unsorted first row %q", first)
	}
	header := h.header()
	h.ClickAt(ui.Point{X: header.X + header.W/2, Y: header.Y + header.H/2})
	for range 3 {
		h.Frame()
	}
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
	clean(t, h.Tester)
}

// Scenarios "User scrolls to the end", "Staying near the end",
// "Appending a page", "Scroll to the end of the appended page" and
// "Loading more with callbacks".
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
	for _, caption := range []string{"One", "Two", "Three"} {
		h.label.Set(caption)
		h.Frame()
	}
	h.expectCalls("new options at the end", 1)
	box := h.box()
	h.Scroll(ui.Point{X: box.X + box.W/2, Y: box.Y + box.H/2}, 0, 100)
	h.expectCalls("scrolled past the end", 1)

	h.items.Set(pageRows(60, false))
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
	clean(t, h.Tester)
}

// Scenario "App scrolls to the end".
func TestTableEndReachedIgnoresScrollToEnd(t *testing.T) {
	h := newPageTable(t, pageRows(40, false), 0, 0, true)
	h.element.Table.Rows.ScrollToEnd()
	for range 3 {
		h.Frame()
	}
	if last := h.lastVisible(); last != 39 {
		t.Fatalf("ScrollToEnd shows row %d last", last)
	}
	h.expectCalls("ScrollToEnd", 0)
	clean(t, h.Tester)
}

// Scenario "Short first page".
func TestTableEndReachedShortFirstPage(t *testing.T) {
	h := newPageTable(t, pageRows(5, false), 0, 0, true)
	for _, caption := range []string{"One", "Two"} {
		h.label.Set(caption)
		h.Frame()
	}
	box := h.box()
	h.Scroll(ui.Point{X: box.X + box.W/2, Y: box.Y + box.H/2}, 0, 100)
	if last := h.lastVisible(); last != 4 {
		t.Fatalf("short page shows row %d last", last)
	}
	h.expectCalls("short first page", 0)
	clean(t, h.Tester)
}
