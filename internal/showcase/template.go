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
	for i := len(parents) - 1; i >= 0; i-- {
		if fn, ok := parents[i].(*ast.FuncLit); ok {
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
	literals := map[string]*ast.CompositeLit{}
	remember := func(name string, expr ast.Expr) {
		assignments[name]++
		literal, _ := expr.(*ast.CompositeLit)
		literals[name] = literal
	}
	ast.Inspect(t.file, func(n ast.Node) bool {
		switch v := n.(type) {
		case *ast.AssignStmt:
			for i, left := range v.Lhs {
				if name, ok := left.(*ast.Ident); ok {
					var right ast.Expr
					if i < len(v.Rhs) {
						right = v.Rhs[i]
					}
					remember(name.Name, right)
				}
			}
		case *ast.ValueSpec:
			for i, name := range v.Names {
				var right ast.Expr
				if i < len(v.Values) {
					right = v.Values[i]
				}
				remember(name.Name, right)
			}
		case *ast.Field:
			for _, name := range v.Names {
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
	// A component reads the signals and sets an Options value lends as it
	// is made: the preview makes it anew as All fields changes them.
	var lent []edit
	for _, b := range bindings {
		fields := lentFields(b.typ)
		if b.literal == nil || len(fields) == 0 {
			continue
		}
		var stmt *ast.ExprStmt
		for _, n := range parentsOf(b.literal) {
			if s, ok := n.(*ast.ExprStmt); ok {
				stmt = s
			}
		}
		if stmt == nil {
			return "", fmt.Errorf("%s: write the %s value lending signals in its component's call", d.ID, b.Type)
		}
		quoted := make([]string, len(fields))
		for i, f := range fields {
			quoted[i] = strconv.Quote(f)
		}
		lent = append(lent, edit{t.start(stmt), t.end(stmt), "showcase.Lent(cfg, " + strconv.Quote(b.ID) + ", []string{" + strings.Join(quoted, ", ") + "}, func() {\n" + t.text(stmt, edits) + "\n})"})
	}
	edits = append(edits, lent...)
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

// lentFields are the fields of an Options type lending the app's signals
// or sets that no editor writes, and its lent string signals beside them:
// none when it has no such binding.
func lentFields(typ reflect.Type) []string {
	if typ == nil || typ.Kind() != reflect.Struct {
		return nil
	}
	var fields []string
	bound := false
	for _, f := range publicFields(typ) {
		if bindings[f.Type].code != "" {
			bound = true
			fields = append(fields, f.Name)
		} else if f.Type == stringSignalType {
			fields = append(fields, f.Name)
		}
	}
	if !bound {
		return nil
	}
	return fields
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
	for i := range typ.NumField() {
		f := typ.Field(i)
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
			if fn, ok := orig.(*ast.FuncLit); ok {
				set(f.Name, t.recorded(fn, f.Type, at, edits))
				break
			}
			id, ok := orig.(*ast.Ident)
			if !ok || !strings.HasPrefix(id.Name, placeholderPrefix) {
				return "", fmt.Errorf("%s: only a function literal or a control can also record its calls", at)
			}
			// A control's choice: call the function it gives, as the
			// preview does, or only record when it gives none.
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

// recorded writes fn, which the template gives a field, so that it also
// prints its calls.
func (t *tmpl) recorded(fn *ast.FuncLit, typ reflect.Type, path string, edits []edit) string {
	var names []string
	named := true
	for _, field := range fn.Type.Params.List {
		if len(field.Names) == 0 {
			named = false
		}
		for _, n := range field.Names {
			if n.Name == "_" {
				named = false
			}
			names = append(names, n.Name)
		}
	}
	printed := strconv.Quote(path)
	if !named {
		return recordedCall(t.text(fn, edits), typ, path)
	}
	if len(names) > 0 {
		printed += ", " + strings.Join(names, ", ")
	}
	body := t.apply(t.start(fn.Body)+1, t.end(fn.Body)-1, edits)
	return t.text(fn.Type, edits) + " {" + body + "\nfmt.Println(" + printed + ")\n}"
}

// recordedCall is a function of type typ that calls fn, the text of a
// function, and prints path and its arguments.
func recordedCall(fn string, typ reflect.Type, path string) string {
	printed := strconv.Quote(path)
	signature, args := functionSignature(typ)
	if len(args) > 0 {
		printed += ", " + strings.Join(args, ", ")
	}
	return signature + " { (" + fn + ")(" + strings.Join(args, ", ") + "); fmt.Println(" + printed + ") }"
}

func nodeText(n ast.Node) string {
	var b bytes.Buffer
	_ = format.Node(&b, token.NewFileSet(), n)
	return b.String()
}
