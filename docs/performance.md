# Performance

MyGo makes a view once and then changes only what reads a changed signal. The cost of a change is therefore what it does to the elements already there: how many elements it makes, how many bindings it runs, how many elements it restyles, and how many it measures and paints again. NuxtUI Go's tests hold these costs to fixed bounds, and its benchmarks time them with small and large data sets.

## What a change costs

| Change | Elements made | Bindings run | Notes |
| --- | --- | --- | --- |
| Hover, press, keyboard focus | 0 | 0 | nui's looks for these states are MyGo style states; only the element is restyled |
| Appearance, palette or configuration | 0 | Those that read the theme | Colours fade over `Motion.Transition` where motion allows |
| Language | 0 | Those that say a built-in message | Focus, drafts and selections stay |
| Desktop text scale | 0 | Those that read the theme | Texts are shaped and measured again |
| Option that restyles, such as a colour, a size or a flag | 0 | Only the bindings that read the changed value | Focus, drafts, selection, scroll position and open overlays stay |
| Option that adds or removes a part, such as an icon or a loading indicator | That part only | As above | The rest of the component keeps its elements |

An options function runs once for each change of what it reads, however many parts read the options.

## Measuring a change

`ui.Tester.Stats` counts the work since the Tester was made: `Made`, `Bindings`, `Restyled`, `Measured`, `Arranged`, `Shaped`, `Painted` and `Frames`. Take a snapshot, make the change, run a frame, and compare:

```go
package perf

import (
	"testing"

	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func TestAppearanceMakesNothing(t *testing.T) {
	tt := ui.NewTester(func() {
		nui.Button(nui.App(nui.DefaultApp()), "Save", nui.ButtonOptions{})
	}, 240, 80)
	defer tt.Close()
	before := tt.Stats()
	tt.SetDark(true)
	tt.Frame()
	if made := tt.Stats().Made - before.Made; made != 0 {
		t.Errorf("the appearance made %d elements", made)
	}
}
```

Also check `Untracked`, `OwnedWrites` and `StaticEffects`, which report signals read once in a component's body, writes outside handlers, and effects that never run again. Each is a mistake that either misses a change or costs more than it should.

## Run the benchmarks

The `ui` package's benchmarks time showing and changing components with small and large data sets. Use them to compare a change against its base revision on the same machine. Run from the repository root with `CGO_ENABLED=0` (PowerShell: `$env:CGO_ENABLED='0'`):

```sh
go test ./ui -run '^$' -bench '^(BenchmarkDataComponents|BenchmarkDataAnimations|BenchmarkPerformance)' -benchmem -benchtime=100ms -count=5 -cpu=1
```

To check only that every benchmark runs, use `-benchtime=1x -count=1`. To repeat one benchmark, narrow `-bench`, for example `-bench '^BenchmarkPerformanceTable$'`.

Compare the median and spread of the five samples, not a single run. Keep the machine, power mode, and background load the same for both revisions, and do not run other jobs while measuring. Save the raw output under `.work/` together with the command, Go version, and Git revision.

## What each benchmark measures

| Benchmark | Measures |
| --- | --- |
| `BenchmarkDataComponents` | Showing each data component with 100, 10k, and 100k items, animations off |
| `BenchmarkDataAnimations` | Popup open and close cycles at Full and Reduced motion |
| `BenchmarkPerformanceSelection` | Selecting no, one, or every item, for open and closed multi-selects and a Listbox |
| `BenchmarkPerformanceSubmission` | `SetOptions`, `SetItems`, and `SelectionState.Set` on new states |
| `BenchmarkPerformanceQuery` | A first, a changed, and a repeated query over the same items |
| `BenchmarkPerformanceSearchDispatch` | The UI cost of starting a background search while the worker is busy; not the time to a result |
| `BenchmarkPerformancePopupHeight` | Sizing a popup over 100 to 100k items |
| `BenchmarkPerformanceBulkSelection` | Ctrl+A, then clearing the selection from code |
| `BenchmarkPerformanceTree`, `BenchmarkPerformanceTreeFoldedSelection` | Flat, folded, and expanded trees, with and without linked selection |
| `BenchmarkPerformanceTable`, `BenchmarkPerformanceTableCursor` | 100k rows with 5, 50, or 200 columns; restoring the cursor after new rows |
| `BenchmarkPerformanceTableCells` | 100k rows with 5 or 50 columns of plain or slot-styled text, or custom text and Badge cells |
| `BenchmarkPerformanceMenu` | Rich menus with 100 to 100k items over one or three open levels |
| `BenchmarkPerformanceUploadAdmission`, `BenchmarkPerformanceUploadPreviews` | Adding files with duplicates and limits; showing the List and Grid previews |
| `BenchmarkPerformanceBookkeeping` | InputTags, Accordion, Tabs, CheckboxGroup, and Form, which are not virtualized |
| `BenchmarkPerformanceTagBatch`, `BenchmarkPerformanceCommandText` | Adding many tags at once; highlighting CommandPalette matches |

Some benchmarks also report custom metrics, such as the rows or cells made per operation. Compare those only with the same benchmark: closed controls make no rows, and instrumented fixtures do more work than default ones.

Table benchmarks use the default row virtualization and make all columns of each visible row. Their column-dependent cost describes that configuration; optional native column virtualization is not enabled. Large local sorts still run on the UI thread; use ManualSorting with background or remote ordering when needed.

## Reading the results

`ns/op`, `B/op`, and `allocs/op` are Go benchmark measurements, not frame rates. Fixture setup and the first layout are not timed. `ui.Tester` keeps its clock still until `Advance`, so the steady-state benchmarks turn animations off. Allocation per operation is not retained memory; measure retained heap separately with a forced GC before each snapshot.

Colour transitions run on MyGo's animation clock and repaint the element on each frame without running bindings. The User and InputRating hover scale only repaints.

## Background search in the browser

On js/wasm, background search shares the JavaScript event loop and yields between short slices of work. This test checks that a JavaScript timer can cancel a running search; it needs Node.js:

```sh
GOOS=js GOARCH=wasm go test ./ui -run '^TestChoiceSearchWorkerYieldsToJavaScript$' -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec"
```

## Native frames

`ui.Tester` does not count paints or native frames. To see them, run a native app with `MYGO_FRAME_STATS=all`: it logs each frame's phases and marks frames that only repaint as `painted again`. Keep `MYGO_UNCAPPED` unset, save the log under `.work/`, and record which desktop backends you did not check.
