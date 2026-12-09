//go:build nui_legacy

package main

import (
	"testing"

	"github.com/josexy/nuxt-ui-go/internal/showcase"
)

// These tests return as Table, Sidebar and the choice components migrate.

func TestTableOptionsAliasHasConcreteCallbackFields(t *testing.T) {
	e := extract("../../..")
	fields := e.fields(e.types["TableOptions"], map[string]bool{}, "TableOptions")
	want := map[string]string{"OnActivate": "func(string)", "OnChange": "func()"}
	for _, field := range fields {
		if kind, ok := want[field.Name]; ok {
			if field.Type != kind || field.Description != e.notes["TableOptions."+field.Name] {
				t.Fatalf("alias field %s: %+v", field.Name, field)
			}
			delete(want, field.Name)
		}
	}
	if len(want) != 0 {
		t.Fatalf("generic alias lost callback fields: %v", want)
	}
}

func TestSidebarDescriptionsDoNotInheritAccordionMeaning(t *testing.T) {
	e := extract("../../..")
	for _, name := range []string{"SidebarOptions", "AccordionOptions"} {
		fields := e.fields(e.types[name], map[string]bool{}, name)
		var description showcase.Text
		for _, f := range fields {
			if f.Name == "Collapsible" {
				description = f.Description
			}
		}
		key := name + ".Collapsible"
		if description.EN == "" || description != e.notes[key] {
			t.Fatalf("%s has the wrong collapse description: %+v", name, description)
		}
	}
}

func TestChoiceAPITablesUseTheDeclaredAlias(t *testing.T) {
	e := extract("../../..")
	for _, tc := range []struct{ owner, field string }{
		{"CheckboxOptions", "Loading"},
		{"CheckboxTriOptions", "Loading"},
		{"SwitchOptions", "Loading"},
		{"CheckboxOptions", "UncheckedIcon"},
		{"SwitchOptions", "UncheckedIcon"},
		{"CheckboxGroupOptions", "Max"},
		{"RadioGroupOptions", "Max"},
		{"CheckboxOptions", "Variant"},
		{"CheckboxGroupOptions", "Variant"},
	} {
		fields := e.fields(e.types[tc.owner], map[string]bool{}, tc.owner)
		found := false
		for _, f := range fields {
			if f.Name == tc.field {
				found = true
				want := e.notes[tc.owner+"."+tc.field]
				if want.EN == "" || want.ZH == "" || f.Description != want {
					t.Errorf("%s.%s lost its component-specific meaning: %+v", tc.owner, tc.field, f.Description)
				}
			}
		}
		if !found {
			t.Errorf("%s.%s missing from API table", tc.owner, tc.field)
		}
	}
}
