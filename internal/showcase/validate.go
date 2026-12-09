package showcase

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
)

// Reject unsupported enum combinations before a component can panic. More
// specific numeric rules belong here instead of silently changing user input.
func validateFields(t reflect.Type, spec any, path string) error {
	if spec == nil || t == slotsType {
		return nil // the slot editor's values are checked as they are read
	}
	if optional(t) {
		return validateFields(t.Field(0).Type, spec, path)
	}
	if t.Kind() == reflect.Struct {
		if m, ok := spec.(map[string]any); ok {
			for _, key := range sortedKeys(m) {
				field, ok := t.FieldByName(key)
				if !ok || !field.IsExported() || field.Anonymous {
					return fmt.Errorf("%s.%s: unknown field", path, key)
				}
				raw := m[key]
				if key == "FilterFields" {
					if items, ok := raw.([]any); ok {
						allowed := []string{"label", "description", "value"}
						if t.Name() == "SelectMenuOptions" || t.Name() == "ListboxOptions" {
							allowed = append(allowed, "id", "group")
						} else if t.Name() == "MenuOptions" || t.Name() == "MenuContentOptions" {
							allowed = []string{"label", "description", "id", "shortcut"}
						} else if t.Name() == "CommandPaletteOptions" {
							allowed = []string{"label", "description", "suffix", "keywords"}
						}
						for _, item := range items {
							v, ok := item.(string)
							if !ok || !slices.Contains(allowed, v) {
								return fmt.Errorf("%s.%s: unsupported filter field", path, key)
							}
						}
					}
				}
				if goType(field.Type) == "nui.Variant" && raw != nil {
					v, ok := raw.(string)
					if !ok || !slices.Contains(enumNames(field.Type, t.Name(), key), v) {
						return fmt.Errorf("%s.%s: unsupported variant", path, key)
					}
				}
				if n, ok := number(raw); ok {
					if t.Name() == "DrawerOptions" && (key == "DismissDistance" || key == "DismissVelocity") && n < 0 {
						return fmt.Errorf("%s.%s must be non-negative", path, key)
					}
					if key == "SearchDelay" && t.Name() == "CommandPaletteOptions" && n < 0 {
						return fmt.Errorf("%s.SearchDelay must be non-negative", path)
					}
					if slices.Contains([]string{"Width", "Height", "MinWidth", "MaxWidth", "MinHeight", "MaxHeight", "Gap", "Padding", "PaddingX", "PaddingY", "Radius", "BorderWidth", "FontSize", "LineHeight", "ThumbSize", "IconSize", "Step", "Duration", "Delay", "Interval", "MaxFiles", "MaxSize", "MaxLength", "Length", "Count", "Rows", "Columns", "PageSize", "VisibleCount", "Overscan"}, key) && n < 0 {
						return fmt.Errorf("%s.%s must be non-negative", path, key)
					}
					if (key == "Opacity" && (n < 0 || n > 1)) || (key == "Length" && t.Name() == "PinInputOptions" && n > 32) || (key == "Max" && t.Name() == "InputRatingOptions" && n > 20) {
						return fmt.Errorf("%s.%s is out of range", path, key)
					}
				}
				if err := validateFields(field.Type, raw, path+"."+key); err != nil {
					return err
				}
			}
		}
	}
	if t.Kind() == reflect.Array || t.Kind() == reflect.Slice {
		if items, ok := spec.([]any); ok {
			for i, v := range items {
				if err := validateFields(t.Elem(), v, fmt.Sprintf("%s[%d]", path, i)); err != nil {
					return err
				}
			}
		}
	}
	if t.Kind() == reflect.Map {
		if m, ok := spec.(map[string]any); ok {
			for key, v := range m {
				if err := validateFields(t.Elem(), v, path+"."+key); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func mergePatch(base, patch any) any {
	m, ok := patch.(map[string]any)
	if !ok {
		return patch
	}
	result := map[string]any{}
	if defaults, ok := base.(map[string]any); ok {
		maps.Copy(result, defaults)
	}
	for k, v := range m {
		result[k] = mergePatch(result[k], v)
	}
	return result
}

func validateResolved(t reflect.Type, spec any, path string) error {
	if spec == nil || t == slotsType {
		return nil
	}
	if optional(t) {
		return validateResolved(t.Field(0).Type, spec, path)
	}
	if t.Kind() == reflect.Struct {
		m, ok := spec.(map[string]any)
		if !ok {
			return nil
		}
		num := func(key string, fallback float64) float64 {
			if n, ok := number(m[key]); ok {
				return n
			}
			return fallback
		}
		switch t.Name() {
		case "ToggleButtonOptions", "ToggleGroupItem[string]":
			label, _ := m["Label"].(string)
			accessible, _ := m["AccessibleLabel"].(string)
			if label == "" && accessible == "" {
				return fmt.Errorf("%s.AccessibleLabel is required for an icon-only toggle", path)
			}
		case "DateStep", "TimeStep":
			for key := range m {
				if num(key, 0) < 0 {
					return fmt.Errorf("%s.%s must be non-negative", path, key)
				}
			}
		case "ColorPickerOptions":
			if num("Throttle", 50) < 0 {
				return fmt.Errorf("%s: Throttle must be non-negative", path)
			}
		case "InputTimeOptions":
			lo, _ := m["Min"].(string)
			hi, _ := m["Max"].(string)
			if lo != "" && hi != "" && lo > hi {
				return fmt.Errorf("%s: Max time precedes Min", path)
			}
		case "SidebarOptions":
			if num("MaxWidth", 480) < num("MinWidth", 160) || (m["Resizable"] == true && num("CollapsedWidth", 64) > num("MinWidth", 160)) {
				return fmt.Errorf("%s: require CollapsedWidth <= MinWidth <= MaxWidth when resizable", path)
			}
			if side, ok := m["Side"].(string); ok && side != "nui.SideLeft" && side != "nui.SideRight" {
				return fmt.Errorf("%s: Sidebar side must be SideLeft or SideRight", path)
			}
			if num("Breakpoint", 0) < 0 || num("CollapsedWidth", 64) < 0 {
				return fmt.Errorf("%s: Sidebar dimensions must be non-negative", path)
			}
		case "SliderOptions", "RangeSliderOptions":
			if num("Max", 100) <= num("Min", 0) {
				return fmt.Errorf("%s: Max must exceed Min", path)
			}
		case "MarqueeOptions":
			if num("Repeat", 4) < 0 || num("Repeat", 4) > 100 {
				return fmt.Errorf("%s: preview Repeat must be 0..100", path)
			}
		case "SplitterOptions":
			limit := float64(1e7)
			if m["Percent"] == true {
				limit = 100
			}
			if min(limit, num("Max", limit)) < max(0, num("Min", 0)) || num("KeyboardResizeBy", 0) < 0 {
				return fmt.Errorf("%s: invalid Splitter range or negative keyboard step", path)
			}
		case "InputNumberOptions":
			if num("Max", 1e7) < num("Min", 0) {
				return fmt.Errorf("%s: Max must not be less than Min", path)
			}
		case "CalendarOptions":
			if num("NumberOfMonths", 0) < 0 || num("NumberOfMonths", 0) > 12 || num("YearsPerPage", 0) < 0 || num("YearsPerPage", 0) > 120 || num("MaximumDays", 0) < 0 {
				return fmt.Errorf("%s: NumberOfMonths must be 0..12, YearsPerPage 0..120, and MaximumDays nonnegative", path)
			}
			if num("WeekStart", 0) < 0 || num("WeekStart", 0) > 6 {
				return fmt.Errorf("%s: WeekStart must be 0..6", path)
			}
			lo, _ := m["Min"].(string)
			hi, _ := m["Max"].(string)
			if lo != "" && hi != "" && lo > hi {
				return fmt.Errorf("%s: Max date precedes Min", path)
			}
		case "DrawerOptions":
			if points, ok := m["SnapPoints"].([]any); ok {
				previous := float64(0)
				for _, p := range points {
					n, ok := number(p)
					if !ok || n <= previous || n > 1 {
						return fmt.Errorf("%s: SnapPoints must increase within (0, 1]", path)
					}
					previous = n
				}
			}
		case "ProgressOptions":
			if max, ok := number(m["Max"]); ok && max <= 0 {
				return fmt.Errorf("%s: Max must be positive", path)
			}
		}
		for _, f := range publicFields(t) {
			if err := validateResolved(f.Type, m[f.Name], path+"."+f.Name); err != nil {
				return err
			}
		}
	}
	if t.Kind() == reflect.Array || t.Kind() == reflect.Slice {
		if items, ok := spec.([]any); ok {
			ids := map[string]bool{}
			if slices.Contains([]string{"MenuItem", "NavigationItem", "CommandAction", "TreeNode"}, t.Elem().Name()) {
				if err := validateTreeIDs(items, map[string]bool{}, 0, path); err != nil {
					return err
				}
			}
			values := map[string]bool{}
			for i, item := range items {
				if m, ok := item.(map[string]any); ok {
					name := t.Elem().Name()
					if strings.HasPrefix(name, "TableColumn[") || slices.Contains([]string{"AccordionItem", "AvatarItem", "ProgressSegment", "ListboxItem", "TreeNode", "TabItem", "StepItem", "TimelineItem", "NavigationItem", "CarouselItem", "FooterColumn", "FooterLink", "FieldGroupItem", "MenuItem", "CommandAction", "BreadcrumbItem"}, name) {
						id, _ := m["ID"].(string)
						if id == "" || ids[id] {
							return fmt.Errorf("%s: IDs must be unique and non-empty", path)
						}
						ids[id] = true
					}
					if name == "FieldGroupItem" && m["Build"] == nil {
						return fmt.Errorf("%s: each field-group item requires Build", path)
					}
					if strings.HasPrefix(name, "Option[") || strings.HasPrefix(name, "ToggleGroupItem[") {
						key := fmt.Sprint(m["Value"])
						if values[key] {
							return fmt.Errorf("%s: option values must be unique", path)
						}
						values[key] = true
					}
				}
				if err := validateResolved(t.Elem(), item, fmt.Sprintf("%s[%d]", path, i)); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func validateTreeIDs(items []any, seen map[string]bool, depth int, path string) error {
	if depth > 32 {
		return fmt.Errorf("%s: nesting exceeds 32 levels", path)
	}
	for _, item := range items {
		if m, ok := item.(map[string]any); ok {
			id, _ := m["ID"].(string)
			if id == "" || seen[id] {
				return fmt.Errorf("%s: IDs must be unique and non-empty", path)
			}
			seen[id] = true
			if children, ok := m["Children"].([]any); ok {
				if err := validateTreeIDs(children, seen, depth+1, path); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
