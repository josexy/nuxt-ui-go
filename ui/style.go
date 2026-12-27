package nui

import (
	"maps"
	"reflect"
	"strings"
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Optional distinguishes inheritance from an explicit zero, false or transparent value.
type Optional[T any] struct {
	Value T
	Set   bool
}

func Set[T any](v T) Optional[T] { return Optional[T]{Value: v, Set: true} }

// follow gives apply what compute reads of a component's options, and
// again as it changes when the options are a function the component
// follows. With options set once, nothing it reads can change: MyGo would
// report a Watch on them as a static effect.
func follow[T comparable](props any, compute func() T, apply func(T)) {
	if reflect.TypeOf(props).Kind() != reflect.Func {
		apply(ui.Untrack(compute))
		return
	}
	ui.Watch(compute, func(v, _ T) { apply(v) })
}

func valueOr[T any](v Optional[T], fallback T) T {
	if v.Set {
		return v.Value
	}
	return fallback
}

func vertical(o Orientation) bool {
	if o > Vertical {
		panic("nui: invalid orientation")
	}
	return o == Vertical
}

// Orientation describes the arrangement of a component's controls.
type Orientation uint8

const (
	Horizontal Orientation = iota
	Vertical
)

type Size uint8

const (
	SizeDefault Size = iota
	XS
	SM
	MD
	LG
	XL
)

type Color uint8

const (
	ColorDefault Color = iota
	Primary
	Secondary
	Success
	Info
	Warning
	Error
	Neutral
)

type Variant uint8

const (
	VariantDefault Variant = iota
	Solid
	Outline
	Soft
	Subtle
	Ghost
	LinkVariant
	None
)

type ButtonVariant = Variant

type Component string

const (
	ComponentButton         Component = "button"
	ComponentToggle         Component = "toggle"
	ComponentToggleGroup    Component = "toggle-group"
	ComponentLink           Component = "link"
	ComponentBadge          Component = "badge"
	ComponentCard           Component = "card"
	ComponentAlert          Component = "alert"
	ComponentAvatar         Component = "avatar"
	ComponentAvatarGroup    Component = "avatar-group"
	ComponentChip           Component = "chip"
	ComponentSeparator      Component = "separator"
	ComponentKbd            Component = "kbd"
	ComponentSkeleton       Component = "skeleton"
	ComponentProgress       Component = "progress"
	ComponentProgressGroup  Component = "progress-group"
	ComponentEmpty          Component = "empty"
	ComponentUser           Component = "user"
	ComponentContainer      Component = "container"
	ComponentMain           Component = "main"
	ComponentIcon           Component = "icon"
	ComponentInput          Component = "input"
	ComponentTextarea       Component = "textarea"
	ComponentSelect         Component = "select"
	ComponentInputMenu      Component = "input-menu"
	ComponentPopover        Component = "popover"
	ComponentFormField      Component = "form-field"
	ComponentFieldGroup     Component = "field-group"
	ComponentCheckbox       Component = "checkbox"
	ComponentCheckboxGroup  Component = "checkbox-group"
	ComponentRadioGroup     Component = "radio-group"
	ComponentSwitch         Component = "switch"
	ComponentSlider         Component = "slider"
	ComponentScrollArea     Component = "scroll-area"
	ComponentTooltip        Component = "tooltip"
	ComponentModal          Component = "modal"
	ComponentToast          Component = "toast"
	ComponentDropdownMenu   Component = "dropdown-menu"
	ComponentContextMenu    Component = "context-menu"
	ComponentSlideover      Component = "slideover"
	ComponentTabs           Component = "tabs"
	ComponentCollapsible    Component = "collapsible"
	ComponentAccordion      Component = "accordion"
	ComponentBreadcrumb     Component = "breadcrumb"
	ComponentPagination     Component = "pagination"
	ComponentStepper        Component = "stepper"
	ComponentTimeline       Component = "timeline"
	ComponentBanner         Component = "banner"
	ComponentError          Component = "error"
	ComponentForm           Component = "form"
	ComponentInputNumber    Component = "input-number"
	ComponentInputTags      Component = "input-tags"
	ComponentPinInput       Component = "pin-input"
	ComponentInputRating    Component = "input-rating"
	ComponentListbox        Component = "listbox"
	ComponentSelectMenu     Component = "select-menu"
	ComponentCalendar       Component = "calendar"
	ComponentInputDate      Component = "input-date"
	ComponentInputTime      Component = "input-time"
	ComponentColorPicker    Component = "color-picker"
	ComponentTable          Component = "table"
	ComponentTree           Component = "tree"
	ComponentCommandPalette Component = "command-palette"
	ComponentNavigationMenu Component = "navigation-menu"
	ComponentDrawer         Component = "drawer"
	ComponentFileUpload     Component = "file-upload"
	ComponentChart          Component = "chart"
	ComponentCarousel       Component = "carousel"
	ComponentMarquee        Component = "marquee"
	ComponentSplitter       Component = "splitter"
	ComponentSidebar        Component = "sidebar"
	ComponentHeader         Component = "header"
	ComponentFooter         Component = "footer"
	ComponentFooterColumns  Component = "footer-columns"
)

type Slot string

const (
	Root                Slot = "root"
	IncrementSlot       Slot = "increment"
	DecrementSlot       Slot = "decrement"
	Label               Slot = "label"
	Leading             Slot = "leading"
	Trailing            Slot = "trailing"
	Header              Slot = "header"
	Body                Slot = "body"
	Footer              Slot = "footer"
	Description         Slot = "description"
	Hint                Slot = "hint"
	Help                Slot = "help"
	ErrorSlot           Slot = "error"
	Indicator           Slot = "indicator"
	IconSlot            Slot = "icon"
	EmptyIconSlot       Slot = "emptyIcon"
	Editor              Slot = "editor"
	Segment             Slot = "segment"
	Panel               Slot = "panel"
	ContainerSlot       Slot = "container"
	CenterSlot          Slot = "center"
	XAxisSlot           Slot = "xAxis"
	YAxisSlot           Slot = "yAxis"
	Item                Slot = "item"
	EmptySlot           Slot = "empty"
	Thumb               Slot = "thumb"
	Backdrop            Slot = "backdrop"
	Trigger             Slot = "trigger"
	List                Slot = "list"
	Close               Slot = "close"
	BackSlot            Slot = "back"
	Actions             Slot = "actions"
	SeparatorSlot       Slot = "separator"
	First               Slot = "first"
	Previous            Slot = "previous"
	Next                Slot = "next"
	Last                Slot = "last"
	Ellipsis            Slot = "ellipsis"
	DateSlot            Slot = "date"
	StatusSlot          Slot = "status"
	LoadingSlot         Slot = "loading"
	LoadingIconSlot     Slot = "loadingIcon"
	ItemLabelSlot       Slot = "itemLabel"
	ItemLabelPrefixSlot Slot = "itemLabelPrefix"
	ItemLabelSuffixSlot Slot = "itemLabelSuffix"
	ItemLeadingSlot     Slot = "itemLeading"
	ItemTrailingSlot    Slot = "itemTrailing"
	GridSlot            Slot = "grid"
	GridRowSlot         Slot = "gridRow"
	HeadingSlot         Slot = "heading"
	CaptionSlot         Slot = "caption"
	WeekDaySlot         Slot = "weekDay"
	WeekNumberSlot      Slot = "weekNumber"
)

// Slots are MyGo style attributes for a component's named parts, applied
// over nui's look for each part, as Nuxt UI's ui prop:
//
//	nui.ButtonOptions{Decoration: nui.Decoration{Slots: nui.Slots{nui.Root: s.Of(s.Background(s.Palette.Warning), s.Radius(0))}}}
//
// A slot made of constant properties holds in every state: nui repeats it in
// each state look it gives the part (hover, pressed, keyboard focus,
// checked, invalid). A slot holding states of its own wins in those states.
// A slot holding values that change (a function, signal or memo, s.When,
// s.Dynamic or Theme.Style) applies over nui's look at rest and follows
// what it reads; give it the states whose look it should keep, as MyGo's
// state styles win over plain ones. Slots a component does not have are
// ignored, and no slot removes a part's role, name, focus or keyboard
// handling.
type Slots map[Slot]s.Attr

// ComponentTheme holds a component's theme-wide defaults (Theme.WithComponent).
type ComponentTheme struct {
	Color   Color
	Size    Size
	Variant Variant
	// Slots style the component's parts wherever the theme shows it, under
	// each instance's own Slots.
	Slots Slots
}

// Decoration is shared by components with named parts.
type Decoration struct {
	// Slots style the component's parts, over the theme's (ComponentTheme.Slots).
	Slots Slots
}

func cloneSlots(src Slots) Slots {
	if src == nil {
		return nil
	}
	out := make(Slots, len(src))
	maps.Copy(out, src)
	return out
}

// mergeSlots returns over's attributes after base's, slot by slot, without
// changing either.
func mergeSlots(base, over Slots) Slots {
	if len(over) == 0 {
		return base
	}
	out := make(Slots, len(base)+len(over))
	maps.Copy(out, base)
	for slot, a := range over {
		if b, ok := out[slot]; ok {
			a = s.Of(b, a)
		}
		out[slot] = a
	}
	return out
}

// WithComponent returns isolated tokens with patch over the component's
// defaults: its colour, size and variant where set, and its Slots after the
// ones it had. Caller maps are copied.
func (t Tokens) WithComponent(component Component, patch ComponentTheme) Tokens {
	out := make(map[Component]ComponentTheme, len(t.components)+1)
	maps.Copy(out, t.components)
	base := out[component]
	if patch.Color != ColorDefault {
		base.Color = patch.Color
	}
	if patch.Size != SizeDefault {
		base.Size = patch.Size
	}
	if patch.Variant != VariantDefault {
		base.Variant = patch.Variant
	}
	base.Slots = mergeSlots(cloneSlots(base.Slots), patch.Slots)
	out[component] = base
	t.components = out
	return t
}

// Component returns the theme-wide defaults of component.
func (t Tokens) Component(component Component) ComponentTheme {
	v := t.components[component]
	v.Slots = cloneSlots(v.Slots)
	return v
}

func sizeIndex(size Size) int {
	if size < XS || size > XL {
		return 2
	}
	return int(size - XS)
}

// configure returns the colour, size and variant a component shows: the
// instance's where set, else the theme's default for it, else fallback.
func configure(t Tokens, id Component, fallback, instance ComponentTheme) ComponentTheme {
	global := t.components[id]
	for _, v := range [2]ComponentTheme{global, instance} {
		if v.Color != ColorDefault {
			fallback.Color = v.Color
		}
		if v.Size != SizeDefault {
			fallback.Size = v.Size
		}
		if v.Variant != VariantDefault {
			fallback.Variant = v.Variant
		}
	}
	fallback.Slots = nil
	return fallback
}

// part is nui's look of a component's part: the values a recipe computes,
// which the looks of its states are compared by. It sets appearance and
// spacing only.
type part struct {
	Background, Foreground, BorderColor           Optional[s.Color]
	Radius, BorderWidth, Opacity                  Optional[float32]
	FontSize, LineHeight, PaddingX, PaddingY, Gap Optional[float32]
	Font                                          Optional[string]
	Weight                                        Optional[int]
	Shadow                                        Optional[ShadowTokens]
	// ring is a focus ring drawn around the part.
	ring Optional[s.Color]
	// corners replaces Radius with one radius per corner (top left, top
	// right, bottom right, bottom left), as in a FieldGroup.
	corners Optional[[4]float32]
}

func mergeValue[T any](a, b Optional[T]) Optional[T] {
	if b.Set {
		return b
	}
	return a
}

func mergePart(a, b part) part {
	a.Background = mergeValue(a.Background, b.Background)
	a.Foreground = mergeValue(a.Foreground, b.Foreground)
	a.BorderColor = mergeValue(a.BorderColor, b.BorderColor)
	a.Radius = mergeValue(a.Radius, b.Radius)
	a.BorderWidth = mergeValue(a.BorderWidth, b.BorderWidth)
	a.Opacity = mergeValue(a.Opacity, b.Opacity)
	a.FontSize = mergeValue(a.FontSize, b.FontSize)
	a.LineHeight = mergeValue(a.LineHeight, b.LineHeight)
	a.PaddingX = mergeValue(a.PaddingX, b.PaddingX)
	a.PaddingY = mergeValue(a.PaddingY, b.PaddingY)
	a.Gap = mergeValue(a.Gap, b.Gap)
	a.Font = mergeValue(a.Font, b.Font)
	a.Weight = mergeValue(a.Weight, b.Weight)
	a.Shadow = mergeValue(a.Shadow, b.Shadow)
	a.ring = mergeValue(a.ring, b.ring)
	a.corners = mergeValue(a.corners, b.corners)
	return a
}

// shadows is the part's shadow list: its shadow, the border drawn as an
// inset shadow (Nuxt's ring-inset, which takes no room in the layout), and
// the focus ring outside it.
func (p part) shadows() []s.BoxShadow {
	var out []s.BoxShadow
	if p.Shadow.Set {
		v := p.Shadow.Value
		out = append(out, s.BoxShadow{Y: v.OffsetY, Blur: v.Blur, Color: v.Color})
	}
	if p.BorderWidth.Set && p.BorderWidth.Value > 0 {
		color := s.Transparent
		if p.BorderColor.Set {
			color = p.BorderColor.Value
		}
		out = append(out, s.BoxShadow{Spread: p.BorderWidth.Value, Color: color, Inset: true})
	}
	if p.ring.Set {
		out = append(out, s.BoxShadow{Spread: 3, Color: p.ring.Value})
	}
	return out
}

func (p part) shadowed() bool {
	return p.Shadow.Set || p.BorderWidth.Set || p.BorderColor.Set || p.ring.Set
}

// attr is the part's style attributes, for the properties it sets.
func (p part) attr() s.Attr {
	var a []s.Attr
	if p.Background.Set {
		a = append(a, s.Background(p.Background.Value))
	}
	if p.Foreground.Set {
		a = append(a, s.TextColor(p.Foreground.Value))
	}
	if p.corners.Set {
		c := p.corners.Value
		a = append(a, s.Radius(c[0], c[1], c[2], c[3]))
	} else if p.Radius.Set {
		a = append(a, s.Radius(p.Radius.Value))
	}
	if p.Opacity.Set {
		a = append(a, s.Opacity(p.Opacity.Value))
	}
	if p.Font.Set {
		a = append(a, s.Font(p.Font.Value))
	}
	if p.FontSize.Set {
		a = append(a, s.FontSize(p.FontSize.Value))
	}
	if p.LineHeight.Set {
		a = append(a, s.LineHeight(p.LineHeight.Value))
	}
	if p.Weight.Set {
		a = append(a, s.FontWeight(s.Weight(p.Weight.Value)))
	}
	if p.PaddingX.Set {
		a = append(a, s.PaddingX(p.PaddingX.Value))
	}
	if p.PaddingY.Set {
		a = append(a, s.PaddingY(p.PaddingY.Value))
	}
	if p.Gap.Set {
		a = append(a, s.Gap(p.Gap.Value))
	}
	if p.shadowed() {
		a = append(a, s.Shadow(p.shadows()))
	}
	return s.Of(a...)
}

// diff is what over changes of base: the properties it sets to another
// value. The shadow list is one property: any change of what makes it
// carries all of it.
func diff(base, over part) part {
	var d part
	pick := func(b, o Optional[s.Color], dst *Optional[s.Color]) {
		if o.Set && o != b {
			*dst = o
		}
	}
	pickF := func(b, o Optional[float32], dst *Optional[float32]) {
		if o.Set && o != b {
			*dst = o
		}
	}
	pick(base.Background, over.Background, &d.Background)
	pick(base.Foreground, over.Foreground, &d.Foreground)
	pickF(base.Radius, over.Radius, &d.Radius)
	pickF(base.Opacity, over.Opacity, &d.Opacity)
	pickF(base.FontSize, over.FontSize, &d.FontSize)
	pickF(base.LineHeight, over.LineHeight, &d.LineHeight)
	pickF(base.PaddingX, over.PaddingX, &d.PaddingX)
	pickF(base.PaddingY, over.PaddingY, &d.PaddingY)
	pickF(base.Gap, over.Gap, &d.Gap)
	if over.Font.Set && over.Font != base.Font {
		d.Font = over.Font
	}
	if over.Weight.Set && over.Weight != base.Weight {
		d.Weight = over.Weight
	}
	if over.corners.Set && over.corners != base.corners {
		d.corners = over.corners
	}
	if over.Shadow != base.Shadow || over.BorderWidth != base.BorderWidth || over.BorderColor != base.BorderColor || over.ring != base.ring {
		d.Shadow, d.BorderWidth, d.BorderColor, d.ring = over.Shadow, over.BorderWidth, over.BorderColor, over.ring
		if !d.shadowed() {
			// Nothing over a shadow the base has: an empty list clears it.
			d.Shadow = Set(ShadowTokens{Color: s.Transparent})
		}
	}
	return d
}

func (p part) empty() bool { return p == part{} }

// state is what a recipe styles a part for.
type state struct{ hover, focus bool }

// layer is a MyGo state a part's look has, and the state its recipe styles
// for it.
type layer struct {
	attr func(...s.Attr) s.Attr
	at   state
}

// interactive are the layers of a control whose look changes on hover and
// keyboard focus: pressing looks as hovering does.
var interactive = []layer{
	{s.Hover, state{hover: true}},
	{s.Pressed, state{hover: true}},
	{s.FocusVisible, state{focus: true}},
}

// parts are nui's looks of a component's parts for one state.
type parts map[Slot]part

// look is a part's look at rest and in each of its layers.
type look struct {
	base   part
	layers []layer
	states []part
	// Native painter properties and poses can use state attributes outside
	// part's color recipe. Their constant slot overrides follow the same rule.
	extraStates []func(...s.Attr) s.Attr
}

// looks are the looks of a component's parts.
type looks map[Slot]look

// resolve returns the colour, size and variant a component shows, and the
// looks of its parts, from recipe, run at rest and once for each of the
// states of layers.
func resolve(t Tokens, id Component, fallback, instance ComponentTheme, layers []layer, recipe func(ComponentTheme, state) parts) (ComponentTheme, looks) {
	config := configure(t, id, fallback, instance)
	rest := recipe(config, state{})
	out := make(looks, len(rest))
	runs := map[state]parts{}
	for slot, p := range rest {
		l := look{base: p, layers: layers, states: make([]part, len(layers))}
		for i, ly := range layers {
			r, ok := runs[ly.at]
			if !ok {
				r = recipe(config, ly.at)
				runs[ly.at] = r
			}
			l.states[i] = r[slot]
		}
		out[slot] = l
	}
	return config, out
}

// attr is the look as attributes, with over, the slot's overrides, after
// it: the base, then each state as what it changes of the base, so that
// states combine, with over repeated in each state where MyGo takes it
// there, so that it wins in every state.
func (l look) attr(over s.Attr) s.Attr {
	a := make([]s.Attr, 0, 2+2*len(l.layers))
	a = append(a, l.base.attr())
	var used []func(...s.Attr) s.Attr
	for i, ly := range l.layers {
		if d := diff(l.base, mergePart(l.base, l.states[i])); !d.empty() {
			a = append(a, ly.attr(d.attr()))
			used = append(used, ly.attr)
		}
	}
	used = append(used, l.extraStates...)
	if over == (s.Attr{}) {
		return s.Of(a...)
	}
	a = append(a, over)
	if len(used) > 0 && constant(over) {
		for _, st := range used {
			a = append(a, st(over))
		}
	}
	return s.Of(a...)
}

// constant reports whether x can be the attributes of a state: it holds
// neither states nor values that change. MyGo panics on those inside a
// state, and offers no other test.
func constant(x s.Attr) (ok bool) {
	defer func() {
		if r := recover(); r != nil {
			if msg, isStyle := r.(string); !isStyle || !strings.HasPrefix(msg, "style:") {
				panic(r)
			}
			ok = false
		}
	}()
	s.Resolve(x) // panics on values that change
	s.Hover(x)   // panics on states
	return true
}

// partStyle is a part's style attribute: nui's look, which follows the
// theme and the options, with extra attributes of nui's own before it (a
// transition, layout the states do not change), and the theme's and the
// instance's slots over it. look and slots run in the part's one binding,
// so options given as a function restyle the part in place when the slots
// they return change.
func partStyle(t Theme, id Component, slot Slot, slots func() Slots, look func() (look, s.Attr), aliases ...Slot) s.Attr {
	return s.Dynamic(partAttrs(t, id, slot, slots, look, aliases...))
}

// A shared element (for example Breadcrumb's Item and Trigger) applies
// all its slots in order before resolving hover and focus overrides.
func partAttrs(t Theme, id Component, slot Slot, slots func() Slots, look func() (look, s.Attr), aliases ...Slot) func() s.Attr {
	return func() s.Attr {
		l, extra := look()
		instance := slots()
		over := slotOverride(t, id, slot, instance)
		for _, alias := range aliases {
			over = s.Of(over, slotOverride(t, id, alias, instance))
		}
		return s.Of(extra, l.attr(over))
	}
}

// Forward raw overrides to a nested control so its state layers see constants.
func slotOverride(t Theme, id Component, slot Slot, slots Slots) s.Attr {
	if global, ok := t.Get().components[id].Slots[slot]; ok {
		return s.Of(global, slots[slot])
	}
	return slots[slot]
}

func appearance(t Tokens, color Color, variant Variant, st state) part {
	hover, focus := st.hover, st.focus
	c := t.color(color)
	if color == Neutral && variant == Solid {
		c = t.InvertedBackground
	}
	p := part{Background: Set(s.Transparent), Foreground: Set(c), BorderWidth: Set(float32(0)), BorderColor: Set(s.Transparent)}
	switch variant {
	case Solid:
		p.Background = Set(c)
		p.Foreground = Set(t.Inverted)
		if hover {
			if color == Neutral {
				p.Background = Set(c.Alpha(.90))
			} else {
				p.Background = Set(c.Alpha(.75))
			}
		}
	case Outline:
		p.BorderWidth = Set(float32(1))
		p.BorderColor = Set(c.Alpha(.5))
		if focus {
			p.BorderColor = Set(c)
		}
		if color == Neutral {
			p.Background = Set(t.Background)
			p.Foreground = Set(t.Text)
			p.BorderColor = Set(t.BorderAccented)
			if focus {
				p.BorderColor = Set(t.Highlighted)
			}
		}
		if hover {
			if color == Neutral {
				p.Background = Set(t.Elevated)
			} else {
				p.Background = Set(c.Alpha(.10))
			}
		}
	case Soft, Subtle:
		p.Background = Set(c.Alpha(.10))
		if hover {
			p.Background = Set(c.Alpha(.15))
		}
		if color == Neutral {
			p.Background = Set(t.Elevated)
			p.Foreground = Set(t.Text)
			if hover {
				p.Background = Set(t.Accented.Alpha(.75))
			}
		}
		if variant == Subtle {
			p.BorderWidth = Set(float32(1))
			p.BorderColor = Set(c.Alpha(.25))
			if color == Neutral {
				p.BorderColor = Set(t.BorderAccented)
			}
			if focus {
				p.BorderColor = Set(c)
			}
		}
	case Ghost:
		if color == Neutral {
			p.Foreground = Set(t.Text)
		}
		if hover {
			if color == Neutral {
				p.Background = Set(t.Elevated)
			} else {
				p.Background = Set(c.Alpha(.10))
			}
		}
	case LinkVariant:
		if color == Neutral {
			p.Foreground = Set(t.Muted)
		}
		if hover {
			p.Foreground = Set(c.Alpha(.75))
			if color == Neutral {
				p.Foreground = Set(t.Text)
			}
		}
	}
	if t.HighContrast {
		if variant == Solid {
			p.Background = Set(c)
		}
		if p.BorderWidth.Value > 0 {
			p.BorderColor = Set(c)
		}
	}
	return p
}

// transitionKey names a cached transition.
type transitionKey struct {
	d    time.Duration
	kind uint8
}

const (
	transitionColors uint8 = iota // background, border, text and shadow colours
	transitionPose                // scale and other transforms
	transitionOpacity
	transitionOpacityPose
	transitionDisclosure
)

// Stable pointers keep restyles with the same timing from restarting
// animations. Bound the recent durations per kind: a live duration editor
// can supply arbitrarily many. Mounted styles retain their own pointers.
const transitionDurations = 8

var transitions sync.Map // map[transitionKey]*ui.Transition
var transitionHistory struct {
	sync.Mutex
	keys [transitionDisclosure + 1][transitionDurations]transitionKey
	next [transitionDisclosure + 1]int
}

func cachedTransition(k transitionKey) *ui.Transition {
	if tr, ok := transitions.Load(k); ok {
		return tr.(*ui.Transition)
	}
	v := &ui.Transition{Animation: ui.Animation{Duration: k.d, Ease: ui.EaseOut}}
	switch k.kind {
	case transitionColors:
		v.Colors, v.Shadow = true, true
	case transitionPose:
		v.Pose = true
	case transitionOpacity:
		v.Opacity = true
	case transitionOpacityPose:
		v.Opacity, v.Pose = true, true
	case transitionDisclosure:
		// Collapse uses MyGo's default properties.
	default:
		panic("nui: unknown transition")
	}
	transitionHistory.Lock()
	defer transitionHistory.Unlock()
	if tr, ok := transitions.Load(k); ok {
		return tr.(*ui.Transition)
	}
	i := transitionHistory.next[k.kind]
	slot := &transitionHistory.keys[k.kind][i]
	transitions.Delete(*slot)
	*slot = k
	transitionHistory.next[k.kind] = (i + 1) % transitionDurations
	transitions.Store(k, v)
	return v
}

// fadeColors is Nuxt's transition-colors for a surface with these tokens:
// nothing where colour changes are immediate, at Off or when
// Motion.Transition is not positive.
func (t Tokens) fadeColors() s.Attr {
	d := t.Motion.Transition
	if d <= 0 || !t.fades() {
		return s.Attr{}
	}
	return ui.Animate(cachedTransition(transitionKey{d, transitionColors}))
}
