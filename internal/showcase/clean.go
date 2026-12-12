package showcase

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"go/types"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var (
	blankBeforeClose = regexp.MustCompile(`\n[ \t]*\n([ \t]*[})])`)
	blankAfterOpen   = regexp.MustCompile(`([{(]\n)[ \t]*\n`)
	blankRuns        = regexp.MustCompile(`\n[ \t]*\n([ \t]*\n)+`)
	blankLine        = regexp.MustCompile(`\n[ \t]*\n`)
)

// clean removes what a template's quick parameters leave in a program at
// their values: constant if-branches, cmp.Or with a literal first argument,
// struct fields set to their zero value (a struct of zero fields included), a Derive returning its tokens
// unchanged, and variables and model fields nothing reads any more.
func clean(src string) (string, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "example.go", src, 0)
	if err != nil {
		return "", err
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.BlockStmt:
			n.List = cleanStmts(n.List)
		case *ast.CaseClause:
			n.Body = cleanStmts(n.Body)
		case *ast.CommClause:
			n.Body = cleanStmts(n.Body)
		case *ast.CompositeLit:
			elts := n.Elts[:0]
			for _, e := range n.Elts {
				if kv, ok := e.(*ast.KeyValueExpr); ok {
					kv.Value = simplifyExpr(simplifyBool(kv.Value))
					if _, field := kv.Key.(*ast.Ident); field && isZeroLiteral(kv.Value) {
						continue
					}
				}
				elts = append(elts, e)
			}
			n.Elts = elts
		case *ast.CallExpr:
			for i, a := range n.Args {
				n.Args[i] = simplifyExpr(simplifyBool(a))
			}
		case *ast.AssignStmt:
			for i, e := range n.Rhs {
				n.Rhs[i] = simplifyExpr(simplifyBool(e))
			}
		case *ast.ReturnStmt:
			for i, e := range n.Results {
				n.Results[i] = simplifyBool(e)
			}
		}
		return true
	})
	dropIdentityDerives(f)
	for _, decl := range f.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Body != nil {
			dropAliases(fn.Body)
		}
	}
	dropSyncBlocks(f)
	for _, decl := range f.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Body != nil {
			dropZeroVars(fn.Body)
		}
	}
	// Imports are intentionally opaque: the browser has no Go export-data
	// filesystem. The checker still resolves local declarations and lexical
	// uses, including shadowed callback parameters. Full standalone programs
	// are separately type-checked by the website verification command.
	locals := &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}}
	checker := types.Config{Importer: sourceImports{}, Error: func(error) {}}
	_, _ = checker.Check("example", fset, []*ast.File{f}, locals)
	for _, decl := range f.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Body != nil {
			dropUnreadVars(fn.Body, locals)
		}
	}
	dropUnusedFields(f)
	closeGaps(fset.File(f.Pos()), f, src)
	var body bytes.Buffer
	for _, decl := range f.Decls {
		if gd, ok := decl.(*ast.GenDecl); ok && gd.Tok == token.IMPORT {
			continue
		}
		if err := format.Node(&body, fset, decl); err != nil {
			return "", err
		}
		body.WriteString("\n\n")
	}
	text := blankBeforeClose.ReplaceAllString(body.String(), "\n$1")
	text = blankAfterOpen.ReplaceAllString(text, "$1")
	text = blankRuns.ReplaceAllString(text, "\n\n")
	return FormatSource("main", text)
}

type sourceImports struct{}

func (sourceImports) Import(importPath string) (*types.Package, error) {
	name := importPath
	if i := strings.LastIndexByte(name, '/'); i >= 0 {
		name = name[i+1:]
	}
	pkg := types.NewPackage(importPath, name)
	pkg.MarkComplete()
	return pkg, nil
}

// dropSyncBlocks removes `if s.X != zero { s.X = zero; ... }` blocks that
// re-apply a preview control. With the default value and no other writes to
// s.X, they never run.
func dropSyncBlocks(f *ast.File) {
	writes := map[string]int{}
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for _, e := range n.Lhs {
				writes[types.ExprString(e)]++
			}
		case *ast.IncDecStmt:
			writes[types.ExprString(n.X)]++
		case *ast.UnaryExpr:
			if n.Op == token.AND {
				writes[types.ExprString(n.X)]++
			}
		}
		return true
	})
	isSync := func(s ast.Stmt) bool {
		ifs, ok := s.(*ast.IfStmt)
		if !ok || ifs.Init != nil || ifs.Else != nil || len(ifs.Body.List) == 0 {
			return false
		}
		cond, ok := ifs.Cond.(*ast.BinaryExpr)
		if !ok || cond.Op != token.NEQ || !isZeroLiteral(cond.Y) {
			return false
		}
		if _, ok := cond.X.(*ast.SelectorExpr); !ok {
			return false
		}
		first, ok := ifs.Body.List[0].(*ast.AssignStmt)
		target := types.ExprString(cond.X)
		return ok && first.Tok == token.ASSIGN && len(first.Lhs) == 1 && len(first.Rhs) == 1 &&
			types.ExprString(first.Lhs[0]) == target && types.ExprString(first.Rhs[0]) == types.ExprString(cond.Y) &&
			writes[target] == 1
	}
	ast.Inspect(f, func(n ast.Node) bool {
		if block, ok := n.(*ast.BlockStmt); ok {
			block.List = slices.DeleteFunc(block.List, isSync)
		}
		return true
	})
}

// dropUnusedFields removes fields of the example's model that no
// remaining code reads or writes.
func dropUnusedFields(f *ast.File) {
	used := map[string]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			used[sel.Sel.Name] = true
		}
		return true
	})
	for _, decl := range f.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}
		for _, spec := range gd.Specs {
			ts := spec.(*ast.TypeSpec)
			st, ok := ts.Type.(*ast.StructType)
			if !ok || ts.Name.Name != "model" {
				continue
			}
			st.Fields.List = slices.DeleteFunc(st.Fields.List, func(field *ast.Field) bool {
				if len(field.Names) == 0 {
					return false // embedded field
				}
				field.Names = slices.DeleteFunc(field.Names, func(id *ast.Ident) bool { return !used[id.Name] })
				return len(field.Names) == 0
			})
		}
	}
}

// dropZeroVars removes local variables that keep their zero value and are
// only passed as struct fields, together with those fields.
func dropZeroVars(body *ast.BlockStmt) {
	for changed := true; changed; {
		changed = false
		ast.Inspect(body, func(n ast.Node) bool {
			block, ok := n.(*ast.BlockStmt)
			if !ok || changed {
				return !changed
			}
			for i, stmt := range block.List {
				for _, name := range zeroVars(stmt) {
					uses, fields := 0, 0
					ast.Inspect(body, func(n ast.Node) bool {
						switch n := n.(type) {
						case ast.Stmt:
							if n == stmt {
								return false
							}
						case *ast.KeyValueExpr:
							if id, ok := n.Value.(*ast.Ident); ok && id.Name == name {
								fields++
							}
						case *ast.Ident:
							if n.Name == name {
								uses++
							}
						}
						return true
					})
					if uses == 0 || uses != fields {
						continue
					}
					ast.Inspect(body, func(n ast.Node) bool {
						if lit, ok := n.(*ast.CompositeLit); ok {
							lit.Elts = slices.DeleteFunc(lit.Elts, func(e ast.Expr) bool {
								kv, ok := e.(*ast.KeyValueExpr)
								if !ok {
									return false
								}
								id, ok := kv.Value.(*ast.Ident)
								return ok && id.Name == name
							})
						}
						return true
					})
					if !removeDeclaredName(stmt, name) {
						block.List = slices.Delete(block.List, i, i+1)
					}
					changed = true
					return false
				}
			}
			return true
		})
	}
}

// removeDeclaredName drops name from a multi-name var declaration and
// reports whether the statement still declares other names.
func removeDeclaredName(stmt ast.Stmt, name string) bool {
	ds, ok := stmt.(*ast.DeclStmt)
	if !ok {
		return false
	}
	vs := ds.Decl.(*ast.GenDecl).Specs[0].(*ast.ValueSpec)
	vs.Names = slices.DeleteFunc(vs.Names, func(id *ast.Ident) bool { return id.Name == name })
	return len(vs.Names) > 0
}

// dropUnreadVars removes locals made unused by edited Options. Track lexical
// objects, not names: nested callbacks may use the same parameter names.
// Discarded calls retain their evaluation, including widget construction.
func dropUnreadVars(body *ast.BlockStmt, locals *types.Info) {
	for changed := true; changed; {
		changed = false
		declared := map[types.Object]bool{}
		writes := map[*ast.Ident]bool{}
		ast.Inspect(body, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.SelectorExpr:
				writes[n.Sel] = true
			case *ast.KeyValueExpr:
				if id, ok := n.Key.(*ast.Ident); ok {
					writes[id] = true
				}
			case *ast.Field:
				for _, id := range n.Names {
					writes[id] = true
				}
			case *ast.ValueSpec:
				for _, id := range n.Names {
					if id.Name != "_" && locals.ObjectOf(id) != nil {
						declared[locals.ObjectOf(id)] = true
					}
					writes[id] = true
				}
			case *ast.AssignStmt:
				for _, e := range n.Lhs {
					if id, ok := e.(*ast.Ident); ok {
						if n.Tok == token.DEFINE && id.Name != "_" && locals.Defs[id] != nil {
							declared[locals.ObjectOf(id)] = true
						}
						writes[id] = true
					}
				}
			}
			return true
		})
		reads := map[types.Object]int{}
		ast.Inspect(body, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && !writes[id] {
				reads[locals.ObjectOf(id)]++
			}
			return true
		})
		for object := range declared {
			if reads[object] == 0 {
				changed = removeVar(body, object, locals) || changed
			}
		}
	}
}

func removeVar(body *ast.BlockStmt, object types.Object, locals *types.Info) bool {
	removed := false
	rewrite := func(list []ast.Stmt) []ast.Stmt {
		out := []ast.Stmt{}
		for _, stmt := range list {
			switch s := stmt.(type) {
			case *ast.DeclStmt:
				if gd, ok := s.Decl.(*ast.GenDecl); ok && gd.Tok == token.VAR && len(gd.Specs) == 1 {
					vs := gd.Specs[0].(*ast.ValueSpec)
					for i := len(vs.Names) - 1; i >= 0; i-- {
						if locals.ObjectOf(vs.Names[i]) != object {
							continue
						}
						removed = true
						if len(vs.Values) == 0 {
							vs.Names = slices.Delete(vs.Names, i, i+1)
						} else {
							vs.Names[i] = &ast.Ident{NamePos: vs.Names[i].Pos(), Name: "_"}
						}
					}
					if len(vs.Names) == 0 {
						continue
					}
				}
			case *ast.AssignStmt:
				matched := false
				for i, e := range s.Lhs {
					if id, ok := e.(*ast.Ident); ok && locals.ObjectOf(id) == object {
						s.Lhs[i] = &ast.Ident{NamePos: id.Pos(), Name: "_"}
						matched = true
						removed = true
					}
				}
				if matched {
					if s.Tok == token.DEFINE {
						defines := false
						for _, e := range s.Lhs {
							if id, ok := e.(*ast.Ident); ok && id.Name != "_" && locals.Defs[id] != nil {
								defines = true
							}
						}
						if !defines {
							s.Tok = token.ASSIGN
						}
					}
					// Only literals are safe to discard. A composite or arithmetic
					// expression can contain calls, so retain its evaluation too.
					if len(s.Lhs) == 1 && len(s.Rhs) == 1 {
						_, literal := s.Rhs[0].(*ast.BasicLit)
						if literal || isZeroLiteral(s.Rhs[0]) {
							continue
						}
					}
				}
			}
			out = append(out, stmt)
		}
		return out
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.BlockStmt:
			n.List = rewrite(n.List)
		case *ast.CaseClause:
			n.Body = rewrite(n.Body)
		}
		return true
	})
	return removed
}

// zeroVars returns the names declared by `var x, y T` with a nilable T, or
// by `x := <zero literal>`.
func zeroVars(stmt ast.Stmt) []string {
	switch s := stmt.(type) {
	case *ast.DeclStmt:
		gd, ok := s.Decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.VAR || len(gd.Specs) != 1 {
			return nil
		}
		vs := gd.Specs[0].(*ast.ValueSpec)
		if len(vs.Values) != 0 {
			return nil
		}
		nilable := false
		switch t := vs.Type.(type) {
		case *ast.StarExpr, *ast.FuncType, *ast.MapType, *ast.InterfaceType:
			nilable = true
		case *ast.ArrayType:
			nilable = t.Len == nil
		}
		if !nilable {
			return nil
		}
		var names []string
		for _, id := range vs.Names {
			names = append(names, id.Name)
		}
		return names
	case *ast.AssignStmt:
		if s.Tok == token.DEFINE && len(s.Lhs) == 1 && len(s.Rhs) == 1 && isZeroLiteral(s.Rhs[0]) {
			if id, ok := s.Lhs[0].(*ast.Ident); ok {
				return []string{id.Name}
			}
		}
	}
	return nil
}

func cleanStmts(list []ast.Stmt) []ast.Stmt {
	var out []ast.Stmt
	for _, s := range list {
		if ifs, ok := s.(*ast.IfStmt); ok && ifs.Init == nil {
			ifs.Cond = simplifyBool(ifs.Cond)
			if cond, ok := ifs.Cond.(*ast.Ident); ok && (cond.Name == "false" || cond.Name == "true") {
				if cond.Name == "true" {
					out = append(out, cleanStmts(ifs.Body.List)...)
					continue
				}
				switch e := ifs.Else.(type) {
				case *ast.BlockStmt:
					out = append(out, cleanStmts(e.List)...)
				case *ast.IfStmt:
					out = append(out, cleanStmts([]ast.Stmt{e})...)
				}
				continue
			}
		}
		out = append(out, s)
	}
	// Folding a literal branch can make its return unconditional. Do not leave
	// the old fallback (or its side effects/imports) in a copied program. Labels
	// may still be reached by a goto, so keep them and what follows them.
	live := out[:0]
	returned := false
	for _, stmt := range out {
		if _, label := stmt.(*ast.LabeledStmt); label {
			returned = false
		}
		if returned {
			continue
		}
		live = append(live, stmt)
		_, returned = stmt.(*ast.ReturnStmt)
	}
	return live
}

// simplifyBool folds the literal true/false operands that preview toggles
// leave in conditions, such as `false && x` or `false || x`.
func simplifyBool(e ast.Expr) ast.Expr {
	lit := func(e ast.Expr) string {
		if id, ok := e.(*ast.Ident); ok && (id.Name == "true" || id.Name == "false") {
			return id.Name
		}
		return ""
	}
	switch b := e.(type) {
	case *ast.UnaryExpr:
		if b.Op == token.NOT {
			switch lit(simplifyBool(b.X)) {
			case "true":
				return ast.NewIdent("false")
			case "false":
				return ast.NewIdent("true")
			}
		}
	case *ast.ParenExpr:
		inner := simplifyBool(b.X)
		if lit(inner) != "" {
			return inner
		}
		b.X = inner
	case *ast.BinaryExpr:
		if b.Op != token.LAND && b.Op != token.LOR {
			return e
		}
		b.X, b.Y = simplifyBool(b.X), simplifyBool(b.Y)
		if left := lit(b.X); left != "" {
			if left == "false" && b.Op == token.LAND || left == "true" && b.Op == token.LOR {
				return b.X
			}
			return b.Y
		}
		// A decisive right operand must still evaluate the left expression.
		if right := lit(b.Y); right == "true" && b.Op == token.LAND || right == "false" && b.Op == token.LOR {
			return b.X
		}
	}
	return e
}

func simplifyExpr(e ast.Expr) ast.Expr {
	call, ok := e.(*ast.CallExpr)
	if !ok || len(call.Args) == 0 {
		return e
	}
	if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
		if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "cmp" && sel.Sel.Name == "Or" {
			if lit, ok := call.Args[0].(*ast.BasicLit); ok && lit.Kind == token.STRING && lit.Value != `""` && lit.Value != "``" {
				return lit
			}
		}
	}
	return e
}

func isZeroLiteral(e ast.Expr) bool {
	switch e := e.(type) {
	case *ast.Ident:
		return e.Name == "false" || e.Name == "nil"
	case *ast.BasicLit:
		switch e.Kind {
		case token.STRING:
			return e.Value == `""` || e.Value == "``"
		case token.INT, token.FLOAT:
			v, err := strconv.ParseFloat(e.Value, 64)
			return err == nil && v == 0
		}
	case *ast.SelectorExpr:
		if pkg, ok := e.X.(*ast.Ident); ok && pkg.Name == "nui" {
			switch e.Sel.Name {
			case "ColorDefault", "SizeDefault", "VariantDefault", "Horizontal":
				return true
			}
		}
	case *ast.CompositeLit:
		// nui.Optional[T]{} means "unset".
		if idx, ok := e.Type.(*ast.IndexExpr); ok && len(e.Elts) == 0 {
			if sel, ok := idx.X.(*ast.SelectorExpr); ok && sel.Sel.Name == "Optional" {
				return true
			}
		}
		// A value of a named type whose fields are all zero, as the
		// nui.Decoration{Slots: nil} a slot parameter leaves.
		switch e.Type.(type) {
		case *ast.Ident, *ast.SelectorExpr:
			for _, el := range e.Elts {
				kv, ok := el.(*ast.KeyValueExpr)
				if !ok {
					return false
				}
				if _, field := kv.Key.(*ast.Ident); !field || !isZeroLiteral(simplifyExpr(kv.Value)) {
					return false
				}
			}
			return true
		}
	}
	return false
}

// dropIdentityDerives replaces x.Derive(func(t T) T { return t }), which a
// template's token toggles leave once their branches are gone, with x, and
// drops the assignment x = x that may leave.
func dropIdentityDerives(f *ast.File) {
	identity := func(e ast.Expr) ast.Expr {
		call, ok := e.(*ast.CallExpr)
		if !ok || len(call.Args) != 1 {
			return e
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		fn, isFunc := call.Args[0].(*ast.FuncLit)
		if !ok || !isFunc || sel.Sel.Name != "Derive" || len(fn.Type.Params.List) != 1 || len(fn.Type.Params.List[0].Names) != 1 || len(fn.Body.List) != 1 {
			return e
		}
		ret, ok := fn.Body.List[0].(*ast.ReturnStmt)
		if !ok || len(ret.Results) != 1 {
			return e
		}
		if id, ok := ret.Results[0].(*ast.Ident); ok && id.Name == fn.Type.Params.List[0].Names[0].Name {
			return sel.X
		}
		return e
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			for i, a := range n.Args {
				n.Args[i] = identity(a)
			}
		case *ast.AssignStmt:
			for i, e := range n.Rhs {
				n.Rhs[i] = identity(e)
			}
		case *ast.BlockStmt:
			n.List = slices.DeleteFunc(n.List, func(s ast.Stmt) bool {
				a, ok := s.(*ast.AssignStmt)
				return ok && a.Tok == token.ASSIGN && len(a.Lhs) == 1 && len(a.Rhs) == 1 && types.ExprString(a.Lhs[0]) == types.ExprString(a.Rhs[0])
			})
		}
		return true
	})
}

// dropAliases replaces x, declared by x := y with y a variable, by y in the
// statements after it, and drops the declaration, unless x is assigned again:
// what a dropped Derive leaves.
func dropAliases(body *ast.BlockStmt) {
	for i := 0; i < len(body.List); i++ {
		a, ok := body.List[i].(*ast.AssignStmt)
		if !ok || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			continue
		}
		x, okX := a.Lhs[0].(*ast.Ident)
		y, okY := a.Rhs[0].(*ast.Ident)
		if !okX || !okY || x.Name == "_" {
			continue
		}
		rest := &ast.BlockStmt{List: body.List[i+1:]}
		reassigned := false
		ast.Inspect(rest, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.AssignStmt:
				for _, l := range n.Lhs {
					if id, ok := l.(*ast.Ident); ok && (id.Name == x.Name || id.Name == y.Name) {
						reassigned = true
					}
				}
			case *ast.UnaryExpr:
				if id, ok := n.X.(*ast.Ident); ok && n.Op == token.AND && id.Name == x.Name {
					reassigned = true
				}
			}
			return true
		})
		if reassigned {
			continue
		}
		var rename func(n ast.Node)
		rename = func(n ast.Node) {
			ast.Inspect(n, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.SelectorExpr:
					rename(n.X)
					return false
				case *ast.KeyValueExpr:
					if _, ok := n.Key.(*ast.Ident); !ok {
						rename(n.Key)
					}
					rename(n.Value)
					return false
				case *ast.Ident:
					if n.Name == x.Name {
						n.Name = y.Name
					}
				}
				return true
			})
		}
		rename(rest)
		body.List = append(body.List[:i], body.List[i+1:]...)
		i--
	}
}

// closeGaps puts statements that a dropped one separated on consecutive
// lines, where src had no blank line between them: the printer would show
// the dropped statement's lines as one. A blank line src had stays.
func closeGaps(tf *token.File, f *ast.File, src string) {
	ast.Inspect(f, func(n ast.Node) bool {
		var list []ast.Stmt
		switch n := n.(type) {
		case *ast.BlockStmt:
			list = n.List
		case *ast.CaseClause:
			list = n.Body
		case *ast.CommClause:
			list = n.Body
		}
		for i := 1; i < len(list); i++ {
			end, next := list[i-1].End(), list[i].Pos()
			if blankLine.MatchString(src[tf.Offset(end):tf.Offset(next)]) {
				continue
			}
			for tf.Line(next) > tf.Line(end)+1 {
				tf.MergeLine(tf.Line(end) + 1)
			}
		}
		return true
	})
}
