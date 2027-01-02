package showcase

import (
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

// Every active entry is translated, and its copied program parses for each
// value its quick parameters offer, with no placeholder left.
func TestCatalogAndStandaloneCode(t *testing.T) {
	demos := Catalog()
	if len(demos) != 74 || len(activeDemos) != len(demos) {
		t.Fatalf("want all 74 entries, got %d catalog and %d generated", len(demos), len(activeDemos))
	}
	seen := map[string]bool{}
	for _, demo := range demos {
		t.Run(demo.ID, func(t *testing.T) {
			if seen[demo.ID] {
				t.Fatal("duplicate entry")
			}
			seen[demo.ID] = true
			if demo.Description.ZH == "" || demo.Description.EN == "" || demo.Guide.ZH == "" || demo.Guide.EN == "" {
				t.Fatal("missing translation")
			}
			cfg, err := demo.Normalize(Settings{})
			if err != nil {
				t.Fatal(err)
			}
			check := func(key string, value any) {
				t.Helper()
				_, code, err := demo.Source(cfg)
				if err != nil {
					t.Fatalf("%s=%v: %v", key, value, err)
				}
				if placeholder.MatchString(code) {
					t.Fatalf("%s=%v left a placeholder:\n%s", key, value, code)
				}
				if _, err := parser.ParseFile(token.NewFileSet(), "main.go", code, parser.AllErrors); err != nil {
					t.Fatalf("%s=%v: %v", key, value, err)
				}
			}
			check("defaults", nil)
			for _, control := range demo.Controls {
				var values []any
				switch control.Kind {
				case "select":
					for _, choice := range control.Choices {
						values = append(values, choice.Value)
					}
				case "boolean":
					values = append(values, true, false)
				case "optionalBoolean":
					values = append(values, nil, true, false)
				case "text":
					values = append(values, "中文 \"quoted\"\ntext ` $()")
				case "number", "integer":
					values = append(values, control.Min, control.Max)
				}
				for _, value := range values {
					if value != control.Default {
						cfg.Values[control.Key] = value
						check(control.Key, value)
					}
				}
				cfg.Values[control.Key] = control.Default
			}
		})
	}
}

func TestCatalogDocumentation(t *testing.T) {
	count := regexp.MustCompile(`\b(\d+) (?:cataloged components|components and layouts|component pages)\b`)
	want := strconv.Itoa(len(Catalog()))
	for _, path := range []string{"docs/README.md", "docs/advanced.md", "openspec/specs/components/native-scope/spec.md"} {
		data, err := os.ReadFile(filepath.Join("../..", path))
		if err != nil {
			t.Fatal(err)
		}
		guide := string(data)
		for _, match := range count.FindAllStringSubmatch(guide, -1) {
			if match[1] != want {
				t.Errorf("%s still says %q", path, match[0])
			}
		}
		if strings.Contains(guide, "switching overlay mode") {
			t.Errorf("%s describes switching Sidebar overlays after Mode was removed", path)
		}
	}
}

// Compile the published replacement against the public API and exercise both
// links so that the example cannot silently drop disabled navigation items.
func TestFooterMigrationExample(t *testing.T) {
	data, err := os.ReadFile("../../docs/migration.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := strings.ReplaceAll(string(data), "\r\n", "\n")
	_, section, ok := strings.Cut(doc, "#### Replacing FooterColumns\n")
	_, block, start := strings.Cut(section, "```go\n")
	example, _, end := strings.Cut(block, "\n```")
	if !ok || !start || !end {
		t.Fatal("missing footer migration example")
	}
	source := `package example
import (
	"testing"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)
func TestFooter(t *testing.T) {
	page := ui.NewSignal("home")
	tt := ui.NewTester(func() {
		theme := nui.App(nui.AppConfig{DisableAnimations: true})
` + example + `
	}, 500, 300)
	defer tt.Close()
	if err := tt.Click("Guide"); err != nil || page.Peek() != "guide" {
		t.Fatal("enabled link", err, page.Peek())
	}
	if err := tt.Click("API"); err != nil || page.Peek() != "guide" {
		t.Fatal("disabled link", err, page.Peek())
	}
	if len(tt.Untracked()) + len(tt.OwnedWrites()) + len(tt.StaticEffects()) + len(tt.DisposedMemos()) != 0 {
		t.Fatal("unexpected lifecycle diagnostics")
	}
}`
	path := filepath.Join(t.TempDir(), "footer_test.go")
	if err := os.WriteFile(path, []byte(source), 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CGO_ENABLED", "0")
	if out, err := exec.Command("go", "test", path).CombinedOutput(); err != nil {
		t.Fatalf("footer migration example: %v\n%s", err, out)
	}
}

// Normalize turns away what no editor sends before it reaches a component.
func TestInvalidSettingsDoNotReachTheView(t *testing.T) {
	demo, _ := Find("button")
	for _, input := range []Settings{
		{Values: map[string]any{"disabled": "false"}},
		{Values: map[string]any{"unknown": true}},
		{Primary: "unknown"},
		{Neutral: "black"},
		{Mode: "unknown"},
		{Options: map[string]any{"Unknown": map[string]any{}}},
		{Options: map[string]any{"ButtonOptions": map[string]any{"Unknown": true}}},
		{Options: map[string]any{"ButtonOptions": map[string]any{"Variant": "nui.NoSuchVariant"}}},
		{Options: map[string]any{"ButtonOptions": map[string]any{"Variant": "solid"}}},
		{Options: map[string]any{"ButtonOptions": map[string]any{"Slots": map[string]any{"panel": map[string]any{"Radius": 0}}}}},
		{Options: map[string]any{"ButtonOptions": map[string]any{"Slots": map[string]any{"root": map[string]any{"Opacity": 2}}}}},
		{Options: map[string]any{"ButtonOptions": map[string]any{"Slots": map[string]any{"root": map[string]any{"Background": "NoSuchToken"}}}}},
		{Values: map[string]any{"label": ""}, Options: map[string]any{"ButtonOptions": map[string]any{"AccessibleLabel": ""}}},
	} {
		if _, err := demo.Normalize(input); err == nil {
			t.Errorf("accepted %+v", input)
		}
	}
	icon, _ := Find("icon")
	for _, pixels := range []any{float64(-1), float64(1000), "16"} {
		if _, err := icon.Normalize(Settings{Values: map[string]any{"pixels": pixels}}); err == nil {
			t.Errorf("accepted pixels %v", pixels)
		}
	}
}

// An explicit zero stays a value and an explicit null unsets an Optional,
// in the preview and in the copied code.
func TestExplicitZeroAndNull(t *testing.T) {
	demo, _ := Find("icon")
	for _, tc := range []struct {
		patch    any
		set      bool
		contains string
	}{
		{map[string]any{"Size": 0}, true, "Size: nui.Set(float32(0))"},
		{map[string]any{"Size": nil}, false, "nui.IconOptions{Label: \"Example icon\"}"},
	} {
		settings, err := demo.Normalize(Settings{Options: map[string]any{"IconOptions": tc.patch}})
		if err != nil {
			t.Fatal(err)
		}
		cfg := demo.NewConfig(settings)
		got := Options(cfg, "IconOptions", nui.IconOptions{Size: nui.Set(float32(24))}, &Runtime{})
		if got.Size.Set != tc.set || got.Size.Value != 0 && tc.set {
			t.Errorf("%v gave Size %+v", tc.patch, got.Size)
		}
		fragment, _, err := demo.Source(settings)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(fragment, tc.contains) {
			t.Errorf("%v: code lacks %s:\n%s", tc.patch, tc.contains, fragment)
		}
	}
}

// Black is the primary of both appearances, in the window's configuration
// and in the copied program.
func TestBlackPrimaryConfiguration(t *testing.T) {
	demo, _ := Find("theme")
	for _, mode := range []string{"light", "dark", "system"} {
		t.Run(mode, func(t *testing.T) {
			settings, err := demo.Normalize(Settings{Primary: "black", Neutral: "mauve", Mode: mode})
			if err != nil {
				t.Fatal(err)
			}
			config := demo.Theme(settings)
			if want := map[string]nui.Mode{"light": nui.LightMode, "dark": nui.DarkMode, "system": nui.SystemMode}[mode]; config.Mode != want {
				t.Fatalf("mode %v", config.Mode)
			}
			for _, highContrast := range []bool{false, true} {
				light := config.Light.FollowPreferences(ui.Preferences{HighContrast: highContrast})
				dark := config.Dark.FollowPreferences(ui.Preferences{HighContrast: highContrast})
				if light.Primary != s.Hex("#000000") || dark.Primary != s.Hex("#ffffff") || light.Palettes.Neutral != nui.MauvePalette() {
					t.Fatalf("wrong Black theme, high contrast %v: %v / %v", highContrast, light.Primary, dark.Primary)
				}
			}
			_, source, err := demo.Source(settings)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Count(source, ".WithBlackPrimary()") != 2 || strings.Contains(source, `PaletteByName("black")`) {
				t.Fatalf("the program does not set Black for both appearances:\n%s", source)
			}
			// The website check compiles these with the configured examples.
			if directory := os.Getenv("SHOWCASE_SNIPPETS_DIR"); directory != "" {
				target := filepath.Join(directory, "black-primary", mode, "main.go")
				if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(target, []byte(source), 0o644); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

func TestCompiledViewsMatchSourceTemplates(t *testing.T) {
	want, err := PreviewSource()
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("preview/generated.go")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Fatal("the generated preview is out of date: run go run ./internal/cmd/genwebsite")
	}
}

func TestCodePreservesTemplateLikeUserText(t *testing.T) {
	demo, _ := Find("button")
	fragment, _, err := demo.Source(Settings{Values: map[string]any{"label": "{{icon}} \"中文\""}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(fragment, `nui.Button(theme, "{{icon}} \"中文\"", nui.ButtonOptions{AccessibleLabel: "{{icon}} \"中文\""})`) {
		t.Fatalf("the code expanded or changed typed text:\n%s", fragment)
	}
}

// The copied Button is a plain call with an Options literal: the bindings
// the preview follows leave nothing behind.
func TestCopiedButtonIsAStaticLiteral(t *testing.T) {
	demo, _ := Find("button")
	fragment, full, err := demo.Source(Settings{Values: map[string]any{"color": "error", "icon": "check", "reduceMotion": true}})
	if err != nil {
		t.Fatal(err)
	}
	want := `// Inside a view; theme is the nui.Theme that nui.App returned.
// app is the example's model, made outside the view: see the complete program.
buttonTheme := theme.Derive(func(t nui.Tokens) nui.Tokens {
	t.Motion.Reduce = true
	return t
})
nui.Button(buttonTheme, "Save changes", nui.ButtonOptions{AccessibleLabel: "Save changes", Color: nui.Error, Leading: lucide.Check()}).Style(s.AlignSelf(s.Start)).OnClick(func() { app.Clicks.Set(app.Clicks.Peek() + 1) })
ui.Textf("Clicked %d times", app.Clicks)
`
	if fragment != want {
		t.Fatalf("fragment:\n%s\nwant:\n%s", fragment, want)
	}
	for _, leftover := range []string{"showcase", "cfg.", "func() nui.ButtonOptions", "func() string"} {
		if strings.Contains(full, leftover) {
			t.Errorf("the program has %q", leftover)
		}
	}
	plain, _, err := demo.Source(Settings{})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(plain, "Derive") || strings.Contains(plain, "buttonTheme") {
		t.Fatalf("an empty Derive was kept:\n%s", plain)
	}
}

// Scenario "Set a slot background": the copied code sets the slot in the
// Button's options, following the theme's Info colour.
func TestSlotCode(t *testing.T) {
	demo, _ := Find("button")
	fragment, _, err := demo.Source(Settings{Options: map[string]any{"ButtonOptions": map[string]any{"Slots": map[string]any{"root": map[string]any{"Background": "Info"}}}}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(fragment, `Decoration: nui.Decoration{Slots: nui.Slots{nui.Root: theme.Style(func(t nui.Tokens) s.Attr { return s.Background(t.Info) })}}`) {
		t.Fatalf("slot code:\n%s", fragment)
	}
	fragment, _, err = demo.Source(Settings{Options: map[string]any{"ButtonOptions": map[string]any{"Slots": map[string]any{"root": map[string]any{}}}}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(fragment, "Slots") {
		t.Fatalf("an empty slot was kept:\n%s", fragment)
	}
}

// Complete references include Go-only bindings; supported editors have schemas.
func TestEveryPublicOptionsFieldHasReferenceAndSupportedEditor(t *testing.T) {
	// Map iteration can visit Slots before any component with a numeric field.
	slots := make(map[string]ValueSchema)
	slotSchemas(slots)
	for _, name := range []string{slotStyleSchema, slotShadowSchema} {
		for _, field := range slots[name].Fields {
			if _, ok := slots[field.Type]; !ok {
				t.Errorf("%s.%s has no editor for %s", name, field.Name, field.Type)
			}
		}
	}

	schemas := Schemas()
	for _, demo := range Catalog() {
		bindings := demo.Bindings()
		for _, name := range demo.Types {
			if !strings.HasSuffix(name, "Options") {
				continue
			}
			typ := optionTypes["nui."+name]
			found := false
			for _, binding := range bindings {
				if !containsType(binding.typ, typ, map[reflect.Type]bool{}) {
					continue
				}
				found = true
				editors := binding.Fields
				if binding.typ != typ {
					editors = schemas[goType(typ)].Fields
				}
				for _, field := range publicFields(typ) {
					if !slices.ContainsFunc(editors, func(e ValueField) bool { return e.Name == field.Name && e.Type == goType(field.Type) }) {
						t.Errorf("%s: %s.%s has no editor", demo.ID, name, field.Name)
					}
				}
			}
			if !found {
				t.Errorf("%s: %s is not connected to the preview", demo.ID, name)
			}
		}
	}
	for name, schema := range schemas {
		for _, field := range schema.Fields {
			if _, ok := schemas[field.Type]; !ok {
				t.Errorf("%s.%s has no schema for %s", name, field.Name, field.Type)
			}
			if schemas[field.Type].Kind == "reference" && (field.Hint == nil || field.Hint.ZH == "" || field.Hint.EN == "") {
				t.Errorf("%s.%s has no bilingual reason for Go-only configuration", name, field.Name)
			}
		}
	}
}

func containsType(root, target reflect.Type, seen map[reflect.Type]bool) bool {
	if root == target {
		return true
	}
	if root == nil || seen[root] {
		return false
	}
	seen[root] = true
	switch root.Kind() {
	case reflect.Pointer, reflect.Array, reflect.Slice, reflect.Map:
		return containsType(root.Elem(), target, seen)
	case reflect.Struct:
		for _, field := range publicFields(root) {
			if containsType(field.Type, target, seen) {
				return true
			}
		}
	}
	return false
}

// A report set from any goroutine reaches every event.
func TestRuntimeEventsFromWorkers(t *testing.T) {
	runtime := &Runtime{}
	var events atomic.Int64
	var workers sync.WaitGroup
	for range 8 {
		workers.Go(func() {
			for range 50 {
				runtime.SetReport(func(string, []string) { events.Add(1) })
				runtime.emit("worker", nil)
			}
		})
	}
	workers.Wait()
	if events.Load() != 400 {
		t.Fatalf("%d of 400 events", events.Load())
	}
}

// Data remakes what it makes only when its collections' All fields values
// change; other parameters leave it, as the scenario of a data-setup change
// has it.
func TestDataRemakesOnlyForItsCollections(t *testing.T) {
	c := &config{values: map[string]*ui.Signal[any]{"label": ui.NewSignal[any]("a")},
		options: map[string]*ui.Signal[any]{"items": ui.NewSignalFunc[any](nil, sameJSON), "Options": ui.NewSignalFunc[any](nil, sameJSON)}, demo: "data"}
	cfg := Config{c}
	runs := 0
	var got []string
	tt := ui.NewTester(func() {
		Data(cfg, []string{"items"}, func(key DataKey) {
			runs++
			got = Collection(key, "items", []string{"base"}, &Runtime{})
			ui.Text(func() string { return cfg.String("label") })
		})
	}, 200, 100)
	defer tt.Close()
	tt.Frame()
	set := func(fn func()) { fn(); tt.Frame() }
	set(func() { c.values["label"].Set("b") })
	set(func() { c.options["Options"].Set(map[string]any{"Color": "error"}) })
	set(func() { c.options["items"].Set(nil) })
	if runs != 1 || !tt.HasText("b") {
		t.Fatalf("other changes reran the data setup: %d runs", runs)
	}
	set(func() { c.options["items"].Set([]any{"x", "y"}) })
	if runs != 2 || !slices.Equal(got, []string{"x", "y"}) {
		t.Fatalf("a collection change: %d runs, %v", runs, got)
	}
	set(func() { c.options["items"].Set([]any{"x", "y"}) })
	if runs != 2 {
		t.Fatal("an equal value reran the setup")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("reads never followed: %v", u)
	}
	if m := tt.DisposedMemos(); len(m) > 0 {
		t.Errorf("disposed memos: %v", m)
	}
}

func TestRecordedSourceCapturesHandlerAndReportsEarlyReturnAndNil(t *testing.T) {
	source := `package main
import "fmt"
var made, calls int
func choose() func(int) { made++; return func(n int) { if n==0 { return }; calls+=n } }
func main() {
 callback := ` + recordedCall("choose()", reflect.TypeFor[func(int)](), "event") + `
 callback(2); callback(0)
 empty := ` + recordedCall("nil", reflect.TypeFor[func(int)](), "empty") + `
 empty(3)
 fmt.Println("totals", made, calls)
}`
	path := filepath.Join(t.TempDir(), "main.go")
	if err := os.WriteFile(path, []byte(source), 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CGO_ENABLED", "0")
	out, err := exec.Command("go", "run", path).CombinedOutput()
	if err != nil {
		t.Fatalf("copied callback does not run: %v\n%s\n%s", err, out, source)
	}
	if strings.ReplaceAll(string(out), "\r\n", "\n") != "event 2\nevent 0\nempty 3\ntotals 1 2\n" {
		t.Fatalf("callback behavior differs from the preview: %s", out)
	}
}

// A callback a control chooses still records its calls in the copied code:
// around the function the control gives, or alone when it gives none.
func TestRecordedCallbackOfAControl(t *testing.T) {
	demo, _ := Find("alert")
	record := map[string]any{"AlertOptions": map[string]any{"OnClose": map[string]any{"mode": "record"}}}
	for _, tc := range []struct {
		closable bool
		want     []string
	}{
		{true, []string{"app.Hidden.Set(true)", `fmt.Println("AlertOptions.OnClose")`}},
		{false, []string{`OnClose: func() { fmt.Println("AlertOptions.OnClose") }`}},
	} {
		settings, err := demo.Normalize(Settings{Values: map[string]any{"closable": tc.closable}, Options: record})
		if err != nil {
			t.Fatal(err)
		}
		fragment, _, err := demo.Source(settings)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range tc.want {
			if !strings.Contains(fragment, want) {
				t.Errorf("closable %v: no %q in\n%s", tc.closable, want, fragment)
			}
		}
		if !tc.closable && strings.Contains(fragment, "app.Hidden.Set(true)") {
			t.Errorf("closable false kept the app's handler:\n%s", fragment)
		}
	}
}

// The choice pages describe their own options and mark the native extensions.
func TestChoiceEditorsDescribeTheirFields(t *testing.T) {
	for _, tc := range []struct{ id, field string }{{"checkbox", "Variant"}, {"switch", "Indicator"}, {"checkbox-group", "Max"}} {
		demo, _ := Find(tc.id)
		found := false
		for _, b := range demo.Bindings() {
			for _, f := range b.Fields {
				if f.Name == tc.field && f.Description.ZH != "" && f.Description.EN != "" && (tc.id == "checkbox-group" || f.Hint != nil) {
					found = true
				}
			}
		}
		if !found {
			t.Errorf("missing %s.%s guidance", tc.id, tc.field)
		}
	}
}

// The toggle pages take every variant a toggle draws and reject None, tell
// why PreventDeselect does not apply to the multiple group, and reject a
// toggle without a name.
func TestToggleConfigurationContracts(t *testing.T) {
	for _, id := range []string{"toggle", "toggle-group"} {
		demo, _ := Find(id)
		for _, b := range demo.Bindings() {
			if b.Type != "nui.ToggleButtonOptions" && b.Type != "nui.ToggleGroupOptions" {
				continue
			}
			for _, field := range []string{"Variant", "ActiveVariant"} {
				for _, variant := range []string{"nui.Solid", "nui.Outline", "nui.Soft", "nui.Subtle", "nui.Ghost", "nui.LinkVariant"} {
					if _, err := demo.Normalize(Settings{Options: map[string]any{b.ID: map[string]any{field: variant}}}); err != nil {
						t.Fatalf("%s %s: %v", id, field, err)
					}
				}
				if _, err := demo.Normalize(Settings{Options: map[string]any{b.ID: map[string]any{field: "nui.None"}}}); err == nil {
					t.Fatalf("%s accepted None", b.ID)
				}
			}
			if b.Type == "nui.ToggleGroupOptions" {
				for _, f := range b.Fields {
					if f.Name == "PreventDeselect" && f.Hint == nil {
						t.Fatal("PreventDeselect has no hint that it applies to the single group alone")
					}
				}
			}
		}
	}
	for _, tc := range []struct {
		id, binding string
		patch       any
	}{
		{"toggle", "ToggleButtonOptions", map[string]any{"Label": "", "AccessibleLabel": ""}},
		{"toggle-group", "ToggleGroupItems", []any{map[string]any{"Value": "one", "Label": "", "AccessibleLabel": ""}}},
		{"toggle-group", "ToggleGroupItems", []any{map[string]any{"Value": "same", "Label": "One"}, map[string]any{"Value": "same", "Label": "Two"}}},
		{"toggle-group", "ToggleGroupItems", []any{map[string]any{"Value": "one", "Label": "One", "ActiveVariant": "nui.None"}}},
	} {
		demo, _ := Find(tc.id)
		if _, err := demo.Normalize(Settings{Options: map[string]any{tc.binding: tc.patch}}); err == nil {
			t.Fatalf("accepted invalid %s: %v", tc.binding, tc.patch)
		}
	}
}

// A list literal held in a variable binds when a function the example
// gives a component reads it as the list it returns, as the toggle groups
// and AvatarGroup do to reverse their items: All fields edits it, and the
// copyable code shows the edit in the variable.
func TestListReadByAFunctionBinds(t *testing.T) {
	for _, tc := range []struct {
		id, binding, typ, want string
		patch                  any
	}{
		{"toggle-group", "ToggleGroupItems", "[]nui.ToggleGroupItem[string]", `Label: "Start"`, []any{map[string]any{"Value": "left", "Label": "Start"}}},
		{"toggle-group", "ToggleGroupMultipleItems", "[]nui.ToggleGroupItem[string]", `Label: "Bold"`, []any{map[string]any{"Value": "bold", "Label": "Bold"}}},
		{"avatar-group", "AvatarGroupItems", "[]nui.AvatarItem", `Alt: "Ada"`, []any{map[string]any{"ID": "ada", "Avatar": map[string]any{"Alt": "Ada"}}}},
	} {
		demo, _ := Find(tc.id)
		i := slices.IndexFunc(demo.Bindings(), func(b Binding) bool { return b.ID == tc.binding })
		if i < 0 || demo.Bindings()[i].Type != tc.typ {
			t.Fatalf("%s: no %s binding of %s", tc.id, tc.binding, tc.typ)
		}
		settings, err := demo.Normalize(Settings{Options: map[string]any{tc.binding: tc.patch}})
		if err != nil {
			t.Fatal(err)
		}
		fragment, _, err := demo.Source(settings)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(fragment, tc.want) {
			t.Errorf("%s: no %q in\n%s", tc.binding, tc.want, fragment)
		}
	}
}

func TestCatalogRejectsMissingOrStaleDescriptors(t *testing.T) {
	for _, tc := range []struct {
		name       string
		demos      []Demo
		registered []string
	}{
		{"missing", []Demo{{ID: "button"}, {ID: "input"}}, []string{"button"}},
		{"stale", []Demo{{ID: "button"}}, []string{"button", "removed"}},
		{"duplicate", []Demo{{ID: "button"}, {ID: "button"}}, []string{"button", "button"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if validateCatalog(tc.demos, tc.registered) == nil {
				t.Fatal("incomplete catalog was accepted")
			}
		})
	}
	if err := validateCatalog([]Demo{{ID: "button"}}, []string{"button"}); err != nil {
		t.Fatal(err)
	}
	controls := make([]Control, MaxQuick+1)
	for i := range controls {
		controls[i].Key = strconv.Itoa(i)
	}
	for _, tc := range []struct {
		quick []string
		ok    bool
	}{{nil, false}, {[]string{"1", "0"}, true}, {[]string{"1", "1"}, false}, {[]string{"unknown"}, false}} {
		if err := validateCatalog([]Demo{{ID: "button", Controls: controls, Quick: tc.quick}}, []string{"button"}); (err == nil) != tc.ok {
			t.Errorf("quick %v: %v", tc.quick, err)
		}
	}
}
