package nui

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
)

type PaginationOptions struct {
	Label                                                 string
	Total, PageSize, Siblings                             int
	SiblingCount                                          Optional[int]
	ShowControls, ShowEdges                               Optional[bool]
	Color, ActiveColor                                    Color
	Variant, ActiveVariant                                Variant
	Size                                                  Size
	Disabled                                              bool
	FirstIcon, PrevIcon, NextIcon, LastIcon, EllipsisIcon *ui.SVG
	OnChange                                              func(int)
	Decoration
}
type PaginationProps interface {
	PaginationOptions | func() PaginationOptions
}

func Pagination[P PaginationProps](t Theme, page *ui.Signal[int], props P) ui.Element {
	if page == nil {
		panic("nui: Pagination requires a page signal")
	}
	opts := options[PaginationOptions](props)
	c := ui.Current()
	pages := ui.NewMemo(func() int {
		o := opts()
		size := o.PageSize
		if size <= 0 {
			size = 10
		}
		if o.Total <= 0 {
			return 1
		}
		return 1 + (o.Total-1)/size
	})
	ui.Watch(func() int { return max(1, min(page.Get(), pages.Get())) }, func(value, _ int) { page.Set(value) })
	slots := func() Slots { return opts().Slots }
	config := func() ComponentTheme {
		o := opts()
		return configure(t.Get(), ComponentPagination, ComponentTheme{Color: Neutral, Variant: Outline, Size: MD}, ComponentTheme{Color: o.Color, Variant: o.Variant, Size: o.Size})
	}
	root := ui.Row().Role(ui.RoleGroup).Label(func() string { return opts().Label }).Disabled(func() bool { return opts().Disabled }).Style(navigationStyle(t, ComponentPagination, Root, slots, func() (look, s.Attr) {
		tk := t.Get()
		return look{base: part{Gap: Set(tk.spacing(4)), Font: Set(tk.Font)}}, s.Of(s.Wrap(true), s.MinWidth(0), s.Align(s.Center))
	}, List))
	root.OnChange(func() {
		if fn := ui.Untrack(opts).OnChange; fn != nil {
			fn(page.Peek())
		}
	})
	choose := func(next int) {
		next = max(1, min(next, pages.Peek()))
		if next != page.Peek() {
			page.Set(next)
			root.SetChanged()
		}
	}
	candidates := ui.NewMemoFunc(func() []int {
		o := opts()
		n := o.Siblings
		if n <= 0 {
			n = 2
		}
		n = min(n, 10)
		if o.SiblingCount.Set {
			n = max(0, min(o.SiblingCount.Value, 10))
		}
		numbers := paginationPages(page.Get(), pages.Get(), n, valueOr(o.ShowEdges, false))
		var out []int
		before := 0
		for _, n := range numbers {
			if before > 0 && n-before > 1 {
				out = append(out, -n)
			}
			out = append(out, n)
			before = n
		}
		return out
	}, slices.Equal)
	button := func(key string, target func() int, disabled func() bool, slot Slot) {
		label := formatMessage("pageNumber", func() map[string]any { return map[string]any{"number": target()} })
		if key != "" {
			name := map[string]string{"first": "pageFirst", "previous": "pagePrevious", "next": "pageNext", "last": "pageLast"}[key]
			label = message(name)
		}
		text := func() string {
			if key != "" {
				return ""
			}
			return fmt.Sprint(target())
		}
		Button(t, text, func() ButtonOptions {
			o, v := opts(), config()
			active := key == "" && target() == page.Get()
			color, variant := v.Color, v.Variant
			if active {
				color, variant = Primary, Solid
				if o.ActiveColor != ColorDefault {
					color = o.ActiveColor
				}
				if o.ActiveVariant != VariantDefault {
					variant = o.ActiveVariant
				}
			}
			first, prev, next, last := lucide.ChevronsLeft(), lucide.ChevronLeft(), lucide.ChevronRight(), lucide.ChevronsRight()
			if c.Direction() == ui.RightToLeft {
				first, prev, next, last = last, next, prev, first
			}
			var icon *ui.SVG
			switch key {
			case "first":
				icon = o.FirstIcon
				if icon == nil {
					icon = first
				}
			case "previous":
				icon = o.PrevIcon
				if icon == nil {
					icon = prev
				}
			case "next":
				icon = o.NextIcon
				if icon == nil {
					icon = next
				}
			case "last":
				icon = o.LastIcon
				if icon == nil {
					icon = last
				}
			}
			return ButtonOptions{Color: color, Variant: variant, Size: v.Size, Disabled: disabled(), Square: true, Leading: icon, Active: active, AccessibleLabel: label(), Slots: Slots{
				Root:    s.Of(partStyle(t, ComponentPagination, Item, slots, func() (look, s.Attr) { return look{}, s.NoShrink(true) }), partStyle(t, ComponentPagination, slot, slots, func() (look, s.Attr) { return look{}, s.NoShrink(true) })),
				Label:   partStyle(t, ComponentPagination, Label, slots, func() (look, s.Attr) { return look{}, s.Of(s.MinWidth(t.Get().text(20)), s.TextAlign(s.Center)) }),
				Leading: partStyle(t, ComponentPagination, Leading, slots, func() (look, s.Attr) { return look{}, s.NoShrink(true) }),
			}}
		}).OnClick(func() { choose(ui.Untrack(target)) })
	}
	root.Children(func() {
		ui.Show(func() bool { return valueOr(opts().ShowControls, true) }, func() {
			button("first", func() int { return 1 }, func() bool { return page.Get() == 1 }, First)
			button("previous", func() int { return max(1, page.Get()-1) }, func() bool { return page.Get() == 1 }, Previous)
		})
		ui.For(candidates, func(n int) int { return n }, func(n int) {
			if n > 0 {
				button("", func() int { return n }, func() bool { return false }, Item)
				return
			}
			ui.Row().IgnoreInput(true).Style(partStyle(t, ComponentPagination, Ellipsis, slots, func() (look, s.Attr) {
				tk, v := t.Get(), config()
				m := buttonMetrics(tk, v.Size)
				p := mergePart(controlStyle(tk, m), appearance(tk, v.Color, v.Variant, state{}))
				p.PaddingX = p.PaddingY
				return look{base: p}, s.Of(s.NoShrink(true), s.Align(s.Center))
			})).Children(func() {
				ui.DynamicOn(func() *ui.SVG {
					if icon := opts().EllipsisIcon; icon != nil {
						return icon
					}
					return lucide.Ellipsis()
				}, func(icon *ui.SVG) {
					ui.Icon(icon).Style(partStyle(t, ComponentPagination, Leading, slots, func() (look, s.Attr) {
						size := buttonMetrics(t.Get(), config().Size).Icon
						return look{}, s.Of(s.Width(size), s.Height(size))
					}))
				})
			})
		})
		ui.Show(func() bool { return valueOr(opts().ShowControls, true) }, func() {
			button("next", func() int { return min(pages.Get(), page.Get()+1) }, func() bool { return page.Get() == pages.Get() }, Next)
			button("last", pages.Get, func() bool { return page.Get() == pages.Get() }, Last)
		})
	})
	return root
}

func paginationPages(page, total, siblings int, edges bool) []int {
	start, end := max(1, page-siblings), min(total, page+siblings)
	if edges {
		if total <= 2*siblings+5 {
			start, end = 1, total
		} else if start <= 3 {
			start, end = 1, 2*siblings+3
		} else if end >= total-2 {
			start, end = total-2*siblings-2, total
		}
	}
	count := min(total, 2*siblings+1)
	if !edges && start == 1 {
		end = count
	}
	if !edges && end == total {
		start = total - count + 1
	}
	var result []int
	if edges && start > 1 {
		result = append(result, 1)
	}
	for n := start; n <= end; n++ {
		result = append(result, n)
	}
	if edges && end < total {
		result = append(result, total)
	}
	return result
}
