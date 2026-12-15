// Genwebsite extracts public Go APIs and builds the website's example sources.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/josexy/nuxt-ui-go/internal/apisource"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
	"github.com/josexy/nuxt-ui-go/internal/website"
)

type field = website.Field
type api = website.Entry
type page struct {
	showcase.Demo
	API []api
}
type extractor struct {
	set          *token.FileSet
	types        map[string]ast.Expr
	parameters   map[string][]string
	declarations map[string]api
	notes        map[string]showcase.Text
	// props maps each XProps union to its XOptions.
	props map[string]string
}

func (e *extractor) print(n any) string {
	var out bytes.Buffer
	if err := format.Node(&out, e.set, n); err != nil {
		log.Fatal(err)
	}
	return out.String()
}
func (e *extractor) fields(expr ast.Expr, seen map[string]bool, owner string) []field {
	switch v := expr.(type) {
	case *ast.IndexExpr:
		return e.instantiatedFields(v.X, []ast.Expr{v.Index}, seen, owner)
	case *ast.IndexListExpr:
		return e.instantiatedFields(v.X, v.Indices, seen, owner)
	case *ast.Ident:
		// A Props union, interface{ XOptions | func() XOptions }, lists the
		// fields of the XOptions behind it.
		if options := e.props[v.Name]; options != "" {
			return e.fields(&ast.Ident{Name: options}, seen, options)
		}
		if seen[v.Name] {
			return nil
		}
		seen[v.Name] = true
		return e.fields(e.types[v.Name], seen, owner)
	case *ast.StructType:
		// Direct fields shadow promoted fields regardless of declaration order.
		declared := make(map[string]bool)
		for _, f := range v.Fields.List {
			for _, name := range f.Names {
				declared[name.Name] = true
			}
		}
		var result []field
		for _, f := range v.Fields.List {
			if len(f.Names) == 0 {
				for _, promoted := range e.fields(f.Type, seen, owner) {
					if !declared[promoted.Name] {
						result = append(result, promoted)
					}
				}
				continue
			}
			for _, name := range f.Names {
				if !name.IsExported() {
					continue
				}
				comment := strings.TrimSpace(f.Doc.Text() + " " + f.Comment.Text())
				if len(f.Names) > 1 && strings.HasPrefix(comment, f.Names[0].Name+" ") && name.Name != f.Names[0].Name {
					comment = ""
				}
				typeName := e.print(f.Type)
				zero := "zero value"
				switch {
				case typeName == "bool":
					zero = "false"
				case typeName == "string":
					zero = `""`
				case strings.HasPrefix(typeName, "Optional["):
					zero = "unset"
				case strings.HasPrefix(typeName, "*") || strings.HasPrefix(typeName, "[]") || strings.HasPrefix(typeName, "map[") || strings.HasPrefix(typeName, "func("):
					zero = "nil"
				case typeName == "Size":
					zero = "SizeDefault"
				case typeName == "Color":
					zero = "ColorDefault"
				case typeName == "Variant":
					zero = "VariantDefault"
				case strings.HasPrefix(typeName, "int") || strings.HasPrefix(typeName, "float") || typeName == "time.Duration":
					zero = "0"
				}
				description := e.notes[name.Name]
				if owner == "KeyedTableOptions" {
					description = e.notes["TableOptions."+name.Name]
				}
				if specific, ok := e.notes[owner+"."+name.Name]; ok {
					description = specific
				}
				result = append(result, field{Name: name.Name, Type: typeName, Comment: comment, Description: description, Zero: zero})
			}
		}
		return result
	}
	return nil
}

// Resolve generic aliases so TableOptions still exposes concrete string callback
// fields in the API reference instead of disappearing or showing unbound K.
func (e *extractor) instantiatedFields(base ast.Expr, arguments []ast.Expr, seen map[string]bool, owner string) []field {
	fields := e.fields(base, seen, owner)
	name, ok := base.(*ast.Ident)
	if !ok {
		return fields
	}
	for i, parameter := range e.parameters[name.Name] {
		if i >= len(arguments) {
			break
		}
		pattern := regexp.MustCompile(`\b` + regexp.QuoteMeta(parameter) + `\b`)
		replacement := e.print(arguments[i])
		for j := range fields {
			fields[j].Type = pattern.ReplaceAllStringFunc(fields[j].Type, func(string) string { return replacement })
		}
	}
	return fields
}

// unionOptions returns the XOptions type a Props constraint such as
// interface{ ButtonOptions | func() ButtonOptions } admits, or "".
func unionOptions(iface *ast.InterfaceType) string {
	if iface.Methods == nil {
		return ""
	}
	found := ""
	for _, m := range iface.Methods.List {
		ast.Inspect(m.Type, func(n ast.Node) bool {
			if _, ok := n.(*ast.FuncType); ok {
				return false
			}
			if id, ok := n.(*ast.Ident); ok && found == "" && strings.HasSuffix(id.Name, "Options") {
				found = id.Name
			}
			return true
		})
	}
	return found
}

// extract reads the public API of the files included by the current build.
func extract(root string) *extractor {
	pkg, err := apisource.Load(root, parser.ParseComments)
	if err != nil {
		log.Fatal(err)
	}
	e := &extractor{set: pkg.Fset, types: map[string]ast.Expr{}, parameters: map[string][]string{}, declarations: map[string]api{}, notes: showcase.APINotes(), props: map[string]string{}}
	for _, file := range pkg.Paths {
		f := pkg.Files[file]
		// FileExports drops a union's terms, so read Props unions first.
		ast.Inspect(f, func(n ast.Node) bool {
			if spec, ok := n.(*ast.TypeSpec); ok {
				if iface, ok := spec.Type.(*ast.InterfaceType); ok {
					if options := unionOptions(iface); options != "" {
						e.props[spec.Name.Name] = options
					}
				}
			}
			return true
		})
		ast.FileExports(f)
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Recv != nil || !d.Name.IsExported() {
					continue
				}
				// Function signatures only, never function bodies in the API table.
				copyDecl := *d
				copyDecl.Body = nil
				copyDecl.Doc = nil
				e.declarations[d.Name.Name] = api{Name: d.Name.Name, Signature: e.print(&copyDecl), File: file, Line: e.set.Position(d.Pos()).Line}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					if t, ok := spec.(*ast.TypeSpec); ok && t.Name.IsExported() {
						e.types[t.Name.Name] = t.Type
						if t.TypeParams != nil {
							for _, parameter := range t.TypeParams.List {
								for _, name := range parameter.Names {
									e.parameters[t.Name.Name] = append(e.parameters[t.Name.Name], name.Name)
								}
							}
						}
						e.declarations[t.Name.Name] = api{Name: t.Name.Name, Signature: "type " + e.print(t), File: file, Line: e.set.Position(t.Pos()).Line}
					}
				}
			}
		}
	}
	return e
}

// mygoVersion is the MyGo version go.mod pins, without its "v", so that the
// site names what its previews run on without a copy to keep up to date.
func mygoVersion(root string) (string, error) {
	mod, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return "", err
	}
	m := regexp.MustCompile(`(?m)^\s*github\.com/egoist/mygo v(\S+)`).FindSubmatch(mod)
	if m == nil {
		return "", fmt.Errorf("%s/go.mod does not require github.com/egoist/mygo", root)
	}
	return string(m[1]), nil
}

func write(path string, data []byte) {
	if existing, err := os.ReadFile(path); err == nil && bytes.Equal(existing, data) {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		log.Fatal(err)
	}
}

func collectPages(root string) []page {
	e := extract(root)
	var pages []page
	for _, demo := range website.NewCatalog().Demos {
		p := page{Demo: demo}
		for _, name := range append(slices.Clone(demo.Symbols), demo.Types...) {
			a, ok := e.declarations[name]
			if !ok {
				log.Fatalf("%s: missing public API %s", demo.ID, name)
			}
			a.Fields = e.fields(&ast.Ident{Name: name}, map[string]bool{}, name)
			for i := range a.Fields {
				if description, ok := e.notes[name+"."+a.Fields[i].Name]; ok {
					a.Fields[i].Description = description
				}
			}
			p.API = append(p.API, a)
		}
		pages = append(pages, p)
	}

	return pages
}

func writeAsset(out, name string, data []byte) string {
	sum := sha256.Sum256(data)
	ext := filepath.Ext(name)
	file := fmt.Sprintf("%s.%x%s", strings.TrimSuffix(name, ext), sum[:8], ext)
	write(filepath.Join(out, file), data)
	return file
}

func references(out, base, version string, pages []page) website.Manifest {
	m := website.Manifest{Base: base, MyGo: version, API: make(map[string]string, len(pages))}
	for _, p := range pages {
		b, err := json.Marshal(p.API)
		if err != nil {
			log.Fatal(err)
		}
		m.API[p.ID] = writeAsset(out, "api/"+p.ID+".json", b)
	}
	return m
}

func main() {
	root := flag.String("root", ".", "repository root")
	out := flag.String("out", "", "generate standalone static site in this directory")
	base := flag.String("base", "/", "static site base path")
	check := flag.Bool("check", false, "verify the checked-in examples without overwriting them")
	programs := flag.String("programs", "", "also write standalone programs here for compilation")
	flag.Parse()
	pages := collectPages(*root)
	views, err := showcase.PreviewSource()
	if err != nil {
		log.Fatal(err)
	}
	generated := filepath.Join(*root, "internal/showcase/preview/generated.go")
	if *check {
		existing, err := os.ReadFile(generated)
		if err != nil || !bytes.Equal(bytes.ReplaceAll(existing, []byte("\r\n"), []byte("\n")), []byte(views)) {
			log.Fatalf("%s is stale. Run task website:build", generated)
		}
	} else {
		write(generated, []byte(views))
	}
	if *programs != "" {
		for _, p := range pages {
			_, source, err := p.Source(showcase.Settings{})
			if err != nil {
				log.Fatal(p.ID, ": ", err)
			}
			write(filepath.Join(*programs, p.ID, "main.go"), []byte(source))
		}
	}
	mygo, err := mygoVersion(*root)
	if err != nil {
		log.Fatal(err)
	}

	if *out != "" {
		prefix, err := website.BasePath(*base)
		if err != nil {
			log.Fatal(err)
		}
		m := references(*out, prefix, mygo, pages)
		if err := renderSite(*root, *out, m, pages); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Generated %d API references under %s\n", len(m.API), prefix)
	}
}
