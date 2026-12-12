package nui_test

import (
	"bytes"
	"fmt"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func treeNodes() []nui.TreeNode {
	return []nui.TreeNode{{ID: "p", Label: "Parent", Children: []nui.TreeNode{{ID: "a", Label: "Alpha"}, {ID: "x", Label: "Disabled", Disabled: true}, {ID: "b", Label: "Beta"}}}, {ID: "c", Label: "Charlie"}}
}
func TestTreeTrailingLeafIconSelectsRow(t *testing.T) {
	value := ui.NewSignal("")
	tt := tester(t, func() {
		nui.Tree(nui.App(nui.AppConfig{}), value, ui.NewSet[string](), []nui.TreeNode{{ID: "leaf", Label: "Leaf", TrailingIcon: lucide.Square()}}, nui.TreeOptions{Slots: nui.Slots{nui.Trailing: s.TextColor(magenta)}}).Style(s.Width(240))
	}, 300, 180)
	r := magentaBox(t, tt)
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if value.Peek() != "leaf" {
		t.Fatal("leaf icon intercepted selection")
	}
	clean(t, tt)
}

func TestTreeSkipsDisabledPageAndAncestor(t *testing.T) {
	nodes := []nui.TreeNode{{ID: "p", Label: "Parent", Children: []nui.TreeNode{
		{ID: "d", Label: "Disabled", Disabled: true, Children: []nui.TreeNode{{ID: "a", Label: "Alpha"}}},
	}}}
	tt := tester(t, func() {
		nui.Tree(nui.App(nui.AppConfig{}), ui.NewSignal("p"), ui.NewSet("p", "d"), nodes, nui.TreeOptions{Label: "Files", Height: 64})
	}, 360, 180)
	tt.Key(0, ui.KeyTab)
	for _, tc := range []struct {
		key  ui.Key
		want string
	}{{ui.KeyPageDown, "Alpha"}, {ui.KeyPageUp, "Parent"}, {ui.KeyDown, "Alpha"}, {ui.KeyLeft, "Parent"}} {
		tt.Key(0, tc.key)
		if !lit(tt, tc.want) {
			t.Errorf("key %v: expected %s", tc.key, tc.want)
		}
	}
	clean(t, tt)
}

func TestTreeNativeHierarchySelectionAndCancellation(t *testing.T) {
	value, open := ui.NewSignal(""), ui.NewSet[string]()
	items := ui.NewSignalFunc(treeNodes(), nil)
	protect, size := ui.NewSignal(false), ui.NewSignal(nui.MD)
	selects, toggles, changes, expansions := 0, 0, 0, 0
	tt := tester(t, func() {
		nui.Tree(nui.App(nui.AppConfig{DisableAnimations: true}), value, open, items, func() nui.TreeOptions {
			return nui.TreeOptions{Label: "Files", Size: size.Get(), OnSelect: func(e *nui.TreeEvent) {
				selects++
				if protect.Peek() {
					e.PreventDefault()
				}
			}, OnToggle: func(*nui.TreeEvent) { toggles++ }, OnChange: func() { changes++ }, OnExpandedChange: func([]string) { expansions++ }}
		}).Style(s.Width(360))
	}, 400, 400)
	click(t, tt, "Parent")
	if value.Peek() != "p" || !open.PeekHas("p") || !tt.HasText("Alpha") {
		t.Fatal("choose/expand", value.Peek(), open.PeekKeys(), tt.Texts())
	}
	parentBefore := bounds(t, tt, "Parent")
	tt.Key(0, ui.KeyDown)
	if after := bounds(t, tt, "Parent"); after.Y != parentBefore.Y {
		t.Fatal("visible arrow movement scrolled tree")
	}
	if value.Peek() != "p" || !lit(tt, "Alpha") {
		t.Fatal("highlight changed selection or missed Alpha")
	}
	tt.Key(0, ui.KeyDown)
	if !lit(tt, "Beta") {
		t.Fatal("disabled node was not skipped")
	}
	tt.Key(0, ui.KeySpace)
	if value.Peek() != "b" || changes != 2 {
		t.Fatal("choose", value.Peek(), changes)
	}
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyLeft)
	if open.PeekHas("p") || value.Peek() != "b" || expansions != 2 {
		t.Fatal("collapse changed hidden choice", value.Peek(), expansions)
	}
	protect.Set(true)
	size.Set(nui.XL)
	tt.SetDark(true)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != "b" || changes != 2 {
		t.Fatal("cancelled selection changed")
	}
	tt.Key(0, ui.KeyRight)
	if !open.PeekHas("p") || expansions != 3 || toggles != 3 || selects != 3 {
		t.Fatal("independent actions", expansions, toggles, selects)
	}
	// A synchronous replacement must not let the preceding click toggle it.
	next := treeNodes()
	next[0].OnSelect = func(*nui.TreeEvent) {
		items.Set([]nui.TreeNode{{ID: "p", Label: "Replacement", Children: []nui.TreeNode{{ID: "new", Label: "New"}}}})
	}
	items.Set(next)
	open.Delete("p")
	tt.Frame()
	click(t, tt, "Parent")
	if open.PeekHas("p") || value.Peek() != "" || tt.HasText("New") {
		t.Fatal("stale node action", value.Peek(), open.PeekKeys())
	}
	clean(t, tt)
}
func TestTreeIndependentMultipleAndNativeAccess(t *testing.T) {
	selected, open := ui.NewSet[string](), ui.NewSet("p")
	disabled, replace := ui.NewSignal(false), ui.NewSignal(false)
	count := 0
	tt := tester(t, func() {
		nui.TreeMultiple(nui.App(nui.AppConfig{}), selected, open, treeNodes(), func() nui.TreeOptions {
			o := nui.TreeOptions{Label: "Files", ExpandOnClick: nui.Set(false), Disabled: disabled.Get(), Loop: true, OnChange: func() { count++ }}
			if replace.Get() {
				o.SelectionBehavior = nui.SelectionReplace
			}
			return o
		}).Style(s.Width(360))
	}, 400, 400)
	click(t, tt, "Parent")
	click(t, tt, "Alpha")
	if !slices.Equal(chosen(selected), []string{"a", "p"}) {
		t.Fatal("linked selection", chosen(selected))
	}
	tree, _ := tt.AccessByRole(ui.RoleTree, "Files")
	if !tree.Multiselectable {
		t.Fatal("multiple selection metadata missing")
	}
	a, _ := tt.AccessByRole(ui.RoleTreeItem, "Parent")
	if !a.Selected || !a.Expanded {
		t.Fatal("native tree metadata", a)
	}
	replace.Set(true)
	tt.Frame()
	click(t, tt, "Alpha")
	tt.HoldModifiers(ui.Shift)
	click(t, tt, "Beta")
	tt.HoldModifiers(0)
	if !slices.Equal(chosen(selected), []string{"a", "b"}) {
		t.Fatal("range or disabled", chosen(selected))
	}
	before := count
	tt.HoldModifiers(ui.Shift)
	click(t, tt, "Beta")
	tt.HoldModifiers(0)
	if count != before {
		t.Fatal("unchanged range notified")
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyUp)
	if !lit(tt, "Charlie") {
		t.Fatal("loop did not wrap")
	}
	tt.Key(0, ui.KeyB)
	if !lit(tt, "Beta") {
		t.Fatal("typeahead did not move highlight")
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	if !slices.Equal(chosen(selected), []string{"a", "b", "c", "p"}) {
		t.Fatal("select all", chosen(selected))
	}
	disabled.Set(true)
	tt.Frame()
	click(t, tt, "Alpha")
	tt.Key(0, ui.KeySpace)
	if !slices.Equal(chosen(selected), []string{"a", "b", "c", "p"}) {
		t.Fatal("disabled changed")
	}
	clean(t, tt)
}
func TestTreeStableRowsPublicationDefaultsAndCustomContent(t *testing.T) {
	initial := treeNodes()
	initial[0].DefaultExpanded = true
	items := ui.NewSignalFunc(initial, nil)
	value, open := ui.NewSignal("a"), ui.NewSet[string]()
	size, nested := ui.NewSignal(nui.MD), ui.NewSignal(true)
	builds, changes := 0, 0
	tt := tester(t, func() {
		nui.Tree(nui.App(nui.AppConfig{DisableAnimations: true}), value, open, items, func() nui.TreeOptions {
			return nui.TreeOptions{Label: "Files", Size: size.Get(), Nested: nui.Set(nested.Get()), ExpandOnClick: nui.Set(false), OnChange: func() { changes++ }, Build: func(_ nui.Theme, get func() nui.TreeItemState) {
				builds++
				ui.Text(func() string { return get().Label })
			}}
		}).Style(s.Width(360))
	}, 400, 400)
	tt.Key(0, ui.KeyTab)
	if !open.PeekHas("p") || !lit(tt, "Alpha") {
		t.Fatal("default expansion/preferred selection")
	}
	made := builds
	size.Set(nui.XL)
	nested.Set(false)
	tt.SetDark(true)
	tt.Frame()
	if builds != made || !tt.Focused("Files") {
		t.Fatal("presentation remounted rows", builds, made)
	}
	next := treeNodes()
	next[0].DefaultExpanded = true
	next[0].Children[0].Label = "Renamed"
	items.Set(next)
	tt.Frame()
	if builds != made || !lit(tt, "Renamed") || value.Peek() != "a" {
		t.Fatal("same key rebuilt or lost highlight", builds, made)
	}
	open.Delete("p")
	tt.Frame()
	next = treeNodes()
	next[0].DefaultExpanded = true
	next[0].Children = append(next[0].Children, nui.TreeNode{ID: "later", Label: "Published later"})
	items.Set(next)
	tt.Frame()
	if open.PeekHas("p") || tt.HasText("Published later") || value.Peek() != "a" || changes != 0 {
		t.Fatal("child publication reopened or selected")
	}
	items.Set([]nui.TreeNode{{ID: "p", Label: "Parent", Children: []nui.TreeNode{}}})
	tt.Frame()
	if value.Peek() != "" || changes != 0 {
		t.Fatal("removed selection not pruned silently")
	}
	clean(t, tt)
}
func TestTreeVirtualRowsRTLAndInheritedDisabled(t *testing.T) {
	nodes := make([]nui.TreeNode, 10000)
	for i := range nodes {
		nodes[i] = nui.TreeNode{ID: fmt.Sprint(i), Label: fmt.Sprintf("Node %05d", i)}
	}
	nodes[0].Children = []nui.TreeNode{{ID: "leaf", Label: "Leaf"}}
	value, open := ui.NewSignal(""), ui.NewSet[string]()
	inherited := ui.NewSignal(false)
	builds := 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		ui.Column().Direction(ui.RightToLeft).Disabled(inherited).Children(func() {
			nui.Tree(th, value, open, nodes, nui.TreeOptions{Label: "Files", Height: 180, ExpandOnClick: nui.Set(false), Build: func(_ nui.Theme, item func() nui.TreeItemState) {
				builds++
				ui.Text(func() string { return item().Label })
			}}).Style(s.Width(360))
		})
	}, 400, 240)
	if builds > 60 {
		t.Fatal("eager rows", builds)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyLeft)
	if !open.PeekHas("0") {
		t.Fatal("RTL expand")
	}
	tt.SetDirection(ui.RightToLeft)
	tt.SetDirection(ui.LeftToRight)
	tt.Key(0, ui.KeyRight)
	if open.PeekHas("0") {
		t.Fatal("explicit RTL changed with the window direction")
	}
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != "leaf" {
		t.Fatal("RTL child", value.Peek())
	}
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != "9999" || builds > 100 {
		t.Fatal("virtual end", value.Peek(), builds)
	}
	tt.Key(0, ui.KeyHome)
	inherited.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != "9999" {
		t.Fatal("inherited disabled bypass")
	}
	clean(t, tt)
}
func TestTreeEmptyStatusAndUnchangedFrames(t *testing.T) {
	items := ui.NewSignalFunc([]nui.TreeNode{}, nil)
	empty := ui.NewSignal("No files")
	tt := tester(t, func() {
		nui.Tree(nui.App(nui.AppConfig{}), ui.NewSignal(""), ui.NewSet[string](), items, func() nui.TreeOptions { return nui.TreeOptions{Label: "Files", EmptyText: empty.Get()} })
	}, 400, 300)
	_, ok := tt.AccessByRole(ui.RoleStatus, "No files")
	madeStatus := tt.Stats().Made
	if !ok {
		t.Fatal("no empty status")
	}
	empty.Set("Nothing here")
	tt.Frame()
	_, ok = tt.AccessByRole(ui.RoleStatus, "Nothing here")
	if !ok || tt.Stats().Made != madeStatus {
		t.Fatal("empty status remounted")
	}
	items.Set(treeNodes())
	tt.Frame()
	made := tt.Stats().Made
	tt.Frame()
	if tt.Stats().Made != made {
		t.Fatal("settled row rebuilt")
	}
	clean(t, tt)
}

func TestTreeManyExpandedBranchesAndSelection(t *testing.T) {
	roots := make([]nui.TreeNode, 100)
	open, selected := ui.NewSet[string](), ui.NewSet[string]()
	for i := range roots {
		id := fmt.Sprintf("p%d", i)
		open.Add(id)
		kids := make([]nui.TreeNode, 100)
		for j := range kids {
			key := fmt.Sprintf("%d/%d", i, j)
			kids[j] = nui.TreeNode{ID: key, Label: key}
			if j%2 == 0 {
				selected.Add(key)
			}
		}
		roots[i] = nui.TreeNode{ID: id, Label: id, Children: kids}
	}
	builds := 0
	tt := tester(t, func() {
		nui.TreeMultiple(nui.App(nui.AppConfig{}), selected, open, roots, nui.TreeOptions{Label: "Many files", Height: 200, Build: func(_ nui.Theme, get func() nui.TreeItemState) {
			builds++
			ui.Text(func() string { return get().Label })
		}}).Style(s.Width(360))
	}, 400, 250)
	if builds > 70 || selected.PeekLen() != 5000 {
		t.Fatal("unbounded rows or changed selection", builds, selected.PeekLen())
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	if !lit(tt, "99/99") || builds > 120 {
		t.Fatal("many-branch navigation", builds)
	}
	made := tt.Stats().Made
	tt.Frame()
	if tt.Stats().Made != made {
		t.Fatal("settled row rebuild")
	}
	t.Logf("10100 nodes,100 expanded branches,5000 chosen keys: %d row builds after first viewport plus End", builds)
	clean(t, tt)
}
func TestTreeWindowDirectionAndGuideSlots(t *testing.T) {
	value, open := ui.NewSignal(""), ui.NewSet[string]()
	ink := ui.NewSignal(s.RGB(200, 0, 50))
	tt := tester(t, func() {
		nui.Tree(nui.App(nui.AppConfig{DisableAnimations: true}), value, open, treeNodes(), nui.TreeOptions{Label: "Files", ExpandOnClick: nui.Set(false), Slots: nui.Slots{nui.Indicator: s.Of(s.Background(ink), s.Width(3))}}).Style(s.Width(360))
	}, 400, 400)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if !open.PeekHas("p") {
		t.Fatal("LTR expand")
	}
	tt.SetDirection(ui.RightToLeft)
	tt.Key(0, ui.KeyRight)
	if open.PeekHas("p") {
		t.Fatal("window RTL did not update navigation")
	}
	tt.Key(0, ui.KeyLeft)
	ink.Set(s.RGB(0, 140, 90))
	tt.Frame()
	if !open.PeekHas("p") {
		t.Fatal("RTL expand after direction change")
	}
	clean(t, tt)
}

func TestTreeFormValidationFocus(t *testing.T) {
	form, value, open := nui.NewFormState(), ui.NewSignal(""), ui.NewSet[string]()
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{})
		nui.Form(th, form, nui.FormOptions{Validate: func(v nui.FormValues) nui.FormErrors {
			if v["file"] == "" {
				return nui.FormErrors{"file": "Choose a file"}
			}
			return nil
		}}, func(th nui.Theme) {
			nui.FormField(th, func() nui.FormFieldOptions {
				return nui.FormFieldOptions{Name: "file", Label: "Files", Value: value.Get()}
			}, func(th nui.Theme) { nui.Tree(th, value, open, treeNodes(), nui.TreeOptions{Height: 200}) })
			nui.Button(th, "Submit", nui.ButtonOptions{}).OnClick(form.Submit)
		})
	}, 400, 350)
	click(t, tt, "Submit")
	tt.Frame()
	if !tt.Focused("Files") || !tt.HasText("Choose a file") {
		t.Fatal("tree field did not receive validation focus", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != "p" {
		t.Fatal("focused field did not select")
	}
	clean(t, tt)
}

func TestTreeSelectedSurfaceKeepsIndentedGutter(t *testing.T) {
	selected, open := ui.NewSet("a"), ui.NewSet("p")
	for _, dark := range []bool{false, true} {
		tt := tester(t, func() {
			nui.TreeMultiple(nui.App(nui.AppConfig{DisableAnimations: true}), selected, open, treeNodes(), nui.TreeOptions{Label: "Files", Color: nui.Secondary}).Style(s.Width(360))
		}, 400, 360)
		tt.SetDark(dark)
		tt.Key(0, ui.KeyTab)
		a, ok := tt.AccessByRole(ui.RoleTreeItem, "Alpha")
		if !ok || !a.Selected {
			t.Fatal("selected row metadata")
		}
		image := tt.Image()
		gutter := image.At(int(a.Bounds.X+2), int(a.Bounds.Y+a.Bounds.H/2))
		background := image.At(399, 359)
		if gutter != background {
			t.Fatal("native accent leaked into the indented gutter", dark, gutter, background)
		}
		clean(t, tt)
	}
}

func TestTreeChevronNativeMotionLevels(t *testing.T) {
	for _, level := range motionLevels {
		t.Run(level.name, func(t *testing.T) {
			value, open := ui.NewSignal(""), ui.NewSet[string]()
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{}).Derive(func(tk nui.Tokens) nui.Tokens {
					tk.Motion.Reduce = tk.Motion.Reduce || level.reduce
					tk.Motion.Disabled = level.off
					return tk
				})
				nui.Tree(th, value, open, treeNodes(), nui.TreeOptions{Label: "Files"}).Style(s.Width(360))
			}, 400, 400, ui.TesterOptions{ReduceMotion: level.desktop})
			tt.Key(0, ui.KeyTab)
			tt.Advance(time.Second)
			tt.Key(0, ui.KeyRight)
			first := slices.Clone(tt.Image().Pix)
			tt.Advance(40 * time.Millisecond)
			if level.name == "full" && bytes.Equal(first, tt.Image().Pix) {
				t.Fatal("full chevron did not animate")
			}
			if (level.reduced() || level.off) && !bytes.Equal(first, tt.Image().Pix) {
				t.Fatal("reduced/off chevron moved")
			}
			tt.Advance(time.Second)
			tt.Key(0, ui.KeyLeft)
			tt.Advance(time.Second)
			if open.PeekHas("p") {
				t.Fatal("collapse failed")
			}
			clean(t, tt)
		})
	}
}

func BenchmarkTreeOperations(b *testing.B) {
	for _, n := range []int{100, 10000} {
		for _, expanded := range []bool{false, true} {
			for _, chosen := range []bool{false, true} {
				for _, operation := range []string{"steady", "publication"} {
					b.Run(fmt.Sprintf("Leaves=%d/Expanded=%v/Selected=%v/%s", n, expanded, chosen, operation), func(b *testing.B) {
						roots := make([]nui.TreeNode, n/100)
						open, selected := ui.NewSet[string](), ui.NewSet[string]()
						for i := range roots {
							id := fmt.Sprintf("p%d", i)
							kids := make([]nui.TreeNode, 100)
							for j := range kids {
								key := fmt.Sprintf("%d/%d", i, j)
								kids[j] = nui.TreeNode{ID: key, Label: key}
								if chosen {
									selected.Add(key)
								}
							}
							roots[i] = nui.TreeNode{ID: id, Label: id, Children: kids}
							if expanded {
								open.Add(id)
							}
						}
						items := ui.NewSignalFunc(roots, nil)
						built := 0
						tt := ui.NewTester(func() {
							nui.TreeMultiple(nui.App(nui.AppConfig{DisableAnimations: true}), selected, open, items, nui.TreeOptions{Height: 200, Build: func(_ nui.Theme, item func() nui.TreeItemState) {
								built++
								ui.Text(func() string { return item().Label })
							}}).Style(s.Width(360))
						}, 400, 250)
						defer tt.Close()
						tt.Frame()
						if built > 70 {
							b.Fatal("tree rows were not bounded by the viewport", built)
						}
						initialRows := built
						before := tt.Stats()
						turn := false
						b.ReportAllocs()
						b.ResetTimer()
						for b.Loop() {
							if operation == "publication" {
								next := slices.Clone(roots)
								turn = !turn
								if turn {
									next[0].Label = "Changed branch"
								}
								items.Set(next)
							}
							tt.Frame()
						}
						b.StopTimer()
						b.ReportMetric(float64(initialRows), "initial-rows")
						if operation == "steady" && (tt.Stats().Made != before.Made || tt.Stats().Bindings != before.Bindings) {
							b.Fatal("settled tree created elements or ran bindings")
						}
						reportViewWork(b, tt, before)
					})
				}
			}
		}
	}
}
