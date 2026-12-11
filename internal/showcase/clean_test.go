package showcase

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCleanPreservesEvaluatedOperandsAndDiscardedValues(t *testing.T) {
	source := `package main
func flag(label string) bool { println(label); return true }
func number() int { println("number"); return 1 }
func main() {
 if flag("and") && false { println("unreachable") }
 if flag("or") || true { println("branch") }
 unused := number()+1
 value := struct{ Enabled bool }{Enabled: flag("field")}
 println(false || false)
}`
	got, err := clean(source)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "main.go")
	if err := os.WriteFile(path, []byte(got), 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CGO_ENABLED", "0")
	out, err := exec.Command("go", "run", path).CombinedOutput()
	if err != nil {
		t.Fatalf("cleaned example does not run: %v\n%s\n%s", err, out, got)
	}
	if strings.ReplaceAll(string(out), "\r\n", "\n") != "and\nor\nbranch\nnumber\nfield\nfalse\n" {
		t.Fatalf("cleanup changed evaluated expressions: %s\n%s", out, got)
	}
}

func TestCleanConstantReturnsKeepReachableFallbacks(t *testing.T) {
	source := `package main
func enabled() string { if true { return "enabled" }; return "unreachable" }
func disabled() string { if false { return "unreachable" }; return "disabled" }
func dynamic(on bool) string { if on { return "on" }; return "fallback" }
func labels(on bool) string { if on { goto end }; return "before"; end: return "after" }
func main() { println(enabled(), disabled(), dynamic(false), labels(true)) }
`
	got, err := clean(source)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "unreachable") || !strings.Contains(got, `"fallback"`) || !strings.Contains(got, `"after"`) {
		t.Fatalf("constant cleanup changed reachable branches:\n%s", got)
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "example.go", got, 0)
	if err != nil {
		t.Fatal(err)
	}
	var config types.Config
	if _, err := config.Check("main", fset, []*ast.File{file}, nil); err != nil {
		t.Fatalf("cleaned branches do not type-check: %v\n%s", err, got)
	}
}

func TestCleanUnusedCallsAndConversionsRemainValid(t *testing.T) {
	got, err := clean(`package main
func build() int { println("built"); return 1 }
func main() { height:=float32(220); item:=build(); _ = 0 }
`)
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "example.go", got, 0)
	if err != nil {
		t.Fatal(err)
	}
	var config types.Config
	if _, err := config.Check("main", fset, []*ast.File{file}, nil); err != nil {
		t.Fatalf("discarded values broke copied code: %v\n%s", err, got)
	}
	if strings.Count(got, "build()") != 2 {
		t.Fatal("removed a widget-building call")
	}
}

func TestCleanMultipleAssignmentsAndCallbackScopes(t *testing.T) {
	got, err := clean(`package main
func pair() (int,int) { return 1,2 }
func main() {
 title, description := "unused", "keep"
 println(description)
 var previous, finish func(bool)
 previous, finish = finish, func(bool) {}
 finish(true)
 a,b := pair()
 a,c := pair()
 println(a,c)
 func(previous bool) { println(previous) }(true)
}`)
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "example.go", got, 0)
	if err != nil {
		t.Fatal(err)
	}
	var config types.Config
	if _, err := config.Check("main", fset, []*ast.File{file}, nil); err != nil {
		t.Fatalf("edited multi-assignment or shadowed callback broke copied code: %v\n%s", err, got)
	}
}

func TestToastCopiedCodeHasNoUnreachableFallback(t *testing.T) {
	demo, _ := Find("toast")
	for _, values := range []map[string]any{{}, {"action": true}, {"action": false}, {"sameID": false}, {"sameID": true, "persistent": true}} {
		cfg, err := demo.Normalize(Settings{Values: values})
		if err != nil {
			t.Fatal(err)
		}
		_, code, err := demo.Source(cfg)
		if err != nil {
			t.Fatal(err)
		}
		file, err := parser.ParseFile(token.NewFileSet(), "toast.go", code, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			if body, ok := n.(*ast.BlockStmt); ok {
				for i, stmt := range body.List {
					if _, returned := stmt.(*ast.ReturnStmt); returned && i+1 < len(body.List) {
						t.Fatalf("unreachable Toast fallback for %v:\n%s", values, code)
					}
				}
			}
			return true
		})
	}
}

func TestCleanIgnoresFieldNamesWhenFindingVariableReads(t *testing.T) {
	source := `package main
func consume(any) {}
func view(enabled bool) {
	shape := struct{ cells, caption bool }{enabled, enabled}
	func() {
		var cells *int
		if shape.cells { cells = nil }
		var caption func()
		if shape.caption { caption = func() {} }
	}()
	func() {
		value := "keep this value"
		consume(value)
	}()
}`
	got, err := clean(source)
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "example.go", got, 0)
	if err != nil {
		t.Fatal(err)
	}
	var config types.Config
	if _, err := config.Check("main", fset, []*ast.File{file}, nil); err != nil {
		t.Fatalf("cleaned example does not type-check: %v\n%s", err, got)
	}
	if !strings.Contains(got, `"keep this value"`) || !strings.Contains(got, "consume(value)") {
		t.Fatalf("removing unused variables changed the other scope:\n%s", got)
	}
}
