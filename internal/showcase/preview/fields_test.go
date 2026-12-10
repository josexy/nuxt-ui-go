package preview

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/josexy/nuxt-ui-go/internal/showcase"
)

// editorSample is a value the All fields editor of typ can send. slots are
// the slots a Slots field offers.
func editorSample(schemas map[string]showcase.ValueSchema, typ, name string, choices, slots []string) any {
	s := schemas[typ]
	switch s.Kind {
	case "optional", "pointer":
		return editorSample(schemas, s.Item, name, nil, nil)
	case "object":
		return map[string]any{}
	case "array":
		items := []any{}
		for range s.Length {
			items = append(items, editorSample(schemas, s.Item, "", nil, nil))
		}
		return items
	case "slots":
		return map[string]any{slots[0]: map[string]any{"Radius": float64(4), "TextColor": "Info", "Background": "#15803d"}}
	case "map":
		return map[string]any{}
	case "boolean":
		return true
	case "number", "integer":
		if name == "Max" {
			return float64(20)
		}
		return float64(1)
	case "enum":
		if len(choices) > 0 {
			return choices[0]
		}
		return s.Choices[0]
	case "text":
		return "Configured"
	case "image":
		return "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR4nGP4z8DwHwAFAAH/iZk9HQAAAABJRU5ErkJggg=="
	case "function":
		modes := s.Choices
		if len(choices) > 0 {
			modes = choices
		}
		result := map[string]any{"mode": modes[0]}
		switch modes[0] {
		case "content":
			result["text"] = "Configured content"
		case "format":
			result["text"] = "% "
			result["precision"] = float64(1)
		case "result":
			var values []any
			for _, r := range s.Returns {
				if r == "error" {
					values = append(values, "")
				} else {
					values = append(values, editorSample(schemas, r, "", nil, nil))
				}
			}
			result["results"] = values
		}
		return result
	}
	return s.Sample
}

// writeSource saves a configured program for the website check, which
// type-checks them all.
func writeSource(t *testing.T, parts []string, source string) {
	t.Helper()
	directory := os.Getenv("SHOWCASE_SNIPPETS_DIR")
	if directory == "" {
		return
	}
	target := filepath.Join(append([]string{directory}, append(parts, "main.go")...)...)
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Every All fields editor reaches the running view, in place, and gives a
// standalone program.
func TestAllFieldEditorsUpdateRealViews(t *testing.T) {
	schemas := showcase.Schemas()
	count := 0
	for _, demo := range showcase.Catalog() {
		t.Run(demo.ID, func(t *testing.T) {
			r := start(t, demo.ID, nil)
			defaults := r.cfg.Settings()
			apply := func(t *testing.T, options map[string]any) {
				t.Helper()
				next, err := demo.Normalize(showcase.Settings{Options: options, Locale: "en"})
				if err != nil {
					t.Fatal(err)
				}
				_, source, err := demo.Source(next)
				if err != nil {
					t.Fatal(err)
				}
				if strings.Contains(source, "nuxt-ui-go/internal/") {
					t.Fatal("the standalone program imports internal code")
				}
				writeSource(t, []string{demo.ID, fmt.Sprintf("field_%03d", count)}, source)
				count++
				r.cfg.Set(next)
				r.tt.Frame()
				_ = r.tt.Image()
				r.cfg.Set(defaults)
				r.tt.Frame()
			}
			for _, binding := range demo.Bindings() {
				if len(binding.Fields) == 0 && strings.HasPrefix(binding.Type, "[]") {
					t.Run(binding.ID, func(t *testing.T) {
						encoded, _ := json.Marshal(binding.Defaults)
						var items []any
						if err := json.Unmarshal(encoded, &items); err != nil {
							t.Fatal(err)
						}
						if len(items) == 0 {
							return
						}
						if item, ok := items[0].(map[string]any); ok {
							for _, key := range []string{"Label", "Title"} {
								if _, ok := item[key]; ok {
									item[key] = "Configured item"
									break
								}
							}
						}
						apply(t, map[string]any{binding.ID: items})
					})
				}
				for _, field := range binding.Fields {
					t.Run(binding.ID+"."+field.Name, func(t *testing.T) {
						apply(t, map[string]any{binding.ID: map[string]any{field.Name: editorSample(schemas, field.Type, field.Name, field.Choices, field.Slots)}})
					})
				}
			}
			clean(t, r.tt)
		})
	}
	t.Logf("Verified %d public field editors against compiled Go views", count)
}

// Clearing every field gives a program that builds.
func TestClearedFieldSources(t *testing.T) {
	for _, demo := range showcase.Catalog() {
		t.Run(demo.ID, func(t *testing.T) {
			options := map[string]any{}
			for _, binding := range demo.Bindings() {
				if len(binding.Fields) == 0 {
					continue
				}
				fields := map[string]any{}
				for _, field := range binding.Fields {
					fields[field.Name] = nil
				}
				options[binding.ID] = fields
			}
			// An icon-only button or toggle needs its accessible name.
			for _, id := range []string{"ButtonOptions", "ToggleButtonOptions"} {
				if b, ok := options[id].(map[string]any); ok {
					b["AccessibleLabel"] = "Cleared control"
				}
			}
			_, source, err := demo.Source(showcase.Settings{Options: options})
			if err != nil {
				t.Fatal(err)
			}
			writeSource(t, []string{demo.ID, "cleared"}, source)
		})
	}
}

// Each field nested in an object or a slot gives a program that builds.
func TestNestedFieldSources(t *testing.T) {
	schemas := showcase.Schemas()
	count := 0
	for _, demo := range showcase.Catalog() {
		for _, binding := range demo.Bindings() {
			for _, field := range binding.Fields {
				if kind := schemas[field.Type].Kind; kind != "object" && kind != "slots" {
					continue
				}
				var visit func(string, []string)
				visit = func(typ string, path []string) {
					schema := schemas[typ]
					switch schema.Kind {
					case "object":
						for _, nested := range schema.Fields {
							visit(nested.Type, append(slices.Clone(path), nested.Name))
						}
						return
					case "slots":
						for _, slot := range field.Slots {
							visit(schema.Item, append(slices.Clone(path), slot))
						}
						return
					}
					name := strings.Join(path, ".")
					t.Run(demo.ID+"/"+binding.ID+"/"+name, func(t *testing.T) {
						patch := editorSample(schemas, typ, path[len(path)-1], nil, nil)
						for _, p := range slices.Backward(path) {
							patch = map[string]any{p: patch}
						}
						_, source, err := demo.Source(showcase.Settings{Options: map[string]any{binding.ID: patch}})
						if err != nil {
							t.Fatal(err)
						}
						writeSource(t, []string{demo.ID, fmt.Sprintf("nested_%04d", count)}, source)
						count++
					})
				}
				visit(field.Type, []string{field.Name})
			}
		}
	}
	t.Logf("Verified %d nested field source configurations", count)
}

// The editors offer each migrated component's slots, and no others.
func TestSlotFieldsListTheComponentsSlots(t *testing.T) {
	want := map[string][]string{
		"ButtonOptions": showcase.SlotsOf("ButtonOptions"),
		"LinkOptions":   showcase.SlotsOf("LinkOptions"),
		"IconOptions":   showcase.SlotsOf("IconOptions"),
	}
	seen := 0
	for _, demo := range showcase.Catalog() {
		for _, binding := range demo.Bindings() {
			name := strings.TrimPrefix(binding.Type, "nui.")
			for _, field := range binding.Fields {
				if field.Type != "nui.Slots" {
					continue
				}
				if w, ok := want[name]; ok {
					seen++
					if !slices.Equal(field.Slots, w) {
						t.Errorf("%s %s.Slots offers %v, want %v", demo.ID, name, field.Slots, w)
					}
				}
				if len(field.Slots) == 0 {
					t.Errorf("%s %s.Slots offers no slot", demo.ID, name)
				}
			}
		}
	}
	if seen == 0 {
		t.Fatal("no Slots field found")
	}
}
