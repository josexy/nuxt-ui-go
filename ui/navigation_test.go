package nui_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"slices"
	"testing"
	"time"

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

func TestPaginationSiblingCount(t *testing.T) {
	count := ui.NewSignal(nui.Optional[int]{})
	tt := tester(t, func() {
		nui.Pagination(nui.Fixed(nui.Light()), ui.NewSignal(5), func() nui.PaginationOptions {
			return nui.PaginationOptions{Total: 100, PageSize: 10, SiblingCount: count.Get(), ShowControls: nui.Set(false)}
		})
	}, 600, 120)
	for _, tc := range []struct {
		count nui.Optional[int]
		pages []int
	}{
		{nui.Optional[int]{}, []int{3, 4, 5, 6, 7}},
		{nui.Set(0), []int{5}},
		{nui.Set(1), []int{4, 5, 6}},
	} {
		count.Set(tc.count)
		tt.Frame()
		for page := 1; page <= 10; page++ {
			_, visible := tt.AccessByRole(ui.RoleButton, fmt.Sprintf("Page %d", page))
			if visible != slices.Contains(tc.pages, page) {
				t.Errorf("SiblingCount=%+v: page %d visible=%t, want pages %v", tc.count, page, visible, tc.pages)
			}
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

func TestTimelineReverseKeepsCurrentID(t *testing.T) {
	items := []nui.TimelineItem{{ID: "a", Title: "First"}, {ID: "b", Title: "Second"}, {ID: "c", Title: "Last"}}
	current, reverse := ui.NewSignal("c"), ui.NewSignal(false)
	tokens := nui.Light()
	tokens.Primary = magenta
	tt := tester(t, func() {
		nui.Timeline(nui.Fixed(tokens), items, func() nui.TimelineOptions {
			return nui.TimelineOptions{CurrentID: current.Get(), Reverse: reverse.Get()}
		})
	}, 360, 280)
	for _, tc := range []struct {
		id      string
		reverse bool
		lit     []string
	}{
		{"c", false, []string{"a", "b", "c"}},
		{"c", true, []string{"c"}},
		{"b", true, []string{"b", "c"}},
		{"missing", true, nil},
		{"", false, nil},
	} {
		current.Set(tc.id)
		reverse.Set(tc.reverse)
		tt.Frame()
		for _, item := range items {
			row := accessByRole(t, tt, ui.RoleListItem, item.Title)
			lit := countWhere(tt.Image(), row.Bounds, func(c color.RGBA) bool { return shows(c, magenta) }) > 0
			if lit != slices.Contains(tc.lit, item.ID) {
				t.Errorf("CurrentID=%q Reverse=%t: item %s highlighted=%t", tc.id, tc.reverse, item.ID, lit)
			}
		}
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

func TestTabsBindingsKeysPanelsAndKeptEditor(t *testing.T) {
	value, draft := ui.NewSignal("a"), ui.NewSignal("Original")
	keep, vertical, manual := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	changes, builds := 0, 0
	items := ui.NewSignalFunc([]nui.TabItem{{ID: "a", Label: "Account", Content: func(th nui.Theme) { builds++; nui.Input(th, draft, nui.InputOptions{Label: "Draft"}) }}, {ID: "b", Label: "Disabled", Disabled: true}, {ID: "c", Label: "Password", Content: func(nui.Theme) { ui.Text("Password content") }}}, nil)
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.Tabs(th, value, items, func() nui.TabsOptions {
			mode := nui.ActivationAutomatic
			if manual.Get() {
				mode = nui.ActivationManual
			}
			return nui.TabsOptions{Label: "Settings", KeepMounted: keep.Get(), Vertical: vertical.Get(), ActivationMode: mode, OnChange: func(string) { changes++ }}
		}).Style(s.Width(400))
	}, 500, 400)
	panel, ok := tt.AccessByRole(ui.RoleTabPanel, "Account")
	if !ok {
		t.Fatal("missing named tab panel")
	}
	tab, _ := tt.AccessByRole(ui.RoleTab, "Account")
	if len(tab.Controls) != 1 || tab.Controls[0] != panel.Name {
		t.Fatalf("tab/panel relationship %#v -> %#v", tab, panel)
	}
	click(t, tt, "Draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	keep.Set(true)
	vertical.Set(true)
	tt.SetDark(true)
	tt.Frame()
	if !tt.Focused("Draft") || builds != 1 {
		t.Fatal("presentation replaced the editor")
	}
	tt.Type("Kept")
	value.Set("c")
	tt.Frame()
	if !tt.Focused("Password") || changes != 0 {
		t.Fatal("external selection lost focus or notified")
	}
	if _, ok := tt.AccessByRole(ui.RoleTabPanel, "Account"); ok {
		t.Fatal("hidden kept panel accessible")
	}
	tt.Key(0, ui.KeyUp)
	if value.Peek() != "a" || !tt.Focused("Account") || changes != 1 {
		t.Fatal("vertical keys did not skip disabled tab")
	}
	click(t, tt, "Draft")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if draft.Peek() != "Original" || builds != 1 {
		t.Fatal("kept tab lost native undo")
	}
	manual.Set(true)
	tt.Frame()
	click(t, tt, "Account")
	tt.Key(0, ui.KeyEnd)
	if value.Peek() != "a" || !tt.Focused("Password") || changes != 1 {
		t.Fatal("manual arrow activated a tab")
	}
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != "c" || changes != 2 {
		t.Fatal("manual activation count")
	}
	copy := slices.Clone(items.Peek())
	slices.Reverse(copy)
	copy[2].Label = "Profile"
	items.Set(copy)
	tt.Frame()
	if !tt.Focused("Password") || changes != 2 {
		t.Fatal("reorder changed current tab")
	}
	value.Set("a")
	tt.Frame()
	click(t, tt, "Draft")
	items.Set(copy[:2])
	tt.Frame()
	tt.Frame()
	if value.Peek() != "c" || !tt.Focused("Password") || changes != 2 {
		t.Fatal("removal correction did not restore focus silently")
	}
	clean(t, tt)
}

func TestTabsWithoutContentRelationship(t *testing.T) {
	value, content := ui.NewSignal("a"), ui.NewSignal(true)
	items := ui.NewSignalFunc([]nui.TabItem{{ID: "a", Label: "Account", Content: func(nui.Theme) { ui.Text("Body") }}}, nil)
	tt := tester(t, func() {
		nui.Tabs(nui.App(nui.AppConfig{}), value, items, func() nui.TabsOptions {
			return nui.TabsOptions{Content: nui.Set(content.Get())}
		})
	}, 400, 200)
	check := func() {
		t.Helper()
		if _, ok := tt.AccessByRole(ui.RoleTabPanel, "Account"); ok {
			t.Fatal("absent content exposed a panel")
		}
		if a, _ := tt.AccessByRole(ui.RoleTab, "Account"); len(a.Controls) != 0 {
			t.Fatal("tab controls an absent panel")
		}
	}
	content.Set(false)
	tt.Frame()
	check()
	items.Set([]nui.TabItem{{ID: "a", Label: "Account"}})
	content.Set(true)
	tt.Frame()
	check()
	clean(t, tt)
}

func TestTabsIndicatorMovesOnlyAtFull(t *testing.T) {
	for _, l := range motionLevels {
		t.Run(l.name, func(t *testing.T) {
			value := ui.NewSignal("a")
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{DisableAnimations: l.off}).Derive(func(tk nui.Tokens) nui.Tokens { tk.Motion.Reduce = tk.Motion.Reduce || l.reduce; return tk })
				nui.Tabs(th, value, []nui.TabItem{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}, {ID: "c", Label: "Third"}}, nui.TabsOptions{Slots: nui.Slots{nui.Indicator: s.Background(s.RGB(255, 0, 255))}}).Style(s.Width(450))
			}, 500, 120, ui.TesterOptions{ReduceMotion: l.desktop})
			left := func(im *image.RGBA) int {
				at := im.Bounds().Max.X
				for y := 0; y < im.Bounds().Max.Y; y++ {
					for x := 0; x < at; x++ {
						if shows(im.RGBAAt(x, y), s.RGB(255, 0, 255)) {
							at = x
							break
						}
					}
				}
				return at
			}
			before := left(tt.Image())
			click(t, tt, "Third")
			tt.Advance(40 * time.Millisecond)
			during := left(tt.Image())
			tt.Advance(time.Second)
			after := left(tt.Image())
			if after <= before {
				t.Fatalf("indicator did not reach third tab: %d -> %d", before, after)
			}
			if l.name == "full" && (during <= before || during >= after) {
				t.Fatalf("Full indicator did not travel: %d %d %d", before, during, after)
			}
			if (l.off || l.reduced()) && during != after {
				t.Fatal("Reduced/Off indicator moved")
			}
			clean(t, tt)
		})
	}
}

func TestTabsRovingFocusRevealsItsTrigger(t *testing.T) {
	value := ui.NewSignal("first")
	state := ui.NewScrollState()
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.ScrollArea(th, nui.ScrollAreaOptions{Direction: nui.ScrollHorizontal, State: state}, func() {
			nui.Tabs(th, value, []nui.TabItem{{ID: "first", Label: "First"}, {ID: "second", Label: "Second"}, {ID: "last", Label: "Last"}}, nui.TabsOptions{ActivationMode: nui.ActivationManual}).Style(s.Width(600))
		}).Style(s.Width(220), s.Height(80))
	}, 300, 120)
	if err := tt.Focus("First"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnd)
	a, _ := tt.AccessByRole(ui.RoleTab, "Last")
	if !a.Focused || a.Offscreen || a.Bounds.W < 190 || a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > 220 || value.Peek() != "first" {
		t.Fatalf("roving focus did not reveal the whole trigger: %#v", a)
	}
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != "last" {
		t.Fatal("revealed trigger did not activate")
	}
	clean(t, tt)
}

func TestTabsConstantTriggerAndIndicatorPrecedence(t *testing.T) {
	blue, pink := s.RGB(0, 120, 220), s.RGB(255, 0, 255)
	for _, tc := range []struct {
		name          string
		global, local nui.Slots
		want          s.Color
	}{
		{"trigger", nui.Slots{nui.Trigger: s.Background(blue)}, nil, blue},
		{"indicator", nui.Slots{nui.Indicator: s.Background(blue)}, nil, blue},
		{"instance", nui.Slots{nui.Trigger: s.Background(blue)}, nui.Slots{nui.Indicator: s.Background(pink)}, pink},
	} {
		for _, dark := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/dark=%v", tc.name, dark), func(t *testing.T) {
				tt := tester(t, func() {
					th := nui.App(nui.AppConfig{DisableAnimations: true}).WithComponent(nui.ComponentTabs, nui.ComponentTheme{Slots: tc.global})
					nui.Tabs(th, ui.NewSignal("a"), []nui.TabItem{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}}, nui.TabsOptions{Slots: tc.local}).Style(s.Width(400))
				}, 450, 100)
				tt.SetDark(dark)
				click(t, tt, "Second")
				if countWhere(tt.Image(), bounds(t, tt, "Second"), func(c color.RGBA) bool { return shows(c, tc.want) }) < 100 {
					t.Fatalf("selected pill did not show %v", tc.want)
				}
				clean(t, tt)
			})
		}
	}
}

func TestTabsOrientationAndRTLKeys(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		for _, rtl := range []bool{false, true} {
			t.Run(fmt.Sprintf("%v/%v", vertical, rtl), func(t *testing.T) {
				value := ui.NewSignal("a")
				tt := tester(t, func() {
					nui.Tabs(nui.App(nui.AppConfig{DisableAnimations: true}), value, []nui.TabItem{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}}, nui.TabsOptions{Vertical: vertical}).Style(s.Width(300))
				}, 400, 150)
				if rtl {
					tt.SetDirection(ui.RightToLeft)
				}
				click(t, tt, "First")
				wrong, next := ui.KeyDown, ui.KeyRight
				if rtl {
					next = ui.KeyLeft
				}
				if vertical {
					wrong, next = ui.KeyRight, ui.KeyDown
				}
				tt.Key(0, wrong)
				if value.Peek() != "a" || !tt.Focused("First") {
					t.Fatal("wrong-axis arrow moved the tab")
				}
				tt.Key(0, next)
				if value.Peek() != "b" || !tt.Focused("Second") {
					t.Fatal("direction-aware arrow did not choose the next tab")
				}
				clean(t, tt)
			})
		}
	}
}

func TestTabsBadgeOptionsFollowPublishedMetadata(t *testing.T) {
	custom := ui.NewSignal(false)
	value := ui.NewSignal("tab")
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.Tabs(th, value, func() []nui.TabItem {
			var badge *nui.BadgeOptions
			if custom.Get() {
				badge = &nui.BadgeOptions{Color: nui.Info, Variant: nui.Soft}
			}
			return []nui.TabItem{{ID: "tab", Label: "Tab", Badge: "42", BadgeOptions: badge}}
		}, nui.TabsOptions{}).Style(s.Width(300))
	}, 400, 100)
	custom.Set(true)
	tt.Frame()
	r := bounds(t, tt, "42")
	if countWhere(tt.Image(), r, func(c color.RGBA) bool { return shows(c, nui.Light().Info) }) < 3 {
		t.Fatal("badge ignored updated color/variant metadata")
	}
	clean(t, tt)
}

func TestTabsLongLabelsStayInsideTheList(t *testing.T) {
	tt := tester(t, func() {
		nui.Tabs(nui.App(nui.AppConfig{DisableAnimations: true}), ui.NewSignal("a"), []nui.TabItem{{ID: "a", Label: "Very long first project settings"}, {ID: "b", Label: "Very long second account settings"}}, nui.TabsOptions{Label: "List"}).Style(s.Width(260))
	}, 350, 120)
	list := bounds(t, tt, "List")
	for _, name := range []string{"Very long first project settings", "Very long second account settings"} {
		r := bounds(t, tt, name)
		if r.X < list.X || r.X+r.W > list.X+list.W {
			t.Fatalf("tab exceeds list: tab=%v list=%v", r, list)
		}
	}
	clean(t, tt)
}

func TestTabsMotionIndicatorAndInstanceIsolation(t *testing.T) {
	for _, l := range motionLevels {
		for _, vertical := range []bool{false, true} {
			for _, underline := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%v/%v", l.name, vertical, underline), func(t *testing.T) {
					a, b := ui.NewSignal("a"), ui.NewSignal("a")
					tt := tester(t, func() {
						th := nui.App(nui.AppConfig{DisableAnimations: l.off}).Derive(func(tk nui.Tokens) nui.Tokens { tk.Motion.Reduce = tk.Motion.Reduce || l.reduce; return tk })
						for i, v := range []*ui.Signal[string]{a, b} {
							nui.Tabs(th, v, []nui.TabItem{{ID: "a", Label: fmt.Sprintf("First %d", i)}, {ID: "b", Label: fmt.Sprintf("Second %d", i)}}, nui.TabsOptions{Vertical: vertical, Underline: underline, Slots: nui.Slots{nui.Indicator: s.Background(s.RGB(255, 0, 255))}}).Style(s.Width(300))
						}
					}, 600, 400, ui.TesterOptions{ReduceMotion: l.desktop})
					click(t, tt, "Second 0")
					tt.Advance(time.Second)
					if a.Peek() != "b" || b.Peek() != "a" {
						t.Fatal("tab state leaked across instances")
					}
					area := bounds(t, tt, "Second 0")
					area.X -= 6
					area.Y -= 6
					area.W += 12
					area.H += 12
					if countWhere(tt.Image(), area, func(c color.RGBA) bool { return shows(c, s.RGB(255, 0, 255)) }) < 4 {
						t.Fatalf("indicator lost its slot color: %v", area)
					}
					idle(t, tt, time.Second, "settled tabs")
					clean(t, tt)
				})
			}
		}
	}
}

func TestTabsAndPaginationCorrectAssignmentsAtCurrentBoundary(t *testing.T) {
	id, page := ui.NewSignal("a"), ui.NewSignal(1)
	calls := 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.Tabs(th, id, []nui.TabItem{{ID: "a", Label: "A", Content: func(nui.Theme) { ui.Text("First panel") }}, {ID: "b", Label: "B", Disabled: true}}, nui.TabsOptions{OnChange: func(string) { calls++ }})
		nui.Pagination(th, page, nui.PaginationOptions{Total: 100, OnChange: func(int) { calls++ }})
	}, 540, 350)
	for _, invalid := range []string{"b", "unknown", ""} {
		id.Set(invalid)
		page.Set(0)
		tt.Frame()
		if id.Peek() != "a" || page.Peek() != 1 || !tt.HasText("First panel") || calls != 0 {
			t.Fatalf("tab=%q page=%d calls=%d", id.Peek(), page.Peek(), calls)
		}
	}
	page.Set(10)
	tt.Frame()
	page.Set(11)
	tt.Frame()
	if page.Peek() != 10 || calls != 0 {
		t.Fatal("last page not clamped silently")
	}
	clean(t, tt)
}
