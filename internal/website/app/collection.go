package app

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
	"github.com/josexy/nuxt-ui-go/internal/showcaseui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

const maxItems = 100

// Keep each row's identity outside the JSON slice. The user may change
// its label or ID, or move it while an editor in the row has focus.
type entryKey struct {
	id     string
	serial int
}

func rowKeys(items []any) []entryKey {
	keys := make([]entryKey, len(items))
	for i, v := range items {
		id, _ := object(v)["ID"].(string)
		keys[i] = entryKey{id, i + 1}
	}
	return keys
}

// A list is published as a complete value. While editing a struct row
// expose only its overrides so resetting one field restores the authored
// value and does not discard sibling fields or Go-owned builders.
func changedFields(value, base map[string]any) map[string]any {
	patch := map[string]any{}
	for k, v := range value {
		if prev, exists := base[k]; !exists || !reflect.DeepEqual(prev, v) {
			patch[k] = v
		}
	}
	return patch
}
func swapped[T any](values []T, i, j int) []T {
	cp := slices.Clone(values)
	cp[i], cp[j] = cp[j], cp[i]
	return cp
}
func (n fieldNode) array(t nui.Theme) {
	n.group(t, func() string { return fmt.Sprintf("%s · %d", n.text("items"), len(list(n.value()))) }, func(t nui.Theme) {
		start := list(ui.Untrack(n.value))
		keys := ui.NewSignalFunc(rowKeys(start), slices.Equal)
		serial := len(start)
		// Reset or an external replacement can change the length.
		type shape struct {
			length     int
			overridden bool
		}
		ui.Watch(func() shape { return shape{len(list(n.value())), n.overridden()} }, func(v, old shape) {
			length := v.length
			if len(keys.Peek()) != length || old.overridden && !v.overridden {
				keys.Set(rowKeys(list(ui.Untrack(n.value))))
				serial = max(length, serial)
			}
		})
		item := schemas()[n.schema.Item]
		if item.Kind == "text" && len(n.schema.Choices) > 0 {
			item.Choices = n.schema.Choices
		}
		fixed := n.schema.Length != 0
		ui.For(keys.Get, func(k entryKey) entryKey { return k }, func(k entryKey) {
			index := func() int { return slices.Index(keys.Get(), k) }
			at := func() any {
				values := list(n.value())
				i := index()
				if i < 0 || i >= len(values) {
					return nil
				}
				return values[i]
			}
			current := n
			current.schema = item
			current.depth++
			current.path = fmt.Sprintf("%s[%d]", n.path, k.serial)
			defaults := func() any {
				if n.fallback == nil {
					return nil
				}
				rows := list(n.fallback())
				if k.id != "" {
					for _, row := range rows {
						if object(row)["ID"] == k.id {
							return row
						}
					}
				} else if k.serial <= len(rows) {
					return rows[k.serial-1]
				}
				return nil
			}
			current.get = func() (any, bool) {
				v := at()
				if item.Kind == "object" {
					delta := changedFields(object(v), object(defaults()))
					return delta, len(delta) > 0
				}
				return v, true
			}
			current.fallback = defaults
			current.put = func(value any, set bool) {
				values := slices.Clone(list(ui.Untrack(n.value)))
				i := ui.Untrack(index)
				if item.Kind == "object" {
					base := map[string]any{}
					maps.Copy(base, object(ui.Untrack(defaults)))
					if set {
						maps.Copy(base, object(value))
					}
					value = base
				} else if !set {
					value = initial(item, false)
				}
				values[i] = value
				n.set(values)
			}
			ui.Column().Style(s.Gap(5), s.MinWidth(0), s.PaddingY(6)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(4), s.MinWidth(0)).Children(func() {
					ui.Text(func() string {
						label := fmt.Sprintf("#%d", index()+1)
						for _, field := range []string{"Label", "Title", "ID"} {
							if text, ok := object(at())[field].(string); ok && text != "" {
								return label + "  " + text
							}
						}
						return label
					}).Style(s.Grow(1), s.SingleLine(true), s.MinWidth(0), s.FontWeight(600))
					var arrows [2]ui.Element
					var cancel func()
					ui.OnCleanup(func() {
						if cancel != nil {
							cancel()
						}
					})
					for direction, delta := range []int{-1, 1} {
						name, icon := "moveUp", lucide.ChevronUp()
						if delta > 0 {
							name, icon = "moveDown", lucide.ChevronDown()
						}
						nui.Button(t, "", func() nui.ButtonOptions {
							pos := index() + delta
							return nui.ButtonOptions{AccessibleLabel: fmt.Sprintf("%s %d", n.text(name), index()+1), Leading: icon, Square: true, Variant: nui.Ghost, Size: nui.XS, Color: nui.Neutral, Disabled: n.disabled() || pos < 0 || pos >= len(keys.Get())}
						}).Ref(&arrows[direction]).OnClick(func() {
							i := ui.Untrack(index)
							values := list(ui.Untrack(n.value))
							keys.Set(swapped(keys.Peek(), i, i+delta))
							n.set(swapped(values, i, i+delta))
							if i+2*delta < 0 || i+2*delta >= len(values) {
								// The opposite arrow becomes enabled on the next layout.
								if cancel != nil {
									cancel()
								}
								ring := arrows[direction].FocusVisible()
								cancel = n.c.After(0, func() { arrows[1-direction].Focus(ui.FocusOptions{FocusVisible: ring}) })
							}
						})
					}
					if !fixed {
						n.remove(t, func() string { return fmt.Sprint(index() + 1) }, func() {
							i := ui.Untrack(index)
							values := list(ui.Untrack(n.value))
							keys.Set(slices.Delete(slices.Clone(keys.Peek()), i, i+1))
							n.set(slices.Delete(slices.Clone(values), i, i+1))
						})
					}
				})
				current.control(t)
			})
		})
		if fixed {
			return
		}
		if item.Type == "nui.FieldGroupItem" {
			note(t, n.label("configuredInGo"))
			return
		}
		nui.Button(t, n.label("add"), func() nui.ButtonOptions {
			return nui.ButtonOptions{Leading: lucide.Plus(), Size: nui.SM, Variant: nui.Outline, Disabled: n.disabled() || len(keys.Get()) >= maxItems}
		}).OnClick(func() {
			values := list(ui.Untrack(n.value))
			if len(values) >= maxItems {
				return
			}
			serial++
			next := initial(item, true)
			if item.Kind == "text" && len(item.Choices) > 0 {
				next = item.Choices[0]
			}
			if slices.ContainsFunc(item.Fields, func(f showcase.ValueField) bool { return f.Name == "ID" }) {
				for {
					id := fmt.Sprintf("item-%d", serial)
					if !slices.ContainsFunc(values, func(v any) bool { return object(v)["ID"] == id }) {
						object(next)["ID"] = id
						break
					}
					serial++
				}
			}
			keys.Set(append(slices.Clone(keys.Peek()), entryKey{serial: serial}))
			n.set(append(slices.Clone(values), next))
		})
	})
}
func (n fieldNode) remove(t nui.Theme, name func() string, remove func()) {
	nui.Button(t, "", func() nui.ButtonOptions {
		return nui.ButtonOptions{AccessibleLabel: n.text("remove") + " " + name(), Leading: lucide.X(), Square: true, Variant: nui.Ghost, Size: nui.XS, Color: nui.Neutral, Disabled: n.disabled()}
	}).OnClick(remove)
}

func (n fieldNode) mapping(t nui.Theme) {
	sc := n.schema
	n.group(t, func() string { return fmt.Sprintf("%s · %d", n.text("items"), len(object(n.value()))) }, func(t nui.Theme) {
		keys := func() []string { return slices.Sorted(maps.Keys(object(n.value()))) }
		ui.For(keys, func(key string) string { return key }, func(key string) {
			member := n
			member.depth++
			member.schema = schemas()[sc.Item]
			member.path = n.path + "." + key
			member.get = func() (any, bool) { v, ok := object(n.value())[key]; return v, ok }
			member.fallback = nil
			member.put = func(v any, set bool) {
				m := object(ui.Untrack(n.value))
				next := withMember(m, key, v, set)
				n.put(next, sc.Kind != "slots" || len(next) > 0)
			}
			ui.Row().Style(s.Align(s.Center), s.Gap(4), s.MinWidth(0)).Children(func() {
				ui.Text(key).Style(s.Grow(1), s.MinWidth(0), s.FontWeight(600))
				n.remove(t, func() string { return key }, func() { member.put(nil, false) })
			})
			member.control(t)
		})
		key := ui.NewSignal("")
		if len(sc.Choices) > 0 {
			nui.Select(t, key, func() []nui.Option[string] {
				opts := showcaseui.Choices(sc.Choices)
				for i, k := range sc.Choices {
					_, opts[i].Disabled = object(n.value())[k]
				}
				return opts
			}, func() nui.SelectOptions {
				return nui.SelectOptions{Label: n.text("key"), Placeholder: n.text("key"), Size: nui.SM, Disabled: n.disabled()}
			})
		} else {
			nui.Input(t, key, func() nui.InputOptions {
				return nui.InputOptions{Label: n.text("key"), Placeholder: n.text("key"), MaxLength: 500, Size: nui.SM, Disabled: n.disabled()}
			})
		}
		nui.Button(t, n.label("add"), func() nui.ButtonOptions {
			m := object(n.value())
			k := strings.TrimSpace(key.Get())
			_, used := m[k]
			return nui.ButtonOptions{Leading: lucide.Plus(), Variant: nui.Outline, Size: nui.SM, Disabled: n.disabled() || len(m) >= maxItems || k == "" || used}
		}).OnClick(func() {
			m := object(ui.Untrack(n.value))
			k := strings.TrimSpace(key.Peek())
			n.set(withMember(m, k, initial(schemas()[sc.Item], true), true))
			key.Set("")
		})
	})
}
