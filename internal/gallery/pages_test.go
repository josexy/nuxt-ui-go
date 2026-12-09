//go:build nui_legacy

package gallery

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func TestGalleryToggleScenes(t *testing.T) {
	a := newStaticGallery()
	t.Cleanup(a.Dispose)
	tt := sceneTester(t, a, "toggle", "usage")
	press(t, tt, "Favorite")
	requireText(t, tt, "Pressed: true · Changes: 1")
	tt.Key(0, ui.KeySpace)
	requireText(t, tt, "Pressed: false · Changes: 2")
	tt = sceneTester(t, a, "toggle-group", "single")
	press(t, tt, "Center")
	press(t, tt, "Center")
	requireText(t, tt, "Alignment: \"\" · Changes: 2")
	tt = sceneTester(t, a, "toggle-group", "required")
	press(t, tt, "Left")
	requireText(t, tt, "Required alignment: left")
	tt = sceneTester(t, a, "toggle-group", "multiple")
	press(t, tt, "Underline")
	requireText(t, tt, "Formats: [italic underline]")
}

func TestGalleryFilesAreIndependentAndRulesApply(t *testing.T) {
	a, b := newStaticGallery(), newStaticGallery()
	t.Cleanup(a.Dispose)
	t.Cleanup(b.Dispose)
	ta, tb := sceneTester(t, a, "file-upload", "rules"), sceneTester(t, b, "file-upload", "rules")
	press(t, ta, "Add rules sample")
	requireText(t, ta, "review-1.md")
	if tb.HasText("review-1.md") {
		t.Fatal("windows share file state")
	}
	press(t, ta, "Add rejected executable")
	requireTextContains(t, ta, "application.exe")
	press(t, ta, "Remove review-1.md")
	requireText(t, ta, "File removed")
	if ta.HasText("review-1.md") {
		t.Fatal("file was not removed")
	}
	tb.Frame()
	if tb.HasText("application.exe") {
		t.Fatal("rule rejection leaked to another window")
	}
}

func TestGalleryMotionAndSplitterControls(t *testing.T) {
	a := newStaticGallery()
	t.Cleanup(a.Dispose)
	tt := sceneTester(t, a, "carousel", "autoplay")
	tt.Advance(10 * time.Second)
	requireText(t, tt, "Slide 1 · 0 changes · paused false")
	press(t, tt, "Pause / resume autoplay")
	requireTextContains(t, tt, "paused true")
	tt = sceneTester(t, a, "splitter", "horizontal")
	focus(t, tt, "Divider")
	tt.Key(0, ui.KeyRight)
	requireTextContains(t, tt, "1 changes")
	press(t, tt, "horizontal pane draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Pane 中文 edit")
	tt.SetSize(720, 820)
	requireInput(t, tt, "horizontal pane draft", "Pane 中文 edit")
	tt = sceneTester(t, a, "marquee", "static")
	tt.Advance(10 * time.Second)
	if tt.FramePending() {
		t.Fatal("static marquee kept requesting frames")
	}
	press(t, tt, "Pause / resume static")
	requireText(t, tt, "Paused: true")
}

func TestGalleryNestedSplitters(t *testing.T) {
	a := newStaticGallery()
	t.Cleanup(a.Dispose)
	tt := sceneTester(t, a, "splitter", "horizontal")
	bounds := func(label string) ui.Rect {
		t.Helper()
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("missing %q", label)
		}
		return r
	}
	checkLayout := func() {
		t.Helper()
		left, top, bottom := bounds("Left pane"), bounds("Right · top"), bounds("Right · bottom")
		if top.X <= left.X+left.W || top.Y != left.Y || bottom.X != top.X || bottom.Y <= top.Y+top.H {
			t.Fatalf("want a left pane beside stacked right panes: left=%v top=%v bottom=%v", left, top, bottom)
		}
	}
	checkLayout()
	outer, inner := bounds("horizontal pane widths"), bounds("horizontal pane heights")
	x, y := inner.X-.5, outer.Y+outer.H/2
	tt.Press(x, y)
	tt.Move(x+40, y)
	tt.Release(x+40, y)
	wider := bounds("horizontal pane heights")
	if wider.X <= inner.X || wider.Y != inner.Y || wider.H != inner.H {
		t.Fatal("outer divider did not resize the left pane independently")
	}
	requireTextContains(t, tt, "Right top height 55%")
	x, y = wider.X+wider.W/2, wider.Y+(wider.H-1)*.55+.5
	before := bounds("Right · bottom")
	tt.Press(x, y)
	tt.Move(x, y+25)
	tt.Release(x, y+25)
	tt.Key(0, ui.KeyDown)
	after := bounds("Right · bottom")
	if after.Y <= before.Y || bounds("horizontal pane heights").X != wider.X {
		t.Fatal("inner divider did not resize the stacked panes independently")
	}
	requireTextContains(t, tt, "3 changes")
	press(t, tt, "horizontal pane draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Nested preview 中文")
	requireText(t, tt, "Nested preview 中文")
	press(t, tt, "horizontal pane notes")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Separate notes")
	for _, width := range []int{1080, 720} {
		tt.SetSize(width, 820)
		checkLayout()
		requireInput(t, tt, "horizontal pane draft", "Nested preview 中文")
		requireInput(t, tt, "horizontal pane notes", "Separate notes")
		captureGallery(t, tt, fmt.Sprintf("splitter-nested-%d", width))
	}

	tt = sceneTester(t, a, "splitter", "disabled")
	outer, inner = bounds("disabled pane widths"), bounds("disabled pane heights")
	x, y = inner.X-.5, outer.Y+outer.H/2
	tt.Press(x, y)
	tt.Move(x+40, y)
	tt.Release(x+40, y)
	x, y = inner.X+inner.W/2, inner.Y+(inner.H-1)*.55+.5
	tt.Press(x, y)
	tt.Move(x, y+25)
	tt.Release(x, y+25)
	tt.Key(0, ui.KeyDown)
	requireText(t, tt, "Left width 40% · Right top height 55% · 0 changes")
	press(t, tt, "disabled pane draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Editing with locked dividers")
	requireText(t, tt, "Editing with locked dividers")
	if !tt.Focused("disabled pane draft") {
		t.Fatal("locking the divider disabled the pane editor")
	}
}

func TestGalleryConstrainedLayoutActions(t *testing.T) {
	for _, id := range []string{"header", "footer"} {
		for _, scale := range []float32{1, 1.5} {
			t.Run(fmt.Sprintf("%s/text-%g", id, scale), func(t *testing.T) {
				a := newStaticGallery()
				t.Cleanup(a.Dispose)
				tt := sceneTester(t, a, id, "constrained")
				tt.SetSize(720, 820)
				tt.SetPreferences(ui.Preferences{TextScale: scale, ReduceMotion: true})
				if id == "header" {
					title, ok := tt.Find("Review workspace")
					if !ok || title.H > 3*28*scale {
						t.Fatalf("constrained header title wrapped excessively: %v", title)
					}
				}
				press(t, tt, "constrained layout action")
				requireText(t, tt, "Action completed · 1 actions")
				captureGallery(t, tt, fmt.Sprintf("%s-constrained-text-%g", id, scale))
			})
		}
	}
}

func waitCommandText(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	until := time.Now().Add(2 * time.Second)
	for !tt.HasText(text) && time.Now().Before(until) {
		time.Sleep(time.Millisecond)
		tt.Frame()
	}
	requireText(t, tt, text)
}

func TestGalleryCommandNavigationAndClose(t *testing.T) {
	a := newStaticGallery()
	t.Cleanup(a.Dispose)
	tt := sceneTester(t, a, "command-palette", "search")
	press(t, tt, "Open search commands")
	waitCommandText(t, tt, "Appearance")
	press(t, tt, "Appearance")
	waitCommandText(t, tt, "Use dark theme")
	press(t, tt, "Use dark theme")
	if !a.Dark {
		t.Fatal("command theme")
	}
	press(t, tt, "Open search commands")
	waitCommandText(t, tt, "Use dark theme")
	press(t, tt, "Back")
	waitCommandText(t, tt, "Open activity")
	press(t, tt, "Open activity")
	if a.ActiveID != "chart" {
		t.Fatal("command route")
	}
	tt.Frame()
	if tt.HasText("Search search workspace commands") {
		t.Fatal("command did not close")
	}
}

func TestGalleryDrawerCarouselFilesAndNavigation(t *testing.T) {
	a := newStaticGallery()
	t.Cleanup(a.Dispose)
	tt := sceneTester(t, a, "drawer", "basic")
	press(t, tt, "Open basic drawer")
	press(t, tt, "Resize basic inspector")
	tt.Key(0, ui.KeyEnd)
	requireText(t, tt, "Snap 1")
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused("Open basic drawer") {
		t.Fatal("drawer focus")
	}
	tt = sceneTester(t, a, "carousel", "horizontal")
	press(t, tt, "Next horizontal review guide")
	requireText(t, tt, "Slide 2")
	press(t, tt, "Previous horizontal review guide")
	requireText(t, tt, "Slide 1")
	tt = sceneTester(t, a, "file-upload", "simulation")
	press(t, tt, "Add simulation sample")
	press(t, tt, "Start simulated upload")
	press(t, tt, "Advance progress")
	requireText(t, tt, "Simulated progress 25%")
	a.Deactivate()
	tt.Frame()
	press(t, tt, "Advance progress")
	requireText(t, tt, "Stale upload result rejected")
	a.WindowInactive = false
	press(t, tt, "Start simulated upload")
	press(t, tt, "Fail simulated upload")
	requireText(t, tt, "Simulation failed")
	tt = sceneTester(t, a, "navigation-menu", "vertical")
	press(t, tt, "Workspace settings")
	press(t, tt, "Members")
	requireText(t, tt, "Opened members")
}

func TestChartsGalleryControls(t *testing.T) {
	a := New()
	defer a.Dispose()
	if !a.Animations {
		t.Fatal("normal Gallery must demonstrate motion")
	}
	a.Advanced = newAdvanced()
	tt := ui.NewTester(func(c *ui.Context) {
		theme := nui.App(c, a.themeConfig())
		ui.Scroll(c).Fill().Padding(20).Gap(12).Children(func() { a.chartDemo(c, theme) })
	}, 1080, 820)
	choose := func(control, value string) {
		t.Helper()
		press(t, tt, control)
		press(t, tt, value)
	}
	press(t, tt, "Update data")
	tt.Advance(80 * time.Millisecond)
	if a.Advanced.ChartRevision != 1 || !tt.FramePending() {
		t.Fatal("update did not animate")
	}
	press(t, tt, "Area")
	choose("Chart stacking", "Normalized")
	choose("Chart curve", "Step before")
	choose("Chart X axis", "Time")
	if a.Advanced.ChartStack != nui.ChartStackNormalized || a.Advanced.ChartCurve != nui.ChartCurveStepBefore || a.Advanced.ChartAxis != "time" {
		t.Fatalf("chart option bindings: stack=%v curve=%v axis=%v", a.Advanced.ChartStack, a.Advanced.ChartCurve, a.Advanced.ChartAxis)
	}
	press(t, tt, "Negative values")
	press(t, tt, "Data gaps")
	press(t, tt, "Builds")
	if !a.Advanced.ChartNegative || !a.Advanced.ChartGaps || a.Advanced.Chart.SeriesVisible("build") {
		t.Fatal("data or legend bindings")
	}
	press(t, tt, "Update data")
	if a.Advanced.Chart.SeriesVisible("build") {
		t.Fatal("update reset visibility")
	}
	press(t, tt, "Donut")
	press(t, tt, "Passed")
	if a.Advanced.Chart.SliceVisible("passed") {
		t.Fatal("slice legend")
	}
	press(t, tt, "Reset data")
	if a.Advanced.ChartRevision != 0 || a.Advanced.ChartNegative || a.Advanced.ChartGaps || !a.Advanced.Chart.SliceVisible("passed") || !a.Advanced.Chart.SeriesVisible("build") {
		t.Fatal("reset")
	}
	press(t, tt, "Animate charts")
	press(t, tt, "Update data")
	tt.Advance(time.Second)
	if a.Animations || tt.FramePending() {
		t.Fatal("motion toggle")
	}
	// Removing and returning to both Cartesian and radial controls preserves identity.
	for _, kind := range []string{"Scatter", "Pie", "Line", "Bars", "Donut"} {
		press(t, tt, kind)
		tt.Frame()
		tt.Frame()
	}
}

func TestChartGalleryVisuals(t *testing.T) {
	dir := os.Getenv("NUI_CHART_ARTIFACTS")
	if dir == "" {
		t.Skip("NUI_CHART_ARTIFACTS not set")
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	scenes := []struct {
		name           string
		kind           nui.ChartKind
		curve          nui.ChartCurve
		stack          nui.ChartStackMode
		axis           string
		negative, gaps bool
	}{
		{"line", nui.ChartLine, nui.ChartCurveMonotone, nui.ChartStackNone, "category", false, false},
		{"step-gaps", nui.ChartLine, nui.ChartCurveStep, nui.ChartStackNone, "numeric", true, true},
		{"bars", nui.ChartBar, nui.ChartCurveLinear, nui.ChartStackNormalized, "category", false, false},
		{"area-time", nui.ChartArea, nui.ChartCurveMonotone, nui.ChartStackStandard, "time", false, true},
		{"area-center", nui.ChartArea, nui.ChartCurveLinear, nui.ChartStackCenter, "category", false, false},
		{"scatter", nui.ChartScatter, nui.ChartCurveLinear, nui.ChartStackNone, "numeric", true, false},
		{"pie", nui.ChartPie, nui.ChartCurveLinear, nui.ChartStackNone, "category", false, false},
		{"donut", nui.ChartDonut, nui.ChartCurveLinear, nui.ChartStackNone, "category", false, false},
	}
	for _, dark := range []bool{false, true} {
		for _, scene := range scenes {
			a := newStaticGallery()
			a.Advanced, a.Dark = newAdvanced(), dark
			a.Advanced.ChartKind, a.Advanced.ChartCurve, a.Advanced.ChartStack, a.Advanced.ChartAxis = scene.kind, scene.curve, scene.stack, scene.axis
			a.Advanced.ChartNegative, a.Advanced.ChartGaps = scene.negative, scene.gaps
			a.Advanced.updateChartData()
			tt := ui.NewTester(func(c *ui.Context) {
				theme := nui.App(c, a.themeConfig())
				ui.Scroll(c).Fill().Padding(20).Gap(12).Children(func() { a.chartDemo(c, theme) })
			}, 1080, 920)
			tt.Move(0, 0)
			path := filepath.Join(dir, fmt.Sprintf("%s-dark-%t.png", scene.name, dark))
			f, err := os.Create(path)
			if err != nil {
				t.Fatal(err)
			}
			err = png.Encode(f, tt.Image())
			closeErr := f.Close()
			if err != nil {
				t.Fatal(err)
			}
			if closeErr != nil {
				t.Fatal(closeErr)
			}
			a.Dispose()
		}
	}
}

func TestGalleryTreeCancellationAndStableSelection(t *testing.T) {
	a := newStaticGallery()
	t.Cleanup(a.Dispose)
	tt := sceneTester(t, a, "tree", "lazy")
	press(t, tt, "Load examples")
	tt.Key(0, ui.KeyRight)
	requireTextContains(t, tt, "Simulated load pending")
	a.Navigate("button")
	tt.Frame()
	press(t, tt, "Complete tree load")
	requireTextContains(t, tt, "Stale tree result rejected")
	a.Navigate("tree")
	tt.Frame()
	press(t, tt, "Load examples")
	tt.Key(0, ui.KeyRight)
	press(t, tt, "Complete tree load")
	requireTextContains(t, tt, "Examples loaded")
	requireText(t, tt, "Button example")
	press(t, tt, "Button example")
	requireTextContains(t, tt, "1 selected")
	press(t, tt, "lazy flat rows")
	requireTextContains(t, tt, "1 selected")
	requireText(t, tt, "Button example")
	a.Deactivate()
	tt.Frame()
	requireTextContains(t, tt, "1 selected")
}

func TestGalleryNumberOrientation(t *testing.T) {
	a := newStaticGallery()
	t.Cleanup(a.Dispose)
	tt := sceneTester(t, a, "input-number", "bounded")
	press(t, tt, "bounded seats")
	tt.Type("3")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("-")
	press(t, tt, "Number orientation")
	press(t, tt, "vertical")
	requireText(t, tt, "Value: {3 true}")
	press(t, tt, "Increase bounded seats")
	requireText(t, tt, "Value: {0 true}")
	press(t, tt, "Increase bounded seats")
	requireText(t, tt, "Value: {0.5 true}")
	press(t, tt, "Number orientation")
	press(t, tt, "horizontal")
	press(t, tt, "Decrease bounded seats")
	requireText(t, tt, "Value: {0 true}")
}

func TestGallerySelectionAndColor(t *testing.T) {
	a := newStaticGallery()
	t.Cleanup(a.Dispose)
	tt := sceneTester(t, a, "select-menu", "single")
	press(t, tt, "single members menu")
	press(t, tt, "Search single members menu")
	tt.Type("Ada")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	requireText(t, tt, "Selected IDs: [ada]")
	tt = sceneTester(t, a, "color-picker", "palette")
	press(t, tt, "palette accent A")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("128")
	tt.Frame()
	requireText(t, tt, "Color: {34 197 94 128")
	tt = sceneTester(t, a, "input-date", "calendar")
	press(t, tt, "Choose calendar release date")
	press(t, tt, "calendar release date calendar 2026-11-15")
	requireText(t, tt, "Date: {2026-11-15 true}")
	tt.SetLocale("zh-Hans")
	requireText(t, tt, "Date: {2026-11-15 true}")
	tt.SetLocale("en")
	requireText(t, tt, "Date: {2026-11-15 true}")
}

func TestGalleryListboxEmptyAndDisabled(t *testing.T) {
	a := newStaticGallery()
	t.Cleanup(a.Dispose)
	tt := sceneTester(t, a, "listbox", "states")
	requireText(t, tt, "Empty list")
	requireText(t, tt, "No members")
	requireText(t, tt, "Disabled list")
	requireText(t, tt, "Disabled selected IDs: [lin] · 0 changes")
	press(t, tt, "Ada Lovelace")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	requireText(t, tt, "Disabled selected IDs: [lin] · 0 changes")
	if tt.Focused("Disabled members list") {
		t.Fatal("disabled list accepted focus")
	}
	tt.SetSize(720, 820)
	tt.SetPreferences(ui.Preferences{TextScale: 1.5, ReduceMotion: true})
	tt.Frame()
	requireText(t, tt, "No members")
	requireText(t, tt, "Disabled selected IDs: [lin] · 0 changes")
	captureGallery(t, tt, "listbox-empty-and-disabled")
}

func TestGalleryPopulatedReadOnlyExamples(t *testing.T) {
	a := newStaticGallery()
	t.Cleanup(a.Dispose)
	for _, sample := range []struct {
		id, label, summary string
		covered            bool // the PIN slots take the press for the named editor
	}{
		{"pin-input", "states verification code", "Read-only code: 1234 · Disabled code: 1234", true},
		{"input-date", "states release date month", "Date: {2026-11-05 true}", false},
		{"input-time", "states reminder hour", "Time: {09:30:00 true}", false},
	} {
		t.Run(sample.id, func(t *testing.T) {
			tt := sceneTester(t, a, sample.id, "states")
			requireText(t, tt, sample.summary)
			if sample.covered {
				pressOver(t, tt, sample.label)
			} else {
				press(t, tt, sample.label)
			}
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Type("99")
			tt.Key(0, ui.KeyUp)
			tt.Key(0, ui.KeyBackspace)
			tt.Frame()
			requireText(t, tt, sample.summary)
		})
	}
	tt := sceneTester(t, a, "input-menu", "states")
	requireInput(t, tt, "Read-only search", "Team")
	tt.Type("Blocked")
	tt.Key(0, ui.KeyBackspace)
	requireInput(t, tt, "Read-only search", "Team")
}

func TestGalleryEmptyExamplesRecover(t *testing.T) {
	a := newStaticGallery()
	t.Cleanup(a.Dispose)
	tt := sceneTester(t, a, "select", "empty")
	requireText(t, tt, "Choose a plan")
	press(t, tt, "Unselected plan")
	press(t, tt, "Personal")
	requireText(t, tt, "Personal")
	requireText(t, tt, "No options available")
	captureGallery(t, tt, "select-empty-and-unselected")

	tt = sceneTester(t, a, "table", "empty")
	requireText(t, tt, "No workspace records")
	press(t, tt, "Select first record")
	requireTextContains(t, tt, "0 rows · 0 selected")
	press(t, tt, "Add sample record")
	if tt.HasText("No workspace records") {
		t.Fatal("empty message survived adding a record")
	}
	requireText(t, tt, "Workspace 00001")
	press(t, tt, "Select first record")
	requireTextContains(t, tt, "1 rows · 1 selected")
	press(t, tt, "Remove sample record")
	requireText(t, tt, "No workspace records")
	requireTextContains(t, tt, "0 rows · 0 selected")
	tt.SetSize(720, 820)
	tt.SetPreferences(ui.Preferences{TextScale: 1.5, ReduceMotion: true})
	captureGallery(t, tt, "table-empty-restored")
}

func TestGalleryFormValidationCancellationAndRecovery(t *testing.T) {
	a := newStaticGallery()
	t.Cleanup(a.Dispose)
	tt := sceneTester(t, a, "form", "validation")
	press(t, tt, "Submit validation")
	requireText(t, tt, "Workspace name is required")
	press(t, tt, "validation workspace name")
	tt.Type("Native workspace")
	press(t, tt, "Submit validation")
	requireText(t, tt, "Workspace submitted · 1 successful submissions")
	tt = sceneTester(t, a, "form", "async")
	press(t, tt, "Submit async")
	requireText(t, tt, "Simulated request pending")
	a.Deactivate()
	tt.Frame()
	press(t, tt, "Complete simulated request")
	requireText(t, tt, "Stale request rejected · 0 successful submissions")
	a.WindowInactive = false
	press(t, tt, "Submit async")
	press(t, tt, "Complete simulated request")
	requireText(t, tt, "Simulated request completed · 1 successful submissions")
}

func TestGalleryRangeOrientationAndCommit(t *testing.T) {
	a := newStaticGallery()
	t.Cleanup(a.Dispose)
	tt := sceneTester(t, a, "slider", "range")
	press(t, tt, "Range orientation")
	press(t, tt, "vertical")
	focus(t, tt, "Workspace range minimum")
	tt.Key(0, ui.KeyUp)
	requireText(t, tt, "Confirmed: 25 – 70")
	press(t, tt, "Reverse range")
	focus(t, tt, "Workspace range minimum")
	tt.Key(0, ui.KeyUp)
	requireText(t, tt, "Confirmed: 20 – 70")
}

func TestNarrowSectionsDoNotOverlap(t *testing.T) {
	a := newStaticGallery()
	t.Cleanup(a.Dispose)
	a.Navigate("input")
	tt := ui.NewTester(a.View, 720, 900)
	tt.SetPreferences(ui.Preferences{TextScale: 1.5, ReduceMotion: true})
	input := galleryBounds(t, tt, "Workspace name")
	next := galleryBounds(t, tt, "Outline input")
	if next.Y < input.Y+input.H {
		t.Fatalf("overlap: %v %v", input, next)
	}
}

// pressOver scrolls label into view and clicks the center of its box for
// whatever covers it there, as the PIN slots drawn over their hidden editor.
// Use press wherever label itself takes the click.
func pressOver(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	r := scrollIntoView(t, tt, label)
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
}

func requireInput(t *testing.T, tt *ui.Tester, label, value string) {
	t.Helper()
	press(t, tt, label)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(ui.Ctrl, ui.KeyC)
	if got := tt.Clipboard(); got != value {
		t.Fatalf("%s value %q, want %q", label, got, value)
	}
}

func focus(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	for range 120 {
		if tt.Focused(label) {
			return
		}
		tt.Key(0, ui.KeyTab)
	}
	t.Fatalf("could not focus %q", label)
}

func TestGalleryNestedModalEscapeAndDraft(t *testing.T) {
	a := newStaticGallery()
	t.Cleanup(a.Dispose)
	tt := sceneTester(t, a, "modal", "nested")
	press(t, tt, "Edit workspace")
	press(t, tt, "Dialog workspace name")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Modal 中文 draft")
	press(t, tt, "Dialog plan")
	tt.Key(0, ui.KeyEscape)
	requireText(t, tt, "Dialog workspace name")
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused("Edit workspace") {
		t.Fatal("modal did not restore trigger focus")
	}
	press(t, tt, "Edit workspace")
	requireInput(t, tt, "Dialog workspace name", "Modal 中文 draft")
	a.Deactivate()
	tt.Frame()
	if tt.HasText("Dialog workspace name") {
		t.Fatal("hidden page retained modal")
	}
	a.WindowInactive = false
	press(t, tt, "Edit workspace")
	requireInput(t, tt, "Dialog workspace name", "Modal 中文 draft")
}

func TestGalleryToastActionsAndCleanup(t *testing.T) {
	a := newStaticGallery()
	t.Cleanup(a.Dispose)
	tt := sceneTester(t, a, "toast", "actions")
	press(t, tt, "Show action toast")
	press(t, tt, "Review")
	requireText(t, tt, "Reviews: 1 · Closed: 0")
	press(t, tt, "Done")
	requireText(t, tt, "Reviews: 1 · Closed: 1")
	press(t, tt, "Show action toast")
	a.Deactivate()
	tt.Frame()
	if tt.HasText("Workspace ready") {
		t.Fatal("toast survived deactivation")
	}
}

func TestGalleryManualTabsAndAccordion(t *testing.T) {
	a := newStaticGallery()
	t.Cleanup(a.Dispose)
	tt := sceneTester(t, a, "tabs", "manual")
	press(t, tt, "Overview")
	tt.Key(0, ui.KeyRight)
	requireText(t, tt, "Selected: overview · Changes: 0")
	tt.Key(0, ui.KeyEnter)
	requireText(t, tt, "Selected: settings · Changes: 1")
	press(t, tt, "manual tab draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Persistent tab edit")
	press(t, tt, "Overview")
	press(t, tt, "Settings")
	requireInput(t, tt, "manual tab draft", "Persistent tab edit")
	tt = sceneTester(t, a, "accordion", "multiple")
	press(t, tt, "Version history")
	requireText(t, tt, "Open IDs: [access history]")
	press(t, tt, "Billing settings")
	requireText(t, tt, "Open IDs: [access history]")
}

func TestGalleryPopoverFocusAndIndependentScroll(t *testing.T) {
	a := newStaticGallery()
	t.Cleanup(a.Dispose)
	tt := sceneTester(t, a, "popover", "click")
	press(t, tt, "Open click popover")
	press(t, tt, "click popover plan")
	tt.Key(0, ui.KeyEscape)
	requireText(t, tt, "Close click popover")
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused("Open click popover") {
		t.Fatal("popover failed to restore focus")
	}
	a.Navigate("scroll-area")
	tt = ui.NewTester(a.View, 1080, 900)
	firstLabel := "Long vertical list · Row 03 / 独立滚动区域"
	otherLabel := "Wide scrollbar · Row 01 / 独立滚动区域"
	first, other := galleryBounds(t, tt, firstLabel), galleryBounds(t, tt, otherLabel)
	tt.Scroll(first.X+30, first.Y+10, 0, 20)
	tt.Frame()
	moved, unchanged := galleryBounds(t, tt, firstLabel), galleryBounds(t, tt, otherLabel)
	if moved.Y >= first.Y || unchanged.Y != other.Y {
		t.Fatalf("scroll leaked between models: %v -> %v; %v -> %v", first, moved, other, unchanged)
	}
}

func TestGalleryButtonActivationAndBlockedCallbacks(t *testing.T) {
	a := newStaticGallery()
	t.Cleanup(a.Dispose)
	tt := sceneTester(t, a, "button", "usage")
	press(t, tt, "Save changes")
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	requireText(t, tt, "Saved 3 times")
	a.Dark = true
	tt.Frame()
	requireText(t, tt, "Saved 3 times")
	tt = sceneTester(t, a, "button", "states")
	press(t, tt, "Disabled")
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	press(t, tt, "Loading")
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	requireText(t, tt, "Blocked callbacks: 0")
}

func TestGalleryInheritedFieldsAndDisabledChoices(t *testing.T) {
	a := newStaticGallery()
	t.Cleanup(a.Dispose)
	tt := sceneTester(t, a, "form-field", "inheritance")
	press(t, tt, "Locked team")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Blocked edit")
	requireText(t, tt, "Value: Locked workspace")
	tt = sceneTester(t, a, "field-group", "inheritance")
	press(t, tt, "Validate inheritance")
	requireText(t, tt, "Not submitted")
	press(t, tt, "Large disabled group name")
	tt.Type("Blocked")
	requireText(t, tt, "Value: Workspace")
	tt = sceneTester(t, a, "checkbox-group", "selection")
	press(t, tt, "Test")
	press(t, tt, "Deploy")
	press(t, tt, "Preview")
	requireText(t, tt, "Selected IDs: [build test] · Changes: 1")
	press(t, tt, "Build")
	press(t, tt, "Preview")
	requireText(t, tt, "Selected IDs: [test preview] · Changes: 3")
	tt = sceneTester(t, a, "radio-group", "selection")
	press(t, tt, "Test")
	requireText(t, tt, "Selected ID: test · Changes: 1")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeySpace)
	requireText(t, tt, "Selected ID: build · Changes: 2")
}

func TestGalleryCheckboxExplainsSharedLoadingOption(t *testing.T) {
	a := newStaticGallery()
	t.Cleanup(a.Dispose)
	tt := sceneTester(t, a, "checkbox", "states")
	press(t, tt, "Locked checkbox")
	requireText(t, tt, "Disabled: true · Shared loading value: false")
	press(t, tt, "Checkbox ignores Loading")
	requireText(t, tt, "Disabled: true · Shared loading value: true")
	tt.Key(0, ui.KeySpace)
	requireText(t, tt, "Disabled: true · Shared loading value: false")
}

func TestGalleryCheckboxIconScenariosRemainInteractive(t *testing.T) {
	a := newStaticGallery()
	t.Cleanup(a.Dispose)
	tt := sceneTester(t, a, "checkbox", "tri-state")
	press(t, tt, "Custom mixed icon")
	requireText(t, tt, "Check state: 2")
	press(t, tt, "Select all files")
	requireText(t, tt, "Check state: 1")
	press(t, tt, "Reset mixed state")
	requireText(t, tt, "Check state: 2")
	tt = sceneTester(t, a, "checkbox", "hidden-icons")
	press(t, tt, "Workspace alerts")
	press(t, tt, "No automatic icon")
	press(t, tt, "Icon only choice")
	requireText(t, tt, "Hidden choices: [true true true]")
	tt.Key(0, ui.KeySpace)
	requireText(t, tt, "Hidden choices: [true true false]")
}

func TestGalleryControlledInputsAndIsolation(t *testing.T) {
	a := newStaticGallery()
	t.Cleanup(a.Dispose)
	tt := sceneTester(t, a, "checkbox", "boolean")
	press(t, tt, "Accept terms")
	requireText(t, tt, "Checked: true · Changes: 1")
	tt.Key(0, ui.KeySpace)
	requireText(t, tt, "Checked: false · Changes: 2")
	tt = sceneTester(t, a, "switch", "controlled")
	press(t, tt, "Email notifications")
	requireText(t, tt, "Notifications: false · Changes: 1")
	tt = sceneTester(t, a, "switch", "states")
	press(t, tt, "Loading switch")
	tt.Key(0, ui.KeySpace)
	press(t, tt, "Disabled switch")
	requireText(t, tt, "Disabled: true · Loading: false")
	press(t, tt, "Toggle loading state")
	press(t, tt, "Loading switch")
	requireText(t, tt, "Disabled: true · Loading: true")
	tt.Key(0, ui.KeySpace)
	requireText(t, tt, "Busy: false · Changes: 2")
	press(t, tt, "Toggle loading state")
	press(t, tt, "Loading switch")
	requireText(t, tt, "Busy: true · Changes: 2")
	tt = sceneTester(t, a, "select-menu", "single")
	press(t, tt, "single members menu")
	press(t, tt, "Search single members menu")
	tt.Type("Ada")
	press(t, tt, "Ada Lovelace")
	requireText(t, tt, "Selected IDs: [ada]")
	press(t, tt, "single members menu")
	requireText(t, tt, "Grace Hopper")
	tt.Key(0, ui.KeyEscape)
	tt = sceneTester(t, a, "input", "usage")
	press(t, tt, "Workspace name")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Independent 中文 draft")
	tt = sceneTester(t, a, "input", "variants")
	if tt.HasText("Independent 中文 draft") {
		t.Fatal("scenes share draft")
	}
	tt = sceneTester(t, a, "input", "usage")
	requireText(t, tt, "Current value: Independent 中文 draft")
}
