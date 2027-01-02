package nui

import (
	"reflect"
	"slices"
	"testing"
)

func TestSharedPresentationsTakeEveryOption(t *testing.T) {
	checkPresentation(t, "Checkbox", CheckboxOptions.choice, choiceOptions{}, "Loading", "LoadingIcon", "UncheckedIcon")
	checkPresentation(t, "Switch", SwitchOptions.choice, choiceOptions{})
	checkPresentation(t, "CheckboxGroup", CheckboxGroupOptions.group, choiceGroupOptions{})
	checkPresentation(t, "RadioGroup", func(o RadioGroupOptions) choiceGroupOptions { return choiceGroupOptions(o) }, choiceGroupOptions{})
	checkPresentation(t, "Slideover", SlideoverOptions.modal, ModalOptions{}, "Width", "MaxHeight", "Fullscreen")
	checkPresentation(t, "Drawer", DrawerOptions.modal, ModalOptions{}, "Width", "MaxHeight", "Fullscreen")
	checkPresentation(t, "SelectMenu", SelectMenuOptions.list, ListboxOptions{Filter: true}, "Filter", "Highlight")
}

// Set just one option at a time. A copy from the wrong field must fail even
// when the two fields have the same type, as OnClose and OnClosePrevent do.
func checkPresentation[O, P any](t *testing.T, name string, convert func(O) P, defaults P, except ...string) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		var zero O
		if got := convert(zero); !reflect.DeepEqual(got, defaults) {
			t.Fatalf("zero options gave %+v, want %+v", got, defaults)
		}
		for f := range reflect.TypeFor[P]().Fields() {
			if !f.IsExported() || slices.Contains(except, f.Name) {
				continue
			}
			t.Run(f.Name, func(t *testing.T) {
				checkForwardedField(t, f, convert, defaults)
			})
		}
	})
}

func checkForwardedField[O, P any](t *testing.T, f reflect.StructField, convert func(O) P, defaults P) {
	var opts O
	src := reflect.ValueOf(&opts).Elem().FieldByName(f.Name)
	if !src.IsValid() || src.Type() != f.Type {
		t.Fatalf("%T needs a matching %s field of type %s", opts, f.Name, f.Type)
	}
	calls := 0
	for _, sample := range optionSamples(t, f.Type, func() { calls++ }) {
		src.Set(sample)
		out := convert(opts)
		got := reflect.ValueOf(&out).Elem().FieldByName(f.Name)
		switch got.Kind() {
		case reflect.Func:
			if got.IsNil() {
				t.Fatal("missing callback")
			}
			var args []reflect.Value
			for arg := range f.Type.Ins() {
				args = append(args, reflect.Zero(arg))
			}
			got.Call(args)
			if calls != 1 {
				t.Errorf("callback ran %d times, want once", calls)
			}
		case reflect.Pointer:
			if !got.Equal(sample) {
				t.Error("did not forward the original pointer")
			}
		default:
			if !reflect.DeepEqual(got.Interface(), sample.Interface()) {
				t.Errorf("got %v, want %v", got.Interface(), sample.Interface())
			}
		}
		got.SetZero()
		if !reflect.DeepEqual(out, defaults) {
			t.Errorf("setting %s also changed another field: %+v", f.Name, out)
		}
	}
}

// Exercise both values of optional booleans, including an explicit false.
func optionSamples(t *testing.T, typ reflect.Type, onCall func()) []reflect.Value {
	t.Helper()
	v := reflect.New(typ).Elem()
	switch v.Interface().(type) {
	case Optional[bool]:
		return []reflect.Value{reflect.ValueOf(Set(false)), reflect.ValueOf(Set(true))}
	case Optional[Orientation]:
		return []reflect.Value{reflect.ValueOf(Set(Horizontal)), reflect.ValueOf(Set(Vertical))}
	case Decoration:
		v.Set(reflect.ValueOf(Decoration{Slots: Slots{Label: {}}}))
	case []string:
		v.Set(reflect.ValueOf([]string{"description"}))
	default:
		switch typ.Kind() {
		case reflect.Bool:
			v.SetBool(true)
		case reflect.String:
			v.SetString("set")
		case reflect.Uint8:
			v.SetUint(1)
		case reflect.Float32:
			v.SetFloat(123)
		case reflect.Pointer:
			v.Set(reflect.New(typ.Elem()))
		case reflect.Func:
			v.Set(reflect.MakeFunc(typ, func([]reflect.Value) []reflect.Value {
				onCall()
				return nil
			}))
		default:
			t.Fatalf("no test value for %s", typ)
		}
	}
	return []reflect.Value{v}
}

func TestSelectMenuListSearchAndHighlight(t *testing.T) {
	for _, tc := range []struct {
		search Optional[bool]
		filter bool
	}{{Optional[bool]{}, true}, {Set(false), false}, {Set(true), true}} {
		got := SelectMenuOptions{SearchInput: tc.search, Highlight: true}.list()
		if got.Filter != tc.filter || got.Highlight {
			t.Errorf("SearchInput=%+v: Filter=%v, Highlight=%v, want %v, false", tc.search, got.Filter, got.Highlight, tc.filter)
		}
	}
}
