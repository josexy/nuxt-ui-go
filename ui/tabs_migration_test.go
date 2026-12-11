package nui_test

import (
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
	for _, dark := range []bool{false, true} {
		for _, override := range []bool{false, true} {
			t.Run(fmt.Sprintf("%v/%v", dark, override), func(t *testing.T) {
				value := ui.NewSignal("a")
				want := s.RGB(0, 120, 220)
				tt := tester(t, func() {
					th := nui.App(nui.AppConfig{DisableAnimations: true}).WithComponent(nui.ComponentTabs, nui.ComponentTheme{Slots: nui.Slots{nui.Trigger: s.Background(want)}})
					parts := nui.Slots{}
					if override {
						parts[nui.Indicator] = s.Background(s.RGB(255, 0, 255))
					}
					nui.Tabs(th, value, []nui.TabItem{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}}, nui.TabsOptions{Slots: parts}).Style(s.Width(400))
				}, 450, 100)
				tt.SetDark(dark)
				click(t, tt, "Second")
				if override {
					want = s.RGB(255, 0, 255)
				}
				area := bounds(t, tt, "Second")
				if countWhere(tt.Image(), area, func(c color.RGBA) bool { return shows(c, want) }) < 100 {
					t.Fatal("constant Trigger / specific Indicator precedence changed")
				}
				clean(t, tt)
			})
		}
	}
}

func TestTabsGlobalIndicatorSlot(t *testing.T) {
	value := ui.NewSignal("a")
	ink := s.RGB(0, 120, 220)
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true}).WithComponent(nui.ComponentTabs, nui.ComponentTheme{Slots: nui.Slots{nui.Indicator: s.Background(ink)}})
		nui.Tabs(th, value, []nui.TabItem{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}}, nui.TabsOptions{}).Style(s.Width(400))
	}, 450, 100)
	click(t, tt, "Second")
	if countWhere(tt.Image(), bounds(t, tt, "Second"), func(c color.RGBA) bool { return shows(c, ink) }) < 100 {
		t.Fatal("global Indicator slot did not reach the selected pill")
	}
	clean(t, tt)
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
