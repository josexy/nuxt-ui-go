// Package apisource reads the nui package's source as the current build sees
// it, for the generators. Files a build constraint excludes, such as those
// tagged nui_legacy while the MyGo 1.0 migration is in progress, are left
// out, so a generator describes only what users can call.
package apisource

import (
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Package is the nui package's non-test source that the build includes.
type Package struct {
	Fset *token.FileSet
	// Files are the included files, by path relative to the root, in order.
	Files map[string]*ast.File
	Paths []string
	// names are the exported package-level identifiers the files declare.
	names map[string]bool
}

// Load parses root/ui with mode, skipping test files and files the default
// build context excludes (with cgo disabled, as the project builds).
func Load(root string, mode parser.Mode) (*Package, error) {
	dir := filepath.Join(root, "ui")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	ctx := build.Default
	ctx.CgoEnabled = false
	p := &Package{Fset: token.NewFileSet(), Files: map[string]*ast.File{}, names: map[string]bool{}}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		if ok, err := ctx.MatchFile(dir, name); err != nil {
			return nil, err
		} else if !ok {
			continue
		}
		f, err := parser.ParseFile(p.Fset, filepath.Join(dir, name), nil, mode)
		if err != nil {
			return nil, err
		}
		path := filepath.ToSlash(filepath.Join("ui", name))
		p.Files[path] = f
		p.Paths = append(p.Paths, path)
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil && d.Name.IsExported() {
					p.names[d.Name.Name] = true
				}
			case *ast.GenDecl:
				for _, s := range d.Specs {
					switch s := s.(type) {
					case *ast.TypeSpec:
						if s.Name.IsExported() {
							p.names[s.Name.Name] = true
						}
					case *ast.ValueSpec:
						for _, n := range s.Names {
							if n.IsExported() {
								p.names[n.Name] = true
							}
						}
					}
				}
			}
		}
	}
	slices.Sort(p.Paths)
	return p, nil
}

// Declares reports whether the included files declare name.
func (p *Package) Declares(name string) bool { return p.names[name] }

var nuiName = regexp.MustCompile(`\bnui\.([A-Z]\w*)`)

// Missing lists, sorted and once each, the names among names and the nui.X
// references in texts that the included files do not declare.
func (p *Package) Missing(names []string, texts ...string) []string {
	var out []string
	add := func(n string) {
		if !p.names[n] && !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	for _, n := range names {
		add(n)
	}
	for _, t := range texts {
		for _, m := range nuiName.FindAllStringSubmatch(t, -1) {
			add(m[1])
		}
	}
	slices.Sort(out)
	return out
}

// Skipped formats the catalog IDs a generator leaves out, for its output.
func Skipped(ids []string) string {
	if len(ids) == 0 {
		return ""
	}
	return fmt.Sprintf("Skipped %d catalog entries whose components are not migrated yet: %s", len(ids), strings.Join(ids, ", "))
}
