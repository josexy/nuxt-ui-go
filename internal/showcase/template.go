package showcase

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"

	nui "github.com/josexy/nuxt-ui-go/ui"
)

// A template's {{key}} placeholders are parsed as identifiers with this
// prefix, so that they can be found by position.
const placeholderPrefix = "_P_"

var placeholder = regexp.MustCompile(`\{\{(\w+)\}\}`)

const parsePrefix = "package main\nfunc example(){\n"

// tmpl is a template parsed with its placeholders as identifiers.
type tmpl struct {
	src  string
	fset *token.FileSet
	file *ast.File
}

func parseTemplate(body string) (*tmpl, error) {
	src := placeholder.ReplaceAllString(body, placeholderPrefix+"$1")
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "template.go", parsePrefix+src+"\n}", 0)
	if err != nil {
		return nil, err
	}
	t := &tmpl{src: src, fset: fset, file: f}
	idents := 0
	ast.Inspect(f, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && strings.HasPrefix(id.Name, placeholderPrefix) {
			idents++
		}
		return true
	})
	if strings.Count(src, placeholderPrefix) != idents {
		return nil, fmt.Errorf("a placeholder may stand only for a Go expression, not inside a string")
	}
	return t, nil
}

func parseExpr(src string) (ast.Expr, error) { return parser.ParseExpr(src) }

func (t *tmpl) start(n ast.Node) int { return t.fset.Position(n.Pos()).Offset - len(parsePrefix) }
func (t *tmpl) end(n ast.Node) int   { return t.fset.Position(n.End()).Offset - len(parsePrefix) }

// edit replaces src[start:end] with text.
type edit struct {
	start, end int
	text       string
}

// apply returns src[start:end] with the edits inside it. An edit inside an
// earlier, larger one is part of that one's text and is skipped.
func (t *tmpl) apply(start, end int, edits []edit) string {
	sorted := slices.Clone(edits)
	slices.SortFunc(sorted, func(a, b edit) int {
		if a.start != b.start {
			return a.start - b.start
		}
		return b.end - a.end
	})
	var b strings.Builder
	pos := start
	for _, e := range sorted {
		if e.start < pos || e.end > end {
			continue
		}
		b.WriteString(t.src[pos:e.start])
		b.WriteString(e.text)
		pos = e.end
	}
	b.WriteString(t.src[pos:end])
	return b.String()
}

func (t *tmpl) text(n ast.Node, edits []edit) string { return t.apply(t.start(n), t.end(n), edits) }

func (d Demo) control(key string) (Control, bool) {
	for _, c := range d.Controls {
		if c.Key == key {
			return c, true
		}
	}
	return Control{}, false
}

// placeholders returns an edit for each placeholder of t, giving each the
// text fn returns for it.
func (d Demo) placeholders(t *tmpl, fn func(c Control, id *ast.Ident, parents []ast.Node) (string, error)) ([]edit, error) {
	var edits []edit
	var stack []ast.Node
	var err error
	ast.Inspect(t.file, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return false
		}
		if id, ok := n.(*ast.Ident); ok && strings.HasPrefix(id.Name, placeholderPrefix) && err == nil {
			key := strings.TrimPrefix(id.Name, placeholderPrefix)
			c, ok := d.control(key)
			if !ok {
				err = fmt.Errorf("%s: unknown parameter {{%s}}", d.ID, key)
			} else {
				var text string
				text, err = fn(c, id, stack)
				edits = append(edits, edit{t.start(id), t.end(id), text})
			}
		}
		stack = append(stack, n)
		return true
	})
	return edits, err
}

// followed reports whether MyGo follows what code under parents reads: the
// innermost function literal returns a value, as a binding, a memo or a
// Derive does. A function returning nothing is a body, run once as its
// part is made, or a handler, and code outside any function is the view.
func followed(parents []ast.Node) bool {
	for _, parent := range slices.Backward(parents) {
		if fn, ok := parent.(*ast.FuncLit); ok {
			return fn.Type.Results != nil && len(fn.Type.Results.List) > 0
		}
	}
	return false
}

// argumentLiteral returns the outermost composite literal among parents,
// within the innermost function, that is a call's argument, with that call.
func argumentLiteral(parents []ast.Node) (*ast.CompositeLit, *ast.CallExpr) {
	var lit *ast.CompositeLit
	var call *ast.CallExpr
	for i := len(parents) - 1; i > 0; i-- {
		if _, ok := parents[i].(*ast.FuncLit); ok {
			break
		}
		if l, ok := parents[i].(*ast.CompositeLit); ok {
			if c, ok := parents[i-1].(*ast.CallExpr); ok && slices.Contains(c.Args, ast.Expr(l)) {
				lit, call = l, c
			}
		}
	}
	return lit, call
}

// bindingsOf finds the values All fields edits in t: the Options literals
// passed to the example's components, a ComponentTheme given to
// WithComponent, and (data) the collections its Data makes.
func (d Demo) bindingsOf(t *tmpl, data bool) []Binding {
	var result []Binding
	counts := map[string]int{}
	add := func(lit *ast.CompositeLit, typ reflect.Type, name, component string, within *ast.CallExpr) {
		if slices.ContainsFunc(result, func(b Binding) bool { return b.literal == lit }) {
			return
		}
		counts[name]++
		id := name
		if counts[name] > 1 {
			id += strconv.Itoa(counts[name])
		}
		b := Binding{ID: id, Name: name, Type: goType(typ), Defaults: d.literalDefaults(lit, typ), typ: typ, literal: lit, component: component, within: within, data: data}
		if typ.Kind() == reflect.Struct {
			b.Fields = componentFields(typ, component)
			for i := range b.Fields {
				if b.Fields[i].Type == "nui.Slots" {
					b.Fields[i].Slots = slotsOf(strings.TrimPrefix(b.Type, "nui."), component)
				}
				if key := placeholderIn(literalField(lit, typ, b.Fields[i].Name)); key != "" && b.Fields[i].Name != "AccessibleLabel" {
					b.Fields[i].Control = key
				}
			}
		}
		result = append(result, b)
	}
	if data {
		ast.Inspect(t.file, func(n ast.Node) bool {
			lit, ok := n.(*ast.CompositeLit)
			if !ok {
				return true
			}
			typ := expressionType(lit.Type)
			if typ == nil || typ.Kind() != reflect.Slice {
				return true
			}
			name := strings.TrimPrefix(goType(typ.Elem()), "nui.")
			name, _, _ = strings.Cut(name, "[")
			add(lit, typ, name+"Items", "", nil)
			return false
		})
		return result
	}
	// An Options value can be shared through a local variable. Resolve only
	// names with one definition in the example, so a shadowed or reassigned
	// name cannot bind an unrelated literal.
	assignments := map[string]int{}
	declarations := map[string]int{}
	literals := map[string]*ast.CompositeLit{}
	getters := map[string]*ast.FuncLit{}
	memos := map[string]*ast.FuncLit{}
	initialLiterals := map[string][]*ast.CompositeLit{}
	remember := func(name string, expr ast.Expr) {
		assignments[name]++
		literal, _ := expr.(*ast.CompositeLit)
		literals[name] = literal
		if literal != nil {
			initialLiterals[name] = append(initialLiterals[name], literal)
		}
		getter, _ := expr.(*ast.FuncLit)
		getters[name] = getter
		if call, ok := expr.(*ast.CallExpr); ok && len(call.Args) > 0 {
			if fn, ok := call.Fun.(*ast.SelectorExpr); ok && nodeText(fn.X) == "ui" && (fn.Sel.Name == "NewMemo" || fn.Sel.Name == "NewMemoFunc") {
				memos[name], _ = call.Args[0].(*ast.FuncLit)
			}
		}
	}
	ast.Inspect(t.file, func(n ast.Node) bool {
		switch v := n.(type) {
		case *ast.AssignStmt:
			for i, left := range v.Lhs {
				if name, ok := left.(*ast.Ident); ok {
					if v.Tok == token.DEFINE {
						declarations[name.Name]++
					}
					var right ast.Expr
					if i < len(v.Rhs) {
						right = v.Rhs[i]
					}
					remember(name.Name, right)
				}
			}
		case *ast.ValueSpec:
			for i, name := range v.Names {
				declarations[name.Name]++
				var right ast.Expr
				if i < len(v.Values) {
					right = v.Values[i]
				}
				remember(name.Name, right)
			}
		case *ast.Field:
			for _, name := range v.Names {
				declarations[name.Name]++
				remember(name.Name, nil)
			}
		}
		return true
	})
	literalOf := func(expr ast.Expr) *ast.CompositeLit {
		if name, ok := expr.(*ast.Ident); ok && assignments[name.Name] == 1 {
			return literals[name.Name]
		}
		literal, _ := expr.(*ast.CompositeLit)
		return literal
	}
	ast.Inspect(t.file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		callee := call.Fun
		if generic, ok := callee.(*ast.IndexExpr); ok {
			callee = generic.X
		}
		if generic, ok := callee.(*ast.IndexListExpr); ok {
			callee = generic.X
		}
		fun, ok := callee.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if fun.Sel.Name == "WithComponent" && len(call.Args) == 2 {
			if lit := literalOf(call.Args[1]); lit != nil && nodeText(lit.Type) == "nui.ComponentTheme" {
				add(lit, expressionType(lit.Type), "ComponentTheme", strings.TrimPrefix(nodeText(call.Args[0]), "nui."), call)
			}
			return true
		}
		pkg, ok := fun.X.(*ast.Ident)
		if !ok || pkg.Name != "nui" || !slices.Contains(d.Symbols, fun.Sel.Name) {
			return true
		}
		for _, arg := range call.Args {
			// A memo of immutable descriptors can feed a collection directly.
			// Edit its returned source literal inside that memo, preserving its
			// filtering, reordering and application-owned callbacks.
			if name, ok := arg.(*ast.Ident); ok && assignments[name.Name] == 1 && memos[name.Name] != nil {
				fn := memos[name.Name]
				if results := fn.Type.Results; results != nil && len(results.List) == 1 {
					if want := expressionType(results.List[0].Type); want != nil && want.Kind() == reflect.Slice {
						ast.Inspect(fn.Body, func(n ast.Node) bool {
							if _, nested := n.(*ast.FuncLit); nested {
								return false
							}
							if ret, ok := n.(*ast.ReturnStmt); ok && len(ret.Results) == 1 {
								lit := literalOf(ret.Results[0])
								if key, ok := ret.Results[0].(*ast.Ident); ok && lit == nil && declarations[key.Name] == 1 && len(initialLiterals[key.Name]) == 1 {
									// Appending to or reordering a source does not make
									// its sole descriptor literal ambiguous.
									lit = initialLiterals[key.Name][0]
									if lit.Pos() <= fn.Body.Pos() || lit.End() >= fn.Body.End() {
										lit = nil
									}
								}
								if lit != nil && expressionType(lit.Type) == want {
									add(lit, want, fun.Sel.Name+"Items", fun.Sel.Name, nil)
								}
							}
							return true
						})
					}
				}
				continue
			}
			if name, ok := arg.(*ast.Ident); ok && assignments[name.Name] == 1 && getters[name.Name] != nil {
				arg = getters[name.Name]
			}
			if fn, ok := arg.(*ast.FuncLit); ok {
				// A function giving the component its list, which reads a
				// list literal held in a variable of the same type, binds
				// that literal: the preview reads it live where the
				// function does.
				results := fn.Type.Results
				if results == nil || len(results.List) != 1 {
					continue
				}
				want := expressionType(results.List[0].Type)
				// An Options getter can compute defaults before returning
				// its literal. Patch that result in the existing binding,
				// without wrapping or rebuilding the component.
				if want != nil && want.Kind() == reflect.Struct && strings.HasSuffix(want.Name(), "Options") {
					ast.Inspect(fn.Body, func(n ast.Node) bool {
						if _, nested := n.(*ast.FuncLit); nested {
							return false
						}
						if ret, ok := n.(*ast.ReturnStmt); ok && len(ret.Results) == 1 {
							if lit, ok := ret.Results[0].(*ast.CompositeLit); ok && expressionType(lit.Type) == want {
								add(lit, want, strings.TrimPrefix(goType(want), "nui."), fun.Sel.Name, nil)
							}
						}
						return true
					})
					continue
				}
				var read func(n ast.Node) bool
				read = func(n ast.Node) bool {
					if sel, ok := n.(*ast.SelectorExpr); ok {
						ast.Inspect(sel.X, read)
						return false
					}
					id, ok := n.(*ast.Ident)
					if !ok {
						return true
					}
					lit := literalOf(id)
					if lit == nil || want == nil || want.Kind() != reflect.Slice || expressionType(lit.Type) != want {
						return true
					}
					add(lit, want, fun.Sel.Name+"Items", fun.Sel.Name, nil)
					i := slices.IndexFunc(result, func(b Binding) bool { return b.literal == lit })
					result[i].reads = append(result[i].reads, id)
					return true
				}
				ast.Inspect(fn.Body, read)
				continue
			}
			if lit := literalOf(arg); lit != nil {
				if typ := expressionType(lit.Type); typ != nil {
					name := ""
					if typ.Name() != "" {
						name = strings.TrimPrefix(goType(typ), "nui.")
					}
					if name == "" {
						name = fun.Sel.Name + "Items"
					}
					add(lit, typ, name, fun.Sel.Name, nil)
				}
			}
		}
		return true
	})
	switch d.ID {
	case "theme":
		result = append(result, Binding{ID: "Tokens", Name: "Tokens", Type: "nui.Tokens", Fields: fieldSchemas(reflect.TypeFor[nui.Tokens]()), Defaults: map[string]any{}, typ: reflect.TypeFor[nui.Tokens]()})
	case "app":
		result = append(result, Binding{ID: "AppConfig", Name: "AppConfig", Type: "nui.AppConfig", Fields: fieldSchemas(reflect.TypeFor[nui.AppConfig]()), Defaults: map[string]any{}, typ: reflect.TypeFor[nui.AppConfig]()})
	}
	return result
}

// Bindings are the values All fields edits for the example.
func (d Demo) Bindings() []Binding {
	t, err := parseTemplate(d.Body)
	if err != nil {
		panic(fmt.Sprintf("%s: %v", d.ID, err))
	}
	result := d.bindingsOf(t, false)
	if d.Data != "" {
		dt, err := parseTemplate(d.Data)
		if err != nil {
			panic(fmt.Sprintf("%s data: %v", d.ID, err))
		}
		result = append(result, d.bindingsOf(dt, true)...)
	}
	return result
}

// previewView is the example's view in the generated preview. Each bound
// literal becomes a function the component follows, reading its All fields
// value, and each placeholder a read of cfg where MyGo follows it.
func (d Demo) previewView() (string, error) {
	t, err := parseTemplate(d.Body)
	if err != nil {
		return "", err
	}
	bindings := d.bindingsOf(t, false)
	inBinding := func(id *ast.Ident) bool {
		return slices.ContainsFunc(bindings, func(b Binding) bool {
			return b.literal != nil && t.start(b.literal) <= t.start(id) && t.end(id) <= t.end(b.literal)
		})
	}
	// Options literals that read a placeholder outside any binding become
	// functions too, so that the component follows them.
	var unbound []*ast.CompositeLit
	reads, err := d.placeholders(t, func(c Control, id *ast.Ident, parents []ast.Node) (string, error) {
		expr := c.expression(nil, true)
		if inBinding(id) || followed(parents) {
			return expr, nil
		}
		if lit, _ := argumentLiteral(parents); lit != nil && expressionType(lit.Type) != nil {
			if !slices.Contains(unbound, lit) {
				unbound = append(unbound, lit)
			}
			return expr, nil
		}
		if call, ok := parents[len(parents)-1].(*ast.CallExpr); ok && slices.Contains(call.Args, ast.Expr(id)) {
			return "func() " + c.goType() + " { return " + expr + " }", nil
		}
		return "", fmt.Errorf("%s: {{%s}} would be read once, as the view is made: use it in an Options literal, as a whole argument, or in a function returning a value", d.ID, c.Key)
	})
	if err != nil {
		return "", err
	}
	edits := reads
	for _, lit := range unbound {
		edits = append(edits, edit{t.start(lit), t.end(lit), "func() " + goType(expressionType(lit.Type)) + " { return " + t.text(lit, reads) + " }"})
	}
	parentsOf := func(target ast.Node) []ast.Node {
		var stack, found []ast.Node
		ast.Inspect(t.file, func(n ast.Node) bool {
			if n == nil {
				stack = stack[:len(stack)-1]
				return false
			}
			if n == target {
				found = slices.Clone(stack)
			}
			stack = append(stack, n)
			return true
		})
		return found
	}
	for _, b := range bindings {
		if b.literal == nil {
			continue
		}
		options := "showcase.Options(cfg, " + strconv.Quote(b.ID) + ", " + t.text(b.literal, reads) + ", &app.Live)"
		switch {
		case b.component == "Toast" && b.typ == reflect.TypeFor[nui.ToastOptions]():
			// Toast publishes a snapshot from a handler; unlike a component,
			// this action service takes a value, not a live options getter.
			edits = append(edits, edit{t.start(b.literal), t.end(b.literal), options})
		case followed(parentsOf(b.literal)):
			edits = append(edits, edit{t.start(b.literal), t.end(b.literal), options})
		case b.within != nil:
			// WithComponent takes a value: follow it through the theme.
			sel := b.within.Fun.(*ast.SelectorExpr)
			edits = append(edits, edit{t.start(b.within), t.end(b.within), "showcase.WithComponent(" + t.text(sel.X, reads) + ", " + t.text(b.within.Args[0], reads) + ", func() nui.ComponentTheme { return " + options + " })"})
		default:
			edits = append(edits, edit{t.start(b.literal), t.end(b.literal), "func() " + b.Type + " { return " + options + " }"})
		}
		for _, id := range b.reads {
			edits = append(edits, edit{t.start(id), t.end(id), id.Name + "()"})
		}
	}
	// Cached pages leave the toast layer to their persistent window host.
	ast.Inspect(t.file, func(n ast.Node) bool {
		stmt, ok := n.(*ast.ExprStmt)
		if !ok {
			return true
		}
		call, ok := stmt.X.(*ast.CallExpr)
		if !ok {
			return true
		}
		if nodeText(call.Fun) == "nui.ToastViewport" {
			edits = append(edits, edit{t.start(stmt), t.end(stmt), "if !app.Live.HostedToastViewport {\n" + t.text(stmt, edits) + "\n}"})
		}
		return true
	})
	body := t.apply(0, len(t.src), edits)
	if d.ID == "theme" {
		body = "theme = theme.Derive(func(t nui.Tokens) nui.Tokens { return showcase.Options(cfg, \"Tokens\", t, &app.Live) })\n" + body
	}
	if d.Data != "" {
		dt, err := parseTemplate(d.Data)
		if err != nil {
			return "", err
		}
		if _, err := d.placeholders(dt, func(c Control, _ *ast.Ident, _ []ast.Node) (string, error) {
			return "", fmt.Errorf("%s: Data runs once per collection change and cannot read {{%s}}", d.ID, c.Key)
		}); err != nil {
			return "", err
		}
		var dataEdits []edit
		var ids []string
		for _, b := range d.bindingsOf(dt, true) {
			ids = append(ids, strconv.Quote(b.ID))
			dataEdits = append(dataEdits, edit{dt.start(b.literal), dt.end(b.literal), "showcase.Collection(data, " + strconv.Quote(b.ID) + ", " + dt.text(b.literal, nil) + ", &app.Live)"})
		}
		body = "showcase.Data(cfg, []string{" + strings.Join(ids, ", ") + "}, func(data showcase.DataKey) {\n" + dt.apply(0, len(dt.src), dataEdits) + "\n" + body + "\n})"
	}
	return "app.Live.Begin(theme, app.Dispose)\n" + body, nil
}

// codeView is the example's view in copied code: placeholders hold their
// values, and All fields values are merged into the template's literals.
func (d Demo) codeView(cfg Settings, source *valueSource) (string, error) {
	render := func(src string, data bool) (string, error) {
		t, err := parseTemplate(src)
		if err != nil {
			return "", err
		}
		values, err := d.placeholders(t, func(c Control, _ *ast.Ident, _ []ast.Node) (string, error) {
			return c.expression(cfg.Values, false), nil
		})
		if err != nil {
			return "", err
		}
		edits := values
		for _, b := range d.bindingsOf(t, data) {
			patch, ok := cfg.Options[b.ID]
			if !ok || b.literal == nil {
				continue
			}
			merged, err := t.merge(b.literal, b.typ, patch, b.ID, source, values)
			if err != nil {
				return "", err
			}
			edits = append(edits, edit{t.start(b.literal), t.end(b.literal), merged})
		}
		return t.apply(0, len(t.src), edits), nil
	}
	body, err := render(d.Body, false)
	if err != nil {
		return "", err
	}
	if patch, ok := cfg.Options["Tokens"]; ok && d.ID == "theme" {
		lines, err := assignments(reflect.TypeFor[nui.Tokens](), patch, "t", "Tokens", source)
		if err != nil {
			return "", err
		}
		if len(lines) > 0 {
			body = "theme = theme.Derive(func(t nui.Tokens) nui.Tokens {\n" + strings.Join(lines, "\n") + "\nreturn t\n})\n" + body
		}
	}
	if d.Data != "" {
		data, err := render(d.Data, true)
		if err != nil {
			return "", err
		}
		body = data + "\n" + body
	}
	return body, nil
}

// assignments sets the fields patch gives on expr, a value of typ.
func assignments(typ reflect.Type, patch any, expr, path string, source *valueSource) ([]string, error) {
	if m, ok := patch.(map[string]any); ok && typ.Kind() == reflect.Struct && !optional(typ) && typ != colorType {
		var lines []string
		for _, key := range sortedKeys(m) {
			f, ok := typ.FieldByName(key)
			if !ok || !f.IsExported() || f.Anonymous {
				return nil, fmt.Errorf("%s.%s: unknown field", path, key)
			}
			more, err := assignments(f.Type, m[key], expr+"."+key, path+"."+key, source)
			if err != nil {
				return nil, err
			}
			lines = append(lines, more...)
		}
		return lines, nil
	}
	_, code, err := value(typ, patch, path, nil, source)
	if err != nil {
		return nil, err
	}
	return []string{expr + " = " + code}, nil
}

// merge writes lit, a literal of typ in t, with patch over it: the fields
// patch sets replace or join the literal's, a field it clears goes, and the
// literal's other fields stay as the template wrote them.
func (t *tmpl) merge(lit *ast.CompositeLit, typ reflect.Type, patch any, path string, source *valueSource, edits []edit) (string, error) {
	m, ok := patch.(map[string]any)
	if !ok || typ.Kind() != reflect.Struct || optional(typ) || typ == colorType {
		if items, ok := patch.([]any); ok && typ.Kind() == reflect.Slice && typ.Elem().Kind() == reflect.Struct {
			return t.mergeItems(lit, typ, items, path, source, edits)
		}
		_, code, err := value(typ, patch, path, nil, source)
		return code, err
	}
	typeText := goType(typ)
	if lit != nil {
		typeText = ""
		if lit.Type != nil {
			typeText = t.text(lit.Type, edits)
		}
	}
	type element struct{ key, text string }
	var elements []element
	original := map[string]ast.Expr{}
	if lit != nil {
		for _, e := range lit.Elts {
			kv, ok := e.(*ast.KeyValueExpr)
			if !ok {
				return "", fmt.Errorf("%s: an edited literal must name its fields", path)
			}
			key, ok := kv.Key.(*ast.Ident)
			if !ok {
				return "", fmt.Errorf("%s: an edited literal must name its fields", path)
			}
			elements = append(elements, element{key.Name, t.text(kv.Value, edits)})
			original[key.Name] = kv.Value
		}
	}
	// A promoted field is written in its embedded struct's literal.
	top := map[string]any{}
	for key, v := range m {
		f, ok := typ.FieldByName(key)
		if !ok || !f.IsExported() || f.Anonymous {
			return "", fmt.Errorf("%s.%s: unknown field", path, key)
		}
		if len(f.Index) > 1 {
			outer := typ.Field(f.Index[0]).Name
			nested, _ := top[outer].(map[string]any)
			if nested == nil {
				nested = map[string]any{}
			}
			nested[key] = v
			top[outer] = nested
			continue
		}
		top[key] = v
	}
	set := func(key, text string) {
		for i := range elements {
			if elements[i].key == key {
				elements[i].text = text
				return
			}
		}
		elements = append(elements, element{key, text})
	}
	remove := func(key string) {
		elements = slices.DeleteFunc(elements, func(e element) bool { return e.key == key })
	}
	for f := range typ.Fields() {
		v, ok := top[f.Name]
		if !ok {
			continue
		}
		at := path + "." + f.Name
		orig := original[f.Name]
		callback, _ := v.(map[string]any)
		switch {
		case v == nil:
			remove(f.Name)
		case f.Type.Kind() == reflect.Func && callback["mode"] == "example":
		case f.Type.Kind() == reflect.Func && callback["mode"] == "record" && orig != nil:
			// Preserve any function expression, including a named handler or a
			// signal setter. Capture it once, just like the preview's wrapper.
			text := t.text(orig, edits)
			if text == "nil" {
				_, code, err := value(f.Type, v, at, nil, source)
				if err != nil {
					return "", err
				}
				set(f.Name, code)
				break
			}
			set(f.Name, recordedCall(text, f.Type, at))
		case f.Type.Kind() == reflect.Struct && !optional(f.Type) && f.Type != colorType && callback != nil:
			origLit, _ := orig.(*ast.CompositeLit)
			text, err := t.merge(origLit, f.Type, v, at, source, edits)
			if err != nil {
				return "", err
			}
			if strings.HasSuffix(text, "{}") {
				remove(f.Name)
			} else {
				set(f.Name, text)
			}
		case f.Type.Kind() == reflect.Pointer && f.Type.Elem().Kind() == reflect.Struct && callback != nil && isAddressOfLiteral(orig):
			text, err := t.merge(orig.(*ast.UnaryExpr).X.(*ast.CompositeLit), f.Type.Elem(), v, at, source, edits)
			if err != nil {
				return "", err
			}
			set(f.Name, "&"+text)
		default:
			origLit, _ := orig.(*ast.CompositeLit)
			if items, ok := v.([]any); ok && f.Type.Kind() == reflect.Slice && f.Type.Elem().Kind() == reflect.Struct {
				text, err := t.mergeItems(origLit, f.Type, items, at, source, edits)
				if err != nil {
					return "", err
				}
				set(f.Name, text)
				continue
			}
			val, code, err := value(f.Type, v, at, nil, source)
			if err != nil {
				return "", err
			}
			if val.IsZero() {
				remove(f.Name)
			} else {
				set(f.Name, code)
			}
		}
	}
	parts := make([]string, len(elements))
	for i, e := range elements {
		parts[i] = e.key + ": " + e.text
	}
	return typeText + "{" + strings.Join(parts, ", ") + "}", nil
}

func isAddressOfLiteral(e ast.Expr) bool {
	u, ok := e.(*ast.UnaryExpr)
	if !ok || u.Op != token.AND {
		return false
	}
	_, ok = u.X.(*ast.CompositeLit)
	return ok
}

// mergeItems writes a slice of structs from the patch's items. An item keeps
// the template's item of the same ID (or, without IDs, the same position),
// with its callbacks, under the item's edits.
func (t *tmpl) mergeItems(lit *ast.CompositeLit, typ reflect.Type, items []any, path string, source *valueSource, edits []edit) (string, error) {
	if len(items) > 100 {
		return "", fmt.Errorf("%s: at most 100 items", path)
	}
	elem := typ.Elem()
	_, hasID := elem.FieldByName("ID")
	var originals []*ast.CompositeLit
	if lit != nil {
		for _, e := range lit.Elts {
			item, _ := e.(*ast.CompositeLit)
			originals = append(originals, item)
		}
	}
	codes := make([]string, len(items))
	for i, item := range items {
		at := fmt.Sprintf("%s[%d]", path, i)
		var orig *ast.CompositeLit
		m, isMap := item.(map[string]any)
		if id, _ := m["ID"].(string); hasID && isMap && id != "" {
			for _, o := range originals {
				if e, ok := literalField(o, elem, "ID").(*ast.BasicLit); ok && e.Value == strconv.Quote(id) {
					orig = o
				}
			}
		} else if !hasID && i < len(originals) {
			orig = originals[i]
		}
		code, err := t.merge(orig, elem, item, at, source, edits)
		if err != nil {
			return "", err
		}
		if orig == nil && isMap && !strings.HasPrefix(code, goType(elem)) {
			// A new item is written with its type, as value does.
			code = goType(elem) + code
		}
		codes[i] = code
	}
	typeText := goType(typ)
	if lit != nil && lit.Type != nil {
		typeText = t.text(lit.Type, edits)
	}
	return typeText + "{" + strings.Join(codes, ", ") + "}", nil
}

// recordedCall is a function of type typ that calls fn, the text of a
// function, and prints path and its arguments.
func recordedCall(fn string, typ reflect.Type, path string) string {
	printed := strconv.Quote(path)
	signature, args := functionSignature(typ)
	if len(args) > 0 {
		printed += ", " + strings.Join(args, ", ")
	}
	return "func(previous " + goType(typ) + ") " + goType(typ) + " { return " + signature + " { if previous != nil { previous(" + strings.Join(args, ", ") + ") }; fmt.Println(" + printed + ") } }(" + fn + ")"
}

func nodeText(n ast.Node) string {
	var b bytes.Buffer
	_ = format.Node(&b, token.NewFileSet(), n)
	return b.String()
}
