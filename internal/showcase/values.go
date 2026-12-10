package showcase

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

var icons = map[string]func() *ui.SVG{
	"check": lucide.Check, "plus": lucide.Plus, "search": lucide.Search, "settings": lucide.Settings,
	"x": lucide.X, "loader-circle": lucide.LoaderCircle, "chevron-down": lucide.ChevronDown, "chevron-up": lucide.ChevronUp,
	"chevron-left": lucide.ChevronLeft, "chevron-right": lucide.ChevronRight, "arrow-left": lucide.ArrowLeft, "arrow-right": lucide.ArrowRight,
	"info": lucide.Info, "circle-alert": lucide.CircleAlert, "folder": lucide.Folder, "file": lucide.File, "house": lucide.House,
	"user": lucide.User, "star": lucide.Star, "heart": lucide.Heart, "mail": lucide.Mail, "calendar": lucide.Calendar, "clock": lucide.Clock,
	"upload": lucide.Upload, "download": lucide.Download, "trash": lucide.Trash, "pencil": lucide.Pencil, "copy": lucide.Copy,
}

func iconNames() []string {
	names := make([]string, 0, len(icons))
	for name := range icons {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

func iconFunction(name string) string {
	var parts []string
	for p := range strings.SplitSeq(name, "-") {
		parts = append(parts, strings.ToUpper(p[:1])+p[1:])
	}
	return "lucide." + strings.Join(parts, "") + "()"
}

type cachedValue struct {
	key   string
	value reflect.Value
}

// Runtime is an example's live state beside its model: values All fields
// made that must keep their identity while the example runs (parsed icons
// and decoded images), where events are reported, and the window. It keeps no
// element and no Context.
type Runtime struct {
	Window   *mygo.Window
	theme    nui.Theme
	values   map[string]cachedValue
	mu       sync.Mutex
	report   func(string, []string)
	disposed bool
}

// SetReport sets where the example's events go; the default prints them.
// Event functions may be called from worker goroutines.
func (r *Runtime) SetReport(fn func(string, []string)) { r.mu.Lock(); r.report = fn; r.mu.Unlock() }

func (r *Runtime) emit(name string, args []reflect.Value) {
	values := make([]string, 0, len(args))
	for _, arg := range args {
		if arg.CanInterface() {
			values = append(values, fmt.Sprint(arg.Interface()))
		}
	}
	r.mu.Lock()
	report := r.report
	r.mu.Unlock()
	if report != nil {
		report(name, values)
	} else {
		fmt.Println(name, strings.Join(values, ", "))
	}
}

// Begin starts the example's view, which runs once: theme styles the slots
// All fields sets from the tokens, and dispose stops the example's work when
// the view goes.
func (r *Runtime) Begin(theme nui.Theme, dispose func()) {
	r.theme = theme
	r.disposed = false
	ui.OnCleanup(dispose)
}

// Dispose runs fn the first time it is called after Begin: an example's
// Dispose may come from its host and from its view's cleanup.
func (r *Runtime) Dispose(fn func()) {
	if r.disposed {
		return
	}
	r.disposed = true
	if fn != nil {
		fn()
	}
}

func (r *Runtime) persistent(path string, spec any, create func() (reflect.Value, error)) (reflect.Value, error) {
	data, _ := json.Marshal(spec)
	key := string(data)
	if r.values == nil {
		r.values = map[string]cachedValue{}
	}
	if current, ok := r.values[path]; ok && current.key == key {
		return current.value, nil
	}
	value, err := create()
	if err == nil {
		r.values[path] = cachedValue{key, value}
	}
	return value, err
}

// sourcePointer is a value the copied program makes once, in its model.
type sourcePointer struct{ name, typ, init string }

// valueSource collects what copied code needs beside the view.
type valueSource struct {
	pointers map[string]sourcePointer
	window   bool
	theme    bool
}

func (v *valueSource) pointer(path, typ, init string) string {
	if v.pointers == nil {
		v.pointers = map[string]sourcePointer{}
	}
	if p, ok := v.pointers[path]; ok {
		return "app." + p.name
	}
	name := "Option" + strconv.Itoa(len(v.pointers)+1)
	v.pointers[path] = sourcePointer{name, typ, init}
	return "app." + name
}

func number(value any) (float64, bool) {
	n, ok := value.(float64)
	return n, ok && !math.IsNaN(n) && !math.IsInf(n, 0)
}

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}([0-9a-fA-F]{2})?$`)

var (
	colorType        = reflect.TypeFor[s.Color]()
	slotsType        = reflect.TypeFor[nui.Slots]()
	windowType       = reflect.TypeFor[*mygo.Window]()
	stringSignalType = reflect.TypeFor[*ui.Signal[string]]()
)

// binding is a signal or set an option lends that no editor writes, as
// Table's Selected and Sort: the app makes it, and the component reads and
// writes it. code makes one in copied code, and make in the preview.
type binding struct {
	code string
	make func() any
}

var bindings = map[reflect.Type]binding{
	reflect.TypeFor[*ui.Set[string]]():           {"ui.NewSet[string]()", func() any { return ui.NewSet[string]() }},
	reflect.TypeFor[*ui.Signal[ui.SortOrder]]():   {"ui.NewSignal(ui.SortOrder{})", func() any { return ui.NewSignal(ui.SortOrder{}) }},
	reflect.TypeFor[*ui.Signal[[]ui.SortOrder]](): {"ui.NewSignalFunc([]ui.SortOrder(nil), slices.Equal)", func() any { return ui.NewSignalFunc([]ui.SortOrder(nil), slices.Equal) }},
	reflect.TypeFor[*ui.Signal[ui.TableLayout]](): {"ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal)", func() any { return ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal) }},
	reflect.TypeFor[*ui.Signal[ui.ColumnRange]](): {"ui.NewSignal(ui.ColumnRange{})", func() any { return ui.NewSignal(ui.ColumnRange{}) }},
}

// value converts the JSON form of a value to a typed Go value and a Go
// expression. Keeping both together makes the preview and copied code agree.
// runtime is nil while validating, and source nil in the preview.
func value(typ reflect.Type, spec any, path string, runtime *Runtime, source *valueSource) (reflect.Value, string, error) {
	zero := reflect.Zero(typ)
	fail := func() (reflect.Value, string, error) {
		return zero, "", fmt.Errorf("%s: invalid %s", path, goType(typ))
	}
	if spec == nil {
		return zero, zeroExpression(typ), nil
	}
	switch {
	case typ == windowType:
		if spec != "current" {
			return fail()
		}
		if source != nil {
			source.window = true
		}
		if runtime == nil {
			return zero, "app.Window", nil
		}
		return reflect.ValueOf(runtime.Window), "app.Window", nil
	case typ == colorType:
		str, ok := spec.(string)
		if !ok || !hexColor.MatchString(str) {
			return fail()
		}
		return reflect.ValueOf(s.Hex(str)), "s.Hex(" + strconv.Quote(str) + ")", nil
	case typ == slotsType:
		return slotsValue(spec, path, runtime, source)
	case typ == stringSignalType:
		return stringSignalValue(spec, path, runtime, source)
	case bindings[typ].code != "":
		return bindingValue(typ, spec, path, runtime, source)
	case typ == reflect.TypeFor[time.Duration]():
		n, ok := number(spec)
		if !ok || math.Abs(n) > float64(24*time.Hour/time.Millisecond)*365 {
			return fail()
		}
		duration := time.Duration(n * float64(time.Millisecond))
		code := fmt.Sprintf("time.Duration(%d)", duration)
		if duration%time.Millisecond == 0 {
			code = fmt.Sprintf("%d * time.Millisecond", duration/time.Millisecond)
		}
		return reflect.ValueOf(duration), code, nil
	case optional(typ):
		v, code, err := value(typ.Field(0).Type, spec, path, runtime, source)
		if err != nil {
			return zero, "", err
		}
		out := reflect.New(typ).Elem()
		out.FieldByName("Value").Set(v)
		out.FieldByName("Set").SetBool(true)
		return out, "nui.Set(" + typedExpression(typ.Field(0).Type, code) + ")", nil
	case typ == reflect.TypeFor[ui.Modifiers]():
		items, ok := spec.([]any)
		if !ok {
			return fail()
		}
		mods := ui.Modifiers(0)
		var expr []string
		choices := map[string]ui.Modifiers{"ui.Ctrl": ui.Ctrl, "ui.Shift": ui.Shift, "ui.Alt": ui.Alt, "ui.Super": ui.Super}
		for _, it := range items {
			name, ok := it.(string)
			mod, valid := choices[name]
			if !ok || !valid {
				return fail()
			}
			mods |= mod
			expr = append(expr, name)
		}
		code := "ui.Modifiers(0)"
		if len(expr) > 0 {
			code = strings.Join(expr, " | ")
		}
		return reflect.ValueOf(mods), code, nil
	case len(enumValues[typ]) > 0:
		str, ok := spec.(string)
		if !ok {
			return fail()
		}
		for _, choice := range enumValues[typ] {
			if choice.Name == str {
				return choice.Value, choice.Name, nil
			}
		}
		return fail()
	case typ == reflect.TypeFor[*ui.SVG]():
		return svgValue(spec, path, runtime, source)
	case typ == reflect.TypeFor[*ui.Bitmap]():
		return bitmapValue(spec, path, runtime, source)
	case typ.Kind() == reflect.Func:
		return functionValue(typ, spec, path, runtime, source)
	}
	switch typ.Kind() {
	case reflect.String:
		str, ok := spec.(string)
		if !ok || len(str) > 65536 {
			return fail()
		}
		v := reflect.New(typ).Elem()
		v.SetString(str)
		return v, typedExpression(typ, strconv.Quote(str)), nil
	case reflect.Bool:
		b, ok := spec.(bool)
		if !ok {
			return fail()
		}
		return reflect.ValueOf(b).Convert(typ), strconv.FormatBool(b), nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n, ok := number(spec)
		v := reflect.New(typ).Elem()
		if !ok || math.Trunc(n) != n || math.Abs(n) > 9007199254740991 || v.OverflowInt(int64(n)) {
			return fail()
		}
		v.SetInt(int64(n))
		return v, typedExpression(typ, strconv.FormatFloat(n, 'f', -1, 64)), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		n, ok := number(spec)
		v := reflect.New(typ).Elem()
		if !ok || n < 0 || math.Trunc(n) != n || n > 9007199254740991 || v.OverflowUint(uint64(n)) {
			return fail()
		}
		v.SetUint(uint64(n))
		return v, typedExpression(typ, strconv.FormatFloat(n, 'f', -1, 64)), nil
	case reflect.Float32, reflect.Float64:
		n, ok := number(spec)
		v := reflect.New(typ).Elem()
		if !ok || v.OverflowFloat(n) {
			return fail()
		}
		v.SetFloat(n)
		return v, typedExpression(typ, strconv.FormatFloat(n, 'f', -1, 64)), nil
	case reflect.Pointer:
		v, code, err := value(typ.Elem(), spec, path, runtime, source)
		if err != nil {
			return zero, "", err
		}
		ptr := reflect.New(typ.Elem())
		ptr.Elem().Set(v)
		if typ.Elem().Kind() == reflect.Struct && strings.HasPrefix(code, goType(typ.Elem())+"{") {
			return ptr, "&" + code, nil
		}
		return ptr, "func() " + goType(typ) + " { v := " + typedExpression(typ.Elem(), code) + "; return &v }()", nil
	case reflect.Struct:
		m, ok := spec.(map[string]any)
		if !ok {
			return fail()
		}
		out := reflect.New(typ).Elem()
		codes := map[string]string{}
		for _, key := range sortedKeys(m) {
			field, ok := typ.FieldByName(key)
			if !ok || !field.IsExported() || field.Anonymous {
				return fail()
			}
			v, code, err := value(field.Type, m[key], path+"."+key, runtime, source)
			if err != nil {
				return zero, "", err
			}
			out.FieldByIndex(field.Index).Set(v)
			if !v.IsZero() {
				codes[key] = code
			}
		}
		return out, structLiteral(typ, codes), nil
	case reflect.Array, reflect.Slice:
		items, ok := spec.([]any)
		if !ok || len(items) > 100 {
			return fail()
		}
		if typ.Kind() == reflect.Array && len(items) != typ.Len() {
			return fail()
		}
		var out reflect.Value
		if typ.Kind() == reflect.Array {
			out = reflect.New(typ).Elem()
		} else {
			out = reflect.MakeSlice(typ, len(items), len(items))
		}
		codes := make([]string, len(items))
		for i, item := range items {
			v, code, err := value(typ.Elem(), item, fmt.Sprintf("%s[%d]", path, i), runtime, source)
			if err != nil {
				return zero, "", err
			}
			out.Index(i).Set(v)
			codes[i] = code
		}
		return out, goType(typ) + "{" + strings.Join(codes, ", ") + "}", nil
	case reflect.Map:
		m, ok := spec.(map[string]any)
		if !ok || len(m) > 100 || typ.Key().Kind() != reflect.String {
			return fail()
		}
		out := reflect.MakeMap(typ)
		var codes []string
		for _, key := range sortedKeys(m) {
			k := reflect.New(typ.Key()).Elem()
			k.SetString(key)
			v, code, err := value(typ.Elem(), m[key], path+"."+key, runtime, source)
			if err != nil {
				return zero, "", err
			}
			out.SetMapIndex(k, v)
			codes = append(codes, typedExpression(typ.Key(), strconv.Quote(key))+": "+code)
		}
		return out, goType(typ) + "{" + strings.Join(codes, ", ") + "}", nil
	}
	return fail()
}

func svgValue(spec any, path string, runtime *Runtime, source *valueSource) (reflect.Value, string, error) {
	typ := reflect.TypeFor[*ui.SVG]()
	zero := reflect.Zero(typ)
	str, ok := spec.(string)
	if !ok {
		return zero, "", fmt.Errorf("%s: invalid *ui.SVG", path)
	}
	if str == "" || str == "none" {
		return zero, "nil", nil
	}
	if icon, ok := icons[str]; ok {
		return reflect.ValueOf(icon()), iconFunction(str), nil
	}
	if len(str) > 65536 || !strings.Contains(str, "<svg") {
		return zero, "", fmt.Errorf("%s: invalid *ui.SVG", path)
	}
	v, err := ui.ParseSVG([]byte(str))
	if err != nil {
		return zero, "", fmt.Errorf("%s: %w", path, err)
	}
	code := "func() *ui.SVG { icon, err := ui.ParseSVG([]byte(" + strconv.Quote(str) + ")); if err != nil { panic(err) }; return icon }()"
	if source != nil {
		code = source.pointer(path, "*ui.SVG", code)
	}
	if runtime != nil {
		cached, err := runtime.persistent(path, str, func() (reflect.Value, error) { return reflect.ValueOf(v), nil })
		return cached, code, err
	}
	return reflect.ValueOf(v), code, nil
}

// stringSignalValue is a signal an option lends, as SearchTerm: the
// copied program makes it once, in its model, and the preview keeps one
// for each value.
func stringSignalValue(spec any, path string, runtime *Runtime, source *valueSource) (reflect.Value, string, error) {
	str, ok := spec.(string)
	if !ok || len(str) > 65536 {
		return reflect.Zero(stringSignalType), "", fmt.Errorf("%s: invalid %s", path, goType(stringSignalType))
	}
	code := "ui.NewSignal(" + strconv.Quote(str) + ")"
	if source != nil {
		code = source.pointer(path, goType(stringSignalType), code)
	}
	if runtime != nil {
		cached, err := runtime.persistent(path, str, func() (reflect.Value, error) { return reflect.ValueOf(ui.NewSignal(str)), nil })
		return cached, code, err
	}
	return reflect.ValueOf(ui.NewSignal(str)), code, nil
}

// bindingValue is the app's binding for an option, "app" in JSON: the
// copied program makes it once, in its model, and the preview keeps one.
func bindingValue(typ reflect.Type, spec any, path string, runtime *Runtime, source *valueSource) (reflect.Value, string, error) {
	b := bindings[typ]
	if spec != "app" {
		return reflect.Zero(typ), "", fmt.Errorf("%s: invalid %s", path, goType(typ))
	}
	code := b.code
	if source != nil {
		code = source.pointer(path, goType(typ), code)
	}
	if runtime != nil {
		cached, err := runtime.persistent(path, spec, func() (reflect.Value, error) { return reflect.ValueOf(b.make()), nil })
		return cached, code, err
	}
	return reflect.ValueOf(b.make()), code, nil
}

func bitmapValue(spec any, path string, runtime *Runtime, source *valueSource) (reflect.Value, string, error) {
	typ := reflect.TypeFor[*ui.Bitmap]()
	zero := reflect.Zero(typ)
	fail := fmt.Errorf("%s: invalid *ui.Bitmap", path)
	str, ok := spec.(string)
	if !ok || len(str) > 3*1024*1024 {
		return zero, "", fail
	}
	_, encoded, ok := strings.Cut(str, ",")
	if !ok || !strings.HasPrefix(str, "data:image/") {
		return zero, "", fail
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return zero, "", fail
	}
	create := func() (reflect.Value, error) {
		bitmap, err := ui.DecodeBitmap(data)
		if err != nil {
			return zero, err
		}
		w, h := bitmap.Size()
		if w > 4096 || h > 4096 {
			return zero, fmt.Errorf("image exceeds 4096 pixels")
		}
		return reflect.ValueOf(bitmap), nil
	}
	var image reflect.Value
	if runtime != nil {
		image, err = runtime.persistent(path, str, create)
	} else {
		image, err = create()
	}
	if err != nil {
		return zero, "", fmt.Errorf("%s: %w", path, err)
	}
	code := "func() *ui.Bitmap { data, err := base64.StdEncoding.DecodeString(" + strconv.Quote(encoded) + "); if err != nil { panic(err) }; image, err := ui.DecodeBitmap(data); if err != nil { panic(err) }; return image }()"
	if source != nil {
		code = source.pointer(path, "*ui.Bitmap", code)
	}
	return image, code, nil
}

// structLiteral writes a composite literal of typ setting the named fields,
// nesting promoted fields under their embedded struct.
func structLiteral(typ reflect.Type, codes map[string]string) string {
	type entry struct {
		name string
		code string
	}
	var entries []entry
	embedded := map[int]map[string]string{}
	for _, f := range reflect.VisibleFields(typ) {
		code, ok := codes[f.Name]
		if !ok || f.Anonymous {
			continue
		}
		if len(f.Index) > 1 {
			if embedded[f.Index[0]] == nil {
				embedded[f.Index[0]] = map[string]string{}
			}
			embedded[f.Index[0]][f.Name] = code
			continue
		}
		entries = append(entries, entry{f.Name, code})
	}
	for i := range typ.NumField() {
		if fields, ok := embedded[i]; ok {
			f := typ.Field(i)
			entries = append(entries, entry{f.Name, structLiteral(f.Type, fields)})
		}
	}
	parts := make([]string, len(entries))
	for i, e := range entries {
		parts[i] = e.name + ": " + e.code
	}
	return goType(typ) + "{" + strings.Join(parts, ", ") + "}"
}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

func zeroExpression(t reflect.Type) string {
	switch t.Kind() {
	case reflect.Pointer, reflect.Slice, reflect.Map, reflect.Func, reflect.Interface:
		return "nil"
	case reflect.String:
		return typedExpression(t, `""`)
	case reflect.Bool:
		return "false"
	case reflect.Struct, reflect.Array:
		return goType(t) + "{}"
	default:
		return typedExpression(t, "0")
	}
}

func typedExpression(t reflect.Type, expr string) string {
	if t == reflect.TypeFor[string]() || t == reflect.TypeFor[int]() {
		return expr
	}
	switch t.Kind() {
	case reflect.Float32, reflect.Float64, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.String:
		if _, err := strconv.ParseFloat(expr, 64); err == nil || strings.HasPrefix(expr, `"`) {
			return goType(t) + "(" + expr + ")"
		}
	}
	return expr
}

// applyPatch overlays the explicitly supplied fields of spec on target.
// Nested objects keep the example's other values; null and explicit
// false or zero stay distinct.
func applyPatch(target reflect.Value, spec any, path string, runtime *Runtime) error {
	if m, ok := spec.(map[string]any); ok && target.Kind() == reflect.Struct && !optional(target.Type()) && target.Type() != colorType {
		for _, key := range sortedKeys(m) {
			field, ok := target.Type().FieldByName(key)
			if !ok || !field.IsExported() || field.Anonymous {
				return fmt.Errorf("%s.%s: unknown field", path, key)
			}
			if err := applyPatch(target.FieldByIndex(field.Index), m[key], path+"."+key, runtime); err != nil {
				return err
			}
		}
		return nil
	}
	if m, ok := spec.(map[string]any); ok && target.Kind() == reflect.Pointer && target.Type().Elem().Kind() == reflect.Struct && !target.IsNil() {
		next := reflect.New(target.Type().Elem())
		next.Elem().Set(target.Elem())
		if err := applyPatch(next.Elem(), m, path, runtime); err != nil {
			return err
		}
		target.Set(next)
		return nil
	}
	if items, ok := spec.([]any); ok && target.Kind() == reflect.Slice && target.Type().Elem().Kind() == reflect.Struct {
		if len(items) > 100 {
			return fmt.Errorf("%s: at most 100 items", path)
		}
		result := reflect.MakeSlice(target.Type(), len(items), len(items))
		_, hasID := target.Type().Elem().FieldByName("ID")
		for i, item := range items {
			itemPath := fmt.Sprintf("%s[%d]", path, i)
			// Keyed data inherits callbacks only from the same business item:
			// a replacement at the same index must not activate the old item.
			matched := false
			if m, ok := item.(map[string]any); ok && hasID {
				if id, ok := m["ID"].(string); ok && id != "" {
					matched = true
					itemPath = path + "[" + id + "]"
					for j := range target.Len() {
						if target.Index(j).FieldByName("ID").String() == id {
							result.Index(i).Set(target.Index(j))
							break
						}
					}
				}
			}
			if !matched && i < target.Len() {
				result.Index(i).Set(target.Index(i))
			}
			if err := applyPatch(result.Index(i), item, itemPath, runtime); err != nil {
				return err
			}
		}
		target.Set(result)
		return nil
	}
	if callback, ok := spec.(map[string]any); ok && target.Kind() == reflect.Func && callback["mode"] == "example" {
		return nil
	}
	v, _, err := value(target.Type(), spec, path, runtime, nil)
	if err != nil {
		return err
	}
	if callback, ok := spec.(map[string]any); ok && target.Kind() == reflect.Func && callback["mode"] == "record" {
		previous := reflect.ValueOf(target.Interface())
		next := v
		v = reflect.MakeFunc(target.Type(), func(args []reflect.Value) []reflect.Value {
			if !previous.IsNil() {
				previous.Call(args)
			}
			return next.Call(args)
		})
	}
	target.Set(v)
	return nil
}

// Options returns base with the All fields value of the binding id over it,
// following the value: the preview passes it to the component as its options
// function, so a change restyles the component in place.
func Options[T any](cfg Config, id string, base T, runtime *Runtime) T {
	patch := cfg.patch(id)
	if patch == nil {
		return base
	}
	value := reflect.ValueOf(&base).Elem()
	if err := applyPatch(value, patch, id, runtime); err != nil {
		panic(err) // Normalize rejects invalid values before they reach the view.
	}
	return base
}

// WithComponent is theme.WithComponent for the preview: it follows the
// ComponentTheme that patch returns.
func WithComponent(theme nui.Theme, component nui.Component, patch func() nui.ComponentTheme) nui.Theme {
	return theme.Derive(func(t nui.Tokens) nui.Tokens { return t.WithComponent(component, patch()) })
}
