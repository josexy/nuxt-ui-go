package showcase

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"slices"

	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

// Settings is an example's configuration as the website sends it: the quick
// parameters' values, the All fields values (a patch over each binding), and
// the appearance and language.
type Settings struct {
	Values  map[string]any `json:"values"`
	Options map[string]any `json:"options,omitempty"`
	Primary string         `json:"primary"`
	Neutral string         `json:"neutral"`
	Mode    string         `json:"mode"`
	Locale  string         `json:"locale"`
}

// normalizeValues validates the quick parameters and appearance, filling
// defaults. Nil optional values mean inheritance; false and zero stay
// explicit values.
func (d Demo) normalizeValues(input Settings) (Settings, error) {
	cfg := input
	cfg.Values = make(map[string]any, len(d.Controls))
	if cfg.Primary == "" {
		cfg.Primary = "green"
	}
	if cfg.Neutral == "" {
		cfg.Neutral = "slate"
	}
	if cfg.Mode == "" {
		cfg.Mode = "light"
	}
	if cfg.Locale == "" {
		cfg.Locale = "zh-Hans"
	}
	if !slices.Contains(PrimaryColors(), cfg.Primary) || !slices.Contains(nui.NeutralPaletteNames(), cfg.Neutral) {
		return Settings{}, fmt.Errorf("unknown palette")
	}
	if !slices.Contains([]string{"light", "dark", "system"}, cfg.Mode) || !slices.Contains(nui.SupportedLocales(), cfg.Locale) {
		return Settings{}, fmt.Errorf("unknown appearance or locale")
	}
	for _, control := range d.Controls {
		value, exists := input.Values[control.Key]
		if !exists {
			value = control.Default
		}
		valid := false
		switch control.Kind {
		case "text":
			str, ok := value.(string)
			valid = ok && len(str) <= 2000
		case "boolean":
			_, valid = value.(bool)
		case "optionalBoolean":
			_, valid = value.(bool)
			valid = valid || value == nil
		case "number", "integer":
			n, ok := value.(float64)
			valid = ok && !math.IsNaN(n) && !math.IsInf(n, 0) && n >= control.Min && n <= control.Max
			if control.Kind == "integer" {
				valid = valid && math.Trunc(n) == n
			}
		case "select":
			str, ok := value.(string)
			valid = ok && slices.ContainsFunc(control.Choices, func(c Choice) bool { return c.Value == str })
		}
		if !valid {
			return Settings{}, fmt.Errorf("invalid value for %s", control.Key)
		}
		cfg.Values[control.Key] = value
	}
	for key := range input.Values {
		if _, ok := cfg.Values[key]; !ok {
			return Settings{}, fmt.Errorf("unknown parameter %s", key)
		}
	}
	return cfg, nil
}

// Normalize validates what the website sends before any of it reaches a
// component, and fills defaults.
func (d Demo) Normalize(input Settings) (Settings, error) {
	cfg, err := d.normalizeValues(input)
	if err != nil {
		return Settings{}, err
	}
	cfg.Options = map[string]any{}
	if len(input.Options) == 0 {
		return cfg, nil
	}
	bindings := d.BindingsFor(cfg.Values)
	for _, id := range sortedKeys(input.Options) {
		index := slices.IndexFunc(bindings, func(b Binding) bool { return b.ID == id })
		if index < 0 {
			return Settings{}, fmt.Errorf("unknown options %s", id)
		}
		b := bindings[index]
		patch := cloneJSON(input.Options[id])
		if b.typ.Kind() == reflect.Slice && b.typ.Elem().Name() == "FieldGroupItem" {
			// Builders stay in Go. Reordering/removing authored IDs preserves
			// their builders; adding an ID needs Go code to supply its content.
			known := map[string]bool{}
			if defaults, ok := b.Defaults.([]any); ok {
				for _, raw := range defaults {
					if item, ok := raw.(map[string]any); ok {
						key, _ := item["ID"].(string)
						known[key] = true
					}
				}
			}
			if items, ok := patch.([]any); ok {
				for _, raw := range items {
					item, _ := raw.(map[string]any)
					key, _ := item["ID"].(string)
					if !known[key] {
						return Settings{}, fmt.Errorf("%s: new field-group items require a Build function configured in Go", id)
					}
				}
			}
		}
		if err := validateFields(b.typ, patch, id); err != nil {
			return Settings{}, err
		}
		for _, f := range b.Fields {
			if f.Type == "nui.Slots" {
				if m, ok := patch.(map[string]any); ok {
					if err := validateSlots(m[f.Name], f.Slots, id+"."+f.Name); err != nil {
						return Settings{}, err
					}
				}
			}
		}
		if err := applyPatch(reflect.New(b.typ).Elem(), patch, id, nil); err != nil {
			return Settings{}, err
		}
		resolved := mergePatch(b.Defaults, patch)
		if d.ID == "button" && b.ID == "ButtonOptions" && cfg.Values["label"] == "" {
			if m, ok := resolved.(map[string]any); ok {
				if label, _ := m["AccessibleLabel"].(string); label == "" {
					return Settings{}, fmt.Errorf("ButtonOptions.AccessibleLabel is required for an icon-only button")
				}
			}
		}
		if err := validateResolved(b.typ, resolved, id); err != nil {
			return Settings{}, err
		}
		cfg.Options[id] = patch
	}
	return cfg, nil
}

// BindingsFor resolves template defaults against the current quick controls.
func (d Demo) BindingsFor(values map[string]any) []Binding {
	d.Controls = slices.Clone(d.Controls)
	for i, c := range d.Controls {
		if value, ok := values[c.Key]; ok {
			d.Controls[i].Default = value
		}
	}
	return d.Bindings()
}

// appConfig is the window's configuration for the appearance settings, with
// the quick parameters that set AppConfig fields (fields) and the AppConfig
// All fields value over it.
func appConfig(primary, neutral, mode string, fields map[string]any, patch any) nui.AppConfig {
	palettes := nui.DefaultPalettes()
	if primary != "black" {
		palettes.Primary, _ = nui.PaletteByName(primary)
	}
	palettes.Neutral, _ = nui.PaletteByName(neutral)
	config := nui.AppConfig{Mode: map[string]nui.Mode{"light": nui.LightMode, "dark": nui.DarkMode, "system": nui.SystemMode}[mode],
		Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}
	if primary == "black" {
		config.Light = config.Light.WithBlackPrimary()
		config.Dark = config.Dark.WithBlackPrimary()
	}
	if len(fields) > 0 {
		if err := applyPatch(reflect.ValueOf(&config).Elem(), fields, "AppConfig", nil); err != nil {
			panic(err) // Normalize rejects invalid values.
		}
	}
	if patch != nil {
		if err := applyPatch(reflect.ValueOf(&config).Elem(), patch, "AppConfig", nil); err != nil {
			panic(err) // Normalize rejects invalid values.
		}
	}
	return config
}

// appFields are the AppConfig fields d's quick parameters set to values.
func (d Demo) appFields(values func(key string) any) map[string]any {
	var fields map[string]any
	for _, c := range d.Controls {
		if c.AppConfig != "" {
			if fields == nil {
				fields = map[string]any{}
			}
			fields[c.AppConfig] = values(c.Key)
		}
	}
	return fields
}

// Theme is the window's configuration for these settings of d.
func (d Demo) Theme(s Settings) nui.AppConfig {
	return appConfig(s.Primary, s.Neutral, s.Mode, d.appFields(func(key string) any { return s.Values[key] }), s.Options["AppConfig"])
}

// Config is what a preview reads: a signal for each quick parameter, each
// binding's All fields value and each appearance setting, so that a change
// updates only what reads it, in place. Its reads are followed, so a
// template makes them where MyGo follows them.
type Config struct{ c *config }

// WithCommandScope limits a hosted command palette's window shortcut
// to its example. The host retains the same underlying option signals.
func (c Config) WithCommandScope(active func() bool) Config {
	scoped := *c.c
	scoped.commandScope = active
	return Config{&scoped}
}

type config struct {
	commandScope            func() bool
	values                  map[string]*ui.Signal[any]
	options                 map[string]*ui.Signal[any]
	primary, neutral, mode  *ui.Signal[string]
	locale                  *ui.Signal[string]
	demo                    string
	controls, bindingIDsAll []string
	appFields               func(values func(string) any) map[string]any
}

func sameJSON(a, b any) bool { return reflect.DeepEqual(a, b) }

// NewConfig returns the Config of d holding settings, which Normalize gave.
func (d Demo) NewConfig(settings Settings) Config {
	c := &config{values: map[string]*ui.Signal[any]{}, options: map[string]*ui.Signal[any]{}, demo: d.ID, appFields: d.appFields,
		primary: ui.NewSignal(settings.Primary), neutral: ui.NewSignal(settings.Neutral),
		mode: ui.NewSignal(settings.Mode), locale: ui.NewSignal(settings.Locale)}
	for _, control := range d.Controls {
		c.values[control.Key] = ui.NewSignal(settings.Values[control.Key])
		c.controls = append(c.controls, control.Key)
	}
	ids := []string{"AppConfig"}
	for _, b := range d.Bindings() {
		ids = append(ids, b.ID)
	}
	for _, id := range ids {
		if _, ok := c.options[id]; !ok {
			c.options[id] = ui.NewSignalFunc(settings.Options[id], sameJSON)
			c.bindingIDsAll = append(c.bindingIDsAll, id)
		}
	}
	return Config{c}
}

// Set changes the Config to settings, which Normalize gave for the same
// example: only what changed wakes its readers. Call it where MyGo lets
// signals be written: a handler, a posted function or Window.Update, which
// run what the writes woke once, as they return.
func (c Config) Set(settings Settings) {
	for _, key := range c.c.controls {
		c.c.values[key].Set(settings.Values[key])
	}
	for _, id := range c.c.bindingIDsAll {
		c.c.options[id].Set(settings.Options[id])
	}
	c.c.primary.Set(settings.Primary)
	c.c.neutral.Set(settings.Neutral)
	c.c.mode.Set(settings.Mode)
	c.c.locale.Set(settings.Locale)
}

// Settings returns the current settings without following them.
func (c Config) Settings() Settings {
	s := Settings{Values: map[string]any{}, Options: map[string]any{},
		Primary: c.c.primary.Peek(), Neutral: c.c.neutral.Peek(), Mode: c.c.mode.Peek(), Locale: c.c.locale.Peek()}
	for _, key := range c.c.controls {
		s.Values[key] = c.c.values[key].Peek()
	}
	for _, id := range c.c.bindingIDsAll {
		if v := c.c.options[id].Peek(); v != nil {
			s.Options[id] = v
		}
	}
	return s
}

// Value follows the scalar setting of a catalog control, including nil
// for an optional boolean with no explicit value.
func (c Config) Value(key string) any { return c.value(key) }

func (c Config) value(key string) any {
	v, ok := c.c.values[key]
	if !ok {
		panic(fmt.Sprintf("showcase: %s has no parameter %q", c.c.demo, key))
	}
	return v.Get()
}

func (c Config) patch(id string) any {
	v, ok := c.c.options[id]
	if !ok {
		panic(fmt.Sprintf("showcase: %s has no binding %q", c.c.demo, id))
	}
	return v.Get()
}

func (c Config) String(key string) string  { v, _ := c.value(key).(string); return v }
func (c Config) Bool(key string) bool      { v, _ := c.value(key).(bool); return v }
func (c Config) Number(key string) float64 { v, _ := c.value(key).(float64); return v }
func (c Config) Int(key string) int        { return int(c.Number(key)) }

func (c Config) OptionalBool(key string) nui.Optional[bool] {
	v := c.value(key)
	if v == nil {
		return nui.Optional[bool]{}
	}
	b, _ := v.(bool)
	return nui.Set(b)
}

// Theme is the window's configuration, following the appearance settings
// and the AppConfig All fields value: pass c.Theme to nui.App.
func (c Config) Theme() nui.AppConfig {
	return appConfig(c.c.primary.Get(), c.c.neutral.Get(), c.c.mode.Get(), c.c.appFields(c.value), c.c.options["AppConfig"].Get())
}

// Locale is the preview's language, followed.
func (c Config) Locale() string { return c.c.locale.Get() }

// DataKey is the All fields values of an example's collections, as JSON: a
// change remakes what the example's Data makes.
type DataKey string

func (c Config) dataKey(ids []string) DataKey {
	values := map[string]any{}
	for _, id := range ids {
		if v := c.patch(id); v != nil {
			values[id] = v
		}
	}
	encoded, err := json.Marshal(values)
	if err != nil {
		panic(err)
	}
	return DataKey(encoded)
}

// Data makes view, the example's collections and the view using them, anew
// only when the All fields values of the collections ids change: other
// parameters update the view in place.
func Data(cfg Config, ids []string, view func(DataKey)) {
	ui.DynamicOn(func() DataKey { return cfg.dataKey(ids) }, view)
}

// Collection returns base with the All fields value of the collection id
// over it, as the key Data gave holds it.
func Collection[T any](key DataKey, id string, base T, runtime *Runtime) T {
	var values map[string]any
	if err := json.Unmarshal([]byte(key), &values); err != nil {
		panic(err)
	}
	patch, ok := values[id]
	if !ok {
		return base
	}
	if err := applyPatch(reflect.ValueOf(&base).Elem(), patch, id, runtime); err != nil {
		panic(err) // Normalize rejects invalid values.
	}
	return base
}
