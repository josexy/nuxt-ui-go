//go:build nui_legacy

package nui_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

// The FormField and FieldGroup halves of the toggle tests, which wait for
// FormField and FieldGroup (6.1). The other halves are toggle_test.go's
// TestToggleDisabledAndLoading and TestToggleGroupDisabledAndLoading.

func TestToggleFieldDisabledAndLoading(t *testing.T) {
	for _, mode := range []string{"field", "field-group"} {
		t.Run(mode, func(t *testing.T) {
			value, calls := false, 0
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.Window(c, nui.Light())
				build := func(c *ui.Context, th nui.Theme) ui.Element {
					return nui.Toggle(c.Key("toggle"), th, &value, nui.ToggleButtonOptions{Label: "Bold", Disabled: mode == "disabled", Loading: mode == "loading", Animate: nui.Set(false), OnChange: func(bool) { calls++ }})
				}
				switch mode {
				case "parent":
					ui.Column(c).Disabled(true).Children(func() { build(c, th) })
				case "field":
					nui.FormField(c, th, nui.FormFieldOptions{Disabled: true}, func(inner nui.Theme) { build(c, inner) })
				case "field-group":
					nui.FieldGroup(c, th, nui.FieldGroupOptions{Disabled: true}, []nui.FieldGroupItem{{ID: "bold", Build: build}})
				default:
					build(c, th)
				}
			}, 240, 100)
			click(t, tt, "Bold")
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeySpace)
			tt.Key(0, ui.KeyEnter)
			if value || calls != 0 {
				t.Fatalf("blocked toggle changed: value=%v calls=%d", value, calls)
			}
		})
	}
}

func TestToggleFieldIntegrationAndParts(t *testing.T) {
	value, other, calls := false, false, 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.Window(c, nui.Light())
		ui.Column(c).Gap(12).Children(func() {
			nui.FormField(c.Key("field"), th, nui.FormFieldOptions{Label: "Formatting", Size: nui.XL, Decoration: nui.Decoration{Style: func(slot nui.Slot, e ui.Element) {
				if slot == nui.Label {
					e.Label("Field label")
				}
			}}}, func(inner nui.Theme) {
				nui.Toggle(c.Key("bold"), inner, &value, nui.ToggleButtonOptions{Label: "Bold", Leading: lucide.Check(), Trailing: lucide.Check(), OnChange: func(bool) { calls++ }, Decoration: nui.Decoration{Style: func(slot nui.Slot, e ui.Element) {
					if slot == nui.Leading {
						e.Label("Leading")
					}
					if slot == nui.Trailing {
						e.Label("Trailing")
					}
				}}})
			})
			nui.FieldGroup(c.Key("joined"), th, nui.FieldGroupOptions{Size: nui.SM}, []nui.FieldGroupItem{
				{ID: "one", Build: func(c *ui.Context, inner nui.Theme) ui.Element {
					return nui.Toggle(c, inner, &other, nui.ToggleButtonOptions{Label: "One", Variant: nui.Outline})
				}},
				{ID: "two", Build: func(c *ui.Context, inner nui.Theme) ui.Element {
					return nui.Toggle(c, inner, &other, nui.ToggleButtonOptions{Label: "Two", Variant: nui.Outline})
				}},
			})
		})
	}, 400, 200)
	click(t, tt, "Field label")
	if !value || calls != 1 || !tt.Focused("Formatting") {
		t.Fatalf("field label did not toggle and focus: %v %d", value, calls)
	}
	tt.Frame()
	if calls != 1 {
		t.Fatal("field label callback repeated")
	}
	if bounds(t, tt, "Leading").W != 24 || bounds(t, tt, "Trailing").W != 24 {
		t.Fatal("field size did not reach accessories")
	}
	a, b := bounds(t, tt, "One"), bounds(t, tt, "Two")
	if a.H != 28 || b.X != a.X+a.W-1 {
		t.Fatalf("joined field geometry: %+v %+v", a, b)
	}
	_ = tt.Image()
}

func TestToggleGroupFieldDisabled(t *testing.T) {
	for _, mode := range []string{"field"} {
		t.Run(mode, func(t *testing.T) {
			value, calls := "", 0
			items := toggleItems()
			if mode == "items" {
				items[0].Disabled, items[1].Loading = true, true
			}
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.Window(c, nui.Light())
				build := func(th nui.Theme) {
					nui.ToggleGroup(c.Key("align"), th, &value, items, nui.ToggleGroupOptions{Disabled: mode == "group", OnChange: func() { calls++ }})
				}
				if mode == "field" {
					nui.FormField(c, th, nui.FormFieldOptions{Disabled: true}, build)
				} else {
					ui.Column(c).Disabled(mode == "parent").Children(func() { build(th) })
				}
			}, 400, 100)
			click(t, tt, "Left")
			click(t, tt, "Center")
			if calls != 0 || value != "" {
				t.Fatal("disabled/loading item activated")
			}
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyEnter)
			if mode == "items" {
				if calls != 1 || value != "right" || !tt.Focused("Right") {
					t.Fatal("enabled sibling did not remain interactive")
				}
			} else if calls != 0 || value != "" {
				t.Fatal("disabled group activated")
			}
		})
	}
}
