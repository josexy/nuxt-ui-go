// Package showcaseui contains the catalog controls shared by the desktop
// gallery and the website. Their hosts own navigation and example lifetimes.
package showcaseui

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

// Categories is the reading order shared by the directory, search and adjacent links.
var Categories = [...]string{"foundations", "inputs", "overlays", "data", "advanced"}

// Ordered groups entries without changing their order within a category.
func Ordered(demos []showcase.Demo) []showcase.Demo {
	out := make([]showcase.Demo, 0, len(demos))
	for _, category := range Categories {
		for _, d := range demos {
			if d.Category == category {
				out = append(out, d)
			}
		}
	}
	return out
}

func matches(d showcase.Demo, query string) bool {
	return query == "" || strings.Contains(strings.ToLower(d.Name+" "+d.Description.EN+" "+d.Description.ZH), query)
}

func Navigation(demos []showcase.Demo, query string, group func(string) string, icon *ui.SVG) []nui.NavigationItem {
	query = strings.ToLower(strings.TrimSpace(query))
	items := make([]nui.NavigationItem, 0, len(demos))
	for _, d := range demos {
		if matches(d, query) || strings.Contains(d.ID, query) {
			items = append(items, nui.NavigationItem{ID: d.ID, Label: d.Name, Group: group(d.Category), Icon: icon})
		}
	}
	return items
}

// Commands filters both languages even when only one is displayed.
func Commands(demos []showcase.Demo, query string, group func(string) string, local func(showcase.Text) string, navigate func(string)) []nui.CommandAction {
	query = strings.ToLower(strings.TrimSpace(query))
	items := make([]nui.CommandAction, 0, len(demos))
	for _, d := range demos {
		if matches(d, query) {
			item := nui.CommandAction{ID: "component/" + d.ID, Label: d.Name, Group: group(d.Category), OnSelect: func() { navigate(d.ID) }}
			if local != nil {
				item.Description = local(d.Description)
			}
			items = append(items, item)
		}
	}
	return items
}

// Directory keeps the menu's tentative selection separate from the route.
// The host needs the previous route while it deactivates the old example.
func Directory(t nui.Theme, current func() string, items func() []nui.NavigationItem, compact func() bool, label func() string, navigate func(string)) ui.Element {
	active := ui.NewSignal(ui.Untrack(current))
	ui.Watch(current, func(id, _ string) { active.Set(id) })
	return nui.NavigationMenu(t, active, nil, items, func() nui.NavigationOptions {
		return nui.NavigationOptions{Label: label(), Vertical: true, Compact: compact(), OnNavigate: navigate}
	})
}

func Choices(values []string) []nui.Option[string] {
	items := make([]nui.Option[string], len(values))
	for i, value := range values {
		items[i] = nui.Option[string]{Value: value, Label: value}
	}
	return items
}

func PaletteChoices(names []string) []nui.Option[string] {
	items := Choices(names)
	for i, name := range names {
		items[i].Build = func(t nui.Theme) {
			ui.Box().Style(s.Width(10), s.Height(10), s.Radius(5), s.NoShrink(true), s.AlignSelf(s.Center), s.Dynamic(func() s.Attr {
				tk := t.Get()
				color := tk.WithBlackPrimary().Primary
				if p, ok := nui.PaletteByName(name); ok {
					color = p.Shade(500)
				}
				// Match the lowercase labels' optical center, below the line-box center.
				return s.Of(s.Background(color), s.Translate(0, tk.FontSize*tk.TextScale/14))
			}))
			ui.Text(name).Style(s.SingleLine(true), s.Grow(1), s.MinWidth(0))
		}
	}
	return items
}

// ToastOptions resolves the preview's choices for the window's one host.
func ToastOptions(cfg showcase.Config, viewport *showcase.Runtime) nui.ToastViewportOptions {
	position := showcase.Select(cfg, "position", map[string]nui.ToastPosition{"bottom-right": nui.ToastBottomRight, "bottom-left": nui.ToastBottomLeft, "bottom-center": nui.ToastBottomCenter, "top-right": nui.ToastTopRight, "top-left": nui.ToastTopLeft, "top-center": nui.ToastTopCenter})
	return showcase.Options(cfg, "ToastViewportOptions", nui.ToastViewportOptions{Position: position, Width: nui.Set(float32(cfg.Number("width")))}, viewport)
}
