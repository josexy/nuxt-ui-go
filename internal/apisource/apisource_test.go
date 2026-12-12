package apisource

import (
	"go/parser"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBuildConstraintsAndMissingDeclarations(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "ui"), 0755); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"active.go":      "package nui\nfunc Button() {}\ntype ButtonOptions struct{}\n",
		"excluded.go":    "//go:build ignore\n\npackage nui\ntype ExcludedOptions struct{}\n",
		"active_test.go": "package nui\nfunc TestOnly() {}\n",
	} {
		if err := os.WriteFile(filepath.Join(root, "ui", name), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := Load(root, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	if !p.Declares("Button") || p.Declares("ExcludedOptions") || p.Declares("TestOnly") {
		t.Fatal("build visibility", p.Paths)
	}
	if got := p.Missing([]string{"Button", "ExcludedOptions"}, "nui.ButtonOptions{}; nui.TestOnly(); nui.ExcludedOptions{}"); !slices.Equal(got, []string{"ExcludedOptions", "TestOnly"}) {
		t.Fatal(got)
	}
}
