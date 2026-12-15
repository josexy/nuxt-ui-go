package gallery

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
)

func startNative(t *testing.T, width float32) (*State, *ui.Tester) {
	t.Helper()
	a := New()
	a.Animations.Set(false)
	tt := ui.NewTester(a.View, width, 820)
	t.Cleanup(func() { tt.Close(); a.Dispose() })
	return a, tt
}
func cleanNative(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if got := tt.Untracked(); len(got) > 0 {
		t.Fatal("untracked", got)
	}
	if got := tt.OwnedWrites(); len(got) > 0 {
		t.Fatal("owned writes", got)
	}
	if got := tt.StaticEffects(); len(got) > 0 {
		t.Fatal("static effects", got)
	}
	if got := tt.DisposedMemos(); len(got) > 0 {
		t.Fatal("disposed memos", got)
	}
}
func nativeClick(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	a, ok := tt.AccessNamed(name)
	if !ok {
		t.Fatalf("missing %q: %q", name, tt.Texts())
	}
	tt.ClickAt(ui.Point{X: a.Bounds.X + min(float32(4), a.Bounds.W/2), Y: a.Bounds.Y + a.Bounds.H/2})
}

func TestGalleryNativeCatalogLifecycleAndLandmarks(t *testing.T) {
	a, tt := startNative(t, 1080)
	if len(showcase.Catalog()) != 75 || len(directory) != 78 {
		t.Fatal("catalog incomplete")
	}
	for _, demo := range directory {
		t.Run(demo.ID, func(t *testing.T) {
			if !a.Navigate(demo.ID) {
				t.Fatal("navigation")
			}
			tt.Frame()
			tt.Advance(time.Second)
			if !tt.HasText(demo.Name) {
				t.Fatal("missing heading")
			}
			count := map[ui.AccessRole]int{}
			for _, info := range tt.AccessAll() {
				count[info.Role]++
			}
			for _, role := range []ui.AccessRole{ui.RoleMain, ui.RoleBanner, ui.RoleContentInfo} {
				if count[role] != 1 {
					t.Fatalf("landmark %v count %d", role, count[role])
				}
			}
			p := a.pages[demo.ID]
			p.controls.Set(true)
			tt.Frame()
			p.controls.Set(false)
			tt.Frame()
			cleanNative(t, tt)
		})
	}
}

func TestGalleryNativeWorkspaceAndCompositions(t *testing.T) {
	a, tt := startNative(t, 1080)
	a.Navigate("example/workspace")
	tt.Frame()
	nativeClick(t, tt, "Save workspace")
	nativeClick(t, tt, "Add example document")
	nativeClick(t, tt, "Foundation component notes")
	if !tt.HasText("Document opened") {
		t.Fatal("workspace link")
	}
	nativeClick(t, tt, "Remove document")
	if !tt.HasText("No documents yet") {
		t.Fatal("document removal")
	}
	nativeClick(t, tt, "Preferences")
	if a.ActiveID.Peek() != "theme" {
		t.Fatal("preferences route")
	}
	a.Navigate("example/settings")
	tt.Frame()
	nativeClick(t, tt, "Edit profile")
	nativeClick(t, tt, "Profile name")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Composed profile")
	nativeClick(t, tt, "Apply profile")
	tt.Advance(6 * time.Second)
	a.Navigate("example/task-browser")
	tt.Frame()
	nativeClick(t, tt, "Task 00001")
	nativeClick(t, tt, "Edit task")
	nativeClick(t, tt, "Task name")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Composed task")
	nativeClick(t, tt, "Save task")
	a.Navigate("example/settings")
	tt.Frame()
	nativeClick(t, tt, "Edit profile")
	field, _ := tt.AccessByRole(ui.RoleTextField, "Profile name *")
	if field.Value != "Composed profile" {
		t.Fatal("composed page cache", field.Value, tt.Texts())
	}
	a.Deactivate()
	tt.Frame()
	cleanNative(t, tt)
}

func TestGalleryNativeRenderLayouts(t *testing.T) {
	output := os.Getenv("NUI_GALLERY_OUT")
	if output == "" {
		t.Skip("set NUI_GALLERY_OUT for native layout review")
	}
	for _, width := range []float32{720, 1080} {
		a, tt := startNative(t, width)
		for _, id := range []string{"button", "input", "chart", "sidebar", "tree", "example/workspace", "example/settings", "example/task-browser"} {
			a.Navigate(id)
			tt.Frame()
			for _, mode := range []string{"light", "dark"} {
				a.Mode.Set(mode)
				tt.Frame()
				tt.Advance(time.Second)
				path := filepath.Join(output, fmt.Sprintf("%s-%g-%s.png", strings.ReplaceAll(id, "/", "-"), width, mode))
				if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
					t.Fatal(err)
				}
				file, err := os.Create(path)
				if err != nil {
					t.Fatal(err)
				}
				err = png.Encode(file, tt.Image())
				closeErr := file.Close()
				if err != nil {
					t.Fatal(err)
				}
				if closeErr != nil {
					t.Fatal(closeErr)
				}
			}
		}
		cleanNative(t, tt)
	}
}

func TestGalleryNativeDraftParametersAndWindowIsolation(t *testing.T) {
	a, tt := startNative(t, 1080)
	a.Navigate("input")
	tt.Frame()
	nativeClick(t, tt, "Project name")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Kept gallery draft")
	first := a.pages["input"]
	// Switching demos replaces the page. Resizing its input should only restyle it.
	before := len(tt.Remakes())
	if err := a.SetParameter("size", "lg"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	for _, r := range tt.Remakes()[before:] {
		if r.Remade() {
			t.Errorf("changing input size rebuilt %s (%s)", r.At, r.Cause)
		}
	}
	if !tt.Focused("Project name") {
		t.Fatal("parameter changed focus")
	}
	a.Navigate("button")
	tt.Frame()
	a.Navigate("input")
	tt.Frame()
	if first != a.pages["input"] {
		t.Fatal("page model replaced")
	}
	input, ok := tt.AccessByRole(ui.RoleTextField, "Project name")
	if !ok || input.Value != "Kept gallery draft" {
		t.Fatal("draft lost", input)
	}
	b, tb := startNative(t, 1080)
	b.Navigate("input")
	tb.Frame()
	other, _ := tb.AccessByRole(ui.RoleTextField, "Project name")
	if other.Value == input.Value || b.pages["input"] == first {
		t.Fatal("window state leaked")
	}
	if a.Navigate("unknown") || a.ActiveID.Peek() != "input" {
		t.Fatal("unknown route mutated state")
	}
	a.Deactivate()
	tt.Frame()
	a.Activate()
	tt.Frame()
	input, _ = tt.AccessByRole(ui.RoleTextField, "Project name")
	if input.Value != "Kept gallery draft" {
		t.Fatal("hidden draft")
	}
	cleanNative(t, tt)
	cleanNative(t, tb)
}

func TestGalleryNativeDirectoryAndTheme(t *testing.T) {
	a, tt := startNative(t, 720)
	title, found := tt.Find("NuxtUI Go Gallery")
	search, ok := tt.AccessByRole(ui.RoleButton, "Search commands")
	if !found || !ok || title.H > search.Bounds.H || title.X+title.W > search.Bounds.X {
		t.Fatalf("toolbar squeezed or overlapped the title: title=%v search=%v", title, search.Bounds)
	}
	nativeClick(t, tt, "Open component directory")
	nativeClick(t, tt, "Search components")
	tt.Type("toggle")
	if !tt.HasText("ToggleGroup") {
		t.Fatal("directory search")
	}
	nativeClick(t, tt, "Toggle")
	if a.ActiveID.Peek() != "toggle" || a.Sidebar.Open.Peek() {
		t.Fatal("mobile navigation did not close")
	}
	tt.Frame()
	tt.Advance(time.Second)
	a.Primary.Set("black")
	a.Mode.Set("dark")
	tt.Frame()
	a.Navigate("app")
	tt.Frame()
	if err := a.SetParameter("label", "Local preview"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.Mode.Peek() != "dark" || a.Primary.Peek() != "black" {
		t.Fatal("preview changed outer theme")
	}
	if !strings.Contains(strings.Join(tt.Texts(), " "), "Local preview") {
		t.Fatal("app preview")
	}
	cleanNative(t, tt)
}

func TestGalleryDirectoryIcons(t *testing.T) {
	for _, collapsed := range []bool{false, true} {
		items := directoryItems("", collapsed)
		if len(items) != len(directory) {
			t.Fatalf("collapsed=%t: got %d directory items, want %d", collapsed, len(items), len(directory))
		}
		for _, item := range items {
			if (item.Icon != nil) != collapsed || item.Label == "" {
				t.Errorf("collapsed=%t: %s has icon=%t, label=%q", collapsed, item.ID, item.Icon != nil, item.Label)
			}
		}
	}
}

func TestGalleryNativePaletteAndSidebarControls(t *testing.T) {
	a, tt := startNative(t, 1080)
	nativeClick(t, tt, "Primary color")
	tt.Resize(980, 820)
	tt.Frame()
	tt.Key(0, ui.KeyHome)
	for range slices.Index(showcase.PrimaryColors(), "blue") {
		tt.Key(0, ui.KeyDown)
	}
	tt.Key(0, ui.KeyEnter)
	if a.Primary.Peek() != "blue" {
		t.Fatal("primary chooser")
	}
	nativeClick(t, tt, "Neutral color")
	nativeClick(t, tt, "zinc")
	nativeClick(t, tt, "Appearance")
	nativeClick(t, tt, "system")
	nativeClick(t, tt, "Compact")
	tt.SetDark(true)
	tt.Frame()
	if a.Mode.Peek() != "system" || a.Neutral.Peek() != "zinc" || !a.Compact.Peek() {
		t.Fatal("theme controls")
	}
	resize, _ := tt.AccessNamed("Resize gallery sidebar")
	tt.ClickAt(ui.Point{X: resize.Bounds.X + resize.Bounds.W/2, Y: resize.Bounds.Y + resize.Bounds.H/2})
	tt.Key(0, ui.KeyRight)
	if !a.Sidebar.Width.Peek().Set {
		t.Fatal("resize control")
	}
	width := a.Sidebar.Width.Peek()
	nativeClick(t, tt, "Toggle gallery sidebar")
	if !a.SidebarCollapsed.Peek() {
		t.Fatal("collapse")
	}
	nativeClick(t, tt, "Theme")
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("Container") {
		t.Fatal("collapsed directory lost keyboard navigation")
	}
	tt.Key(0, ui.KeyEnter)
	if a.ActiveID.Peek() != "container" {
		t.Fatal("collapsed item did not activate")
	}
	a.Navigate("sidebar")
	tt.Frame()
	if a.Sidebar.Width.Peek() != width || !a.SidebarCollapsed.Peek() {
		t.Fatal("layout example changed shell")
	}
	nativeClick(t, tt, "Toggle gallery sidebar")
	if row, ok := tt.AccessByRole(ui.RoleButton, "Sidebar"); !ok || !row.Selected {
		t.Fatal("expanding the directory lost the active item")
	}
	tt.Resize(720, 820)
	tt.Frame()
	nativeClick(t, tt, "Open component directory")
	tt.Key(0, ui.KeyEscape)
	if a.Sidebar.Open.Peek() || !tt.Focused("Open component directory") {
		t.Fatal("mobile close/focus")
	}
	cleanNative(t, tt)
}

func TestGalleryNativeActionsCommandsAndTransientCleanup(t *testing.T) {
	a, tt := startNative(t, 1080)
	nativeClick(t, tt, "Save changes")
	if !tt.HasText("Clicked 1 times") {
		t.Fatal("button action")
	}
	if err := a.SetParameter("disabled", true); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	nativeClick(t, tt, "Save changes")
	if !tt.HasText("Clicked 1 times") {
		t.Fatal("disabled callback")
	}
	tt.Key(ui.Ctrl, ui.KeyK)
	tt.Type("Open Chart")
	tt.Key(0, ui.KeyEnter)
	if a.ActiveID.Peek() != "chart" || a.CommandsOpen.Peek() {
		t.Fatal("command routing")
	}
	a.Navigate("modal")
	tt.Frame()
	nativeClick(t, tt, "Open dialog")
	nativeClick(t, tt, "Project name")
	tt.Type("Kept modal draft")
	a.Navigate("button")
	tt.Frame()
	a.Navigate("modal")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTextField, "Project name"); ok {
		t.Fatal("leftover modal reopened")
	}
	nativeClick(t, tt, "Open dialog")
	if field, _ := tt.AccessByRole(ui.RoleTextField, "Project name"); field.Value != "Kept modal draft" {
		t.Fatal("modal draft lost", field.Value)
	}
	a.Deactivate()
	tt.Frame()
	a.Activate()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTextField, "Project name"); ok {
		t.Fatal("hidden window reopened dialog")
	}
	cleanNative(t, tt)
}

func TestGalleryNativeToastActionsAndHideCleanup(t *testing.T) {
	a, tt := startNative(t, 1080)
	a.Navigate("toast")
	tt.Frame()
	if err := a.SetParameter("persistent", true); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	nativeClick(t, tt, "Show notification")
	tt.Advance(time.Second)
	nativeClick(t, tt, "Undo")
	if !tt.HasText("Published: 1 · Actions: 1 · Closed: 1") {
		t.Fatal("native toast action")
	}
	nativeClick(t, tt, "Show notification")
	a.Deactivate()
	tt.Frame()
	tt.Advance(time.Second)
	if _, ok := tt.AccessNamed("Undo"); ok {
		t.Fatal("hidden page retained notification")
	}
	a.Activate()
	tt.Frame()
	if !tt.HasText("Published: 2 · Actions: 1 · Closed: 2") {
		t.Fatal("hide close count")
	}
	if err := a.SetParameter("position", "top-left"); err != nil {
		t.Fatal(err)
	}
	if err := a.SetParameter("width", float64(300)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	nativeClick(t, tt, "Show notification")
	tt.Advance(time.Second)
	undo, _ := tt.AccessNamed("Undo")
	if undo.Bounds.X > 300 || undo.Bounds.Y > 300 {
		t.Fatal("host did not follow toast parameters", undo.Bounds)
	}
	a.Navigate("example/settings")
	tt.Frame()
	nativeClick(t, tt, "Edit profile")
	nativeClick(t, tt, "Apply profile")
	tt.Advance(time.Second)
	toast, ok := tt.AccessByRole(ui.RoleStatus, "Profile updated")
	if !ok || toast.Bounds.X < 580 || toast.Bounds.Y < 500 {
		t.Fatal("transient toast viewport leaked after page navigation", toast.Bounds)
	}
	cleanNative(t, tt)
}

func TestGalleryNativeFileAdmissionIsolatedBetweenWindows(t *testing.T) {
	a, ta := startNative(t, 1080)
	b, tb := startNative(t, 1080)
	a.Navigate("file-upload")
	b.Navigate("file-upload")
	ta.Frame()
	tb.Frame()
	nativeClick(t, ta, "Project files")
	deadline := time.Now().Add(3 * time.Second)
	for !ta.HasText("Changes: 1 · Rejected: 1") && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
		ta.Frame()
	}
	if !ta.HasText("notes.txt") || !ta.HasText("application.exe") || tb.HasText("notes.txt") {
		t.Fatal("file admission/rules/isolation")
	}
	nativeClick(t, ta, "Remove README.md")
	tb.Frame()
	if ta.HasText("README.md") || !tb.HasText("README.md") {
		t.Fatal("file removal leaked")
	}
	a.Navigate("button")
	ta.Frame()
	a.Navigate("file-upload")
	ta.Frame()
	if !ta.HasText("notes.txt") {
		t.Fatal("file snapshot lost on remount")
	}
	cleanNative(t, ta)
	cleanNative(t, tb)
}

func TestGalleryNativeTableSelectionAndEmptyRecovery(t *testing.T) {
	a, tt := startNative(t, 1080)
	a.Navigate("table")
	tt.Frame()
	nativeClick(t, tt, "Documentation")
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText("Sort changes: 0 · Table changes: 1 · Activated: Documentation") {
		t.Fatal("table user action")
	}
	a.Mode.Set("dark")
	tt.Frame()
	nativeClick(t, tt, "Sort Project descending")
	if row, ok := tt.AccessByRole(ui.RoleRow, "Documentation"); !ok || !row.Selected {
		t.Fatal("stable selected row")
	}
	if err := a.SetParameter("empty", true); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := a.SetParameter("empty", false); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if row, ok := tt.AccessByRole(ui.RoleRow, "Documentation"); !ok || !row.Selected {
		t.Fatal("application selection did not survive empty view")
	}
	nativeClick(t, tt, "Add a project")
	if !tt.HasText("Project 4") {
		t.Fatal("new table data")
	}
	cleanNative(t, tt)
}

func TestGalleryNativeDecimalAndDirectory(t *testing.T) {
	a, tt := startNative(t, 1080)
	nativeClick(t, tt, "Open component directory")
	if a.Sidebar.Open.Peek() {
		t.Error("desktop trigger opened the mobile drawer")
	}
	a.Navigate("slider")
	tt.Frame()
	p := a.pages["slider"]
	p.controls.Set(true)
	tt.Frame()
	if err := tt.Focus("Parameter Step"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("0.5")
	tt.Key(0, ui.KeyEnter)
	check := func(want float64) {
		t.Helper()
		if got := p.config.Settings().Values["step"]; got != want {
			t.Errorf("preview step %v, want %v", got, want)
		}
	}
	check(.5)
	tt.Command("undo")
	check(5)
	tt.Command("redo")
	check(.5)
	cleanNative(t, tt)
}

func TestGalleryNativeParameterValidationAndTextHistory(t *testing.T) {
	a, tt := startNative(t, 1080)
	a.Navigate("input")
	tt.Frame()
	p := a.pages["input"]
	p.controls.Set(true)
	tt.Frame()
	if err := tt.Focus("Parameter Label"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type(strings.Repeat("界", 700))
	if p.parameterError.Peek() == "" || p.config.Settings().Values["label"] != "Project name" {
		t.Fatal("invalid parameter reached preview")
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Short label")
	if p.parameterError.Peek() != "" || p.config.Settings().Values["label"] != "Short label" {
		t.Fatal("parameter did not recover")
	}
	tt.Command("undo")
	if p.parameterError.Peek() == "" {
		t.Fatal("native undo did not revalidate parameter")
	}
	cleanNative(t, tt)
}
