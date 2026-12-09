//go:build nui_legacy

package nui_test

import (
	"bytes"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func toggleChecked(t *testing.T, tt *ui.Tester, label string, want bool) {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleToggleButton, label)
	if !ok || info.Checked != want {
		t.Fatalf("toggle %q accessibility = %+v, found=%v; want checked=%v", label, info, ok, want)
	}
}

func TestButtonAndToggleSpacePressRelease(t *testing.T) {
	for _, kind := range []string{"Button", "Toggle"} {
		for _, interrupt := range []string{"none", "disabled", "loading"} {
			t.Run(kind+"/"+interrupt, func(t *testing.T) {
				value, disabled, loading, pressed, calls := false, false, false, false, 0
				tt := ui.NewTester(func(c *ui.Context) {
					th := nui.Window(c, nui.Light())
					var control ui.Element
					if kind == "Button" {
						control = nui.Button(c.Key("control"), th, "Action", nui.ButtonOptions{Disabled: disabled, Loading: loading, Animate: nui.Set(false)}).OnClick(func() { calls++ })
					} else {
						control = nui.Toggle(c.Key("control"), th, &value, nui.ToggleButtonOptions{Label: "Action", Disabled: disabled, Loading: loading, Animate: nui.Set(false), OnChange: func(bool) { calls++ }})
					}
					pressed = control.Pressed()
				}, 240, 100)
				tt.Key(0, ui.KeyTab)
				tt.KeyDown(ui.KeySpace)
				if !pressed || calls != 0 || value {
					t.Fatalf("Space down: pressed=%v calls=%d value=%v", pressed, calls, value)
				}
				for range 3 {
					tt.KeyRepeat(0, ui.KeySpace)
				}
				if !pressed || calls != 0 || value {
					t.Fatal("Space repeat activated or lost pressed feedback")
				}
				disabled, loading = interrupt == "disabled", interrupt == "loading"
				tt.Frame()
				tt.KeyUp(ui.KeySpace)
				want := 1
				if interrupt != "none" {
					want = 0
				}
				if pressed || calls != want || value != (kind == "Toggle" && want == 1) {
					t.Fatalf("Space release: pressed=%v calls=%d value=%v, want %d activations", pressed, calls, value, want)
				}
				if interrupt != "none" {
					disabled, loading = false, false
					tt.Frame()
					focusLabel(t, tt, "Action")
				}
				tt.KeyDown(ui.KeyEnter)
				if calls != want+1 {
					t.Fatalf("unclaimed Enter down: %d activations, want %d", calls, want+1)
				}
				tt.KeyUp(ui.KeyEnter)
				value = true
				for range 3 {
					tt.Frame()
				}
				if calls != want+1 {
					t.Fatal("release, rebuild or programmatic update repeated activation")
				}
			})
		}
	}
}

func TestToggleActivationAndControlledState(t *testing.T) {
	value, calls, changed := false, 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.Window(c, nui.Light())
		e := nui.Toggle(c.Key("bold"), th, &value, nui.ToggleButtonOptions{Label: "Bold", OnChange: func(on bool) {
			calls++
			if on != value {
				t.Fatal("callback observed stale value")
			}
		}})
		if e.Changed() {
			changed++
		}
	}, 240, 100)
	toggleChecked(t, tt, "Bold", false)
	for i, activate := range []func(){func() { click(t, tt, "Bold") }, func() { tt.Key(0, ui.KeySpace) }, func() { tt.Key(0, ui.KeyEnter) }} {
		activate()
		tt.Frame()
		tt.Frame()
		if want := i%2 == 0; value != want || calls != i+1 || changed != i+1 {
			t.Fatalf("activation %d: value=%v callbacks=%d changed=%d", i, value, calls, changed)
		}
		toggleChecked(t, tt, "Bold", value)
	}
	value = false
	tt.Frame()
	toggleChecked(t, tt, "Bold", false)
	if calls != 3 || changed != 3 {
		t.Fatal("programmatic update emitted a change")
	}
}

func TestToggleDisabledAndLoading(t *testing.T) {
	for _, mode := range []string{"disabled", "loading", "parent", "field", "field-group"} {
		t.Run(mode, func(t *testing.T) {
			value, calls := false, 0
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.Window(c, nui.Light())
				build := func(c *ui.Context, th nui.Theme) ui.Element {
					return nui.Toggle(c.Key("toggle"), th, &value, nui.ToggleButtonOptions{Label: "Bold", Disabled: mode == "disabled", Loading: mode == "loading", Animate: nui.Set(false), OnChange: func(bool) { calls++ }})
				}
				switch mode {
				case "parent":
					ui.Column(c).Disabled(true).Children(func() { build(c, th) })
				case "field":
					nui.FormField(c, th, nui.FormFieldOptions{Disabled: true}, func(inner nui.Theme) { build(c, inner) })
				case "field-group":
					nui.FieldGroup(c, th, nui.FieldGroupOptions{Disabled: true}, []nui.FieldGroupItem{{ID: "bold", Build: build}})
				default:
					build(c, th)
				}
			}, 240, 100)
			click(t, tt, "Bold")
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeySpace)
			tt.Key(0, ui.KeyEnter)
			if value || calls != 0 {
				t.Fatalf("blocked toggle changed: value=%v calls=%d", value, calls)
			}
		})
	}
}

func TestToggleAppearanceAndThemePrecedence(t *testing.T) {
	for _, tc := range []struct {
		name  string
		on    bool
		theme nui.ComponentTheme
		opts  nui.ToggleButtonOptions
		want  nui.ButtonOptions
	}{
		{name: "inactive", want: nui.ButtonOptions{Color: nui.Neutral, Variant: nui.Ghost}},
		{name: "active", on: true, want: nui.ButtonOptions{Color: nui.Primary, Variant: nui.Soft}},
		{name: "inactive explicit", opts: nui.ToggleButtonOptions{Color: nui.Error, Variant: nui.Outline, Size: nui.XL}, want: nui.ButtonOptions{Color: nui.Error, Variant: nui.Outline, Size: nui.XL}},
		{name: "active explicit", on: true, opts: nui.ToggleButtonOptions{ActiveColor: nui.Success, ActiveVariant: nui.Solid}, want: nui.ButtonOptions{Color: nui.Success, Variant: nui.Solid}},
		{name: "theme", theme: nui.ComponentTheme{Color: nui.Warning, Variant: nui.Subtle, Size: nui.LG}, want: nui.ButtonOptions{Color: nui.Warning, Variant: nui.Subtle, Size: nui.LG}},
		{name: "instance", theme: nui.ComponentTheme{Color: nui.Warning, Variant: nui.Subtle, Size: nui.LG}, opts: nui.ToggleButtonOptions{Color: nui.Info, Variant: nui.LinkVariant, Size: nui.SM}, want: nui.ButtonOptions{Color: nui.Info, Variant: nui.LinkVariant, Size: nui.SM}},
		{name: "active beats inactive theme", on: true, theme: nui.ComponentTheme{Color: nui.Error, Variant: nui.Solid}, want: nui.ButtonOptions{Color: nui.Primary, Variant: nui.Soft}},
		{name: "instance parts", theme: nui.ComponentTheme{UI: nui.Styles{nui.Root: {Background: nui.Set(ui.RGB(100, 0, 0))}}}, opts: nui.ToggleButtonOptions{Decoration: nui.Decoration{UI: nui.Styles{nui.Root: {Background: nui.Set(ui.RGB(0, 100, 0))}}}}, want: nui.ButtonOptions{Color: nui.Neutral, Variant: nui.Ghost, UI: nui.Styles{nui.Root: {Background: nui.Set(ui.RGB(0, 100, 0))}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			actual := ui.NewTester(func(c *ui.Context) {
				th := nui.Window(c, nui.Light().WithComponent(nui.ComponentToggle, tc.theme))
				opts := tc.opts
				opts.Label = "Bold"
				nui.Toggle(c.Key("control"), th, &tc.on, opts)
			}, 180, 80)
			want := ui.NewTester(func(c *ui.Context) {
				nui.Button(c.Key("control"), nui.Window(c, nui.Light()), "Bold", tc.want)
			}, 180, 80)
			if !bytes.Equal(actual.Image().Pix, want.Image().Pix) {
				t.Fatal("toggle differs from expected button recipe")
			}
		})
	}
}

func TestToggleFieldIntegrationAndParts(t *testing.T) {
	value, other, calls := false, false, 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.Window(c, nui.Light())
		ui.Column(c).Gap(12).Children(func() {
			nui.FormField(c.Key("field"), th, nui.FormFieldOptions{Label: "Formatting", Size: nui.XL, Decoration: nui.Decoration{Style: func(slot nui.Slot, e ui.Element) {
				if slot == nui.Label {
					e.Label("Field label")
				}
			}}}, func(inner nui.Theme) {
				nui.Toggle(c.Key("bold"), inner, &value, nui.ToggleButtonOptions{Label: "Bold", Leading: lucide.Check(), Trailing: lucide.Check(), OnChange: func(bool) { calls++ }, Decoration: nui.Decoration{Style: func(slot nui.Slot, e ui.Element) {
					if slot == nui.Leading {
						e.Label("Leading")
					}
					if slot == nui.Trailing {
						e.Label("Trailing")
					}
				}}})
			})
			nui.FieldGroup(c.Key("joined"), th, nui.FieldGroupOptions{Size: nui.SM}, []nui.FieldGroupItem{
				{ID: "one", Build: func(c *ui.Context, inner nui.Theme) ui.Element {
					return nui.Toggle(c, inner, &other, nui.ToggleButtonOptions{Label: "One", Variant: nui.Outline})
				}},
				{ID: "two", Build: func(c *ui.Context, inner nui.Theme) ui.Element {
					return nui.Toggle(c, inner, &other, nui.ToggleButtonOptions{Label: "Two", Variant: nui.Outline})
				}},
			})
		})
	}, 400, 200)
	click(t, tt, "Field label")
	if !value || calls != 1 || !tt.Focused("Formatting") {
		t.Fatalf("field label did not toggle and focus: %v %d", value, calls)
	}
	tt.Frame()
	if calls != 1 {
		t.Fatal("field label callback repeated")
	}
	if bounds(t, tt, "Leading").W != 24 || bounds(t, tt, "Trailing").W != 24 {
		t.Fatal("field size did not reach accessories")
	}
	a, b := bounds(t, tt, "One"), bounds(t, tt, "Two")
	if a.H != 28 || b.X != a.X+a.W-1 {
		t.Fatalf("joined field geometry: %+v %+v", a, b)
	}
	_ = tt.Image()
}

func TestToggleTallSurfaceCentersParts(t *testing.T) {
	on := false
	tt := ui.NewTester(func(c *ui.Context) {
		nui.Toggle(c, nui.Window(c, nui.Light()), &on, nui.ToggleButtonOptions{Label: "Bold", Decoration: nui.Decoration{Style: func(slot nui.Slot, e ui.Element) {
			if slot == nui.Root {
				e.Height(64)
			}
			if slot == nui.Label {
				e.Label("Text part")
			}
		}}})
	}, 200, 100)
	root, label := bounds(t, tt, "Bold"), bounds(t, tt, "Text part")
	if label.Y != root.Y+(root.H-label.H)/2 {
		t.Fatalf("tall button label is not centered: root=%+v label=%+v", root, label)
	}
}

func TestToggleMotionAndLoading(t *testing.T) {
	for _, level := range motionLevels {
		for _, animate := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/%v", level.name, animate), func(t *testing.T) {
				on := false
				m := newMotionTester(level, 240, 100, func(c *ui.Context, th nui.Theme) {
					nui.Toggle(c.Key("bold"), th, &on, nui.ToggleButtonOptions{Label: "Bold", Animate: nui.Set(animate)}).Width(180)
				})
				r := bounds(t, m.Tester, "Bold")
				x, y := r.X+2, r.Y+r.H/2
				idle := m.at(x, y)
				on = true
				m.Frame()
				first := m.at(x, y)
				m.Advance(75 * time.Millisecond)
				mid := m.at(x, y)
				m.Advance(100 * time.Millisecond)
				last := m.at(x, y)
				if last == idle {
					t.Fatal("pressed appearance did not change")
				}
				if animate && !level.off {
					if first != idle || !between(mid, idle, last) {
						t.Fatal("pressed color did not fade")
					}
				} else if first != last {
					t.Fatal("disabled animation still faded")
				}
			})
		}
		t.Run(level.name+"/spinner", func(t *testing.T) {
			on := false
			m := newMotionTester(level, 240, 100, func(c *ui.Context, th nui.Theme) {
				nui.Toggle(c, th, &on, nui.ToggleButtonOptions{Label: "Bold", Loading: true, LoadingIcon: spinnerMarker, Decoration: nui.Decoration{Style: func(slot nui.Slot, e ui.Element) {
					if slot == nui.Leading {
						e.Label("Spinner")
					}
				}}})
			})
			r := bounds(t, m.Tester, "Spinner")
			start := markerAngle(t, m.Image(), r)
			m.Advance(250 * time.Millisecond)
			end := markerAngle(t, m.Image(), r)
			if (start == end) != level.off {
				t.Fatal("spinner ignored motion level")
			}
		})
	}
}

func TestTogglePanics(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value *bool
		opts  nui.ToggleButtonOptions
	}{
		{"nil", nil, nui.ToggleButtonOptions{Label: "Bold"}},
		{"missing accessible label", new(bool), nui.ToggleButtonOptions{Leading: lucide.Check()}},
		{"variant", new(bool), nui.ToggleButtonOptions{Label: "Bold", Variant: nui.None}},
		{"active variant", new(bool), nui.ToggleButtonOptions{Label: "Bold", ActiveVariant: nui.Variant(255)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if got := fmt.Sprint(recover()); !strings.HasPrefix(got, "nui:") {
					t.Fatalf("panic=%s", got)
				}
			}()
			ui.NewTester(func(c *ui.Context) { nui.Toggle(c, nui.Window(c, nui.Light()), tc.value, tc.opts) }, 200, 100)
		})
	}
}

func toggleItems() []nui.ToggleGroupItem[string] {
	return []nui.ToggleGroupItem[string]{{Value: "left", Label: "Left"}, {Value: "center", Label: "Center"}, {Value: "right", Label: "Right"}}
}

func TestToggleGroupSingleSelection(t *testing.T) {
	for _, prevent := range []bool{false, true} {
		t.Run(fmt.Sprint(prevent), func(t *testing.T) {
			value, calls, changes := "left", 0, 0
			tt := ui.NewTester(func(c *ui.Context) {
				if nui.ToggleGroup(c.Key("align"), nui.Window(c, nui.Light()), &value, toggleItems(), nui.ToggleGroupOptions{Label: "Alignment", PreventDeselect: prevent, OnChange: func() { calls++ }}).Changed() {
					changes++
				}
			}, 400, 100)
			if _, ok := tt.AccessByRole(ui.RoleGroup, "Alignment"); !ok {
				t.Fatal("missing group accessibility role")
			}
			click(t, tt, "Center")
			if value != "center" || calls != 1 || changes != 1 {
				t.Fatalf("selection %q calls=%d changes=%d", value, calls, changes)
			}
			toggleChecked(t, tt, "Left", false)
			toggleChecked(t, tt, "Center", true)
			click(t, tt, "Center")
			if prevent {
				if value != "center" || calls != 1 || changes != 1 {
					t.Fatal("PreventDeselect emitted a change")
				}
				toggleChecked(t, tt, "Center", true)
			} else {
				if value != "" || calls != 2 || changes != 2 {
					t.Fatal("selected item did not clear to zero")
				}
				toggleChecked(t, tt, "Center", false)
			}
			before := calls
			value = "right"
			tt.Frame()
			tt.Frame()
			toggleChecked(t, tt, "Right", true)
			if calls != before {
				t.Fatal("programmatic single selection emitted a change")
			}
		})
	}
}

func TestToggleGroupMultipleSelection(t *testing.T) {
	selected := chosenSelection([]string{"left"})
	calls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		nui.ToggleGroupMultiple(c.Key("styles"), nui.Window(c, nui.Light()), selected, toggleItems(), nui.ToggleGroupOptions{PreventDeselect: true, OnChange: func() { calls++ }})
	}, 400, 100)
	click(t, tt, "Center")
	if !slices.Equal(selected.Values(), []string{"left", "center"}) || calls != 1 {
		t.Fatal("multi-selection did not add independently")
	}
	click(t, tt, "Left")
	if !slices.Equal(selected.Values(), []string{"center"}) || calls != 2 {
		t.Fatal("multi-selection did not remove independently")
	}
	toggleChecked(t, tt, "Left", false)
	toggleChecked(t, tt, "Center", true)
	for _, mutate := range []func(){func() { selected.Add("right") }, func() { selected.Remove("center") }, func() { selected.Set([]string{"left"}) }, func() { selected.Clear() }} {
		mutate()
		tt.Frame()
		for _, item := range toggleItems() {
			toggleChecked(t, tt, item.Label, selected.Has(item.Value))
		}
	}
	if calls != 2 {
		t.Fatal("programmatic multi-selection emitted a change")
	}
}

func TestToggleGroupNavigation(t *testing.T) {
	for _, orientation := range []nui.Orientation{nui.Horizontal, nui.Vertical} {
		for _, rtl := range []bool{false, true} {
			for _, loop := range []nui.Optional[bool]{{}, nui.Set(true), nui.Set(false)} {
				t.Run(fmt.Sprintf("orientation=%v/rtl=%v/loop=%v", orientation, rtl, loop), func(t *testing.T) {
					value, calls := "left", 0
					items := toggleItems()
					items[1].Disabled = true
					tt := ui.NewTester(func(c *ui.Context) {
						th := nui.Window(c, nui.Light())
						ui.Column(c).Children(func() {
							nui.ToggleGroup(c.Key("align"), th, &value, items, nui.ToggleGroupOptions{Orientation: orientation, Loop: loop, OnChange: func() { calls++ }})
							nui.Button(c.Key("after"), th, "After", nui.ButtonOptions{})
						})
					}, 400, 240)
					if rtl {
						tt.SetDirection(ui.RightToLeft)
					}
					back, next := ui.KeyLeft, ui.KeyRight
					if rtl {
						back, next = next, back
					}
					if orientation == nui.Vertical {
						back, next = ui.KeyUp, ui.KeyDown
					}
					tt.Key(0, ui.KeyTab)
					if !tt.Focused("Left") {
						t.Fatal("group did not enter at first enabled item")
					}
					tt.Key(0, next)
					if !tt.Focused("Right") {
						t.Fatal("navigation did not skip disabled item")
					}
					tt.Key(0, next)
					wrapped := !loop.Set || loop.Value
					if tt.Focused("Left") != wrapped {
						t.Fatal("forward boundary ignored Loop")
					}
					tt.Key(0, ui.KeyHome)
					if !tt.Focused("Left") {
						t.Fatal("Home failed")
					}
					tt.Key(0, back)
					if tt.Focused("Right") != wrapped {
						t.Fatal("backward boundary ignored Loop")
					}
					tt.Key(0, ui.KeyEnd)
					if !tt.Focused("Right") {
						t.Fatal("End failed")
					}
					if value != "left" || calls != 0 {
						t.Fatal("navigation changed selection")
					}
					tt.Key(0, ui.KeySpace)
					if value != "right" || calls != 1 {
						t.Fatal("focused item did not activate")
					}
					tt.Key(0, ui.KeyTab)
					if !tt.Focused("After") {
						t.Fatal("group was not a single Tab stop")
					}
				})
			}
		}
	}
}

func TestToggleGroupNormalTabOrderAndReorder(t *testing.T) {
	value, calls := "left", 0
	items := toggleItems()
	tt := ui.NewTester(func(c *ui.Context) {
		nui.ToggleGroup(c.Key("align"), nui.Window(c, nui.Light()), &value, items, nui.ToggleGroupOptions{RovingFocus: nui.Set(false), OnChange: func() { calls++ }})
	}, 400, 100)
	for _, label := range []string{"Left", "Center", "Right"} {
		tt.Key(0, ui.KeyTab)
		if !tt.Focused(label) {
			t.Fatalf("normal Tab order skipped %s", label)
		}
	}
	tt.Key(0, ui.KeyEnter)
	slices.Reverse(items)
	items[0].Label = "Renamed right"
	tt.Frame()
	if value != "right" || calls != 1 || !tt.Focused("Renamed right") {
		t.Fatal("reorder or label edit lost business identity")
	}
	toggleChecked(t, tt, "Renamed right", true)
}

func TestToggleGroupDisabledAndLoading(t *testing.T) {
	for _, mode := range []string{"group", "parent", "field", "items"} {
		t.Run(mode, func(t *testing.T) {
			value, calls := "", 0
			items := toggleItems()
			if mode == "items" {
				items[0].Disabled, items[1].Loading = true, true
			}
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.Window(c, nui.Light())
				build := func(th nui.Theme) {
					nui.ToggleGroup(c.Key("align"), th, &value, items, nui.ToggleGroupOptions{Disabled: mode == "group", OnChange: func() { calls++ }})
				}
				if mode == "field" {
					nui.FormField(c, th, nui.FormFieldOptions{Disabled: true}, build)
				} else {
					ui.Column(c).Disabled(mode == "parent").Children(func() { build(th) })
				}
			}, 400, 100)
			click(t, tt, "Left")
			click(t, tt, "Center")
			if calls != 0 || value != "" {
				t.Fatal("disabled/loading item activated")
			}
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyEnter)
			if mode == "items" {
				if calls != 1 || value != "right" || !tt.Focused("Right") {
					t.Fatal("enabled sibling did not remain interactive")
				}
			} else if calls != 0 || value != "" {
				t.Fatal("disabled group activated")
			}
		})
	}
}

func TestToggleGroupDecorationAndLayout(t *testing.T) {
	value := ""
	groupCalls, itemCalls := map[nui.Slot]int{}, map[nui.Slot]int{}
	tt := ui.NewTester(func(c *ui.Context) {
		clear(groupCalls)
		clear(itemCalls)
		th := nui.Window(c, nui.Light().WithComponent(nui.ComponentToggleGroup, nui.ComponentTheme{UI: nui.Styles{nui.Item: {PaddingX: nui.Set(float32(30))}}}))
		items := toggleItems()[:2]
		items[0].Leading, items[0].Trailing = lucide.Check(), lucide.Check()
		items[0].Decoration = nui.Decoration{UI: nui.Styles{nui.Root: {PaddingX: nui.Set(float32(4))}}, Style: func(slot nui.Slot, e ui.Element) {
			itemCalls[slot]++
			if slot == nui.Root {
				e.Height(40)
			}
		}}
		nui.ToggleGroup(c, th, &value, items, nui.ToggleGroupOptions{Orientation: nui.Vertical, Block: true, Decoration: nui.Decoration{UI: nui.Styles{nui.Item: {PaddingX: nui.Set(float32(20))}, nui.Leading: {Foreground: nui.Set(ui.RGB(200, 0, 0))}}, Style: func(slot nui.Slot, e ui.Element) {
			groupCalls[slot]++
			if slot == nui.Item {
				e.Height(36)
			}
		}}}).Width(260)
	}, 400, 200)
	a, b := bounds(t, tt, "Left"), bounds(t, tt, "Center")
	if a.H != 40 || b.H != 36 || a.W != 260 || b.W != 260 || b.Y != a.Y+a.H+4 {
		t.Fatalf("layout or item Style precedence: %+v %+v", a, b)
	}
	if groupCalls[nui.Root] != 1 || groupCalls[nui.Item] != 2 || groupCalls[nui.Label] != 2 || itemCalls[nui.Root] != 1 || itemCalls[nui.Leading] != 1 || itemCalls[nui.Trailing] != 1 {
		t.Fatalf("slot routing: %v %v", groupCalls, itemCalls)
	}
}

func TestToggleGroupHorizontalBlockFits(t *testing.T) {
	value := "left"
	tt := ui.NewTester(func(c *ui.Context) {
		nui.ToggleGroup(c.Key("group"), nui.Window(c, nui.Light()), &value, toggleItems(), nui.ToggleGroupOptions{Block: true}).Width(300)
	}, 340, 100)
	for _, label := range []string{"Left", "Center", "Right"} {
		r := bounds(t, tt, label)
		if r.X < 0 || r.X+r.W > 300 || r.W < 90 {
			t.Fatalf("block item %s does not share the available width: %+v", label, r)
		}
	}
}

func TestToggleGroupPanics(t *testing.T) {
	for _, name := range []string{"nil single", "nil multiple", "duplicates", "nan", "icon only", "orientation"} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if got := fmt.Sprint(recover()); !strings.HasPrefix(got, "nui:") {
					t.Fatalf("panic=%s", got)
				}
			}()
			ui.NewTester(func(c *ui.Context) {
				th := nui.Window(c, nui.Light())
				value, items, opts := "", toggleItems(), nui.ToggleGroupOptions{}
				switch name {
				case "nil single":
					nui.ToggleGroup(c, th, nil, items, opts)
					return
				case "nil multiple":
					nui.ToggleGroupMultiple(c, th, nil, items, opts)
					return
				case "duplicates":
					items[1].Value = items[0].Value
				case "nan":
					v := 0.0
					nui.ToggleGroup(c, th, &v, []nui.ToggleGroupItem[float64]{{Value: math.NaN(), Label: "NaN"}}, opts)
					return
				case "icon only":
					items[0].Label = ""
					items[0].Leading = lucide.Check()
				case "orientation":
					opts.Orientation = nui.Orientation(255)
				}
				nui.ToggleGroup(c, th, &value, items, opts)
			}, 400, 100)
		})
	}
}
