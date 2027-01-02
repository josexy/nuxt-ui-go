package showcase

import (
	"go/ast"
	"go/parser"
	"go/token"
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
	for _, tc := range []struct {
		id, options   string
		fields, slots []string
	}{
		{"pin-input", "PinInputOptions", []string{"Variant", "Placeholder", "ReadOnly"}, []string{"item", "label", "separator"}},
		{"calendar", "CalendarOptions", []string{"Range", "ReadOnly", "Min", "Max", "WeekStart", "WeekNumbers", "BuildDay", "ViewControl"}, dateSlots},
		{"input-date", "InputDateOptions", []string{"InputOptions", "ReadOnly", "Step", "ShowCalendar", "Calendar", "BuildSeparator", "Clearable"}, dateSlots},
		{"input-time", "InputTimeOptions", []string{"ReadOnly", "TwelveHour", "Seconds", "Granularity", "Step", "StepSnapping", "Min", "Max"}, dateSlots},
		{"tree", "TreeOptions", []string{"PropagateSelect", "BubbleSelect", "OnLoad", "Multiple", "UI", "Style"}, nil},
		{"drawer", "DrawerOptions", []string{"SnapPoints", "OnSnap", "DismissDistance", "DismissVelocity", "Width", "MaxHeight", "Fullscreen"}, nil},
		{"slideover", "SlideoverOptions", []string{"Width", "MaxHeight", "Fullscreen"}, nil},
		{"checkbox", "CheckboxOptions", []string{"Loading", "LoadingIcon", "UncheckedIcon"}, nil},
		{"checkbox", "CheckboxTriOptions", []string{"Loading", "OnStateChange"}, nil},
		{"radio-group", "RadioGroupOptions", []string{"Max"}, nil},
		{"select-menu", "SelectMenuOptions", []string{"Filter", "ExternalFilter", "OnQuery", "SearchPlaceholder"}, nil},
		{"timeline", "TimelineOptions", []string{"Current"}, nil},
		{"textarea", "TextareaOptions", []string{"Password"}, nil},
		{"input-menu", "InputMenuOptions", []string{"Password"}, nil},
		{"carousel", "CarouselOptions", []string{"WatchDrag"}, nil},
		{"command-palette", "CommandPaletteOptions", []string{"Search", "UI", "Style"}, nil},
	} {
		t.Run(tc.id, func(t *testing.T) {
			demo, ok := Find(tc.id)
			if !ok {
				t.Fatal("missing example")
			}
			check := func(patch map[string]any) {
				t.Helper()
				if _, err := demo.Normalize(Settings{Options: map[string]any{tc.options: patch}}); err == nil {
					t.Errorf("accepted retired %s option: %v", tc.options, patch)
				}
			}
			for _, field := range tc.fields {
				check(map[string]any{field: true})
			}
			for _, slot := range tc.slots {
				check(map[string]any{"Slots": map[string]any{slot: map[string]any{}}})
			}
		})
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
