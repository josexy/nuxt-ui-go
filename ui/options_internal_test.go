package nui

import (
	"reflect"
	"slices"
	"testing"
)

// filled returns options with every exported field set to something other
// than its zero value.
func filled[O any](t *testing.T) O {
	t.Helper()
	var set func(reflect.Value)
	set = func(v reflect.Value) {
		switch v.Kind() {
		case reflect.Bool:
			v.SetBool(true)
		case reflect.String:
			v.SetString("set")
		case reflect.Int, reflect.Int64:
			v.SetInt(1)
		case reflect.Uint8:
			v.SetUint(1)
		case reflect.Float32, reflect.Float64:
			v.SetFloat(1)
		case reflect.Pointer:
			v.Set(reflect.New(v.Type().Elem()))
		case reflect.Slice:
			v.Set(reflect.MakeSlice(v.Type(), 1, 1))
		case reflect.Map:
			v.Set(reflect.MakeMap(v.Type()))
		case reflect.Func:
			v.Set(reflect.MakeFunc(v.Type(), func([]reflect.Value) []reflect.Value { return nil }))
		case reflect.Struct:
			for i := range v.NumField() {
				if v.Type().Field(i).IsExported() {
					set(v.Field(i))
				}
			}
		default:
			t.Fatalf("no value for a %s", v.Type())
		}
	}
	var o O
	set(reflect.ValueOf(&o).Elem())
	return o
}

// Components sharing a presentation copy their options into it field by
// field. An option left out of the copy would be accepted and do nothing.
func TestSharedPresentationsTakeEveryOption(t *testing.T) {
	for _, tc := range []struct {
		name string
		got  any
		// missing are the presentation's fields the component does not offer.
		missing []string
	}{
		{"Checkbox", filled[CheckboxOptions](t).choice(), []string{"Loading", "LoadingIcon", "UncheckedIcon"}},
		{"Switch", filled[SwitchOptions](t).choice(), nil},
		{"CheckboxGroup", filled[CheckboxGroupOptions](t).group(), nil},
		{"RadioGroup", choiceGroupOptions(filled[RadioGroupOptions](t)), nil},
		{"Slideover", filled[SlideoverOptions](t).modal(), []string{"Width", "MaxHeight", "Fullscreen"}},
		{"Drawer", filled[DrawerOptions](t).modal(), []string{"Width", "MaxHeight", "Fullscreen"}},
		{"SelectMenu", filled[SelectMenuOptions](t).list(), []string{"Highlight"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := reflect.ValueOf(tc.got)
			var missing []string
			for i := range v.NumField() {
				if f := v.Type().Field(i); f.IsExported() && v.Field(i).IsZero() {
					missing = append(missing, f.Name)
				}
			}
			slices.Sort(missing)
			slices.Sort(tc.missing)
			if !slices.Equal(missing, tc.missing) {
				t.Errorf("fields without a value: %v, want %v", missing, tc.missing)
			}
		})
	}
}
