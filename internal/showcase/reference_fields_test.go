package showcase

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strings"
	"testing"
)

func TestMountedBindingsAreDocumentedAndRejectOverrides(t *testing.T) {
	schemas := Schemas()
	for _, tc := range []struct{ id, binding, field, typ string }{
		{"scroll-area", "ScrollAreaOptions", "State", "*ui.ScrollState"},
		{"select", "SelectOptions", "Open", "*ui.Signal[bool]"},
		{"listbox", "ListboxOptions", "SearchTerm", "*ui.Signal[string]"},
		{"input-menu", "InputMenuOptions", "SearchTerm", "*ui.Signal[string]"},
		{"table", "TableOptions", "Selected", "*ui.Set[string]"},
		{"table", "TableOptions", "Sort", "*ui.Signal[ui.SortOrder]"},
		{"table", "TableOptions", "Columns", "*ui.Signal[ui.TableLayout]"},
		{"input-menu", "InputMenuOptions", "Open", "*ui.Signal[bool]"},
		{"select-menu", "SelectMenuOptions", "Open", "*ui.Signal[bool]"},
		{"modal", "ModalOptions", "ReturnFocus", "*ui.Element"},
		{"slideover", "SlideoverOptions", "ReturnFocus", "*ui.Element"},
		{"command-palette", "CommandPaletteOptions", "Results", "*ui.Signal[nui.CommandResults]"},
		{"carousel", "CarouselOptions", "Paused", "*ui.Signal[bool]"},
		{"marquee", "MarqueeOptions", "Paused", "*ui.Signal[bool]"},
		{"sidebar", "SidebarOptions", "State", "*nui.SidebarState"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			if schemas[tc.typ].Kind != "reference" {
				t.Fatal("mounted binding advertises an interactive value editor")
			}
			demo, _ := Find(tc.id)
			for _, bad := range []any{nil, "app", false, map[string]any{}} {
				_, err := demo.Normalize(Settings{Options: map[string]any{tc.binding: map[string]any{tc.field: bad}}})
				if err == nil || !strings.Contains(err.Error(), "configured in Go") {
					t.Fatalf("accepted detached binding %v: %v", bad, err)
				}
			}
			settings, err := demo.Normalize(Settings{})
			if err != nil {
				t.Fatal(err)
			}
			_, source, err := demo.Source(settings)
			if err != nil {
				t.Fatal(err)
			}
			if tc.id == "scroll-area" && (!strings.Contains(source, "ui.NewScrollState()") || !strings.Contains(source, "State: app.Scroll") || !strings.Contains(source, "app.Scroll.ScrollTo")) {
				t.Fatal("copied example detached scroll controls")
			}
		})
	}
}

func TestChoiceCopiedExamplesDoNotIntroduceConstantWatches(t *testing.T) {
	for _, id := range []string{"listbox", "select-menu"} {
		for _, protect := range []bool{true, false} {
			demo, _ := Find(id)
			cfg, err := demo.Normalize(Settings{Values: map[string]any{"protect": protect}})
			if err != nil {
				t.Fatal(err)
			}
			_, source, err := demo.Source(cfg)
			if err != nil {
				t.Fatal(err)
			}
			file, err := parser.ParseFile(token.NewFileSet(), "example.go", source, 0)
			if err != nil {
				t.Fatal(err)
			}
			ast.Inspect(file, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok || len(call.Args) == 0 {
					return true
				}
				if name, ok := call.Fun.(*ast.SelectorExpr); !ok || name.Sel.Name != "Watch" {
					return true
				}
				fn, ok := call.Args[0].(*ast.FuncLit)
				if !ok || len(fn.Body.List) != 1 {
					return true
				}
				ret, ok := fn.Body.List[0].(*ast.ReturnStmt)
				if !ok || len(ret.Results) != 1 {
					return true
				}
				if v, ok := ret.Results[0].(*ast.Ident); ok && (v.Name == "true" || v.Name == "false") {
					t.Errorf("%s copied program contains a static effect", id)
				}
				return true
			})
		}
	}
}

func TestRemovedFieldsAndSlotsRejected(t *testing.T) {
	dateSlots := []string{"item", "editor", "segment", "leading", "heading"}
	record := map[string]any{"mode": "record"}
	schemas := Schemas()
	for _, tc := range []struct {
		id, options string
		fields      map[string]any
		slots       []string
	}{
		{"pin-input", "PinInputOptions", map[string]any{"Variant": "nui.Outline", "Placeholder": "PIN", "ReadOnly": true}, []string{"item", "label", "separator"}},
		{"calendar", "CalendarOptions", map[string]any{"Range": true, "ReadOnly": true, "Min": nil, "Max": nil, "WeekStart": 1.0, "WeekNumbers": true, "BuildDay": nil, "ViewControl": true}, dateSlots},
		{"input-date", "InputDateOptions", map[string]any{"InputOptions": map[string]any{}, "ReadOnly": true, "Step": 1.0, "ShowCalendar": true, "Calendar": map[string]any{}, "BuildSeparator": nil, "Clearable": true, "OnRangeChange": record}, dateSlots},
		{"input-date", "InputDateRangeOptions", map[string]any{"OnRangeChange": record}, dateSlots},
		{"input-number", "InputNumberOptions", map[string]any{"IncrementIcon": "plus", "DecrementIcon": "minus", "IncrementDisabled": true, "DecrementDisabled": true}, nil},
		{"input-time", "InputTimeOptions", map[string]any{"ReadOnly": true, "TwelveHour": true, "Seconds": true, "Granularity": "minute", "Step": 1.0, "StepSnapping": true, "Min": nil, "Max": nil}, dateSlots},
		{"tree", "TreeOptions", map[string]any{"PropagateSelect": true, "BubbleSelect": true, "OnLoad": record, "Multiple": true, "UI": nil, "Style": nil}, nil},
		{"drawer", "DrawerOptions", map[string]any{"SnapPoints": []any{0.5}, "OnSnap": record, "DismissDistance": 30.0, "DismissVelocity": 2.0, "Width": 320.0, "MaxHeight": 240.0, "Fullscreen": true}, nil},
		{"slideover", "SlideoverOptions", map[string]any{"Width": 320.0, "MaxHeight": 240.0, "Fullscreen": true}, nil},
		{"checkbox", "CheckboxOptions", map[string]any{"Loading": true, "LoadingIcon": "loader-circle", "UncheckedIcon": "x"}, nil},
		{"checkbox", "CheckboxTriOptions", map[string]any{"Loading": true, "LoadingIcon": "loader-circle", "UncheckedIcon": "x", "OnStateChange": record}, nil},
		{"radio-group", "RadioGroupOptions", map[string]any{"Max": 2.0}, nil},
		{"select-menu", "SelectMenuOptions", map[string]any{"Filter": true, "ExternalFilter": true, "OnQuery": record, "SearchPlaceholder": "Search"}, nil},
		{"timeline", "TimelineOptions", map[string]any{"Current": 1.0}, nil},
		{"pagination", "PaginationOptions", map[string]any{"Siblings": 2.0}, nil},
		{"button", "ButtonOptions", map[string]any{"Neutral": true}, nil},
		{"toggle", "ToggleButtonOptions", map[string]any{"Neutral": true}, nil},
		{"progress", "ProgressOptions", map[string]any{"Vertical": true}, nil},
		{"user", "UserOptions", map[string]any{"Vertical": true}, nil},
		{"separator", "SeparatorOptions", map[string]any{"Vertical": true}, nil},
		{"marquee", "MarqueeOptions", map[string]any{"Vertical": true}, nil},
		{"splitter", "SplitterOptions", map[string]any{"Vertical": true}, nil},
		{"sidebar", "SidebarOptions", map[string]any{"Footer": nil, "Header": nil, "Mode": "nui.SidebarModal"}, []string{"thumb"}},
		{"textarea", "TextareaOptions", map[string]any{"Password": true}, nil},
		{"input-menu", "InputMenuOptions", map[string]any{"Password": true}, nil},
		{"carousel", "CarouselOptions", map[string]any{"WatchDrag": true}, nil},
		{"command-palette", "CommandPaletteOptions", map[string]any{"Search": true, "UI": nil, "Style": nil}, nil},
	} {
		t.Run(tc.id+"/"+tc.options, func(t *testing.T) {
			demo, ok := Find(tc.id)
			if !ok {
				t.Fatal("missing example")
			}
			found := false
			for _, b := range demo.Bindings() {
				if b.Type != "nui."+tc.options {
					continue
				}
				found = true
				// An invalid value or binding ID must not pass as a removed field.
				check := func(patch map[string]any, want string) {
					t.Helper()
					_, err := demo.Normalize(Settings{Options: map[string]any{b.ID: patch}})
					if err == nil || err.Error() != b.ID+"."+want {
						t.Errorf("%s %v: got %v, want %s.%s", b.ID, patch, err, b.ID, want)
					}
				}
				for _, field := range sortedKeys(tc.fields) {
					matches := func(f ValueField) bool { return f.Name == field }
					if slices.ContainsFunc(b.Fields, matches) || slices.ContainsFunc(schemas[b.Type].Fields, matches) {
						t.Errorf("editor still offers %s.%s", b.ID, field)
					}
					reason := "unknown field"
					if field == "Password" {
						reason = "not supported by this component"
					}
					check(map[string]any{field: tc.fields[field]}, field+": "+reason)
				}
				for _, slot := range tc.slots {
					check(map[string]any{"Slots": map[string]any{slot: map[string]any{}}}, "Slots."+slot+": the component has no such slot")
				}
			}
			if !found {
				t.Fatal("missing options binding")
			}
		})
	}
}

func TestCommandPaletteModalTitleRejected(t *testing.T) {
	demo, _ := Find("command-palette")
	normalize := func(field string) error {
		_, err := demo.Normalize(Settings{Options: map[string]any{"CommandPaletteOptions": map[string]any{"Modal": map[string]any{field: "Find"}}}})
		return err
	}
	if err := normalize("Title"); err == nil || err.Error() != "CommandPaletteOptions.Modal.Title: not supported by this component" {
		t.Error("Modal.Title reached the preview:", err)
	}
	if err := normalize("Description"); err != nil {
		t.Error(err)
	}
	offers := func(id, options, field string) (found bool) {
		demo, _ := Find(id)
		for _, b := range demo.Bindings() {
			if b.ID != options {
				continue
			}
			fields := b.Fields
			if id == "command-palette" {
				modal := fields[slices.IndexFunc(fields, func(f ValueField) bool { return f.Name == "Modal" })]
				fields = modal.Nested(Schemas()[modal.Type])
			}
			found = found || slices.ContainsFunc(fields, func(f ValueField) bool { return f.Name == field })
		}
		return found
	}
	if offers("command-palette", "CommandPaletteOptions", "Title") || !offers("command-palette", "CommandPaletteOptions", "Description") || !offers("modal", "ModalOptions", "Title") {
		t.Error("only CommandPalette's Modal.Title should leave the editors")
	}
}

func TestAdvancedBuildersRequireGo(t *testing.T) {
	for _, tc := range []struct{ id, options, field string }{
		{"chart", "ChartOptions", "Center"},
		{"command-palette", "CommandPaletteOptions", "BuildEmpty"},
		{"sidebar", "SidebarOptions", "HeaderContent"},
		{"header", "HeaderOptions", "Actions"},
		{"footer", "FooterOptions", "Actions"},
		{"drawer", "DrawerOptions", "Footer"},
	} {
		demo, _ := Find(tc.id)
		for _, value := range []any{nil, map[string]any{"mode": "record"}, map[string]any{"mode": "content", "text": "Detached"}} {
			_, err := demo.Normalize(Settings{Options: map[string]any{tc.options: map[string]any{tc.field: value}}})
			if err == nil || !strings.Contains(err.Error(), "configured in Go") {
				t.Fatalf("%s.%s accepted an unsupported builder: %v", tc.options, tc.field, err)
			}
		}
	}
}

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

func TestDrawerConfigurationRejectsInvalidExtents(t *testing.T) {
	demo, _ := Find("drawer")
	for _, patch := range []map[string]any{
		{"Extent": -1}, {"MinExtent": -1}, {"MaxExtent": -1}, {"MinExtent": 300, "MaxExtent": 200},
	} {
		if _, err := demo.Normalize(Settings{Options: map[string]any{"DrawerOptions": patch}}); err == nil {
			t.Fatalf("invalid drawer extent reached the preview: %v", patch)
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
