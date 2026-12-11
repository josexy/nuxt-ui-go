package nui

import (
	"fmt"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	plot "github.com/egoist/mygo/ui/chart"
)

type ChartOptions struct {
	Label, Description, EmptyText   string
	XLabel, YLabel                  string
	Kind                            ChartKind
	Curve                           ChartCurve
	Stack                           ChartStackMode
	Height, Width, AspectRatio      float32
	XAxis, YAxis, Tooltip           Optional[bool]
	TooltipOptions                  *TooltipOptions
	Points                          bool
	Colors                          []s.Color
	Thickness                       Optional[float32]
	Legend, InteractiveLegend, Grid Optional[bool]
	FormatX, FormatY                func(float64) string
	FormatTime                      func(time.Time) string
	Animate                         Optional[bool]
	AnimationDuration               time.Duration
	BarPadding                      Optional[float32]
	DonutInnerRadius, SlicePadding  Optional[float64]
	LineWidth, PointSize            Optional[float32]
	OnLegendChange                  func(id string, visible bool)
	OnFocusChange, OnSelect         func(ChartSelection)
	Center                          func(Theme)
	Decoration
}
type ChartProps interface {
	ChartOptions | func() ChartOptions
}
type chartView struct {
	t             Theme
	c             *ui.Context
	state         *ChartState
	opts          func() ChartOptions
	prepared      *ui.Memo[*chartPrepared]
	root, area    ui.Element
	height, width func() float32
	rtl           func() bool
	animation     chartAnimation
}

func Chart[P ChartProps](t Theme, state *ChartState, props P) ui.Element {
	if state == nil || state.revision == nil || state.Selected == nil || state.SelectedSlice == nil {
		panic("nui: initialize ChartState with NewChartState")
	}
	raw := options[ChartOptions](props)
	opts := func() ChartOptions {
		o := raw()
		if o.Kind > ChartDonut || o.Curve > ChartCurveStep || o.Stack > ChartStackCenter {
			panic("nui: invalid chart kind, curve or stack")
		}
		for _, v := range []float32{o.Height, o.Width, o.AspectRatio, valueOr(o.Thickness, float32(24)), valueOr(o.LineWidth, float32(2)), valueOr(o.PointSize, float32(7)), valueOr(o.BarPadding, float32(.25))} {
			if !chartFinite(float64(v)) {
				panic("nui: chart dimensions must be finite")
			}
		}
		for _, v := range []Optional[float64]{o.DonutInnerRadius, o.SlicePadding} {
			if v.Set && !chartFinite(v.Value) {
				panic("nui: chart dimensions must be finite")
			}
		}
		return o
	}
	c := ui.Current()
	direction := *c
	b := &chartView{t: t, c: c, state: state, opts: opts, rtl: func() bool { return direction.Direction() == ui.RightToLeft }}
	b.root = ui.Column().Role(ui.RoleGroup).Style(partStyle(t, ComponentChart, Root, b.slots, func() (look, s.Attr) {
		a := s.Of(s.MinWidth(0), s.Gap(t.Get().spacing(8)))
		if width := opts().Width; width > 0 {
			a = s.Of(a, s.Width(width))
		}
		return look{}, a
	}))
	size := b.root.Size()
	b.width = func() float32 {
		if v := opts().Width; v > 0 {
			return v
		}
		if v := size.Get().Width; v > 0 {
			return v
		}
		return 640
	}
	b.height = func() float32 {
		if v := opts().Height; v > 0 {
			return v
		}
		if v := opts().AspectRatio; v > 0 {
			return b.width() / v
		}
		return 300
	}
	b.prepared = ui.NewMemo(func() *chartPrepared {
		o := opts()
		config := chartConfig{width: int(b.width()), kind: o.Kind, curve: o.Curve, stack: o.Stack, padding: max(0, min(1, valueOr(o.BarPadding, float32(.25)))), pad: max(0, valueOr(o.SlicePadding, .02)), rtl: b.rtl()}
		if o.Kind == ChartDonut {
			outer := chartRadius(ui.Rect{W: b.width(), H: b.height()})
			if outer > 0 {
				config.inner = max(0, 1-float64(max(0, valueOr(o.Thickness, float32(24))))/float64(outer))
			}
			if o.DonutInnerRadius.Set {
				config.inner = max(0, min(.95, o.DonutInnerRadius.Value))
			}
		}
		if o.Kind != ChartBar && o.Kind != ChartArea {
			config.stack = ChartStackNone
		}
		return state.prepareChart(config)
	})
	b.root.Children(func() {
		ui.Show(func() bool { return opts().YLabel != "" && !chartRadial(opts().Kind) && valueOr(opts().YAxis, true) }, func() { ui.Text(func() string { return opts().YLabel }).Style(b.axisStyle(YAxisSlot)) })
		// Plot's axes are physical; mirror positions once and keep its grid LTR.
		ui.Column().Direction(ui.LeftToRight).Style(s.MinWidth(0)).Children(func() {
			plot.Plot(plot.Axes{Ticks: b.ticks, Label: b.tickLabel}, b.buildArea).Style(s.MinWidth(0), s.Width(s.Fill), s.Height(b.height), s.Dynamic(func() s.Attr { return s.Gap(t.Get().spacing(8)) }))
		})
		ui.Show(func() bool { return opts().XLabel != "" && !chartRadial(opts().Kind) && valueOr(opts().XAxis, true) }, func() {
			ui.Text(func() string { return opts().XLabel }).Style(b.axisStyle(XAxisSlot), s.AlignSelf(s.Center))
		})
		ui.Text(b.description).Style(partStyle(t, ComponentChart, Description, b.slots, func() (look, s.Attr) {
			tk := t.Get()
			return look{base: part{Foreground: Set(tk.Text), FontSize: Set(tk.text(12)), LineHeight: Set(float32(4.0 / 3))}}, s.Of(s.Height(tk.text(16)), s.SingleLine(true), s.MinWidth(0), s.NoShrink(true))
		}))
		ui.Show(func() bool {
			state.revision.Get()
			count := len(state.series)
			if chartRadial(opts().Kind) {
				count = len(state.slices)
			}
			return valueOr(opts().Legend, count > 1)
		}, b.legend)
	})
	return b.root
}
func (b *chartView) slots() Slots { return b.opts().Slots }
func (b *chartView) name() string {
	o := b.opts()
	if o.Label != "" {
		return o.Label
	}
	b.state.revision.Get()
	labels := []string{}
	if chartRadial(o.Kind) {
		for _, v := range b.state.slices {
			labels = append(labels, v.Label)
		}
	} else {
		for _, v := range b.state.series {
			labels = append(labels, v.Label)
		}
	}
	if name := strings.Join(labels, ", "); name != "" {
		return name
	}
	return componentMessages().Format(b.c.Locale(), "chart", nil)
}
func (b *chartView) selection() ChartSelection {
	b.state.revision.Get()
	return b.state.chartSelection(b.opts().Kind)
}
func (b *chartView) buildArea(area ui.Element) {
	b.area = area
	area.Label(b.name).Description(func() string { return b.opts().Description }).Role(ui.RoleGroup).Focusable().FocusRing(true).Value(b.description).Style(partStyle(b.t, ComponentChart, Body, b.slots, func() (look, s.Attr) { return look{}, s.Of(s.MinWidth(0), s.MinHeight(0), s.Overflow(s.Clip)) }))
	b.interact()
	ui.Watch(func() struct {
		scene    *chartScene
		moving   bool
		duration time.Duration
	} {
		o := b.opts()
		d := o.AnimationDuration
		if d <= 0 {
			d = 350 * time.Millisecond
		}
		return struct {
			scene    *chartScene
			moving   bool
			duration time.Duration
		}{b.prepared.Get().scene, b.t.Get().moves() && valueOr(o.Animate, true), d}
	}, func(v, _ struct {
		scene    *chartScene
		moving   bool
		duration time.Duration
	}) {
		b.animation.set(v.scene, b.c.Now(), v.duration, v.moving)
		area.Repaint()
	})
	// Draw reads snapshots. This watch follows the inputs whose changes require
	// a paint; the painter itself never changes signals or builds elements.
	ui.WatchFunc(func() struct {
		theme     Tokens
		options   ChartOptions
		selection ChartSelection
	} {
		return struct {
			theme     Tokens
			options   ChartOptions
			selection ChartSelection
		}{b.t.Get(), b.opts(), b.selection()}
	}, func(_, _ struct {
		theme     Tokens
		options   ChartOptions
		selection ChartSelection
	}) {
		area.Repaint()
	}, nil)
	ui.OnCleanup(func() { b.animation = chartAnimation{} })
	area.Draw(b.draw)
	ui.Watch(func() struct {
		prepared  *chartPrepared
		selection ChartSelection
		index     int
		slice     string
	} {
		return struct {
			prepared  *chartPrepared
			selection ChartSelection
			index     int
			slice     string
		}{b.prepared.Get(), b.selection(), b.state.Selected.Get(), b.state.SelectedSlice.Get()}
	}, func(v, _ struct {
		prepared  *chartPrepared
		selection ChartSelection
		index     int
		slice     string
	}) {
		if v.prepared.scene.empty {
			b.state.Selected.Set(-1)
			b.state.SelectedSlice.Set("")
			return
		}
		if chartRadial(v.prepared.scene.config.kind) {
			visible := slices.ContainsFunc(v.prepared.scene.wedges, func(w chartWedge) bool { return w.id == v.slice })
			if !visible && v.slice != "" {
				b.state.SelectedSlice.Set("")
			}
		} else if v.selection.Index < 0 && v.index != -1 {
			b.state.Selected.Set(-1)
		}
	})
	ui.Show(func() bool { return b.prepared.Get().scene.empty }, func() {
		statusText(func() string {
			if v := b.opts().EmptyText; v != "" {
				return v
			}
			return componentMessages().Format(b.c.Locale(), "noChartData", nil)
		}).Style(partStyle(b.t, ComponentChart, EmptySlot, b.slots, func() (look, s.Attr) {
			return look{base: part{Foreground: Set(b.t.Get().Muted)}}, s.Of(s.Position(s.Absolute), s.Left(0), s.Top(8))
		}))
	})
	Tooltip(b.t, area, b.description, func() TooltipOptions {
		o := b.opts()
		var tip TooltipOptions
		if o.TooltipOptions != nil {
			tip = *o.TooltipOptions
		}
		tip.Disabled = tip.Disabled || !valueOr(o.Tooltip, true) || b.description() == ""
		return tip
	})
	ui.Show(func() bool { return b.opts().Center != nil }, func() {
		ui.Column().IgnoreInput(true).Style(partStyle(b.t, ComponentChart, CenterSlot, b.slots, func() (look, s.Attr) {
			return look{}, s.Of(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0), s.Align(s.Center), s.Justify(s.Center))
		})).Children(func() { ui.Untrack(b.opts).Center(b.t) })
	})
}
func (b *chartView) draw(painter *ui.Painter, r ui.Rect) {
	p, o, tk := b.prepared.Peek(), ui.Untrack(b.opts), b.t.Peek()
	if !chartRadial(o.Kind) && !p.scene.empty && valueOr(o.Grid, true) {
		for _, tick := range p.y.Ticks(4) {
			painter.Fill(lineRect(ui.Rect{X: r.X, Y: plot.Y(r, tick.At) - .5, W: r.W, H: 1}, painter.Scale(), false, true, 0), tk.BorderMuted, 0)
		}
	}
	layers, active := b.animation.layers(painter.Now())
	for _, layer := range layers {
		drawChartScene(painter, r, tk, layer.scene, layer.alpha, b.state.SelectedSlice.Peek(), max(0, valueOr(o.LineWidth, float32(2))), max(0, valueOr(o.PointSize, float32(7))), o.Points, o.Colors)
	}
	if active {
		painter.AnimationFrame()
	}
	i := b.state.Selected.Peek()
	if !chartRadial(o.Kind) && !p.scene.empty && i >= 0 && i < len(p.positions) {
		x := p.positions[i]
		if p.scene.config.rtl {
			x = 1 - x
		}
		painter.Fill(lineRect(ui.Rect{X: plot.X(r, x) - .5, Y: r.Y, W: 1, H: r.H}, painter.Scale(), true, true, 0), tk.Muted, 0)
		for j, ys := range p.highs {
			if chartFinite(float64(ys[i])) {
				index := p.indices[j]
				painter.Fill(ui.Rect{X: plot.X(r, x) - 3.5, Y: plot.Y(r, ys[i]) - 3.5, W: 7, H: 7}, chartColorWithPalette(tk, b.state.series[index].Color, index, o.Colors), 4)
			}
		}
	}
}
func (b *chartView) axisStyle(slot Slot) s.Attr {
	return partStyle(b.t, ComponentChart, slot, b.slots, func() (look, s.Attr) {
		tk := b.t.Get()
		return look{base: part{Foreground: Set(tk.Muted), FontSize: Set(tk.text(12))}}, s.MinWidth(0)
	})
}
func (b *chartView) ticks(side plot.Side) []plot.Tick {
	p, o := b.prepared.Get(), b.opts()
	if p.scene.empty || chartRadial(o.Kind) {
		return nil
	}
	if side == plot.Bottom && valueOr(o.XAxis, true) {
		ticks := b.state.chartTicks(p, o, max(2, min(8, int(b.width()/b.t.Get().text(90)))))
		if b.rtl() {
			for i := range ticks {
				ticks[i].At = 1 - ticks[i].At
			}
		}
		return ticks
	}
	if valueOr(o.YAxis, true) && ((side == plot.Left && !b.rtl()) || (side == plot.Right && b.rtl())) {
		y := p.y
		y.Format = o.FormatY
		if y.Format == nil && p.scene.config.stack == ChartStackNormalized {
			y.Format = func(v float64) string { return fmt.Sprintf("%.0f%%", v*100) }
		}
		return y.Ticks(4)
	}
	return nil
}
func (b *chartView) tickLabel(side plot.Side, tick plot.Tick) {
	slot := YAxisSlot
	if side == plot.Bottom {
		slot = XAxisSlot
	}
	label := ui.Text(tick.Label).Style(b.axisStyle(slot), s.NoWrap(true))
	if ui.Untrack(b.rtl) {
		label.Direction(ui.RightToLeft)
	}
	if side == plot.Bottom {
		label.Style(s.SingleLine(true), s.NoShrink(true), s.Dynamic(func() s.Attr {
			count := max(2, min(8, int(b.width()/b.t.Get().text(90))))
			return s.MaxWidth(max(b.t.Get().text(20), b.width()/float32(count)-b.t.Get().spacing(8)))
		}))
		if tick.At < .05 {
			label.Style(s.AlignSelf(s.Start))
		}
		if tick.At > .95 {
			label.Style(s.AlignSelf(s.End))
		}
	}
}
func (state *ChartState) chartTicks(p *chartPrepared, o ChartOptions, count int) []plot.Tick {
	var ticks []plot.Tick
	switch state.axis {
	case chartCategory:
		step := max(1, (len(state.categories)+max(1, count)-1)/max(1, count))
		for i := 0; i < len(state.categories); i += step {
			ticks = append(ticks, plot.Tick{At: p.band.At(i), Value: float64(i), Label: state.categories[i]})
		}
	case chartTime:
		x := p.time
		x.Format = o.FormatTime
		ticks = x.Ticks(count)
	default:
		x := p.x
		x.Format = o.FormatX
		ticks = x.Ticks(count)
	}
	step := max(1, (len(ticks)+max(1, count)-1)/max(1, count))
	if step == 1 {
		return ticks
	}
	sparse := make([]plot.Tick, 0, count)
	for i := 0; i < len(ticks); i += step {
		sparse = append(sparse, ticks[i])
	}
	return sparse
}
func (b *chartView) description() string {
	p, o, state := b.prepared.Get(), b.opts(), b.state
	if chartRadial(o.Kind) {
		id := state.SelectedSlice.Get()
		total := 0.0
		var chosen *ChartSlice
		for _, w := range p.scene.wedges {
			v := &state.slices[w.index]
			total += v.Value
			if w.id == id {
				chosen = v
			}
		}
		if chosen == nil || total <= 0 {
			return ""
		}
		value := fmt.Sprintf("%.3g", chosen.Value)
		if o.FormatY != nil {
			value = o.FormatY(chosen.Value)
		}
		return fmt.Sprintf("%s: %s (%.1f%%)", chosen.Label, value, chosen.Value/total*100)
	}
	i := state.Selected.Get()
	if i < 0 || i >= len(state.x) || p.scene.empty {
		return ""
	}
	x := fmt.Sprintf("%g", state.x[i])
	if o.FormatX != nil {
		x = o.FormatX(state.x[i])
	}
	if state.axis == chartCategory {
		x = state.categories[i]
	}
	if state.axis == chartTime {
		x = state.times[i].Format("2006-01-02 15:04:05")
		if o.FormatTime != nil {
			x = o.FormatTime(state.times[i])
		}
	}
	parts := []string{x}
	for _, index := range p.indices {
		series := state.series[index]
		v := series.Values[i]
		value := fmt.Sprintf("%.3g", v)
		if o.FormatY != nil {
			value = o.FormatY(v)
		}
		if !chartFinite(v) {
			value = componentMessages().Format(b.c.Locale(), "missingValue", nil)
		}
		parts = append(parts, series.Label+": "+value)
	}
	return strings.Join(parts, " · ")
}

type chartLegendItem struct {
	id, label string
	color     Color
	index     int
	visible   bool
}

func (b *chartView) legend() {
	items := ui.NewMemoFunc(func() []chartLegendItem {
		b.state.revision.Get()
		out := []chartLegendItem{}
		if chartRadial(b.opts().Kind) {
			for i, v := range b.state.slices {
				out = append(out, chartLegendItem{v.ID, v.Label, v.Color, i, !b.state.hiddenSlices[v.ID]})
			}
		} else {
			for i, v := range b.state.series {
				out = append(out, chartLegendItem{v.ID, v.Label, v.Color, i, !b.state.hidden[v.ID]})
			}
		}
		return out
	}, slices.Equal[[]chartLegendItem])
	ids := ui.NewMemoFunc(func() []string {
		list := items.Get()
		ids := make([]string, len(list))
		for i, v := range list {
			ids[i] = v.id
		}
		return ids
	}, slices.Equal[[]string])
	ui.Row().Style(partStyle(b.t, ComponentChart, List, b.slots, func() (look, s.Attr) {
		return look{base: part{Gap: Set(b.t.Get().spacing(16))}}, s.Of(s.Wrap(true), s.Justify(s.Center), s.MinWidth(0))
	})).Children(func() {
		ui.DynamicOn(func() bool { return valueOr(b.opts().InteractiveLegend, true) }, func(interactive bool) {
			ui.For(ids, func(id string) string { return id }, func(id string) {
				item := func() chartLegendItem {
					for _, v := range items.Get() {
						if v.id == id {
							return v
						}
					}
					return chartLegendItem{id: id}
				}
				var row ui.Element
				if interactive {
					row = ui.ButtonBase().Role(ui.RoleCheckBox).Checked(func() bool { return item().visible }).Label(func() string { return item().label }).FocusRing(true).OnClick(func() {
						it := ui.Untrack(item)
						visible := !it.visible
						o := ui.Untrack(b.opts)
						changed := false
						if chartRadial(o.Kind) {
							changed = b.state.SetSliceVisible(id, visible)
						} else {
							changed = b.state.SetSeriesVisible(id, visible)
						}
						if changed && o.OnLegendChange != nil {
							o.OnLegendChange(id, visible)
						}
					})
				} else {
					row = ui.Row()
				}
				row.Style(partStyle(b.t, ComponentChart, Item, b.slots, func() (look, s.Attr) {
					tk := b.t.Get()
					fg := tk.Muted
					if !item().visible {
						fg = tk.Dimmed
					}
					return look{base: part{PaddingX: Set(tk.spacing(6)), PaddingY: Set(tk.spacing(4)), Radius: Set(tk.radius(4)), Foreground: Set(fg)}}, s.Of(s.Direction(s.Horizontal), s.Gap(tk.spacing(6)), s.Align(s.Center))
				}))
				row.Children(func() {
					ui.Box().Style(partStyle(b.t, ComponentChart, Indicator, b.slots, func() (look, s.Attr) {
						tk, it := b.t.Get(), item()
						alpha := float32(1)
						if !it.visible {
							alpha = .25
						}
						return look{base: part{Background: Set(chartColorWithPalette(tk, it.color, it.index, b.opts().Colors)), Radius: Set(tk.radius(4))}}, s.Of(s.Width(tk.spacing(8)), s.Height(tk.spacing(8)), s.Opacity(alpha))
					}))
					ui.Text(func() string { return item().label }).Style(partStyle(b.t, ComponentChart, Label, b.slots, func() (look, s.Attr) {
						tk := b.t.Get()
						fg := tk.Muted
						if !item().visible {
							fg = tk.Dimmed
						}
						return look{base: part{Foreground: Set(fg), FontSize: Set(tk.text(12))}}, s.Attr{}
					}))
				})
			})
		})
	})
}
