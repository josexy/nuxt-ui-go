package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReferencesExcludeMaintenanceDocuments(t *testing.T) {
	root := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("ui/doc.go", "package nui\n")
	for _, name := range []string{"advanced", "compatibility", "forms-data", "foundations", "i18n", "inputs", "options", "overlays-navigation"} {
		write("docs/"+name+".md", "# Guide\n\n## Button\n\nCurrent button usage.\n")
	}
	for _, name := range []string{"migration", "audit-review", "future-investigation", "performance"} {
		write("docs/"+name+".md", "# Maintenance\n\n## Button\n\nRetired or unverified behavior.\n")
	}
	g, err := newGenerator(root, root)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, doc := range g.docs {
		if strings.Contains(strings.Join(doc.lines, "\n"), "Retired or unverified") {
			t.Errorf("maintenance document entered public references: %s", doc.name)
		}
		found = found || doc.name == "foundations.md"
	}
	if !found {
		t.Fatal("current usage guide was excluded")
	}
}

func TestPreviewFilteringPreservesToggleUsage(t *testing.T) {
	text := "Use Toggle to switch a setting.\n\nClick the preview toggle to try it.\n\nA checkbox can toggle its value with Space."
	got := filterProse(text, previewOnly)
	if !strings.Contains(got, "Use Toggle") || !strings.Contains(got, "with Space") || strings.Contains(got, "preview") {
		t.Fatalf("usage or preview prose was filtered incorrectly: %s", got)
	}
}
