package showcase

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

var elementType = reflect.TypeFor[ui.Element]()

// functionModes are what an All fields editor offers for a callback of type t:
// content for a function making elements, record for an event, a fixed
// answer for a predicate, a format for a label function, and a result
// otherwise.
func functionModes(t reflect.Type) []string {
	if t.NumOut() == 1 && t.Out(0) == elementType {
		return []string{"content"}
	}
	if t.NumOut() == 0 {
		return []string{"record"}
	}
	if t.NumOut() == 1 {
		switch t.Out(0).Kind() {
		case reflect.Bool:
			return []string{"allow", "deny"}
		case reflect.String:
			return []string{"format"}
		}
	}
	return []string{"result"}
}

// contentFields are the func() fields that make a part's elements.
var contentFields = []string{"Header", "Footer", "Actions", "Content", "Leading", "Trailing", "Body", "BuildCaption", "BuildEmpty", "BuildLoading"}

func fieldFunctionModes(t reflect.Type, name string) []string {
	if t.NumIn() == 0 && t.NumOut() == 0 && slices.Contains(contentFields, name) {
		return []string{"content"}
	}
	return functionModes(t)
}

func functionSignature(t reflect.Type) (string, []string) {
	in, out, names := []string{}, []string{}, []string{}
	for i := range t.NumIn() {
		name := fmt.Sprintf("arg%d", i)
		names = append(names, name)
		in = append(in, name+" "+goType(t.In(i)))
	}
	for o := range t.Outs() {
		out = append(out, goType(o))
	}
	signature := "func(" + strings.Join(in, ", ") + ")"
	if len(out) == 1 {
		signature += " " + out[0]
	} else if len(out) > 1 {
		signature += " (" + strings.Join(out, ", ") + ")"
	}
	return signature, names
}

func functionValue(t reflect.Type, spec any, path string, runtime *Runtime, source *valueSource) (reflect.Value, string, error) {
	zero := reflect.Zero(t)
	fail := func() (reflect.Value, string, error) { return zero, "", fmt.Errorf("%s: invalid callback", path) }
	m, ok := spec.(map[string]any)
	if !ok {
		return fail()
	}
	mode, _ := m["mode"].(string)
	name := path[strings.LastIndex(path, ".")+1:]
	if !slices.Contains(fieldFunctionModes(t, name), mode) {
		return fail()
	}
	signature, args := functionSignature(t)
	text, _ := m["text"].(string)
	if len(text) > 2000 {
		return fail()
	}
	switch mode {
	case "record":
		// Event functions report to the example's sink, never to a Context.
		printed := ""
		if len(args) > 0 {
			printed = ", " + strings.Join(args, ", ")
		}
		return reflect.MakeFunc(t, func(args []reflect.Value) []reflect.Value {
			if runtime != nil {
				runtime.emit(path, args)
			}
			return nil
		}), signature + " { fmt.Println(" + strconv.Quote(path) + printed + ") }", nil
	case "allow", "deny":
		result := mode == "allow"
		return reflect.MakeFunc(t, func([]reflect.Value) []reflect.Value {
			return []reflect.Value{reflect.ValueOf(result)}
		}), signature + " { return " + strconv.FormatBool(result) + " }", nil
	case "format":
		suffix, _ := m["suffix"].(string)
		precision := float64(2)
		if raw, ok := m["precision"]; ok {
			var valid bool
			precision, valid = number(raw)
			if !valid || precision < 0 || precision > 12 || precision != float64(int(precision)) {
				return fail()
			}
		}
		layout, _ := m["layout"].(string)
		if layout == "" {
			layout = "2006-01-02"
		}
		format := "%." + strconv.Itoa(int(precision)) + "f"
		expression := strconv.Quote(text) + " + fmt.Sprint(arg0) + " + strconv.Quote(suffix)
		isTime := t.NumIn() > 0 && t.In(0) == reflect.TypeFor[time.Time]()
		isNumber := t.NumIn() > 0 && (t.In(0).Kind() == reflect.Float32 || t.In(0).Kind() == reflect.Float64)
		if isTime {
			expression = strconv.Quote(text) + " + arg0.Format(" + strconv.Quote(layout) + ") + " + strconv.Quote(suffix)
		} else if isNumber {
			expression = strconv.Quote(text) + " + fmt.Sprintf(" + strconv.Quote(format) + ", arg0) + " + strconv.Quote(suffix)
		}
		fn := reflect.MakeFunc(t, func(args []reflect.Value) []reflect.Value {
			v := ""
			if len(args) > 0 {
				v = fmt.Sprint(args[0].Interface())
				if isTime {
					v = args[0].Interface().(time.Time).Format(layout)
				} else if isNumber {
					v = fmt.Sprintf(format, args[0].Interface())
				}
			}
			return []reflect.Value{reflect.ValueOf(text + v + suffix)}
		})
		return fn, signature + " { return " + expression + " }", nil
	case "content":
		// Content functions run while their part is made, so they make plain
		// elements and keep nothing.
		statement := "ui.Text(" + strconv.Quote(text) + ")"
		if t.NumOut() > 0 {
			statement = "return " + statement
		}
		fn := reflect.MakeFunc(t, func([]reflect.Value) []reflect.Value {
			element := ui.Text(text)
			if t.NumOut() > 0 {
				return []reflect.Value{reflect.ValueOf(element)}
			}
			return nil
		})
		return fn, signature + " { " + statement + " }", nil
	}
	// Return values use the same typed editors as ordinary fields. Errors use
	// a message string.
	results, _ := m["results"].([]any)
	if len(results) != t.NumOut() {
		return fail()
	}
	values := make([]reflect.Value, t.NumOut())
	codes := make([]string, t.NumOut())
	for i := range t.NumOut() {
		if t.Out(i) == reflect.TypeFor[error]() {
			str, _ := results[i].(string)
			values[i] = reflect.Zero(t.Out(i))
			codes[i] = "nil"
			if str != "" {
				values[i] = reflect.ValueOf(errors.New(str))
				codes[i] = "errors.New(" + strconv.Quote(str) + ")"
			}
			continue
		}
		v, code, err := value(t.Out(i), results[i], fmt.Sprintf("%s.results[%d]", path, i), runtime, source)
		if err != nil {
			return zero, "", err
		}
		values[i], codes[i] = v, code
	}
	return reflect.MakeFunc(t, func([]reflect.Value) []reflect.Value {
		out := make([]reflect.Value, len(values))
		for i, v := range values {
			out[i] = copyResult(v)
		}
		return out
	}), signature + " { return " + strings.Join(codes, ", ") + " }", nil
}

// copyResult returns fresh collection values on every callback call, as the
// literal in copied Go code does. Worker consumers must not share slices.
func copyResult(v reflect.Value) reflect.Value {
	switch v.Kind() {
	case reflect.Slice:
		if v.IsNil() {
			return v
		}
		out := reflect.MakeSlice(v.Type(), v.Len(), v.Len())
		for i := range v.Len() {
			out.Index(i).Set(copyResult(v.Index(i)))
		}
		return out
	case reflect.Map:
		if v.IsNil() {
			return v
		}
		out := reflect.MakeMap(v.Type())
		iter := v.MapRange()
		for iter.Next() {
			out.SetMapIndex(iter.Key(), copyResult(iter.Value()))
		}
		return out
	case reflect.Struct:
		out := reflect.New(v.Type()).Elem()
		out.Set(v)
		for _, f := range publicFields(v.Type()) {
			out.FieldByIndex(f.Index).Set(copyResult(v.FieldByIndex(f.Index)))
		}
		return out
	}
	return v
}
