package showcaseui

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func clean(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if a, b, c, d := tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects(), tt.DisposedMemos(); len(a)+len(b)+len(c)+len(d) > 0 {
		t.Fatalf("untracked %v, owned writes %v, static effects %v, disposed %v", a, b, c, d)
	}
}

func TestDirectory(t *testing.T) {
	demos := Ordered([]showcase.Demo{
		{ID: "input", Name: "Input", Category: "inputs", Description: showcase.Text{EN: "Edit a draft", ZH: "编辑草稿"}},
		{ID: "button", Name: "Button", Category: "foundations", Description: showcase.Text{EN: "Save", ZH: "保存"}},
		{ID: "badge", Name: "Badge", Category: "foundations"},
	})
	query, current, compact := ui.NewSignal(""), ui.NewSignal("button"), ui.NewSignal(false)
	group := func(s string) string { return s }
	var from string
	tt := ui.NewTester(func() {
		Directory(nui.App(nui.AppConfig{DisableAnimations: true}), current.Get, func() []nui.NavigationItem {
			return Navigation(demos, query.Get(), group, nil)
		}, compact.Get, func() string { return "Components" }, func(id string) { from = current.Peek(); current.Set(id) })
	}, 280, 420)
	defer tt.Close()
	var order []string
	for _, d := range demos {
		order = append(order, d.ID)
	}
	if !slices.Equal(order, []string{"button", "badge", "input"}) {
		t.Fatal(order)
	}
	if button, ok := tt.AccessNamed("Button"); !ok || !button.Selected {
		t.Fatal("missing selected button", button)
	}
	for _, q := range []string{" 草稿 ", "DRAFT"} {
		query.Set(q)
		tt.Frame()
		if tt.HasText("Button") || !tt.HasText("Input") {
			t.Fatal(tt.Texts())
		}
		commands := Commands(demos, q, group, func(s showcase.Text) string { return s.EN }, current.Set)
		if len(commands) != 1 || commands[0].ID != "component/input" || commands[0].Group != "inputs" || commands[0].Description != "Edit a draft" {
			t.Fatal(commands)
		}
	}
	if err := tt.Click("Input"); err != nil {
		t.Fatal(err)
	}
	if from != "button" || current.Peek() != "input" {
		t.Fatal(from, current.Peek())
	}
	query.Set("")
	compact.Set(true)
	tt.Frame()
	if in, ok := tt.AccessNamed("Input"); !ok || !in.Selected || !tt.HasText("Input") || tt.HasText("foundations") {
		t.Fatal(in, tt.Texts())
	}
	compact.Set(false)
	tt.Frame()
	if !tt.HasText("foundations") {
		t.Fatal(tt.Texts())
	}
	clean(t, tt)
}

func TestPaletteChoices(t *testing.T) {
	v := ui.NewSignal("green")
	choices := PaletteChoices(showcase.PrimaryColors())
	if choices[0].Value != "black" || choices[0].Build == nil {
		t.Fatal("missing black swatch")
	}
	tt := ui.NewTester(func() {
		nui.Select(nui.App(nui.AppConfig{DisableAnimations: true}), v, choices, nui.SelectOptions{Label: "Primary"})
	}, 300, 480)
	defer tt.Close()
	if err := tt.Click("Primary"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("black") {
		t.Fatal(tt.Texts())
	}
	if err := tt.Click("black"); err != nil {
		t.Fatal(err)
	}
	if v.Peek() != "black" {
		t.Fatal(v.Peek())
	}
	clean(t, tt)
}
func TestEveryPaletteNameHasASwatch(t *testing.T) {
	for _, names := range [][]string{showcase.PrimaryColors(), nui.NeutralPaletteNames()} {
		for _, option := range PaletteChoices(names) {
			if option.Build == nil {
				t.Fatal("missing swatch", option.Value)
			}
			if _, ok := nui.PaletteByName(option.Value); !ok && option.Value != "black" {
				t.Fatal("unknown palette", option.Value)
			}
		}
	}
}
