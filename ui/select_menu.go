//go:build nui_legacy

package nui

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
)

// Split from listbox.go, listbox_data.go and listbox_parts.go as Listbox
// moved to MyGo 1.0 (task 5.3): SelectMenu, Listbox in Popover's popup
// under Select's trigger, which task 6.5 migrates with select.go.

type SelectMenuState struct {
	Open                                      bool
	Query                                     string
	Handle                                    ui.Handle
	QueryHandle                               ui.Handle
	Listbox                                   ListboxState
	clear                                     ui.Handle
	wasOpen                                   bool
	labels                                    map[string]string
	data                                      listboxItems
	labelSelection                            *SelectionState[string]
	labelSelectionRevision, labelDataRevision uint64
	creation                                  listboxCreation
	label                                     string
	filterCache                               listboxFilter
}
type SelectMenuOptions struct {
	ListboxOptions
	Color                                          Color
	Variant                                        Variant
	Size                                           Size
	SearchInput                                    Optional[bool]
	FocusSearch                                    Optional[bool]
	ResetSearchTermOnBlur, ResetSearchTermOnSelect Optional[bool]
	ResetModelValueOnClear                         Optional[bool]
	Placeholder                                    string
	Invalid                                        bool
	ErrorMessage                                   string
	SearchPlaceholder                              string
	Clearable, Loading, ExternalFilter             bool
	Leading, Trailing, LoadingIcon, ClearIcon      *ui.SVG
	Avatar                                         *AvatarOptions
	LoadingTrailing                                bool
	ShowTrailing                                   Optional[bool]
	ClearOptions                                   *ButtonOptions
	Error                                          string
	OnQuery                                        func(string)
	OnCreate                                       func(string)
	OnClear                                        func()
	OnOpenChange                                   func(bool)
	FilterFields                                   []string // label (default), description, value/id, group.
	CreateWhenAlways, CreateAtTop                  bool
	Popup                                          PopoverOptions
}

func SelectMenu(c *ui.Context, t Theme, value *SelectionState[string], s *SelectMenuState, o SelectMenuOptions) ui.Element {
	if s == nil || value == nil {
		panic("nui: SelectMenu requires value and state")
	}
	opened := &s.Open
	previousActive := s.Listbox.Active
	query := &s.Query
	if o.SearchTerm != nil {
		query = o.SearchTerm
	}
	setOpen := func(next bool) {
		if *opened != next {
			*opened = next
			if o.OnOpenChange != nil {
				o.OnOpenChange(next)
			}
		}
	}
	notifyQuery := func(value string) {
		s.Query = *query
		if o.OnQuery != nil {
			o.OnQuery(value)
		}
		if o.OnSearchTermChange != nil {
			o.OnSearchTermChange(value)
		}
	}
	items := &s.data
	resetQuery := func() {
		if *query == "" {
			return
		}
		*query = ""
		notifyQuery("")
	}
	if s.wasOpen && !*opened && valueOr(o.ResetSearchTermOnBlur, true) {
		resetQuery()
	}
	search := valueOr(o.SearchInput, true)
	config := selected(defaults(t, ComponentSelectMenu, ComponentTheme{Color: Primary, Variant: Outline, Size: MD}), ComponentTheme{Color: o.Color, Variant: o.Variant, Size: inheritedSize(t, o.Size)})
	root := ui.Column(c).MinWidth(0)
	s.filterCache.search.bind(c, root, s.Close)
	if !*opened {
		s.filterCache.search.pause()
	}
	activity := ui.Local(root, "activity", func() listboxActivity { return listboxActivity{} })
	if !*opened {
		activity.submitted = 0
	}
	finish(t, ComponentSelectMenu, Root, root, PartStyle{Gap: Set(t.spacing(4))}, o.Decoration)
	root.Children(func() {
		label := s.selectionLabel(value)
		placeholder := label == ""
		if placeholder {
			label = o.Placeholder
			if label == "" {
				label = message(c, "chooseOptions")
			}
		}
		anchor := ui.ButtonBase(c.Key("trigger")).FillWidth().MinWidth(0).FocusRing(false).Disabled(o.Disabled || t.field.Disabled).Bind(&s.Handle)
		name := o.Label
		if name == "" {
			name = label
		}
		anchor.Label(name)
		field := InputOptions{Label: o.Label, Invalid: o.Invalid, ErrorMessage: o.ErrorMessage}
		hover := anchor.Hovered() && !anchor.IsDisabled()
		styles := inputRecipe(t, config, anchor.FocusVisible(), hover, fieldInvalid(t, field))
		style := styles[Root]
		if o.Highlight && !fieldInvalid(t, field) {
			style.BorderWidth, style.BorderColor = Set(float32(1)), Set(inputColor(t, config.Color))
		}
		if hover {
			switch config.Variant {
			case Outline:
				style.Background = Set(t.Elevated)
			case Subtle:
				style.Background = Set(t.Accented.Alpha(.75))
			}
		}
		style.apply(anchor)
		t.fadeColors(c, anchor)
		if anchor.FocusVisible() && config.Variant != None {
			color := config.Color
			if fieldInvalid(t, field) {
				color = Error
			}
			anchor.Shadow(0, 0, 0, 3, inputFocusColor(t, color))
		}
		showClear := o.Clearable && value.Len() > 0 && !anchor.IsDisabled() && valueOr(o.ShowTrailing, true)
		if !showClear || o.ClearOptions != nil && (o.ClearOptions.Disabled || o.ClearOptions.Loading) {
			if s.clear.Focused(c) && !anchor.IsDisabled() {
				s.Handle.Focus(c)
			}
			s.clear.CancelFocus(c)
		}
		var clearAnchor ui.Element
		anchor.Children(func() {
			triggerOptions := SelectOptions{Leading: o.Leading, Trailing: o.Trailing, Avatar: o.Avatar, Loading: o.Loading, LoadingTrailing: o.LoadingTrailing, LoadingIcon: o.LoadingIcon}
			triggerOptions.Style = o.Style
			for _, part := range []Slot{Leading, Label, Trailing} {
				styles[part] = mergeStyle(mergeStyle(styles[part], t.components[ComponentSelectMenu].UI[part]), o.UI[part])
			}
			var trailing func() ui.Element
			if !valueOr(o.ShowTrailing, true) {
				trailing = func() ui.Element { return ui.Box(c.Key("trailing")).Hidden(true) }
			} else if showClear {
				trailing = func() ui.Element {
					size := config.Size
					if o.ClearOptions != nil && o.ClearOptions.Size != SizeDefault {
						size = o.ClearOptions.Size
					}
					m := buttonMetrics(t, size)
					clearAnchor = ui.Box(c.Key("trailing")).Size(m.Icon, m.Icon).Shrink(0)
					return clearAnchor
				}
			}
			selectTriggerContentWithTrailing(c, t, label, placeholder, triggerOptions, config.Size, styles, trailing)
		})
		if showClear {
			// A popup button is an accessibility leaf. Keep its clear action a
			// sibling, attached to the trailing slot, so it remains discoverable.
			selectMenuClear(c.Key("clear-control"), t, config.Size, o, &s.clear, func() {
				if valueOr(o.ResetModelValueOnClear, true) && value.Clear() {
					if o.OnChange != nil {
						o.OnChange()
					}
				}
				resetQuery()
				if *opened {
					if search && valueOr(o.FocusSearch, true) && (o.FilterInput == nil || !o.FilterInput.Disabled) {
						s.QueryHandle.Focus(c)
					} else {
						s.Listbox.List.Handle.Focus(c)
					}
				} else {
					s.Handle.Focus(c)
				}
				if o.OnClear != nil {
					o.OnClear()
				}
			}).AttachTo(clearAnchor, ui.AnchorCenter, ui.AnchorCenter)
		}
		fieldSemantics(c, anchor, t, field)
		anchor.Role(ui.RolePopUpButton).Value(label).Expanded(*opened)
		anchor.OnClick(func() { setOpen(!*opened) }).OnShortcut(0, ui.KeyDown, func() { setOpen(true) }).OnShortcut(0, ui.KeyUp, func() { setOpen(true) })
		// Group corners follow part styles and precede the caller's Style callback, as for Input.
		trigger := mergeStyle(t.components[ComponentSelectMenu].UI[Trigger], o.UI[Trigger])
		trigger.apply(anchor)
		applyGroup(c, anchor, t, mergeValue(style.Radius, trigger.Radius).Value)
		if o.Style != nil {
			o.Style(Trigger, anchor)
		}
		popup := o.Popup
		popup.MatchAnchor = true
		if !popup.MaxHeight.Set {
			popup.MaxHeight = Set(float32(240)) // Nuxt's max-h-60
		}
		// Nuxt's combobox content is flat: no padding around the search field and list.
		recipe := popupStyle(t)
		recipe.PaddingX, recipe.PaddingY, recipe.Gap = Set(float32(0)), Set(float32(0)), Set(float32(0))
		panel := popover(c.Key("popup"), t, anchor, opened, popup, recipe, func(inner Theme) {
			// The search field and list take the menu's Size and Color.
			inner.field.Size = config.Size
			inner = inner.WithComponent(ComponentListbox, ComponentTheme{Color: config.Color})
			m := optionRecipe(t, config.Size)
			used := float32(0)
			if search {
				input := InputOptions{Placeholder: o.SearchPlaceholder, Variant: None}
				if o.FilterInput != nil {
					input = *o.FilterInput
				}
				if input.Label == "" {
					input.Label = namedMessage(c, "searchNamed", o.Label)
				}
				if input.Placeholder == "" {
					input.Placeholder = o.SearchPlaceholder
					if input.Placeholder == "" {
						input.Placeholder = message(c, "searchOptions")
					}
				}
				if input.Variant == VariantDefault {
					input.Variant = None
				}
				if input.Size == SizeDefault {
					input.Size = config.Size
				}
				if input.Color == ColorDefault {
					input.Color = config.Color
				}
				if input.Disabled && s.QueryHandle.Focused(c) && !anchor.IsDisabled() {
					s.Listbox.List.Handle.Focus(c)
					s.QueryHandle.CancelFocus(c)
				}
				changed, submit, inputStyle := input.OnChange, input.OnSubmit, input.Style
				input.OnChange = func(value string) {
					activity.searchChanged = true
					activity.previousActive = previousActive
					if changed != nil {
						changed(value)
					}
					notifyQuery(value)
				}
				input.OnSubmit = func(value string) {
					activity.submitted++
					if submit != nil {
						submit(value)
					}
				}
				input.Style = func(frame, editor, leading, trailing ui.Element) {
					frame.FillWidth()
					editor.Bind(&s.QueryHandle).OnTextKey(func(k ui.TextKey) bool {
						// Input methods' filters withhold these keys; the guard covers a backend that lets one through.
						if !c.Resolve(s.QueryHandle).Composing() && k.Mods == 0 && (k.Key == ui.KeyDown || k.Key == ui.KeyUp) {
							s.Listbox.List.Handle.Focus(c)
							return true
						}
						return false
					})
					finish(t, ComponentSelectMenu, Editor, frame, PartStyle{}, o.Decoration)
					if inputStyle != nil {
						inputStyle(frame, editor, leading, trailing)
					}
				}
				bar := ui.Column(c.Key("search-bar")).MinWidth(0).Shrink(0).BorderWidth(0, 0, 1, 0).BorderColor(t.Border)
				bar.Children(func() {
					Input(c.Key("search"), inner, query, input)
				})
				bm := buttonMetrics(t, input.Size)
				used += bm.Line + 2*bm.Y + 1
				if !s.wasOpen {
					if valueOr(o.FocusSearch, true) && !input.Disabled {
						s.QueryHandle.Focus(c)
					} else {
						s.Listbox.List.Handle.Focus(c)
					}
				}
			} else {
				if !s.wasOpen || s.QueryHandle.Focused(c) {
					s.Listbox.List.Handle.Focus(c)
				}
				s.QueryHandle.CancelFocus(c)
			}
			visible := &s.data
			if !o.ExternalFilter && !o.IgnoreFilter && *query != "" {
				visible = s.filterCache.visible(&s.data, *query, o.FilterFields, o.SearchExecution)
			} else {
				s.filterCache.search.pause()
			}
			filtered := visible
			status := func(key, text string, color ui.Color) {
				e := statusText(c, key, text).TextColor(color).Shrink(0)
				optionItemStyle(t, m, false).apply(e)
				e.TextColor(color)
				used += m.Line + 2*m.Pad
			}
			if o.Loading && !s.filterCache.search.pending {
				status("status-loading", message(c, "loading"), t.Muted)
			}
			if o.Error != "" {
				status("status-error", o.Error, t.Error)
			}
			opts := o.ListboxOptions
			opts.Decoration = selectMenuListDecoration(t, o)
			opts.Color, opts.Size = config.Color, config.Size
			opts.Filter, opts.Loading, opts.IgnoreFilter = false, s.filterCache.search.pending, true
			opts.Highlight = false
			opts.SearchTerm = nil
			opts.submit, activity.submitted = activity.submitted, 0
			opts.resetHighlight, activity.searchChanged = activity.searchChanged, false
			opts.previousActive = activity.previousActive
			s.Listbox.Query = *query
			opts.Label = namedMessage(c, "optionsNamed", o.Label)
			if opts.EmptyText == "" && items.count() > 0 && filtered.count() == 0 {
				opts.EmptyText = emptyMessage(c, "noMatch", "noResults")
			}
			opts.embedded = true
			if !o.Multiple {
				opts.SelectionBehavior = SelectionReplace
			}
			opts.OnSelect = func(id string) {
				if valueOr(o.ResetSearchTermOnSelect, true) {
					resetQuery()
				}
				if !o.Multiple {
					setOpen(false)
				}
				if o.OnSelect != nil {
					o.OnSelect(id)
				}
			}
			create := !s.filterCache.search.pending && o.OnCreate != nil && strings.TrimSpace(*query) != "" && (o.CreateWhenAlways || filtered.count() == 0)
			if at, exists := visible.index[*query]; exists && visible.item(at).Kind == ListboxOption {
				create = false
			}
			if create {
				// The create entry is a row of the list, which the arrow keys reach,
				// as in Nuxt; activating it requests creation instead of selecting.
				visible = s.creation.prepare(&s.data, visible, namedMessage(c, "createItem", *query), o.CreateAtTop)
				filtered = visible
				createID := s.creation.id
				opts.actionID = createID
				opts.activate = func() {
					o.OnCreate(strings.TrimSpace(*query))
				}
				if o.OnHighlight != nil {
					opts.OnHighlight = func(id string) {
						if id == createID {
							id = *query
						}
						o.OnHighlight(id)
					}
				}
			}
			if opts.Height <= 0 {
				// The list fits its rows within the popup's maximum height.
				opts.Height = max(0, min(listboxContentHeight(t, config.Size, filtered, popup.MaxHeight.Value-used), popup.MaxHeight.Value-used))
				opts.heightSet = true
			}
			listbox(c.Key("choices"), inner, value, &s.Listbox, visible, opts).FillWidth()
		})
		if panel.Valid() && panel.Dismissed() && !*opened && o.OnOpenChange != nil {
			o.OnOpenChange(false)
		}
		if s.wasOpen && !*opened && valueOr(o.ResetSearchTermOnBlur, true) {
			resetQuery()
		}
		if !*opened {
			s.filterCache.search.pause()
		}
		s.Open, s.wasOpen, s.Query = *opened, *opened, *query
	})
	return root
}

// Creation is a separate action row, cached with its source and presentation.
// It is never inserted into the application's submitted business values.
type listboxCreation struct {
	data                         listboxItems
	source                       *listboxItems
	sourceRevision, fullRevision uint64
	label, id                    string
	top                          bool
}

func (s *listboxCreation) prepare(full, source *listboxItems, label string, top bool) *listboxItems {
	if s.source == source && s.sourceRevision == source.revision && s.fullRevision == full.revision && s.label == label && s.top == top {
		return &s.data
	}
	id := "\x00nui:create"
	for {
		if _, exists := full.index[id]; !exists {
			break
		}
		id += "_"
	}
	entry := ListboxItem{ID: id, Label: label}
	order := make([]int, 0, source.count()+1)
	if top {
		order = append(order, -1)
	}
	if source.order != nil {
		order = append(order, source.order...)
	} else {
		for i := range source.count() {
			order = append(order, i)
		}
	}
	if !top {
		order = append(order, -1)
	}
	s.data = listboxItems{items: source.items, order: order, action: &entry, revision: s.data.revision + 1}
	s.data.prepareRows()
	s.source, s.sourceRevision, s.fullRevision = source, source.revision, full.revision
	s.label, s.id, s.top = label, id, top
	return &s.data
}

func (s *SelectMenuState) selectionLabel(selection *SelectionState[string]) string {
	if s.labelSelection == selection && s.labelDataRevision == s.data.revision && s.labelSelectionRevision == selection.Revision() {
		return s.label
	}
	labels := make([]string, 0, selection.Len())
	cache := make(map[string]string, selection.Len())
	for _, id := range selection.values {
		label, known := s.labels[id]
		if at, ok := s.data.index[id]; ok {
			label = s.data.items[at].Label
		} else if !known {
			label = id
		}
		cache[id] = label
		if label != "" {
			labels = append(labels, label)
		}
	}
	s.labelSelection, s.labels = selection, cache
	s.labelDataRevision, s.labelSelectionRevision = s.data.revision, selection.Revision()
	s.label = strings.Join(labels, ", ")
	return s.label
}

func selectMenuClear(c *ui.Context, t Theme, size Size, o SelectMenuOptions, handle *ui.Handle, clear func()) ui.Element {
	root := ui.Row(c).AlignItems(ui.Center).Shrink(0)
	root.Children(func() {
		options := ButtonOptions{}
		if o.ClearOptions != nil {
			options = *o.ClearOptions
		}
		if options.Size == SizeDefault {
			options.Size = size
		}
		if options.Color == ColorDefault {
			options.Color = Neutral
		}
		if options.Variant == VariantDefault {
			options.Variant = LinkVariant
		}
		if options.AccessibleLabel == "" {
			options.AccessibleLabel = message(c, "clearSelection")
		}
		if options.Leading == nil {
			options.Leading = o.ClearIcon
			if options.Leading == nil {
				options.Leading = lucide.X()
			}
		}
		style := options.Style
		options.Style = func(button, label, leading, trailing ui.Element) {
			button.Bind(handle).Padding(0).Shrink(0)
			finish(t, ComponentSelectMenu, Close, button, PartStyle{}, o.Decoration)
			if style != nil {
				style(button, label, leading, trailing)
			}
		}
		Button(c.Key("clear"), t, "", options).KeepFocus().OnClick(clear)
	})
	return root
}

// Trigger parts and row parts have separate names, so styling the trigger's
// label, avatar, or container does not also resize or recolor popup rows.
func selectMenuListDecoration(t Theme, o SelectMenuOptions) Decoration {
	parts := [...]struct{ list, menu Slot }{
		{List, List}, {Item, Item}, {Leading, ItemLeadingSlot}, {Trailing, ItemTrailingSlot},
		{Label, Header}, {ItemLabelSlot, ItemLabelSlot}, {Body, Body}, {Description, Description},
		{Indicator, Indicator}, {SeparatorSlot, SeparatorSlot}, {EmptySlot, EmptySlot},
	}
	d := Decoration{UI: Styles{Root: {BorderWidth: Set(float32(0)), Radius: Set(float32(0)), Background: Set(ui.Transparent)}}}
	for _, part := range parts {
		d.UI[part.list] = mergeStyle(t.components[ComponentSelectMenu].UI[part.menu], o.UI[part.menu])
	}
	if o.Style != nil {
		d.Style = func(slot Slot, e ui.Element) {
			for _, part := range parts {
				if part.list == slot {
					o.Style(part.menu, e)
					return
				}
			}
		}
	}
	return d
}

func (s *SelectMenuState) Searching() bool { return s.filterCache.search.pending }

// Close dismisses the popup and cancels local search/focus requests without
// changing submitted data, the draft or selection.
func (s *SelectMenuState) Close() {
	s.Open, s.wasOpen = false, false
	s.filterCache.reset()
	s.Listbox.Close()
	s.Handle.CancelFocus()
	s.QueryHandle.CancelFocus()
}
