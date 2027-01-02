package nui

import (
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

// CommandAction is immutable application data, with an ID unique across the
// whole hierarchy. Publish a new slice when actions or their children change.
type CommandAction struct {
	// Key and Mods register a window shortcut; Kbds are the key caps shown,
	// which register nothing.
	Key                                     ui.Key
	Mods                                    ui.Modifiers
	Kbds                                    []string
	ID, Label, Description, Group, Keywords string
	Prefix, Suffix, Placeholder             string
	Icon                                    *ui.SVG
	Avatar                                  *AvatarOptions
	Chip                                    *ChipOptions
	Loading, Active, Disabled               bool
	Children                                []CommandAction
	OnSelect                                func()
	Decoration
}

// CommandEvent names a leaf command before it runs.
type CommandEvent struct {
	ID        string
	prevented bool
}

// PreventDefault cancels the command and leaves the palette open.
func (e *CommandEvent) PreventDefault() { e.prevented = true }

// CommandResults is one application-owned publication. Query and Parent name
// what its items answer. Pending, errors and mismatched answers cannot activate.
// The application cancels requests and rejects stale completions before Set.
type CommandResults struct {
	Query, Parent string
	Items         []CommandAction
	Pending       bool
	Error         string
}
type CommandPaletteOptions struct {
	Title, Placeholder                                      string
	Limit                                                   int
	ShortcutKey                                             ui.Key
	ShortcutMods                                            ui.Modifiers
	DisableShortcut, Disabled                               bool
	Size                                                    Size
	SearchDelay                                             time.Duration
	SearchExecution                                         SearchExecution
	FilterFields                                            []string
	IgnoreFilter, PreserveGroupOrder                        bool
	Autofocus, SearchInput, Back                            Optional[bool]
	SearchInputOptions                                      *InputOptions
	Icon, ChildrenIcon, BackIcon, LoadingIcon, SelectedIcon *ui.SVG
	ShowIcon                                                Optional[bool]
	Loading, Loop                                           bool
	HighlightOnHover                                        Optional[bool]
	BackOptions                                             *ButtonOptions
	EmptyText                                               string
	BuildEmpty                                              func(Theme, func() string)
	OnSearchTermChange, OnHighlight, OnParentChange         func(string)
	// OnSelectEvent runs before a leaf command and can cancel it.
	OnSelectEvent func(*CommandEvent)
	CloseOnSelect Optional[bool]
	// Results switches to application-filtered publications; nil uses local search.
	Results  *ui.Signal[CommandResults]
	OnSelect func(string)
	// Modal configures the surrounding dialog. Its Title must stay empty: the
	// palette's own Title names the dialog.
	Modal ModalOptions
	Decoration
}
type CommandPaletteProps interface {
	CommandPaletteOptions | func() CommandPaletteOptions
}

type commandLevel struct{ id, label, placeholder string }
type commandShortcut struct {
	id   string
	key  ui.Key
	mods ui.Modifiers
}
type commandLevelSource struct {
	items  []CommandAction
	search *choiceSearchData
}
type commandSource struct {
	levels    map[string]*commandLevelSource
	byID      map[string]CommandAction
	shortcuts []commandShortcut
}

func newCommandSource(actions []CommandAction) *commandSource {
	src := &commandSource{levels: map[string]*commandLevelSource{}, byID: map[string]CommandAction{}}
	seen := map[string]bool{}
	var add func([]CommandAction, string, int, bool)
	add = func(actions []CommandAction, parent string, depth int, disabled bool) {
		if depth > 32 {
			panic("nui: CommandPalette nesting exceeds 32")
		}
		level := &commandLevelSource{items: make([]CommandAction, len(actions)), search: &choiceSearchData{kind: searchCommands, candidates: len(actions), records: make([]choiceSearchRecord, len(actions))}}
		for i, a := range actions {
			checkID(seen, a.ID, "CommandPalette")
			a.Disabled = a.Disabled || disabled
			level.items[i] = a
			src.byID[a.ID] = a
			level.search.records[i] = choiceSearchRecord{id: a.ID, label: a.Label, description: a.Description, suffix: a.Suffix, keywords: a.Keywords, group: a.Group}
			if len(a.Children) > 0 {
				add(a.Children, a.ID, depth+1, a.Disabled)
			} else if a.Key != ui.KeyUnknown {
				src.shortcuts = append(src.shortcuts, commandShortcut{a.ID, a.Key, a.Mods})
			}
		}
		src.levels[parent] = level
	}
	add(actions, "", 0, false)
	return src
}

type commandExternal struct {
	source             *commandSource
	query, parent, err string
	pending            bool
}
type commandFilter struct {
	limit            int
	fields           choiceSearchFields
	ignore, preserve bool
	delay            time.Duration
	execution        SearchExecution
}
type commandMatch struct {
	action CommandAction
	marks  commandMarks
}
type commandView struct {
	source             *commandLevelSource
	matches            []commandMatch
	byID               map[string]commandMatch
	query, parent, err string
	pending            bool
	external           *commandExternal
	key                choiceSearchKey
}
type commandPalette struct {
	defaultTitle func() string
	t            Theme
	c            *ui.Context
	opts         func() CommandPaletteOptions
	open         *ui.Signal[bool]
	query        *ui.Signal[string]
	path         *ui.Signal[[]commandLevel]
	source       *ui.Memo[*commandSource]
	external     *ui.Memo[*commandExternal]
	filter       *ui.Memo[commandFilter]
	desired      *ui.Memo[*commandView]
	shown        *ui.Signal[*commandView]
	selected     *ui.Signal[string]
	list         *listbox
	input        *ui.TextInputElement
	closed       bool
}

// CommandPalette binds opening and query signals to a native modal launcher.
// Keep the component mounted for its shortcuts; the open content and its local
// search worker are released on close. Durable state belongs to the application.
func CommandPalette[I ui.ListValue[CommandAction], P CommandPaletteProps](t Theme, open *ui.Signal[bool], query *ui.Signal[string], actions I, props P) {
	if open == nil || query == nil {
		panic("nui: CommandPalette requires open and query signals")
	}
	original := options[CommandPaletteOptions](props)
	opts := func() CommandPaletteOptions {
		o := original()
		if o.Modal.Title != "" {
			panic("nui: CommandPalette does not support Modal.Title; use Title")
		}
		return o
	}
	p := &commandPalette{defaultTitle: message("commandPalette"), t: t, c: ui.Current(), opts: opts, open: open, query: query, path: ui.NewSignalFunc([]commandLevel{}, slices.Equal), selected: ui.NewSignal("")}
	get := listOf[CommandAction](actions)
	p.source = ui.NewMemo(func() *commandSource { return newCommandSource(get()) })
	resultSignal := ui.NewMemo(func() *ui.Signal[CommandResults] { return opts().Results })
	p.external = ui.NewMemo(func() *commandExternal {
		sig := resultSignal.Get()
		if sig == nil {
			return nil
		}
		r := sig.Get()
		return &commandExternal{newCommandSource(r.Items), r.Query, r.Parent, r.Error, r.Pending}
	})
	p.filter = ui.NewMemo(func() commandFilter {
		o := opts()
		if o.SearchDelay < 0 {
			panic("nui: CommandPalette SearchDelay must be non-negative")
		}
		if o.SearchExecution > SearchBackground {
			panic("nui: invalid search execution policy")
		}
		return commandFilter{commandLimit(o.Limit), choiceFields(searchCommands, o.FilterFields), o.IgnoreFilter, o.PreserveGroupOrder, o.SearchDelay, o.SearchExecution}
	})
	ui.OnCleanup(func() { p.closed = true })
	p.shortcuts()
	// Data replacement can remove a local navigation level. Remote publications
	// describe only their current level; their ancestry stays in the instance.
	ui.Watch(p.source.Get, func(src, _ *commandSource) {
		if p.external.Peek() != nil {
			return
		}
		path := p.path.Peek()
		next := make([]commandLevel, 0, len(path))
		parent := ""
		for _, level := range path {
			srcLevel := src.levels[parent]
			if srcLevel == nil || !slices.ContainsFunc(srcLevel.items, func(a CommandAction) bool { return a.ID == level.id }) {
				break
			}
			a := src.byID[level.id]
			if len(a.Children) == 0 {
				break
			}
			next = append(next, commandLevel{a.ID, a.Label, a.Placeholder})
			parent = a.ID
		}
		p.path.Set(next)
		if len(next) < len(path) {
			p.parentChanged()
		}
	})
	Modal(t, open, func() ModalOptions {
		o := opts()
		mo := o.Modal
		mo.Title = p.title()
		mo.Slots = commandModalSlots(t, o)
		return mo
	}, func(inner Theme) {
		p.shortcuts()
		p.mount(inner)
	})
}
func (p *commandPalette) title() string {
	if v := p.opts().Title; v != "" {
		return v
	}
	return p.defaultTitle()
}
func (p *commandPalette) parent() string {
	path := p.path.Get()
	if len(path) > 0 {
		return path[len(path)-1].id
	}
	return ""
}
func (p *commandPalette) parentPeek() string {
	path := p.path.Peek()
	if len(path) > 0 {
		return path[len(path)-1].id
	}
	return ""
}
func (p *commandPalette) disabled() bool {
	return ui.Untrack(p.opts).Disabled || ui.Untrack(p.t.disabledIn)
}
func (p *commandPalette) parentChanged() {
	if fn := ui.Untrack(p.opts).OnParentChange; fn != nil {
		fn(p.parentPeek())
	}
}
func (p *commandPalette) clearQuery() {
	if p.query.Peek() != "" {
		p.query.Set("")
		if fn := ui.Untrack(p.opts).OnSearchTermChange; fn != nil {
			fn("")
		}
	}
}
func (p *commandPalette) back() {
	path := p.path.Peek()
	if len(path) == 0 || p.disabled() {
		return
	}
	p.path.Set(slices.Clone(path[:len(path)-1]))
	p.clearQuery()
	p.parentChanged()
	p.focus()
}
func (p *commandPalette) focus() {
	if p.input != nil {
		p.input.Focus()
	} else if p.list != nil {
		p.list.holder.Focus()
	}
}
func (p *commandPalette) shortcuts() {
	type opening struct {
		key     ui.Key
		mods    ui.Modifiers
		enabled bool
	}
	ui.DynamicOn(func() opening {
		o := p.opts()
		key, mods := o.ShortcutKey, o.ShortcutMods
		if key == ui.KeyUnknown {
			key, mods = ui.KeyK, ui.Ctrl
		}
		return opening{key, mods, !o.DisableShortcut}
	}, func(k opening) {
		if k.enabled {
			ui.Shortcut(k.mods, k.key, func() {
				if !p.closed && !p.disabled() {
					p.open.Set(!p.open.Peek())
				}
			})
		}
	})
	ui.For(func() []commandShortcut { return p.source.Get().shortcuts }, func(k commandShortcut) commandShortcut { return k }, func(k commandShortcut) {
		ui.Shortcut(k.mods, k.key, func() { p.activate(k.id, true) })
	})
}
func (p *commandPalette) activate(id string, shortcut bool) bool {
	if p.closed || p.disabled() {
		return false
	}
	src, q, open, parent := p.source.Peek(), p.query.Peek(), p.open.Peek(), p.parentPeek()
	var a CommandAction
	var view *commandView
	if shortcut {
		a = src.byID[id]
	} else {
		if !open || p.desired == nil {
			return false
		}
		view = p.desired.Peek()
		if view.pending || view.err != "" || view.query != q || view.parent != parent {
			return false
		}
		match, ok := view.byID[id]
		if !ok {
			return false
		}
		a = match.action
	}
	if a.ID == "" || a.Disabled {
		return false
	}
	if len(a.Children) > 0 {
		if shortcut {
			return false
		}
		p.path.Set(append(slices.Clip(p.path.Peek()), commandLevel{a.ID, a.Label, a.Placeholder}))
		p.clearQuery()
		p.parentChanged()
		p.focus()
		return true
	}
	event := CommandEvent{ID: id}
	o := ui.Untrack(p.opts)
	if o.OnSelectEvent != nil {
		o.OnSelectEvent(&event)
	}
	if event.prevented || p.closed || p.disabled() || p.source.Peek() != src || p.query.Peek() != q || p.open.Peek() != open || p.parentPeek() != parent {
		return false
	}
	if !shortcut && p.desired.Peek() != view {
		return false
	}
	p.selected.Set(id)
	if valueOr(o.CloseOnSelect, true) {
		p.open.Set(false)
	}
	if a.OnSelect != nil {
		a.OnSelect()
	}
	if o.OnSelect != nil {
		o.OnSelect(id)
	}
	return true
}
func commandKeysEqual(a, b choiceSearchKey) bool { a.delay, b.delay = 0, 0; return a == b }
func commandLabel(a CommandAction) string {
	parts := []string{}
	for _, v := range []string{a.Prefix, a.Label, a.Suffix} {
		if v != "" {
			parts = append(parts, v)
		}
	}
	return strings.Join(parts, " ")
}

func (p *commandPalette) startSearch() {
	level := ui.NewMemo(func() *commandLevelSource {
		src, parent := p.source.Get(), p.parent()
		if value := src.levels[parent]; value != nil {
			return value
		}
		return src.levels[""]
	})
	key := ui.NewMemo(func() choiceSearchKey {
		config := p.filter.Get()
		src := level.Get()
		q := p.query.Get()
		if p.external.Get() != nil || config.ignore {
			return choiceSearchKey{}
		}
		normalized := choiceQuery(searchCommands, q)
		if normalized == "" {
			return choiceSearchKey{}
		}
		return choiceSearchKey{data: src.search, fields: config.fields, query: normalized, execution: config.execution, limit: config.limit, delay: config.delay}
	})
	search := newChoiceSearch(key.Get)
	p.desired = ui.NewMemo(func() *commandView {
		q, parent, config := p.query.Get(), p.parent(), p.filter.Get()
		out := &commandView{query: q, parent: parent, byID: map[string]commandMatch{}}
		ext := p.external.Get()
		out.external = ext
		src := level.Get()
		var indices []int
		var marks map[int]commandMarks
		if ext != nil {
			out.pending = ext.pending || ext.query != q || ext.parent != parent
			if out.pending {
				return out
			}
			out.err = ext.err
			if out.err != "" {
				return out
			}
			src = ext.source.levels[""]
		} else {
			expected := key.Get()
			out.key = expected
			if expected.data != nil {
				state := search.state()
				if state.pending || state.result == nil || !commandKeysEqual(state.result.key, expected) {
					out.pending = true
					out.source = src
					return out
				}
				indices, marks = state.result.indices, state.result.commandMarks
			}
		}
		out.source = src
		if indices == nil && (ext != nil || out.key.data == nil) {
			indices = make([]int, min(config.limit, len(src.items)))
			for i := range indices {
				indices[i] = i
			}
		}
		indices = indices[:min(config.limit, len(indices))]
		order := []string{}
		groups := map[string][]commandMatch{}
		for _, at := range indices {
			a := src.items[at]
			if _, ok := groups[a.Group]; !ok {
				order = append(order, a.Group)
			}
			groups[a.Group] = append(groups[a.Group], commandMatch{a, marks[at]})
		}
		if config.preserve {
			first := []string{}
			seen := map[string]bool{}
			for _, a := range src.items {
				if !seen[a.Group] && len(groups[a.Group]) > 0 {
					first = append(first, a.Group)
					seen[a.Group] = true
				}
			}
			order = first
		}
		for _, group := range order {
			for _, match := range groups[group] {
				out.matches = append(out.matches, match)
				out.byID[match.action.ID] = match
			}
		}
		return out
	})
	p.shown = ui.NewSignal(&commandView{byID: map[string]commandMatch{}})
	ui.Watch(p.desired.Get, func(next, _ *commandView) {
		prior := p.shown.Peek()
		if next.pending && prior.parent == next.parent && (next.external != nil || prior.source == next.source) {
			return
		} else {
			p.shown.Set(next)
			if !next.pending {
				p.selected.Set("")
			}
		}
	})
}
