package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/josexy/nuxt-ui-go/internal/showcase"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func TestMyGoVersionComesFromGoMod(t *testing.T) {
	v, err := mygoVersion("../../..")
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^\d+\.\d+\.\d+`).MatchString(v) {
		t.Fatalf("MyGo version %q, want a semantic version without its v", v)
	}
	if _, err := mygoVersion(t.TempDir()); err == nil {
		t.Fatal("a missing go.mod gave no error")
	}
}

func TestEveryPaletteNameHasASwatch(t *testing.T) {
	primary, neutral := showcase.PrimaryColors(), nui.NeutralPaletteNames()
	colors, err := swatches(primary, neutral)
	if err != nil {
		t.Fatal(err)
	}
	color := regexp.MustCompile(`^#[0-9a-f]{6}$`)
	for _, name := range append(primary, neutral...) {
		if !color.MatchString(colors[name]) {
			t.Errorf("palette %q has swatch %q, want a #rrggbb color", name, colors[name])
		}
	}
	if colors["black"] == colors["green"] || colors["slate"] == colors["zinc"] {
		t.Errorf("distinct palettes share a swatch: %v", colors)
	}
	if _, err := swatches([]string{"no-such-palette"}); err == nil {
		t.Error("an unknown palette name gave no error")
	}
}

func TestAPISourcePathsAreRepositoryRelative(t *testing.T) {
	e := extract("../../..")
	for _, name := range []string{"Button", "ButtonOptions"} {
		entry := e.declarations[name]
		if entry.File != "ui/button.go" || entry.Line <= 0 {
			t.Errorf("%s source location = %q:%d, want ui/button.go and a positive line", name, entry.File, entry.Line)
		}
	}
}

func TestExtractLeavesOutLegacyFiles(t *testing.T) {
	e := extract("../../..")
	if _, ok := e.declarations["ButtonOptions"]; !ok {
		t.Fatal("a migrated type is missing")
	}
	// The exported types declared only in nui_legacy files of ui.
	files, err := filepath.Glob("../../../ui/*.go")
	if err != nil {
		t.Fatal(err)
	}
	legacy, built := map[string]bool{}, map[string]bool{}
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		into := built
		if len(f.Comments) > 0 && f.Comments[0].Pos() < f.Package && strings.Contains(f.Comments[0].Text()+f.Comments[0].List[0].Text, "go:build nui_legacy") {
			into = legacy
		}
		for _, decl := range f.Decls {
			if d, ok := decl.(*ast.GenDecl); ok && d.Tok == token.TYPE {
				for _, spec := range d.Specs {
					if name := spec.(*ast.TypeSpec).Name; name.IsExported() {
						into[name.Name] = true
					}
				}
			}
		}
	}
	n := 0
	for name := range legacy {
		if built[name] {
			continue
		}
		n++
		if _, ok := e.declarations[name]; ok {
			t.Errorf("%s, declared only in a nui_legacy file, was extracted", name)
		}
	}
	if n == 0 {
		t.Skip("no type is declared only in a nui_legacy file")
	}
}

// A Props union shows the fields of the Options behind it.
func TestPropsUnionListsOptionsFields(t *testing.T) {
	e := extract("../../..")
	fields := e.fields(&ast.Ident{Name: "ButtonProps"}, map[string]bool{}, "ButtonProps")
	names := map[string]bool{}
	for _, f := range fields {
		names[f.Name] = true
	}
	if !names["Variant"] || !names["Loading"] || !names["Slots"] {
		t.Fatalf("ButtonProps fields: %v", names)
	}
	if !strings.Contains(e.declarations["Button"].Signature, "[L ui.StringValue, P ButtonProps]") {
		t.Fatalf("signature lost its type parameters: %s", e.declarations["Button"].Signature)
	}
}
