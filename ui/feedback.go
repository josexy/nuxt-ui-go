package nui

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
)

type AlertOptions struct {
	Title, Description string
	Color              Color
	Variant            Variant
	Icon               *ui.SVG
	Avatar             *AvatarOptions // Takes precedence over Icon; defaults to 44 DIP.
	// Actions runs once, each time the actions are made: as they appear.
	Actions     func()
	Orientation Optional[Orientation] // Defaults to Vertical.
	// OnClose runs once for each activation of the close button. The alert
	// does not hide itself: the app stops showing it.
	OnClose   func()
	Close     *ButtonOptions // A non-nil value also displays the close button without OnClose.
	CloseIcon *ui.SVG
	Decoration
}

// AlertProps is what Alert takes for its options: options set once, or a
// function giving them.
type AlertProps interface {
	AlertOptions | func() AlertOptions
}

// alertLook is an alert's look for some tokens and options.
type alertLook struct {
	root, body, label, description, actions, leading, trailing look
	// foreground is the root's text color, which the close button takes;
	// gap and actionsGap separate the body, the actions and the close
	// button; icon and avatar are the leading part's default sizes.
	foreground                    s.Color
	gap, actionsGap, icon, avatar float32
}

// Alert shows a callout: an icon or avatar, a title and description,
// actions and a close button. It is a status named by its title, which
// reads its text when it changes. Its parts keep their elements as the
// options change, so the actions keep their focus and drafts.
func Alert[P AlertProps](t Theme, props P) ui.Element {
	opts := options[AlertOptions](props)
	lk := ui.NewMemoFunc(func() alertLook {
		tk, o := t.Get(), opts()
		_, ls := resolve(tk, ComponentAlert, ComponentTheme{Color: Primary, Variant: Solid}, ComponentTheme{Color: o.Color, Variant: o.Variant}, nil, func(v ComponentTheme, _ state) parts {
			if v.Variant > Subtle {
				panic("nui: Alert supports solid, outline, soft and subtle")
			}
			root := appearance(tk, v.Color, v.Variant, state{})
			// Alert's recipe differs from Button's for outline rings and
			// neutral surfaces.
			if v.Variant == Outline && v.Color != Neutral {
				root.BorderColor = Set(tk.color(v.Color).Alpha(.25))
			}
			if v.Color == Neutral && v.Variant != Solid {
				root.Foreground = Set(tk.Highlighted)
				if v.Variant == Soft || v.Variant == Subtle {
					root.Background = Set(tk.Elevated.Alpha(.5))
				}
				if v.Variant == Outline {
					root.BorderColor = Set(tk.Border)
				}
			}
			root.Radius = Set(tk.radius(8))
			root.PaddingX, root.PaddingY = Set(tk.spacing(16)), Set(tk.spacing(16))
			root.Gap = Set(tk.spacing(10))
			root.FontSize = Set(tk.text(14))
			root.LineHeight = Set(float32(20.0 / 14))
			return parts{Root: root, Body: {Gap: Set(tk.spacing(4))}, Label: {Weight: Set(500)}, Description: {Opacity: Set(float32(.9))},
				Actions: {Gap: Set(tk.spacing(6))}, Leading: {}, Trailing: {}}
		})
		root := ls[Root].base
		return alertLook{root: ls[Root], body: ls[Body], label: ls[Label], description: ls[Description], actions: ls[Actions], leading: ls[Leading], trailing: ls[Trailing],
			foreground: root.Foreground.Value, gap: root.Gap.Value, actionsGap: ls[Actions].base.Gap.Value, icon: tk.text(20), avatar: tk.text(44)}
	}, nil)
	slots := func() Slots { return opts().Slots }
	style := func(slot Slot, l func(alertLook) look, extra func() s.Attr) s.Attr {
		return partStyle(t, ComponentAlert, slot, slots, func() (look, s.Attr) {
			var x s.Attr
			if extra != nil {
				x = extra()
			}
			return l(lk.Get()), x
		})
	}
	stacked := func() bool { return vertical(valueOr(opts().Orientation, Vertical)) }
	hasActions := func() bool { return opts().Actions != nil }
	closable := func() bool { o := opts(); return o.OnClose != nil || o.Close != nil }
	align := func() s.Alignment {
		if stacked() {
			return s.Start
		}
		return s.Center
	}
	closeName := namedMessage("dismissNamed", func() string { return opts().Title })
	e := ui.Row().Role(ui.RoleStatus).Label(func() string { return opts().Title }).
		Style(style(Root, func(l alertLook) look { return l.root }, func() s.Attr {
			return s.Of(s.Width(s.Fill), s.MinWidth(0), s.Align(align()), s.Overflow(s.Clip))
		}))
	e.Children(func() {
		ui.DynamicOn(func() iconPart {
			o := opts()
			if o.Avatar != nil {
				return iconPart{avatar: true}
			}
			return iconPart{icon: o.Icon}
		}, func(p iconPart) {
			switch {
			case p.avatar:
				avatar(t, avatarIn(func() *AvatarOptions { return opts().Avatar }), func() (float32, bool) { return lk.Get().avatar, true }, false,
					partAttrs(t, ComponentAlert, Leading, slots, func() (look, s.Attr) { return lk.Get().leading, s.Attr{} }))
			case p.icon != nil:
				// An icon centres itself across a row: align it as the row does.
				ui.Icon(p.icon).Style(style(Leading, func(l alertLook) look { return l.leading }, func() s.Attr {
					n := lk.Get().icon
					return s.Of(s.Width(n), s.Height(n), s.NoShrink(true), s.AlignSelf(align()))
				}))
			}
		})
		// The body, the actions and the close button are cells of one grid
		// in both orientations: a change of orientation moves them, keeping
		// the actions' focus and drafts.
		ui.Box().Style(s.Dynamic(func() s.Attr {
			tracks := []s.Track{s.Fr(1)}
			if !stacked() && hasActions() {
				tracks = append(tracks, s.FitContent())
			}
			if closable() {
				tracks = append(tracks, s.FitContent())
			}
			return s.Of(s.Grow(1), s.MinWidth(0), s.Columns(s.Tracks(tracks...)), s.Align(align()))
		})).Children(func() {
			ui.Column().Style(style(Body, func(l alertLook) look { return l.body }, func() s.Attr {
				return s.Of(s.MinWidth(0), s.ColumnStart(1), s.RowStart(1))
			})).Children(func() {
				ui.Show(func() bool { return opts().Title != "" }, func() {
					ui.Text(func() string { return opts().Title }).Style(style(Label, func(l alertLook) look { return l.label }, nil))
				})
				ui.Show(func() bool { return opts().Description != "" }, func() {
					ui.Text(func() string { return opts().Description }).Style(style(Description, func(l alertLook) look { return l.description }, nil))
				})
			})
			ui.Show(hasActions, func() {
				ui.Row().Style(style(Actions, func(l alertLook) look { return l.actions }, func() s.Attr {
					if stacked() {
						return s.Of(s.MinWidth(0), s.Wrap(true), s.ColumnStart(1), s.RowStart(2), s.Align(s.Start), s.MarginTop(t.Get().spacing(10)))
					}
					return s.Of(s.MinWidth(0), s.Wrap(true), s.ColumnStart(2), s.RowStart(1), s.Align(s.Center), s.MarginStart(lk.Get().gap))
				})).Children(ui.Untrack(opts).Actions)
			})
			ui.Show(closable, func() {
				Button(t, "", func() ButtonOptions { return alertClose(opts(), lk.Get().foreground, closeName()) }).
					OnClick(func() {
						if f := ui.Untrack(opts).OnClose; f != nil {
							f()
						}
					}).
					Style(style(Trailing, func(l alertLook) look { return l.trailing }, func() s.Attr {
						l, column, span, gap := lk.Get(), 2, 1, lk.Get().gap
						if !stacked() && hasActions() {
							column, gap = 3, l.actionsGap
						} else if stacked() && hasActions() {
							span = 2
						}
						return s.Of(s.ColumnStart(column), s.RowStart(1), s.RowSpan(span), s.JustifySelf(s.Start), s.MarginStart(gap))
					}))
			})
		})
	})
	return e
}

// alertClose is the close button's options: the app's Close, with nui's
// defaults where it leaves them, and, for a neutral link, the alert's text
// color, as Nuxt's close button takes it.
func alertClose(o AlertOptions, foreground s.Color, name string) ButtonOptions {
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
		close.Variant = LinkVariant
	}
	if close.AccessibleLabel == "" {
		close.AccessibleLabel = name
	}
	if close.Leading == nil {
		close.Leading = o.CloseIcon
		if close.Leading == nil {
			close.Leading = lucide.X()
		}
	}
	base := s.Of(s.PaddingX(0), s.PaddingY(0))
	own := close.Slots[Root]
	colored := own != (s.Attr{}) && constant(own) && s.Resolve(own).TextColor().IsSet()
	if close.Color == Neutral && close.Variant == LinkVariant && !close.Active && !colored {
		dim := foreground.Alpha(.75)
		base = s.Of(base, s.TextColor(foreground), s.Hover(s.TextColor(dim)), s.Pressed(s.TextColor(dim)))
	}
	close.Slots = overSlots(close.Slots, nil)
	close.Slots[Root] = s.Of(base, own)
	return close
}

type EmptyOptions struct {
	Title, Description string
	Icon               *ui.SVG
	Avatar             *AvatarOptions
	Size               Size
	Variant            Variant
	Loading            bool
	LoadingIcon        *ui.SVG
	// Header replaces the whole default header, Leading only its avatar or
	// icon, and Body the actions. Each of these, Actions and Footer runs
	// once, each time its part is made: as it appears.
	Header, Leading func()
	Body            func()
	Actions, Footer func()
	Decoration
}

// EmptyProps is what Empty takes for its options: options set once, or a
// function giving them.
type EmptyProps interface {
	EmptyOptions | func() EmptyOptions
}

// emptyLook is an empty state's look for some tokens, options and window
// width.
type emptyLook struct {
	root, header, leading, label, description, body, actions, footer look
	// avatar is the default diameter of the avatar.
	avatar float32
}

// emptyLeading is what an empty state's header shows above its title: the
// app's Leading, an avatar, or nothing.
type emptyLeading struct{ custom, avatar bool }

// Empty shows an empty state: an avatar or icon, a title and description,
// actions and a footer. Its padding follows the window's width. Its header,
// body and footer come and go apart, each keeping the others' focus.
func Empty[P EmptyProps](t Theme, props P) ui.Element {
	opts := options[EmptyOptions](props)
	pad := widthStep([]float32{640, 1024}, []float32{16, 24, 32})
	lk := ui.NewMemoFunc(func() emptyLook {
		tk, o, padding := t.Get(), opts(), pad.Get()
		config, ls := resolve(tk, ComponentEmpty, ComponentTheme{Variant: Outline, Size: MD}, ComponentTheme{Variant: o.Variant, Size: o.Size}, nil, func(v ComponentTheme, _ state) parts {
			root := surface(tk, v.Variant)
			root.PaddingX, root.PaddingY = Set(tk.spacing(padding)), Set(tk.spacing(padding))
			root.Gap = Set(tk.spacing(16))
			fg, muted := tk.Highlighted, tk.Muted
			switch v.Variant {
			case Solid:
				fg, muted = tk.Inverted, tk.Dimmed
			case Soft, Subtle:
				muted = tk.Toned
			case None:
				root.Background, root.BorderWidth = Set(s.Transparent), Set(float32(0))
			}
			i := sizeIndex(v.Size)
			return parts{Root: root, Header: {Gap: Set(tk.spacing(8))}, Leading: {}, Body: {Gap: Set(tk.spacing(16))}, Actions: {Gap: Set(tk.spacing(8))}, Footer: {Gap: Set(tk.spacing(8))},
				Label:       {Foreground: Set(fg), FontSize: Set(tk.text([5]float32{14, 14, 16, 16, 18}[i])), Weight: Set(500)},
				Description: {Foreground: Set(muted), FontSize: Set(tk.text([5]float32{12, 12, 14, 14, 16}[i]))}}
		})
		return emptyLook{root: ls[Root], header: ls[Header], leading: ls[Leading], label: ls[Label], description: ls[Description], body: ls[Body], actions: ls[Actions], footer: ls[Footer],
			avatar: tk.text([5]float32{32, 36, 40, 44, 48}[sizeIndex(config.Size)])}
	}, nil)
	slots := func() Slots { return opts().Slots }
	style := func(slot Slot, l func(emptyLook) look, extra s.Attr) s.Attr {
		return partStyle(t, ComponentEmpty, slot, slots, func() (look, s.Attr) { return l(lk.Get()), extra })
	}
	// The avatar shows the icon, or the loading icon turning, and takes the
	// empty state's Leading slot over its own.
	avatarOpts := ui.NewMemoFunc(func() AvatarOptions {
		tk, o := t.Get(), opts()
		av := AvatarOptions{}
		if o.Avatar != nil {
			av = *o.Avatar
		}
		if av.Icon == nil {
			av.Icon = o.Icon
			if o.Loading {
				av.Icon = o.LoadingIcon
				if av.Icon == nil {
					av.Icon = lucide.LoaderCircle()
				}
				if tk.fades() {
					av.spin = max(tk.Motion.Spin, 0)
				}
			}
		}
		if leading := s.Of(tk.components[ComponentEmpty].Slots[Leading], o.Slots[Leading]); leading != (s.Attr{}) {
			av.Slots = overSlots(av.Slots, Slots{Leading: leading})
		}
		return av
	}, nil)
	hasHeader := func() bool {
		o := opts()
		return o.Header != nil || o.Leading != nil || o.Avatar != nil || o.Loading || o.Icon != nil || o.Title != "" || o.Description != ""
	}
	narrow := s.Of(s.MinWidth(0), s.MaxWidth(384), s.Align(s.Center))
	e := ui.Column().Style(style(Root, func(l emptyLook) look { return l.root }, s.Of(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Justify(s.Center))))
	e.Children(func() {
		ui.Show(hasHeader, func() {
			ui.Column().Style(style(Header, func(l emptyLook) look { return l.header }, narrow)).Children(func() {
				ui.DynamicOn(func() bool { return opts().Header != nil }, func(custom bool) {
					if custom {
						// A custom header owns its leading content, title and
						// description.
						ui.Untrack(opts).Header()
						return
					}
					ui.DynamicOn(func() emptyLeading {
						o := opts()
						return emptyLeading{custom: o.Leading != nil, avatar: o.Avatar != nil || o.Loading || o.Icon != nil}
					}, func(k emptyLeading) {
						switch {
						case k.custom:
							ui.Column().Style(style(Leading, func(l emptyLook) look { return l.leading }, s.Align(s.Center))).Children(ui.Untrack(opts).Leading)
						case k.avatar:
							ui.Box().Style(s.Dynamic(func() s.Attr { return s.MarginBottom(t.Get().spacing(8)) })).Children(func() {
								avatar(t, avatarOpts.Get, func() (float32, bool) { return lk.Get().avatar, true }, false, nil)
							})
						}
					})
					ui.Show(func() bool { return opts().Title != "" }, func() {
						ui.Text(func() string { return opts().Title }).Role(ui.RoleHeading).Level(2).
							Style(style(Label, func(l emptyLook) look { return l.label }, s.TextAlign(s.Center)))
					})
					ui.Show(func() bool { return opts().Description != "" }, func() {
						ui.Text(func() string { return opts().Description }).
							Style(style(Description, func(l emptyLook) look { return l.description }, s.TextAlign(s.Center)))
					})
				})
			})
		})
		ui.Show(func() bool { o := opts(); return o.Body != nil || o.Actions != nil }, func() {
			ui.Column().Style(style(Body, func(l emptyLook) look { return l.body }, narrow)).Children(func() {
				ui.DynamicOn(func() bool { return opts().Body != nil }, func(custom bool) {
					if custom {
						ui.Untrack(opts).Body()
						return
					}
					ui.Row().Style(style(Actions, func(l emptyLook) look { return l.actions }, s.Of(s.Wrap(true), s.Justify(s.Center)))).
						Children(ui.Untrack(opts).Actions)
				})
			})
		})
		ui.Show(func() bool { return opts().Footer != nil }, func() {
			ui.Column().Style(style(Footer, func(l emptyLook) look { return l.footer }, narrow)).Children(ui.Untrack(opts).Footer)
		})
	})
	return e
}

type SkeletonOptions struct {
	Width, Height Optional[float32] // Default to 160 DIP and a line of 16 DIP text.
	Animate       Optional[bool]
	Decoration
}

// SkeletonProps is what Skeleton takes for its options: options set once,
// or a function giving them.
type SkeletonProps interface {
	SkeletonOptions | func() SkeletonOptions
}

// pulseEase is Tailwind's animate-pulse curve.
var pulseEase = ui.CubicBezier(.4, 0, .6, 1)

// pulseFrames are Nuxt's animate-pulse over period: its opacity from 1
// down to .5 and back.
func pulseFrames(period time.Duration) []ui.Keyframe {
	return []ui.Keyframe{{Value: 1}, {At: period / 2, Value: .5, Ease: pulseEase}, {At: period, Value: 1, Ease: pulseEase}}
}

// Skeleton is a loading placeholder, a status named "Loading…". It pulses
// its opacity once per Motion.Pulse, at paint, unless motion is off or
// Animate is false.
func Skeleton[P SkeletonProps](t Theme, props P) ui.Element {
	opts := options[SkeletonOptions](props)
	period := func() time.Duration {
		tk := t.Get()
		if !tk.fades() || !valueOr(opts().Animate, true) {
			return 0
		}
		if tk.Motion.Pulse <= 0 {
			return time.Second
		}
		return tk.Motion.Pulse
	}
	pulsing := ui.KeyframeOptions{Repeat: ui.RepeatForever, NonMotion: true}
	first := ui.Untrack(period)
	pulse := ui.NewAnimated(1, ui.Animation{})
	if first > 0 {
		pulse = ui.Keyframes(pulseFrames(first), pulsing)
	}
	if follows(t, props) {
		started := false
		ui.Watch(period, func(p, _ time.Duration) {
			if !started {
				started = true // the pulse already shows the first period
				return
			}
			if p == 0 {
				pulse.Stop()
				pulse.Jump(1)
				return
			}
			pulse.Play(pulseFrames(p), pulsing)
		})
	}
	slots := func() Slots { return opts().Slots }
	return ui.Box().Role(ui.RoleStatus).Label(message("loading")).
		Style(partStyle(t, ComponentSkeleton, Root, slots, func() (look, s.Attr) {
			tk, o := t.Get(), opts()
			return look{base: part{Radius: Set(tk.Radius), Background: Set(tk.Elevated)}},
				s.Of(s.Width(valueOr(o.Width, 160)), s.Height(valueOr(o.Height, tk.text(16))), s.NoShrink(true))
		})).
		Style(ui.LiveOpacity(pulse))
}

// LoadingAnimation is how an indeterminate bar moves, as Nuxt UI's Progress
// animation presets: Progress's indicator and Table's loading bar.
type LoadingAnimation uint8

const (
	// LoadingCarousel slides a half-length indicator from the start to the end.
	LoadingCarousel LoadingAnimation = iota
	// LoadingCarouselInverse slides it from the end to the start.
	LoadingCarouselInverse
	// LoadingSwing swings it to the end and back.
	LoadingSwing
	// LoadingElastic grows it from the middle to the whole track and back.
	LoadingElastic
)

// loadingCycle is how long a LoadingAnimation takes to play once.
const loadingCycle = 2 * time.Second

func checkLoadingAnimation(a LoadingAnimation, component string) {
	if a > LoadingElastic {
		panic("nui: invalid " + component + " loading animation")
	}
}

// loadingSpan returns where an indeterminate indicator starts and how long it
// is, as fractions of its track, at phase (0 to 1) of its cycle. mirror runs
// the carousels from the other end, as they do right to left; the swing and
// the elastic look the same either way.
func loadingSpan(a LoadingAnimation, phase float32, mirror bool) (start, length float32) {
	start, length = 0, .5
	switch a {
	case LoadingCarousel, LoadingCarouselInverse:
		start = 1.5*phase - .5
		if a == LoadingCarouselInverse {
			start = .5 - start
		}
		if mirror {
			start = 1 - start - length
		}
	case LoadingSwing, LoadingElastic:
		x := float32(1 - math.Abs(float64(2*phase-1)))
		x = x * x * (3 - 2*x)
		if a == LoadingSwing {
			start = -.125 + .75*x
		} else {
			length = .5 + .5*x
			start = (1 - length) / 2
		}
	}
	return start, length
}

func phase(now time.Time, period time.Duration) float64 {
	if period <= 0 {
		period = time.Second
	}
	return float64(now.UnixNano()%int64(period)) / float64(period)
}

// pulseAlpha returns the opacity of Nuxt's animate-pulse, from 1 down to .5
// and back once per period, and asks to be painted again. A pulse this slow
// looks as smooth at 30 frames a second, which spares displays refreshing at
// 120 Hz three of every four.
func pulseAlpha(p *ui.Painter, period time.Duration) float32 {
	p.AnimationFrameRate(30)
	return .5 + .5*float32((1+math.Cos(2*math.Pi*phase(p.Now(), period)))/2)
}

func finite(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return v
}

func progressMax(v Optional[float64]) float64 {
	max := float64(100)
	if v.Set {
		max = finite(v.Value)
	}
	if max <= 0 {
		panic("nui: progress Max must be finite and positive")
	}
	return max
}

// floatOf turns a ui.FloatValue into a function, and reports whether the
// value is a number, which never changes.
func floatOf[V ui.FloatValue](v V) (func() float64, bool) {
	switch x := any(v).(type) {
	case func() float64:
		return x, false
	case interface{ Get() float64 }:
		return x.Get, false
	}
	rv := reflect.ValueOf(v)
	f := float64(0)
	if rv.CanInt() {
		f = float64(rv.Int())
	} else {
		f = rv.Float()
	}
	return func() float64 { return f }, true
}

// slotBackground returns the background a slot sets, when it sets one that
// does not change: what an indicator nui paints itself takes of its slot.
func slotBackground(a s.Attr) (s.Color, bool) {
	if a == (s.Attr{}) || !constant(a) {
		return s.Color{}, false
	}
	c := s.Resolve(a).Background()
	return c, c.IsSet()
}

type ProgressOptions struct {
	Label                   string
	Color                   Color
	Size                    Size
	Max                     Optional[float64]
	Indeterminate, Vertical bool
	Orientation             Orientation
	Inverted                bool
	Animate                 Optional[bool]
	// Animation is how an indeterminate indicator moves: LoadingCarousel by
	// default, LoadingCarouselInverse, LoadingSwing or LoadingElastic.
	Animation LoadingAnimation
	Decoration
}

// ProgressProps is what Progress takes for its options: options set once,
// or a function giving them.
type ProgressProps interface {
	ProgressOptions | func() ProgressOptions
}

// progressTarget is where a determinate indicator heads, and whether it
// moves there.
type progressTarget struct {
	ratio float32
	moves bool
}

// progressPaint is what a Progress paints: its indicator's color and
// length, and how an indeterminate one moves (motionFull travels,
// motionReduced pulses across the track, motionOff stands still).
type progressPaint struct {
	color                            s.Color
	ratio                            float32
	indeterminate, vertical, reverse bool
	animation                        LoadingAnimation
	motion                           motionLevel
	pulse                            time.Duration
}

// Progress shows value, from 0 to Max, as a bar. A new value slides there
// over 200 ms at Full, and shows at once otherwise. Indeterminate, it plays
// Animation at Full, pulses across the track at Reduced, and shows a
// still, centred half at Off. The indicator is painted: its frames run no
// binding.
func Progress[V ui.FloatValue, P ProgressProps](t Theme, value V, props P) ui.Element {
	opts := options[ProgressOptions](props)
	read, constant := floatOf(value)
	c := ui.Current()
	isVertical := func() bool { o := opts(); return vertical(o.Orientation) || o.Vertical }
	maximum := func() float64 { return progressMax(opts().Max) }
	clamped := func() float64 { return math.Max(0, math.Min(maximum(), finite(read()))) }
	target := func() progressTarget {
		return progressTarget{ratio: float32(math.Round(clamped()/maximum()*100) / 100), moves: t.Get().moves() && valueOr(opts().Animate, true)}
	}
	ratio := ui.NewAnimated(ui.Untrack(target).ratio, ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut})
	if follows(t, props) || !constant {
		shown := false
		ui.Watch(target, func(v, _ progressTarget) {
			if v.moves && shown {
				ratio.Set(v.ratio)
			} else {
				ratio.Jump(v.ratio)
			}
			shown = true
		})
	}
	slots := func() Slots { return opts().Slots }
	e := ui.Box().Role(ui.RoleProgress).Label(func() string { return opts().Label }).
		Style(partStyle(t, ComponentProgress, Root, slots, func() (look, s.Attr) {
			tk, o := t.Get(), opts()
			config := configure(tk, ComponentProgress, ComponentTheme{Size: MD}, ComponentTheme{Size: o.Size})
			thickness := tk.spacing([5]float32{2, 4, 8, 12, 16}[sizeIndex(config.Size)])
			size := s.Of(s.Width(s.Fill), s.Height(thickness))
			if isVertical() {
				size = s.Of(s.Width(thickness), s.Height(160))
			}
			return look{base: part{Background: Set(tk.Accented), Radius: Set(float32(999))}}, s.Of(size, s.Overflow(s.Clip))
		}))
	// An indeterminate bar's value is unknown: MyGo tells it with a value
	// below the range.
	inProgress := message("inProgress")
	follow(props, maximum, func(m float64) {
		e.Range(0, m, func() float64 {
			if opts().Indeterminate {
				return -1
			}
			return clamped()
		})
	})
	unknown := func() string {
		if opts().Indeterminate {
			return inProgress()
		}
		return ""
	}
	e.Value(unknown).Description(unknown)
	var cur progressPaint
	ui.Watch(func() progressPaint {
		tk, o := t.Get(), opts()
		checkLoadingAnimation(o.Animation, "progress")
		config := configure(tk, ComponentProgress, ComponentTheme{Color: Primary}, ComponentTheme{Color: o.Color})
		color := tk.color(config.Color)
		if config.Color == Neutral {
			color = tk.InvertedBackground
		}
		// The theme's Indicator slot gives the default color, and the
		// instance's its own.
		if bg, ok := slotBackground(tk.components[ComponentProgress].Slots[Indicator]); ok && o.Color == ColorDefault {
			color = bg
		}
		if bg, ok := slotBackground(o.Slots[Indicator]); ok {
			color = bg
		}
		motion := motionOff
		if valueOr(o.Animate, true) {
			motion = tk.motionLevel()
		}
		vert := isVertical()
		reverse := o.Inverted
		if !vert && c.Direction() == ui.RightToLeft {
			reverse = !reverse
		}
		return progressPaint{color: color, ratio: ratio.Get(), indeterminate: o.Indeterminate, vertical: vert, reverse: reverse,
			animation: o.Animation, motion: motion, pulse: tk.Motion.Pulse}
	}, func(v, _ progressPaint) {
		cur = v
		e.Repaint()
	})
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		v := cur
		fraction, start, fill := v.ratio, float32(0), v.color
		if v.indeterminate {
			switch v.motion {
			case motionFull:
				// The span runs from the end itself where it is reversed.
				p.AnimationFrame()
				start, fraction = loadingSpan(v.animation, float32(phase(p.Now(), loadingCycle)), v.reverse)
			case motionReduced:
				start, fraction = 0, 1
				fill = fill.Alpha(pulseAlpha(p, v.pulse))
			default:
				start, fraction = .25, .5
			}
		}
		from := v.reverse && !v.indeterminate
		box := r
		if v.vertical {
			box.H = r.H * fraction
			box.Y = r.Y + r.H*start
			if from {
				box.Y = r.Y + r.H - box.H - r.H*start
			}
		} else {
			box.W = r.W * fraction
			box.X = r.X + r.W*start
			if from {
				box.X = r.X + r.W - box.W - r.W*start
			}
		}
		p.Clip(r, 999, func() { p.Fill(box, fill, 999) })
	})
	return e
}

type ProgressSegment struct {
	ID, Label string
	Value     float64
	Color     Color
	Icon      *ui.SVG
	// Slots style this segment's parts, over the group's.
	Slots Slots
	// Build replaces the segment's legend row. It runs once, each time
	// the row is made: as the segment's ID appears.
	Build func()
}

type ProgressGroupOptions struct {
	Label       string
	Max         Optional[float64]
	Color       Color
	Size        Size
	HideLegend  bool
	Orientation Orientation
	Height      float32 // A vertical track's height: 160 DIP when 0.
	Decoration
}

// ProgressGroupProps is what ProgressGroup takes for its options: options
// set once, or a function giving them.
type ProgressGroupProps interface {
	ProgressGroupOptions | func() ProgressGroupOptions
}

// progressShare is a segment as a ProgressGroup shows it: its share of the
// track, in percent, its legend's percentage and its fill.
type progressShare struct {
	segment ProgressSegment
	share   float32
	percent string
	fill    s.Color
	color   Color
}

// progressShares are a ProgressGroup's segments as it shows them, its
// value, and whether it has a legend.
type progressShares struct {
	items  []progressShare
	value  float64
	legend bool
}

// progressLegend is what a legend row shows: the segment's Build, its
// icon, or a dot.
type progressLegend struct {
	build bool
	icon  *ui.SVG
}

// overSlots returns a new Slots: those of b over those of a, slot by slot.
func overSlots(a, b Slots) Slots {
	out := make(Slots, len(a)+len(b))
	for slot, attr := range a {
		out[slot] = attr
	}
	for slot, attr := range b {
		out[slot] = s.Of(out[slot], attr)
	}
	return out
}

// follows reports whether what a component reads of t and props can
// change. A Fixed theme and options given as a value never do: MyGo reports
// a Watch on them alone as a static effect, so the component applies them
// once instead.
func follows(t Theme, props any) bool {
	return !t.fixed || reflect.TypeOf(props).Kind() == reflect.Func
}

// ProgressGroup shows segments, stacked on one track, and a legend of
// them. Each segment is clamped to 0–Max, and all are shortened in
// proportion when they add up to more. Rows are kept by ID, so a segment's
// Build keeps its focus as values change and segments move.
func ProgressGroup[S ui.ListValue[ProgressSegment], P ProgressGroupProps](t Theme, segments S, props P) ui.Element {
	opts := options[ProgressGroupOptions](props)
	list := listOf[ProgressSegment](segments)
	maximum := func() float64 { return progressMax(opts().Max) }
	shares := ui.NewMemoFunc(func() progressShares {
		tk, o, items, max := t.Get(), opts(), list(), maximum()
		config := configure(tk, ComponentProgressGroup, ComponentTheme{Color: Primary}, ComponentTheme{Color: o.Color})
		out := progressShares{items: make([]progressShare, len(items))}
		// Normalize before summing so even several MaxFloat64 values stay
		// finite.
		scale := max
		seen := map[string]bool{}
		for i, item := range items {
			if item.ID == "" || seen[item.ID] {
				panic("nui: ProgressGroup requires unique non-empty IDs")
			}
			seen[item.ID] = true
			item.Value = math.Min(max, math.Max(0, finite(item.Value)))
			scale = math.Max(scale, item.Value)
			color := item.Color
			if color == ColorDefault {
				color = config.Color
			}
			fill := tk.color(color)
			if color == Neutral {
				fill = tk.InvertedBackground
			}
			out.items[i] = progressShare{segment: item, fill: fill, color: color, percent: fmt.Sprintf("%.0f%%", math.Round(item.Value/max*100))}
			out.legend = out.legend || item.Label != "" || item.Icon != nil || item.Build != nil
		}
		sum := float64(0)
		for _, item := range out.items {
			sum += item.segment.Value / scale
		}
		denom := math.Max(max/scale, sum)
		out.value = max
		if sum < max/scale {
			out.value = sum * scale
		}
		for i := range out.items {
			out.items[i].share = float32((out.items[i].segment.Value/scale)/denom) * 100
		}
		return out
	}, nil)
	ids := ui.NewMemoFunc(func() []string {
		items := shares.Get().items
		out := make([]string, len(items))
		for i, item := range items {
			out[i] = item.segment.ID
		}
		return out
	}, slices.Equal)
	item := func(id string) progressShare {
		for _, item := range shares.Get().items {
			if item.segment.ID == id {
				return item
			}
		}
		return progressShare{}
	}
	size := func() Size {
		return configure(t.Get(), ComponentProgressGroup, ComponentTheme{Size: MD}, ComponentTheme{Size: opts().Size}).Size
	}
	isVertical := func() bool { return vertical(opts().Orientation) }
	slots := func() Slots { return opts().Slots }
	itemSlots := func(id string) func() Slots {
		return func() Slots { return overSlots(opts().Slots, item(id).segment.Slots) }
	}
	plain := func(base part, extra s.Attr) func() (look, s.Attr) {
		return func() (look, s.Attr) { return look{base: base}, extra }
	}
	e := ui.Column().Style(partStyle(t, ComponentProgressGroup, Root, slots, func() (look, s.Attr) {
		gap := s.Gap(t.Get().spacing(8))
		if isVertical() {
			return look{}, s.Of(gap, s.MinWidth(0), s.Direction(s.Horizontal), s.Align(s.Start))
		}
		return look{}, s.Of(gap, s.MinWidth(0))
	}))
	e.Children(func() {
		track := ui.Box().Role(ui.RoleProgress).Label(func() string { return opts().Label }).
			Style(partStyle(t, ComponentProgressGroup, Indicator, slots, func() (look, s.Attr) {
				tk := t.Get()
				thickness := tk.spacing([5]float32{2, 4, 8, 12, 16}[sizeIndex(size())])
				base := part{Background: Set(tk.Accented), Radius: Set(float32(999))}
				if isVertical() {
					height := opts().Height
					if height <= 0 {
						height = 160
					}
					return look{base: base}, s.Of(s.Width(thickness), s.Height(height), s.Overflow(s.Clip))
				}
				return look{base: base}, s.Of(s.Width(s.Fill), s.Height(thickness), s.Direction(s.Horizontal), s.Overflow(s.Clip))
			}))
		follow(props, maximum, func(m float64) {
			track.Range(0, m, func() float64 { return shares.Get().value })
		})
		track.Children(func() {
			ui.For(ids.Get, func(id string) string { return id }, func(id string) {
				ui.Box().Style(partStyle(t, ComponentProgressGroup, Segment, itemSlots(id), func() (look, s.Attr) {
					it := item(id)
					size := s.Of(s.Width(s.Percent(it.share)), s.Height(s.Fill))
					if isVertical() {
						size = s.Of(s.Width(s.Fill), s.Height(s.Percent(it.share)))
					}
					return look{base: part{Background: Set(it.fill)}}, s.Of(size, s.NoShrink(true))
				}))
			})
		})
		ui.Show(func() bool { return !opts().HideLegend && shares.Get().legend }, func() {
			ui.Column().Style(partStyle(t, ComponentProgressGroup, List, slots, func() (look, s.Attr) {
				tk := t.Get()
				return look{}, s.Of(s.Gap(tk.spacing(4)), s.Grow(1), s.MinWidth(0), s.FontSize(tk.text([5]float32{12, 14, 14, 14, 16}[sizeIndex(size())])))
			})).Children(func() {
				ui.For(ids.Get, func(id string) string { return id }, func(id string) {
					sl := itemSlots(id)
					ui.Row().Style(partStyle(t, ComponentProgressGroup, Item, sl, func() (look, s.Attr) {
						return look{}, s.Of(s.Gap(t.Get().spacing(6)), s.Align(s.Center))
					})).Children(func() {
						ui.DynamicOn(func() progressLegend {
							it := item(id).segment
							return progressLegend{build: it.Build != nil, icon: it.Icon}
						}, func(k progressLegend) {
							if k.build {
								ui.Untrack(func() func() { return item(id).segment.Build })()
								return
							}
							if k.icon != nil {
								ui.Icon(k.icon).Role(ui.RoleNone).Style(partStyle(t, ComponentProgressGroup, Leading, sl, func() (look, s.Attr) {
									tk := t.Get()
									n := tk.text([5]float32{12, 16, 16, 16, 20}[sizeIndex(size())])
									return look{base: part{Foreground: Set(tk.color(item(id).color))}}, s.Of(s.Width(n), s.Height(n), s.NoShrink(true))
								}))
							} else {
								ui.Box().Style(partStyle(t, ComponentProgressGroup, Leading, sl, func() (look, s.Attr) {
									n := t.Get().text([5]float32{6, 8, 8, 8, 10}[sizeIndex(size())])
									return look{base: part{Background: Set(item(id).fill), Radius: Set(float32(999))}}, s.Of(s.Width(n), s.Height(n), s.NoShrink(true))
								}))
							}
							ui.Text(func() string { return item(id).segment.Label }).
								Style(partStyle(t, ComponentProgressGroup, Label, sl, plain(part{}, s.Of(s.SingleLine(true), s.Grow(1), s.MinWidth(0)))))
							ui.Text(func() string { return item(id).percent }).
								Style(partStyle(t, ComponentProgressGroup, Trailing, sl, func() (look, s.Attr) {
									return look{base: part{Foreground: Set(t.Get().Dimmed)}}, s.NoShrink(true)
								}))
						})
					})
				})
			})
		})
	})
	return e
}
