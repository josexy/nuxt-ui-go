//go:build nui_legacy

package preview

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func TestExampleUploadBoundedConfiguration(t *testing.T) {
	tester, cfg := exampleTester(t, "file-upload")
	cfg.Values["previewHeight"] = float64(0)
	tester.Frame()
	if tester.HasText("File previews") {
		t.Fatal("explicit zero retained the preview viewport")
	}
	clickExample(t, tester, "Load 10,000 previews")
	cfg.Values["previewHeight"] = float64(160)
	tester.Frame()
	if box, ok := tester.Find("File previews"); !ok || box.H != 160 {
		t.Fatalf("configured preview height=%v, present=%v", box, ok)
	}
	if !tester.HasText("Changes: 0 · Rejected: 0") {
		t.Fatal("external sample loading emitted queue callbacks")
	}
	cfg.Values["layout"] = "grid"
	tester.Frame()
	tester.Frame()
	count := 0
	for _, label := range tester.Texts() {
		if strings.HasPrefix(label, "Remove Sample ") {
			count++
		}
	}
	if count < 1 || count > 24 {
		t.Fatalf("large preview built %d action controls", count)
	}
	clickExample(t, tester, "Show long error")
	if !tester.HasText(strings.Repeat("The remote service could not store this file. ", 12)) {
		t.Fatal("long-error example lost its full error text")
	}
}

// clickExampleOver clicks the center of label's box for whatever covers it
// there, as a splitter's grip over its one-DIP focusable divider. Use
// clickExample wherever label itself takes the click.
func clickExampleOver(t *testing.T, tester *ui.Tester, label string) {
	t.Helper()
	r, ok := tester.Find(label)
	if !ok {
		t.Fatalf("missing %q", label)
	}
	tester.ClickAt(r.X+r.W/2, r.Y+r.H/2)
}

func TestExampleMenusReportEveryAction(t *testing.T) {
	for _, id := range []string{"dropdown-menu", "context-menu"} {
		t.Run(id, func(t *testing.T) {
			tester, cfg := exampleTester(t, id)
			trigger := cfg.String("label")
			for _, action := range []string{"Edit", "Duplicate", "Archive"} {
				if id == "context-menu" {
					if err := tester.RightClick(trigger); err != nil {
						t.Fatal(err)
					}
				} else {
					clickExample(t, tester, trigger)
				}
				clickExample(t, tester, action)
				if !tester.HasText(action) {
					t.Fatalf("%s did not report its action", action)
				}
				if tester.HasText("Project actions") {
					t.Fatal("menu stayed open after selection")
				}
			}
		})
	}
}

func TestExamplePlainCommandsUseNativeMenu(t *testing.T) {
	for _, id := range []string{"dropdown-menu", "context-menu"} {
		t.Run(id, func(t *testing.T) {
			tester, cfg := exampleTester(t, id)
			open := func() {
				t.Helper()
				clickExample(t, tester, "Plain commands")
				if id == "context-menu" {
					tester.Key(ui.Shift, ui.KeyF10)
				}
				if len(tester.Menu()) != 5 {
					t.Fatalf("native command menu = %v", tester.Menu())
				}
			}
			open()
			if err := tester.ChooseMenuItem("Unavailable command"); err == nil {
				t.Fatal("disabled native command accepted")
			}
			if err := tester.ChooseMenuItem("Duplicate command"); err != nil {
				t.Fatal(err)
			}
			if !tester.HasText("Plain actions: 1 · Result: Duplicated · Pinned: false") {
				t.Fatal("native command did not notify exactly once")
			}
			open()
			if err := tester.ChooseMenuItem("Pin command"); err != nil {
				t.Fatal(err)
			}
			open()
			if err := tester.ChooseMenuItem("Export format", "CSV command"); err != nil {
				t.Fatal(err)
			}
			if !tester.HasText("Plain actions: 3 · Result: CSV · Pinned: true") {
				t.Fatal("checked/submenu native actions failed")
			}
			open()
			tester.CloseMenu()
			tester.Frame()
			if len(tester.Menu()) != 0 || !tester.Focused("Plain commands") {
				t.Fatal("native dismissal lost trigger focus")
			}
			if id == "dropdown-menu" {
				tester.Key(0, ui.KeyDown)
			} else {
				tester.Key(0, ui.KeyContextMenu)
			}
			if len(tester.Menu()) != 5 {
				t.Fatal("native keyboard opening failed")
			}
			tester.CloseMenu()
			cfg.Values["disabledMenu"] = true
			tester.Frame()
			clickExample(t, tester, "Plain commands")
			tester.Key(ui.Shift, ui.KeyF10)
			if len(tester.Menu()) != 0 {
				t.Fatal("disabled native target opened")
			}
		})
	}
}

func TestExampleLargeMenusUseSubmittedConfiguration(t *testing.T) {
	for _, id := range []string{"dropdown-menu", "context-menu"} {
		t.Run(id, func(t *testing.T) {
			tester, cfg := exampleTester(t, id)
			cfg.Values["large"] = true
			tester.Frame()
			if id == "dropdown-menu" {
				clickExample(t, tester, cfg.String("label"))
			} else if err := tester.RightClick(cfg.String("label")); err != nil {
				t.Fatal(err)
			}
			tester.Key(0, ui.KeyEnd)
			if !tester.Focused("Command 09999") {
				t.Fatal("large preview configuration did not submit commands")
			}
			tester.Key(0, ui.KeyEnter)
			if !tester.HasText("Command 09999") {
				t.Fatal("large preview action failed")
			}
		})
	}
}

func TestExampleFormValidationAndSubmit(t *testing.T) {
	tester, cfg := exampleTester(t, "form")
	clickExample(t, tester, "Save project")
	if !tester.HasText("Enter a project name") {
		t.Fatal("empty submission did not validate")
	}
	tester.Type("Website draft")
	clickExample(t, tester, "Save project")
	if !tester.HasText("Saved: Website draft") {
		t.Fatal("form did not submit the edited value")
	}
	tester.Frame()
	if tester.HasText("Enter a project name") {
		t.Fatal("validation error survived successful submit")
	}
	cfg.Values["async"] = true
	tester.Frame()
	clickExample(t, tester, "Save project")
	cfg.Values["async"] = false
	tester.Frame()
	clickExample(t, tester, "Repeat submit")
	if !tester.HasText("Requests: 2 · Errors: 1 · Dirty: false") {
		t.Fatal("pending example submitted twice")
	}
	clickExample(t, tester, "Complete request")
	if !tester.HasText("Saved: Website draft") {
		t.Fatal("loading invalidated the example ticket")
	}
	cfg.Values["loadingAuto"] = false
	cfg.Values["async"] = true
	tester.Frame()
	clickExample(t, tester, "Save project")
	clickExample(t, tester, "Project name")
	tester.Type(" changed")
	clickExample(t, tester, "Complete request")
	if !tester.HasText("Stale result rejected") {
		t.Fatal("edited example accepted stale results")
	}
}

func TestExampleDisplayGeometry(t *testing.T) {
	t.Run("progress", func(t *testing.T) {
		tester, cfg := exampleTester(t, "progress")
		bounds, ok := tester.Find("Progress")
		if !ok || bounds.H > 16 {
			t.Fatalf("horizontal progress ignores size: %+v", bounds)
		}
		cfg.Values["orientation"] = "vertical"
		tester.Frame()
		bounds, ok = tester.Find("Progress")
		if !ok || bounds.W > 16 || bounds.H < 100 {
			t.Fatalf("vertical progress has incorrect geometry: %+v", bounds)
		}
	})
	for _, id := range []string{"avatar", "avatar-group", "user"} {
		t.Run(id, func(t *testing.T) {
			tester, _ := exampleTester(t, id)
			if !tester.HasText("AL") {
				t.Fatal("avatar does not show readable initials")
			}
		})
	}
	t.Run("chip", func(t *testing.T) {
		tester, _ := exampleTester(t, "chip")
		host, hostOK := tester.Find("Notifications 3")
		marker, markerOK := tester.Find("3")
		if !hostOK || !markerOK || marker.X < host.X+host.W-8 {
			t.Fatalf("chip is missing its button host or trailing marker: host=%+v marker=%+v", host, marker)
		}
	})
}

func TestExampleSelectionAndDisclosure(t *testing.T) {
	t.Run("sidebar", func(t *testing.T) {
		tester, cfg := exampleTester(t, "sidebar")
		clickExample(t, tester, "Sidebar header action")
		if !tester.HasText("Header actions: 1") || !tester.HasText("Project navigation") {
			t.Fatal("sidebar header regions missing")
		}
		clickExample(t, tester, "Sidebar draft")
		tester.Key(ui.Ctrl, ui.KeyA)
		tester.Type("Preserved sidebar draft")
		cfg.Values["breakpoint"] = float64(1000)
		tester.Frame()
		if !tester.Focused("Toggle sidebar") {
			t.Fatal("entering the closed mobile layout lost editor focus")
		}
		clickExample(t, tester, "Toggle sidebar")
		clickExample(t, tester, "Projects")
		if !tester.Focused("Toggle sidebar") || !tester.HasText("Current page: projects") {
			t.Fatal("sidebar navigation did not close and return focus")
		}
		cfg.Values["breakpoint"] = float64(0)
		tester.Frame()
		clickExample(t, tester, "Sidebar draft")
		tester.Key(ui.Ctrl, ui.KeyA)
		tester.Key(ui.Ctrl, ui.KeyC)
		if tester.Clipboard() != "Preserved sidebar draft" {
			t.Fatal("sidebar breakpoint changed the draft")
		}
	})
	t.Run("header", func(t *testing.T) {
		tester, cfg := exampleTester(t, "header")
		clickExample(t, tester, "Header draft")
		tester.Type("Saved header draft")
		cfg.Values["leading"], cfg.Values["styled"] = true, true
		tester.Frame()
		if !tester.Focused("Header draft") {
			t.Fatal("header leading toggle lost action focus")
		}
		clickExample(t, tester, "Open composed header menu")
		clickExample(t, tester, "Header menu settings")
		if !tester.HasText("Header page: settings") || !tester.Focused("Open composed header menu") {
			t.Fatal("composed header menu navigation/focus")
		}
		if !tester.HasText("Header draft: Saved header draft") {
			t.Fatal("header menu discarded draft")
		}
	})
	t.Run("footer", func(t *testing.T) {
		tester, cfg := exampleTester(t, "footer")
		clickExample(t, tester, "Review")
		cfg.Values["styled"], cfg.Values["rtl"] = true, true
		tester.Frame()
		clickExample(t, tester, "Help")
		if !tester.HasText("Actions: 2 · Help selected") {
			t.Fatal("footer actions did not run")
		}
	})
	t.Run("footer-columns", func(t *testing.T) {
		tester, cfg := exampleTester(t, "footer-columns")
		clickExample(t, tester, "Examples")
		cfg.Values["cancel"], cfg.Values["styled"], cfg.Values["rtl"] = true, true, true
		tester.Frame()
		clickExample(t, tester, "Components")
		clickExample(t, tester, "Unavailable")
		if !tester.HasText("Active: examples · Selects: 2 · Navigations: 1") {
			t.Fatal("footer selection cancellation or disabled state")
		}
	})
	t.Run("marquee", func(t *testing.T) {
		tester, cfg := exampleTester(t, "marquee")
		cfg.Values["repeat"] = float64(0)
		tester.Frame()
		if tester.HasText("Release 0") {
			t.Fatal("zero copies retained content")
		}
		cfg.Values["repeat"], cfg.Values["styled"], cfg.Values["orientation"] = float64(2), true, "vertical"
		tester.Frame()
		clickExample(t, tester, "Replace content")
		clickExample(t, tester, "Pause / resume")
		if !tester.HasText("Release 1") || !tester.HasText("Paused: true · Content: 1") {
			t.Fatalf("marquee example controls did not update content/state: %v", tester.Texts())
		}
	})
	t.Run("splitter", func(t *testing.T) {
		tester, cfg := exampleTester(t, "splitter")
		cfg.Values["disabled"] = true
		tester.Frame()
		clickExample(t, tester, "Pane draft")
		tester.Key(ui.Ctrl, ui.KeyA)
		tester.Type("Editable while locked")
		if !tester.HasText("Editable while locked") {
			t.Fatal("locked divider blocked the panel editor")
		}
		cfg.Values["disabled"] = false
		tester.Frame()
		clickExampleOver(t, tester, "Panel divider")
		tester.Key(0, ui.KeyEnd)
		tester.Key(0, ui.KeyRight)
		if !tester.HasText("Value: 70 · Changes: 1") {
			t.Fatal("splitter boundary notification count")
		}
		clickExampleOver(t, tester, "Nested panel divider")
		tester.Key(0, ui.KeyDown)
		if !tester.HasText("Nested value: 60 · Changes: 1") {
			t.Fatal("nested splitter did not resize independently")
		}
		cfg.Values["orientation"], cfg.Values["rtl"], cfg.Values["styled"] = "vertical", true, true
		tester.Frame()
		clickExample(t, tester, "External maximum")
		if !tester.HasText("Editable while locked") || !tester.HasText("Value: 70 · Changes: 1") {
			t.Fatal("splitter layout/external model update")
		}
	})
	t.Run("carousel", func(t *testing.T) {
		tester, cfg := exampleTester(t, "carousel")
		cfg.Values["arrows"], cfg.Values["custom"] = true, true
		tester.Frame()
		clickExample(t, tester, "Next Slides")
		if !tester.HasText("Index: 1 · Changes: 1 · Paused: false") {
			t.Fatal("carousel navigation result missing")
		}
		clickExample(t, tester, "Remove Build")
		if !tester.Focused("Slides slides") {
			t.Fatal("carousel removal lost viewport focus")
		}
		if !tester.HasText("Index: 1 · Changes: 1 · Paused: false") {
			t.Fatal("external removal emitted navigation")
		}
		cfg.Values["orientation"], cfg.Values["rtl"], cfg.Values["avatar"] = "vertical", true, true
		tester.Frame()
		clickExample(t, tester, "Restore slides")
		clickExample(t, tester, "Previous Slides")
		if !tester.HasText("Index: 0 · Changes: 1 · Paused: false") {
			t.Fatal("bounded carousel changed index")
		}
	})
	t.Run("chart", func(t *testing.T) {
		tester, cfg := exampleTester(t, "chart")
		clickExample(t, tester, "Weekly activity")
		tester.Key(0, ui.KeyHome)
		tester.Key(0, ui.KeyEnter)
		if !tester.HasText("Activated index 0 / slice ") {
			t.Fatal("chart activation did not report the original X row")
		}
		cfg.Values["xaxis"], cfg.Values["tooltip"], cfg.Values["rtl"], cfg.Values["points"] = false, false, true, true
		tester.Frame()
		if tester.HasText("Weekday") {
			t.Fatal("hidden chart axis retained title")
		}
		cfg.Values["kind"], cfg.Values["center"] = "donut", true
		tester.Frame()
		if !tester.HasText("Total") {
			t.Fatal("chart center content missing")
		}
	})
	t.Run("file-upload", func(t *testing.T) {
		tester, cfg := exampleTester(t, "file-upload")
		if !tester.HasText("MD") {
			t.Fatal("file avatar text was replaced by the fallback icon")
		}
		await := func(label string) {
			t.Helper()
			deadline := time.Now().Add(2 * time.Second)
			for !tester.HasText(label) && time.Now().Before(deadline) {
				time.Sleep(time.Millisecond)
				tester.Frame()
			}
			if !tester.HasText(label) {
				t.Fatalf("missing selection result %s", label)
			}
		}
		clickExample(t, tester, "Project files")
		await("Changes: 1 · Rejected: 1")
		cfg.Values["position"] = "inside"
		tester.Frame()
		clickExample(t, tester, "Remove notes.txt")
		await("Changes: 2 · Rejected: 1")
		if !tester.Focused("Project files") {
			t.Fatal("file removal lost picker focus")
		}
		cfg.Values["outcome"] = "error"
		tester.Frame()
		clickExample(t, tester, "Project files")
		await("sample selection failed")
		if !tester.HasText("Changes: 2 · Rejected: 1") {
			t.Fatal("failed chooser changed queue")
		}
	})
	t.Run("table", func(t *testing.T) {
		tester, cfg := exampleTester(t, "table")
		clickExample(t, tester, "Project")
		clickExample(t, tester, "Documentation")
		tester.Key(0, ui.KeyEnter)
		if !tester.HasText("Sort changes: 1 · Table changes: 2 · Activated: Documentation") {
			t.Fatal("table model notifications missing")
		}
		clickExample(t, tester, "Restore input order")
		if !tester.HasText("First: NuxtUI Go · Selected: 1") {
			t.Fatal("table restore lost input order or selection")
		}
		for _, borrowed := range []bool{true, false, true} {
			cfg.Values["borrowed"] = borrowed
			tester.Frame()
			if !tester.HasText("First: NuxtUI Go · Selected: 1") {
				t.Fatal("changing row ownership lost order or selection")
			}
		}
		cfg.Values["loading"], cfg.Values["empty"] = true, true
		tester.Frame()
		if !tester.HasText("Loading projects") {
			t.Fatal("table loading content missing")
		}
		cfg.Values["loading"] = false
		cfg.Values["rtl"] = true
		cfg.Mode = "dark"
		tester.Frame()
		if !tester.HasText("No data") {
			t.Fatal("table empty content missing")
		}
	})
	for _, tc := range []struct{ id, click, visible string }{
		{"checkbox", "Enable notifications", "Enabled: true"},
		{"switch", "Enable notifications", "Enabled: true"},
		{"checkbox-group", "Go", "Selected: [go]"},
		{"radio-group", "Rust", "Selected: rust"},
		{"tabs", "Settings", "Project settings"},
		{"accordion", "Usage", "Create a window and pass a theme to components."},
		{"collapsible", "Advanced settings", "Open: false · Changes: 1 · Actions: 0"},
		{"navigation-menu", "Projects", "Active: projects"},
		{"tree", "src", "main.go"},
		{"pagination", "6", "Page 6"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			tester, cfg := exampleTester(t, tc.id)
			clickExample(t, tester, tc.click)
			if tc.id == "tree" {
				tester.Key(0, ui.KeyRight)
				cfg.Values["protect"] = true
				tester.Frame()
				tester.Key(0, ui.KeyLeft)
				if !tester.HasText("src toggle prevented · Loads: 0") {
					t.Fatal("tree toggle prevention missing")
				}
				cfg.Values["protect"] = false
				cfg.Values["multiple"], cfg.Values["bubble"], cfg.Values["custom"] = true, true, true
				tester.Frame()
				clickExample(t, tester, "main.go")
				if !tester.HasText("Mixed") {
					t.Fatal("tree custom trailing state missing")
				}
				cfg.Values["multiple"] = false
				tester.Frame()
				if tester.HasText("Mixed") {
					t.Fatal("unlinked preview retained mixed state")
				}
				cfg.Values["multiple"] = true
				tester.Frame()
				if !tester.HasText("Mixed") {
					t.Fatal("linked preview did not restore current mixed state")
				}
				clickExample(t, tester, "Remote files")
				clickExample(t, tester, "Collapse remote")
				clickExample(t, tester, "Complete empty load")
				if !tester.HasText("Stale completion rejected · Loads: 1") {
					t.Fatal("collapsed tree result accepted")
				}
				clickExample(t, tester, "Remote files")
				clickExample(t, tester, "Complete empty load")
				if !tester.HasText("Remote directory is empty · Loads: 2") {
					t.Fatal("empty tree completion missing")
				}
			}
			if !tester.HasText(tc.visible) {
				t.Fatalf("interaction did not show %q; texts: %v", tc.visible, tester.Texts())
			}
			cfg.Mode = "dark"
			tester.Frame()
			if !tester.HasText(tc.visible) {
				t.Fatal("theme update lost interactive state")
			}
		})
	}
}

func TestExampleOverlaysCloseAndReopen(t *testing.T) {
	for _, tc := range []struct{ id, open, close, content string }{
		{"modal", "Open dialog", "Save", "Project name"},
		{"slideover", "Open panel", "Done", "Panel draft"},
		{"drawer", "Open drawer", "Done", "Drag the bottom drawer handle."},
	} {
		t.Run(tc.id, func(t *testing.T) {
			tester, cfg := exampleTester(t, tc.id)
			clickExample(t, tester, tc.open)
			if !tester.HasText(tc.content) {
				t.Fatal("overlay did not open")
			}
			tester.Key(0, ui.KeyEscape)
			if tester.HasText(tc.content) {
				t.Fatal("Escape did not close overlay")
			}
			cfg.Values["dismissible"] = false
			tester.Frame()
			clickExample(t, tester, tc.open)
			tester.Key(0, ui.KeyEscape)
			if !tester.HasText(tc.content) {
				t.Fatal("non-dismissible overlay closed")
			}
			if tc.id == "drawer" {
				draft, ok := tester.Find("Drawer draft")
				if !ok {
					t.Fatal("drawer draft missing")
				}
				tester.Scroll(draft.X+draft.W/2, draft.Y+draft.H/2, 0, 1000)
			}
			clickExample(t, tester, tc.close)
			if tester.HasText(tc.content) {
				t.Fatal("explicit close did not work")
			}
			clickExample(t, tester, tc.open)
			if !tester.HasText(tc.content) {
				t.Fatal("overlay failed to reopen")
			}
		})
	}
}

func TestExampleMobileContentIsReachable(t *testing.T) {
	for _, tc := range []struct{ id, content string }{
		{"error", "Retry attempts: 0 · Recoveries: 0"},
		{"color-picker", "Accent color A"},
		{"file-upload", "design.png"},
		{"footer-columns", "Unavailable"},
		{"checkbox", "Updates are saved locally in this example."},
		{"form-field", "Use a name your team will recognize."},
	} {
		t.Run(tc.id, func(t *testing.T) {
			tester, _ := exampleTester(t, tc.id)
			demo, _ := showcase.Find(tc.id)
			tester.SetSize(352, demo.Height)
			bounds, ok := tester.Find(tc.content)
			if !ok || bounds.H <= 0 || bounds.X+bounds.W > 340 || bounds.Y+bounds.H > float32(demo.Height)-12 {
				t.Fatalf("mobile content clipped: %s %+v", tc.content, bounds)
			}
		})
	}
}

func TestExampleDateRangeRespectsQuickControls(t *testing.T) {
	for _, control := range []string{"disabled", "readOnly"} {
		t.Run(control, func(t *testing.T) {
			tester, cfg := exampleTester(t, "input-date")
			cfg.Values[control] = true
			tester.Frame()
			// "Date range start" names the group of segments; a press reaches one of them.
			clickExample(t, tester, "Date range start day")
			tester.Type("2030-11-06")
			tester.Key(ui.Ctrl, ui.KeyA)
			tester.Key(ui.Ctrl, ui.KeyC)
			if tester.Clipboard() != "" {
				t.Fatalf("%s range accepted text", control)
			}
			cfg.Values[control] = false
			tester.Frame()
			clickExample(t, tester, "Date range start day")
			tester.Type("2030-11-06")
			tester.Key(ui.Ctrl, ui.KeyA)
			tester.Key(ui.Ctrl, ui.KeyC)
			if tester.Clipboard() != "2030-11-06" {
				t.Fatal("enabled range did not accept text")
			}
			cfg.Values["showCalendar"] = true
			tester.Frame()
			if _, found := tester.Find("Choose Date range"); !found {
				t.Fatal("ShowCalendar did not enable the range trigger")
			}
			clickExample(t, tester, "Choose Date range")
			if _, found := tester.Find("Date range calendar"); !found {
				t.Fatal("range calendar did not open")
			}
			cfg.Values["showCalendar"] = false
			tester.Frame()
			if _, found := tester.Find("Choose Date range"); found {
				t.Fatal("range calendar trigger remained visible")
			}
			if _, found := tester.Find("Date range calendar"); found {
				t.Fatal("range calendar remained open after ShowCalendar was disabled")
			}
		})
	}
}

func submitPreviewSentinel(example Example) {
	options := []nui.Option[string]{{Value: "sentinel", Label: "Sentinel", Description: "Submitted dataset survives"}}
	items := []nui.ListboxItem{{ID: "sentinel", Label: "Sentinel", Description: "Submitted dataset survives"}}
	menus := []nui.MenuItem{{ID: "sentinel", Label: "Sentinel", Description: "Submitted dataset survives"}}
	switch s := example.(type) {
	case *selectExample:
		s.SingleOptions.SetOptions(options)
		s.Open = true
	case *listboxExample:
		s.List.SetItems(items)
	case *select_menuExample:
		s.Menu.SetItems(items)
		s.Menu.Open = true
	case *input_menuExample:
		s.Search.SetOptions(options)
		s.Open = true
	case *dropdown_menuExample:
		s.Menu.SetItems(menus)
		s.Menu.Open = true
	case *context_menuExample:
		s.Menu.SetItems(menus)
		s.Menu.Open = true
	}
}

func openPreviewChoices(example Example) {
	switch s := example.(type) {
	case *selectExample:
		s.Open, s.ManyOpen = true, false
	case *select_menuExample:
		s.Menu.Open = true
	case *input_menuExample:
		s.Open = true
	case *dropdown_menuExample:
		s.Menu.Open = true
	case *context_menuExample:
		s.Menu.Open = true
	}
}

func TestChoicePreviewsKeepSubmittedDataAcrossBuilds(t *testing.T) {
	for _, id := range []string{"select", "listbox", "select-menu", "input-menu", "dropdown-menu", "context-menu"} {
		t.Run(id, func(t *testing.T) {
			demo, _ := showcase.Find(id)
			cfg, err := demo.Normalize(showcase.Config{Locale: "en"})
			if err != nil {
				t.Fatal(err)
			}
			example, err := New(id)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(example.Dispose)
			if err := example.Configure(cfg); err != nil {
				t.Fatal(err)
			}
			tt := ui.NewTester(func(c *ui.Context) {
				app := cfg.Theme()
				app.DisableAnimations = true
				th := nui.App(c, app)
				ui.Column(c.Key("preview")).Fill().Padding(24).Gap(16).Children(func() { example.View(c, th, cfg) })
			}, 760, demo.Height)
			submitPreviewSentinel(example)
			tt.Frame()
			if input, ok := example.(*input_menuExample); ok {
				// Replacing InputMenu data dismisses the previous popup. Reopen
				// after that update to inspect the newly submitted rows.
				input.Open = true
				tt.Frame()
			}
			if !tt.HasText("Submitted dataset survives") {
				t.Fatal("view replaced the explicitly submitted dataset")
			}
			for range 4 {
				tt.Frame()
			}
			cfg.Mode = "dark"
			cfg.Values["size"] = "lg"
			tt.Frame()
			if !tt.HasText("Submitted dataset survives") {
				t.Fatal("appearance or settled builds resubmitted example defaults")
			}
			if selectExample, ok := example.(*selectExample); ok {
				selectExample.Open, selectExample.ManyOpen = false, true
				tt.Frame()
				if tt.HasText("Submitted dataset survives") {
					t.Fatal("single and multiple preview controls shared their dataset")
				}
			}
			// A fresh instance starts from its own submitted defaults, even while
			// another window has custom state at the same component keys.
			fresh, err := New(id)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(fresh.Dispose)
			if err := fresh.Configure(cfg); err != nil {
				t.Fatal(err)
			}
			openPreviewChoices(fresh)
			other := ui.NewTester(func(c *ui.Context) {
				fresh.View(c, nui.App(c, nui.AppConfig{DisableAnimations: true}), cfg)
			}, 760, demo.Height)
			openPreviewChoices(example)
			tt.Frame()
			if !tt.HasText("Submitted dataset survives") {
				t.Fatal("creating another window replaced the first instance's dataset")
			}
			example.Dispose()
			other.Frame()
			original := map[string]string{"select": "Backend services", "listbox": "Native applications", "select-menu": "Native applications", "input-menu": "Backend services", "dropdown-menu": "Change project details", "context-menu": "Change project details"}[id]
			if other.HasText("Submitted dataset survives") || !other.HasText(original) {
				t.Fatal("preview instances shared submitted data")
			}
		})
	}
}

func TestMenuPreviewSubmitsOnlyChangedConfigurationOrActions(t *testing.T) {
	demo, _ := showcase.Find("dropdown-menu")
	cfg, _ := demo.Normalize(showcase.Config{Locale: "en"})
	example, _ := New("dropdown-menu")
	s := example.(*dropdown_menuExample)
	defer s.Dispose()
	tt := ui.NewTester(func(c *ui.Context) { s.View(c, nui.App(c, nui.AppConfig{DisableAnimations: true}), cfg) }, 760, demo.Height)
	submissions, submit := 0, s.SubmitItems
	s.SubmitItems = func() { submissions++; submit() }
	for range 4 {
		tt.Frame()
	}
	cfg.Values["size"] = "lg"
	tt.Frame()
	if submissions != 0 {
		t.Fatal("settled or size-only changes resubmitted data")
	}
	cfg.Values["avatar"] = !cfg.Bool("avatar")
	tt.Frame()
	if submissions != 1 {
		t.Fatal("descriptor configuration did not submit once")
	}
	s.Menu.Open = true
	tt.Frame()
	clickExample(t, tt, "Pinned")
	if submissions != 2 || !s.Pinned || s.CheckedChanges != 1 {
		t.Fatal("checked action did not submit its new controlled value once")
	}
	clickExample(t, tt, "Reverse actions")
	if submissions != 3 || !s.Reverse {
		t.Fatal("reorder did not submit once")
	}
	tt.Frame()
	if submissions != 3 {
		t.Fatal("reordered rows were resubmitted by the next build")
	}
}

func TestDisposedRemotePreviewCannotPublishIntoReset(t *testing.T) {
	first, _ := New("select-menu")
	old := first.(*select_menuExample)
	_, ticket := old.Results.Start(context.Background(), "old")
	first.Dispose()
	second, _ := New("select-menu")
	fresh := second.(*select_menuExample)
	defer second.Dispose()
	if old.Results.Complete(ticket, []nui.ListboxItem{{ID: "old", Label: "Stale"}}, nil) || fresh.Results.Complete(ticket, nil, nil) {
		t.Fatal("disposed or foreign request published into preview state")
	}
}

func TestChoicePreviewDisposalRetainsDataAndDraft(t *testing.T) {
	for _, id := range []string{"input-menu", "listbox", "select-menu", "dropdown-menu", "context-menu"} {
		t.Run(id, func(t *testing.T) {
			example, err := New(id)
			if err != nil {
				t.Fatal(err)
			}
			switch s := example.(type) {
			case *input_menuExample:
				s.Open, s.Search.Open, s.Search.Query = true, true, "draft"
				s.Search.SelectedValues.Add("go")
				example.Dispose()
				if s.Open || s.Search.Open || s.Search.Searching() || s.Search.Query != "draft" || !s.Search.SelectedValues.Has("go") {
					t.Fatal("InputMenu disposal left its external binding open or cleared the app model")
				}
			case *listboxExample:
				s.List.Query = "draft"
				s.Values.Add("go")
				example.Dispose()
				if s.List.Searching() || s.List.Query != "draft" || !s.Values.Has("go") {
					t.Fatal("Listbox disposal changed the app model")
				}
			case *select_menuExample:
				s.Menu.Open, s.Remote.Open, s.Menu.Query = true, true, "draft"
				s.Values.Add("go")
				example.Dispose()
				if s.Menu.Open || s.Remote.Open || s.Menu.Searching() || s.Remote.Searching() || s.Menu.Query != "draft" || !s.Values.Has("go") {
					t.Fatal("SelectMenu disposal did not close both local and remote controls")
				}
			case *dropdown_menuExample:
				s.Menu.Open, s.Menu.Query = true, "draft"
				example.Dispose()
				if s.Menu.Open || s.Menu.Searching() || s.Menu.Query != "draft" {
					t.Fatal("DropdownMenu disposal did not preserve the draft while closing")
				}
			case *context_menuExample:
				s.Menu.Open, s.Menu.Query = true, "draft"
				example.Dispose()
				if s.Menu.Open || s.Menu.Searching() || s.Menu.Query != "draft" {
					t.Fatal("ContextMenu disposal did not preserve the draft while closing")
				}
			}
		})
	}
}
