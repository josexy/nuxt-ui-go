package nui_test

import (
	"fmt"
	"runtime"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func reportViewWork(b *testing.B, tt *ui.Tester, before ui.Stats) {
	b.Helper()
	after := tt.Stats()
	b.ReportMetric(float64(after.Made-before.Made)/float64(b.N), "made/op")
	b.ReportMetric(float64(after.Bindings-before.Bindings)/float64(b.N), "bindings/op")
	b.ReportMetric(float64(after.Painted-before.Painted)/float64(b.N), "tester-paints/op")
	clean(b, tt)
}

// Each operation has its own measured region. Setup, opening and initial
// layout are excluded; publication includes cloning the changed snapshot.
func BenchmarkChoiceOperations(b *testing.B) {
	for _, n := range []int{100, 100000} {
		for _, operation := range []string{"closed-selected-steady", "open-selected-steady", "publication", "select-all-and-clear", "selection-snapshot"} {
			b.Run(fmt.Sprintf("N=%d/%s", n, operation), func(b *testing.B) {
				rows := make([]nui.Option[int], n)
				keys := make([]int, n)
				for i := range rows {
					rows[i], keys[i] = nui.Option[int]{Value: i, Label: fmt.Sprintf("Item %06d", i)}, i
				}
				items := ui.NewSignalFunc(rows, nil)
				selected := ui.NewSignalFunc(keys, slices.Equal)
				open := ui.NewSignal(operation != "closed-selected-steady" && operation != "selection-snapshot")
				tt := ui.NewTester(func() {
					nui.SelectMultiple(nui.App(nui.AppConfig{DisableAnimations: true}), selected, items, nui.SelectOptions{Label: "Choices", Open: open}).Style(s.Width(320))
				}, 400, 350)
				defer tt.Close()
				tt.Frame()
				before := tt.Stats()
				turn := false
				var snapshot []int
				b.ReportAllocs()
				b.ResetTimer()
				for b.Loop() {
					switch operation {
					case "publication":
						next := slices.Clone(rows)
						turn = !turn
						if turn {
							next[0].Label = "Changed item"
						}
						items.Set(next)
						tt.Frame()
					case "select-all-and-clear":
						selected.Set(nil)
						tt.Frame()
						tt.Key(ui.Ctrl, ui.KeyA)
					case "selection-snapshot":
						snapshot = slices.Clone(selected.Peek())
					default:
						tt.Frame()
					}
				}
				b.StopTimer()
				runtime.KeepAlive(snapshot)
				if len(selected.Peek()) != n {
					b.Fatal("operation lost selection", len(selected.Peek()))
				}
				if operation == "closed-selected-steady" || operation == "open-selected-steady" {
					if tt.Stats().Made != before.Made || tt.Stats().Bindings != before.Bindings {
						b.Fatal("settled selection created elements or ran bindings")
					}
				}
				reportViewWork(b, tt, before)
			})
		}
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
