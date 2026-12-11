package showcase

import "testing"

func TestCatalogRejectsMissingOrStaleDescriptors(t *testing.T) {
	for _, tc := range []struct {
		name       string
		demos      []Demo
		registered []string
	}{
		{"missing", []Demo{{ID: "button"}, {ID: "input"}}, []string{"button"}},
		{"stale", []Demo{{ID: "button"}}, []string{"button", "removed"}},
		{"duplicate", []Demo{{ID: "button"}, {ID: "button"}}, []string{"button", "button"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if validateCatalog(tc.demos, tc.registered) == nil {
				t.Fatal("incomplete catalog was accepted")
			}
		})
	}
	if err := validateCatalog([]Demo{{ID: "button"}}, []string{"button"}); err != nil {
		t.Fatal(err)
	}
}
