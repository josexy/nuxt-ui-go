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

func editorSample(schemas map[string]showcase.ValueSchema, typ, name string, choices []string) any {
	s := schemas[typ]
	switch s.Kind {
	case "optional", "pointer":
		return editorSample(schemas, s.Item, name, nil)
	case "object":
		return map[string]any{}
	case "array":
		items := []any{}
		for range s.Length {
			items = append(items, editorSample(schemas, s.Item, "", nil))
		}
		return items
	case "slots", "map":
		if typ == "nui.Slots" {
			return map[string]any{"root": map[string]any{"Radius": float64(4), "TextColor": "#15803d"}}
		}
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
		mode := modes[0]
		result := map[string]any{"mode": mode}
		switch mode {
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
					values = append(values, editorSample(schemas, r, "", nil))
				}
			}
			result["results"] = values
		}
		return result
	}
	return s.Sample
}

func writeFieldProgram(t *testing.T, demo showcase.Demo, name string, settings showcase.Settings) {
	t.Helper()
	_, source, err := demo.Source(settings)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(source, "nuxt-ui-go/internal/") {
		t.Fatal("standalone source imports private code")
	}
	if directory := os.Getenv("SHOWCASE_SNIPPETS_DIR"); directory != "" {
		target := filepath.Join(directory, demo.ID, name, "main.go")
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, []byte(source), 0644); err != nil {
			t.Fatal(err)
		}
	}
}

func writeMatrixReport(t *testing.T, name string, counts map[string]int) {
	t.Helper()
	if directory := os.Getenv("SHOWCASE_SNIPPETS_DIR"); directory != "" {
		data, err := json.MarshalIndent(counts, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(directory, name), data, 0644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestAllFieldEditorsUpdateRealViews(t *testing.T) {
	schemas := showcase.Schemas()
	count := 0
	counts := map[string]int{}
	for _, demo := range showcase.Catalog() {
		counts[demo.ID] = 0
		t.Run(demo.ID, func(t *testing.T) {
			r := start(t, demo.ID, nil)
			defaults := r.cfg.Settings()
			apply := func(t *testing.T, name string, options map[string]any) {
				next, err := demo.Normalize(showcase.Settings{Options: options})
				if err != nil {
					t.Fatal(err)
				}
				writeFieldProgram(t, demo, name, next)
				r.cfg.Set(next)
				r.tt.Frame()
				_ = r.tt.Image()
				clean(t, r.tt)
				r.cfg.Set(defaults)
				r.tt.Frame()
				count++
				counts[demo.ID]++
			}
			for _, binding := range demo.Bindings() {
				if len(binding.Fields) == 0 && strings.HasPrefix(binding.Type, "[]") {
					t.Run(binding.ID, func(t *testing.T) {
						encoded, err := json.Marshal(binding.Defaults)
						if err != nil {
							t.Fatal(err)
						}
						var items []any
						if err := json.Unmarshal(encoded, &items); err != nil {
							t.Fatal(err)
						}
						if len(items) == 0 {
							return
						}
						if item, ok := items[0].(map[string]any); ok {
							if _, ok := item["Label"]; ok {
								item["Label"] = "Configured item"
							} else if _, ok := item["Title"]; ok {
								item["Title"] = "Configured item"
							}
						}
						apply(t, "data_"+binding.ID, map[string]any{binding.ID: items})
					})
				}
				for _, field := range binding.Fields {
					if schemas[field.Type].Kind == "reference" {
						t.Run(binding.ID+"."+field.Name+"/go-only", func(t *testing.T) {
							if _, err := demo.Normalize(showcase.Settings{Options: map[string]any{binding.ID: map[string]any{field.Name: nil}}}); err == nil {
								t.Fatal("Go-only field accepted an override")
							}
						})
						continue
					}
					t.Run(binding.ID+"."+field.Name, func(t *testing.T) {
						raw := editorSample(schemas, field.Type, field.Name, field.Choices)
						if field.Type == "nui.Slots" {
							raw = map[string]any{}
							if len(field.Slots) > 0 {
								raw = map[string]any{field.Slots[0]: map[string]any{"Radius": float64(4), "TextColor": "#15803d"}}
							}
						}
						if strings.HasPrefix(binding.ID, "SplitterOptions") && field.Name == "Max" {
							raw = float64(90)
						}
						if binding.ID == "SidebarOptions" {
							switch field.Name {
							case "MinWidth":
								raw = float64(160)
							case "MaxWidth":
								raw = float64(480)
							case "CollapsedWidth":
								raw = float64(64)
							}
						}
						patch := map[string]any{field.Name: raw}
						if binding.ID == "RangeSliderOptions" && field.Name == "Min" {
							patch["Max"] = float64(100)
						}
						apply(t, fmt.Sprintf("field_%04d", count), map[string]any{binding.ID: patch})
					})
				}
			}
			clean(t, r.tt)
		})
	}
	if count < 1000 {
		t.Fatalf("field matrix unexpectedly small: %d", count)
	}
	writeMatrixReport(t, "field-report.json", counts)
	t.Logf("Verified %d supported field/data configurations against retained Go views", count)
}
func TestClearedFieldSources(t *testing.T) {
	schemas := showcase.Schemas()
	for _, demo := range showcase.Catalog() {
		t.Run(demo.ID, func(t *testing.T) {
			options := map[string]any{}
			for _, binding := range demo.Bindings() {
				if len(binding.Fields) == 0 {
					continue
				}
				fields := map[string]any{}
				for _, field := range binding.Fields {
					if schemas[field.Type].Kind != "reference" {
						fields[field.Name] = nil
					}
				}
				if binding.Type == "nui.ToggleButtonOptions" {
					fields["AccessibleLabel"] = "Cleared toggle"
				}
				options[binding.ID] = fields
			}
			settings, err := demo.Normalize(showcase.Settings{Options: options})
			if err != nil {
				t.Fatal(err)
			}
			writeFieldProgram(t, demo, "cleared", settings)
		})
	}
}
func TestNestedFieldSources(t *testing.T) {
	schemas := showcase.Schemas()
	count := 0
	counts := map[string]int{}
	for _, demo := range showcase.Catalog() {
		counts[demo.ID] = 0
		for _, binding := range demo.Bindings() {
			for _, field := range binding.Fields {
				kind := schemas[field.Type].Kind
				if kind != "object" && kind != "slots" && kind != "pointer" {
					continue
				}
				var visit func(string, []string, []string)
				visit = func(typ string, path, seen []string) {
					if slices.Contains(seen, typ) {
						return
					}
					schema := schemas[typ]
					seen = append(slices.Clone(seen), typ)
					switch schema.Kind {
					case "reference":
						return
					case "pointer", "optional":
						visit(schema.Item, path, seen)
						return
					case "object":
						for _, nested := range schema.Fields {
							visit(nested.Type, append(slices.Clone(path), nested.Name), seen)
						}
						return
					case "slots":
						slots := field.Slots
						if len(slots) == 0 {
							slots = []string{"root"}
						}
						visit(schema.Item, append(slices.Clone(path), slots[0]), seen)
						return
					}
					t.Run(demo.ID+"/"+binding.ID+"/"+strings.Join(path, "."), func(t *testing.T) {
						patch := editorSample(schemas, typ, path[len(path)-1], nil)
						for _, p := range slices.Backward(path) {
							patch = map[string]any{p: patch}
						}
						settings, err := demo.Normalize(showcase.Settings{Options: map[string]any{binding.ID: patch}})
						if err != nil {
							t.Fatal(err)
						}
						writeFieldProgram(t, demo, fmt.Sprintf("nested_%04d", count), settings)
						count++
						counts[demo.ID]++
					})
				}
				visit(field.Type, []string{field.Name}, nil)
			}
		}
	}
	if count < 100 {
		t.Fatalf("nested field matrix unexpectedly small: %d", count)
	}
	writeMatrixReport(t, "nested-report.json", counts)
	t.Logf("Verified %d nested source configurations", count)
}
