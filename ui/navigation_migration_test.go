package nui_test

import (
	"bytes"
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

func TestPaginationSlotsOverrideButtonStates(t *testing.T) {
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true}).WithComponent(nui.ComponentPagination, nui.ComponentTheme{Slots: nui.Slots{nui.Item: s.Background(nui.Light().Warning)}})
		nui.Pagination(th, ui.NewSignal(1), nui.PaginationOptions{Total: 40, Slots: nui.Slots{nui.Next: s.Background(magenta)}})
	}, 500, 100)
	for _, tc := range []struct {
		name  string
		color s.Color
	}{{"Page 1", nui.Light().Warning}, {"Next page", magenta}} {
		p := edge(t, tt, tc.name)
		tt.MoveTo(p)
		if got := pixel(tt, p); !shows(got, tc.color) {
			t.Errorf("%s lost hover override: %v", tc.name, got)
		}
		tt.Press(p, 0)
		if got := pixel(tt, p); !shows(got, tc.color) {
			t.Errorf("%s lost pressed override: %v", tc.name, got)
		}
		tt.Release(p)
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

func TestPanelActionReturnsFocus(t *testing.T) {
	for _, kind := range []string{"tabs", "stepper", "collapsible", "accordion", "carousel"} {
		t.Run(kind, func(t *testing.T) {
			for _, keyboard := range []bool{false, true} {
				target := "Second"
				calls := 0
				tt := tester(t, func() {
					th := nui.App(nui.AppConfig{DisableAnimations: true})
					ui.Column().Style(s.Padding(18), s.Width(400)).Children(func() {
						id := ui.NewSignal("one")
						open := ui.NewSignal(true)
						expanded := ui.NewSignalFunc([]string{"one"}, slices.Equal)
						index := ui.NewSignal(0)
						action := func(t nui.Theme) {
							nui.Button(t, "Continue", nui.ButtonOptions{}).OnClick(func() {
								calls++
								switch kind {
								case "tabs", "stepper":
									id.Set("two")
								case "collapsible":
									open.Set(false)
								case "accordion":
									expanded.Set(nil)
								case "carousel":
									index.Set(1)
								}
							})
						}
						switch kind {
						case "tabs":
							nui.Tabs(th, id, []nui.TabItem{{ID: "one", Label: "First", Content: action}, {ID: "two", Label: target}}, nui.TabsOptions{})
						case "stepper":
							nui.Stepper(th, id, []nui.StepItem{{ID: "one", Title: "First", Content: action}, {ID: "two", Title: target}}, nui.StepperOptions{})
						case "collapsible":
							target = "Details"
							nui.Collapsible(th, open, nui.CollapsibleOptions{Label: target}, action)
						case "accordion":
							target = "Details"
							nui.Accordion(th, expanded, []nui.AccordionItem{{ID: "one", Label: target, Content: action}}, nui.AccordionOptions{})
						case "carousel":
							target = "Guide slides"
							nui.Carousel(th, index, []nui.CarouselItem{{ID: "one", Build: action}, {ID: "two", Label: "Second"}}, nui.CarouselOptions{Label: "Guide"})
						}
					})
				}, 500, 320)
				if keyboard {
					if err := tt.Focus("Continue"); err != nil {
						t.Fatal(err)
					}
					tt.Key(0, ui.KeySpace)
				} else {
					click(t, tt, "Continue")
				}
				if calls != 1 || !tt.Focused(target) {
					t.Fatalf("keyboard=%v calls=%d, expected focus on %q", keyboard, calls, target)
				}
				away := ui.Point{X: 470, Y: 280}
				tt.MoveTo(away)
				got := tt.Image()
				tt.ClickAt(away)
				if bytes.Equal(got.Pix, tt.Image().Pix) == keyboard {
					t.Errorf("incorrect focus indicator after keyboard=%v", keyboard)
				}
				if err := tt.Focus(target); err != nil {
					t.Fatal(err)
				}
				if bytes.Equal(got.Pix, tt.Image().Pix) != keyboard {
					t.Errorf("keyboard focus did not recover after blur, keyboard=%v", keyboard)
				}
				clean(t, tt)
			}
		})
	}
}

func TestStepperPanelAutofocusAfterSelection(t *testing.T) {
	step := ui.NewSignal("one")
	tt := tester(t, func() {
		nui.Stepper(nui.App(nui.AppConfig{DisableAnimations: true}), step, []nui.StepItem{
			{ID: "one", Title: "First", Content: func(nui.Theme) { ui.Button("Continue") }},
			{ID: "two", Title: "Second", Content: func(nui.Theme) { ui.TextInput(ui.NewSignal("")).Label("Draft").AutoFocus() }},
		}, nui.StepperOptions{})
	}, 420, 260)
	click(t, tt, "Continue")
	step.Set("two")
	tt.Frame()
	tt.Frame()
	if !tt.Focused("Draft") {
		t.Fatal("stepper took focus back from the new panel")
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

func TestTimelineNestedControlsKeepTheirActivation(t *testing.T) {
	selections, clicks := 0, 0
	checked, draft := ui.NewSignal(false), ui.NewSignal("")
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.Timeline(th, []nui.TimelineItem{{ID: "row", Title: "Stage", Content: func(th nui.Theme) {
			nui.Button(th, "Action", nui.ButtonOptions{}).OnClick(func() { clicks++ })
			nui.Checkbox(th, checked, nui.CheckboxOptions{Label: "Confirm"})
			nui.Input(th, draft, nui.InputOptions{Label: "Notes"})
		}}}, nui.TimelineOptions{OnSelect: func(string) { selections++ }})
	}, 400, 260)
	for _, label := range []string{"Action", "Confirm", "Notes"} {
		if err := tt.Focus(label); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeySpace)
		if selections != 0 {
			t.Fatalf("Space in %s selected the timeline row", label)
		}
	}
	if clicks != 1 || !checked.Peek() {
		t.Fatal("nested button or checkbox did not activate")
	}
	if err := tt.Focus("Stage"); err != nil {
		t.Fatal(err)
	}
	tt.KeyPress(0, ui.KeySpace)
	tt.KeyRepeat(0, ui.KeySpace)
	if selections != 0 {
		t.Fatal("row selected before Space release")
	}
	tt.KeyRelease(0, ui.KeySpace)
	if selections != 1 {
		t.Fatal("row did not select once on Space release")
	}
	clean(t, tt)
}
