package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestMissingCatalogAPIStopsBeforeWriting(t *testing.T) {
	root := t.TempDir()
	for name, content := range map[string]string{
		"ui/button.go":                         "package nui\nfunc Button() {}\n",
		"internal/showcase/catalog.json":       `[{"id":"unavailable","symbols":["RemovedComponent"]}]`,
		"internal/showcase/field_types_gen.go": "previous descriptors\n",
	} {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("CGO_ENABLED", "0")
	out, err := exec.Command("go", "run", ".", "-root", root).CombinedOutput()
	if err == nil || !strings.Contains(string(out), "unavailable: missing public API RemovedComponent") {
		t.Fatalf("missing component did not fail generation: %v\n%s", err, out)
	}
	data, err := os.ReadFile(filepath.Join(root, "internal/showcase/field_types_gen.go"))
	if err != nil || string(data) != "previous descriptors\n" {
		t.Fatal("failed generation modified output", err, string(data))
	}
}
