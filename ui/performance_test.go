//go:build nui_legacy

package nui_test

import (
	"context"
	"fmt"
	"image/color"
	"math"
	"runtime"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func BenchmarkCommandSearch100k(b *testing.B) {
	actions := make([]nui.CommandAction, 100000)
	for i := range actions {
		actions[i] = nui.CommandAction{ID: fmt.Sprint(i), Label: fmt.Sprintf("Workspace %06d", i)}
	}
	index := nui.NewCommandIndex(actions)
	b.ResetTimer()
	for b.Loop() {
		index.Search(context.Background(), "ws123", "", 200)
	}
}

func BenchmarkChartPrepare100k(b *testing.B) {
	x, y := make([]float64, 100000), make([]float64, 100000)
	for i := range x {
		x[i] = float64(i)
		y[i] = math.Sin(float64(i) / 25)
	}
	var s nui.ChartState
	_ = s.SetData(x, []nui.ChartSeries{{ID: "a", Values: y}})
	b.ResetTimer()
	for b.Loop() {
		s.Prepare(640)
		s.Prepare(641)
	}
}

func BenchmarkChartFrame(b *testing.B) {
	for _, count := range []int{100, 10000, 100000} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			x, y := make([]float64, count), make([]float64, count)
			for i := range x {
				x[i], y[i] = float64(i), math.Sin(float64(i)/25)
			}
			var s nui.ChartState
			if err := s.SetData(x, []nui.ChartSeries{{ID: "a", Label: "Signal", Values: y}}); err != nil {
				b.Fatal(err)
			}
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.App(c, nui.AppConfig{})
				nui.Chart(c, th, &s, nui.ChartOptions{Label: "Signal", Height: 240}).Width(640)
			}, 700, 350)
			tt.Move(690, 340)
			tt.Frame()
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}

func TestListboxSteadyFrameAllocations(t *testing.T) {
	items := make([]nui.ListboxItem, 100000)
	selected := make([]string, len(items))
	for i := range items {
		selected[i] = fmt.Sprint(i)
		items[i] = nui.ListboxItem{ID: selected[i], Label: "Choice"}
	}
	var state nui.ListboxState
	listSelection := chosenSelection(selected)
	state.SetItems(items)
	tt := ui.NewTester(func(c *ui.Context) {
		nui.Listbox(c, nui.App(c, nui.AppConfig{}), listSelection, &state, nui.ListboxOptions{Height: 320}).Width(640)
	}, 700, 400)
	tt.Move(690, 390)
	tt.Frame()
	if allocations := testing.AllocsPerRun(5, tt.Frame); allocations > 256 {
		t.Fatalf("unchanged data allocated per item: %.0f allocations/frame", allocations)
	}
}

func TestSelectMenuCachesTrackLabelsAndFilterFields(t *testing.T) {
	items := []nui.ListboxItem{{ID: "a", Label: "Alpha", Description: "One"}, {ID: "b", Label: "Beta", Description: "Two"}}
	values := []string{"a"}
	state := nui.SelectMenuState{}
	fields := []string{"label"}
	listSelection := chosenSelection(values)
	state.SetItems(items)
	tt := ui.NewTester(func(c *ui.Context) {
		nui.SelectMenu(c, nui.App(c, nui.AppConfig{}), listSelection, &state, nui.SelectMenuOptions{Label: "Menu", FilterFields: fields}).Width(300)
	}, 400, 350)
	items[0].Label = "Renamed"
	state.SetItems(items)
	tt.Frame()
	if !tt.HasText("Renamed") {
		t.Fatal("cached label did not update")
	}
	items = items[1:]
	state.SetItems(items)
	tt.Frame()
	if !tt.HasText("Renamed") {
		t.Fatal("missing async option lost its last known label")
	}
	listSelection.Set([]string{"b"})
	tt.Frame()
	if !tt.HasText("Beta") || tt.HasText("Renamed") {
		t.Fatal("submitted selection change was ignored")
	}
	click(t, tt, "Menu")
	tt.Type("Two")
	if !tt.HasText("No matching data") {
		t.Fatalf("label-only filter: %v", tt.Texts())
	}
	fields[0] = "description"
	tt.Frame()
	if tt.HasText("No matching data") {
		t.Fatal("filter field change did not invalidate the cached results")
	}
	items[0].Description = "Changed"
	state.SetItems(items)
	tt.Frame()
	if !tt.HasText("No matching data") {
		t.Fatal("in-place item edit did not invalidate filtering")
	}
}

func BenchmarkDataComponents(b *testing.B) {
	for _, kind := range []string{"Listbox", "HorizontalListbox", "SelectMenuClosed", "SelectOpen", "InputMenuOpen", "TreeCollapsed", "TreeExpanded", "TreeFlat"} {
		for _, count := range []int{100, 10000, 100000} {
			b.Run(fmt.Sprintf("%s/%d", kind, count), func(b *testing.B) {
				var items []nui.ListboxItem
				var options []nui.Option[string]
				var nodes []nui.TreeNode
				var values []string
				switch kind {
				case "Listbox", "HorizontalListbox", "SelectMenuClosed":
					items = make([]nui.ListboxItem, count)
					if kind == "SelectMenuClosed" {
						values = make([]string, count)

					}
				case "SelectOpen", "InputMenuOpen":
					options = make([]nui.Option[string], count)
				default:
					nodes = make([]nui.TreeNode, count)
				}
				for i := range count {
					id, label := fmt.Sprint(i), fmt.Sprintf("Item %06d", i)
					if items != nil {
						items[i] = nui.ListboxItem{ID: id, Label: label}
					}
					if options != nil {
						options[i] = nui.Option[string]{Value: id, Label: label}
					}
					if nodes != nil {
						nodes[i] = nui.TreeNode{ID: id, Label: label}
					}
					if values != nil {
						values[i] = id
					}
				}
				var list nui.ListboxState
				var menu nui.SelectMenuState
				var search nui.SearchState
				var tree nui.TreeState
				var selected []string
				single := "0"
				builds := 0
				switch kind {
				case "TreeCollapsed", "TreeExpanded":
					tree.SetNodes([]nui.TreeNode{{ID: "root", Label: "Root", Children: nodes}})
					if kind == "TreeExpanded" {
						tree.SetExpanded("root", true)
					}
				case "TreeFlat":
					tree.SetNodes(nodes)
				}
				var selectState nui.SelectState[string]
				if kind == "SelectOpen" {
					selectState.SetOptions(options)
				}
				listSelection1 := chosenSelection(selected)
				if kind == "Listbox" || kind == "HorizontalListbox" {
					list.SetItems(items)
				}
				listSelection2 := chosenSelection(values)
				if kind == "SelectMenuClosed" {
					menu.SetItems(items)
				}
				if kind == "InputMenuOpen" {
					search.SetOptions(options)
				}
				tt := ui.NewTester(func(c *ui.Context) {
					builds++
					th := nui.App(c, nui.AppConfig{DisableAnimations: true})
					switch kind {
					case "Listbox", "HorizontalListbox":
						o := nui.ListboxOptions{Label: "Choices", Height: 320}
						if kind == "HorizontalListbox" {
							o.Orientation = nui.Set(nui.Horizontal)
						}
						nui.Listbox(c, th, listSelection1, &list, o).Width(640)
					case "SelectMenuClosed":
						nui.SelectMenu(c, th, listSelection2, &menu, nui.SelectMenuOptions{Label: "Choices", Multiple: true}).Width(640)
					case "SelectOpen":
						nui.Select(c, th, &single, &selectState, nui.SelectOptions{Label: "Choices"}).Width(640)
					case "InputMenuOpen":
						nui.InputMenu(c, th, &search, nui.InputMenuOptions{Label: "Choices"}).Width(640)
					default:
						nui.Tree(c, th, &tree, nui.TreeOptions{Height: 320}).Width(640)
					}
				}, 700, 400)
				if kind == "SelectOpen" || kind == "InputMenuOpen" {
					tt.Key(0, ui.KeyTab)
					tt.Key(0, ui.KeyDown)
				}
				tt.Move(690, 390)
				tt.Frame()
				before := builds
				tt.Frame()
				if builds-before != 1 {
					b.Fatalf("settled Frame performed %d builds, want 1", builds-before)
				}
				builds = 0
				b.ReportAllocs()
				b.ResetTimer()
				for b.Loop() {
					tt.Frame()
				}
				b.ReportMetric(float64(builds)/float64(b.N), "builds/op")
				if builds != b.N {
					b.Fatalf("%d operations performed %d builds", b.N, builds)
				}
			})
		}
	}
}

// Motion is a separate workload. Frame delivers the controlled-open change at
// a fixed clock; Advance then runs scheduled ticks at their simulated times.
// These are software-rendered Tester operations, not GPU frames.
func BenchmarkDataAnimations(b *testing.B) {
	for _, reduced := range []bool{false, true} {
		b.Run(fmt.Sprintf("SelectPopup/Reduced=%v", reduced), func(b *testing.B) {
			open, builds := false, 0
			value := "a"
			options := []nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}}
			selectState := submittedSelect(options)
			tt := ui.NewTesterWith(func(c *ui.Context) {
				builds++
				nui.Select(c.Key("choices"), nui.App(c, nui.AppConfig{}), &value, selectState,
					nui.SelectOptions{Label: "Choices", Open: &open}).Width(320)
			}, 700, 400, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: reduced}})
			tt.Move(690, 390)
			tt.Advance(time.Second)
			inputBuilds, tickBuilds := 0, 0
			b.ReportAllocs()
			for b.Loop() {
				for _, next := range []bool{true, false} {
					open = next
					before := builds
					tt.Frame()
					inputBuilds += builds - before
					before = builds
					tt.Advance(300 * time.Millisecond)
					tickBuilds += builds - before
				}
			}
			b.ReportMetric(float64(inputBuilds)/float64(b.N), "input-builds/op")
			b.ReportMetric(float64(tickBuilds)/float64(b.N), "tick-builds/op")
			b.ReportMetric(float64(600*time.Millisecond), "simulated-ns/op")
		})
	}
}

// Components that wait, or that are hidden, must not keep the window building:
// every build runs the application's whole view. Steady frames must not copy
// data that did not change.

// buildsDuring returns how many times the view was built while the Tester's
// clock moved on by d.
func buildsDuring(tt *ui.Tester, builds *int, d time.Duration) int {
	before := *builds
	tt.Advance(d)
	return *builds - before
}

func keptTabs(c *ui.Context, th nui.Theme, active *string, hidden func(*ui.Context, nui.Theme)) {
	nui.Tabs(c, th, active, []nui.TabItem{
		{ID: "shown", Label: "Shown", Content: func(c *ui.Context, _ nui.Theme) { ui.Text(c, "Shown panel") }},
		{ID: "kept", Label: "Kept", Content: hidden},
	}, nui.TabsOptions{Label: "Panels", KeepMounted: true})
}

func TestHiddenChartWaitsAndMeasuresWhenShown(t *testing.T) {
	var chart nui.ChartState
	if err := chart.SetData([]float64{1, 2, 3}, []nui.ChartSeries{{ID: "s", Label: "Series", Values: []float64{1, 3, 2}}}); err != nil {
		t.Fatal(err)
	}
	active, builds := "shown", 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Width(400).Children(func() {
			keptTabs(c, th, &active, func(c *ui.Context, th nui.Theme) {
				nui.Chart(c, th, &chart, nui.ChartOptions{Label: "Revenue", AspectRatio: 2, XAxis: nui.Set(false), YAxis: nui.Set(false), Legend: nui.Set(false), Animate: nui.Set(false)})
			})
		})
	}, 600, 500)
	if n := buildsDuring(tt, &builds, 2*time.Second); n > 2 {
		t.Fatalf("a chart in a hidden panel built the view %d times in 2s", n)
	}
	click(t, tt, "Kept")
	tt.Advance(300 * time.Millisecond) // the tabs' indicator and labels
	plot := bounds(t, tt, "Revenue")
	if plot.W < 390 || plot.H < plot.W/2-1 || plot.H > plot.W/2+1 {
		t.Fatalf("shown chart kept its guessed size: %v", plot)
	}
	if n := buildsDuring(tt, &builds, 2*time.Second); n > 2 {
		t.Fatalf("a shown chart built the view %d times in 2s", n)
	}
}

func TestHiddenHorizontalListboxWaitsAndShowsRows(t *testing.T) {
	items := make([]nui.ListboxItem, 50)
	for i := range items {
		items[i] = nui.ListboxItem{ID: fmt.Sprint(i), Label: fmt.Sprintf("Item %02d", i)}
	}
	var state nui.ListboxState
	var selected []string
	active, builds := "shown", 0
	listSelection := chosenSelection(selected)
	state.SetItems(items)
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		th := nui.App(c, nui.AppConfig{})
		keptTabs(c, th, &active, func(c *ui.Context, th nui.Theme) {
			nui.Listbox(c, th, listSelection, &state, nui.ListboxOptions{Label: "Choices", Orientation: nui.Set(nui.Horizontal), ItemWidth: 120}).Width(360)
		})
	}, 1200, 300)
	if n := buildsDuring(tt, &builds, 2*time.Second); n > 2 {
		t.Fatalf("a horizontal listbox in a hidden panel built the view %d times in 2s", n)
	}
	click(t, tt, "Kept")
	tt.Advance(300 * time.Millisecond) // the tabs' indicator and labels
	// The 360 DIP viewport shows three 120 DIP rows; the window's 1200 DIPs,
	// guessed while it was hidden, would build ten and more.
	if !tt.HasText("Item 00") || !tt.HasText("Item 02") || tt.HasText("Item 08") {
		t.Fatalf("shown listbox did not measure its viewport: %v", tt.Texts())
	}
	if n := buildsDuring(tt, &builds, 2*time.Second); n > 2 {
		t.Fatalf("a shown horizontal listbox built the view %d times in 2s", n)
	}
}

// bytesPerFrame returns how many bytes a steady frame allocates.
func bytesPerFrame(tt *ui.Tester) uint64 {
	const frames = 10
	tt.Frame()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for range frames {
		tt.Frame()
	}
	runtime.ReadMemStats(&after)
	return (after.TotalAlloc - before.TotalAlloc) / frames
}

func TestTableCombinedNoticeKeepsOutsideEditsSilentWithoutCopying(t *testing.T) {
	const n = 20000
	rows := make([]string, n)
	for i := range rows {
		rows[i] = fmt.Sprintf("Row %05d", i)
	}
	var state nui.TableState[string]
	state.SetRows(rows, func(v string) string { return v })
	cols := []nui.TableColumn[string]{{ID: "name", Title: "Name", Width: 300, Value: func(v string) string { return v }}}
	var reported [][]string
	tt := ui.NewTester(func(c *ui.Context) {
		nui.Table(c, nui.App(c, nui.AppConfig{}), &state, cols, nui.TableOptions{Label: "Rows", OnChange: func() { reported = append(reported, slices.Sorted(state.Selection.All())) }}).Width(400)
	}, 500, 400)
	for _, id := range rows[n/2:] {
		state.Selection.Add(id)
	}
	tt.Frame()
	// A frame that copied the choice would allocate its 10000 IDs again.
	if b := bytesPerFrame(tt); b > 64<<10 {
		t.Fatalf("a steady frame with %d rows chosen allocated %d bytes", state.Selection.Len(), b)
	}
	// An outside edit that keeps the count is not the user's either.
	state.Selection.Clear()
	for _, id := range rows[:n/2] {
		state.Selection.Add(id)
	}
	tt.Frame()
	if len(reported) != 0 {
		t.Fatalf("outside edits were reported as the user's: %d notices", len(reported))
	}
	click(t, tt, "Row 00003")
	if len(reported) != 1 || len(reported[0]) != 1 || reported[0][0] != "Row 00003" {
		t.Fatalf("user choice after outside edits: %v", reported)
	}
}

func TestFileUploadWaitsForItsChooserWithoutPolling(t *testing.T) {
	release := make(chan struct{})
	var state nui.FileUploadState
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		nui.FileUpload(c, nui.App(c, nui.AppConfig{}), &state, nui.FileUploadOptions{Label: "Files", Choose: func(ctx context.Context) ([]nui.UploadFile, error) {
			select {
			case <-release:
				return []nui.UploadFile{{Path: "/tmp/report.txt", Name: "report.txt", Size: 12}}, nil
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}})
	}, 500, 400)
	click(t, tt, "Files")
	if !state.Pending() {
		t.Fatal("the chooser did not start")
	}
	tt.Advance(200 * time.Millisecond) // the drop area's hover fade, once
	// A native file dialog stays open for as long as the user takes.
	if n := buildsDuring(tt, &builds, 2*time.Second); n > 2 {
		t.Fatalf("a pending chooser built the view %d times in 2s", n)
	}
	close(release)
	awaitAdvancing(t, tt, func() bool { return !state.Pending() && len(state.Files) == 1 })
}

func TestCommandPaletteResultsArriveWithoutPolling(t *testing.T) {
	actions := make([]nui.CommandAction, 300)
	for i := range actions {
		actions[i] = nui.CommandAction{ID: fmt.Sprint("action-", i), Label: fmt.Sprintf("Action %03d", i)}
	}
	var state nui.CommandPaletteState
	state.SetIndex(nui.NewCommandIndex(actions))
	state.Open = true
	builds := 0
	// Without motion or a caret, nothing but the search asks for frames.
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		nui.CommandPalette(c, nui.App(c, nui.AppConfig{DisableAnimations: true}), &state, nui.CommandPaletteOptions{SearchInput: nui.Set(false)})
	}, 900, 700)
	awaitAdvancing(t, tt, func() bool { return !state.Searching() && len(state.Results.Items) > 0 })
	if n := buildsDuring(tt, &builds, 2*time.Second); n > 2 {
		t.Fatalf("an idle palette built the view %d times in 2s", n)
	}
	state.Query = "Action 29"
	state.Refresh()
	tt.Frame() // starts the search on a worker
	awaitAdvancing(t, tt, func() bool {
		return !state.Searching() && len(state.Results.Items) > 0 && state.Results.Items[0].Action.Label == "Action 290"
	})
	if !tt.HasText("Action 290") {
		t.Fatalf("results were not built: %v", tt.Texts())
	}
}

func TestCommandPaletteKeepsItsRowsBetweenFrames(t *testing.T) {
	actions := make([]nui.CommandAction, 1000)
	for i := range actions {
		actions[i] = nui.CommandAction{ID: fmt.Sprint("action-", i), Label: fmt.Sprintf("Action %03d", i), Group: fmt.Sprint("Group ", i%5)}
	}
	actions[5].Active = true // the second row of the first group
	var state nui.CommandPaletteState
	state.SetIndex(nui.NewCommandIndex(actions))
	state.Open = true
	tt := ui.NewTester(func(c *ui.Context) {
		nui.CommandPalette(c, nui.App(c, nui.AppConfig{DisableAnimations: true}), &state, nui.CommandPaletteOptions{Limit: 1000, SearchInput: nui.Set(false)})
	}, 900, 700)
	awaitAdvancing(t, tt, func() bool { return !state.Searching() && len(state.Results.Items) == 1000 })
	// Grouping and copying 1000 results again allocated megabytes a frame.
	if b := bytesPerFrame(tt); b > 64<<10 {
		t.Fatalf("a steady frame with 1000 results allocated %d bytes", b)
	}
	// Kept rows still follow the theme: the active row takes its Elevated.
	for _, dark := range []bool{false, true} {
		tt.SetDark(dark)
		tt.Frame()
		want := nui.Light().Elevated
		if dark {
			want = nui.Dark().Elevated
		}
		r := bounds(t, tt, "Action 005")
		if got := tt.Image().RGBAAt(int(r.X)+3, int(r.Y+r.H/2)); got.R != want.R || got.G != want.G || got.B != want.B {
			t.Fatalf("dark=%v: active row %v, want the theme's Elevated %v", dark, got, want)
		}
	}
}

func TestToastCountdownPaintsWithoutBuilding(t *testing.T) {
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		nui.Button(c, th, "Notify", nui.ButtonOptions{}).OnClick(func() {
			nui.Toast(c, th, nui.ToastOptions{Title: "Countdown", Color: nui.Error})
		})
		nui.ToastViewport(c, th, nui.ToastViewportOptions{})
	}, 600, 400)
	click(t, tt, "Notify")
	tt.Move(5, 5)
	tt.Advance(300 * time.Millisecond) // the enter transition
	panel := bounds(t, tt, "Countdown")
	bar := func(at float32) color.RGBA { return tt.Image().RGBAAt(int(panel.X+panel.W*at), int(panel.Y+panel.H-2)) }
	full := bar(.6)
	// The bar empties from its end: past half of the default 5s, the
	// point at 60% shows the track instead.
	n := buildsDuring(tt, &builds, 2500*time.Millisecond)
	if bar(.6) == full {
		t.Fatal("the countdown bar did not move")
	}
	if n > 4 {
		t.Fatalf("a toast counting down built the view %d times in 2.5s", n)
	}
	// The pointer on the toasts stops their time: nothing moves, nothing builds.
	tt.Move(panel.X+panel.W/2, panel.Y+panel.H/2)
	tt.Advance(300 * time.Millisecond) // the hover's color transitions
	// About 2.8s of 5s have gone: the bar ends near 44%, and stays there.
	if n := buildsDuring(tt, &builds, 2*time.Second); n > 1 || bar(.4) != full || !tt.HasText("Countdown") {
		t.Fatalf("a held toast built %d times, bar at 40%% %v, fill %v", n, bar(.4), full)
	}
	tt.Move(5, 5)
	tt.Advance(4 * time.Second)
	if tt.HasText("Countdown") {
		t.Fatal("the toast did not close once its time ran out")
	}
}

func TestMarqueeMovesInFramesThatOnlyPaint(t *testing.T) {
	for _, o := range []nui.MarqueeOptions{
		{Label: "Logos", Overlay: nui.Set(false)},
		{Label: "Logos", Overlay: nui.Set(false), Reverse: true},
		{Label: "Logos", Overlay: nui.Set(false), Orientation: nui.Vertical, Height: 200},
	} {
		t.Run(fmt.Sprintf("reverse=%v/vertical=%v", o.Reverse, o.Orientation == nui.Vertical), func(t *testing.T) {
			var state nui.MarqueeState
			builds := 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
				nui.Marquee(c, th, &state, o, func() {
					for i := range 3 {
						ui.Box(c.Key(i)).Size(40, 24).Background(ui.RGB(200, 30, 30))
					}
				}).Width(300)
			}, 400, 300)
			tt.Advance(100 * time.Millisecond) // measured, then moving
			region := bounds(t, tt, "Logos")
			vertical := o.Orientation == nui.Vertical
			before := redEdges(tt.Image(), region, vertical)
			n := buildsDuring(tt, &builds, 2500*time.Millisecond)
			moved := redEdges(tt.Image(), region, vertical)
			if len(before) == 0 || fmt.Sprint(before) == fmt.Sprint(moved) {
				t.Fatalf("the content did not move: %v -> %v", before, moved)
			}
			if n > 4 {
				t.Fatalf("a marquee built the view %d times in 2.5s", n)
			}
			// A build in the middle of the motion shows the content where the
			// frames that only paint had moved it.
			tt.Frame()
			built := redEdges(tt.Image(), region, vertical)
			if len(built) != len(moved) {
				t.Fatalf("a build moved the content: %v -> %v", moved, built)
			}
			for i := range built {
				if d := built[i] - moved[i]; d < -1 || d > 1 {
					t.Fatalf("a build moved the content: %v -> %v", moved, built)
				}
			}
			if state.Offset == 0 {
				t.Fatal("a build did not bring Offset up to date")
			}
		})
	}
}

func TestMarqueeOutOfItsScrollAreaWaits(t *testing.T) {
	var state nui.MarqueeState
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		th := nui.App(c, nui.AppConfig{})
		nui.ScrollArea(c, th, nui.ScrollAreaOptions{}, func() {
			ui.Box(c.Key("spacer")).Size(10, 300)
			nui.Marquee(c.Key("marquee"), th, &state, nui.MarqueeOptions{Label: "Logos"}, func() { ui.Text(c, "Partner") }).Width(300)
		}).Height(100).Width(400)
	}, 500, 600)
	tt.Frame() // built again with its committed geometry
	tt.Advance(100 * time.Millisecond)
	// The marquee lies below the area's 100 DIPs, though inside the window.
	if n := buildsDuring(tt, &builds, 2*time.Second); n > 2 || tt.FramePending() {
		t.Fatalf("a marquee scrolled out of view built %d times in 2s (pending=%v)", n, tt.FramePending())
	}
}

// TestColorTransitionCost measures what a colour fade costs. In MyGo, an
// ElementTransition with Colors rebuilds the view in every frame while the
// colour moves (an AnimatePose moves in frames that only paint), and asks for
// nothing once it arrives. The unify-component-motion design records this,
// and the docs say it without naming a MyGo version: this fails when it
// changes.
func TestColorTransitionCost(t *testing.T) {
	for _, fade := range []bool{false, true} {
		builds := 0
		tt := ui.NewTester(func(c *ui.Context) {
			builds++
			b := ui.Box(c).Key("probe").Size(100, 60).Background(ui.RGB(255, 255, 255)).Label("Probe")
			if b.Hovered() {
				b.Background(ui.RGB(0, 0, 0))
			}
			if fade {
				b.Transition(ui.ElementTransition{Colors: true, Duration: 150 * time.Millisecond})
			}
		}, 200, 100)
		tt.Move(50, 30)
		during := buildsDuring(tt, &builds, 75*time.Millisecond)
		mid := tt.Image().RGBAAt(50, 30)
		during += buildsDuring(tt, &builds, 500*time.Millisecond)
		end := tt.Image().RGBAAt(50, 30)
		t.Logf("fade=%v: mid %v; %d builds in the 575 ms after the hover", fade, mid, during)
		if end.R != 0 || tt.FramePending() {
			t.Fatalf("fade=%v: did not settle: %v pending=%v", fade, end, tt.FramePending())
		}
		if fade && (mid.R == 0 || mid.R == 255 || during < 4) {
			t.Fatalf("the fade's colour %v and %d builds no longer match the recorded cost: update docs/compatibility.md (Color transitions), docs/foundations.md (When animations stop) and the skill's references/app-patterns.md", mid, during)
		}
		if !fade && during != 0 {
			t.Fatalf("an instant hover built the view %d times after the hover", during)
		}
		if n := buildsDuring(tt, &builds, time.Second); n != 0 || tt.FramePending() {
			t.Fatalf("fade=%v: a settled hover built the view %d times", fade, n)
		}
	}
}

func BenchmarkTableSetRows(b *testing.B) {
	for _, count := range []int{5000, 50000, 100000} {
		for _, mode := range []string{"Stable", "Reorder", "Churn", "Grow", "FormatIDs"} {
			b.Run(fmt.Sprintf("Rows%d/%s", count, mode), func(b *testing.B) {
				rows := make([]tableSnapshotRow, count)
				for i := range rows {
					rows[i] = tableSnapshotRow{strconv.Itoa(i), i}
				}
				key := tableSnapshotKey
				if mode == "FormatIDs" {
					key = func(row tableSnapshotRow) string { return strconv.Itoa(row.value) }
				}
				var state nui.TableState[tableSnapshotRow]
				state.SetRows(rows, key)
				next := count
				b.ReportAllocs()
				for b.Loop() {
					switch mode {
					case "Stable":
						rows[0].value++
					case "Reorder":
						rows[0], rows[count-1] = rows[count-1], rows[0]
					case "Churn":
						copy(rows, rows[100:])
						for i := count - 100; i < count; i++ {
							rows[i] = tableSnapshotRow{strconv.Itoa(next), next}
							next++
						}
					case "Grow":
						rows = append(rows, tableSnapshotRow{strconv.Itoa(next), next})
						next++
					}
					state.SetRows(rows, key)
				}
				if state.Len() != len(rows) || state.Row(0) != rows[0] || state.Row(len(rows)-1) != rows[len(rows)-1] {
					b.Fatal("latest snapshot was not applied")
				}
			})
		}
	}
}
