package nui

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
)

// ModalOptions configure a Modal. Header and Footer take no context or theme
// in 1.0: they run as the dialog opens, and close over what they need.
type ModalOptions struct {
	Title, Description, CloseLabel string
	Width, MaxHeight               Optional[float32]
	Dismissible, CloseButton       Optional[bool]
	Transition                     Optional[bool]
	Overlay                        Optional[bool] // Defaults to true; false hides the backdrop, not the modal focus scope.
	Fullscreen                     bool
	Close                          *ButtonOptions
	CloseIcon                      *ui.SVG
	Header, Footer                 func()
	// OnClose runs as the user closes the modal: its close button, Escape or
	// a press outside. OnClosePrevent runs as a modal that is not
	// Dismissible refuses Escape or a press outside.
	OnClose, OnClosePrevent func()
	Decoration
}

// ModalProps is what Modal takes: options, or a function giving them.
type ModalProps interface {
	ModalOptions | func() ModalOptions
}

const dialogMotion = 200 * time.Millisecond

var (
	dialogPop  = ui.Transition{Opacity: true, Pose: true, Animation: ui.Animation{Duration: dialogMotion, Ease: ui.EaseOut}}
	dialogFade = ui.Transition{Opacity: true, Animation: ui.Animation{Duration: dialogMotion, Ease: ui.EaseOut}}
)

// dialogIn is how a dialog's panel comes and goes, the backdrop with it:
// scaling in at Full, as Nuxt's, and fading out without scaling; fading only
// at Reduced; at once at Off or without Transition.
func (t Tokens) dialogIn(transition bool) s.Attr {
	switch {
	case !transition || t.motionLevel() == motionOff:
		return s.Of(s.Enter(), s.Exit())
	case t.motionLevel() == motionReduced:
		return s.Of(ui.Animate(&dialogFade), s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))
	}
	return s.Of(ui.Animate(&dialogPop), s.Enter(s.Opacity(0), s.Scale(.95)), s.Exit(s.Opacity(0)))
}

type modalLook struct {
	backdrop, panel, header, title, description, body, footer s.Attr
}

func resolveModal(t Tokens, o ModalOptions, size ui.Size, sections modalSections) modalLook {
	_, l := resolve(t, ComponentModal, ComponentTheme{}, ComponentTheme{UI: o.UI}, func(ComponentTheme, state) Styles {
		backdrop := t.Elevated.Alpha(.75)
		if !valueOr(o.Overlay, true) {
			backdrop = s.Transparent
		}
		panel := PartStyle{Font: Set(t.Font), FontSize: Set(t.text(14)), LineHeight: Set(float32(20.0 / 14)), Foreground: Set(t.Text),
			Background: Set(t.Background), Radius: Set(t.radius(8)), BorderWidth: Set(float32(1)), BorderColor: Set(t.Border),
			PaddingX: Set(float32(0)), PaddingY: Set(float32(0)), Gap: Set(float32(0)), Shadow: Set(t.Shadow)}
		if o.Fullscreen {
			panel.Radius, panel.BorderWidth = Set(float32(0)), Set(float32(0))
		}
		return Styles{
			Backdrop:    {Background: Set(backdrop)},
			Panel:       panel,
			Header:      {PaddingX: Set(t.spacing(24)), PaddingY: Set(t.spacing(16)), Gap: Set(t.spacing(6))},
			Title:       {Foreground: Set(t.Highlighted), Weight: Set(600), FontSize: Set(t.text(16)), LineHeight: Set(float32(24.0 / 16))},
			Description: {Foreground: Set(t.Muted)},
			Body:        {PaddingX: Set(t.spacing(24)), PaddingY: Set(t.spacing(24)), Gap: Set(t.spacing(16))},
			Footer:      {PaddingX: Set(t.spacing(24)), PaddingY: Set(t.spacing(16)), Gap: Set(t.spacing(6))},
		}
	})
	maximum := size.Height - 64
	if o.MaxHeight.Set {
		maximum = min(maximum, o.MaxHeight.Value)
	}
	width := valueOr(o.Width, 512)
	panel := s.Of(l.attr(Panel), s.Direction(s.Vertical), s.Width(min(width, max(0, size.Width-32))), s.MaxHeight(max(0, maximum)), s.MinWidth(0), s.Overflow(s.Clip))
	if o.Fullscreen {
		maximum = size.Height
		panel = s.Of(panel, s.Width(size.Width), s.Height(size.Height), s.MaxHeight(size.Height))
	}
	// Nuxt's divide-y: a line between the regions that show.
	header := s.Of(l.attr(Header), s.MinWidth(0), s.MinHeight(t.spacing(64)), s.Align(s.Center), s.NoShrink(true))
	if sections.content || sections.footer {
		header = s.Of(header, s.BorderWidth(0, 0, 1, 0), s.BorderColor(t.Border))
	}
	body := s.Of(l.attr(Body), s.MinWidth(0), s.MinHeight(0), s.MaxHeight(max(0, maximum)), s.Shrink(1))
	if o.Fullscreen {
		body = s.Of(body, s.Grow(1))
	}
	footer := s.Of(l.attr(Footer), s.Wrap(true), s.Align(s.Center), s.Justify(s.End), s.NoShrink(true))
	if sections.header || sections.content {
		footer = s.Of(footer, s.BorderWidth(1, 0, 0, 0), s.BorderColor(t.Border))
	}
	return modalLook{
		backdrop: l.attr(Backdrop), panel: panel, header: header,
		title: l.attr(Title), description: l.attr(Description), body: body, footer: footer,
	}
}

// modalSections are the regions a modal shows.
type modalSections struct{ header, content, footer bool }

func (o ModalOptions) sections(content func()) modalSections {
	return modalSections{
		header:  o.Header != nil || o.Title != "" || o.Description != "" || valueOr(o.CloseButton, true),
		content: content != nil,
		footer:  o.Footer != nil,
	}
}

// Modal shows a dialog while open is true. The modal keeps the keyboard and
// gives the focus back as it closes, as MyGo's dialogs do. Escape and a press
// outside set open to false, unless Dismissible is false: then the modal
// refuses, keeping its content and its state, and runs OnClosePrevent.
func Modal[P ModalProps](t Theme, open *ui.Signal[bool], props P, content func()) {
	if open == nil {
		panic("nui: Modal requires an open signal")
	}
	c := ui.Current()
	opts := options[ModalOptions](props)
	// shown is what the dialog shows: the app's open, and the dialog's own
	// dismissal, which this modal accepts or refuses. A refusal sets shown
	// back while the dismissal runs, so the dialog stays as it was.
	shown := ui.NewSignal(open.Peek())
	ui.Watch(open.Get, func(v, _ bool) { shown.Set(v) })
	ui.Watch(shown.Get, func(v, _ bool) {
		if v || !open.Peek() {
			return
		}
		o := opts()
		if o.Dismissible.Set && !o.Dismissible.Value {
			shown.Set(true)
			if o.OnClosePrevent != nil {
				o.OnClosePrevent()
			}
			return
		}
		open.Set(false)
		if o.OnClose != nil {
			o.OnClose()
		}
	})
	ui.DialogBase(shown, func(back, panel ui.Element) {
		first := ui.Untrack(opts)
		size := c.Size()
		look := ui.NewMemoFunc(func() modalLook {
			o := opts()
			return resolveModal(t.Get(), o, size.Get(), o.sections(content))
		}, nil)
		back.Style(first.slot(Backdrop, func() s.Attr { return look.Get().backdrop }))
		panel.Label(func() string { return opts().Title }).
			Description(func() string { return opts().Description }).
			Style(first.slot(Panel, func() s.Attr { return look.Get().panel }), t.Peek().dialogIn(valueOr(first.Transition, true)))
		title := func() string { return opts().Title }
		closeLabel := namedMessage("closeNamed", title)
		ui.Show(func() bool { return opts().sections(content).header }, func() {
			ui.Row().Style(first.slot(Header, func() s.Attr { return look.Get().header })).Children(func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(func() float32 { return t.Get().spacing(4) })).Children(func() {
					ui.DynamicOn(func() bool { return opts().Header != nil }, func(custom bool) {
						if custom {
							ui.Untrack(opts).Header()
							return
						}
						ui.Show(func() bool { return opts().Title != "" }, func() {
							ui.Text(title).Role(ui.RoleHeading).Level(2).Style(first.slot(Title, func() s.Attr { return look.Get().title }))
						})
						ui.Show(func() bool { return opts().Description != "" }, func() {
							ui.Text(func() string { return opts().Description }).Style(first.slot(Description, func() s.Attr { return look.Get().description }))
						})
					})
				})
				ui.Show(func() bool { return valueOr(opts().CloseButton, true) }, func() {
					button := Button(t, "", func() ButtonOptions { return closeOptions(opts(), closeLabel) }).
						OnClick(func() {
							open.Set(false)
							if fn := opts().OnClose; fn != nil {
								fn()
							}
						})
					if a, ok := first.Slots[Close]; ok {
						button.Style(a)
					}
				})
			})
		})
		if content != nil {
			ui.ScrollView().Style(first.slot(Body, func() s.Attr { return look.Get().body })).Children(content)
		}
		ui.Show(func() bool { return opts().Footer != nil }, func() {
			ui.Row().Style(first.slot(Footer, func() s.Attr { return look.Get().footer })).Children(func() {
				ui.Untrack(opts).Footer()
			})
		})
	})
}

// closeOptions are the close button's: Nuxt's neutral ghost X, named after
// the modal in the window's language unless CloseLabel names it.
func closeOptions(o ModalOptions, named func() string) ButtonOptions {
	b := ButtonOptions{}
	if o.Close != nil {
		b = *o.Close
	}
	if b.Size == SizeDefault {
		b.Size = MD
	}
	if b.Color == ColorDefault {
		b.Color = Neutral
	}
	if b.Variant == VariantDefault {
		b.Variant = Ghost
	}
	if o.CloseLabel != "" {
		b.AccessibleLabel = o.CloseLabel
	}
	if b.AccessibleLabel == "" {
		b.AccessibleLabel = named()
	}
	if b.Leading == nil {
		b.Leading = o.CloseIcon
		if b.Leading == nil {
			b.Leading = lucide.X()
		}
	}
	return b
}
