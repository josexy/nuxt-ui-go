package showcase

import (
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

// componentSlots are the parts each component styles, by the Options type
// that carries its Slots: the slot editor offers only these. A test checks
// that each listed slot changes its component's rendering.
var componentSlots = map[string][]string{
	"ButtonOptions":           {"root", "label", "leading", "trailing"},
	"LinkOptions":             {"root", "label"},
	"IconOptions":             {"root"},
	"AvatarOptions":           {"root", "body", "leading", "label"},
	"BadgeOptions":            {"root", "leading", "label", "trailing"},
	"AvatarGroupOptions":      {"root", "item"},
	"ChipOptions":             {"root", "indicator"},
	"KbdOptions":              {"root", "label"},
	"UserOptions":             {"root", "leading", "body", "label", "description"},
	"ContainerOptions":        {"root"},
	"CardOptions":             {"root", "header", "label", "description", "body", "footer"},
	"SeparatorOptions":        {"root", "body", "label", "leading", "indicator"},
	"AlertOptions":            {"root", "leading", "body", "label", "description", "actions", "trailing"},
	"EmptyOptions":            {"root", "header", "leading", "label", "description", "body", "actions", "footer"},
	"SkeletonOptions":         {"root"},
	"ProgressOptions":         {"root", "indicator"},
	"ProgressGroupOptions":    {"root", "indicator", "segment", "list", "item", "leading", "label", "trailing"},
	"ProgressSegment":         {"segment", "item", "leading", "label", "trailing"},
	"ToggleButtonOptions":     {"root", "label", "leading", "trailing"},
	"ToggleGroupItem[string]": {"root", "label", "leading", "trailing"},
	"ToggleGroupOptions":      {"root", "item", "label", "leading", "trailing"},
	"InputOptions":            {"root", "editor", "leading", "trailing"},
	"TextareaOptions":         {"root", "editor", "leading", "trailing"},
	"FormFieldOptions":        {"root", "header", "body", "label", "hint", "description", "help", "error"},
	"FieldGroupOptions":       {"root"},
	"ScrollAreaOptions":       {"root", "body"},
	"CheckboxOptions":         {"root", "indicator", "leading", "label", "description"},
	"CheckboxTriOptions":      {"root", "indicator", "leading", "label", "description"},
	"SwitchOptions":           {"root", "indicator", "thumb", "leading", "label", "description"},
	"CheckboxGroupOptions":    {"root", "item", "indicator", "leading", "label", "description"},
	"RadioGroupOptions":       {"root", "item", "indicator", "leading", "label", "description"},
	"SliderOptions":           {"root", "indicator", "thumb"},
	"RangeSliderOptions":      {"root", "indicator", "thumb"},
	"SelectOptions":           {"root", "editor", "label", "leading", "trailing", "panel", "list", "item", "itemLeading", "itemLabel", "description", "indicator", "loading", "empty"},
	"InputMenuOptions":        {"root", "editor", "leading", "trailing", "panel", "list", "item", "itemLeading", "itemLabel", "description", "indicator", "loading", "empty"},
	"ListboxOptions":          {"root", "list", "editor", "loading", "loadingIcon", "label", "separator", "item", "leading", "body", "itemLabel", "description", "trailing", "indicator", "empty"},
	"ListboxItemOptions":      {"label", "separator", "item", "leading", "body", "itemLabel", "description", "trailing", "indicator"},

	"CalendarOptions":       {"root"},
	"RangeCalendarOptions":  {"root"},
	"InputDateOptions":      {"root"},
	"InputTimeOptions":      {"root"},
	"PopoverOptions":        {"panel"},
	"TooltipOptions":        {"panel", "label", "trailing"},
	"ModalOptions":          {"backdrop", "panel", "header", "label", "description", "close", "body", "footer"},
	"SlideoverOptions":      {"backdrop", "panel", "header", "label", "description", "close", "body", "footer"},
	"ToastViewportOptions":  {"root", "panel", "leading", "body", "label", "description", "actions", "close"},
	"MenuOptions":           {"panel", "list", "loading", "header", "item", "body", "leading", "label", "description", "trailing", "indicator", "separator", "editor", "empty"},
	"MenuContentOptions":    {"panel", "list", "loading", "header", "item", "body", "leading", "label", "description", "trailing", "indicator", "separator", "editor", "empty"},
	"MenuItem":              {"header", "item", "body", "leading", "label", "description", "trailing", "indicator", "separator"},
	"TabsOptions":           {"root", "list", "trigger", "leading", "label", "trailing", "indicator", "body"},
	"TabItem":               {"trigger", "leading", "label", "trailing", "indicator", "body"},
	"CollapsibleOptions":    {"root", "trigger", "leading", "label", "trailing", "body"},
	"AccordionOptions":      {"root", "item", "header", "trigger", "leading", "label", "trailing", "body"},
	"AccordionItem":         {"item", "header", "trigger", "leading", "label", "trailing", "body"},
	"SidebarOptions":        {"root", "header", "label", "description", "actions", "trigger", "body", "footer", "separator", "indicator", "panel", "backdrop", "close", "thumb"},
	"HeaderOptions":         {"root", "leading", "body", "label", "description", "actions"},
	"FooterOptions":         {"root", "label", "actions"},
	"FooterColumnsOptions":  {"root", "body", "label", "list", "item", "itemLeading", "itemLabel"},
	"MarqueeOptions":        {"root", "body"},
	"SplitterOptions":       {"root", "leading", "trailing", "separator", "indicator"},
	"CarouselOptions":       {"root", "body", "item", "previous", "next", "actions", "list", "indicator", "trigger", "empty"},
	"CarouselItem":          {"item"},
	"ChartOptions":          {"root", "body", "description", "empty", "list", "item", "label", "indicator", "xAxis", "yAxis", "center"},
	"FileUploadOptions":     {"root", "body", "leading", "label", "description", "trigger", "list", "item", "itemLeading", "itemLabel", "status", "error", "itemTrailing"},
	"DrawerOptions":         {"backdrop", "panel", "container", "thumb", "indicator", "header", "label", "description", "body", "footer", "close"},
	"NavigationOptions":     {"root", "list", "label", "body", "item", "itemLeading", "itemLabel", "description", "itemTrailing", "indicator", "panel"},
	"NavigationItem":        {"list", "label", "body", "item", "itemLeading", "itemLabel", "description", "itemTrailing", "indicator", "panel"},
	"CommandPaletteOptions": {"root", "editor", "back", "panel", "list", "label", "item", "body", "itemLeading", "itemLabel", "itemLabelPrefix", "itemLabelSuffix", "description", "itemTrailing", "indicator", "empty"},
	"CommandAction":         {"item", "body", "itemLeading", "itemLabel", "itemLabelPrefix", "itemLabelSuffix", "description", "itemTrailing", "indicator"},
	"TreeOptions":           {"root", "list", "item", "leading", "label", "trailing", "indicator", "empty"},
	"TreeNode":              {"item", "leading", "label", "trailing"},
	"TableOptions":          {"root", "caption", "body", "panel", "item", "label", "empty", "loading", "indicator", "separator"},
	"ColorPickerOptions":    {"root", "panel", "body", "item", "label"},
	"FormOptions":           {"root"},
	"InputNumberOptions":    {"root", "editor", "leading", "trailing", "increment", "decrement"},
	"InputTagsOptions":      {"root", "editor", "leading", "trailing", "body", "item", "label", "close", "indicator"},
	"PinInputOptions":       {"root"},
	"InputRatingOptions":    {"root", "item", "indicator", "icon", "emptyIcon"},
	"SelectMenuOptions":     {"root", "trigger", "leading", "label", "trailing", "close", "editor", "panel", "list", "header", "separator", "item", "itemLeading", "body", "itemLabel", "description", "itemTrailing", "indicator", "loading", "loadingIcon", "empty"},
	"BreadcrumbOptions":     {"root", "list", "item", "trigger", "leading", "label", "separator", "ellipsis"},
	"BreadcrumbItem":        {"item", "trigger", "leading", "label", "separator"},
	"PaginationOptions":     {"root", "list", "item", "first", "previous", "next", "last", "ellipsis", "leading", "label"},
	"StepperOptions":        {"root", "list", "item", "header", "trigger", "indicator", "leading", "separator", "body", "label", "description", "panel"},
	"StepItem":              {"item", "header", "trigger", "indicator", "leading", "separator", "body", "label", "description"},
	"TimelineOptions":       {"root", "item", "header", "indicator", "separator", "body", "date", "label", "description"},
	"TimelineItem":          {"item", "header", "indicator", "separator", "body", "date", "label", "description"},
	"BannerOptions":         {"root", "body", "header", "leading", "label", "description", "actions", "trailing", "close"},
	"ErrorOptions":          {"root", "leading", "status", "label", "description", "actions"},
}

// slotsOf returns the slots of the component an Options type styles, or of
// the component a ComponentTheme is given for (component, as "ComponentButton").
func slotsOf(owner, component string) []string {
	if (owner == "ToggleOptions" || owner == "ChoiceGroupOptions") && component != "" {
		owner = component + "Options"
	}
	if owner == "ComponentTheme" && component != "" {
		owner = strings.TrimPrefix(component, "Component") + "Options"
	}
	if strings.HasPrefix(owner, "TableColumn[") {
		return []string{"item", "label"}
	}
	return componentSlots[owner]
}

// slotProperty is a style property the slot editor offers, as the playground
// spec lists them, with the MyGo style function that sets it.
type slotProperty struct{ name, kind string }

var slotProperties = []slotProperty{
	{"Background", "color"}, {"TextColor", "color"}, {"BorderColor", "color"}, {"BorderWidth", "number"},
	{"Radius", "number"}, {"PaddingX", "number"}, {"PaddingY", "number"}, {"Gap", "number"},
	{"FontSize", "number"}, {"LineHeight", "number"}, {"FontWeight", "weight"}, {"Opacity", "number"},
	{"Shadow", "shadow"},
}

var fontWeights = []struct {
	name   string
	weight s.Weight
}{{"s.Thin", s.Thin}, {"s.Light", s.Light}, {"s.Regular", s.Regular}, {"s.Medium", s.Medium}, {"s.Semibold", s.Semibold}, {"s.Bold", s.Bold}, {"s.Black", s.Black}}

// tokenColors are the Tokens colours a slot property may name, in
// declaration order.
func tokenColors() []string {
	var out []string
	for _, f := range reflect.VisibleFields(reflect.TypeFor[nui.Tokens]()) {
		if f.Type == colorType {
			out = append(out, f.Name)
		}
	}
	return out
}

// Schema names of the slot editor's values; they are not Go types.
const (
	slotStyleSchema  = "showcase.SlotStyle"
	slotColorSchema  = "showcase.SlotColor"
	slotWeightSchema = "showcase.SlotWeight"
	slotShadowSchema = "showcase.SlotShadow"
)

func slotSchemas(out map[string]ValueSchema) {
	notes := apiNotes()
	var fields []ValueField
	for _, p := range slotProperties {
		typ := map[string]string{"color": slotColorSchema, "number": "float32", "weight": slotWeightSchema, "shadow": slotShadowSchema}[p.kind]
		fields = append(fields, ValueField{Name: p.name, Type: typ, Description: notes["Slots."+p.name]})
	}
	out["nui.Slots"] = ValueSchema{Type: "nui.Slots", Kind: "slots", Item: slotStyleSchema, Sample: map[string]any{}}
	out[slotStyleSchema] = ValueSchema{Type: slotStyleSchema, Kind: "object", Fields: fields, Sample: map[string]any{}}
	out[slotColorSchema] = ValueSchema{Type: slotColorSchema, Kind: "color", Choices: tokenColors(), Sample: "Primary"}
	var weights []string
	for _, w := range fontWeights {
		weights = append(weights, w.name)
	}
	out[slotWeightSchema] = ValueSchema{Type: slotWeightSchema, Kind: "enum", Choices: weights, Sample: "s.Semibold"}
	out[slotShadowSchema] = ValueSchema{Type: slotShadowSchema, Kind: "object", Sample: map[string]any{}, Fields: []ValueField{
		{Name: "X", Type: "float32", Description: notes["Slots.Shadow.X"]},
		{Name: "Y", Type: "float32", Description: notes["Slots.Shadow.Y"]},
		{Name: "Blur", Type: "float32", Description: notes["Slots.Shadow.Blur"]},
		{Name: "Color", Type: slotColorSchema, Description: notes["Slots.Shadow.Color"]},
	}}
	if _, ok := out["float32"]; !ok {
		out["float32"] = ValueSchema{Type: "float32", Kind: "number", Sample: float64(0)}
	}
}

// slotName returns the nui constant of a slot value, such as "nui.Root".
func slotName(slot string) (string, bool) {
	for _, v := range enumValues[reflect.TypeFor[nui.Slot]()] {
		if v.Value.String() == slot {
			return v.Name, true
		}
	}
	return "", false
}

// slotColor is a colour property: a hex colour, or the name of a Tokens
// colour that follows the theme.
type slotColor struct {
	hex, token string
}

func parseSlotColor(spec any, path string) (slotColor, error) {
	str, ok := spec.(string)
	switch {
	case ok && hexColor.MatchString(str):
		return slotColor{hex: str}, nil
	case ok && slices.Contains(tokenColors(), str):
		return slotColor{token: str}, nil
	}
	return slotColor{}, fmt.Errorf("%s: a colour is #rrggbb, #rrggbbaa or a Tokens colour", path)
}

func (c slotColor) code() string {
	if c.token != "" {
		return "t." + c.token
	}
	return "s.Hex(" + strconv.Quote(c.hex) + ")"
}

func (c slotColor) value(t nui.Tokens) s.Color {
	if c.token != "" {
		return reflect.ValueOf(t).FieldByName(c.token).Interface().(s.Color)
	}
	return s.Hex(c.hex)
}

// slotStyle is one slot's properties, in the editor's order.
type slotStyle struct {
	codes  []string
	attrs  []func(nui.Tokens) s.Attr
	tokens bool
}

func parseSlotStyle(spec any, path string) (slotStyle, error) {
	m, ok := spec.(map[string]any)
	if !ok {
		return slotStyle{}, fmt.Errorf("%s: invalid slot style", path)
	}
	for key := range m {
		if !slices.ContainsFunc(slotProperties, func(p slotProperty) bool { return p.name == key }) {
			return slotStyle{}, fmt.Errorf("%s.%s: unknown style property", path, key)
		}
	}
	var out slotStyle
	for _, p := range slotProperties {
		raw, ok := m[p.name]
		if !ok || raw == nil {
			continue
		}
		at := path + "." + p.name
		switch p.kind {
		case "color":
			c, err := parseSlotColor(raw, at)
			if err != nil {
				return slotStyle{}, err
			}
			out.tokens = out.tokens || c.token != ""
			name := p.name
			out.codes = append(out.codes, "s."+name+"("+c.code()+")")
			out.attrs = append(out.attrs, func(t nui.Tokens) s.Attr {
				v := c.value(t)
				switch name {
				case "Background":
					return s.Background(v)
				case "TextColor":
					return s.TextColor(v)
				}
				return s.BorderColor(v)
			})
		case "number":
			n, ok := number(raw)
			if !ok || n < 0 || n > 10000 || (p.name == "Opacity" && n > 1) {
				return slotStyle{}, fmt.Errorf("%s is out of range", at)
			}
			v, name := float32(n), p.name
			out.codes = append(out.codes, "s."+name+"("+strconv.FormatFloat(n, 'f', -1, 64)+")")
			out.attrs = append(out.attrs, func(nui.Tokens) s.Attr {
				switch name {
				case "BorderWidth":
					return s.BorderWidth(v)
				case "Radius":
					return s.Radius(v)
				case "PaddingX":
					return s.PaddingX(v)
				case "PaddingY":
					return s.PaddingY(v)
				case "Gap":
					return s.Gap(v)
				case "FontSize":
					return s.FontSize(v)
				case "LineHeight":
					return s.LineHeight(v)
				}
				return s.Opacity(v)
			})
		case "weight":
			i := slices.IndexFunc(fontWeights, func(w struct {
				name   string
				weight s.Weight
			}) bool {
				return w.name == raw
			})
			if i < 0 {
				return slotStyle{}, fmt.Errorf("%s: unknown weight", at)
			}
			w := fontWeights[i]
			out.codes = append(out.codes, "s.FontWeight("+w.name+")")
			out.attrs = append(out.attrs, func(nui.Tokens) s.Attr { return s.FontWeight(w.weight) })
		case "shadow":
			sm, ok := raw.(map[string]any)
			if !ok {
				return slotStyle{}, fmt.Errorf("%s: invalid shadow", at)
			}
			var x, y, blur float64
			color := slotColor{hex: "#0000001f"}
			var parts []string
			for _, key := range sortedKeys(sm) {
				switch key {
				case "X", "Y", "Blur":
					n, ok := number(sm[key])
					if !ok || n < -1000 || n > 1000 || (key == "Blur" && n < 0) {
						return slotStyle{}, fmt.Errorf("%s.%s is out of range", at, key)
					}
					*map[string]*float64{"X": &x, "Y": &y, "Blur": &blur}[key] = n
				case "Color":
					c, err := parseSlotColor(sm[key], at+".Color")
					if err != nil {
						return slotStyle{}, err
					}
					color = c
				default:
					return slotStyle{}, fmt.Errorf("%s.%s: unknown field", at, key)
				}
			}
			for _, f := range []struct {
				name string
				v    float64
			}{{"X", x}, {"Y", y}, {"Blur", blur}} {
				if f.v != 0 {
					parts = append(parts, f.name+": "+strconv.FormatFloat(f.v, 'f', -1, 64))
				}
			}
			parts = append(parts, "Color: "+color.code())
			out.tokens = out.tokens || color.token != ""
			out.codes = append(out.codes, "s.Shadow(s.BoxShadow{"+strings.Join(parts, ", ")+"})")
			out.attrs = append(out.attrs, func(t nui.Tokens) s.Attr {
				return s.Shadow(s.BoxShadow{X: float32(x), Y: float32(y), Blur: float32(blur), Color: color.value(t)})
			})
		}
	}
	return out, nil
}

func (st slotStyle) code() string {
	attr := st.codes[0]
	if len(st.codes) > 1 {
		attr = "s.Of(" + strings.Join(st.codes, ", ") + ")"
	}
	if st.tokens {
		return "theme.Style(func(t nui.Tokens) s.Attr { return " + attr + " })"
	}
	return attr
}

func (st slotStyle) attr(t nui.Tokens) s.Attr {
	attrs := make([]s.Attr, len(st.attrs))
	for i, fn := range st.attrs {
		attrs[i] = fn(t)
	}
	return s.Of(attrs...)
}

// slotsValue converts the slot editor's value, slot name to style
// properties, to nui.Slots and to Go code. A slot with no property is left
// out, and Slots with none is nil.
func slotsValue(spec any, path string, runtime *Runtime, source *valueSource) (reflect.Value, string, error) {
	zero := reflect.Zero(slotsType)
	m, ok := spec.(map[string]any)
	if !ok || len(m) > 100 {
		return zero, "", fmt.Errorf("%s: invalid nui.Slots", path)
	}
	slots := nui.Slots{}
	var codes []string
	for _, v := range enumValues[reflect.TypeFor[nui.Slot]()] {
		slot := v.Value.String()
		raw, ok := m[slot]
		if !ok {
			continue
		}
		st, err := parseSlotStyle(raw, path+"."+slot)
		if err != nil {
			return zero, "", err
		}
		if len(st.codes) == 0 {
			continue
		}
		if st.tokens && runtime != nil {
			slots[nui.Slot(slot)] = runtime.theme.Style(st.attr)
		} else {
			slots[nui.Slot(slot)] = st.attr(nui.Light())
		}
		if st.tokens && source != nil {
			source.theme = true
		}
		codes = append(codes, v.Name+": "+st.code())
	}
	for key := range m {
		if _, ok := slotName(key); !ok {
			return zero, "", fmt.Errorf("%s.%s: unknown slot", path, key)
		}
	}
	if len(slots) == 0 {
		return zero, "nil", nil
	}
	return reflect.ValueOf(slots), "nui.Slots{" + strings.Join(codes, ", ") + "}", nil
}

// validateSlots rejects slots the component does not have.
func validateSlots(spec any, allowed []string, path string) error {
	m, _ := spec.(map[string]any)
	for key := range m {
		if len(allowed) > 0 && !slices.Contains(allowed, key) {
			return fmt.Errorf("%s.%s: the component has no such slot", path, key)
		}
	}
	return nil
}

// SlotsOf returns the slots the editor offers for an Options type, such as
// "ButtonOptions".
func SlotsOf(options string) []string { return slices.Clone(slotsOf(options, "")) }
