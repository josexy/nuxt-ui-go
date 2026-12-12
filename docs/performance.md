# Performance

MyGo makes a view once and then changes only what reads a changed signal. The cost of a change is therefore what it does to the elements already there: how many elements it makes, how many bindings it runs, how many elements it restyles, and how many it measures and paints again. NuxtUI Go's tests hold these costs to fixed bounds, and its benchmarks time them with small and large data sets.

## What a change costs

| Change | Elements made | Bindings run | Notes |
| --- | --- | --- | --- |
| Pure hover/press/focus styling | 0 | 0 for native style states | Input handlers that change selection, open content or publish signals can also run bindings or mount content |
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

Check `tt.Untracked()`, `tt.OwnedWrites()` and `tt.StaticEffects()` for signals read once in a component's body, writes outside handlers and effects that never run again. After removing a component, check `tt.DisposedMemos()` for reads of its memos or bindings that still depend on them. Those memos retain their last value and no longer update.

To locate an unexpected rebuild, inspect `tt.Remakes()` for the call site and cause of each `ui.Dynamic` or `ui.DynamicOn` run. Use `Remade()` to distinguish replacements from initial mounts. Both `DisposedMemos()` and `Remakes()` return nil in builds tagged `mygo_noinspector`.

## Run the benchmarks

The `ui` package's benchmarks time showing and changing components with small and large data sets. Use them to compare a change against its base revision on the same machine. Run from the repository root with `CGO_ENABLED=0` (PowerShell: `$env:CGO_ENABLED='0'`):

```sh
go test ./ui -run '^$' -bench '^(BenchmarkChoiceOperations|BenchmarkChoiceSearchOperations|BenchmarkTreeOperations|BenchmarkTable|BenchmarkListboxFrames)' -benchmem -benchtime=100ms -count=5 -cpu=1
```

To check only that every benchmark runs, use `-benchtime=1x -count=1`. To repeat one benchmark, narrow `-bench`, for example `-bench '^BenchmarkTableVisibleCells$'`. List the current entrypoints with `go test ./ui -run '^$' -list '^Benchmark'`.

Compare the median and spread of the five samples, not a single run. Keep the machine, power mode, and background load the same for both revisions, and do not run other jobs while measuring. Save the raw output under `.work/` together with the command, Go version, and Git revision.

## What each benchmark measures

| Benchmark | Measures |
| --- | --- |
| `BenchmarkChoiceOperations` | 100/100k options: open/closed settled selected state, immutable publication, Select All plus clear, and explicit selection snapshot as separate operations |
| `BenchmarkChoiceSearchOperations` | 100/100k records: first normalization and search versus changed queries using a cached index; synchronous worker-kernel time, not background dispatch or completion latency |
| `BenchmarkTreeOperations` | 100/10k leaves: folded/expanded branches, empty/full independent selection, settled updates versus hierarchy publication; reports initial mounted rows |
| `BenchmarkTableFrames` | 100k rows with 5/50/200 columns and empty/full selection, settled updates |
| `BenchmarkTableVisibleCells` | Mounted custom cells and settled cost for 5/50/200 columns |
| `BenchmarkTableCells` | 100k rows with 5/50 columns of plain or slot-styled text, custom text or Badge cells |
| `BenchmarkTableSameItems` | 100/10k/100k rows republished as a new slice, with the cursor retained on the last record |
| `BenchmarkListboxFrames` | Settled Listbox updates for small and large datasets |

Some benchmarks also report custom metrics, such as the rows or cells made per operation. Compare those only with the same benchmark: closed controls make no rows, and instrumented fixtures do more work than default ones.

SelectMultiple and SelectMenuMultiple join selected labels when the selection changes. Large selections therefore incur label construction and text shaping as well as selection work, even with virtualized option rows. The bulk benchmark includes that cost; zero allocation in a settled frame does not imply cheap Select All or bounded peak memory.

Table benchmarks use the default row virtualization and make all columns of each visible row. `BenchmarkTableVisibleCells` reports the mounted custom cells for 5, 50 and 200 columns in a 640-DIP viewport, alongside settled-frame cost. Their column-dependent cost describes that configuration; optional native column virtualization is not enabled. Large local sorts still run on the UI thread; use ManualSorting with background or remote ordering when needed. The [manual sorting example](../examples/table-manual-sorting/main.go) cancels obsolete work and publishes immutable results through the mounting context.

Tree indexes immutable publications and reconciles visible branches as expansion changes. Only visible rows and native overscan are mounted; guide elements in a shown row depend on its depth. Compare flat, folded and many-expanded-branch datasets, with both small and large independent selections. A small viewport count does not imply constant publication or expansion cost. Child requests and aggregate selection are application work.

## Reading the results

`ns/op`, `B/op`, and `allocs/op` are Go benchmark measurements, not frame rates. Fixture setup and the first layout are not timed. `ui.Tester` keeps its clock still until `Advance`, so the steady-state benchmarks turn animations off. Allocation per operation is not retained memory; measure retained heap separately with a forced GC before each snapshot.

Once an input/style update has established a native colour transition or User/InputRating scale pose, animation ticks update its paint without rerunning the component. A public Tester pointer operation also includes event delivery and any signal work from its handlers. Record that path separately; a settled result does not prove that a host event ran zero bindings. Motion tests advance simulated time and check interaction, settlement and lifecycle independently of the motion-disabled benchmarks.

## Background search in the browser

On js/wasm, background search shares the JavaScript event loop and yields between short slices of work. This test checks that a JavaScript timer can cancel a running search; it needs Node.js:

```sh
GOOS=js GOARCH=wasm go test ./ui -run '^TestChoiceSearchWorkerYieldsToJavaScript$' -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec"
```

## Native frames

`ui.Tester.Stats` includes its own paint and frame counts. These are headless test operations, not desktop presentation frames or GPU throughput. For native instrumentation, run a native app with `MYGO_FRAME_STATS=all`: it logs each frame's phases and marks frames that only repaint as `painted again`. Keep `MYGO_UNCAPPED` unset, save the log under `.work/`, and record which desktop backends you did not check.
