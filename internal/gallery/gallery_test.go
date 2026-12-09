//go:build nui_legacy

package gallery

import (
	"fmt"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func newStaticGallery() *State { a := New(); a.Animations = false; return a }

func press(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	scrollIntoView(t, tt, label)
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
}

func scrollIntoView(t *testing.T, tt *ui.Tester, label string) ui.Rect {
	t.Helper()
	for range 12 {
		bounds, ok := tt.Find(label)
		if !ok {
			t.Fatalf("missing %q", label)
		}
		height := float32(tt.Image().Bounds().Dy())
		if bounds.Y >= 0 && bounds.Y+bounds.H <= height {
			return bounds
		}
		delta := bounds.Y + bounds.H - height + 80
		if bounds.Y < 0 {
			delta = bounds.Y - 80
		}
		tt.Scroll(bounds.X+bounds.W/2, height/2, 0, delta)
		tt.Frame()
	}
	t.Fatalf("could not scroll %q into view", label)
	return ui.Rect{}
}

func requireText(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	if !tt.HasText(text) {
		t.Fatalf("missing %q in %v", text, tt.Texts())
	}
}

func requireTextContains(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	for _, v := range tt.Texts() {
		if strings.Contains(v, text) {
			return
		}
	}
	t.Fatalf("missing text containing %q in %v", text, tt.Texts())
}

func sceneTester(t *testing.T, a *State, id, sceneID string) *ui.Tester {
	t.Helper()
	a.Navigate(id)
	p := a.page(id)
	for _, s := range p.Scenes {
		if s.ID == sceneID {
			return ui.NewTester(func(c *ui.Context) {
				theme := nui.App(c, a.themeConfig())
				if a.closeToasts {
					nui.CloseToast(c, "")
					a.closeToasts = false
				}
				for _, notice := range a.pendingToasts {
					nui.Toast(c, theme, notice)
				}
				a.pendingToasts = nil
				nui.ToastViewport(c, theme, a.toastViewport)
				ui.Scroll(c.Key(id + "/" + s.ID)).Fill().Padding(20).Gap(12).Children(func() { s.Build(c, theme) })
			}, 1080, 820)
		}
	}
	t.Fatalf("missing scene %s/%s", id, sceneID)
	return nil
}

func TestGalleryNavigatesAndSettles(t *testing.T) {
	a := newStaticGallery()
	t.Cleanup(a.Dispose)
	tt := ui.NewTester(a.View, 1080, 820)
	for _, p := range componentDirectory {
		a.Navigate(p.ID)
		tt.Frame()
		tt.Advance(time.Second)
		if tt.FramePending() {
			t.Errorf("%s did not settle", p.ID)
		}
	}
	press(t, tt, "Theme")
	press(t, tt, "Dark")
	if !a.Dark {
		t.Fatal("theme did not change")
	}
}

func TestWorkspaceCompositionAndThemeControls(t *testing.T) {
	a := newStaticGallery()
	t.Cleanup(a.Dispose)
	a.Navigate("example/workspace")
	tt := ui.NewTester(a.View, 1080, 820)
	press(t, tt, "Save workspace")
	if a.Saved != 1 {
		t.Fatal("save action")
	}
	press(t, tt, "Add example document")
	if !a.HasDocument {
		t.Fatal("empty state did not change")
	}
	press(t, tt, "Foundation component notes")
	if a.Message != "Document opened" {
		t.Fatal("document link")
	}
	press(t, tt, "Remove document")
	if a.HasDocument {
		t.Fatal("remove action")
	}
	press(t, tt, "Preferences")
	if a.ActiveID != "theme" {
		t.Fatal("preferences navigation")
	}
	press(t, tt, "Choose primary color")
	tt.Type("blue")
	tt.Key(0, ui.KeyEnter)
	press(t, tt, "Toggle density")
	press(t, tt, "Cycle theme mode")
	press(t, tt, "Cycle theme mode")
	if a.Primary != "blue" || !a.Compact || !a.System {
		t.Fatal("theme configuration")
	}
	tt.SetDark(true)
	tt.SetPreferences(ui.Preferences{TextScale: 1.5, ReduceMotion: true})
	for _, width := range []int{720, 1440, 1080} {
		tt.SetSize(width, 820)
		a.Navigate("example/workspace")
		tt.Frame()
		tt.Scroll(float32(width-100), 400, 0, 600)
		press(t, tt, "Add example document")
		tt.Scroll(float32(width-100), 400, 0, 600)
		press(t, tt, "Remove document")
	}
}

func TestTableVirtualizesSortsAndPreservesSelection(t *testing.T) {
	for _, count := range []int{100, 10_000, 100_000} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			a := newStaticGallery()
			a.SetRows(count)
			tt := ui.NewTester(func(c *ui.Context) {
				s := nui.Window(c, nui.Light())
				ui.Column(c).Fill().Padding(16).Children(func() { a.Table(c, s) })
			}, 700, 450)
			if a.CellCalls > 150 {
				t.Fatalf("built %d cells for %d rows", a.CellCalls, count)
			}
			t.Logf("rows=%d last-build-cells=%d", count, a.CellCalls)
			press(t, tt, "Workspace 00001")
			if !a.Selection.Has("workspace-0") {
				t.Fatal("row not selected by stable ID")
			}
			press(t, tt, "Workspace")
			press(t, tt, "Workspace")
			if !a.Sort.Descending || a.RowID(0) == "workspace-0" {
				t.Fatalf("sorting failed: %+v", a.Sort)
			}
			if !a.Selection.Has("workspace-0") {
				t.Fatal("sorting lost selection")
			}
			// Move the first column edge in the table's committed coordinates.
			header, ok := tt.Find("Workspace")
			if !ok {
				t.Fatal("header missing")
			}
			box, ok := tt.Find("Workspace table")
			if !ok {
				t.Fatal("table missing")
			}
			x, y := box.X+297, header.Y+header.H/2
			tt.Press(x, y)
			tt.Move(x+40, y)
			tt.Release(x+40, y)
			if a.List.Columns.Widths["name"] <= 300 {
				t.Fatalf("resize missing: %+v", a.List.Columns)
			}
		})
	}
}

func TestTableStatusColorsFollowNativeSelectionEmphasis(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, row := range []int{0, 1} {
			t.Run(fmt.Sprintf("dark=%v/row=%d", dark, row), func(t *testing.T) {
				a := newStaticGallery()
				t.Cleanup(a.Dispose)
				a.SetRows(3)
				th := nui.Light()
				if dark {
					th = nui.Dark()
				}
				th.Motion.Disabled = true
				var table, outside ui.Handle
				draft, changes, sorts, activations := "", 0, 0, 0
				a.TableConfig = nui.TableOptions{OnChange: func() { changes++ }, OnSortChange: func([]ui.SortOrder) { sorts++ }, OnActivate: func(string) { activations++ }, Decoration: nui.Decoration{Style: func(slot nui.Slot, e ui.Element) {
					if slot == nui.Panel {
						e.Bind(&table)
					}
				}}}
				tt := ui.NewTester(func(c *ui.Context) {
					inner := nui.Window(c, th)
					ui.Column(c).Gap(12).Children(func() {
						ui.TextInput(c.Key("outside"), &draft).Label("Outside").Bind(&outside)
						a.Table(c, inner)
					})
				}, 700, 450)
				press(t, tt, a.Rows[row].Name)
				tt.Move(690, 440)
				initial, active := changes, *a.List.Selected
				check := func(want ui.Color) {
					t.Helper()
					if changes != initial || sorts != 0 || activations != 0 || !a.Selection.Has(a.Rows[row].ID) || *a.List.Selected != active {
						t.Fatal("focus changed table selection, cursor or callback counts")
					}
					r := galleryBounds(t, tt, a.Rows[row].Status)
					im, pixels := tt.Image(), 0
					for y := int(r.Y); y < int(r.Y+r.H); y++ {
						for x := int(r.X); x < int(r.X+r.W); x++ {
							if im.RGBAAt(x, y) == (color.RGBA{R: want.R, G: want.G, B: want.B, A: want.A}) {
								pixels++
							}
						}
					}
					if pixels == 0 {
						t.Fatalf("status %s did not render its expected foreground %v", a.Rows[row].Status, want)
					}
				}
				check(th.Inverted)
				captureGallery(t, tt, fmt.Sprintf("table-active-dark-%v-row-%d", dark, row))
				outside.Focus()
				tt.Frame()
				want := th.Primary
				if a.Rows[row].Status == "Draft" {
					want = th.Muted
				}
				check(want)
				captureGallery(t, tt, fmt.Sprintf("table-inactive-dark-%v-row-%d", dark, row))
				table.Focus()
				tt.Frame()
				check(th.Inverted)
			})
		}
	}
}

func TestFilteredMenuReorderKeepsFocus(t *testing.T) {
	a := newStaticGallery()
	t.Cleanup(a.Dispose)
	tt := sceneTester(t, a, "dropdown-menu", "contract")
	press(t, tt, "Filter menu actions")
	press(t, tt, "Open contract menu")
	press(t, tt, "Menu action search")
	tt.Type("copy")
	tt.Key(0, ui.KeyEnter)
	press(t, tt, "Open contract menu")
	tt.Key(0, ui.KeyEscape)
	press(t, tt, "Pin contract project")
	press(t, tt, "Reverse menu items")
	tt.Key(0, ui.KeyEnter)
	if !tt.Focused("Reverse menu items") {
		t.Fatal("reordering a filtered menu lost the active action")
	}
	requireText(t, tt, "Menu actions: 2 · Checked: 1 · Open changes: 3 · Reorders: 2")
}

func TestDrawnMenuSubmenuAndRichComposition(t *testing.T) {
	a := newStaticGallery()
	t.Cleanup(a.Dispose)
	tt := sceneTester(t, a, "dropdown-menu", "nested")
	press(t, tt, "Project actions nested")
	press(t, tt, "Export")
	press(t, tt, "CSV file")
	requireText(t, tt, "CSV export prepared")
	tt = sceneTester(t, a, "dropdown-menu", "rich")
	press(t, tt, "Rich actions")
	press(t, tt, "Export options")
	press(t, tt, "Export rich CSV")
	requireText(t, tt, "Rich CSV exported")
}

func captureGallery(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	directory := os.Getenv("NUI_ARTIFACTS")
	if directory == "" {
		return
	}
	if err := os.MkdirAll(directory, 0755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(directory, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(f, tt.Image())
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		t.Fatalf("capture: %v %v", err, closeErr)
	}
}

// Screenshot names follow the same stable component and scene registry as the UI.
func TestGalleryVisualArtifacts(t *testing.T) {
	if os.Getenv("NUI_ARTIFACTS") == "" {
		t.Skip("NUI_ARTIFACTS not set")
	}
	for _, dark := range []bool{false, true} {
		a := newStaticGallery()
		a.Dark = dark
		t.Cleanup(a.Dispose)
		for _, p := range componentDirectory {
			for _, s := range a.page(p.ID).Scenes {
				tt := sceneTester(t, a, p.ID, s.ID)
				captureGallery(t, tt, fmt.Sprintf("scene-%s-%s-dark-%t", strings.ReplaceAll(p.ID, "/", "-"), s.ID, dark))
			}
		}
		for _, width := range []int{720, 1080, 1440} {
			for _, scale := range []float32{1, 1.5} {
				for _, id := range []string{"button", "input", "modal", "table", "chart", "sidebar"} {
					cell := newStaticGallery()
					cell.Dark = dark
					cell.Navigate(id)
					tt := ui.NewTester(cell.View, width, 900)
					tt.SetPreferences(ui.Preferences{TextScale: scale, ReduceMotion: true})
					switch id {
					case "button":
						press(t, tt, "Save changes")
						requireText(t, tt, "Saved 1 times")
					case "input":
						press(t, tt, "Workspace name")
						tt.Key(ui.Ctrl, ui.KeyA)
						tt.Type("Review / 中文 draft")
					case "modal":
						press(t, tt, "Open basic dialog")
					case "table":
						press(t, tt, "Select first record")
						requireTextContains(t, tt, "1 selected")
					case "chart":
						press(t, tt, "Update data")
					case "sidebar":
						if width < 880 {
							press(t, tt, "Open inner slideover sidebar")
						}
					}
					if cell.ActiveID != id {
						t.Fatalf("visual action navigated away from %s", id)
					}
					captureGallery(t, tt, fmt.Sprintf("shell-%s-%d-text-%g-dark-%t", id, width, scale, dark))
					cell.Dispose()
				}
			}
		}
		for _, id := range []string{"button", "modal", "sidebar"} {
			cell := newStaticGallery()
			cell.Dark = dark
			cell.Navigate(id)
			tt := ui.NewTester(cell.View, 720, 900)
			tt.SetDirection(ui.RightToLeft)
			tt.SetPreferences(ui.Preferences{TextScale: 1.5, ReduceMotion: true})
			if id == "modal" {
				press(t, tt, "Open basic dialog")
			}
			if id == "sidebar" {
				press(t, tt, "Open inner drawer sidebar")
			}
			captureGallery(t, tt, fmt.Sprintf("rtl-%s-dark-%t", id, dark))
			cell.Dispose()
		}

	}
}

// The Gallery nests Main, Header and Footer previews inside its own page, so
// each window must still expose at most one of each landmark.
func TestGalleryKeepsOneLandmarkOfEachKind(t *testing.T) {
	a := newStaticGallery()
	t.Cleanup(a.Dispose)
	tt := ui.NewTester(a.View, 1080, 820)
	for _, p := range componentDirectory {
		a.Navigate(p.ID)
		tt.Frame()
		counts := map[ui.Role]int{}
		for _, info := range tt.AccessAll() {
			switch info.Role {
			case ui.RoleMain, ui.RoleBanner, ui.RoleContentInfo:
				counts[info.Role]++
			}
		}
		if counts[ui.RoleMain] > 1 || counts[ui.RoleBanner] > 1 || counts[ui.RoleContentInfo] > 1 {
			t.Errorf("%s exposes main=%d banner=%d contentinfo=%d", p.ID, counts[ui.RoleMain], counts[ui.RoleBanner], counts[ui.RoleContentInfo])
		}
		if p.ID == "example/workspace" && counts[ui.RoleMain] != 1 {
			t.Errorf("the workspace page lost its main landmark: %d", counts[ui.RoleMain])
		}
	}
}

func TestComponentDirectoryMatchesCatalog(t *testing.T) {
	seen := map[string]bool{}
	for _, p := range componentDirectory {
		if p.ID == "" || seen[p.ID] {
			t.Fatalf("duplicate or empty ID %q", p.ID)
		}
		seen[p.ID] = true
	}
	for _, d := range showcase.Catalog() {
		p, ok := findPage(d.ID)
		if !ok || p.Name != d.Name || p.Description != d.Description || p.Note != d.Note || p.Group == "" {
			t.Fatalf("metadata mismatch: %s", d.ID)
		}
	}
	if len(seen) != 78 {
		t.Fatalf("directory: %d", len(seen))
	}
	a := newStaticGallery()
	t.Cleanup(a.Dispose)
	if a.Navigate("unknown") || a.ActiveID != "button" || len(a.pages) != 0 {
		t.Fatal("unknown navigation mutated the application")
	}
	for _, query := range []string{"BUTTON", " button ", "加载"} {
		p, _ := findPage("button")
		if !directoryMatches(p, query) {
			t.Errorf("no match for %q", query)
		}
	}
}

func TestComponentScenesBuildAndRebuild(t *testing.T) {
	a := newStaticGallery()
	t.Cleanup(a.Dispose)
	for _, info := range componentDirectory {
		if strings.HasPrefix(info.ID, "example/") {
			continue
		}
		t.Run(info.ID, func(t *testing.T) {
			p := a.page(info.ID)
			if len(p.Scenes) < 3 {
				t.Fatalf("%s has %d scenes", info.ID, len(p.Scenes))
			}
			seen := map[string]bool{}
			for _, s := range p.Scenes {
				if s.ID == "" || seen[s.ID] || s.Title == "" || s.Description == "" || s.Build == nil {
					t.Fatalf("invalid scene: %+v", s)
				}
				seen[s.ID] = true
				t.Run(s.ID, func(t *testing.T) {
					tt := ui.NewTester(func(c *ui.Context) {
						theme := nui.App(c, a.themeConfig())
						ui.Scroll(c.Key(info.ID + "/" + s.ID)).Fill().Padding(20).Gap(12).Children(func() { s.Build(c, theme) })
					}, 1080, 820)
					tt.Frame()
					if im := tt.Image(); im.Bounds().Empty() {
						t.Fatal("empty rendering")
					}
				})
			}
			p.stop()
		})
	}
}

func TestPageCacheDraftAndWindowIsolation(t *testing.T) {
	a, b := newStaticGallery(), newStaticGallery()
	t.Cleanup(a.Dispose)
	t.Cleanup(b.Dispose)
	tt := ui.NewTester(a.View, 1080, 820)
	if len(a.pages) != 1 || a.ActiveID != "button" {
		t.Fatalf("eager pages: %d", len(a.pages))
	}
	a.Navigate("input")
	tt.Frame()
	first := a.page("input")
	press(t, tt, "Workspace name")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("中文 workspace draft")
	a.Navigate("button")
	tt.Frame()
	a.Navigate("input")
	tt.Frame()
	if first != a.page("input") || !tt.HasText("Current value: 中文 workspace draft") {
		t.Fatal("return lost draft or recreated page")
	}
	ui.NewTester(b.View, 1080, 820)
	if b.ActiveID != "button" || a.page("button") == b.page("button") {
		t.Fatal("windows share page state")
	}
	a.Dispose()
	a.Dispose()
	if a.Navigate("card") {
		t.Fatal("disposed navigation accepted")
	}
}

func TestFormExampleRejectsCancelledCompletions(t *testing.T) {
	s := &formExample{}
	s.Form.Register("name", "Native workspace")
	s.Ticket = s.Form.BeginAsync()
	s.Form.Cancel()
	s.finish()
	if s.Success != 0 || s.Result != "Stale request rejected" {
		t.Fatal("cancelled form completion published")
	}
	s.Ticket = s.Form.BeginAsync()
	s.finish()
	if s.Success != 1 {
		t.Fatal("new request could not complete")
	}
}

func galleryBounds(t *testing.T, tt *ui.Tester, label string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("missing %q", label)
	}
	return r
}

func TestGallerySidebarNavigationAndWidth(t *testing.T) {
	a := newStaticGallery()
	t.Cleanup(a.Dispose)
	tt := ui.NewTester(a.View, 1080, 820)
	if r := galleryBounds(t, tt, "Gallery sidebar"); r.W != 256 {
		t.Fatalf("initial width: %v", r)
	}
	r := galleryBounds(t, tt, "Resize gallery sidebar")
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Press(x, y)
	tt.Move(x+44, y)
	tt.Release(x+44, y)
	if a.Sidebar.Width.Value != 300 {
		t.Fatal("resize")
	}
	press(t, tt, "Toggle gallery sidebar")
	if !a.SidebarCollapsed || galleryBounds(t, tt, "Gallery sidebar").W != 64 {
		t.Fatal("collapse")
	}
	press(t, tt, "App")
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if a.ActiveID != "example/task-browser" {
		t.Fatalf("last item: %s", a.ActiveID)
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	if a.ActiveID != "app" {
		t.Fatal("first item")
	}
	press(t, tt, "Toggle gallery sidebar")
	if galleryBounds(t, tt, "Gallery sidebar").W != 300 {
		t.Fatal("restore width")
	}
	a.Navigate("input")
	tt.Frame()
	press(t, tt, "Workspace name")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Saved draft")
	press(t, tt, "Search components")
	tt.Type("BUTTON")
	if a.ActiveID != "input" || !tt.Focused("Search components") {
		t.Fatal("filter navigated or stole focus")
	}
	requireText(t, tt, "Current value: Saved draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("加载")
	if !tt.HasText("Button") {
		t.Fatal("Chinese description search")
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("no-such-component")
	requireText(t, tt, "No matching components")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	if a.ActiveID != "input" {
		t.Fatal("clearing search changed route")
	}
	b := newStaticGallery()
	t.Cleanup(b.Dispose)
	bt := ui.NewTester(b.View, 1080, 820)
	if b.SidebarCollapsed || galleryBounds(t, bt, "Gallery sidebar").W != 256 {
		t.Fatal("window isolation")
	}
}

func TestGallerySidebarIndependentOfLayoutExample(t *testing.T) {
	a := newStaticGallery()
	t.Cleanup(a.Dispose)
	a.Navigate("sidebar")
	tt := ui.NewTester(a.View, 1080, 820)
	press(t, tt, "Toggle gallery sidebar")
	press(t, tt, "Toggle inner slideover sidebar")
	if !a.SidebarCollapsed {
		t.Fatal("inner toggle changed outer sidebar")
	}
	requireText(t, tt, "Collapsed true")
	press(t, tt, "Toggle gallery sidebar")
	requireText(t, tt, "Collapsed true")
	tt.SetSize(720, 820)
	press(t, tt, "Open component directory")
	if !a.Sidebar.Open {
		t.Fatal("narrow opener")
	}
	press(t, tt, "Button")
	if a.ActiveID != "button" || a.Sidebar.Open {
		t.Fatal("narrow navigation did not close directory")
	}
	if !tt.Focused("Open component directory") {
		t.Fatal("directory focus restoration")
	}
}

func TestGallerySidebarVisualArtifacts(t *testing.T) {
	for _, kind := range []string{"compact", "tooltip", "rtl", "narrow-dark"} {
		a := newStaticGallery()
		t.Cleanup(a.Dispose)
		a.SidebarCollapsed = kind != "rtl"
		a.Dark = kind == "narrow-dark"
		tt := ui.NewTester(a.View, 1080, 820)
		if kind == "rtl" {
			tt.SetDirection(ui.RightToLeft)
			tt.SetPreferences(ui.Preferences{TextScale: 1.5, ReduceMotion: true})
		}
		if kind == "narrow-dark" {
			tt.SetSize(720, 820)
			press(t, tt, "Open component directory")
		}
		if kind == "tooltip" {
			r := galleryBounds(t, tt, "Button")
			tt.Move(r.X+r.W/2, r.Y+r.H/2)
			tt.Advance(time.Second)
			requireText(t, tt, "Button")
		}
		captureGallery(t, tt, "sidebar-"+kind)
	}
}

func TestGalleryAppPreviewsDoNotChangeOuterTheme(t *testing.T) {
	a := newStaticGallery()
	t.Cleanup(a.Dispose)
	for _, id := range []string{"app", "theme"} {
		for _, s := range a.page(id).Scenes {
			tt := ui.NewTester(func(c *ui.Context) {
				theme := nui.App(c, a.themeConfig())
				outer := c.Theme()
				ui.Column(c).Fill().Children(func() { s.Build(c, theme) })
				if c.Theme() != outer {
					t.Fatalf("%s/%s changed the outer theme scope", id, s.ID)
				}
			}, 1080, 820)
			tt.Frame()
			if a.Dark || a.Compact || a.Primary != "green" {
				t.Fatalf("%s/%s changed window appearance", id, s.ID)
			}
		}
	}
}

func TestGalleryPaletteMenusApplyThemeAndModes(t *testing.T) {
	a := newStaticGallery()
	var applied ui.Theme
	tt := ui.NewTester(func(c *ui.Context) {
		a.View(c)
		applied = *c.Theme()
	}, 1080, 820)
	initial := applied
	press(t, tt, "Theme")
	press(t, tt, "Primary palette")
	press(t, tt, "Orange")
	if a.Primary != "orange" || applied.Accent != nui.OrangePalette().Shade(500) || applied.Text != initial.Text || a.ThemeMenu.Open {
		t.Fatal("primary selection did not update the native theme independently")
	}
	if !tt.Focused("Theme") {
		t.Fatal("palette selection did not restore trigger focus")
	}

	// Enter the neutral submenu and choose a new ramp using only the keyboard.
	press(t, tt, "Theme")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	tt.Type("mauve")
	tt.Key(0, ui.KeyEnter)
	if a.Neutral != "mauve" || applied.Text != nui.MauvePalette().Shade(700) || applied.Accent != nui.OrangePalette().Shade(500) {
		t.Fatal("neutral selection did not update text independently of the primary")
	}
	selectMode := func(label string) {
		press(t, tt, "Theme")
		press(t, tt, label)
	}
	selectMode("Dark")
	if !applied.Dark || applied.Accent != nui.OrangePalette().Shade(400) || applied.Background != nui.MauvePalette().Shade(900) {
		t.Fatal("dark mode lost the selected palettes")
	}
	selectMode("System")
	for _, dark := range []bool{false, true, false} {
		tt.SetDark(dark)
		shade := 500
		if dark {
			shade = 400
		}
		if applied.Dark != dark || applied.Accent != nui.OrangePalette().Shade(shade) || a.Neutral != "mauve" {
			t.Fatal("system appearance change lost the palette selection")
		}
	}

	press(t, tt, "Theme")
	press(t, tt, "Primary palette")
	press(t, tt, "Black")
	tt.SetPreferences(ui.Preferences{HighContrast: true})
	for _, dark := range []bool{false, true} {
		tt.SetDark(dark)
		want := ui.Hex("#000000")
		if dark {
			want = ui.Hex("#ffffff")
		}
		if applied.Accent != want {
			t.Fatalf("Black must remain monochrome in high contrast, dark=%v: %v", dark, applied.Accent)
		}
	}
	tt.SetPreferences(ui.Preferences{})
	selectMode("Light")
	press(t, tt, "Theme")
	press(t, tt, "Primary palette")
	tt.Key(0, ui.KeyEnd)
	if !tt.Focused("Rose") {
		t.Fatal("last primary color is not keyboard reachable")
	}
	rose, ok := tt.Find("Rose")
	if !ok || rose.Y < 0 || rose.Y+rose.H > 820 {
		t.Fatalf("focused last color was not scrolled into view: %v", rose)
	}
	tt.Key(0, ui.KeyEnter)
	if a.Primary != "rose" || applied.Accent != nui.RosePalette().Shade(500) || a.Neutral != "mauve" {
		t.Fatal("switching away from Black did not restore the selected primary ramp")
	}
	other := newStaticGallery()
	ui.NewTester(func(c *ui.Context) {
		other.View(c)
		if c.Theme().Accent != nui.GreenPalette().Shade(500) || c.Theme().Text != nui.SlatePalette().Shade(700) {
			t.Fatal("theme selection leaked into a second window")
		}
	}, 1080, 820)
}

func TestGalleryPaletteMenuHoverResizeAndReopen(t *testing.T) {
	a := newStaticGallery()
	tt := ui.NewTester(a.View, 1080, 820)
	press(t, tt, "Theme")
	primary, ok := tt.Find("Primary palette")
	if !ok {
		t.Fatal("missing Primary submenu")
	}
	tt.Move(primary.X+8, primary.Y+primary.H/2)
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("Emerald") {
		t.Fatal("hover did not open the primary submenu")
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	for _, width := range []int{720, 1440, 1080} {
		tt.SetSize(width, 600)
		tt.Key(0, ui.KeyEnd)
		if !tt.Focused("Olive") {
			t.Fatal("neutral submenu lost focus across resize")
		}
		item, ok := tt.Find("Olive")
		if !ok || item.X < 0 || item.Y < 0 || item.X+item.W > float32(width) || item.Y+item.H > 600 {
			t.Fatalf("neutral menu escaped the resized window: %v", item)
		}
	}
	tt.Key(0, ui.KeyEnter)
	if a.Neutral != "olive" || a.ThemeMenu.Open {
		t.Fatal("neutral selection failed after resize")
	}
	a.Navigate("theme")
	tt.Frame()
	press(t, tt, "Choose neutral color")
	tt.Type("zinc")
	tt.Key(0, ui.KeyEnter)
	if a.Neutral != "zinc" || !tt.HasText("Neutral: Zinc") {
		t.Fatal("foundation control did not share the selected palette")
	}
	a.Navigate("button")
	tt.Frame()
	press(t, tt, "Theme")
	press(t, tt, "Neutral palette")
	tt.Type("mist")
	tt.Key(0, ui.KeyEnter)
	if a.Neutral != "mist" {
		t.Fatalf("theme menu did not reopen after page changes: neutral=%s open=%v focusedMist=%v texts=%v", a.Neutral, a.ThemeMenu.Open, tt.Focused("Mist"), tt.Texts())
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("palette menu did not settle")
	}
}

func TestGalleryThemeMenuArtifacts(t *testing.T) {
	directory := os.Getenv("NUI_ARTIFACTS")
	if directory == "" {
		t.Skip("NUI_ARTIFACTS not set")
	}
	if err := os.MkdirAll(directory, 0755); err != nil {
		t.Fatal(err)
	}
	for _, dark := range []bool{false, true} {
		for _, role := range []string{"Primary", "Neutral"} {
			a := newStaticGallery()
			a.Dark, a.Neutral = dark, "mauve"
			a.Navigate("theme")
			tt := ui.NewTester(a.View, 1080, 820)
			press(t, tt, "Theme")
			press(t, tt, role+" palette")
			f, err := os.Create(filepath.Join(directory, fmt.Sprintf("theme-dark-%v-%s.png", dark, role)))
			if err != nil {
				t.Fatal(err)
			}
			err = png.Encode(f, tt.Image())
			closeErr := f.Close()
			if err != nil || closeErr != nil {
				t.Fatalf("write image: %v, close: %v", err, closeErr)
			}
		}
	}
}
