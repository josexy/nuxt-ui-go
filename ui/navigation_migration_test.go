package nui_test

import (
	"image/color"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func TestBreadcrumbReactiveKeysActionsAndEllipsis(t *testing.T) {
	calls := 0
	limit := ui.NewSignal(0)
	items := ui.NewSignalFunc([]nui.BreadcrumbItem{{ID: "home", Label: "Home", OnSelect: func() { calls++ }}, {ID: "team", Label: "Team"}, {ID: "project", Label: "Project"}, {ID: "page", Label: "Current", OnSelect: func() { calls++ }}}, nil)
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.Breadcrumb(th, items, func() nui.BreadcrumbOptions { return nui.BreadcrumbOptions{MaxItems: limit.Get()} }).Style(s.Width(450))
	}, 500, 120)
	click(t, tt, "Home")
	tt.Key(0, ui.KeySpace)
	if calls != 1 {
		t.Fatal("Space activated a native link")
	}
	tt.Key(0, ui.KeyEnter)
	if calls != 2 {
		t.Fatal("link Enter did not activate once")
	}
	next := slices.Clone(items.Peek())
	next[0].Label = "Start"
	items.Set(next)
	tt.SetDark(true)
	tt.Frame()
	if !tt.Focused("Start") {
		t.Fatal("breadcrumb rename/theme lost focus")
	}
	limit.Set(2)
	tt.Frame()
	if tt.HasText("Team") || tt.HasText("Project") || !tt.HasText("Current") {
		t.Fatal("bounded breadcrumb did not collapse middle items")
	}
	if a, _ := tt.AccessByRole(ui.RoleLink, "Current"); a.Description != "Current page" {
		t.Fatalf("current-page description %q", a.Description)
	}
	click(t, tt, "Current")
	if calls != 3 {
		t.Fatal("last link did not remain actionable")
	}
	clean(t, tt)
}

func TestBreadcrumbColorAndThemeRestyleTheLink(t *testing.T) {
	ink := ui.NewSignal(nui.Primary)
	tt := tester(t, func() {
		nui.Breadcrumb(nui.App(nui.AppConfig{DisableAnimations: true}), []nui.BreadcrumbItem{{ID: "page", Label: "Current", OnSelect: func() {}}}, func() nui.BreadcrumbOptions { return nui.BreadcrumbOptions{Color: ink.Get()} })
	}, 300, 100)
	ink.Set(nui.Info)
	tt.Frame()
	for _, dark := range []bool{false, true} {
		tt.SetDark(dark)
		tt.Frame()
		want := nui.Light().Info
		if dark {
			want = nui.Dark().Info
		}
		if countWhere(tt.Image(), bounds(t, tt, "Current"), func(c color.RGBA) bool { return shows(c, want) }) < 4 {
			t.Fatal("shared Item/Trigger binding froze the link color")
		}
	}
	clean(t, tt)
}

func TestPaginationNativeCallbacksLocaleAndBounds(t *testing.T) {
	page, total := ui.NewSignal(0), ui.NewSignal(100)
	disabled, edges := ui.NewSignal(false), ui.NewSignal(false)
	changes := 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.Pagination(th, page, func() nui.PaginationOptions {
			return nui.PaginationOptions{Total: total.Get(), SiblingCount: nui.Set(0), ShowEdges: nui.Set(edges.Get()), Disabled: disabled.Get(), OnChange: func(int) { changes++ }}
		})
	}, 600, 160)
	if page.Peek() != 1 || changes != 0 {
		t.Fatal("initial page correction notified")
	}
	click(t, tt, "Next page")
	if page.Peek() != 2 || changes != 1 {
		t.Fatal("next page did not change once")
	}
	disabled.Set(true)
	tt.Frame()
	if a, _ := tt.AccessByRole(ui.RoleButton, "Next page"); !a.Disabled {
		t.Fatal("pagination did not inherit disabled")
	}
	disabled.Set(false)
	page.Set(50)
	tt.Frame()
	if page.Peek() != 10 || changes != 1 {
		t.Fatal("external page correction notified")
	}
	total.Set(20)
	tt.Frame()
	if page.Peek() != 2 || changes != 1 {
		t.Fatal("reduced total correction")
	}
	edges.Set(true)
	tt.Frame()
	click(t, tt, "Page 1")
	if page.Peek() != 1 || changes != 2 {
		t.Fatal("numbered page callback")
	}
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if a, _ := tt.AccessByRole(ui.RoleButton, "下一页"); a.Disabled {
		t.Fatal("translated next page unavailable")
	}
	clean(t, tt)
}

func TestStepperKeysRulesContentIdentityAndFocus(t *testing.T) {
	value, draft := ui.NewSignal("one"), ui.NewSignal("Draft")
	vertical, linear, allow := ui.NewSignal(false), ui.NewSignal(true), ui.NewSignal(false)
	changes, builds := 0, 0
	items := ui.NewSignalFunc([]nui.StepItem{{ID: "one", Title: "One", Content: func(th nui.Theme) { nui.Input(th, draft, nui.InputOptions{Label: "First editor"}) }}, {ID: "two", Title: "Two", Content: func(th nui.Theme) { builds++; nui.Input(th, draft, nui.InputOptions{Label: "Second editor"}) }}, {ID: "three", Title: "Three"}}, nil)
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.Stepper(th, value, items, func() nui.StepperOptions {
			return nui.StepperOptions{Vertical: vertical.Get(), Linear: nui.Set(linear.Get()), CanSelect: func(id string) bool { return id != "three" || allow.Peek() }, OnChange: func(string) { changes++ }}
		}).Style(s.Width(450))
	}, 600, 400)
	if a, _ := tt.AccessByRole(ui.RoleButton, "Three"); !a.Disabled {
		t.Fatal("linear future step enabled")
	}
	click(t, tt, "Two")
	click(t, tt, "Second editor")
	tt.Key(ui.Ctrl, ui.KeyA)
	vertical.Set(true)
	tt.SetDark(true)
	tt.Frame()
	if !tt.Focused("Second editor") || builds != 1 {
		t.Fatal("step layout remounted body")
	}
	tt.Type("Kept")
	value.Set("one")
	tt.Frame()
	tt.Frame()
	if !tt.Focused("One") || changes != 1 {
		t.Fatalf("external step change: changes=%d focus=%v", changes, tt.AccessAll())
	}
	linear.Set(false)
	tt.Frame()
	tt.Key(0, ui.KeyEnd)
	if !tt.Focused("Three") || value.Peek() != "one" {
		t.Fatal("roving focus activated step")
	}
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != "one" || changes != 1 {
		t.Fatal("CanSelect refusal ignored")
	}
	allow.Set(true)
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != "three" || changes != 2 {
		t.Fatal("accepted step callback")
	}
	next := slices.Clone(items.Peek())
	slices.Reverse(next)
	items.Set(next)
	tt.Frame()
	if !tt.Focused("Three") || changes != 2 {
		t.Fatal("step reorder lost focus or notified")
	}
	clean(t, tt)
}

func TestTimelineSelectionPresentationAndStableContent(t *testing.T) {
	horizontal, reverse := ui.NewSignal(false), ui.NewSignal(false)
	current := ui.NewSignal("design")
	draft := ui.NewSignal("Draft")
	selected := ""
	calls, builds := 0, 0
	items := ui.NewSignalFunc([]nui.TimelineItem{{ID: "plan", Title: "Plan", Time: "Monday", Description: "Prepare"}, {ID: "design", Title: "Design", Time: "Tuesday", Content: func(th nui.Theme) { builds++; nui.Input(th, draft, nui.InputOptions{Label: "Timeline editor"}) }}, {ID: "ship", Title: "Ship", Time: "Friday"}}, nil)
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.Timeline(th, items, func() nui.TimelineOptions {
			return nui.TimelineOptions{Horizontal: horizontal.Get(), Reverse: reverse.Get(), CurrentID: current.Get(), OnSelect: func(id string) { selected = id; calls++ }}
		}).Style(s.Width(550))
	}, 600, 450)
	click(t, tt, "Timeline editor")
	tt.Key(ui.Ctrl, ui.KeyA)
	horizontal.Set(true)
	reverse.Set(true)
	tt.SetDark(true)
	tt.Frame()
	if !tt.Focused("Timeline editor") || builds != 1 {
		t.Fatal("timeline presentation replaced content")
	}
	tt.Type("Kept")
	next := slices.Clone(items.Peek())
	slices.Reverse(next)
	items.Set(next)
	tt.Frame()
	if builds != 1 || !tt.Focused("Timeline editor") {
		t.Fatal("timeline reorder lost local editor")
	}
	if err := tt.Focus("Plan"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if selected != "plan" || calls != 1 || current.Peek() != "design" {
		t.Fatal("timeline activation changed progress or fired twice")
	}
	clean(t, tt)
}
