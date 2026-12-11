package showcase

import "testing"

func TestRangeCalendarConfigurationRejectsUnsupportedMonthCounts(t *testing.T) {
	demo, _ := Find("calendar")
	for _, count := range []float64{-1, 4} {
		if _, err := demo.Normalize(Settings{Options: map[string]any{"RangeCalendarOptions": map[string]any{"Months": count}}}); err == nil {
			t.Fatalf("unsupported native month count %g reached the preview", count)
		}
	}
	for _, count := range []float64{0, 1, 2, 3} {
		if _, err := demo.Normalize(Settings{Options: map[string]any{"RangeCalendarOptions": map[string]any{"Months": count}}}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestRangeSliderConfigurationRejectsNativeInvalidRanges(t *testing.T) {
	demo, _ := Find("slider")
	if _, err := demo.Normalize(Settings{Values: map[string]any{"step": float64(25)}, Options: map[string]any{"RangeSliderOptions": map[string]any{"Max": float64(20)}}}); err == nil {
		t.Fatal("validation ignored the active quick-parameter step")
	}
	for _, patch := range []map[string]any{{"Min": float64(1)}, {"Min": float64(10), "Max": float64(5)}, {"Max": float64(5), "MinStepsBetweenThumbs": float64(2)}} {
		if _, err := demo.Normalize(Settings{Options: map[string]any{"RangeSliderOptions": patch}}); err == nil {
			t.Fatalf("invalid native range reached the preview: %v", patch)
		}
	}
	for _, patch := range []map[string]any{{}, {"Min": float64(1), "Max": float64(100)}} {
		if _, err := demo.Normalize(Settings{Options: map[string]any{"RangeSliderOptions": patch}}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestFieldGroupDataEditsKeepAuthoredBuilders(t *testing.T) {
	demo, _ := Find("field-group")
	for _, binding := range demo.Bindings() {
		if binding.Type != "[]nui.FieldGroupItem" {
			continue
		}
		if _, err := demo.Normalize(Settings{Options: map[string]any{binding.ID: binding.Defaults}}); err != nil {
			t.Fatal("authored collection lost Go builders", err)
		}
		if _, err := demo.Normalize(Settings{Options: map[string]any{binding.ID: []any{map[string]any{"ID": "new-item"}}}}); err == nil {
			t.Fatal("a new item without a Go builder reached the preview")
		}
		return
	}
	t.Fatal("missing field-group collection")
}
