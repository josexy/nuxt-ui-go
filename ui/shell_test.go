package nui_test

import (
	"bytes"
	"image"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func shellItems() []nui.NavigationItem {
	return []nui.NavigationItem{
		{ID: "home", Label: "Home", Icon: lucide.House()},
		{ID: "settings", Label: "Settings", Group: "Workspace", Icon: lucide.Settings(), DefaultOpen: true, Children: []nui.NavigationItem{{ID: "members", Label: "Members"}, {ID: "disabled", Label: "Unavailable", Disabled: true}, {ID: "team", Label: "Team", Children: []nui.NavigationItem{{ID: "roles", Label: "Roles"}}}}},
		{ID: "tools", Label: "Tools", Icon: lucide.Wrench(), Children: []nui.NavigationItem{{ID: "export", Label: "Export report"}}},
	}
}

func TestShellVerticalExpansionCancellationAndFocus(t *testing.T) {
	active, expanded := ui.NewSignal("home"), ui.NewSet[string]()
	items := ui.NewSignalFunc(shellItems(), nil)
	variant, disabled := ui.NewSignal(nui.Soft), ui.NewSignal(false)
	calls, expansions, events := 0, 0, 0
	prevent := false
	tt := tester(t, func() {
		nui.NavigationMenu(nui.App(nui.AppConfig{DisableAnimations: true}), active, expanded, items, func() nui.NavigationOptions {
			return nui.NavigationOptions{Label: "Workspace", Vertical: true, Single: true, Variant: variant.Get(), Disabled: disabled.Get(), OnNavigate: func(string) { calls++ }, OnExpandedChange: func([]string) { expansions++ }, OnSelect: func(e *nui.NavigationEvent) {
				events++
				if prevent {
					e.PreventDefault()
				}
			}}
		}).Style(s.Width(260))
	}, 500, 600)
	if !expanded.PeekHas("settings") || !tt.HasText("Members") {
		t.Fatal("default expansion", tt.Texts())
	}
	if bounds(t, tt, "Home").W < 240 {
		t.Fatal("vertical rows did not stretch to the navigation width")
	}
	click(t, tt, "Members")
	if active.Peek() != "members" || calls != 1 || events != 1 {
		t.Fatal("selection", calls, events)
	}
	expanded.Delete("settings")
	tt.Frame()
	if !tt.Focused("Settings") || tt.HasText("Members") || expansions != 0 {
		t.Fatal("external collapse/focus", tt.Texts())
	}
	click(t, tt, "Settings")
	click(t, tt, "Unavailable")
	prevent = true
	click(t, tt, "Members")
	if calls != 1 || events != 2 || expansions != 1 {
		t.Fatal("cancelled/disabled notification", calls, events, expansions)
	}
	variant.Set(nui.LinkVariant)
	tt.SetDark(true)
	if !tt.Focused("Members") || calls != 1 {
		t.Fatal("presentation lost focus")
	}
	click(t, tt, "Tools")
	if expanded.PeekHas("settings") || !expanded.PeekHas("tools") || tt.HasText("Members") || expansions != 2 {
		t.Fatal("single expansion")
	}
	prevent = false
	click(t, tt, "Export report")
	next := slices.Clone(items.Peek())
	next[2].Children = []nui.NavigationItem{{ID: "export", Label: "Export latest"}}
	items.Set(next)
	tt.Frame()
	if !tt.Focused("Export latest") {
		t.Fatal("renaming replaced focused row")
	}
	items.Set(next[:2])
	tt.Frame()
	if !tt.Focused("Home") || expanded.PeekHas("tools") || calls != 2 {
		t.Fatal("removed branch focus", tt.Texts(), calls)
	}
	for _, chip := range []*nui.ChipOptions{{Text: "7"}, nil} {
		next := slices.Clone(items.Peek())
		next[0].Chip = chip
		items.Set(next)
		tt.Frame()
		if !tt.Focused("Home") || tt.HasText("7") != (chip != nil) {
			t.Fatal("changing the icon chip lost focus or left stale content", tt.Texts())
		}
	}
	disabled.Set(true)
	tt.Frame()
	click(t, tt, "Settings")
	if expanded.PeekHas("settings") || expansions != 2 {
		t.Fatal("disabled expansion")
	}
	if _, ok := tt.AccessByRole(ui.RoleNavigation, "Workspace"); !ok {
		t.Fatal("navigation landmark")
	}
	clean(t, tt)
}

func TestShellHorizontalNativeMenusAndKeyboard(t *testing.T) {
	active := ui.NewSignal("home")
	items := ui.NewSignalFunc(shellItems(), nil)
	prevent := true
	calls, events := 0, 0
	tt := tester(t, func() {
		nui.NavigationMenu(nui.App(nui.AppConfig{DisableAnimations: true}), active, nil, items, nui.NavigationOptions{Label: "Main", Compact: true, OnSelect: func(e *nui.NavigationEvent) {
			events++
			if prevent {
				e.PreventDefault()
			}
		}, OnNavigate: func(string) { calls++ }})
	}, 650, 500)
	click(t, tt, "Home")
	tt.Key(0, ui.KeyLeft)
	if !tt.Focused("Home") {
		t.Fatal("wrapped at start")
	}
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Tools") {
		t.Fatal("wrapped at end")
	}
	tt.Key(0, ui.KeyEnter)
	tt.SetDark(true)
	click(t, tt, "Export report")
	if active.Peek() != "home" || calls != 0 || !tt.HasText("Export report") {
		t.Fatal("cancelled menu action")
	}
	prevent = false
	click(t, tt, "Export report")
	if active.Peek() != "export" || calls != 1 || events != 3 || !tt.Focused("Tools") {
		t.Fatal("menu action/focus", calls, events, tt.Texts())
	}
	click(t, tt, "Settings")
	if err := tt.Hover("Team"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	click(t, tt, "Roles")
	if active.Peek() != "roles" || calls != 2 || events != 4 || !tt.Focused("Settings") {
		t.Fatal("nested menu action/focus", calls, events, tt.Texts())
	}
	tt.MoveTo(ui.Point{X: 600, Y: 450})
	mouse := tt.Image()
	if err := tt.Focus("Settings"); err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(mouse.Pix, tt.Image().Pix) {
		t.Error("submenu click showed a keyboard outline")
	}
	items.Set(items.Peek()[:1])
	tt.Frame()
	if !tt.Focused("Home") {
		t.Fatal("removed focused trigger")
	}
	clean(t, tt)
}

func TestShellModeChangesKeepTriggerKeyboardOwnership(t *testing.T) {
	vertical := ui.NewSignal(false)
	expanded := ui.NewSet[string]()
	tt := tester(t, func() {
		nui.NavigationMenu(nui.App(nui.AppConfig{DisableAnimations: true}), ui.NewSignal(""), expanded,
			[]nui.NavigationItem{{ID: "parent", Label: "Parent", Children: []nui.NavigationItem{{ID: "heading", Label: "Section", LabelOnly: true}, {ID: "child", Label: "Child"}}}, {ID: "next", Label: "Next"}},
			func() nui.NavigationOptions { return nui.NavigationOptions{Vertical: vertical.Get()} })
	}, 500, 350)
	for range 3 {
		if err := tt.Focus("Parent"); err != nil {
			t.Fatal(err)
		}
		vertical.Set(true)
		tt.Frame()
		if !tt.Focused("Parent") {
			t.Fatal("mode change replaced the focused trigger")
		}
		tt.Key(0, ui.KeyDown)
		if !tt.Focused("Next") || tt.HasText("Child") {
			t.Fatal("retired horizontal menu intercepted vertical navigation")
		}
		vertical.Set(false)
		tt.Frame()
		if err := tt.Focus("Parent"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyDown)
		if !tt.HasText("Child") || !tt.HasText("Section") {
			t.Fatal("horizontal menu lost a heading or child")
		}
		tt.Key(0, ui.KeyEscape)
	}
	clean(t, tt)
}

func TestShellCompactPopupPadding(t *testing.T) {
	custom := ui.NewSignal(false)
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.NavigationMenu(th, ui.NewSignal(""), nil, shellItems(), func() nui.NavigationOptions {
			o := nui.NavigationOptions{Vertical: true, Compact: true}
			if custom.Get() {
				o.Slots = nui.Slots{nui.Panel: s.Padding(10)}
			}
			return o
		}).Style(s.Width(52))
	}, 420, 360)
	click(t, tt, "Tools")
	check := func(want float32) {
		t.Helper()
		panel := popupBounds(t, tt, ui.RolePopup, "Tools")
		row := bounds(t, tt, "Export report")
		if row.X-panel.X != want || panel.X+panel.W-(row.X+row.W) != want || panel.Y+panel.H-(row.Y+row.H) != want {
			t.Fatalf("want %v DIP around menu rows, panel=%v row=%v", want, panel, row)
		}
	}
	check(4)
	custom.Set(true)
	tt.Frame()
	check(10)
	clean(t, tt)
}

func TestShellCompactPopupPointerAndKeyboardRings(t *testing.T) {
	active := ui.NewSignal("a")
	calls := 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		ui.Column().Style(s.Padding(16), s.Align(s.Start)).Children(func() {
			nui.NavigationMenu(th, active, nil, []nui.NavigationItem{
				{ID: "p", Label: "Group", Icon: lucide.House(), Children: []nui.NavigationItem{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}},
			}, nui.NavigationOptions{Vertical: true, Compact: true, OnNavigate: func(string) { calls++ }}).Style(s.Width(52))
		})
	}, 400, 260)
	// A narrow strip immediately outside the button distinguishes the
	// native outline from the selected background and the hover fill.
	outlined := func(name string) bool {
		t.Helper()
		r := bounds(t, tt, name)
		for d := float32(0); d <= 4; d++ {
			p := pixel(tt, ui.Point{X: r.X + r.W/2, Y: r.Y - d})
			if int(p.G)-int(p.R) > 22 && int(p.G)-int(p.B) > 15 {
				return true
			}
		}
		return false
	}
	check := func(name string, want bool) {
		t.Helper()
		if !tt.Focused(name) || outlined(name) != want {
			t.Errorf("%s focus=%v outline=%v, want focus with outline=%v", name, tt.Focused(name), outlined(name), want)
		}
	}
	click(t, tt, "Group")
	check("Alpha", false)
	tt.Key(0, ui.KeyDown)
	check("Beta", true)
	click(t, tt, "Beta")
	check("Group", false)
	tt.Key(0, ui.KeyRight)
	check("Alpha", true)
	tt.Key(0, ui.KeyEnter)
	check("Group", true)
	click(t, tt, "Group")
	check("Alpha", false)
	tt.Key(0, ui.KeyEscape)
	check("Group", true)
	if calls != 2 || active.Peek() != "a" {
		t.Fatalf("selection %q, calls %d", active.Peek(), calls)
	}
	clean(t, tt)
}

func TestShellCompactPopupFocusAndDisabling(t *testing.T) {
	active, expanded := ui.NewSignal("home"), ui.NewSet[string]()
	compact, disabled := ui.NewSignal(false), ui.NewSignal(false)
	calls := 0
	tt := tester(t, func() {
		nui.NavigationMenu(nui.App(nui.AppConfig{DisableAnimations: true}), active, expanded, shellItems(), func() nui.NavigationOptions {
			return nui.NavigationOptions{Label: "Compact", Vertical: true, Compact: compact.Get(), Disabled: disabled.Get(), OnNavigate: func(string) { calls++ }}
		}).Style(s.Width(220))
		nui.Button(nui.Fixed(nui.Light()), "Outside", nui.ButtonOptions{})
	}, 600, 650)
	click(t, tt, "Members")
	compact.Set(true)
	tt.Frame()
	if !tt.Focused("Settings") || tt.HasText("Members") {
		t.Fatal("compact lost child focus", tt.Focused("Settings"), tt.Focused("Members"), tt.Texts())
	}
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Members") || !tt.HasText("Members") {
		t.Fatal("compact forward", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused("Settings") {
		t.Fatal("popup dismissal")
	}
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Members") {
		t.Fatal("reopening did not focus first child", tt.Focused("Settings"), tt.Focused("Tools"), tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if calls != 2 || tt.HasText("Members") || !tt.Focused("Settings") {
		t.Fatal("repeat choice", calls, tt.Texts())
	}
	tt.Key(0, ui.KeyRight)
	click(t, tt, "Team")
	click(t, tt, "Roles")
	if active.Peek() != "roles" || calls != 3 || !tt.Focused("Settings") {
		t.Fatal("nested popup navigation")
	}
	tt.Key(0, ui.KeyRight)
	disabled.Set(true)
	tt.Frame()
	if tt.HasText("Members") {
		t.Fatal("disabled popup stayed open")
	}
	disabled.Set(false)
	tt.Frame()
	click(t, tt, "Outside")
	r := bounds(t, tt, "Settings")
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("Members") {
		t.Fatal("hover did not reopen compact popup")
	}
	tt.MoveTo(ui.Point{X: 590, Y: 640})
	tt.Advance(200 * time.Millisecond)
	if tt.HasText("Members") {
		t.Fatal("hover popup did not close")
	}
	compact.Set(false)
	tt.Frame()
	click(t, tt, "Members")
	compact.Set(true)
	tt.Frame()
	if !tt.Focused("Settings") || tt.HasText("Members") {
		t.Fatal("repeated mode change lost focus")
	}
	clean(t, tt)
}

func TestShellCompactHoverSurvivesRepeatedModeChanges(t *testing.T) {
	compact := ui.NewSignal(false)
	active, expanded := ui.NewSignal(""), ui.NewSet[string]()
	tt := tester(t, func() {
		nui.NavigationMenu(nui.App(nui.AppConfig{DisableAnimations: true}), active, expanded, shellItems(), func() nui.NavigationOptions {
			return nui.NavigationOptions{Vertical: true, Compact: compact.Get()}
		}).Style(s.Width(200))
	}, 540, 500)
	defer clean(t, tt)
	outside := ui.Point{X: 520, Y: 480}
	for range 3 {
		tt.MoveTo(outside)
		compact.Set(true)
		tt.Frame()
		tt.MoveTo(bounds(t, tt, "Tools").Center())
		tt.Advance(time.Second)
		if !tt.HasText("Export report") {
			t.Fatal("compact hover did not open")
		}
		compact.Set(false)
		tt.Frame()
		tt.MoveTo(outside)
		tt.MoveTo(bounds(t, tt, "Tools").Center())
		tt.Advance(time.Second)
		if tt.HasText("Export report") || expanded.PeekHas("tools") {
			t.Fatal("compact hover leaked into expanded navigation")
		}
	}
}

func TestShellLayoutsKeepBuildersAndFooterLinks(t *testing.T) {
	title, description, draft := ui.NewSignal("Workspace"), ui.NewSignal("Overview"), ui.NewSignal("")
	leading, extra := ui.NewSignal(false), ui.NewSignal(false)
	columns := ui.NewSignalFunc([]nui.FooterColumn{{ID: "docs", Title: "Docs", Items: []nui.NavigationItem{{ID: "api", Label: "API", Icon: lucide.Code()}, {ID: "disabled", Label: "Unavailable", Disabled: true}}}}, nil)
	builds, calls := 0, 0
	prevent := false
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.HeaderLayout(th, func() nui.HeaderOptions {
			var before func(nui.Theme)
			if leading.Get() {
				before = func(nui.Theme) { ui.Text("Logo") }
			}
			return nui.HeaderOptions{Title: title.Get(), Description: description.Get(), Leading: before, Actions: func(t nui.Theme) {
				builds++
				nui.Input(t, draft, nui.InputOptions{Label: "Header draft"}).Style(s.Width(180))
			}}
		})
		nui.FooterLayout(th, func() nui.FooterOptions {
			return nui.FooterOptions{Text: title.Get(), Actions: func(t nui.Theme) {
				ui.Show(extra.Get, func() { nui.Button(t, "Extra action", nui.ButtonOptions{}) })
				nui.Button(t, "Footer action", nui.ButtonOptions{})
			}}
		})
		nui.FooterColumns(th, columns, nui.FooterColumnsOptions{OnNavigate: func(string) { calls++ }})
	}, 850, 600)
	click(t, tt, "Header draft")
	tt.Type("persistent")
	leading.Set(true)
	description.Set("")
	title.Set("Updated")
	extra.Set(true)
	tt.Frame()
	if builds != 1 || draft.Peek() != "persistent" || !tt.Focused("Header draft") {
		t.Fatal("layout rebuilt editor", builds)
	}
	if _, ok := tt.AccessByRole(ui.RoleBanner, ""); !ok {
		t.Fatal("header landmark")
	}
	if _, ok := tt.AccessByRole(ui.RoleContentInfo, ""); !ok {
		t.Fatal("footer landmark")
	}
	click(t, tt, "API")
	tt.Key(0, ui.KeySpace)
	tt.Key(0, ui.KeyEnter)
	if calls != 2 {
		t.Fatal("native link keys", calls)
	}
	columns.Set([]nui.FooterColumn{{ID: "docs", Title: "Documentation", Items: []nui.NavigationItem{{ID: "api", Label: "API reference", Active: true, OnSelect: func(e *nui.NavigationEvent) {
		if prevent {
			e.PreventDefault()
		}
	}}}}})
	tt.Frame()
	if !tt.Focused("API reference") {
		t.Fatal("link rename lost focus")
	}
	prevent = true
	tt.Key(0, ui.KeyEnter)
	if calls != 2 {
		t.Fatal("footer cancellation")
	}
	tt.Resize(320, 600)
	tt.Advance(time.Second)
	clean(t, tt)
}

func TestShellNavigationNativeMotionAndInstanceIsolation(t *testing.T) {
	for _, level := range motionLevels {
		t.Run(level.name, func(t *testing.T) {
			a, b := ui.NewSignal(""), ui.NewSignal("")
			x, y := ui.NewSet[string](), ui.NewSet[string]()
			items := []nui.NavigationItem{{ID: "docs", Label: "Docs", Children: []nui.NavigationItem{{ID: "guide", Label: "Guide"}}}, {ID: "blog", Label: "Blog"}}
			calls := 0
			tt := level.tester(t, func(th nui.Theme) {
				ui.Row().Style(s.Gap(20)).Children(func() {
					// A row's background can fade even with reduced motion. Keep the
					// chevron's background fixed so its antialiased edges stay stable.
					nui.NavigationMenu(th, a, x, items, nui.NavigationOptions{
						Vertical: true, Label: "First", OnNavigate: func(string) { calls++ },
						Slots: nui.Slots{nui.ItemTrailingSlot: s.Of(s.TextColor(magenta), s.Background(s.RGB(255, 255, 255)))},
					}).Style(s.Width(220))
					nui.NavigationMenu(th, b, y, []nui.NavigationItem{{ID: "docs", Label: "Other docs", Children: []nui.NavigationItem{{ID: "guide", Label: "Other guide"}}}}, nui.NavigationOptions{Vertical: true, Label: "Second"}).Style(s.Width(220))
				})
			}, 600, 400)
			tt.Key(0, ui.KeyTab)
			tt.Advance(time.Second)
			docs := bounds(t, tt, "Docs")
			snapshot := func() (float32, []image.Point) {
				img := tt.Image()
				var chevron []image.Point
				for y := int(docs.Y); y < int(docs.Y+docs.H); y++ {
					for x := int(docs.X); x < int(docs.X+docs.W); x++ {
						if isMagenta(img.RGBAAt(x, y)) {
							chevron = append(chevron, image.Pt(x, y))
						}
					}
				}
				if len(chevron) == 0 {
					t.Fatal("missing Docs chevron")
				}
				return bounds(t, tt, "Blog").Y, chevron
			}
			closedY, closed := snapshot()
			tt.Key(0, ui.KeyEnter)
			firstY, first := snapshot()
			tt.Advance(40 * time.Millisecond)
			midY, mid := snapshot()
			tt.Advance(time.Second)
			openY, open := snapshot()
			if slices.Equal(closed, open) {
				t.Fatal("Docs chevron did not rotate")
			}
			if level.reduced() || level.off {
				if firstY != openY || midY != openY || !slices.Equal(first, open) || !slices.Equal(mid, open) {
					t.Fatal("navigation did not reach its expanded state immediately")
				}
			} else if firstY >= midY || slices.Equal(first, mid) {
				t.Fatal("expected both expansion and chevron rotation to animate")
			}
			if openY <= closedY+20 || !tt.HasText("Guide") || tt.HasText("Other guide") || y.PeekLen() != 0 {
				t.Fatal("expansion/instance isolation")
			}
			tt.Key(0, ui.KeyDown)
			if !tt.Focused("Guide") {
				t.Fatal("native vertical group")
			}
			x.Delete("docs")
			tt.Frame()
			if !tt.Focused("Docs") || calls != 0 {
				t.Fatal("closing focus")
			}
			if _, ok := tt.AccessByRole(ui.RoleButton, "Guide"); ok {
				t.Fatal("leaving children remained accessible")
			}
			tt.Advance(time.Second)
			clean(t, tt)
		})
	}
}

func TestShellNavigationScopedDirectionAndLiveMode(t *testing.T) {
	active, expanded := ui.NewSignal(""), ui.NewSet[string]()
	vertical, compact := ui.NewSignal(true), ui.NewSignal(false)
	items := []nui.NavigationItem{{ID: "docs", Label: "Docs", Icon: lucide.Folder(), Children: []nui.NavigationItem{{ID: "guide", Label: "Guide"}}}, {ID: "blog", Label: "Blog"}}
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		ui.Column().Direction(ui.RightToLeft).Children(func() {
			nui.NavigationMenu(th, active, expanded, items, func() nui.NavigationOptions {
				return nui.NavigationOptions{Vertical: vertical.Get(), Compact: compact.Get()}
			}).Style(s.Width(260))
		})
	}, 650, 450)
	tt.SetDirection(ui.RightToLeft)
	tt.SetDirection(ui.LeftToRight)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyLeft)
	if !expanded.PeekHas("docs") {
		t.Fatal("explicit RTL lost to window direction")
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Docs") {
		t.Fatal("RTL child return")
	}
	compact.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyLeft)
	if !tt.Focused("Guide") {
		t.Fatal("RTL compact forward")
	}
	tt.Key(0, ui.KeyEscape)
	vertical.Set(false)
	tt.Frame()
	tt.Key(0, ui.KeyLeft)
	if !tt.Focused("Blog") {
		t.Fatal("horizontal RTL direction")
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText("Guide") {
		t.Fatal("menu after mode switch")
	}
	tt.Key(0, ui.KeyEscape)
	vertical.Set(true)
	compact.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyLeft)
	if !tt.Focused("Guide") {
		t.Fatal("popup after horizontal mode")
	}
	clean(t, tt)
}

func TestShellRemovingOpenMenuAndChangingBranchKind(t *testing.T) {
	active, items := ui.NewSignal("home"), ui.NewSignalFunc(shellItems(), nil)
	tt := tester(t, func() {
		nui.NavigationMenu(nui.App(nui.AppConfig{DisableAnimations: true}), active, nil, items, nui.NavigationOptions{})
	}, 650, 450)
	click(t, tt, "Tools")
	tt.Key(0, ui.KeyDown)
	items.Set(items.Peek()[:2])
	tt.Frame()
	if !tt.Focused("Home") {
		t.Fatal("removing open menu lost focus", tt.Texts())
	}
	click(t, tt, "Settings")
	next := slices.Clone(items.Peek())
	next[1].Children = nil
	items.Set(next)
	tt.Frame()
	if !tt.Focused("Settings") || tt.HasText("Members") {
		t.Fatal("branch-to-leaf focus", tt.Texts())
	}
	clean(t, tt)
}

func TestShellNestedLandmarkOverrides(t *testing.T) {
	title := ui.NewSignal("Preview title")
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.HeaderLayout(th, nui.HeaderOptions{Title: "Application"})
		nui.HeaderLayout(th, func() nui.HeaderOptions {
			return nui.HeaderOptions{Title: title.Get(), Actions: func(t nui.Theme) { nui.Button(t, "Preview action", nui.ButtonOptions{}) }}
		}).Role(ui.RoleGroup).Label("Preview header")
		nui.FooterLayout(th, nui.FooterOptions{Text: "Application status"})
		nui.FooterLayout(th, func() nui.FooterOptions { return nui.FooterOptions{Text: title.Get()} }).Role(ui.RoleGroup).Label("Preview footer")
	}, 800, 500)
	click(t, tt, "Preview action")
	title.Set("Updated preview")
	tt.SetDark(true)
	banners, footers := 0, 0
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleBanner {
			banners++
		}
		if a.Role == ui.RoleContentInfo {
			footers++
		}
	}
	if banners != 1 || footers != 1 || !tt.Focused("Preview action") {
		t.Fatal("nested landmarks or focus", banners, footers)
	}
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Preview header"); !ok {
		t.Fatal("header override lost")
	}
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Preview footer"); !ok {
		t.Fatal("footer override lost")
	}
	clean(t, tt)
}
