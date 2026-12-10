package showcase

//go:generate go run ../cmd/genshowcase -root ../..

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

type enumValue struct {
	Name  string
	Value reflect.Value
}

// ValueSchema describes a public Go value for the All fields editors.
type ValueSchema struct {
	Type      string       `json:"type"`
	Kind      string       `json:"kind"`
	Item      string       `json:"item,omitempty"`
	Fields    []ValueField `json:"fields,omitempty"`
	Choices   []string     `json:"choices,omitempty"`
	Length    int          `json:"length,omitempty"`
	Sample    any          `json:"sample"`
	Returns   []string     `json:"returns,omitempty"`
	Arguments []string     `json:"arguments,omitempty"`
}

type ValueField struct {
	Name        string          `json:"name"`
	Type        string          `json:"type"`
	Description Text            `json:"description"`
	Control     string          `json:"control,omitempty"`
	Choices     []string        `json:"choices,omitempty"`
	Hint        *Text           `json:"hint,omitempty"`
	When        *FieldCondition `json:"when,omitempty"`
	Slots       []string        `json:"slots,omitempty"`
}

type FieldCondition struct {
	Field string `json:"field"`
	Value string `json:"value"`
	Label Text   `json:"label"`
}

// Binding is a value All fields edits: an Options literal a template passes
// to one of its components, a collection its Data makes, or the example's
// AppConfig or Tokens.
type Binding struct {
	ID       string       `json:"id"`
	Name     string       `json:"name"`
	Type     string       `json:"type"`
	Fields   []ValueField `json:"fields,omitempty"`
	Defaults any          `json:"defaults"`
	typ      reflect.Type
	literal  *ast.CompositeLit
	// component is the component a ComponentTheme literal is given for.
	component string
	// within is the call a value-only literal is an argument of.
	within *ast.CallExpr
	// reads are where a function given to a component reads the list
	// literal, held in a variable, as the list it returns.
	reads []*ast.Ident
	data  bool
}

const (
	nuiPackagePath   = "github.com/josexy/nuxt-ui-go/ui"
	stylePackagePath = "github.com/egoist/mygo/style"
	mygoUIPath       = "github.com/egoist/mygo/ui"
	// reactivePath is where ui.Signal, an alias, is declared.
	reactivePath = "github.com/egoist/mygo/internal/reactive"
)

func goType(t reflect.Type) string {
	names := strings.NewReplacer(nuiPackagePath+".", "nui.", mygoUIPath+".", "ui.", stylePackagePath+".", "s.")
	switch t.PkgPath() {
	case reactivePath:
		// ui.Signal names MyGo's internal reactive.Signal.
		return "ui." + names.Replace(t.Name())
	case mygoUIPath:
		return "ui." + names.Replace(t.Name())
	case nuiPackagePath:
		// Keep the editor ID and copyable code of the string alias.
		if t.Name() == "KeyedTableOptions[string]" {
			return "nui.TableOptions"
		}
		return "nui." + names.Replace(t.Name())
	case stylePackagePath:
		return "s." + t.Name()
	}
	if t.Name() != "" {
		return t.String()
	}
	switch t.Kind() {
	case reflect.Pointer:
		return "*" + goType(t.Elem())
	case reflect.Slice:
		return "[]" + goType(t.Elem())
	case reflect.Array:
		return fmt.Sprintf("[%d]%s", t.Len(), goType(t.Elem()))
	case reflect.Map:
		return "map[" + goType(t.Key()) + "]" + goType(t.Elem())
	case reflect.Func:
		var in, out []string
		for i := range t.Ins() {
			in = append(in, goType(i))
		}
		for o := range t.Outs() {
			out = append(out, goType(o))
		}
		result := "func(" + strings.Join(in, ", ") + ")"
		if len(out) == 1 {
			result += " " + out[0]
		} else if len(out) > 1 {
			result += " (" + strings.Join(out, ", ") + ")"
		}
		return result
	}
	return t.String()
}

func optional(t reflect.Type) bool {
	return t.Kind() == reflect.Struct && strings.HasPrefix(t.Name(), "Optional[") && t.PkgPath() == nuiPackagePath
}

func publicFields(t reflect.Type) []reflect.StructField {
	var result []reflect.StructField
	if t.Kind() != reflect.Struct {
		return result
	}
	for _, field := range reflect.VisibleFields(t) {
		if field.IsExported() && !field.Anonymous {
			result = append(result, field)
		}
	}
	return result
}

func fieldSchemas(t reflect.Type) []ValueField {
	notes := APINotes()
	name := strings.TrimPrefix(goType(t), "nui.")
	var fields []ValueField
	for _, field := range publicFields(t) {
		choices := enumNames(field.Type, t.Name(), field.Name)
		if field.Name == "FilterFields" {
			choices = []string{"label", "description", "value"}
			if t.Name() == "SelectMenuOptions" || t.Name() == "ListboxOptions" {
				choices = append(choices, "id", "group")
			} else if t.Name() == "MenuOptions" || t.Name() == "MenuContentOptions" {
				choices = []string{"label", "description", "id", "shortcut"}
			} else if t.Name() == "CommandPaletteOptions" {
				choices = []string{"label", "description", "suffix", "keywords"}
			}
		}
		if field.Type.Kind() == reflect.Func {
			choices = fieldFunctionModes(field.Type, field.Name)
		}
		description := notes[field.Name]
		owner, _, _ := strings.Cut(strings.TrimPrefix(goType(t), "nui."), "[")
		if specific, ok := notes[owner+"."+field.Name]; ok {
			description = specific
		}
		editor := ValueField{Name: field.Name, Type: goType(field.Type), Description: description, Choices: choices}
		if field.Type == slotsType {
			editor.Slots = slotsOf(name, "")
		}
		if name == "CalendarOptions" {
			switch field.Name {
			case "MaximumDays", "FixedDate", "AllowNonContiguousRanges", "IsDateHighlightable":
				editor.When = &FieldCondition{Field: "Range", Value: "true", Label: Text{ZH: "仅范围选择", EN: "Range selection only"}}
			case "ViewControlOptions":
				editor.Hint = &Text{ZH: "开启 ViewControl 时显示", EN: "Shown when ViewControl is enabled"}
			case "YearsPerPage", "IsYearDisabled", "IsYearUnavailable":
				editor.Hint = &Text{ZH: "用于年份视图", EN: "Used in year view"}
			case "IsMonthDisabled", "IsMonthUnavailable":
				editor.Hint = &Text{ZH: "用于月份视图", EN: "Used in month view"}
			}
		}
		if name == "TextareaOptions" {
			switch field.Name {
			case "Password":
				editor.Hint = &Text{ZH: "多行输入不支持", EN: "Not used in multiline input"}
			case "OnSubmit":
				editor.Hint = &Text{ZH: "Enter 键用于换行", EN: "Enter inserts a newline"}
			case "MaxRows":
				editor.Hint = &Text{ZH: "开启 AutoResize 时生效", EN: "Requires AutoResize=true"}
			}
		}
		if name == "InputDateOptions" || name == "InputTimeOptions" {
			switch field.Name {
			case "Placeholder", "Password", "MaxLength":
				editor.Hint = &Text{ZH: "分段输入不支持", EN: "Not used by segmented input"}
			}
		}
		if name == "InputDateOptions" {
			switch field.Name {
			case "OnRangeChange", "SeparatorIcon", "BuildSeparator":
				editor.Hint = &Text{ZH: "仅 InputDateRange 生效", EN: "InputDateRange only"}
			case "OnValueChange":
				editor.Hint = &Text{ZH: "仅 InputDate 生效；日期范围请用 OnRangeChange", EN: "InputDate only; use OnRangeChange for ranges"}
			}
		}
		if name == "InputTimeOptions" && field.Name == "Seconds" {
			editor.Hint = &Text{ZH: "未设置 Granularity 时生效", EN: "Applies when Granularity is unset"}
		}
		if name == "PopoverOptions" {
			switch field.Name {
			case "Label":
				editor.Hint = &Text{ZH: "无障碍名称", EN: "Accessible name"}
			case "OpenDelay", "CloseDelay":
				editor.When = &FieldCondition{Field: "Mode", Value: "nui.PopoverHover", Label: Text{ZH: "仅悬停模式", EN: "Hover mode only"}}
			}
		}
		if name == "TooltipOptions" {
			switch field.Name {
			case "DelayDuration":
				editor.Hint = &Text{ZH: "单位为毫秒，0 表示立即显示", EN: "In milliseconds; 0 shows immediately"}
			}
		}
		if name == "ModalOptions" || name == "SlideoverOptions" {
			switch field.Name {
			case "Close", "CloseIcon", "CloseLabel":
				editor.Hint = &Text{ZH: "开启 CloseButton 时生效", EN: "Applies when CloseButton is enabled"}
			case "OnClosePrevent":
				editor.When = &FieldCondition{Field: "Dismissible", Value: "false", Label: Text{ZH: "仅禁止关闭时", EN: "When dismissal is blocked"}}
			}
		}
		if name == "SlideoverOptions" {
			switch field.Name {
			case "Width", "MaxHeight", "Fullscreen":
				editor.Hint = &Text{ZH: "不生效；Slideover 请用 Side / Extent / Inset 控制布局", EN: "Unused by Slideover; use Side / Extent / Inset instead"}
			}
		}
		if name == "ToastOptions" {
			switch field.Name {
			case "Avatar":
				editor.Hint = &Text{ZH: "优先于 Icon 显示", EN: "Overrides Icon"}
			case "CloseOptions", "CloseIcon":
				editor.Hint = &Text{ZH: "开启 Close 时生效", EN: "Applies when Close is enabled"}
			case "ProgressOptions":
				editor.Hint = &Text{ZH: "开启 Progress 且自动关闭时生效", EN: "Applies when Progress is on with auto-dismiss"}
			}
		}
		if name == "ToastViewportOptions" {
			switch field.Name {
			case "Limit":
				editor.Hint = &Text{ZH: "MyGo 最多同时显示 3 条通知", EN: "MyGo displays at most 3 notices at once"}
			}
		}
		if name == "MenuOptions" || name == "MenuContentOptions" {
			switch field.Name {
			case "FilterFields", "IgnoreFilter", "FilterInput", "SearchTerm", "OnSearchTermChange":
				editor.Hint = &Text{ZH: "开启 Filter 时生效", EN: "Requires Filter=true"}
			}
		}
		if name == "SelectMenuOptions" {
			switch field.Name {
			case "Filter":
				editor.Hint = &Text{ZH: "不生效；请用 SearchInput 控制搜索框", EN: "Unused; use SearchInput for the popup search box"}
			case "FilterInput", "FocusSearch", "SearchPlaceholder":
				editor.Hint = &Text{ZH: "开启 SearchInput 时生效", EN: "Applies when SearchInput is enabled"}
			case "ClearIcon", "ClearOptions", "ResetModelValueOnClear", "OnClear":
				editor.Hint = &Text{ZH: "开启 Clearable 且有选中项时生效", EN: "Applies when Clearable is on with a selection"}
			case "Orientation", "ItemWidth", "SelectionBehavior":
				editor.Hint = &Text{ZH: "原生扩展；单选模式下直接替换选中项", EN: "Native extension; single-select replaces selection"}
			}
		}
		if name == "ListboxOptions" && field.Name == "FilterInput" {
			editor.Hint = &Text{ZH: "需同时开启 Filter，单独设置不会显示筛选框", EN: "Requires Filter=true; does not show the box on its own"}
		}
		if name == "DrawerOptions" {
			switch field.Name {
			case "Width", "MaxHeight", "Fullscreen":
				editor.Hint = &Text{ZH: "不生效；宽度随窗口，高度由 SnapPoints / Snap 控制", EN: "Unused; width fits window, height uses SnapPoints / Snap"}
			}
		}
		if name == "ChartOptions" {
			switch field.Name {
			case "Thickness", "DonutInnerRadius":
				editor.When = &FieldCondition{Field: "Kind", Value: "nui.ChartDonut", Label: Text{ZH: "仅圆环图", EN: "Donut only"}}
			case "Points":
				editor.When = &FieldCondition{Field: "Kind", Value: "nui.ChartLine", Label: Text{ZH: "仅折线图", EN: "Line only"}}
			case "Stack":
				editor.Hint = &Text{ZH: "仅柱状图和面积图生效", EN: "Bar and area charts only"}
			case "Curve":
				editor.Hint = &Text{ZH: "仅折线图和面积图生效", EN: "Line and area charts only"}
			case "TooltipOptions":
				editor.Hint = &Text{ZH: "开启 Tooltip 时生效（原生文本提示）", EN: "Applies when Tooltip is enabled (native text)"}
			}
		}
		if name == "CarouselOptions" {
			switch field.Name {
			case "Prev", "Next", "PrevIcon", "NextIcon":
				editor.When = &FieldCondition{Field: "Arrows", Value: "true", Label: Text{ZH: "显示箭头时生效", EN: "When arrows are enabled"}}
			case "Active":
				editor.Hint = &Text{ZH: "仅控制自动播放，不影响手动切换", EN: "Controls autoplay only; manual controls stay active"}
			case "StopOnInteraction":
				editor.Hint = &Text{ZH: "Autoplay > 0 时生效，默认 true", EN: "Applies when Autoplay > 0; defaults to true"}
			}
		}
		if name == "FileUploadOptions" {
			switch field.Name {
			case "Position":
				editor.Hint = &Text{ZH: "仅 UploadArea / UploadList 生效；网格和按钮模式列表始终在外", EN: "UploadArea / UploadList only; grid and button keep list outside"}
			case "FileImage":
				editor.Hint = &Text{ZH: "显示自定义 Avatar，组件不会读取文件内容生成缩略图", EN: "Shows a custom Avatar; does not read files for thumbnails"}
			case "Dialog":
				editor.Hint = &Text{ZH: "仅控制文件选择框；队列上限请用 Rules.MaxFiles", EN: "Native picker only; use Rules.MaxFiles to limit total files"}
			}
		}
		if name == "NavigationOptions" {
			switch field.Name {
			case "Compact", "Single", "Collapsible", "OnExpandedChange":
				editor.When = &FieldCondition{Field: "Vertical", Value: "true", Label: Text{ZH: "仅纵向导航", EN: "Vertical navigation only"}}
			case "Popover", "PopoverOptions", "PopupPlacement":
				editor.Hint = &Text{ZH: "用于收起后的纵向导航弹层", EN: "For collapsed vertical navigation popovers"}
			case "Tooltip", "TooltipOptions":
				editor.Hint = &Text{ZH: "收起后的纵向导航用此开关；横向提示请在单项设置 Tooltip", EN: "Global switch for collapsed vertical mode; set item Tooltip for horizontal"}
			}
		}
		if name == "NavigationItem" && !slices.Contains([]string{"ID", "Label", "Icon", "Disabled", "Active", "OnSelect", "Slots"}, field.Name) {
			editor.Hint = &Text{ZH: "仅用于 NavigationMenu，FooterColumns 不使用", EN: "NavigationMenu only; unused by FooterColumns"}
		}
		if name == "NavigationItem" && field.Name == "Slots" {
			editor.Hint = &Text{ZH: "FooterColumns 仅用 Item、ItemLeadingSlot、ItemLabelSlot，其余用于 NavigationMenu", EN: "FooterColumns uses Item, ItemLeadingSlot, and ItemLabelSlot; others are for NavigationMenu"}
		}
		if name == "InputMenuOptions" {
			switch field.Name {
			case "Multiple", "SelectedIcon", "ResetSearchTermOnSelect", "ResetModelValueOnClear":
				editor.When = &FieldCondition{Field: "Mode", Value: "nui.InputMenuCombobox", Label: Text{ZH: "仅组合框模式", EN: "Combobox only"}}
			case "DeleteIcon", "OnValuesChange":
				editor.Hint = &Text{ZH: "仅多选组合框生效", EN: "Multi-select combobox only"}
			case "AllowCustom":
				editor.Hint = &Text{ZH: "Autocomplete 模式默认允许提交自由文本", EN: "Autocomplete always allows free text"}
			case "OnSubmit":
				editor.Hint = &Text{ZH: "仅开启 AllowCustom 或 Autocomplete 且未选中候选项时触发", EN: "Fires in AllowCustom or Autocomplete when no suggestion is active"}
			}
		}
		fields = append(fields, editor)
	}
	return fields
}

func componentFields(t reflect.Type, component string) []ValueField {
	fields := fieldSchemas(t)
	name := strings.TrimPrefix(goType(t), "nui.")
	if name == "ToggleGroupOptions" {
		for i := range fields {
			if fields[i].Name == "PreventDeselect" {
				fields[i].Hint = &Text{ZH: "仅单选生效；原生扩展", EN: "Single selection only; native extension"}
				if component == "ToggleGroupMultiple" {
					fields[i].Hint = &Text{ZH: "多选不生效", EN: "Not used for multiple selection"}
				}
			}
		}
	}
	if component == "ContextMenu" && name == "MenuOptions" {
		for i := range fields {
			if slices.Contains([]string{"Filter", "FilterFields", "IgnoreFilter", "SearchTerm", "FilterInput", "OnSearchTermChange"}, fields[i].Name) {
				fields[i].Hint = &Text{ZH: "原生扩展；Nuxt ContextMenu 无筛选框", EN: "Native extension; Nuxt ContextMenu has no filter input"}
			}
			switch fields[i].Name {
			case "Disabled":
				fields[i].Description = Text{ZH: "禁用并关闭右键菜单，保留目标元素自身的点击、输入和焦点。", EN: "Disables and closes the context menu while keeping the target's click, input, and focus."}
			case "Placement", "Offset":
				fields[i].Hint = &Text{ZH: "原生扩展；根菜单默认 RightStart、2 DIP", EN: "Native extension; root defaults to RightStart and 2 DIP"}
			}
		}
	}
	owner := ""
	switch {
	case (component == "Checkbox" || component == "CheckboxTri") && (name == "CheckboxOptions" || name == "CheckboxTriOptions"):
		owner = "CheckboxOptions"
	case component == "Switch" && name == "SwitchOptions":
		owner = "SwitchOptions"
	case component == "CheckboxGroup" && name == "CheckboxGroupOptions":
		owner = "CheckboxGroupOptions"
	case component == "RadioGroup" && name == "RadioGroupOptions":
		owner = "RadioGroupOptions"
	}
	if owner == "" {
		return fields
	}
	notes := APINotes()
	for i := range fields {
		field := &fields[i]
		if description, ok := notes[owner+"."+field.Name]; ok {
			field.Description = description
		}
		switch {
		case owner == "CheckboxOptions" && slices.Contains([]string{"Loading", "LoadingIcon", "UncheckedIcon"}, field.Name), owner == "RadioGroupOptions" && field.Name == "Max":
			field.Hint = &Text{ZH: "不生效", EN: "Not used"}
		case owner == "CheckboxOptions" && field.Name == "Variant":
			field.Hint = &Text{ZH: "ChoiceTable 为原生扩展", EN: "ChoiceTable is a native extension"}
		case owner == "SwitchOptions" && (field.Name == "Variant" || field.Name == "Indicator"):
			field.Hint = &Text{ZH: "原生扩展", EN: "Native extension"}
		}
	}
	return fields
}

func enumNames(t reflect.Type, owner, field string) []string {
	if goType(t) == "nui.Side" && owner == "SidebarOptions" {
		return []string{"nui.SideLeft", "nui.SideRight"}
	}
	var values []string
	for _, v := range enumValues[t] {
		values = append(values, v.Name)
	}
	if goType(t) == "nui.Variant" {
		var allowed []string
		switch owner {
		case "NavigationOptions":
			allowed = []string{"nui.VariantDefault", "nui.Soft", "nui.LinkVariant"}
		case "InputOptions", "TextareaOptions", "SelectOptions", "InputMenuOptions", "InputNumberOptions", "InputTagsOptions", "PinInputOptions", "SelectMenuOptions", "InputDateOptions", "InputTimeOptions":
			allowed = []string{"nui.VariantDefault", "nui.Outline", "nui.Soft", "nui.Subtle", "nui.Ghost", "nui.None"}
		case "BadgeOptions", "AlertOptions", "CardOptions", "KbdOptions", "CalendarOptions":
			allowed = []string{"nui.VariantDefault", "nui.Solid", "nui.Outline", "nui.Soft", "nui.Subtle"}
		case "EmptyOptions":
			allowed = []string{"nui.VariantDefault", "nui.Solid", "nui.Outline", "nui.Soft", "nui.Subtle", "nui.None"}
		case "ButtonOptions", "ToggleButtonOptions", "ToggleGroupOptions", "ToggleGroupItem[string]", "ComponentTheme", "PaginationOptions":
			allowed = []string{"nui.VariantDefault", "nui.Solid", "nui.Outline", "nui.Soft", "nui.Subtle", "nui.Ghost", "nui.LinkVariant"}
		}
		if len(allowed) > 0 && (field == "Variant" || field == "ActiveVariant") {
			values = allowed
		}
	}
	return values
}

// Schemas describes every value an All fields editor may show: exported
// configuration values by reflection, and icons, images, colours, callbacks
// and part slots by their dedicated editors.
func Schemas() map[string]ValueSchema {
	out := map[string]ValueSchema{}
	var visit func(reflect.Type)
	visit = func(t reflect.Type) {
		name := goType(t)
		if _, ok := out[name]; ok {
			return
		}
		sc := ValueSchema{Type: name, Kind: "object", Sample: map[string]any{}}
		out[name] = sc
		switch {
		case t == windowType:
			sc.Kind = "window"
			sc.Sample = "current"
		case t == colorType:
			sc.Kind = "color"
			sc.Sample = "#22c55e"
		case t == slotsType:
			slotSchemas(out)
			return
		case t == stringSignalType:
			// An option lending a signal edits its value; none is nil.
			sc.Kind = "pointer"
			sc.Item = "string"
			sc.Sample = nil
			visit(reflect.TypeFor[string]())
		case bindings[t].code != "":
			// The app's signal or set, which no editor writes: lent, or
			// none for the component's own.
			sc.Kind = "binding"
			sc.Sample = "app"
		case t == reflect.TypeFor[*ui.SVG]():
			sc.Kind = "icon"
			sc.Choices = iconNames()
			sc.Sample = "check"
		case t == reflect.TypeFor[*ui.Bitmap]():
			sc.Kind = "image"
			sc.Sample = nil
		case t == reflect.TypeFor[time.Duration]():
			sc.Kind = "duration"
			sc.Sample = float64(150)
		case t == reflect.TypeFor[ui.Modifiers]():
			sc.Kind = "flags"
			sc.Choices = []string{"ui.Ctrl", "ui.Shift", "ui.Alt", "ui.Super"}
			sc.Sample = []any{}
		case optional(t):
			sc.Kind = "optional"
			sc.Item = goType(t.Field(0).Type)
			sc.Sample = nil
			visit(t.Field(0).Type)
		case len(enumValues[t]) > 0:
			sc.Kind = "enum"
			sc.Choices = enumNames(t, "", "")
			sc.Sample = sc.Choices[0]
		default:
			switch t.Kind() {
			case reflect.String:
				sc.Kind = "text"
				sc.Sample = ""
			case reflect.Bool:
				sc.Kind = "boolean"
				sc.Sample = false
			case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
				sc.Kind = "integer"
				sc.Sample = float64(0)
			case reflect.Float32, reflect.Float64:
				sc.Kind = "number"
				sc.Sample = float64(0)
			case reflect.Struct:
				sc.Fields = fieldSchemas(t)
				for _, field := range publicFields(t) {
					visit(field.Type)
				}
			case reflect.Pointer:
				sc.Kind = "pointer"
				sc.Item = goType(t.Elem())
				sc.Sample = nil
				visit(t.Elem())
			case reflect.Array, reflect.Slice:
				sc.Kind = "array"
				sc.Item = goType(t.Elem())
				sc.Sample = []any{}
				if t.Kind() == reflect.Array {
					sc.Length = t.Len()
				}
				visit(t.Elem())
			case reflect.Map:
				sc.Kind = "map"
				sc.Item = goType(t.Elem())
				for _, v := range enumValues[t.Key()] {
					sc.Choices = append(sc.Choices, fmt.Sprint(v.Value.Interface()))
				}
				visit(t.Elem())
			case reflect.Func:
				sc.Kind = "function"
				sc.Choices = functionModes(t)
				sc.Sample = map[string]any{"mode": sc.Choices[0], "text": "Example"}
				for in := range t.Ins() {
					sc.Arguments = append(sc.Arguments, goType(in))
				}
				for o := range t.Outs() {
					if o != elementType {
						visit(o)
						sc.Returns = append(sc.Returns, goType(o))
					}
				}
			case reflect.Interface:
				sc.Kind = "text"
				sc.Sample = ""
			default:
				panic("missing field editor for " + name)
			}
		}
		out[name] = sc
	}
	for _, typ := range optionTypes {
		visit(typ)
		visit(reflect.SliceOf(typ))
	}
	return out
}

func expressionType(expr ast.Expr) reflect.Type {
	if nodeText(expr) == "string" {
		return reflect.TypeFor[string]()
	}
	if typ := optionTypes[nodeText(expr)]; typ != nil {
		return typ
	}
	if a, ok := expr.(*ast.ArrayType); ok && a.Len == nil {
		if typ := expressionType(a.Elt); typ != nil {
			return reflect.SliceOf(typ)
		}
	}
	return nil
}

// literalField returns the expression lit gives the field name, looking into
// embedded struct literals for promoted fields.
func literalField(lit *ast.CompositeLit, typ reflect.Type, name string) ast.Expr {
	if lit == nil || typ.Kind() != reflect.Struct {
		return nil
	}
	for _, e := range lit.Elts {
		if kv, ok := e.(*ast.KeyValueExpr); ok {
			if key, ok := kv.Key.(*ast.Ident); ok {
				if key.Name == name {
					return kv.Value
				}
				if field, ok := typ.FieldByName(key.Name); ok && field.Anonymous {
					if nested, ok := kv.Value.(*ast.CompositeLit); ok {
						if found := literalField(nested, field.Type, name); found != nil {
							return found
						}
					}
				}
			}
		}
	}
	return nil
}

// placeholderIn returns the one quick parameter expr uses, or "".
func placeholderIn(expr ast.Expr) string {
	if expr == nil {
		return ""
	}
	key, count := "", 0
	ast.Inspect(expr, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && strings.HasPrefix(id.Name, placeholderPrefix) {
			key = strings.TrimPrefix(id.Name, placeholderPrefix)
			count++
		}
		return true
	})
	if count == 1 {
		return key
	}
	return ""
}

// literalDefaults is the JSON form of the value expr gives a field of typ,
// with each placeholder at its quick parameter's default, for the editors to
// show what an unedited field holds. It is nil where it cannot tell.
func (d Demo) literalDefaults(expr ast.Expr, typ reflect.Type) any {
	if expr == nil {
		return nil
	}
	if id, ok := expr.(*ast.Ident); ok && strings.HasPrefix(id.Name, placeholderPrefix) {
		key := strings.TrimPrefix(id.Name, placeholderPrefix)
		for _, c := range d.Controls {
			if c.Key != key {
				continue
			}
			if len(c.Choices) > 0 {
				for _, choice := range c.Choices {
					if choice.Value == fmt.Sprint(c.Default) {
						if e, err := parseExpr(choice.Go); err == nil {
							return d.literalDefaults(e, typ)
						}
					}
				}
				return nil
			}
			if optional(typ) && c.Default != nil {
				return c.Default
			}
			return c.Default
		}
		return nil
	}
	if lit, ok := expr.(*ast.BasicLit); ok {
		if lit.Kind == token.STRING {
			str, _ := strconv.Unquote(lit.Value)
			return str
		}
		n, err := strconv.ParseFloat(lit.Value, 64)
		if err == nil {
			return n
		}
	}
	if id, ok := expr.(*ast.Ident); ok {
		switch id.Name {
		case "true":
			return true
		case "false":
			return false
		}
		return nil
	}
	if sel, ok := expr.(*ast.SelectorExpr); ok {
		for _, entry := range enumValues[typ] {
			if entry.Name == nodeText(sel) {
				return entry.Name
			}
		}
		return nil
	}
	if unary, ok := expr.(*ast.UnaryExpr); ok && unary.Op == token.AND && typ.Kind() == reflect.Pointer {
		return d.literalDefaults(unary.X, typ.Elem())
	}
	if call, ok := expr.(*ast.CallExpr); ok {
		name := nodeText(call.Fun)
		if optional(typ) && name == "nui.Set" && len(call.Args) == 1 {
			return d.literalDefaults(call.Args[0], typ.Field(0).Type)
		}
		if name == "cmp.Or" && len(call.Args) > 0 {
			for _, arg := range call.Args {
				v := d.literalDefaults(arg, typ)
				if v != nil && v != "" && v != false && v != float64(0) {
					return v
				}
			}
			return nil
		}
		if len(call.Args) == 1 && (name == "float32" || name == "float64" || name == "int") {
			return d.literalDefaults(call.Args[0], typ)
		}
		if typ == colorType && name == "s.Hex" && len(call.Args) == 1 {
			return d.literalDefaults(call.Args[0], reflect.TypeFor[string]())
		}
		if strings.HasPrefix(name, "lucide.") {
			for _, icon := range iconNames() {
				if iconFunction(icon) == name+"()" {
					return icon
				}
			}
		}
	}
	if lit, ok := expr.(*ast.CompositeLit); ok {
		if optional(typ) {
			return nil
		}
		if typ.Kind() == reflect.Struct {
			out := map[string]any{}
			for _, field := range publicFields(typ) {
				if e := literalField(lit, typ, field.Name); e != nil {
					out[field.Name] = d.literalDefaults(e, field.Type)
				}
			}
			return out
		}
		if typ.Kind() == reflect.Slice || typ.Kind() == reflect.Array {
			out := []any{}
			for _, e := range lit.Elts {
				out = append(out, d.literalDefaults(e, typ.Elem()))
			}
			return out
		}
	}
	if _, ok := expr.(*ast.FuncLit); ok {
		return map[string]any{"mode": "example"}
	}
	return nil
}

func cloneJSON(value any) any {
	b, _ := json.Marshal(value)
	var out any
	_ = json.Unmarshal(b, &out)
	return out
}
