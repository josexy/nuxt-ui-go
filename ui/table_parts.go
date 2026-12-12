package nui

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TableLoadingAnimation is the LoadingAnimation of Table's loading bar.
type TableLoadingAnimation = LoadingAnimation

// The Table names of the LoadingAnimation presets.
const (
	TableLoadingCarousel        = LoadingCarousel
	TableLoadingCarouselInverse = LoadingCarouselInverse
	TableLoadingSwing           = LoadingSwing
	TableLoadingElastic         = LoadingElastic
)

// native is the MyGo theme the table shows in. Nuxt's th is highlighted
// and its td muted, where MyGo's header is in TextMuted and its cells in
// Text: they swap. Rows and the header are 8 of Spacing high, kept large
// enough for scaled text even at a compact density.
func tableTheme(tk Tokens) *ui.Theme {
	n := tk.Native()
	n.TextMuted, n.Text = tk.Highlighted, tk.Muted
	n.Spacing = max(n.Spacing, tk.text(4))
	return n
}

// make makes the table: a caption, MyGo's table with the bindings, the
// header's line, and the empty and loading parts over the rows.
func (tb *table[T, K]) make(props any, native []ui.TableColumn) *TableElement[T, K] {
	t, opts := tb.t, tb.opts
	slots := func() Slots { return opts().Slots }
	theme := ui.NewMemoFunc(func() *ui.Theme { return tableTheme(t.Get()) }, nil)
	headerHeight := func() float32 { return 8 * theme.Get().Spacing }
	root := ui.Themed(theme).Disabled(func() bool { return opts().Disabled })
	root.Style(partStyle(t, ComponentTable, Root, slots, func() (look, s.Attr) {
		tk, o := t.Get(), opts()
		height := o.Height
		if height <= 0 {
			height = 320
		}
		return look{base: part{Radius: Set(tk.radius(8)), BorderWidth: Set(float32(1)), BorderColor: Set(tk.Border)}},
			s.Of(s.Background(s.Transparent), s.MinWidth(0), s.MinHeight(0), s.Height(height), s.Overflow(s.Clip))
	}))
	var mt *ui.TableElement[T, K]
	root.Children(func() {
		ui.Show(func() bool { return opts().BuildCaption != nil }, func() {
			ui.Column().Style(partStyle(t, ComponentTable, CaptionSlot, slots, func() (look, s.Attr) { return look{}, s.MinWidth(0) })).
				Children(func() {
					if fn := ui.Untrack(opts).BuildCaption; fn != nil {
						fn()
					}
				})
		})
		ui.Box().Style(partStyle(t, ComponentTable, Body, slots, func() (look, s.Attr) {
			return look{}, s.Of(s.Grow(1), s.MinWidth(0), s.MinHeight(0))
		})).Children(func() {
			mt = tb.table(props, native, slots)
			tb.divider(slots, headerHeight)
			ui.Show(func() bool { return len(tb.rows.Get()) == 0 }, func() { tb.empty(slots, headerHeight) })
			ui.Show(func() bool { return opts().Loading }, func() { tb.loading(slots, headerHeight) })
		})
	})
	return &TableElement[T, K]{Element: root, Table: mt}
}

// table makes MyGo's table of the sorted rows with the bindings.
func (tb *table[T, K]) table(props any, native []ui.TableColumn, slots func() Slots) *ui.TableElement[T, K] {
	t, opts, columns := tb.t, tb.opts, tb.columns
	first := ui.Untrack(opts)
	mt := ui.Table(tb.rows, tb.key, native, func(item T, col int) {
		if len(columns) == 0 {
			return
		}
		tb.cell(item, columns[col], slots)
	})
	mt.SelectMany(tb.selected).Select(tb.cursor).Sort(tb.sort).Columns(tb.layout)
	gridKeyboardFocus(mt.Rows.Element)
	if tb.by != nil {
		mt.SortBy(tb.by)
	}
	if first.Cells != nil {
		mt.CellSelect(first.Cells)
	} else {
		// Keep hover separate from Background so Checked can reveal MyGo's
		// focused or inactive selection color without duplicating either.
		fill := s.Palette.SurfaceHover.Alpha(.5)
		mt.Rows.RowStyle(s.Of(
			s.Hover(ui.GradientFill(ui.LinearGradient{From: fill, To: fill})),
			s.Checked(ui.GradientFill(nil)),
		))
	}
	mt.OnActivate(func(item T) {
		if fn := ui.Untrack(opts).OnActivate; fn != nil {
			fn(tb.key(item))
		}
	})
	mt.Rows.EndReached(func(last int) {
		if fn := ui.Untrack(opts).EndReached; fn != nil {
			fn(last)
		}
	})
	follow(props, func() int { return opts().NearEnd }, func(n int) { mt.Rows.NearEnd(n) })
	// Explicitly give zero too: MyGo otherwise fixes rows at the header's
	// height, while nui's default must fit the tallest cell.
	follow(props, func() float32 { return max(opts().RowHeight, 0) }, func(h float32) {
		mt.RowHeight(h)
	})
	mt.RowLabel(func(item T) string {
		if len(columns) > 0 && columns[0].Value != nil {
			return columns[0].Value(item)
		}
		return tableKeyLabel(tb.key(item))
	})
	mt.Label(func() string {
		o := opts()
		if o.Label != "" {
			return o.Label
		}
		return o.Caption
	})
	mt.Description(func() string { return opts().Caption })
	mt.Style(partStyle(t, ComponentTable, Panel, slots, func() (look, s.Attr) {
		return look{}, s.Of(s.Width(s.Fill), s.Height(s.Fill))
	}))
	mt.OnChange(tb.changed)
	tb.follow()
	return mt
}

// cell makes the content of a cell: the column's Cell, or Value's text,
// in a row of the Item slot.
func (tb *table[T, K]) cell(item T, col TableColumn[T], slots func() Slots) {
	t := tb.t
	merged := func() Slots { return mergeSlots(slots(), col.Slots) }
	ui.Row().Style(partStyle(t, ComponentTable, Item, merged, func() (look, s.Attr) {
		return look{base: part{Gap: Set(t.Get().spacing(6))}}, s.Of(s.MinWidth(0), s.Align(s.Center))
	})).Children(func() {
		switch {
		case col.Cell != nil:
			col.Cell(item)
		case col.Value != nil:
			ui.Text(col.Value(item)).Style(s.SingleLine(true), partStyle(t, ComponentTable, Label, merged, func() (look, s.Attr) { return look{}, s.Attr{} }))
		}
	})
}

// Cover the native divider, then style a one-DIP line as an ordinary
// element so slot bindings and theme tokens keep updating. The cover also
// lets an explicit transparent line hide the native divider underneath.
func (tb *table[T, K]) divider(slots func() Slots, headerHeight func() float32) {
	t := tb.t
	cover := ui.Box().PassThrough(true).Style(s.Dynamic(func() s.Attr {
		return s.Of(s.Position(s.Absolute), s.Top(headerHeight()), s.Left(0), s.Right(0), s.Height(1))
	}))
	cover.Style(s.Dynamic(func() s.Attr {
		tk := t.Get()
		background := tk.Background
		for _, slot := range []Slot{Root, Body, Panel} {
			if c, ok := slotBackground(s.Of(tk.components[ComponentTable].Slots[slot], slots()[slot])); ok && c.A == 255 {
				background = c
			}
		}
		return s.Background(background)
	}))
	cover.Children(func() {
		ui.Box().PassThrough(true).Style(partStyle(t, ComponentTable, SeparatorSlot, slots, func() (look, s.Attr) {
			return look{base: part{Background: Set(t.Get().BorderAccented)}}, s.Of(s.Width(s.Fill), s.Height(s.Fill))
		}))
	})
}

// empty shows, under the header, BuildLoading while loading, BuildEmpty,
// or the empty text.
func (tb *table[T, K]) empty(slots func() Slots, headerHeight func() float32) {
	t, opts := tb.t, tb.opts
	type emptyPanel uint8
	const (
		messagePanel emptyPanel = iota
		customPanel
		loadingPanel
	)
	panel := func() emptyPanel {
		o := opts()
		if o.Loading && o.BuildLoading != nil {
			return loadingPanel
		}
		if o.BuildEmpty != nil {
			return customPanel
		}
		return messagePanel
	}
	noData := emptyMessage("noData", "noRecords")
	place := func() s.Attr {
		return s.Of(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(headerHeight()), s.Bottom(0), s.MinWidth(0),
			s.Align(s.Center), s.Justify(s.Center))
	}
	ui.DynamicOn(panel, func(kind emptyPanel) {
		slot := EmptySlot
		if kind == loadingPanel {
			slot = LoadingSlot
		}
		box := ui.Column().PassThrough(true).Style(partStyle(t, ComponentTable, slot, slots, func() (look, s.Attr) {
			tk := t.Get()
			return look{base: part{Foreground: Set(tk.Muted), PaddingX: Set(tk.spacing(16)), PaddingY: Set(tk.spacing(24))}}, place()
		}))
		box.Children(func() {
			o := ui.Untrack(opts)
			switch kind {
			case loadingPanel:
				o.BuildLoading()
			case customPanel:
				o.BuildEmpty()
			default:
				statusText(func() string {
					if text := opts().EmptyText; text != "" {
						return text
					}
					return noData()
				}).Style(s.MinWidth(0))
			}
		})
	})
}

// loading draws the loading bar under the header: it travels at Full,
// pulses across at Reduced, as Nuxt's motion-reduce:animate-pulse, and
// stands still at Off.
func (tb *table[T, K]) loading(slots func() Slots, headerHeight func() float32) {
	t, opts, c := tb.t, tb.opts, tb.c
	type bar struct {
		color     s.Color
		motion    motionLevel
		animation LoadingAnimation
		rtl       bool
		pulse     time.Duration
	}
	var cur bar
	line := ui.Box().PassThrough(true).Role(ui.RoleProgress).Label(message("loading")).Value(message("inProgress")).Range(0, 100, func() float64 { return -1 })
	line.Style(partStyle(t, ComponentTable, Indicator, slots, func() (look, s.Attr) {
		tk := t.Get()
		return look{}, s.Of(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(headerHeight()-1), s.Height(tk.spacing(1)), s.Overflow(s.Clip))
	}))
	ui.Watch(func() bar {
		tk, o := t.Get(), opts()
		checkLoadingAnimation(o.LoadingAnimation, "table")
		config := configure(tk, ComponentTable, ComponentTheme{Color: Primary}, ComponentTheme{Color: o.LoadingColor})
		color := fieldColor(tk, config.Color)
		if bg, ok := slotBackground(s.Of(tk.components[ComponentTable].Slots[Indicator], o.Slots[Indicator])); ok {
			color = bg
		}
		return bar{color: color, motion: tk.motionLevel(), animation: o.LoadingAnimation, rtl: c.Direction() == ui.RightToLeft, pulse: tk.Motion.Pulse}
	}, func(v, _ bar) {
		cur = v
		line.Repaint()
	})
	line.Draw(func(p *ui.Painter, r ui.Rect) {
		v := cur
		start, width, color := float32(0), float32(1), v.color
		switch v.motion {
		case motionFull:
			p.AnimationFrame()
			start, width = loadingSpan(v.animation, float32(phase(p.Now(), loadingCycle)), v.rtl)
		case motionReduced:
			color = color.Alpha(pulseAlpha(p, v.pulse))
		}
		fill := r
		fill.X += start * r.W
		fill.W *= width
		p.Clip(r, 0, func() { p.Fill(fill, color, 0) })
	})
}
