package nui

import (
	"maps"
	"math"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
)

type InputMenuMode uint8

const (
	InputMenuCombobox InputMenuMode = iota
	InputMenuAutocomplete
)

type InputMenuOptions struct {
	InputOptions
	EmptyText                                      string
	Popup                                          PopoverOptions
	AllowCustom, ExternalFilter                    bool
	FilterFields                                   []string
	SearchExecution                                SearchExecution
	Mode                                           InputMenuMode
	OpenOnClick, OpenOnFocus                       Optional[bool]
	ResetSearchTermOnBlur, ResetSearchTermOnSelect Optional[bool]
	ResetModelValueOnClear                         Optional[bool]
	HighlightOnHover                               Optional[bool]
	Loop                                           bool
	Open                                           *ui.Signal[bool]
	SearchTerm                                     *ui.Signal[string]
	SelectedIcon, DeleteIcon, ClearIcon            *ui.SVG
	OnValuesChange                                 func()
	OnCreate                                       func(string)
	CreateWhenAlways, CreateAtTop                  bool
	OnSelect                                       func(string)
}
type InputMenuProps interface {
	InputMenuOptions | func() InputMenuOptions
}

// InputMenuElement is a mounted compound field. Style Element to constrain its
// width; Input exposes native editing. Neither belongs in a persistent app model.
type InputMenuElement struct {
	ui.Element
	Input *ui.TextInputElement
}

func (e *InputMenuElement) Focus(options ...ui.FocusOptions) { e.Input.Focus(options...) }

func InputMenu[I ui.ListValue[Option[string]], P InputMenuProps](t Theme, selected *ui.Signal[string], items I, props P) *InputMenuElement {
	if selected == nil {
		panic("nui: InputMenu requires a selected-value signal")
	}
	return makeInputMenu(t, selected, nil, items, props)
}
func InputMenuMultiple[I ui.ListValue[Option[string]], P InputMenuProps](t Theme, selected *ui.Signal[[]string], items I, props P) *InputMenuElement {
	if selected == nil {
		panic("nui: InputMenuMultiple requires a selection signal")
	}
	return makeInputMenu(t, nil, selected, items, props)
}
func SearchSelect[I ui.ListValue[Option[string]], V ui.StringValue](t Theme, selected *ui.Signal[string], items I, label V) *InputMenuElement {
	name := valueOf[string](label)
	placeholder := message("searchWorkspaces")
	return InputMenu(t, selected, items, func() InputMenuOptions {
		return InputMenuOptions{Label: name(), Placeholder: placeholder(), FilterFields: []string{"label", "description"}, OpenOnClick: Set(true)}
	})
}

type inputMenuView struct {
	source          *optionSource[string]
	pending         bool
	createID, query string
}
type inputMenu struct {
	t                 Theme
	opts              func() InputMenuOptions
	single            *ui.Signal[string]
	many              *ui.Signal[[]string]
	query, tagPending *ui.Signal[string]
	open, filtering   *ui.Signal[bool]
	source            *ui.Memo[*optionSource[string]]
	selected          *ui.Memo[*choiceValues[string]]
	labels            *ui.Signal[map[string]string]
	view              *ui.Memo[*inputMenuView]
	rows              *optionRows[string]
	root              ui.Element
	input             *ui.TextInputElement
	tagScroll         func(int)
	tagFocused        string
	quiet             *string
}

func makeInputMenu(t Theme, single *ui.Signal[string], many *ui.Signal[[]string], items, props any) *InputMenuElement {
	original := options[InputMenuOptions](props)
	opts := func() InputMenuOptions {
		o := original()
		if o.Mode > InputMenuAutocomplete {
			panic("nui: invalid input menu mode")
		}
		if o.Mode == InputMenuAutocomplete {
			o.AllowCustom = true
		}
		return o
	}
	first := ui.Untrack(opts)
	query, open := first.SearchTerm, first.Open
	if query == nil {
		query = ui.NewSignal("")
	}
	if open == nil {
		open = ui.NewSignal(false)
	}
	m := &inputMenu{t: t, opts: opts, single: single, many: many, query: query, open: open, filtering: ui.NewSignal(false), tagPending: ui.NewSignal(""), labels: ui.NewSignalFunc(map[string]string{}, maps.Equal)}
	data := listOf[Option[string]](items)
	m.source = ui.NewMemo(func() *optionSource[string] {
		items := data()
		for _, item := range items {
			if item.Value == "" {
				panic("nui: InputMenu IDs cannot be empty")
			}
		}
		return newOptionSource(items)
	})
	m.selected = ui.NewMemo(func() *choiceValues[string] {
		if many != nil {
			return choiceSnapshot(many.Get())
		}
		value := single.Get()
		if value == "" {
			return choiceSnapshot[string](nil)
		}
		return choiceSnapshot([]string{value})
	})
	type labelUpdate struct {
		source   *optionSource[string]
		selected *choiceValues[string]
	}
	ui.Watch(func() labelUpdate { return labelUpdate{m.source.Get(), m.selected.Get()} }, func(v, _ labelUpdate) {
		old := m.labels.Peek()
		next := make(map[string]string, len(v.selected.keys))
		for _, key := range v.selected.keys {
			label, known := old[key]
			if at, exists := v.source.index[key]; exists {
				label = v.source.items[at].Label
			} else if !known {
				label = key
			}
			next[key] = label
		}
		m.labels.Set(next)
	})
	// Only the editable menu needs search records. Plain Select and
	// filtered result rows use their typed keys directly.
	records := ui.NewMemo(func() *choiceSearchData {
		items := m.source.Get().items
		data := &choiceSearchData{kind: searchOptions, candidates: len(items), records: make([]choiceSearchRecord, len(items))}
		for i, item := range items {
			data.records[i] = choiceSearchRecord{id: item.Value, label: item.Label, description: item.Description}
		}
		return data
	})
	search := newChoiceSearch(func() choiceSearchKey {
		o := opts()
		isOpen, filter := open.Get(), m.filtering.Get()
		term := query.Get()
		if !isOpen || !filter || o.ExternalFilter {
			return choiceSearchKey{}
		}
		return choiceSearchFor(records.Get(), term, o.FilterFields, o.SearchExecution)
	})
	createLabel := namedMessage("createItem", func() string { return strings.TrimSpace(query.Get()) })
	type createOptions struct{ enabled, always, top, loading bool }
	creation := ui.NewMemo(func() createOptions {
		o := opts()
		return createOptions{o.OnCreate != nil, o.CreateWhenAlways, o.CreateAtTop, o.Loading}
	})
	m.view = ui.NewMemo(func() *inputMenuView {
		src, st, o := m.source.Get(), search.state(), creation.Get()
		if st.pending || st.active && (st.result == nil || st.result.index == nil || st.result.index.data != records.Get()) {
			return &inputMenuView{source: newOptionSource[string](nil), pending: true}
		}
		visible := src.items
		if st.active {
			visible = make([]Option[string], len(st.result.indices))
			for i, at := range st.result.indices {
				visible[i] = src.items[at]
			}
		}
		result := &inputMenuView{source: src}
		term := strings.TrimSpace(query.Get())
		if !o.loading && o.enabled && term != "" && (o.always || len(visible) == 0) {
			if _, exists := src.index[term]; !exists {
				id := "\x00nui:create"
				for {
					if _, exists := src.index[id]; !exists {
						break
					}
					id += "_"
				}
				result.createID, result.query = id, term
				entry := Option[string]{Value: id, Label: createLabel()}
				visible = slices.Clone(visible)
				if o.top {
					visible = append([]Option[string]{entry}, visible...)
				} else {
					visible = append(visible, entry)
				}
			}
		}
		if st.active || result.createID != "" {
			result.source = newOptionSource(visible)
		}
		return result
	})
	m.root = ui.Column().Style(s.MinWidth(0), s.Gap(4)).Disabled(func() bool { return opts().Disabled })
	m.root.Children(func() {
		if many != nil {
			ui.Show(func() bool { return len(m.selected.Get().keys) > 0 }, m.makeTags)
		}
		m.input = ui.TextInputBase(query)
		bindFormEditor(t, m.input)
		m.input.Role(ui.RoleComboBox).Expanded(open).Style(s.Width(s.Fill))
		in := func() InputOptions {
			o := opts()
			v := o.InputOptions
			if v.Trailing == nil {
				v.Trailing = lucide.ChevronDown()
			}
			changed := v.OnChange
			v.OnChange = func(text string) {
				// Blur can commit an IME edit. Report it without reopening
				// the popup and taking focus back from the next control.
				if m.input.Focused() && !ui.Untrack(opts).ReadOnly {
					m.filtering.Set(true)
					open.Set(true)
				}
				if changed != nil {
					changed(text)
				}
			}
			return v
		}
		_, static := props.(InputMenuOptions)
		field := textField{t: t, value: query, opts: in, static: static, id: ComponentInputMenu, e: m.input.Element, placeholder: func(v func() string) { m.input.Placeholder(v) }, readOnly: func(v func() bool) { m.input.ReadOnly(v) }, maxLength: func(n int) { m.input.MaxLength(n) }, clear: m.clear, extraClear: func() bool { return len(m.selected.Get().keys) > 0 }, clearIcon: func() *ui.SVG { return opts().ClearIcon }, toggle: func() {
			o := ui.Untrack(opts)
			if !o.ReadOnly {
				m.input.Focus()
				m.filtering.Set(false)
				open.Set(!open.Peek())
			}
		}}
		// A combobox query is presentation. Only free text can be submitted
		// independently of the selected IDs.
		field.freeText = func() bool { return opts().AllowCustom }
		field.make(props)
	})
	visibleSource := ui.NewMemo(func() *optionSource[string] { return m.view.Get().source })
	m.rows = newOptionRows(t, ComponentInputMenu, m.input.Element, visibleSource.Get, func() optionRowsOptions {
		o := opts()
		return optionRowsOptions{label: o.Label, empty: o.EmptyText, size: t.sizeIn(o.Size), disabled: o.Disabled || o.ReadOnly, loading: o.Loading || m.view.Get().pending, highlightOnHover: valueOr(o.HighlightOnHover, true), selectedIcon: o.SelectedIcon, slots: o.Slots}
	}, func(key string) bool { _, ok := m.selected.Get().positions[key]; return ok }, m.choose)
	ui.Watch(query.Get, func(value, _ string) {
		if m.quiet != nil {
			quiet := *m.quiet
			m.quiet = nil
			if value == quiet {
				return
			}
		}
		o := ui.Untrack(opts)
		if m.input.Focused() && !o.ReadOnly && !o.Disabled {
			m.filtering.Set(true)
			open.Set(true)
		}
	})
	ui.Watch(m.selected.Get, func(v, _ *choiceValues[string]) {
		if m.tagFocused != "" {
			if _, exists := v.positions[m.tagFocused]; !exists {
				m.tagFocused = ""
				m.input.Focus()
			}
		}
	})
	// Selection and option publications refresh an unfocused display silently.
	ui.Watch(func() string {
		if single == nil {
			m.labels.Get()
			return ""
		}
		return m.labels.Get()[single.Get()]
	}, func(label, _ string) {
		o := ui.Untrack(opts)
		if single != nil && !m.input.Focused() && first.SearchTerm == nil && valueOr(o.ResetSearchTermOnSelect, true) {
			m.setQuery(label)
		}
	})
	ui.Watch(func() struct{ on, disabled bool } {
		o := opts()
		return struct{ on, disabled bool }{open.Get(), o.Disabled || o.ReadOnly}
	}, func(v, _ struct{ on, disabled bool }) {
		if v.disabled {
			if open.Peek() {
				open.Set(false)
			}
			return
		}
		if v.on {
			m.input.Focus()
			if !m.input.Focused() {
				open.Set(false)
				return
			}
			m.rows.start(m.preferred(), false)
		}
	})
	ui.Watch(m.root.FocusWithin, func(focused, was bool) {
		o := ui.Untrack(opts)
		if !focused && was {
			open.Set(false)
			if valueOr(o.ResetSearchTermOnBlur, true) && !o.AllowCustom {
				m.restoreQuery()
			}
		}
	})
	ui.Watch(m.input.Focused, func(focused, was bool) {
		if focused && !was && valueOr(ui.Untrack(opts).OpenOnFocus, false) && !ui.Untrack(opts).ReadOnly {
			m.filtering.Set(false)
			open.Set(true)
		}
	})
	m.input.OnClick(func() {
		o := ui.Untrack(opts)
		if valueOr(o.OpenOnClick, false) && !o.ReadOnly {
			m.filtering.Set(false)
			open.Set(true)
		}
	})
	m.input.OnTextKey(m.key)
	m.input.OnSubmit(func() {
		o := ui.Untrack(opts)
		if o.AllowCustom && o.OnSubmit != nil {
			o.OnSubmit(query.Peek())
		}
	})
	ui.Watch(m.view.Get, func(v, _ *inputMenuView) {
		if !open.Peek() {
			return
		}
		if v.pending {
			m.rows.active.Set(Optional[string]{})
			return
		}
		if m.filtering.Peek() {
			m.rows.start(Optional[string]{}, false)
		} else {
			if current := m.rows.active.Peek(); !current.Set {
				m.rows.start(m.preferred(), false)
			}
		}
	})
	Popover(t, m.input.Element, open, func() PopoverOptions {
		o := opts()
		p := o.Popup
		p.Disabled = p.Disabled || o.Disabled || o.ReadOnly
		p.MatchAnchor = true
		if !p.MaxHeight.Set {
			p.MaxHeight = Set(float32(240))
		}
		p.Slots = mergeSlots(p.Slots, Slots{Panel: s.Of(s.Padding(t.Get().spacing(4)), s.Gap(0), o.Slots[Panel])})
		return p
	}, func() {
		m.rows.make().Style(s.MaxHeight(func() float32 { return max(0, valueOr(opts().Popup.MaxHeight, float32(240))-t.Get().spacing(8)) }))
	})
	return &InputMenuElement{Element: m.root, Input: m.input}
}

func (m *inputMenu) setQuery(value string) {
	if value == m.query.Peek() {
		return
	}
	m.quiet = &value
	m.query.Set(value)
}
func (m *inputMenu) restoreQuery() {
	if m.many != nil {
		m.setQuery("")
	} else {
		m.setQuery(m.labels.Peek()[m.single.Peek()])
	}
	m.filtering.Set(false)
}
func (m *inputMenu) preferred() Optional[string] {
	for _, key := range m.selected.Peek().keys {
		if _, ok := m.view.Peek().source.enabled(key); ok {
			return Set(key)
		}
	}
	return Optional[string]{}
}
func (m *inputMenu) clear() {
	if m.query.Peek() != "" {
		empty := ""
		m.quiet = &empty
		m.input.ReplaceText(0, math.MaxInt, "")
	}
	o := ui.Untrack(m.opts)
	if o.Mode == InputMenuAutocomplete || valueOr(o.ResetModelValueOnClear, true) {
		if m.many != nil {
			if len(m.selected.Peek().keys) > 0 {
				m.many.Set(nil)
				if o.OnValuesChange != nil {
					o.OnValuesChange()
				}
			}
		} else {
			m.single.Set("")
		}
	}
	m.open.Set(false)
	m.filtering.Set(false)
}
func (m *inputMenu) choose(key string) {
	o, v := ui.Untrack(m.opts), m.view.Peek()
	if o.Disabled || o.ReadOnly || o.Loading || v.pending || !m.input.Focused() {
		return
	}
	if _, ok := v.source.enabled(key); !ok {
		return
	}
	if key == v.createID {
		if o.OnCreate != nil {
			o.OnCreate(v.query)
		}
		return
	}
	if m.many != nil {
		current := m.selected.Peek()
		next := slices.Clone(current.keys)
		if at, ok := current.positions[key]; ok {
			next = slices.Delete(next, at, at+1)
		} else {
			next = append(next, key)
		}
		m.many.Set(next)
		if valueOr(o.ResetSearchTermOnSelect, true) {
			m.setQuery("")
			m.filtering.Set(false)
		}
	} else {
		m.single.Set(key)
		if o.Mode == InputMenuAutocomplete || valueOr(o.ResetSearchTermOnSelect, true) {
			m.setQuery(v.source.items[v.source.index[key]].Label)
		}
		m.open.Set(false)
		m.filtering.Set(false)
	}
	if o.OnSelect != nil {
		o.OnSelect(key)
	}
	if m.many != nil && o.OnValuesChange != nil {
		o.OnValuesChange()
	}
}
func (m *inputMenu) key(k ui.TextKey) bool {
	o := ui.Untrack(m.opts)
	if m.input.Composing() || o.ReadOnly || k.Mods&^ui.Shift != 0 {
		return false
	}
	if m.many != nil && k.Key == ui.KeyTab && k.Mods == ui.Shift && len(m.selected.Peek().keys) > 0 {
		m.requestTag(len(m.selected.Peek().keys) - 1)
		return true
	}
	if k.Mods != 0 {
		return false
	}
	switch k.Key {
	case ui.KeyUp, ui.KeyDown:
		if !m.open.Peek() {
			m.filtering.Set(false)
			m.open.Set(true)
		} else if !m.view.Peek().pending {
			m.rows.move(k.Key, o.Loop)
		}
		return true
	case ui.KeyEnter:
		if m.open.Peek() {
			if m.view.Peek().pending {
				return true
			}
			if m.rows.active.Peek().Set {
				m.rows.activate()
				return true
			}
		}
	case ui.KeyEscape:
		if m.open.Peek() {
			m.open.Set(false)
			if valueOr(o.ResetSearchTermOnBlur, true) && !o.AllowCustom {
				m.restoreQuery()
			}
			return true
		}
	case ui.KeyBackspace:
		if m.many != nil && k.Text() == "" {
			values := m.selected.Peek().keys
			if len(values) > 0 {
				m.removeTag(values[len(values)-1])
				return true
			}
		}
	}
	return false
}
