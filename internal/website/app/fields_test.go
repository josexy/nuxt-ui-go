package app

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
	"github.com/josexy/nuxt-ui-go/internal/showcaseui"
)

func activate(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Focus(label); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
}

func TestBindingSearch(t *testing.T) {
	a, tt := start(t, "select-menu")
	p := a.page.Peek()
	if fieldCount(p.bindings) != 102 || tt.HasText("SelectMenuOptions · 51") {
		t.Fatal("wrong count or eagerly mounted")
	}
	activate(t, tt, "All fields · 102")
	if tt.HasText("IgnoreFilter") {
		t.Fatal("fields not lazy")
	}
	for _, b := range p.bindings {
		if !tt.HasText(b.ID+" · 51") || includes(b, "bogus-xyz") || !includes(b, "ignorefilter") {
			t.Fatal(b.ID)
		}
		for _, f := range b.Fields {
			if f.Description.EN != "" && (!includes(b, strings.ToLower(f.Description.EN)) || !includes(b, strings.ToLower(f.Description.ZH))) {
				t.Fatal("bilingual", f.Name)
			}
		}
	}
	if err := tt.Focus(a.Route.Peek().Text("searchFields")); err != nil {
		t.Fatal(err)
	}
	tt.Type("IgnoreFilter")
	tt.Advance(time.Second)
	if !tt.HasText("IgnoreFilter") || slices.Contains(tt.Texts(), "ItemWidth") {
		t.Fatal("filter")
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("zzznomatch")
	tt.Advance(time.Second)
	if !tt.HasText("No matching fields") {
		t.Fatal("empty search")
	}
	for _, sc := range schemas() {
		if matches(showcase.ValueField{Type: sc.Type}, "zzznomatch", map[string]bool{}) {
			t.Fatal(sc.Type)
		}
	}
	clean(t, tt)
}

func TestQuickParameters(t *testing.T) {
	a, tt := start(t, "slider")
	quick, more := a.page.Peek().demo.QuickControls()
	if len(quick) == 0 || len(quick) > showcase.MaxQuick || len(more) == 0 {
		t.Fatal(len(quick), len(more))
	}
	visible := func(c showcase.Control) bool { return slices.Contains(tt.Texts(), c.Label.EN) }
	for _, c := range quick {
		if !visible(c) {
			t.Error("missing quick parameter", c.Key)
		}
	}
	for _, c := range more {
		if visible(c) {
			t.Error("parameter shown twice or too early", c.Key)
		}
	}
	activate(t, tt, fmt.Sprintf("All fields · %d", fieldCount(a.page.Peek().bindings)))
	for _, c := range more {
		if !visible(c) {
			t.Error("unreachable parameter", c.Key)
		}
	}
	if err := tt.Focus(a.Route.Peek().Text("searchFields")); err != nil {
		t.Fatal(err)
	}
	tt.Type("parentDisabled")
	tt.Advance(time.Second)
	for _, c := range more {
		if visible(c) != (c.Key == "parentDisabled") {
			t.Error("filter", c.Key)
		}
	}
	if tt.HasText("No matching fields") {
		t.Error("match reported as missing")
	}
	clean(t, tt)
}

func TestAllCatalogFields(t *testing.T) {
	a, tt := start(t, "")
	for _, d := range a.Demos {
		t.Run(d.ID, func(t *testing.T) {
			a.Navigate(a.Route.Peek().Page(d.ID))
			tt.Frame()
			p := a.page.Peek()
			activate(t, tt, fmt.Sprintf("All fields · %d", fieldCount(p.bindings)))
			for _, b := range p.bindings {
				for _, f := range b.Fields {
					if schemas()[f.Type].Kind == "" {
						t.Fatalf("missing %s", f.Type)
					}
				}
				activate(t, tt, fmt.Sprintf("%s · %d", b.ID, max(1, len(b.Fields))))
				for _, f := range b.Fields {
					if !tt.HasText(f.Name) {
						t.Errorf("missing %s.%s", b.ID, f.Name)
					}
				}
			}
			clean(t, tt)
		})
		if t.Failed() {
			break
		}
	}
}

// The palette panics on Modal.Title, so its editors leave it out.
func TestRefusedNestedField(t *testing.T) {
	a, tt := start(t, "command-palette")
	p := a.page.Peek()
	activate(t, tt, fmt.Sprintf("All fields · %d", fieldCount(p.bindings)))
	activate(t, tt, fmt.Sprintf("CommandPaletteOptions · %d", len(p.bindings[0].Fields)))
	activate(t, tt, "ModalOptions")
	offered := func(path string) bool {
		_, ok := tt.AccessNamed(path)
		return ok
	}
	if !offered("CommandPaletteOptions.Title") || !offered("CommandPaletteOptions.Modal.Description") {
		t.Fatal("missing palette or modal editors")
	}
	if offered("CommandPaletteOptions.Modal.Title") {
		t.Error("Modal.Title is still editable")
	}
	clean(t, tt)
}

func TestQuickOverrideAndReset(t *testing.T) {
	a, tt := start(t, "button")
	p := a.page.Peek()
	control := p.demo.Controls[slices.IndexFunc(p.demo.Controls, func(c showcase.Control) bool { return c.Key == "icon" })]
	patch := map[string]any{"Leading": `<svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="8"/></svg>`, "Block": true, "Animate": false}
	draft := p.draft.Peek()
	draft.Options = withMember(draft.Options, "ButtonOptions", patch, true)
	a.edit(p, draft)()
	tt.Frame()
	if p.problem.Peek() != "" || ui.Untrack(func() any { return p.quickValue(control) }) != showcaseui.Custom || !slices.Contains(tt.Texts(), "Custom") {
		t.Fatal(p.problem.Peek())
	}
	activate(t, tt, "All fields · 18")
	activate(t, tt, "ButtonOptions · 18")
	activate(t, tt, "Reset ButtonOptions.Block")
	tt.Frame()
	if _, ok := object(p.draft.Peek().Options["ButtonOptions"])["Block"]; ok {
		t.Fatal("reset kept Block")
	}
	activate(t, tt, "All fields · 18")
	if !slices.Contains(tt.Texts(), "Custom") || !strings.Contains(p.program.Peek().source, "ParseSVG") {
		t.Fatalf("collapsed edit lost, custom=%v patch=%v src=%s", slices.Contains(tt.Texts(), "Custom"), p.valid.Options, p.program.Peek().snippet)
	}
	a.quick(p, "icon", control.Choices[0].Value)()
	tt.Frame()
	if fields := object(p.valid.Options["ButtonOptions"]); len(fields) != 1 || fields["Animate"] != false || slices.Contains(tt.Texts(), "Custom") {
		t.Fatal(fields)
	}
	clean(t, tt)
}

func TestInputNumberStepButtonOverrides(t *testing.T) {
	for _, tc := range []struct{ key, field, button, icon string }{
		{"incrementDisabled", "IncrementOptions", "Increase Quantity", "ArrowUp"},
		{"decrementDisabled", "DecrementOptions", "Decrease Quantity", "ArrowDown"},
	} {
		t.Run(tc.field, func(t *testing.T) {
			a, tt := start(t, "input-number")
			p := a.page.Peek()
			control := p.demo.Controls[slices.IndexFunc(p.demo.Controls, func(c showcase.Control) bool { return c.Key == tc.key })]
			override := func(fields any) {
				t.Helper()
				draft := p.draft.Peek()
				draft.Options = map[string]any{"InputNumberOptions": map[string]any{tc.field: fields}}
				a.edit(p, draft)()
				tt.Frame()
			}
			check := func(disabled bool) {
				t.Helper()
				tt.Frame()
				button, ok := tt.AccessByRole(ui.RoleButton, tc.button)
				flag := ui.Untrack(func() any { return p.quickValue(control) })
				if !ok || button.Disabled != disabled || flag != disabled || !ui.Untrack(p.canCopy) {
					t.Fatalf("button present = %v, disabled = %v, switch = %v, want %v, problem = %q", ok, button.Disabled, flag, disabled, p.problem.Peek())
				}
			}
			a.quick(p, "customIcons", true)()
			a.quick(p, tc.key, true)()
			override(map[string]any{"Color": "nui.Error"})
			check(true)
			click(t, tt, tc.button)
			if !tt.HasText("Value: 3") {
				t.Fatal("disabled step changed the value")
			}
			// Inspect the options actually passed to the field, not discarded
			// initializers that may still mention the icon or disabled state.
			code := p.program.Peek().snippet
			_, rest, found := strings.Cut(code, tc.field+": &nui.ButtonOptions{")
			options, _, _ := strings.Cut(rest, "}")
			if !found || !strings.Contains(options, "Disabled: true") || !strings.Contains(options, "Color: nui.Error") ||
				!strings.Contains(options, "Leading:") || !strings.Contains(code, "lucide."+tc.icon+"()") {
				t.Fatalf("copied step lost its settings:\n%s", code)
			}

			// All fields can override the switch in either direction. Changing
			// the switch removes only that member, leaving the color in place.
			for _, disabled := range []bool{false, true} {
				override(map[string]any{"Color": "nui.Error", "Disabled": disabled})
				check(disabled)
				a.quick(p, tc.key, !disabled)()
				check(!disabled)
				got := object(object(p.valid.Options["InputNumberOptions"])[tc.field])
				if len(got) != 1 || got["Color"] != "nui.Error" {
					t.Fatalf("remaining button overrides = %v", got)
				}
			}
			clean(t, tt)
		})
	}
}

func TestExplicitValues(t *testing.T) {
	for _, tc := range []struct {
		id, binding, field string
		value              any
		contains           string
	}{
		{"button", "ButtonOptions", "Animate", false, "nui.Set(false)"},
		{"button", "ButtonOptions", "Leading", nil, "Leading: nil"},
		{"button", "ButtonOptions", "Avatar", map[string]any{"Text": "AX"}, "AX"},
		{"input", "InputOptions", "MaxLength", float64(0), "MaxLength: 0"},
		{"command-palette", "CommandPaletteOptions", "SearchDelay", float64(350), "350 * time.Millisecond"},
		{"command-palette", "CommandPaletteOptions", "ShortcutMods", []any{"ui.Ctrl", "ui.Shift"}, "ui.Shift"},
	} {
		t.Run(tc.field, func(t *testing.T) {
			a, tt := start(t, tc.id)
			p := a.page.Peek()
			draft := p.draft.Peek()
			draft.Options = map[string]any{tc.binding: map[string]any{tc.field: tc.value}}
			a.edit(p, draft)()
			tt.Frame()
			raw, ok := object(p.valid.Options[tc.binding])[tc.field]
			if !ok || !reflect.DeepEqual(raw, tc.value) {
				t.Fatal("lost explicit value", p.valid.Options)
			}
			// The code cleaner omits redundant zero values from struct literals.
			have := strings.Contains(p.program.Peek().source, tc.contains)
			if tc.value == nil || tc.value == float64(0) {
				have = !strings.Contains(p.program.Peek().snippet, tc.field+":")
			}
			if !ui.Untrack(p.canCopy) || !have {
				t.Fatalf("%v %q", p.problem.Peek(), p.program.Peek().snippet[:min(360, len(p.program.Peek().snippet))])
			}
			clean(t, tt)
		})
	}
}
func TestFieldConditionAndLimits(t *testing.T) {
	a, tt := start(t, "button")
	input, ok := tt.AccessByRole(ui.RoleTextField, "Label")
	if !ok {
		t.Fatal("missing quick label")
	}
	tt.ClickAt(ui.Point{X: input.Bounds.X + 30, Y: input.Bounds.Y + input.Bounds.H/2})
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type(strings.Repeat("x", 500))
	tt.Frame()
	tt.Type("yyy")
	tt.Frame()
	if text := a.page.Peek().valid.Values["label"].(string); len(text) != 500 {
		p := a.page.Peek()
		t.Fatal("length", len(text), len(p.draft.Peek().Values["label"].(string)), p.problem.Peek(), tt.Focused("Label"))
	}
	a.Navigate(a.Route.Peek().Page("carousel"))
	tt.Frame()
	p := a.page.Peek()
	b := p.bindings[slices.IndexFunc(p.bindings, func(b showcase.Binding) bool { return b.ID == "CarouselOptions" })]
	f := b.Fields[slices.IndexFunc(b.Fields, func(f showcase.ValueField) bool { return f.Name == "PrevIcon" })]
	root := (&editors{App: a, p: p}).root(b, func() any { return b.Defaults })
	for _, enabled := range []bool{false, true} {
		d := p.draft.Peek()
		d.Options = map[string]any{b.ID: map[string]any{"Arrows": enabled}}
		a.edit(p, d)()
		tt.Frame()
		if ui.Untrack(root.child(f).disabled) == enabled || p.problem.Peek() != "" {
			t.Fatal(enabled, p.problem.Peek())
		}
	}
	clean(t, tt)
}
