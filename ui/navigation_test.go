//go:build nui_legacy

package nui_test

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func TestTimelineAndMarquee(t *testing.T) {
	current := nui.Set(1)
	reverse, horizontal := false, false
	chosen := ""
	markers, connectors := 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		markers, connectors = 0, 0
		nui.Timeline(c, th, []nui.TimelineItem{{ID: "a", Title: "Start"}, {ID: "b", Title: "Build"}, {ID: "c", Title: "Finish"}}, nui.TimelineOptions{Current: current, Reverse: reverse, Horizontal: horizontal, Size: nui.LG, OnSelect: func(id string) { chosen = id }, Style: func(slot nui.Slot, e ui.Element) {
			if slot == nui.Indicator {
				markers++
				e.Label(fmt.Sprintf("Marker %d", markers))
			}
			if slot == nui.SeparatorSlot {
				connectors++
				e.Label(fmt.Sprintf("Connector %d", connectors))
			}
		}}).Width(480)
	}, 600, 400)
	pixel := func(name string) [4]uint32 {
		r := bounds(t, tt, name)
		a, b, c, d := tt.Image().At(int(r.X+r.W/2), int(r.Y+r.H/2)).RGBA()
		return [4]uint32{a, b, c, d}
	}
	if markers != 3 || connectors != 2 || bounds(t, tt, "Marker 1").W != 36 {
		t.Fatal("timeline size or connectors")
	}
	if pixel("Marker 1") != pixel("Marker 2") || pixel("Marker 1") == pixel("Marker 3") {
		t.Fatal("timeline progress colors")
	}
	reverse = true
	tt.Frame()
	if pixel("Marker 2") != pixel("Marker 3") || pixel("Marker 1") == pixel("Marker 3") {
		t.Fatal("reverse timeline progress")
	}
	click(t, tt, "Build")
	if chosen != "b" || current.Value != 1 {
		t.Fatal("timeline selection callback changed controlled progress")
	}
	horizontal = true
	tt.Frame()
	if bounds(t, tt, "Marker 1").Y != bounds(t, tt, "Marker 2").Y || bounds(t, tt, "Connector 1").H != 2 {
		t.Fatal("horizontal timeline geometry")
	}
	var marquee nui.MarqueeState
	pause := false
	tt = ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Marquee(c, th, &marquee, nui.MarqueeOptions{Label: "News", PauseOnHover: pause}, func() { ui.Text(c, strings.Repeat("Update ", 50)).NoWrap() }).Width(300)
	}, 400, 100)
	tt.Move(20, 20)
	tt.Advance(time.Second)
	tt.Frame() // Offset is the phase as of the last build.
	if marquee.Offset == 0 {
		t.Fatal("marquee default unexpectedly pauses on hover")
	}
	pause = true
	tt.Frame()
	before := marquee.Offset
	tt.Advance(time.Second)
	if marquee.Offset != before {
		t.Fatal("pauseOnHover ignored")
	}
}

func TestTabsOnlyNavigateTheirOrientation(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		for _, manual := range []bool{false, true} {
			t.Run(fmt.Sprintf("vertical=%v/manual=%v", vertical, manual), func(t *testing.T) {
				value, calls := "a", 0
				tt := ui.NewTester(func(c *ui.Context) {
					th := nui.App(c, nui.AppConfig{})
					mode := nui.ActivationAutomatic
					if manual {
						mode = nui.ActivationManual
					}
					nui.Tabs(c, th, &value, []nui.TabItem{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}}, nui.TabsOptions{Vertical: vertical, ActivationMode: mode, OnChange: func(string) { calls++ }})
				}, 500, 300)
				click(t, tt, "First")
				wrong, right := ui.KeyDown, ui.KeyRight
				if vertical {
					wrong, right = right, wrong
				}
				tt.Key(0, wrong)
				if value != "a" || calls != 0 || !tt.Focused("First") {
					t.Fatal("the inactive arrow axis changed tabs")
				}
				tt.Key(0, right)
				if manual {
					if value != "a" || calls != 0 || !tt.Focused("Second") {
						t.Fatal("manual navigation activated content")
					}
					tt.Key(0, ui.KeySpace)
				}
				if value != "b" || calls != 1 {
					t.Fatalf("navigation value/callback=%q/%d", value, calls)
				}
			})
		}
	}
}

func TestTabsPlainTriggerMetrics(t *testing.T) {
	for i, size := range []nui.Size{nui.XS, nui.SM, nui.MD, nui.LG, nui.XL} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			value := "a"
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.App(c, nui.AppConfig{})
				nui.Tabs(c, th, &value, []nui.TabItem{{ID: "a", Label: "First"}}, nui.TabsOptions{Size: size, Underline: true, Style: func(slot nui.Slot, e ui.Element) {
					if slot == nui.Label {
						e.Label("Tab text")
					}
				}})
			}, 500, 300)
			row, text := bounds(t, tt, "First"), bounds(t, tt, "Tab text")
			if row.H != []float32{24, 28, 32, 36, 40}[i] || text.X-row.X != []float32{8, 10, 12, 12, 12}[i] {
				t.Fatalf("size %v row=%v text=%v", size, row, text)
			}
		})
	}
}

func TestTabsLongLabelsStayInsideTheList(t *testing.T) {
	value := "a"
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Tabs(c, th, &value, []nui.TabItem{{ID: "a", Label: "Very long first project settings"}, {ID: "b", Label: "Very long second account settings"}}, nui.TabsOptions{Label: "List"}).Width(260)
	}, 300, 200)
	list := bounds(t, tt, "List")
	for _, name := range []string{"Very long first project settings", "Very long second account settings"} {
		r := bounds(t, tt, name)
		if r.X < list.X || r.X+r.W > list.X+list.W {
			t.Fatalf("tab %q exceeds list: tab=%v list=%v", name, r, list)
		}
	}
}

func TestTabsAvatarBadgeItemStylesAndContentSwitch(t *testing.T) {
	value, draft := "a", "Draft"
	content, icon := true, false
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		th.Motion.Reduce = true
		var leading *ui.SVG
		if icon {
			leading = lucide.Info()
		}
		nui.Tabs(c, th, &value, []nui.TabItem{{ID: "a", Label: "First", Icon: leading, Avatar: &nui.AvatarOptions{Alt: "Tab avatar", Text: "TA"}, Badge: "0", BadgeOptions: &nui.BadgeOptions{Color: nui.Success, Variant: nui.Soft}, UI: nui.Styles{nui.Trigger: {Background: nui.Set(ui.RGB(255, 0, 255))}}, Content: func(c *ui.Context, th nui.Theme) { nui.Input(c, th, &draft, nui.InputOptions{Label: "Tab draft"}) }}, {ID: "b", Label: "Second", Content: func(c *ui.Context, th nui.Theme) { ui.Text(c, "Second panel") }}}, nui.TabsOptions{Content: nui.Set(content), KeepMounted: true, OnChange: func(string) { changes++ }, Style: func(slot nui.Slot, e ui.Element) {
			if slot == nui.Trailing {
				e.Label("Tab badge")
			}
		}}).Width(460)
		nui.Badge(c, th, "0", nui.BadgeOptions{Size: nui.SM, Color: nui.Success, Variant: nui.Soft}).Label("Standalone badge")
	}, 500, 320)
	if bounds(t, tt, "Tab avatar").W != 20 || !tt.HasText("0") || bounds(t, tt, "Tab badge").H != bounds(t, tt, "Standalone badge").H {
		t.Fatalf("avatar=%v badge=%v texts=%v", bounds(t, tt, "Tab avatar"), bounds(t, tt, "Tab badge"), tt.Texts())
	}
	r := bounds(t, tt, "First")
	if p := tt.Image().RGBAAt(int(r.X+8), int(r.Y+r.H-4)); p.R != 255 || p.G != 0 || p.B != 255 {
		t.Fatalf("item trigger background=%v", p)
	}
	click(t, tt, "Tab draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Edited")
	icon = true
	tt.Frame()
	if tt.HasText("Tab avatar") || !tt.Focused("Tab draft") {
		t.Fatal("icon priority update lost content focus")
	}
	content = false
	tt.Frame()
	if tt.HasText("Tab draft") || !tt.Focused("First") || value != "a" || draft != "Edited" || changes != 0 {
		t.Fatal("content switch did not unmount panels and repair focus without changing value")
	}
	content = true
	tt.Frame()
	if !tt.HasText("Tab draft") || draft != "Edited" {
		t.Fatal("content recreation lost application data")
	}
}

func TestTabsPanelFocusControlledSelectionAndRemoval(t *testing.T) {
	value, draft := "a", "Draft"
	remove, disabled, vertical := false, false, false
	changes, notices := 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		items := []nui.TabItem{{ID: "a", Label: "First", Disabled: disabled, Content: func(c *ui.Context, th nui.Theme) { nui.Input(c, th, &draft, nui.InputOptions{Label: "Draft"}) }}, {ID: "b", Label: "Second", Content: func(c *ui.Context, th nui.Theme) { ui.Text(c, "Static panel") }}}
		if remove {
			items = items[1:]
		}
		nui.Tabs(c, th, &value, items, nui.TabsOptions{Vertical: vertical, KeepMounted: true, OnChange: func(string) { changes++ }}).OnChange(func() { notices++ })
	}, 500, 300)
	click(t, tt, "First")
	tt.Key(0, ui.KeyTab)
	// The panel is named after its tab, so find it by role, not by name alone.
	if panel, ok := tt.AccessByRole(ui.RoleTabPanel, "First"); !ok || !panel.Focused {
		t.Fatalf("Tab did not reach the content panel: %+v", panel)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Draft") {
		t.Fatal("panel input was not the next focus stop")
	}
	value = "b"
	tt.Frame()
	if !tt.Focused("Second") || changes != 0 || notices != 0 {
		t.Fatal("external switch did not restore trigger focus silently")
	}
	click(t, tt, "First")
	if changes != 1 || notices != 1 {
		t.Fatalf("click notifications=%d/%d", changes, notices)
	}
	disabled = true
	tt.Frame()
	if value != "b" || !tt.Focused("Second") || changes != 1 {
		t.Fatal("disabled selection was not normalized with focus repair")
	}
	disabled = false
	tt.Frame()
	click(t, tt, "First")
	remove = true
	tt.Frame()
	if value != "b" || !tt.Focused("Second") {
		t.Fatal("removed trigger did not restore focus")
	}
	vertical = true
	tt.Frame()
	if !tt.Focused("Second") {
		t.Fatal("orientation changed trigger identity")
	}
}

func TestTabsNeutralIndicatorAndPartOverride(t *testing.T) {
	for _, underline := range []bool{false, true} {
		t.Run(fmt.Sprint(underline), func(t *testing.T) {
			value := "a"
			override := false
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.App(c, nui.AppConfig{})
				th.InvertedBackground = ui.RGB(255, 0, 255)
				styles := nui.Styles{}
				if override {
					styles[nui.Indicator] = nui.PartStyle{Background: nui.Set(ui.RGB(0, 190, 255))}
				}
				nui.Tabs(c, th, &value, []nui.TabItem{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}}, nui.TabsOptions{Color: nui.Neutral, Underline: underline, UI: styles, Style: func(slot nui.Slot, e ui.Element) {
					if slot == nui.Indicator {
						e.Label("Indicator")
					}
				}}).Width(300)
			}, 340, 200)
			r := bounds(t, tt, "Indicator")
			x, y := int(r.X+r.W/2), int(r.Y+r.H/2)
			if !underline {
				y = int(r.Y + r.H - 4)
			}
			if p := tt.Image().RGBAAt(x, y); p.R != 255 || p.G != 0 || p.B != 255 {
				t.Fatalf("neutral indicator=%v bounds=%v", p, r)
			}
			if !underline && countColor(tt.Image(), bounds(t, tt, "First"), rgba(nui.Light().Inverted)) == 0 {
				t.Fatal("pill indicator covers the active tab text")
			}
			override = true
			tt.Frame()
			if p := tt.Image().RGBAAt(x, y); p.R != 0 || p.G != 190 || p.B != 255 {
				t.Fatalf("indicator override=%v", p)
			}
		})
	}
}

func TestTabsBackgroundUpdatesDoNotActivateFocusedID(t *testing.T) {
	value := "a"
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Tabs(c, th, &value, []nui.TabItem{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}}, nui.TabsOptions{OnChange: func(string) { changes++ }})
	}, 400, 240)
	click(t, tt, "First")
	tt.SetFocused(false)
	value = "b"
	tt.Frame()
	tt.SetFocused(true)
	if value != "b" || changes != 0 {
		t.Fatal("window reactivation overwrote controlled selection")
	}
}

func TestTabsVerticalCenterRTLAndRetainedDraftSelection(t *testing.T) {
	value, draft := "a", "Selected text"
	vertical := true
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.DarkMode})
		nui.Tabs(c.Key("tabs"), th, &value, []nui.TabItem{{ID: "a", Label: "First", Content: func(c *ui.Context, th nui.Theme) {
			nui.Input(c.Key("draft"), th, &draft, nui.InputOptions{Label: "Draft"})
			ui.Box(c).Height(80)
		}}, {ID: "b", Label: "Second"}}, nui.TabsOptions{Label: "List", Vertical: vertical, Underline: true, KeepMounted: true, UI: nui.Styles{nui.Indicator: {Background: nui.Set(ui.RGB(255, 0, 255))}}, Style: func(slot nui.Slot, e ui.Element) {
			if slot == nui.Indicator {
				e.Label("Indicator")
			}
		}}).Width(440)
	}, 500, 360)
	first, ok := tt.AccessByRole(ui.RoleTabPanel, "First")
	if !ok {
		t.Fatal("missing the First tab panel")
	}
	list, panel := bounds(t, tt, "List"), first.Bounds
	if list.Y+list.H/2 != panel.Y+panel.H/2 {
		t.Fatalf("vertical regions not centered: list=%v panel=%v", list, panel)
	}
	click(t, tt, "Draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.SetDirection(ui.RightToLeft)
	tt.SetPreferences(ui.Preferences{TextScale: 1.5})
	line := bounds(t, tt, "Indicator")
	list = bounds(t, tt, "List")
	if line.X+line.W != list.X+list.W {
		t.Fatalf("RTL underline did not use start edge: line=%v list=%v", line, list)
	}
	vertical = false
	tt.Frame()
	tt.Type("Replacement")
	if draft != "Replacement" || !tt.Focused("Draft") {
		t.Fatalf("layout/scaling lost editor selection: %q", draft)
	}
}

// Reference geometry: nuxt/ui src/theme/stepper.ts, default md.
func TestStepperReferenceLayout(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		for _, rtl := range []bool{false, true} {
			for _, width := range []int{900, 330} {
				name := fmt.Sprintf("vertical-%v-rtl-%v-width-%d", vertical, rtl, width)
				t.Run(name, func(t *testing.T) {
					value := "address"
					items := []nui.StepItem{
						{ID: "address", Title: "Address", Description: "Add your address here", Icon: lucide.House()},
						{ID: "shipping", Title: "Shipping", Description: "Set your preferred shipping method", Icon: lucide.Truck()},
						{ID: "checkout", Title: "Checkout", Description: "Confirm your order"},
					}
					tt := ui.NewTester(func(c *ui.Context) {
						theme := nui.Light()
						nui.Window(c, theme)
						root := ui.Column(c).Padding(24)
						if rtl {
							root.Direction(ui.RightToLeft)
						}
						root.Children(func() {
							counts := map[nui.Slot]int{}
							nui.Stepper(c, theme, &value, items, nui.StepperOptions{Vertical: vertical, Style: func(slot nui.Slot, e ui.Element) {
								if slot != nui.Trigger {
									e.Label(fmt.Sprintf("%s-%d", slot, counts[slot]))
								}
								counts[slot]++
							}})
						})
					}, width, 420)
					for _, scale := range []float32{1, 1.5} {
						tt.SetScale(scale)
						for i, item := range items {
							circle := bounds(t, tt, item.Title)
							body := bounds(t, tt, fmt.Sprintf("body-%d", i))
							cell := bounds(t, tt, fmt.Sprintf("item-%d", i))
							if circle.W != 40 || circle.H != 40 {
								t.Fatalf("md indicator should be 40 DIP: %v", circle)
							}
							near := func(got, want float32) {
								t.Helper()
								if math.Abs(float64(got-want)) > .1 {
									t.Fatalf("geometry: got %g, want %g (circle=%v, body=%v)", got, want, circle, body)
								}
							}
							if vertical {
								if rtl {
									near(circle.X+circle.W, float32(width-24))
								} else {
									near(circle.X, 24)
								}
								near(body.Y, circle.Y+10)
								if rtl {
									near(body.X+body.W+10, circle.X)
								} else {
									near(body.X, circle.X+circle.W+10)
								}
							} else {
								near(circle.Y, 24)
								near(circle.X+20, cell.X+cell.W/2)
								near(cell.W, float32(width-48)/3)
								near(body.Y, circle.Y+50)
							}
							if i == len(items)-1 {
								if _, ok := tt.Find("separator-2"); ok {
									t.Fatal("last step must not have a connector")
								}
								continue
							}
							line := bounds(t, tt, fmt.Sprintf("separator-%d", i))
							next := bounds(t, tt, items[i+1].Title)
							if vertical {
								near(line.X+1, circle.X+20)
								near(line.Y, circle.Y+46)
								near(line.Y+line.H, next.Y-6)
							} else {
								near(line.Y, circle.Y+18)
								near(line.H, 2)
								left, right := circle, next
								if rtl {
									left, right = next, circle
								}
								near(line.X, left.X+48)
								near(line.X+line.W, right.X-8)
							}
						}
					}
					if dir := os.Getenv("NUI_ARTIFACTS"); dir != "" {
						if err := os.MkdirAll(dir, 0755); err != nil {
							t.Fatal(err)
						}
						f, err := os.Create(filepath.Join(dir, "stepper-"+name+".png"))
						if err != nil {
							t.Fatal(err)
						}
						defer func() {
							if err := f.Close(); err != nil {
								t.Errorf("close screenshot %s: %v", f.Name(), err)
							}
						}()
						if err := png.Encode(f, tt.Image()); err != nil {
							t.Fatal(err)
						}
					}
				})
			}
		}
	}
}

func TestStepperSizesAndCompletedIndicators(t *testing.T) {
	for i, size := range []nui.Size{nui.XS, nui.SM, nui.MD, nui.LG, nui.XL} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			value := "last"
			icons := 0
			tt := ui.NewTester(func(c *ui.Context) {
				icons = 0
				theme := nui.Light().WithComponent(nui.ComponentStepper, nui.ComponentTheme{Size: size})
				nui.Window(c, theme)
				nui.Stepper(c, theme, &value, []nui.StepItem{{ID: "number", Title: "Number"}, {ID: "icon", Title: "Icon", Icon: lucide.House()}, {ID: "last", Title: "Last"}}, nui.StepperOptions{Style: func(slot nui.Slot, e ui.Element) {
					if slot == nui.Leading {
						icons++
					}
				}})
			}, 600, 200)
			if circle := bounds(t, tt, "Number"); circle.W != float32(24+i*8) || circle.W != circle.H {
				t.Fatalf("theme size %v: %v", size, circle)
			}
			if !tt.HasText("1") || icons != 1 {
				t.Fatal("completed steps should retain their number or icon")
			}
		})
	}
}

func TestStepperKeyboardAndRemount(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		t.Run(fmt.Sprint(vertical), func(t *testing.T) {
			value, changes, shown := "one", 0, true
			tt := ui.NewTester(func(c *ui.Context) {
				theme := nui.App(c, nui.AppConfig{})
				if shown {
					nui.Stepper(c.Key("steps"), theme, &value, []nui.StepItem{{ID: "one", Title: "One"}, {ID: "two", Title: "Two"}, {ID: "three", Title: "Three", Disabled: true}}, nui.StepperOptions{Vertical: vertical, OnChange: func(string) { changes++ }})
				}
			}, 600, 300)
			tt.Key(0, ui.KeyTab)
			key := ui.KeyRight
			if vertical {
				key = ui.KeyDown
			}
			tt.Key(0, key)
			if !tt.Focused("Two") || value != "one" {
				t.Fatal("arrow should move focus without selecting")
			}
			tt.Key(0, ui.KeyEnter)
			if value != "two" || changes != 1 {
				t.Fatal("Enter should select the focused step once")
			}
			click(t, tt, "Three")
			if value != "two" {
				t.Fatal("disabled step changed the selection")
			}
			shown = false
			tt.Frame()
			tt.Frame()
			shown = true
			tt.Frame()
			click(t, tt, "One")
			if value != "one" || changes != 2 {
				t.Fatal("selection did not survive remount")
			}
		})
	}
}

func TestStepperConnectorColors(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprint(dark), func(t *testing.T) {
			value := "one"
			theme := nui.Light()
			if dark {
				theme = nui.Dark()
			}
			tt := ui.NewTester(func(c *ui.Context) {
				nui.Window(c, theme)
				ui.Column(c).Padding(24).Children(func() {
					nui.Stepper(c, theme, &value, []nui.StepItem{{ID: "one", Title: "One"}, {ID: "two", Title: "Two"}}, nui.StepperOptions{Color: nui.Secondary, Style: func(slot nui.Slot, e ui.Element) {
						if slot == nui.SeparatorSlot {
							e.Label("connector")
						}
					}})
				})
			}, 600, 150)
			checkColor := func(want ui.Color) {
				t.Helper()
				r := bounds(t, tt, "connector")
				got := tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y))
				if got.R != want.R || got.G != want.G || got.B != want.B {
					t.Fatalf("connector color=%v, want %v", got, want)
				}
			}
			checkColor(theme.Accented)
			click(t, tt, "Two")
			checkColor(theme.Secondary)
			click(t, tt, "One")
			checkColor(theme.Accented)
		})
	}
}

func TestTabsAccordionAndRemount(t *testing.T) {
	tab := "profile"
	value := "Draft"
	var expanded []string
	collapse := false
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		theme := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(12).Gap(12).Children(func() {
			nui.Tabs(c, theme, &tab, []nui.TabItem{{ID: "profile", Label: "Profile", Content: func(c *ui.Context, t nui.Theme) { nui.Input(c, t, &value, nui.InputOptions{Label: "Draft"}) }}, {ID: "blocked", Label: "Blocked", Disabled: true}, {ID: "activity", Label: "Activity", Content: func(c *ui.Context, t nui.Theme) { ui.Text(c, "Recent activity") }}}, nui.TabsOptions{Label: "Sections", KeepMounted: true, OnChange: func(string) { changes++ }})
			nui.Accordion(c, theme, &expanded, []nui.AccordionItem{{ID: "general", Label: "General", Content: func(c *ui.Context, t nui.Theme) { ui.Text(c, "General details") }}, {ID: "blocked", Label: "Unavailable", Disabled: true}, {ID: "privacy", Label: "Privacy", Content: func(c *ui.Context, t nui.Theme) { ui.Text(c, "Privacy details") }}}, nui.AccordionOptions{})
			nui.Collapsible(c, theme, &collapse, nui.CollapsibleOptions{Label: "Advanced"}, func(t nui.Theme) { nui.Input(c, t, &value, nui.InputOptions{Label: "Advanced draft"}) })
		})
	}, 600, 500)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if tab != "activity" || changes != 1 {
		t.Fatalf("tabs skipped disabled: %s/%d", tab, changes)
	}
	click(t, tt, "Profile")
	click(t, tt, "Draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Edited")
	click(t, tt, "Activity")
	click(t, tt, "Profile")
	if value != "Edited" {
		t.Fatal("hidden content value")
	}
	click(t, tt, "Draft")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if value != "Draft" {
		t.Fatal("KeepMounted lost editor undo history")
	}
	click(t, tt, "General")
	tt.Advance(250 * time.Millisecond)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Advance(250 * time.Millisecond)
	if len(expanded) != 1 || expanded[0] != "privacy" || tt.HasText("General details") {
		t.Fatalf("accordion single open %v", expanded)
	}
	click(t, tt, "Advanced")
	tt.Advance(250 * time.Millisecond)
	click(t, tt, "Advanced")
	tt.Advance(250 * time.Millisecond)
	if tt.HasText("Advanced draft") || tt.FramePending() {
		t.Fatal("collapsible did not unmount/settle")
	}
}

func TestTabsReorderRemoveAndDisabled(t *testing.T) {
	value := "b"
	items := []nui.TabItem{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}, {ID: "c", Label: "Third"}}
	tt := ui.NewTester(func(c *ui.Context) {
		theme := nui.App(c, nui.AppConfig{})
		nui.Tabs(c, theme, &value, items, nui.TabsOptions{})
	}, 500, 300)
	click(t, tt, "Second")
	items[0], items[1] = items[1], items[0]
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	if value != "a" {
		t.Fatalf("reordered focused identity: %s", value)
	}
	items = items[:1]
	tt.Frame()
	if value != "b" {
		t.Fatal("removed selected ID did not normalize")
	}
	items[0].Disabled = true
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	if value != "b" {
		t.Fatal("all-disabled list changed value")
	}
}

func TestDisclosureMountedStateMotionAndDisabledContent(t *testing.T) {
	for _, accordion := range []bool{false, true} {
		t.Run(fmt.Sprint(accordion), func(t *testing.T) {
			open, keep, reduce, disabled := true, false, true, true
			ids := []string{"one"}
			draft := "Draft"
			actions, changes := 0, 0
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.App(c, nui.AppConfig{})
				th.Motion.Reduce = reduce
				body := func(c *ui.Context, th nui.Theme) {
					nui.Input(c.Key("draft"), th, &draft, nui.InputOptions{Label: "Disclosure draft"})
					nui.Button(c.Key("action"), th, "Body action", nui.ButtonOptions{}).OnClick(func() { actions++ })
				}
				if accordion {
					nui.Accordion(c, th, &ids, []nui.AccordionItem{{ID: "one", Label: "Header", Content: body}}, nui.AccordionOptions{Disabled: disabled, KeepMounted: keep, OnChange: func() { changes++ }})
				} else {
					nui.Collapsible(c, th, &open, nui.CollapsibleOptions{Label: "Header", Disabled: disabled, KeepMounted: keep, OnChange: func(bool) { changes++ }}, func(th nui.Theme) { body(c, th) })
				}
			}, 500, 350)
			click(t, tt, "Body action")
			if actions != 1 {
				t.Fatal("disabled trigger also disabled open content")
			}
			click(t, tt, "Disclosure draft")
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Type("Edited")
			keep = true
			tt.Frame()
			tt.Key(ui.Ctrl, ui.KeyZ)
			if draft != "Draft" || !tt.Focused("Disclosure draft") {
				t.Fatal("mounting-policy update discarded editor state")
			}
			disabled = false
			open = false
			ids = nil
			tt.Frame()
			if tt.HasText("Disclosure draft") || !tt.Focused("Header") || changes != 0 {
				t.Fatal("reduced-motion external close did not hide and restore focus silently")
			}
			open = true
			ids = []string{"one"}
			tt.Frame()
			reduce = false
			keep = false
			tt.Frame()
			open = false
			ids = nil
			tt.Frame()
			if !tt.HasText("Body action") {
				t.Fatal("exit content was not retained for animation")
			}
			click(t, tt, "Body action")
			if actions != 1 {
				t.Fatal("closing content remained interactive")
			}
		})
	}
}

func TestPaginationStepperAndRecovery(t *testing.T) {
	page := 1
	step := "one"
	banner := true
	retried, navigated := 0, 0
	allow := false
	tt := ui.NewTester(func(c *ui.Context) {
		theme := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(12).Gap(12).Children(func() {
			nui.Pagination(c, theme, &page, nui.PaginationOptions{Total: 1000, PageSize: 10})
			nui.Stepper(c, theme, &step, []nui.StepItem{{ID: "one", Title: "Details"}, {ID: "two", Title: "Review"}, {ID: "three", Title: "Finish"}}, nui.StepperOptions{CanSelect: func(string) bool { return allow }})
			nui.Breadcrumb(c, theme, []nui.BreadcrumbItem{{ID: "home", Label: "Home", OnSelect: func() { navigated++ }}, {ID: "settings", Label: "Settings"}}, nui.BreadcrumbOptions{})
			nui.Banner(c, theme, &banner, nui.BannerOptions{Title: "Pending changes"})
			nui.ErrorView(c, theme, nui.ErrorOptions{Title: "Could not load", Description: "Try loading the local draft again.", OnRetry: func() { retried++ }})
		})
	}, 800, 620)
	click(t, tt, "Last page")
	if page != 100 {
		t.Fatal("last page")
	}
	click(t, tt, "Next page")
	if page != 100 {
		t.Fatal("disabled next")
	}
	click(t, tt, "First page")
	if page != 1 {
		t.Fatal("first page")
	}
	click(t, tt, "Review")
	if step != "one" {
		t.Fatal("step policy")
	}
	allow = true
	tt.Frame()
	click(t, tt, "Finish")
	if step != "one" {
		t.Fatal("linear future step")
	}
	click(t, tt, "Review")
	if step != "two" {
		t.Fatal("step advance")
	}
	click(t, tt, "Home")
	click(t, tt, "Dismiss banner")
	click(t, tt, "Try again")
	if banner || retried != 1 || navigated != 1 {
		t.Fatal("navigation/recovery")
	}
}

// Default values aligned with Nuxt UI v4.12 (fix plan section 1, D1–D15).

func TestStepperIsLinearByDefault(t *testing.T) {
	for _, tc := range []struct {
		linear nui.Optional[bool]
		jumps  bool
	}{{nui.Optional[bool]{}, false}, {nui.Set(true), false}, {nui.Set(false), true}} {
		step := "one"
		tt := ui.NewTester(func(c *ui.Context) {
			th := nui.App(c, nui.AppConfig{})
			nui.Stepper(c, th, &step, []nui.StepItem{{ID: "one", Title: "One"}, {ID: "two", Title: "Two"}, {ID: "three", Title: "Three"}}, nui.StepperOptions{Linear: tc.linear})
		}, 600, 200)
		click(t, tt, "Three")
		if (step == "three") != tc.jumps {
			t.Fatalf("Linear=%+v: clicking the third step selected %q", tc.linear, step)
		}
		click(t, tt, "Two")
		if step != "two" {
			t.Fatalf("Linear=%+v: the next step is always reachable, got %q", tc.linear, step)
		}
	}
}

func TestErrorViewDefaults(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		nui.ErrorView(c, th, nui.ErrorOptions{Status: "404", Title: "Not found", OnRetry: func() {}, Style: func(slot nui.Slot, e ui.Element) {
			if slot == nui.Root {
				e.Label("Error region")
			}
		}})
	}, 600, 500)
	// Below the 640 DIP breakpoint Nuxt uses a 36/40 title. Native fonts
	// retain their own ascent and descent when they exceed the CSS line box.
	if title := bounds(t, tt, "Not found"); title.H < 40 || title.H > 50 {
		t.Fatalf("title line %v, want a 36 DIP title at narrow width", title.H)
	}
	retry := bounds(t, tt, "Try again")
	if retry.H != 36 || tt.Image().RGBAAt(int(retry.X)+3, int(retry.Y+retry.H/2)) != rgba(nui.Light().Primary) {
		t.Fatalf("retry button %v is not a LG primary solid button", retry)
	}
	errorColor := func(c color.RGBA) bool { return near(c, rgba(nui.Light().Error), 12) }
	if countWhere(tt.Image(), ui.Rect{W: 600, H: 500}, errorColor) != 0 {
		t.Fatal("an error icon is drawn although none was given")
	}
}

// chevronPointsRight reports whether the chevron drawn on a white background
// in r points right: its open side, at the left, spreads wider than its tip.
func chevronPointsRight(t *testing.T, im *image.RGBA, r ui.Rect) bool {
	t.Helper()
	ink := func(x, y int) bool { c := im.RGBAAt(x, y); return c.R < 235 || c.G < 235 || c.B < 235 }
	x0, x1, y0, y1 := int(r.X), int(r.X+r.W), int(r.Y), int(r.Y+r.H)
	minX, maxX := math.MaxInt, -1
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if ink(x, y) {
				minX, maxX = min(minX, x), max(maxX, x)
			}
		}
	}
	if maxX < 0 {
		t.Fatal("no chevron drawn in", r)
	}
	spread := func(x int) int {
		lo, hi := math.MaxInt, -1
		for y := y0; y < y1; y++ {
			if ink(x, y) {
				lo, hi = min(lo, y), max(hi, y)
			}
		}
		return hi - lo
	}
	return spread(minX) > spread(maxX)
}

func TestBreadcrumbAndFooterColumnsShowItemIcons(t *testing.T) {
	icons := false
	cancel := true
	selected, navigated := 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		var icon *ui.SVG
		if icons {
			icon = lucide.House()
		}
		ui.Column(c).Padding(16).Gap(16).AlignItems(ui.Start).Children(func() {
			nui.Breadcrumb(c, th, []nui.BreadcrumbItem{{ID: "home", Label: "Home", OnSelect: func() {}}, {ID: "here", Label: "Here", Icon: icon}}, nui.BreadcrumbOptions{})
			nui.FooterColumns(c, th, []nui.FooterColumn{{ID: "docs", Title: "Docs", Items: []nui.NavigationItem{{ID: "start", Label: "Start", Icon: icon, OnSelect: func(e *nui.NavigationEvent) {
				selected++
				if cancel {
					e.PreventDefault()
				}
			}}}}}, nui.FooterColumnsOptions{OnNavigate: func(string) { navigated++ }})
		})
	}, 500, 200)
	// Footer items fill their column, so compare the item's pixels instead of its width.
	region := func(r ui.Rect) []color.RGBA {
		var out []color.RGBA
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				out = append(out, tt.Image().RGBAAt(x, y))
			}
		}
		return out
	}
	here, start := bounds(t, tt, "Here").X, region(bounds(t, tt, "Start"))
	icons = true
	tt.Frame()
	if got := bounds(t, tt, "Here").X; got <= here {
		t.Fatalf("current breadcrumb icon missing: label at %v, was %v", got, here)
	}
	if slices.Equal(region(bounds(t, tt, "Start")), start) {
		t.Fatal("footer item icon missing")
	}
	click(t, tt, "Start")
	if selected != 1 || navigated != 0 {
		t.Fatalf("footer link cancellation: selects=%d navigations=%d", selected, navigated)
	}
	cancel = false
	tt.Key(0, ui.KeyEnter)
	if selected != 2 || navigated != 1 {
		t.Fatalf("footer link activation: selects=%d navigations=%d", selected, navigated)
	}
}

func TestDirectionalIconsMirrorRightToLeft(t *testing.T) {
	collapsed := false
	var value nui.DateSelection
	var cal nui.CalendarState
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		ui.Row(c).Children(func() {
			nui.Sidebar(c, th, &collapsed, nui.SidebarOptions{Title: "Files"}, nil)
			ui.Column(c).Padding(12).Gap(12).Children(func() {
				nui.Breadcrumb(c, th, []nui.BreadcrumbItem{{ID: "a", Label: "Root", OnSelect: func() {}}, {ID: "b", Label: "Leaf"}}, nui.BreadcrumbOptions{})
				nui.Calendar(c, th, &value, &cal, nui.CalendarOptions{Label: "Due"})
			})
		})
	}, 700, 500)
	separator := func() ui.Rect {
		root, leaf := bounds(t, tt, "Root"), bounds(t, tt, "Leaf")
		start, end := root.X+root.W, leaf.X
		if leaf.X < root.X {
			start, end = leaf.X+leaf.W, root.X
		}
		return ui.Rect{X: start, Y: leaf.Y - 2, W: end - start, H: leaf.H + 4}
	}
	pixels := func(r ui.Rect) []color.RGBA {
		var out []color.RGBA
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				out = append(out, tt.Image().RGBAAt(x, y))
			}
		}
		return out
	}
	sidebar := map[ui.Direction][]color.RGBA{}
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		tt.SetDirection(dir)
		tt.Frame()
		im := tt.Image()
		forward := dir == ui.LeftToRight
		if chevronPointsRight(t, im, separator()) != forward {
			t.Errorf("%v: breadcrumb separator should point toward the line's end", dir)
		}
		if chevronPointsRight(t, im, bounds(t, tt, "Previous month")) == forward || chevronPointsRight(t, im, bounds(t, tt, "Next month")) != forward {
			t.Errorf("%v: calendar paging chevrons should point toward the earlier and later months", dir)
		}
		sidebar[dir] = pixels(bounds(t, tt, "Toggle sidebar"))
	}
	if slices.Equal(sidebar[ui.LeftToRight], sidebar[ui.RightToLeft]) {
		t.Error("sidebar toggle icon does not mirror right to left")
	}
}

func TestPaginationIconControlsAndSquares(t *testing.T) {
	page := 5
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		ui.Column(c).Padding(20).AlignItems(ui.Start).Children(func() {
			nui.Pagination(c, th, &page, nui.PaginationOptions{Total: 200, PageSize: 10, SiblingCount: nui.Set(1), ShowEdges: nui.Set(true)})
		})
	}, 700, 120)
	for _, label := range []string{"First page", "Previous page", "Next page", "Last page", "Page 5"} {
		if r := bounds(t, tt, label); r.W != 32 || r.H != 32 {
			t.Errorf("%s is %v; want a 32 DIP square", label, r)
		}
	}
	if texts := tt.Texts(); slices.Contains(texts, "First") || slices.Contains(texts, "Next") {
		t.Fatalf("controls still show text labels: %v", tt.Texts())
	}
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		tt.SetDirection(dir)
		tt.Frame()
		im := tt.Image()
		inner := func(r ui.Rect) ui.Rect { return ui.Rect{X: r.X + 6, Y: r.Y + 6, W: r.W - 12, H: r.H - 12} }
		if chevronPointsRight(t, im, inner(bounds(t, tt, "Next page"))) != (dir == ui.LeftToRight) {
			t.Errorf("%v: the next page chevron should point toward the line's end", dir)
		}
	}
}

func TestBreadcrumbRecipe(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		ui.Column(c).Padding(20).AlignItems(ui.Start).Children(func() {
			nui.Breadcrumb(c, th, []nui.BreadcrumbItem{{ID: "home", Label: "Home", OnSelect: func() {}}, {ID: "here", Label: "Here"}}, nui.BreadcrumbOptions{})
		})
	}, 400, 100)
	home, here := bounds(t, tt, "Home"), bounds(t, tt, "Here")
	if home.H != 20 {
		t.Fatalf("ancestor link is %v DIPs tall; want an unpadded 14/20 line", home.H)
	}
	// A 20 DIP separator with 6 DIP gaps on either side.
	if gap := here.X - (home.X + home.W); gap != 6+20+6 {
		t.Fatalf("link to current item distance %v, want 32", gap)
	}
	green := func(c color.RGBA) bool { return int(c.G) > int(c.R)+60 && int(c.G) > int(c.B)+30 }
	if countWhere(tt.Image(), here, green) == 0 {
		t.Fatal("the current item is not drawn in the primary color")
	}
}

func TestUnderlineTabsBaseline(t *testing.T) {
	value := "one"
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		ui.Column(c).Padding(20).Children(func() {
			nui.Tabs(c, th, &value, []nui.TabItem{{ID: "one", Label: "One"}, {ID: "two", Label: "Two"}}, nui.TabsOptions{Label: "Sections", Underline: true}).Width(300)
		})
	}, 400, 150)
	th := nui.Light()
	one, two := bounds(t, tt, "One"), bounds(t, tt, "Two")
	im := tt.Image()
	// Below the triggers and the list's 4 DIP padding, a baseline runs under
	// every trigger, and the active one's indicator covers it.
	y := -1
	for row := int(one.Y + one.H); row < int(one.Y+one.H)+8; row++ {
		if im.RGBAAt(int(two.X+two.W/2), row) == rgba(th.Border) {
			y = row
			break
		}
	}
	if y < int(one.Y+one.H)+3 {
		t.Fatalf("no baseline 4 DIPs under the inactive tab (row %d)", y)
	}
	if c := im.RGBAAt(int(one.X+one.W/2), y); !near(c, rgba(th.Primary), 8) {
		t.Fatalf("active indicator %v is not on the list's border line", c)
	}
	if c := im.RGBAAt(int(two.X+two.W/2), int(two.Y+two.H)-1); c == rgba(th.Primary) {
		t.Fatal("the indicator is still drawn at the trigger's own edge")
	}
}

func TestAccordionTriggerAndBodyRecipe(t *testing.T) {
	open := []string{"a"}
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		ui.Column(c).Padding(20).Children(func() {
			nui.Accordion(c, th, &open, []nui.AccordionItem{{ID: "a", Label: "Shipping", Content: func(c *ui.Context, th nui.Theme) { ui.Text(c, "Ships in two days") }}, {ID: "b", Label: "Returns"}}, nui.AccordionOptions{}).Width(300)
		})
	}, 400, 300)
	tt.Advance(time.Second)
	trigger, text, next := bounds(t, tt, "Shipping"), bounds(t, tt, "Ships in two days"), bounds(t, tt, "Returns")
	if trigger.H != 48 || trigger.X != 20 {
		t.Fatalf("trigger %v; want py-3.5 (48 DIPs) without side padding", trigger)
	}
	if text.Y != trigger.Y+trigger.H || next.Y-(text.Y+text.H) != 14+1 {
		t.Fatalf("body text %v between %v and %v; want no top padding and 14 below", text, trigger, next)
	}
	tt.Move(trigger.X+trigger.W/2, trigger.Y+trigger.H/2)
	tt.Advance(time.Second)
	if c := tt.Image().RGBAAt(int(trigger.X)+2, int(trigger.Y)+2); c != white {
		t.Fatalf("hovered trigger has a surface: %v", c)
	}
}

func TestBannerCentersOneLine(t *testing.T) {
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Children(func() {
			nui.Banner(c, th, &open, nui.BannerOptions{Title: "Maintenance tonight", CloseLabel: "Close banner", Style: func(slot nui.Slot, e ui.Element) {
				if slot == nui.Root {
					e.Label("Banner region")
				}
			}}).FillWidth()
		})
	}, 1200, 200)
	banner, title := bounds(t, tt, "Banner region"), bounds(t, tt, "Maintenance tonight")
	if banner.H != 48 || title.H != 20 {
		t.Fatalf("banner %v with title %v; want a 48 DIP row with one 14/20 line", banner, title)
	}
	if center := title.X + title.W/2; center < 590 || center > 610 {
		t.Fatalf("banner title %v is not centered above the 1024 DIP breakpoint", title)
	}
}

func TestParityManualTabsInitialTabStop(t *testing.T) {
	selected := "b"
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Children(func() {
			nui.Button(c, th, "Before", nui.ButtonOptions{})
			nui.Tabs(c, th, &selected, []nui.TabItem{{ID: "a", Label: "Tab A"}, {ID: "b", Label: "Tab B"}}, nui.TabsOptions{ActivationMode: nui.ActivationManual})
			nui.Button(c, th, "After", nui.ButtonOptions{})
		})
	}, 500, 300)
	click(t, tt, "Before")
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Tab B") {
		t.Fatalf("Tab entered A=%v B=%v selected=%s", tt.Focused("Tab A"), tt.Focused("Tab B"), selected)
	}
}

func TestPaginationExplicitZeroAndControls(t *testing.T) {
	page := 5
	edges, controls := true, true
	tt := ui.NewTester(func(c *ui.Context) {
		theme := nui.App(c, nui.AppConfig{})
		nui.Pagination(c, theme, &page, nui.PaginationOptions{Total: 100, PageSize: 10, SiblingCount: nui.Set(0), ShowEdges: nui.Set(edges), ShowControls: nui.Set(controls)})
	}, 1000, 150)
	if tt.HasText("4") || tt.HasText("6") || !tt.HasText("5") || !tt.HasText("10") {
		t.Fatal("zero neighbors / edges")
	}
	edges, controls = false, false
	tt.Frame()
	if tt.HasText("1") || tt.HasText("10") || tt.HasText("Next") || !tt.HasText("5") {
		t.Fatal("hidden controls/edges")
	}
	page = 99
	tt.Frame()
	if page != 10 || !tt.HasText("10") {
		t.Fatal("page clamping")
	}
}

func TestPaginationEdgeWindowsAndActiveVariant(t *testing.T) {
	page := 1
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		nui.Pagination(c, th, &page, nui.PaginationOptions{Total: 100, PageSize: 10, SiblingCount: nui.Set(0), ShowEdges: nui.Set(true), ActiveColor: nui.Error, ActiveVariant: nui.Outline})
	}, 1000, 150)
	if !tt.HasText("3") || tt.HasText("4") {
		t.Fatal("first edge window")
	}
	page = 10
	tt.Frame()
	if !tt.HasText("8") || tt.HasText("7") {
		t.Fatal("last edge window")
	}
	r := bounds(t, tt, "Page 10")
	red, green, blue, _ := tt.Image().At(int(r.X+6), int(r.Y+6)).RGBA()
	if red < 60000 || green < 60000 || blue < 60000 {
		t.Fatalf("active outline overridden by Selected fill: %d,%d,%d", red, green, blue)
	}
}

func TestPropsManualTabsAndAccordion(t *testing.T) {
	selected, changes := "a", 0
	open := []string{"a"}
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Children(func() {
			nui.Tabs(c, th, &selected, []nui.TabItem{{ID: "a", Label: "Tab A"}, {ID: "disabled", Label: "Disabled", Disabled: true}, {ID: "b", Label: "Tab B"}}, nui.TabsOptions{ActivationMode: nui.ActivationManual, OnChange: func(string) { changes++ }})
			nui.Accordion(c, th, &open, []nui.AccordionItem{{ID: "a", Label: "Section A", Content: func(c *ui.Context, _ nui.Theme) { ui.Text(c, "Body A") }}, {ID: "b", Label: "Section B", Content: func(c *ui.Context, _ nui.Theme) { ui.Text(c, "Body B") }}}, nui.AccordionOptions{Collapsible: nui.Set(false)})
		})
	}, 500, 400)
	click(t, tt, "Tab A")
	tt.Key(0, ui.KeyRight)
	if selected != "a" || !tt.Focused("Tab B") || changes != 0 {
		t.Fatal("manual arrows activated tab or failed to skip disabled")
	}
	tt.Key(0, ui.KeySpace)
	if selected != "b" || changes != 1 {
		t.Fatalf("manual Space activation value=%s calls=%d", selected, changes)
	}
	click(t, tt, "Section A")
	tt.Advance(time.Second)
	if !slices.Equal(open, []string{"a"}) || !tt.HasText("Body A") {
		t.Fatal("non-collapsible section closed")
	}
	click(t, tt, "Section B")
	tt.Advance(time.Second)
	if !slices.Equal(open, []string{"b"}) || !tt.HasText("Body B") {
		t.Fatal("non-collapsible accordion cannot switch")
	}
}
