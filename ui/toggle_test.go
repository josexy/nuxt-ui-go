package nui_test

import (
	"bytes"
	"fmt"
	"image"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

// toggleChecked fails t unless the toggle button named label is pressed as
// want says.
func toggleChecked(t *testing.T, tt *ui.Tester, label string, want bool) {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleToggleButton, label)
	if !ok || info.Checked != want {
		t.Fatalf("toggle %q accessibility = %+v, found=%v; want checked=%v", label, info, ok, want)
	}
}

func toggleItems() []nui.ToggleGroupItem[string] {
	return []nui.ToggleGroupItem[string]{{Value: "left", Label: "Left"}, {Value: "center", Label: "Center"}, {Value: "right", Label: "Right"}}
}

// Space presses a Button or a Toggle, showing its pressed look, and
// activates it as it is let go, once however long it is held, and not when the control is disabled or starts loading while it
// is held; Enter activates as it goes down. The app's writes activate
// nothing.
func TestButtonAndToggleSpacePressRelease(t *testing.T) {
	for _, kind := range []string{"Button", "Toggle"} {
		for _, interrupt := range []string{"none", "disabled", "loading"} {
			t.Run(kind+"/"+interrupt, func(t *testing.T) {
				value, disabled, loading := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
				calls := 0
				tt := tester(t, func() {
					th := nui.Fixed(nui.Light())
					if kind == "Button" {
						nui.Button(th, "Action", func() nui.ButtonOptions {
							return nui.ButtonOptions{Disabled: disabled.Get(), Loading: loading.Get(), Animate: nui.Set(false)}
						}).OnClick(func() { calls++ })
						return
					}
					nui.Toggle(th, value, func() nui.ToggleButtonOptions {
						return nui.ToggleButtonOptions{Label: "Action", Disabled: disabled.Get(), Loading: loading.Get(), Animate: nui.Set(false), OnChange: func(bool) { calls++ }}
					})
				}, 240, 100)
				r := bounds(t, tt, "Action")
				look := func() any { return tt.Image().RGBAAt(int(r.X+3), int(r.Y+r.H/2)) }
				tt.Key(0, ui.KeyTab)
				idle := look()
				tt.KeyPress(0, ui.KeySpace)
				for range 3 {
					tt.KeyRepeat(0, ui.KeySpace)
				}
				if calls != 0 || value.Peek() || look() == idle {
					t.Fatalf("Space held: calls=%d value=%v, pressed look %v", calls, value.Peek(), look() != idle)
				}
				disabled.Set(interrupt == "disabled")
				loading.Set(interrupt == "loading")
				tt.Frame()
				tt.KeyRelease(0, ui.KeySpace)
				want := 1
				if interrupt != "none" {
					want = 0
				}
				if calls != want || value.Peek() != (kind == "Toggle" && want == 1) {
					t.Fatalf("Space let go: calls=%d value=%v, want %d activations", calls, value.Peek(), want)
				}
				if interrupt != "none" {
					disabled.Set(false)
					loading.Set(false)
					tt.Frame()
					if err := tt.Focus("Action"); err != nil {
						t.Fatal(err)
					}
				}
				tt.KeyPress(0, ui.KeyEnter)
				if calls != want+1 {
					t.Fatalf("Enter down: %d activations, want %d", calls, want+1)
				}
				tt.KeyRelease(0, ui.KeyEnter)
				value.Set(true)
				for range 3 {
					tt.Frame()
				}
				if calls != want+1 {
					t.Fatal("letting go of Enter, or the app's write, activated again")
				}
				clean(t, tt)
			})
		}
	}
}

// state-binding "Change callbacks run for user edits only": a click, Space
// and Enter each turn the toggle over and report once, with the new value;
// the app's writes show and report nothing.
func TestToggleActivationAndControlledState(t *testing.T) {
	value := ui.NewSignal(false)
	calls := 0
	tt := tester(t, func() {
		nui.Toggle(nui.Fixed(nui.Light()), value, nui.ToggleButtonOptions{Label: "Bold", OnChange: func(on bool) {
			calls++
			if on != value.Peek() {
				t.Fatal("OnChange saw a stale value")
			}
		}})
	}, 240, 100)
	toggleChecked(t, tt, "Bold", false)
	for i, activate := range []func(){func() { click(t, tt, "Bold") }, func() { tt.Key(0, ui.KeySpace) }, func() { tt.Key(0, ui.KeyEnter) }} {
		activate()
		tt.Frame()
		if want := i%2 == 0; value.Peek() != want || calls != i+1 {
			t.Fatalf("activation %d: value=%v calls=%d", i, value.Peek(), calls)
		}
		toggleChecked(t, tt, "Bold", value.Peek())
	}
	value.Set(false)
	tt.Frame()
	value.Set(true)
	tt.Frame()
	toggleChecked(t, tt, "Bold", true)
	if calls != 3 {
		t.Fatal("the app's writes reported a change")
	}
	clean(t, tt)
}

func TestToggleDisabledAndLoading(t *testing.T) {
	for _, mode := range []string{"disabled", "loading", "parent"} {
		t.Run(mode, func(t *testing.T) {
			value := ui.NewSignal(false)
			calls := 0
			tt := tester(t, func() {
				th := nui.App(nui.DefaultApp())
				ui.Column().Disabled(mode == "parent").Children(func() {
					nui.Toggle(th, value, nui.ToggleButtonOptions{Label: "Bold", Disabled: mode == "disabled", Loading: mode == "loading", Animate: nui.Set(false), OnChange: func(bool) { calls++ }})
				})
			}, 240, 100)
			click(t, tt, "Bold")
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeySpace)
			tt.Key(0, ui.KeyEnter)
			if value.Peek() || calls != 0 {
				t.Fatalf("a blocked toggle changed: value=%v calls=%d", value.Peek(), calls)
			}
			clean(t, tt)
		})
	}
}

// A toggle looks as the Button of its state: its own colors while off,
// Primary and Soft unless set while on, over the theme's Toggle defaults,
// and its slots over the theme's.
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
		{name: "instance slots", theme: nui.ComponentTheme{Slots: nui.Slots{nui.Root: s.Background(s.RGB(100, 0, 0))}}, opts: nui.ToggleButtonOptions{Decoration: nui.Decoration{Slots: nui.Slots{nui.Root: s.Background(s.RGB(0, 100, 0))}}}, want: nui.ButtonOptions{Color: nui.Neutral, Variant: nui.Ghost, Decoration: nui.Decoration{Slots: nui.Slots{nui.Root: s.Background(s.RGB(0, 100, 0))}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			actual := tester(t, func() {
				opts := tc.opts
				opts.Label = "Bold"
				nui.Toggle(nui.Fixed(nui.Light().WithComponent(nui.ComponentToggle, tc.theme)), ui.NewSignal(tc.on), opts)
			}, 180, 80)
			want := tester(t, func() { nui.Button(nui.Fixed(nui.Light()), "Bold", tc.want) }, 180, 80)
			if !bytes.Equal(actual.Image().Pix, want.Image().Pix) {
				t.Fatal("the toggle differs from the Button of its state")
			}
		})
	}
}

// The parts of a toggle taller than its content stay centered in it.
func TestToggleTallSurfaceCentersParts(t *testing.T) {
	tt := tester(t, func() {
		nui.Toggle(nui.Fixed(nui.Light()), ui.NewSignal(false), nui.ToggleButtonOptions{Label: "Bold", AccessibleLabel: "Bold toggle", Slots: nui.Slots{nui.Root: s.Height(64)}})
	}, 200, 100)
	root := bounds(t, tt, "Bold toggle")
	label, ok := tt.Find("Bold")
	if !ok || root.H != 64 || label.Y != root.Y+(root.H-label.H)/2 {
		t.Fatalf("the label is not centered in a tall toggle: root=%+v label=%+v", root, label)
	}
	clean(t, tt)
}

// A toggle's pressed color fades in over Motion.Transition at Full and
// Reduced, and shows at once at Off or with Animate false; its loading icon
// turns unless at Off.
func TestToggleMotionAndLoading(t *testing.T) {
	for _, l := range motionLevels {
		for _, animate := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/%v", l.name, animate), func(t *testing.T) {
				on := ui.NewSignal(false)
				tt := l.tester(t, func(th nui.Theme) {
					nui.Toggle(th, on, nui.ToggleButtonOptions{Label: "Bold", Animate: nui.Set(animate)}).Style(s.Width(180))
				}, 240, 100)
				r := bounds(t, tt, "Bold")
				at := func() image.Point { return image.Pt(int(r.X+2), int(r.Y+r.H/2)) }
				pixel := func() s.Color { c := tt.Image().RGBAAt(at().X, at().Y); return s.RGB(c.R, c.G, c.B) }
				idle := pixel()
				on.Set(true)
				tt.Frame()
				first := pixel()
				tt.Advance(60 * time.Millisecond)
				c := tt.Image().RGBAAt(at().X, at().Y)
				tt.Advance(time.Second)
				last := pixel()
				if last == idle {
					t.Fatal("the pressed look did not show")
				}
				if animate && !l.off {
					if first == last || !between(c, idle, last) {
						t.Fatalf("the pressed color did not fade: %v → %v → %v", idle, c, last)
					}
				} else if first != last {
					t.Fatal("the pressed color faded with animation off")
				}
				clean(t, tt)
			})
		}
		t.Run(l.name+"/spinner", func(t *testing.T) {
			tt := l.tester(t, func(th nui.Theme) {
				nui.Toggle(th, ui.NewSignal(false), nui.ToggleButtonOptions{Label: "Bold", Loading: true})
			}, 240, 100)
			before := slices.Clone(tt.Image().Pix)
			tt.Advance(250 * time.Millisecond)
			if turned := !bytes.Equal(before, tt.Image().Pix); turned == l.off {
				t.Fatalf("the spinner turned %v at %s", turned, l.name)
			}
			clean(t, tt)
		})
	}
}

func TestTogglePanics(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value *ui.Signal[bool]
		opts  nui.ToggleButtonOptions
	}{
		{"nil", nil, nui.ToggleButtonOptions{Label: "Bold"}},
		{"missing accessible label", ui.NewSignal(false), nui.ToggleButtonOptions{Leading: lucide.Check()}},
		{"variant", ui.NewSignal(false), nui.ToggleButtonOptions{Label: "Bold", Variant: nui.None}},
		{"active variant", ui.NewSignal(false), nui.ToggleButtonOptions{Label: "Bold", ActiveVariant: nui.Variant(255)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if got := fmt.Sprint(recover()); !strings.HasPrefix(got, "nui:") {
					t.Fatalf("panic=%s", got)
				}
			}()
			tt := ui.NewTester(func() { nui.Toggle(nui.Fixed(nui.Light()), tc.value, tc.opts) }, 200, 100)
			tt.Close()
		})
	}
}

// Options given as a function restyle and rename the toggle in place: it
// keeps its focus.
func TestToggleFollowsItsOptions(t *testing.T) {
	label, color := ui.NewSignal("Bold"), ui.NewSignal(nui.Neutral)
	tt := tester(t, func() {
		nui.Toggle(nui.Fixed(nui.Light()), ui.NewSignal(false), func() nui.ToggleButtonOptions {
			return nui.ToggleButtonOptions{Label: label.Get(), Color: color.Get(), Variant: nui.Solid}
		})
	}, 240, 100)
	tt.Key(0, ui.KeyTab)
	if n := made(tt, func() { label.Set("Strong"); color.Set(nui.Error) }); n != 0 {
		t.Fatalf("a new label and color made %d nodes", n)
	}
	tt.Advance(time.Second) // past the color's fade
	r := bounds(t, tt, "Strong")
	if !tt.Focused("Strong") || !shows(tt.Image().RGBAAt(int(r.X+2), int(r.Y+r.H/2)), nui.Light().Error) {
		t.Fatal("the toggle did not follow its options in place")
	}
	clean(t, tt)
}

// state-binding: a ToggleGroup presses the item value holds, a press of the
// user's changes it and reports once, pressing the pressed item clears it
// unless PreventDeselect, and the app's writes report nothing.
func TestToggleGroupSingleSelection(t *testing.T) {
	for _, prevent := range []bool{false, true} {
		t.Run(fmt.Sprint(prevent), func(t *testing.T) {
			value := ui.NewSignal("left")
			calls, changes := 0, 0
			tt := tester(t, func() {
				nui.ToggleGroup(nui.Fixed(nui.Light()), value, toggleItems(), nui.ToggleGroupOptions{Label: "Alignment", PreventDeselect: prevent, OnChange: func() { calls++ }}).
					OnChange(func() { changes++ })
			}, 400, 100)
			if _, ok := tt.AccessByRole(ui.RoleGroup, "Alignment"); !ok {
				t.Fatal("no group named Alignment")
			}
			click(t, tt, "Center")
			if value.Peek() != "center" || calls != 1 || changes != 1 {
				t.Fatalf("selection %q calls=%d changes=%d", value.Peek(), calls, changes)
			}
			toggleChecked(t, tt, "Left", false)
			toggleChecked(t, tt, "Center", true)
			click(t, tt, "Center")
			if prevent {
				if value.Peek() != "center" || calls != 1 || changes != 1 {
					t.Fatal("PreventDeselect reported a change")
				}
				toggleChecked(t, tt, "Center", true)
			} else {
				if value.Peek() != "" || calls != 2 || changes != 2 {
					t.Fatal("pressing the pressed item did not clear the value")
				}
				toggleChecked(t, tt, "Center", false)
			}
			before := calls
			value.Set("right")
			tt.Frame()
			toggleChecked(t, tt, "Right", true)
			if calls != before {
				t.Fatal("the app's write reported a change")
			}
			clean(t, tt)
		})
	}
}

// ToggleGroupMultiple adds and removes items independently, in the order the
// user presses them, and follows the app's writes without reporting them.
func TestToggleGroupMultipleSelection(t *testing.T) {
	selected := ui.NewSignalFunc([]string{"left"}, slices.Equal)
	calls := 0
	tt := tester(t, func() {
		nui.ToggleGroupMultiple(nui.Fixed(nui.Light()), selected, toggleItems(), nui.ToggleGroupOptions{PreventDeselect: true, OnChange: func() { calls++ }})
	}, 400, 100)
	click(t, tt, "Right")
	click(t, tt, "Center")
	if !slices.Equal(selected.Peek(), []string{"left", "right", "center"}) || calls != 2 {
		t.Fatalf("the presses did not add in order: %v, %d calls", selected.Peek(), calls)
	}
	click(t, tt, "Left")
	if !slices.Equal(selected.Peek(), []string{"right", "center"}) || calls != 3 {
		t.Fatal("a press did not remove its item alone")
	}
	toggleChecked(t, tt, "Left", false)
	toggleChecked(t, tt, "Center", true)
	for _, values := range [][]string{{"right", "center", "left"}, {"right", "left"}, {"left"}, nil} {
		selected.Set(values)
		tt.Frame()
		for _, item := range toggleItems() {
			toggleChecked(t, tt, item.Label, slices.Contains(values, item.Value))
		}
	}
	if calls != 3 {
		t.Fatal("the app's writes reported a change")
	}
	clean(t, tt)
}

func TestToggleGroupMultiplePublishesFreshSelections(t *testing.T) {
	for _, tc := range []struct {
		name      string
		published []int
		want      []int
	}{
		{"nil", nil, []int{0}},
		{"empty", []int{}, []int{0}},
		{"remove last", []int{0}, []int{}},
		{"remove first", []int{0, 1, 2}, []int{1, 2}},
		{"add to repeated keys", []int{2, 1, 2}, []int{2, 1, 0}},
		{"remove repeated key", []int{2, 0, 2, 1, 0}, []int{2, 1}},
		{"remove beside repeated keys", []int{2, 0, 2}, []int{2}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			selected := ui.NewSignalFunc([]int{1}, slices.Equal)
			calls := 0
			tt := tester(t, func() {
				items := []nui.ToggleGroupItem[int]{{Value: 0, Label: "Zero"}, {Value: 1, Label: "One"}, {Value: 2, Label: "Two"}}
				nui.ToggleGroupMultiple(nui.Fixed(nui.Light()), selected, items, nui.ToggleGroupOptions{OnChange: func() { calls++ }})
			}, 400, 100)
			// Leave space for an append to catch writes beyond the published length.
			published := tc.published
			if published != nil {
				published = append(slices.Clone(published), -1)[:len(published)]
			}
			before := slices.Clone(published[:cap(published)])
			selected.Set(published)
			tt.Frame()
			toggleChecked(t, tt, "Zero", slices.Contains(tc.published, 0))
			if calls != 0 || !slices.Equal(selected.Peek(), tc.published) {
				t.Fatal("application write normalized the signal or notified")
			}
			click(t, tt, "Zero")
			first := selected.Peek()
			if calls != 1 || !slices.Equal(first, tc.want) || !slices.Equal(published[:cap(published)], before) {
				t.Fatalf("press gave %v from %v, %d calls", first, published, calls)
			}
			tt.Key(0, ui.KeySpace)
			if calls != 2 || !slices.Equal(first, tc.want) {
				t.Fatalf("second press changed the first slice to %v or misreported changes: %d calls", first, calls)
			}
			clean(t, tt)
		})
	}
}

// The items are one stop of Tab, the arrows of the orientation (swapped
// right to left) move among the enabled ones, round unless Loop is false,
// and Home and End go to the ends.
func TestToggleGroupNavigation(t *testing.T) {
	for _, orientation := range []nui.Orientation{nui.Horizontal, nui.Vertical} {
		for _, rtl := range []bool{false, true} {
			for _, loop := range []nui.Optional[bool]{{}, nui.Set(true), nui.Set(false)} {
				t.Run(fmt.Sprintf("orientation=%v/rtl=%v/loop=%v", orientation, rtl, loop), func(t *testing.T) {
					value := ui.NewSignal("left")
					calls := 0
					items := toggleItems()
					items[1].Disabled = true
					tt := tester(t, func() {
						th := nui.Fixed(nui.Light())
						ui.Column().Children(func() {
							nui.ToggleGroup(th, value, items, nui.ToggleGroupOptions{Orientation: orientation, Loop: loop, OnChange: func() { calls++ }})
							nui.Button(th, "After", nui.ButtonOptions{})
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
						t.Fatal("Tab did not enter at the first enabled item")
					}
					tt.Key(0, next)
					if !tt.Focused("Right") {
						t.Fatal("the arrow did not skip the disabled item")
					}
					tt.Key(0, next)
					wrapped := !loop.Set || loop.Value
					if tt.Focused("Left") != wrapped {
						t.Fatal("the last item ignored Loop")
					}
					tt.Key(0, ui.KeyHome)
					if !tt.Focused("Left") {
						t.Fatal("Home did not go to the first item")
					}
					tt.Key(0, back)
					if tt.Focused("Right") != wrapped {
						t.Fatal("the first item ignored Loop")
					}
					tt.Key(0, ui.KeyEnd)
					if !tt.Focused("Right") {
						t.Fatal("End did not go to the last item")
					}
					if value.Peek() != "left" || calls != 0 {
						t.Fatal("moving the focus changed the selection")
					}
					tt.Key(0, ui.KeySpace)
					if value.Peek() != "right" || calls != 1 {
						t.Fatal("Space did not press the focused item")
					}
					tt.Key(0, ui.KeyTab)
					if !tt.Focused("After") {
						t.Fatal("the group was more than one stop of Tab")
					}
					clean(t, tt)
				})
			}
		}
	}
}

// Without RovingFocus each item is a stop of Tab. Items keep their toggles,
// their focus and their state by Value as they move and are renamed.
func TestToggleGroupNormalTabOrderAndReorder(t *testing.T) {
	value := ui.NewSignal("left")
	items := ui.NewSignalFunc(toggleItems(), nil)
	calls := 0
	tt := tester(t, func() {
		nui.ToggleGroup(nui.Fixed(nui.Light()), value, items, nui.ToggleGroupOptions{RovingFocus: nui.Set(false), OnChange: func() { calls++ }})
	}, 400, 100)
	for _, label := range []string{"Left", "Center", "Right"} {
		tt.Key(0, ui.KeyTab)
		if !tt.Focused(label) {
			t.Fatalf("Tab skipped %s", label)
		}
	}
	tt.Key(0, ui.KeyEnter)
	reordered := toggleItems()
	slices.Reverse(reordered)
	reordered[0].Label = "Renamed right"
	if n := made(tt, func() { items.Set(reordered) }); n != 0 {
		t.Fatalf("moving and renaming items made %d nodes", n)
	}
	if value.Peek() != "right" || calls != 1 || !tt.Focused("Renamed right") {
		t.Fatal("moving or renaming an item lost its identity")
	}
	toggleChecked(t, tt, "Renamed right", true)
	if a, b := bounds(t, tt, "Renamed right"), bounds(t, tt, "Left"); a.X > b.X {
		t.Fatal("the items did not move")
	}
	clean(t, tt)
}

func TestToggleGroupDisabledAndLoading(t *testing.T) {
	for _, mode := range []string{"group", "parent", "items"} {
		t.Run(mode, func(t *testing.T) {
			value := ui.NewSignal("")
			calls := 0
			items := toggleItems()
			if mode == "items" {
				items[0].Disabled, items[1].Loading = true, true
			}
			tt := tester(t, func() {
				th := nui.App(nui.DefaultApp())
				ui.Column().Disabled(mode == "parent").Children(func() {
					nui.ToggleGroup(th, value, items, nui.ToggleGroupOptions{Disabled: mode == "group", OnChange: func() { calls++ }})
				})
			}, 400, 100)
			click(t, tt, "Left")
			click(t, tt, "Center")
			if calls != 0 || value.Peek() != "" {
				t.Fatal("a disabled or loading item took a press")
			}
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyEnter)
			if mode == "items" {
				if calls != 1 || value.Peek() != "right" || !tt.Focused("Right") {
					t.Fatal("the enabled item did not stay interactive")
				}
			} else if calls != 0 || value.Peek() != "" {
				t.Fatal("a disabled group took a press")
			}
			clean(t, tt)
		})
	}
}

// The theme's Item slot, then the group's, then the item's Root slot style
// each toggle's root, and the group's Leading slot its icon; a vertical
// block group stretches its items across the width given to the group.
func TestToggleGroupSlotsAndLayout(t *testing.T) {
	red := s.RGB(200, 0, 0)
	tt := tester(t, func() {
		th := nui.Fixed(nui.Light().WithComponent(nui.ComponentToggleGroup, nui.ComponentTheme{Slots: nui.Slots{nui.Item: s.PaddingX(30)}}))
		items := toggleItems()[:2]
		items[0].Leading = lucide.Check()
		items[0].Slots = nui.Slots{nui.Root: s.Height(40)}
		nui.ToggleGroup(th, ui.NewSignal(""), items, nui.ToggleGroupOptions{Orientation: nui.Vertical, Block: true, Slots: nui.Slots{
			nui.Item: s.Height(36), nui.Leading: s.TextColor(red),
		}}).Style(s.Width(260))
	}, 400, 200)
	a, b := bounds(t, tt, "Left"), bounds(t, tt, "Center")
	if a.H != 40 || b.H != 36 || a.W != 260 || b.W != 260 || b.Y != a.Y+a.H+4 {
		t.Fatalf("the slots or the layout: %+v %+v", a, b)
	}
	reds, im := 0, tt.Image()
	for y := int(a.Y); y < int(a.Y+a.H); y++ {
		for x := int(a.X); x < int(a.X+a.W); x++ {
			if near(im.RGBAAt(x, y), rgba(red), 40) {
				reds++
			}
		}
	}
	if reds == 0 {
		t.Fatal("the group's Leading slot did not reach the item's icon")
	}
	clean(t, tt)
}

// A horizontal block group shares its width among its items.
func TestToggleGroupHorizontalBlockFits(t *testing.T) {
	tt := tester(t, func() {
		nui.ToggleGroup(nui.Fixed(nui.Light()), ui.NewSignal("left"), toggleItems(), nui.ToggleGroupOptions{Block: true}).Style(s.Width(300))
	}, 340, 100)
	for _, label := range []string{"Left", "Center", "Right"} {
		r := bounds(t, tt, label)
		if r.X < 0 || r.X+r.W > 300 || r.W < 90 {
			t.Fatalf("block item %s does not share the width: %+v", label, r)
		}
	}
	clean(t, tt)
}

func TestToggleGroupPanics(t *testing.T) {
	for _, name := range []string{"nil single", "nil multiple", "duplicates", "nan", "nan multiple", "icon only", "orientation"} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if got := fmt.Sprint(recover()); !strings.HasPrefix(got, "nui:") {
					t.Fatalf("panic=%s", got)
				}
			}()
			tt := ui.NewTester(func() {
				th := nui.Fixed(nui.Light())
				value, items, opts := ui.NewSignal(""), toggleItems(), nui.ToggleGroupOptions{}
				switch name {
				case "nil single":
					nui.ToggleGroup(th, (*ui.Signal[string])(nil), items, opts)
					return
				case "nil multiple":
					nui.ToggleGroupMultiple(th, (*ui.Signal[[]string])(nil), items, opts)
					return
				case "duplicates":
					items[1].Value = items[0].Value
				case "nan":
					nui.ToggleGroup(th, ui.NewSignal(0.0), []nui.ToggleGroupItem[float64]{{Value: math.NaN(), Label: "NaN"}}, opts)
					return
				case "nan multiple":
					nui.ToggleGroupMultiple(th, ui.NewSignalFunc([]float64{math.NaN()}, slices.Equal), []nui.ToggleGroupItem[float64]{{Value: 1, Label: "One"}}, opts)
					return
				case "icon only":
					items[0].Label = ""
					items[0].Leading = lucide.Check()
				case "orientation":
					opts.Orientation = nui.Orientation(255)
				}
				nui.ToggleGroup(th, value, items, opts)
			}, 400, 100)
			tt.Close()
		})
	}
}

func TestToggleGroupLocalRTLStopsAtBoundary(t *testing.T) {
	tt := tester(t, func() {
		ui.Column().Direction(ui.RightToLeft).Children(func() {
			nui.ToggleGroup(nui.Fixed(nui.Light()), ui.NewSignal("left"), toggleItems(), nui.ToggleGroupOptions{Loop: nui.Set(false)})
		})
	}, 460, 200)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Left") {
		t.Fatal("wrapped at first item")
	}
	tt.Key(0, ui.KeyLeft)
	if !tt.Focused("Center") {
		t.Fatal("left arrow did not advance in local RTL")
	}
	clean(t, tt)
}
