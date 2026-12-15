package app

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
	site "github.com/josexy/nuxt-ui-go/internal/website"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func TestFieldGroupCollection(t *testing.T) {
	a, tt := start(t, "field-group")
	p := a.page.Peek()
	click(t, tt, "Search text")
	tt.Type("Kept")
	activate(t, tt, "All fields · 5")
	activate(t, tt, "FieldGroupItems · 1")
	activate(t, tt, "Items · 2")
	activate(t, tt, "Move down 1")
	if !tt.Focused("Move up 2") {
		t.Errorf("focus lost after reorder")
	}
	input, _ := tt.AccessNamed("Search text")
	if p.problem.Peek() != "" || input.Value != "Kept" || !strings.Contains(p.program.Peek().source, "Build:") {
		t.Fatal("builder lost", p.problem.Peek(), input.Value, p.program.Peek().snippet)
	}
	activate(t, tt, "Remove 1")
	a.quick(p, "reversed", true)()
	tt.Frame()
	input, _ = tt.AccessNamed("Search text")
	if len(list(p.valid.Options["FieldGroupItems"])) != 1 || input.Value != "Kept" {
		t.Fatal("single builder lost", p.problem.Peek())
	}
	clean(t, tt)
}

func TestCollectionControls(t *testing.T) {
	for _, tc := range []struct {
		typ   string
		data  any
		label string
	}{
		{"[]nui.TabItem", []any{map[string]any{"ID": "a", "Label": "same"}, map[string]any{"ID": "b", "Label": "same"}}, "Items · 2"},
		{"nui.FormErrors", map[string]any{"name": "required"}, "Items · 1"},
		{"nui.Palette", initial(schemas()["nui.Palette"], true), "Items · 11"},
		{"[]string", make([]any, 100), "Items · 100"},
	} {
		t.Run(tc.typ, func(t *testing.T) {
			a := New(site.NewCatalog(), site.Manifest{}, site.Route{Lang: site.English}, "light", Host{})
			v := ui.NewSignalFunc(tc.data, nil)
			filter := ui.NewSignal("")
			tt := ui.NewTester(func() {
				node := fieldNode{editors: &editors{App: a, c: ui.Current(), filter: filter.Get}, path: "Example", schema: schemas()[tc.typ],
					disabled: func() bool { return false }, get: func() (any, bool) { return v.Get(), true }, put: func(x any, _ bool) { v.Set(x) }}
				node.control(nui.App(nui.DefaultApp()))
			}, 550, 800)
			defer tt.Close()
			activate(t, tt, tc.label)
			switch tc.typ {
			case "[]nui.TabItem":
				activate(t, tt, "Move up 2")
				if object(list(v.Peek())[0])["ID"] != "b" {
					t.Fatal(v.Peek())
				}
				activate(t, tt, "Remove 1")
				activate(t, tt, "Add")
				if rows := list(v.Peek()); len(rows) != 2 || object(rows[0])["ID"] != "a" || object(rows[1])["ID"] == nil {
					t.Fatal(rows)
				}
			case "nui.Palette":
				if tt.HasText("Add") || len(list(v.Peek())) != 11 {
					t.Fatal("fixed array accepted add")
				}
			case "nui.FormErrors":
				activate(t, tt, "Remove name")
				if len(object(v.Peek())) != 0 {
					t.Fatal(v.Peek())
				}
				if err := tt.Focus("Key"); err != nil {
					t.Fatal(err)
				}
				tt.Type("second")
				activate(t, tt, "Add")
				if object(v.Peek())["second"] != "" {
					t.Fatal(v.Peek())
				}
			default:
				if add, ok := tt.AccessNamed("Add"); !ok || !add.Disabled {
					t.Fatal("101st entry allowed")
				}
			}
			clean(t, tt)
		})
	}
}
func TestAppearanceEdits(t *testing.T) {
	a, tt := start(t, "button")
	p := a.page.Peek()
	binding := p.bindings[0]
	slots := binding.Fields[slices.IndexFunc(binding.Fields, func(f showcase.ValueField) bool { return f.Name == "Slots" })]
	if !slices.Contains(slots.Slots, "root") || slices.Contains(slots.Slots, "panel") {
		t.Fatal(slots)
	}
	apply := func(patch map[string]any) {
		d := p.draft.Peek()
		d.Options = map[string]any{binding.ID: patch}
		a.edit(p, d)()
		tt.Frame()
	}
	style := func(value any) map[string]any { return map[string]any{"Slots": map[string]any{"root": value}} }
	apply(style(map[string]any{"Background": "Info"}))
	if !strings.Contains(p.program.Peek().snippet, "t.Info") {
		t.Fatal(p.problem.Peek())
	}
	a.mode.Set("dark")
	tt.Frame()
	valid := p.program.Peek()
	for _, bad := range []map[string]any{style(map[string]any{"Background": "#zzzzzz"}), {"Leading": "broken-svg"}, {"Slots": map[string]any{"panel": map[string]any{"Opacity": 1.1}}}} {
		apply(bad)
		if p.problem.Peek() == "" || ui.Untrack(p.canCopy) || p.program.Peek() != valid {
			t.Fatal(bad)
		}
	}
	apply(style(map[string]any{}))
	if !ui.Untrack(p.canCopy) || strings.Contains(p.program.Peek().snippet, "Slots:") {
		t.Fatal("stale slot")
	}
	clean(t, tt)
}

func testImage(t *testing.T, w, h, size int) string {
	t.Helper()
	var out bytes.Buffer
	if err := png.Encode(&out, image.NewRGBA(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	if size > out.Len() {
		out.Write(make([]byte, size-out.Len()))
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(out.Bytes())
}
func TestImageLimits(t *testing.T) {
	demo, _ := showcase.Find("avatar")
	for _, tc := range []struct {
		w, h, size int
		valid      bool
	}{{4096, 1, 0, true}, {1, 4097, 0, false}, {4097, 1, 0, false}, {1, 1, 2000000, true}, {1, 1, 2000001, false}, {0, 0, 0, false}} {
		t.Run(fmt.Sprint(tc), func(t *testing.T) {
			data := "data:image/png;base64,ZmFrZQ=="
			if tc.w > 0 {
				data = testImage(t, tc.w, tc.h, tc.size)
			}
			_, err := demo.Normalize(showcase.Settings{Options: map[string]any{"AvatarOptions": map[string]any{"Image": data}}})
			if (err == nil) != tc.valid {
				t.Fatal(tc, err)
			}
		})
	}
}
func TestImagePicker(t *testing.T) {
	var reply func(string, string)
	var canceled int
	a := New(site.NewCatalog(), site.Manifest{}, site.Route{Lang: site.English, ID: "avatar"}, "light", Host{PickImage: func(done func(string, string)) func() { reply = done; return func() { canceled++ } }})
	tt := ui.NewTester(a.View, 1440, 960)
	defer tt.Close()
	p := a.page.Peek()
	activate(t, tt, "All fields · 7")
	activate(t, tt, "AvatarOptions · 7")
	activate(t, tt, "Choose image")
	reply("", "")
	tt.Frame()
	if p.valid.Options["AvatarOptions"] != nil {
		t.Fatal("cancellation changed settings")
	}
	for i := 1; i < 3; i++ {
		data := testImage(t, i, i, 0)
		activate(t, tt, "Choose image")
		reply(data, "")
		tt.Advance(time.Second)
		tt.Frame()
		if object(p.valid.Options["AvatarOptions"])["Image"] != data || !strings.Contains(p.program.Peek().source, "DecodeBitmap") {
			t.Fatal("missing image", p.problem.Peek())
		}
	}
	activate(t, tt, "Clear")
	if object(p.valid.Options["AvatarOptions"])["Image"] != nil {
		t.Fatal("clear failed")
	}
	activate(t, tt, "Choose image")
	a.restart(p, true)
	tt.Frame()
	reply(testImage(t, 1, 1, 0), "")
	tt.Frame()
	if canceled == 0 || len(p.valid.Options) != 0 {
		t.Fatal("late file result")
	}
	clean(t, tt)
}
