package showcaseui

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func TestParameters(t *testing.T) {
	for _, test := range []struct {
		kind          string
		initial, want any
	}{
		{"boolean", false, true}, {"optionalBoolean", nil, false}, {"select", "a", "b"},
		{"text", "start", "hello"}, {"integer", float64(2), float64(4)}, {"number", float64(2), 3.5},
	} {
		t.Run(test.kind, func(t *testing.T) {
			v := ui.NewSignal(test.initial)
			calls := 0
			tt := ui.NewTester(func() {
				Parameter{
					Control: showcase.Control{Kind: test.kind, Choices: []showcase.Choice{{Value: "a"}, {Value: "b"}}, Min: 1, Max: 5},
					Label:   func() string { return "Setting" }, Value: v.Get, MaxLength: 5,
					Set: func(x any) { calls++; v.Set(x) },
				}.View(nui.App(nui.AppConfig{DisableAnimations: true}))
			}, 310, 360)
			defer tt.Close()
			if err := tt.Click("Setting"); err != nil {
				t.Fatal(err)
			}
			switch test.kind {
			case "select", "optionalBoolean":
				tt.Key(0, ui.KeyEnd)
				tt.Key(0, ui.KeyEnter)
			case "text", "integer", "number":
				tt.Key(ui.Ctrl, ui.KeyA)
				tt.Type(map[string]string{"text": "hello again", "integer": "4", "number": "3.5"}[test.kind])
				tt.Key(0, ui.KeyEnter)
			}
			if v.Peek() != test.want || calls != 1 {
				t.Fatal("edit", v.Peek(), calls, tt.Texts())
			}
			if test.kind == "text" {
				tt.Command("undo")
				if v.Peek() != test.initial || calls != 2 {
					t.Fatal("undo", v.Peek(), calls)
				}
				tt.Command("redo")
				if v.Peek() != test.want || calls != 3 {
					t.Fatal("redo", v.Peek(), calls)
				}
			}
			n := calls
			v.Set(test.initial)
			tt.Frame()
			if calls != n {
				t.Fatal("external write notified")
			}
			clean(t, tt)
		})
	}
}

func TestParameterRejectsInvalidValue(t *testing.T) {
	d, ok := showcase.Find("input")
	if !ok {
		t.Fatal("input")
	}
	initial, err := d.Normalize(showcase.Settings{})
	if err != nil {
		t.Fatal(err)
	}
	cfg := d.NewConfig(initial)
	var label showcase.Control
	for _, c := range d.Controls {
		if c.Key == "label" {
			label = c
		}
	}
	tt := ui.NewTester(func() {
		Parameter{Control: label, Label: func() string { return "Label" }, Value: func() any { return cfg.Value(label.Key) },
			Set: func(v any) {
				draft := cfg.Settings()
				draft.Values[label.Key] = v
				var next showcase.Settings
				next, err = d.Normalize(draft)
				if err == nil {
					cfg.Set(next)
				}
			}}.View(nui.App(nui.DefaultApp()))
	}, 320, 180)
	defer tt.Close()
	if e := tt.Click("Label"); e != nil {
		t.Fatal(e)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type(strings.Repeat("测", 700))
	if err == nil || cfg.Settings().Values[label.Key] != initial.Values[label.Key] {
		t.Fatal("invalid draft applied")
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("fixed")
	if err != nil || cfg.Settings().Values[label.Key] != "fixed" {
		t.Fatal("recovery", err)
	}
	clean(t, tt)
}
func TestQuickIntegerStepAndLimits(t *testing.T) {
	v := ui.NewSignal(float64(1))
	tt := ui.NewTester(func() {
		Parameter{Control: showcase.Control{Kind: "integer", Min: 1, Max: 2}, Label: func() string { return "Count" }, Value: func() any { return v.Get() }, Set: func(x any) { v.Set(x.(float64)) }}.View(nui.App(nui.DefaultApp()))
	}, 320, 180)
	defer tt.Close()
	if err := tt.Click("Count"); err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct {
		key  ui.Key
		want float64
	}{{ui.KeyDown, 1}, {ui.KeyUp, 2}, {ui.KeyUp, 2}, {ui.KeyDown, 1}} {
		tt.Key(0, step.key)
		tt.Frame()
		if v.Peek() != step.want {
			t.Fatalf("step got %v want %v", v.Peek(), step.want)
		}
	}
	clean(t, tt)
}
