package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReportCoverage(t *testing.T) {
	ids := map[string]int{"button": 0}
	for _, omit := range []string{"", "field-report.json", "nested-report.json", "button/cleared/main.go", "button/field_1/main.go", "button/nested_1/main.go", "black-primary/system/main.go", "component"} {
		t.Run("omit_"+omit, func(t *testing.T) {
			dir := t.TempDir()
			for _, file := range []string{"field-report.json", "nested-report.json", "button/cleared/main.go", "button/field_1/main.go", "button/nested_1/main.go", "black-primary/system/main.go", "black-primary/light/main.go", "black-primary/dark/main.go"} {
				if file == omit {
					continue
				}
				path := filepath.Join(dir, file)
				if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
					t.Fatal(err)
				}
				value := `{"button":1}`
				if omit == "component" {
					value = `{"other":1}`
				}
				if err := os.WriteFile(path, []byte(value), 0644); err != nil {
					t.Fatal(err)
				}
			}
			if err := verifyReports(dir, ids); (err == nil) != (omit == "") {
				t.Fatal(omit, err)
			}
		})
	}
}
