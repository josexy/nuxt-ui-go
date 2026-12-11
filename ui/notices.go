package nui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
)

type BannerOptions struct {
	Title, Description, CloseLabel string
	Color                          Color
	Icon                           *ui.SVG
	// Actions builds once per mounting, with Neutral/XS Button defaults.
	Actions           func(Theme)
	CloseButton       Optional[bool]
	Close             *ButtonOptions
	CloseIcon         *ui.SVG
	OnSelect, OnClose func()
	Decoration
}
type BannerProps interface {
	BannerOptions | func() BannerOptions
}

// Banner is an in-layout notice. A nil opening signal uses instance-local
// visibility. Closing releases actions; app-owned state survives reopening.
func Banner[P BannerProps](t Theme, open *ui.Signal[bool], props P) ui.Element {
	opts := options[BannerOptions](props)
	bound := open != nil
	if open == nil {
		open = ui.NewSignal(true)
	}
	size := ui.Current().Size()
	wide := func() bool { return size.Get().Width >= 1024 }
	slots := func() Slots { return opts().Slots }
	recipe := func(slot Slot) (look, s.Attr) {
		tk, o := t.Get(), opts()
		_, ls := resolve(tk, ComponentBanner, ComponentTheme{Color: Primary}, ComponentTheme{Color: o.Color}, interactive, func(v ComponentTheme, st state) parts {
			bg := tk.color(v.Color)
			if v.Color == Neutral {
				bg = tk.InvertedBackground
			}
			if o.OnSelect != nil && st.hover {
				bg = bg.Alpha(.9)
			}
			padding := float32(16)
			if wide() {
				padding = 32
			} else if size.Get().Width >= 640 {
				padding = 24
			}
			return parts{
				Root:   {Background: Set(bg), Foreground: Set(tk.Inverted), Font: Set(tk.Font), FontSize: Set(tk.text(14)), LineHeight: Set(float32(20.0 / 14))},
				Body:   {PaddingX: Set(tk.spacing(padding)), PaddingY: Set(tk.spacing(6)), Gap: Set(tk.spacing(12))},
				Header: {Gap: Set(tk.spacing(6))}, Leading: {Foreground: Set(tk.Inverted)},
				Label: {Foreground: Set(tk.Inverted), Weight: Set(500)}, Description: {Foreground: Set(tk.Inverted.Alpha(.9))},
				Actions: {Gap: Set(tk.spacing(6))}, Trailing: {}, Close: {},
			}
		})
		var extra s.Attr
		switch slot {
		case Root:
			extra = s.Of(s.Width(s.Fill), s.MinWidth(0), ui.Animate(nil), tk.fadeColors())
		case Body:
			extra = s.Of(s.Width(s.Fill), s.MaxWidth(tk.ContainerWidth), s.MinWidth(0), s.MinHeight(tk.spacing(48)), s.AlignSelf(s.Center), s.Align(s.Center), s.Justify(s.SpaceBetween), s.NoShrink(false))
		case Header:
			extra = s.Of(s.MinWidth(0), s.Align(s.Center))
		case Leading:
			extra = s.Of(s.Width(tk.text(20)), s.Height(tk.text(20)), s.NoShrink(true))
		case Label, Description:
			extra = s.Of(s.SingleLine(true), s.MinWidth(0))
		case Actions:
			extra = s.NoShrink(true)
		case Trailing:
			extra = s.Of(s.NoShrink(true), s.Justify(s.End))
			if wide() {
				extra = s.Of(extra, s.Grow(1), s.NoShrink(false), s.Basis(0))
			}
		}
		return ls[slot], extra
	}
	style := func(slot Slot) s.Attr {
		return partStyle(t, ComponentBanner, slot, slots, func() (look, s.Attr) { return recipe(slot) })
	}
	root := ui.Column().Hidden(func() bool { return !open.Get() }).Style(style(Root))
	root.Children(func() {
		ui.Show(open.Get, func() {
			ui.DynamicOn(func() bool { return opts().OnSelect != nil }, func(selectable bool) {
				var body ui.Element
				if selectable {
					// The native button handles Enter/Space and stops child action bubbling.
					body = ui.ButtonBase().Role(ui.RoleGroup).Label(func() string { return opts().Title }).OnClick(func() {
						if f := ui.Untrack(opts).OnSelect; f != nil {
							f()
						}
					})
				} else {
					body = ui.Row().Role(ui.RoleStatus).Label(func() string { return opts().Title })
				}
				body.Style(style(Body)).Children(func() {
					ui.Box().Hidden(func() bool { return !wide() }).Style(s.Grow(1), s.Basis(0), s.MinWidth(0))
					ui.Row().Style(style(Header)).Children(func() {
						ui.DynamicOn(func() *ui.SVG { return opts().Icon }, func(icon *ui.SVG) {
							if icon != nil {
								ui.Icon(icon).Style(style(Leading))
							}
						})
						ui.Show(func() bool { return opts().Title != "" }, func() { ui.Text(func() string { return opts().Title }).Style(style(Label)) })
						ui.Show(func() bool { return opts().Description != "" }, func() { ui.Text(func() string { return opts().Description }).Style(style(Description)) })
						ui.Show(func() bool { return opts().Actions != nil }, func() {
							actionTheme := t.WithComponent(ComponentButton, ComponentTheme{Color: Neutral, Size: XS})
							ui.Row().Style(style(Actions)).Children(func() { ui.Untrack(opts).Actions(actionTheme) })
						})
					})
					ui.Row().Style(style(Trailing)).Children(func() {
						ui.Show(func() bool { o := opts(); return valueOr(o.CloseButton, bound || o.Close != nil) }, func() {
							closeName := message("dismissBanner")
							closeAttrs := partAttrs(t, ComponentBanner, Close, slots, func() (look, s.Attr) { return recipe(Close) })
							Button(t, "", func() ButtonOptions {
								o := bannerCloseOptions(t.Get(), opts(), closeName())
								o.Slots = mergeSlots(o.Slots, Slots{Root: s.Of(o.Slots[Root], closeAttrs())})
								return o
							}).OnClick(func() {
								if !open.Peek() {
									return
								}
								open.Set(false)
								if f := ui.Untrack(opts).OnClose; f != nil {
									f()
								}
							})
						})
					})
				})
			})
		})
	})
	return root
}

func bannerCloseOptions(t Tokens, o BannerOptions, name string) ButtonOptions {
	close := ButtonOptions{}
	if o.Close != nil {
		close = *o.Close
	}
	if close.Size == SizeDefault {
		close.Size = MD
	}
	if close.Color == ColorDefault {
		close.Color = Neutral
	}
	if close.Variant == VariantDefault {
		close.Variant = Ghost
	}
	if close.AccessibleLabel == "" {
		close.AccessibleLabel = o.CloseLabel
		if close.AccessibleLabel == "" {
			close.AccessibleLabel = name
		}
	}
	if close.Leading == nil {
		close.Leading = o.CloseIcon
		if close.Leading == nil {
			close.Leading = lucide.X()
		}
	}
	close.Square = true
	if close.Color == Neutral && close.Variant == Ghost && !close.Active {
		base := s.Of(s.TextColor(t.Inverted), s.Background(s.Transparent), s.Hover(s.Background(t.Background.Alpha(.1))), s.Pressed(s.Background(t.Background.Alpha(.1))), s.FocusVisible(s.Background(t.Background.Alpha(.1))))
		close.Slots = mergeSlots(Slots{Root: base}, close.Slots)
	}
	return close
}

type ErrorOptions struct {
	Status, Title, Description, RetryLabel string
	Icon                                   *ui.SVG
	OnRetry                                func()
	Clear                                  Optional[bool]
	Retry                                  *ButtonOptions
	// Actions replaces the default retry area and builds once per mounting.
	Actions func(Theme)
	Decoration
}
type ErrorProps interface {
	ErrorOptions | func() ErrorOptions
}

// ErrorView presents an error; Error already names the semantic color.
// Retrying and clearing application state are actions owned by the caller.
func ErrorView[P ErrorProps](t Theme, props P) ui.Element {
	opts := options[ErrorOptions](props)
	size := ui.Current().Size()
	slots := func() Slots { return opts().Slots }
	style := func(slot Slot) s.Attr {
		return partStyle(t, ComponentError, slot, slots, func() (look, s.Attr) {
			tk := t.Get()
			titleSize, titleLine := float32(36), float32(40.0/36)
			if size.Get().Width >= 640 {
				titleSize, titleLine = 48, 1
			}
			_, ls := resolve(tk, ComponentError, ComponentTheme{}, ComponentTheme{}, nil, func(ComponentTheme, state) parts {
				return parts{
					Root:    {PaddingX: Set(tk.spacing(24)), PaddingY: Set(tk.spacing(32)), Font: Set(tk.Font)},
					Leading: {Foreground: Set(tk.Primary)}, StatusSlot: {FontSize: Set(tk.text(16)), LineHeight: Set(float32(24.0 / 16)), Weight: Set(600), Foreground: Set(tk.Primary)},
					Label:       {Foreground: Set(tk.Highlighted), FontSize: Set(tk.text(titleSize)), LineHeight: Set(titleLine), Weight: Set(700)},
					Description: {Foreground: Set(tk.Muted), FontSize: Set(tk.text(18)), LineHeight: Set(float32(28.0 / 18))}, Actions: {Gap: Set(tk.spacing(24))},
				}
			})
			var extra s.Attr
			switch slot {
			case Root:
				extra = s.Of(s.MinWidth(0), s.Align(s.Center), s.Justify(s.Center))
			case Leading:
				extra = s.Of(s.Width(tk.text(40)), s.Height(tk.text(40)), s.NoShrink(true), s.MarginBottom(tk.spacing(16)))
			case Label:
				extra = s.Of(s.MinWidth(0), s.TextAlign(s.Center), s.MarginTop(tk.spacing(8)))
			case Description:
				extra = s.Of(s.MinWidth(0), s.MaxWidth(480), s.TextAlign(s.Center), s.MarginTop(tk.spacing(16)))
			case Actions:
				extra = s.Of(s.MinWidth(0), s.Wrap(true), s.Justify(s.Center), s.MarginTop(tk.spacing(32)))
			}
			return ls[slot], extra
		})
	}
	root := ui.Column().Role(ui.RoleGroup).Label(func() string { return opts().Title }).Style(style(Root))
	root.Children(func() {
		ui.DynamicOn(func() *ui.SVG { return opts().Icon }, func(icon *ui.SVG) {
			if icon != nil {
				ui.Icon(icon).Style(style(Leading))
			}
		})
		ui.Show(func() bool { return opts().Status != "" }, func() { ui.Text(func() string { return opts().Status }).Style(style(StatusSlot)) })
		ui.Show(func() bool { return opts().Title != "" }, func() {
			ui.Text(func() string { return opts().Title }).Role(ui.RoleHeading).Level(2).Style(style(Label))
		})
		ui.Show(func() bool { o := opts(); return o.Description != "" && o.Description != o.Title }, func() { ui.Text(func() string { return opts().Description }).Style(style(Description)) })
		ui.DynamicOn(func() int {
			o := opts()
			if o.Actions != nil {
				return 2
			}
			if o.OnRetry != nil && valueOr(o.Clear, true) {
				return 1
			}
			return 0
		}, func(kind int) {
			if kind == 0 {
				return
			}
			ui.Row().Style(style(Actions)).Children(func() {
				if kind == 2 {
					ui.Untrack(opts).Actions(t)
					return
				}
				retryName := message("tryAgain")
				Button(t, func() string {
					if label := opts().RetryLabel; label != "" {
						return label
					}
					return retryName()
				}, func() ButtonOptions {
					o := ButtonOptions{}
					if r := opts().Retry; r != nil {
						o = *r
					}
					if o.Color == ColorDefault {
						o.Color = Primary
					}
					if o.Variant == VariantDefault {
						o.Variant = Solid
					}
					if o.Size == SizeDefault {
						o.Size = LG
					}
					return o
				}).OnClick(func() {
					if f := ui.Untrack(opts).OnRetry; f != nil {
						f()
					}
				})
			})
		})
	})
	return root
}
