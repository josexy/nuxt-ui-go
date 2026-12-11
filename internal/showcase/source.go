package showcase

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"reflect"
	"slices"
	"strings"

	nui "github.com/josexy/nuxt-ui-go/ui"
)

var reflectTypeOfAppConfig = reflect.TypeFor[nui.AppConfig]()

var imports = map[string]string{
	"fmt": "fmt", "time": "time", "strings": "strings", "slices": "slices", "cmp": "cmp", "context": "context", "log": "log",
	"base64": "encoding/base64", "errors": "errors",
	"mygo": "github.com/egoist/mygo", "ui": "github.com/egoist/mygo/ui", "s": "github.com/egoist/mygo/style",
	"nui": nuiPackagePath, "lucide": "github.com/josexy/nuxt-ui-go/icons/lucide",
	"showcase": "github.com/josexy/nuxt-ui-go/internal/showcase",
}

// FormatSource resolves imports from the code's own Go syntax.
func FormatSource(pkg, body string) (string, error) {
	f, err := parser.ParseFile(token.NewFileSet(), "example.go", "package "+pkg+"\n"+body, 0)
	if err != nil {
		return "", err
	}
	used := map[string]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		if selector, ok := n.(*ast.SelectorExpr); ok {
			if ident, ok := selector.X.(*ast.Ident); ok && imports[ident.Name] != "" {
				used[ident.Name] = true
			}
		}
		return true
	})
	var names []string
	for name := range used {
		names = append(names, name)
	}
	slices.SortFunc(names, func(a, b string) int {
		aExternal, bExternal := strings.Contains(imports[a], "."), strings.Contains(imports[b], ".")
		if aExternal != bExternal {
			if aExternal {
				return 1
			}
			return -1
		}
		return strings.Compare(imports[a], imports[b])
	})
	var out bytes.Buffer
	fmt.Fprintf(&out, "package %s\n\nimport (\n", pkg)
	previousExternal := false
	for _, name := range names {
		external := strings.Contains(imports[name], ".")
		if external && !previousExternal {
			out.WriteByte('\n')
		}
		previousExternal = external
		if name == "nui" || name == "s" {
			fmt.Fprintf(&out, "%s %q\n", name, imports[name])
		} else {
			fmt.Fprintf(&out, "%q\n", imports[name])
		}
	}
	out.WriteString(")\n\n" + body)
	formatted, err := format.Source(out.Bytes())
	return string(formatted), err
}

// Source returns the copyable code of the example for input: the view's
// statements, and a complete program.
func (d Demo) Source(input Settings) (string, string, error) {
	cfg, err := d.Normalize(input)
	if err != nil {
		return "", "", err
	}
	source := &valueSource{}
	body, err := d.codeView(cfg, source)
	if err != nil {
		return "", "", err
	}
	var configLines []string
	for _, patch := range []any{d.appFields(func(key string) any { return cfg.Values[key] }), cfg.Options["AppConfig"]} {
		if m, ok := patch.(map[string]any); ok && len(m) > 0 {
			lines, err := assignments(reflectTypeOfAppConfig, m, "config", "AppConfig", source)
			if err != nil {
				return "", "", err
			}
			configLines = append(configLines, lines...)
		}
	}
	var state strings.Builder
	state.WriteString(strings.TrimSpace(d.State))
	var setup strings.Builder
	setup.WriteString(strings.TrimSpace(d.Setup))
	keys := make([]string, 0, len(source.pointers))
	for key := range source.pointers {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	for _, key := range keys {
		p := source.pointers[key]
		state.WriteString("\n" + p.name + " " + p.typ)
		setup.WriteString("\napp." + p.name + " = " + p.init)
	}
	window := ""
	if source.window {
		state.WriteString("\nWindow *mygo.Window")
		window = "app.Window = "
	}
	mode := map[string]string{"light": "LightMode", "dark": "DarkMode", "system": "SystemMode"}[cfg.Mode]
	primaryPalette := fmt.Sprintf("palettes.Primary, _ = nui.PaletteByName(%q)", cfg.Primary)
	black := ""
	if cfg.Primary == "black" {
		primaryPalette = ""
		black = ".WithBlackPrimary()"
	}
	// main makes the model, then the window's configuration.
	var mainLines []string
	for _, block := range []string{
		"app := &model{}\n" + setup.String(),
		"palettes := nui.DefaultPalettes()\n" + primaryPalette + "\n" + fmt.Sprintf("palettes.Neutral, _ = nui.PaletteByName(%q)", cfg.Neutral) + "\n" +
			fmt.Sprintf("config := nui.AppConfig{Mode: nui.%s, Light: nui.NewTokens(false, palettes)%s, Dark: nui.NewTokens(true, palettes)%s}", mode, black, black) + "\n" +
			strings.Join(configLines, "\n"),
	} {
		for line := range strings.SplitSeq(block, "\n") {
			if strings.TrimSpace(line) != "" {
				mainLines = append(mainLines, line)
			}
		}
	}
	code := fmt.Sprintf(`type model struct {
%s
}

func (app *model) view(theme nui.Theme) {
%s
}

func main() {
	%s

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale(%q)
		%smygo.NewWindow(mygo.WindowOptions{Title: %q, Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
`, state.String(), body, strings.Join(mainLines, "\n"), cfg.Locale, window, d.Name+" · NuxtUI Go")
	full, err := FormatSource("main", code)
	if err != nil {
		return "", "", fmt.Errorf("%s: %w\n%s", d.ID, err, code)
	}
	full, err = clean(full)
	if err != nil {
		return "", "", err
	}
	view, err := viewBody(full)
	if err != nil {
		return "", "", err
	}
	fragment := "// Inside a view; theme is the nui.Theme that nui.App returned.\n"
	if strings.Contains(view, "app.") {
		fragment += "// app is the example's model, made outside the view: see the complete program.\n"
	}
	return fragment + view, full, nil
}

// viewBody returns the statements of the program's view method.
func viewBody(full string) (string, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "main.go", full, 0)
	if err != nil {
		return "", err
	}
	for _, decl := range f.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Name.Name == "view" && fn.Body != nil {
			start, end := fset.Position(fn.Body.Lbrace).Offset+1, fset.Position(fn.Body.Rbrace).Offset
			var lines []string
			for line := range strings.SplitSeq(strings.Trim(full[start:end], "\n"), "\n") {
				lines = append(lines, strings.TrimPrefix(line, "\t"))
			}
			return strings.Join(lines, "\n") + "\n", nil
		}
	}
	return "", fmt.Errorf("the program has no view")
}

// PreviewSource compiles the catalog's templates into the views the website
// previews run, natively and in WebAssembly.
func PreviewSource() (string, error) {
	var body, cases strings.Builder
	body.WriteString(`// Example is a running example: its view follows the showcase.Config it is
// given, and Dispose stops its work.
type Example interface {
	View(nui.Theme, showcase.Config)
	Deactivate()
	Dispose()
	SetReport(func(string, []string))
	SetWindow(*mygo.Window)
	SetHostedToastViewport(bool)
}
`)
	for _, demo := range Catalog() {
		name := strings.ReplaceAll(demo.ID, "-", "_") + "Example"
		view, err := demo.previewView()
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&body, "type %s struct {\nLive showcase.Runtime\n%s\n}\n", name, demo.State)
		fmt.Fprintf(&body, "func (app *%s) View(theme nui.Theme, cfg showcase.Config) {\n%s\n}\n", name, view)
		fmt.Fprintf(&body, "func (app *%s) SetReport(fn func(string, []string)) { app.Live.SetReport(fn) }\n", name)
		fmt.Fprintf(&body, "func (app *%s) SetWindow(window *mygo.Window) { app.Live.Window = window }\n", name)
		fmt.Fprintf(&body, "func (app *%s) SetHostedToastViewport(hosted bool) { app.Live.HostedToastViewport = hosted }\n", name)
		fmt.Fprintf(&body, "func (app *%s) Dispose() { app.Live.Dispose(%s) }\n", name, demo.disposeBody())
		deactivate := deactivators[demo.ID]
		if deactivate != "" {
			deactivate += "; "
		}
		fmt.Fprintf(&body, "func (app *%s) Deactivate() { %sapp.Dispose() }\n", name, deactivate)
		fmt.Fprintf(&cases, "case %q:\napp := &%s{}\n%s\nreturn app, nil\n", demo.ID, name, demo.Setup)
	}
	fmt.Fprintf(&body, "// New returns a new example of the catalog entry id.\nfunc New(id string) (Example, error) {\nswitch id {\n%s}\nreturn nil, fmt.Errorf(\"unknown example %%s\", id)\n}\n", cases.String())
	source, err := FormatSource("preview", body.String())
	if err != nil {
		return "", fmt.Errorf("%w\n%s", err, body.String())
	}
	return "// Code generated by go run ./internal/cmd/genwebsite; DO NOT EDIT.\n\n" + source, nil
}

// disposers stop an example's background work, by catalog ID, as Go
// function literals. Components with jobs add theirs as they are migrated.
var disposers = map[string]string{
	"tree":            "func(){if app.Cleanup!=nil{app.Cleanup()}}",
	"command-palette": "func(){if app.Cleanup!=nil{app.Cleanup()}}",
}

// Deactivation is an application action before a cached native page unmounts.
// Close transient overlays and work, but preserve drafts, data and selections.
var deactivators = map[string]string{
	"select":          "app.Open.Set(false); app.ManyOpen.Set(false)",
	"input-menu":      "app.Open.Set(false)",
	"select-menu":     "app.Open.Set(false); app.Current++; app.RemoteLoading.Set(false)",
	"popover":         "app.Open.Set(false)",
	"modal":           "app.Open.Set(false)",
	"slideover":       "app.Open.Set(false)",
	"dropdown-menu":   "app.Open.Set(false)",
	"context-menu":    "app.Open.Set(false)",
	"command-palette": "app.Open.Set(false)",
	"drawer":          "app.Open.Set(false)",
	"sidebar":         "app.Sidebar.Open.Set(false)",
	"header":          "app.Open.Set(false)",
	"form":            "app.Form.Cancel()",
	"file-upload":     "app.Files.Dispose()",
}

// disposeBody is what stops an example's background work, or nil.
func (d Demo) disposeBody() string {
	if body, ok := disposers[d.ID]; ok {
		return body
	}
	return "nil"
}
