package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	site "github.com/josexy/nuxt-ui-go/internal/website"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

// outline lists the sections named beside the page. The parameters and the
// code share the preview's card, and keep their addresses.
var outline = []string{"preview", "usage", "api"}

// Use the menu's measured size, including its category headings. Reveal
// a few rows around the active entry without moving keyboard focus.
func (a *App) revealCurrent(menu ui.Element, current func() string) {
	size := menu.Size()
	type selection struct {
		id     string
		height float32
	}
	ui.Watch(func() selection { return selection{current(), size.Get().Height} }, func(v, _ selection) {
		if v.height <= 0 {
			return
		}
		row, total := 0, 1
		group := ""
		for _, d := range a.Demos {
			if d.Category != group {
				total++
				group = d.Category
			}
			if d.ID == v.id {
				row = total
			}
			total++
		}
		h := v.height / float32(total)
		top := max(0, float32(row-2)*h)
		menu.Reveal(ui.Rect{Y: top, W: 1, H: min(v.height-top, 5*h)})
	})
}

func (a *App) content(t nui.Theme, p *page) {
	size := ui.Current().Size()
	const outlineWidth = 1240
	narrow := func() bool { return size.Get().Width < outlineWidth }
	headings := map[string]ui.Element{}
	scroll := ui.NewScrollState()
	expanded := ui.NewSignal(false)
	collapseTarget := ""
	active := ui.NewSignal("preview")
	body := ui.ScrollView().Role(ui.RoleMain).Focusable().FocusRing(true).FocusRingOffset(-3).TrackScroll(scroll).Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0))
	ui.Watch(a.skip.Get, func(n, prev int) {
		if n != prev && prev != 0 {
			scroll.ScrollTo(0, 0)
			body.Focus(ui.FocusOptions{FocusVisible: true, PreventScroll: true})
		}
	})
	// anchor is the section whose start an address scrolls to. The code opens
	// in the preview's card, and a wide page has the parameters beside both.
	anchor := func(section string) string {
		if section == "code" || section == "parameters" && size.Peek().Width >= outlineWidth {
			return "preview"
		}
		return section
	}
	jump := func(key string) {
		if heading, ok := headings[anchor(key)]; ok {
			heading.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Start, NearestContainer: true})
		} else {
			scroll.ScrollTo(0, 0)
		}
	}
	links := func(t nui.Theme) {
		ui.Column().Role(ui.RoleNavigation).Label(a.label("onThisPage")).Style(s.Gap(6), s.Align(s.Start)).Children(func() {
			for _, key := range outline {
				nui.Link(t, a.label(key), func() nui.LinkOptions { return nui.LinkOptions{Active: active.Get() == key} }).Style(s.PaddingY(5)).OnClick(func() {
					if expanded.Peek() {
						// Move focus out before collapsing. Otherwise the disclosure
						// restores its trigger and scrolls back over the new anchor.
						collapseTarget = key
						headings[key].Focus(ui.FocusOptions{PreventScroll: true})
						expanded.Set(false)
					}
					r := a.Route.Peek()
					if r.Section == key {
						if collapseTarget == "" {
							jump(key)
						}
					} else {
						a.Navigate(r.At(key))
					}
				})
			}
		})
	}
	body.Children(func() {
		nui.Container(t, nui.ContainerOptions{MaxWidth: nui.Set(float32(1060))}, func() {
			if p == nil {
				a.home(t)
			} else {
				ui.Show(narrow, func() {
					nui.Collapsible(t, expanded, func() nui.CollapsibleOptions {
						return nui.CollapsibleOptions{Label: a.text("onThisPage"), Icon: lucide.List(), KeepMounted: true}
					}, links)
				})
				a.component(t, p, headings)
				a.adjacent(t, a.Index[p.demo.ID])
			}
			a.footer(t)
		}).Style(s.PaddingY(28), s.Gap(18), s.MinWidth(0))
	})
	if p == nil {
		return
	}
	ui.Show(func() bool { return !narrow() }, func() {
		ui.Column().Style(s.Width(178), s.NoShrink(true), s.PaddingTop(34), s.PaddingX(12), s.Gap(14)).Children(func() {
			title(t, a.label("onThisPage"), 2, 15)
			links(t)
		})
	})
	ui.Watch(a.Route.Get, func(r, prev site.Route) {
		if r.ID == p.demo.ID && r.Section != prev.Section {
			switch r.Section {
			case "code":
				p.tab.Set("code")
			case "preview", "parameters":
				p.tab.Set("preview")
			}
		}
		if r.ID == p.demo.ID && (r.Section != "" || prev.Section != "") && collapseTarget == "" {
			jump(r.Section)
		}
	})
	type position struct{ y, maxY, width float32 }
	viewport := body.Size()
	aligned := ""
	ui.Watch(func() position { return position{scroll.Y(), scroll.MaxY(), viewport.Get().Width} }, func(v, previous position) {
		// When reflow changes the reading column, preserve a heading
		// that was at its top. Leave a reader mid-paragraph alone.
		if previous.width != v.width && aligned != "" && aligned == a.Route.Peek().Section {
			jump(aligned)
		}
		// Align after the mobile outline releases its layout space.
		if collapseTarget != "" && previous.maxY != v.maxY {
			target := collapseTarget
			collapseTarget = ""
			if a.Route.Peek().Section == target {
				jump(target)
			}
		}
		top := body.Bounds().Y + 12
		// The first layout can end just below the API heading. Complete
		// that jump once the reference extends the scroll range, unless
		// the reader has since moved away from that limit.
		if a.Route.Peek().Section == "api" && v.maxY > previous.maxY && previous.y >= previous.maxY-1 && headings["api"].Bounds().Y > top {
			jump("api")
		}
		key := "preview"
		for _, k := range outline {
			if headings[k].Bounds().Y <= top {
				key = k
			}
		}
		if v.y > 0 && v.y >= v.maxY-1 {
			key = "api"
		}
		active.Set(key)
		aligned = ""
		section := a.Route.Peek().Section
		if heading, ok := headings[anchor(section)]; ok {
			if delta := heading.Bounds().Y - body.Bounds().Y; delta >= -1 && delta <= 1 {
				aligned = section
			}
		}
	})
}

func (a *App) adjacent(t nui.Theme, index int) {
	nui.Separator(t, nui.SeparatorOptions{})
	ui.Row().Style(s.Wrap(true), s.Gap(24), s.MinWidth(0)).Children(func() {
		for _, i := range []int{index - 1, index + 1} {
			if i < 0 || i >= len(a.Demos) {
				continue
			}
			d := a.Demos[i]
			label, icon := "previous", lucide.ArrowLeft()
			if i > index {
				label, icon = "next", lucide.ArrowRight()
			}
			ui.Column().Style(s.Grow(1), s.Basis(245), s.MinWidth(0), s.Gap(6), s.Align(s.Start)).Children(func() {
				nui.Button(t, func() string { return a.text(label) + " · " + d.Name }, nui.ButtonOptions{Leading: icon, Variant: nui.LinkVariant}).OnClick(func() { a.goTo(d.ID) })
				note(t, func() string { return a.local(d.Description) })
			})
		}
	})
}
