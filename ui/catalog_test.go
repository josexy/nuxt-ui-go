package nui

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

func TestComponentCatalogs(t *testing.T) {
	languages := SupportedLocales()
	if !slices.Equal(languages, []string{"en", "zh-Hans"}) {
		t.Fatalf("languages: %v", languages)
	}
	languages[0] = "changed"
	if SupportedLocales()[0] != "en" {
		t.Fatal("caller changed the catalog's languages")
	}
	catalogs := map[string]map[string]string{}
	for _, locale := range SupportedLocales() {
		data, err := localeFiles.ReadFile("locales/" + locale + ".json")
		if err != nil {
			t.Fatal(err)
		}
		var entries map[string]string
		if err := json.Unmarshal(data, &entries); err != nil {
			t.Fatal(err)
		}
		if entries["@@locale"] != locale {
			t.Fatalf("wrong locale metadata in %s", locale)
		}
		delete(entries, "@@locale")
		catalogs[locale] = entries
	}
	for locale, entries := range catalogs {
		if len(entries) != len(catalogs["en"]) {
			t.Fatalf("%s has missing or extra keys", locale)
		}
		for key, source := range catalogs["en"] {
			translated, ok := entries[key]
			if !ok || strings.TrimSpace(translated) == "" {
				t.Fatalf("%s: missing translation for %s", locale, key)
			}
			original, err := i18n.ParseMessage(source)
			if err != nil {
				t.Fatalf("en.%s: %v", key, err)
			}
			m, err := i18n.ParseMessage(translated)
			if err != nil {
				t.Fatalf("%s.%s: %v", locale, key, err)
			}
			args, sourceArgs := m.Args(), original.Args()
			less := func(a, b i18n.Arg) int { return strings.Compare(a.Name, b.Name) }
			slices.SortFunc(args, less)
			slices.SortFunc(sourceArgs, less)
			if !slices.Equal(args, sourceArgs) {
				t.Fatalf("%s.%s changed message arguments: %v != %v", locale, key, args, sourceArgs)
			}
		}
	}
	for _, tc := range []struct {
		locale, key string
		args        map[string]any
		want        string
	}{
		{"en-US", "clear", nil, "Clear"},
		{"zh-CN", "clear", nil, "清空"},
		{"fr", "clear", nil, "Clear"},
		{"en", "tooManyFiles", map[string]any{"count": 1}, "Choose at most 1 file"},
		{"en", "tooManyFiles", map[string]any{"count": 2}, "Choose at most 2 files"},
		{"zh-Hans", "tooManyFiles", map[string]any{"count": 2}, "最多选择 2 个文件"},
		{"zh-Hans", "createItem", map[string]any{"name": "{draft}"}, "创建“{draft}”"},
		{"en", "pinCharacters", map[string]any{"count": 1}, "1 character"},
		{"en", "pinCharacters", map[string]any{"count": 5}, "5 characters"},
		{"zh-Hans", "pinCharacters", map[string]any{"count": 5}, "5 个字符"},
		{"en", "pinDigits", map[string]any{"count": 1}, "1 digit"},
		{"en", "pinDigits", map[string]any{"count": 6}, "6 digits"},
		{"zh-Hans", "pinDigits", map[string]any{"count": 6}, "6 位数字"},
	} {
		if got := componentMessages().Format(tc.locale, tc.key, tc.args); got != tc.want {
			t.Errorf("%s.%s = %q, want %q", tc.locale, tc.key, got, tc.want)
		}
	}
}

// The app-oriented MyGo catalog checker does not inspect our library wrappers.
// Check their literal keys as well as the bilingual catalog's internal parity.
// The key is a lookup's first argument.
func TestComponentMessageReferencesExist(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	positions := token.NewFileSet()
	lookups := map[string]bool{"message": true, "namedMessage": true, "formatMessage": true, "emptyMessage": true}
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(positions, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok || len(call.Args) == 0 {
				return true
			}
			fn, ok := call.Fun.(*ast.Ident)
			if !ok || !lookups[fn.Name] {
				return true
			}
			literal, ok := call.Args[0].(*ast.BasicLit)
			if !ok || literal.Kind != token.STRING {
				return true // Dynamic keys are covered by their component regressions.
			}
			key, err := strconv.Unquote(literal.Value)
			if err != nil {
				t.Fatal(err)
			}
			if _, _, found := componentMessages().Message("en", key); !found {
				t.Errorf("%s: missing component message %q", positions.Position(literal.Pos()), key)
			}
			return true
		})
	}
}

// A message bound to a text follows the language in place: the language
// changes no element, and arguments read from signals re-format it.
func TestMessagesFollowLocale(t *testing.T) {
	count := ui.NewSignal(1)
	name := ui.NewSignal("Ada")
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			ui.Text(message("clear"))
			ui.Text(formatMessage("tooManyFiles", func() map[string]any { return map[string]any{"count": count.Get()} }))
			ui.Text(namedMessage("createItem", name.Get))
			ui.Text(emptyMessage("noData", "noResults"))
			ui.Text(tabPanelName(name.Get))
		})
	}, 320, 240)
	t.Cleanup(tt.Close)
	want := func(texts ...string) {
		t.Helper()
		if got := tt.Texts(); !slices.Equal(got, texts) {
			t.Errorf("texts %q, want %q", got, texts)
		}
	}
	want("Clear", "Choose at most 1 file", "Create “Ada”", "No data", "Ada")
	made := tt.Stats().Made
	tt.SetLocale("zh-Hans")
	tt.Frame()
	want("清空", "最多选择 1 个文件", "创建“Ada”", "没有数据", "Ada")
	if n := tt.Stats().Made - made; n != 0 {
		t.Errorf("the language made %d nodes", n)
	}
	count.Set(3)
	name.Set("Grace")
	tt.Frame()
	want("清空", "最多选择 3 个文件", "创建“Grace”", "没有数据", "Grace")
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

// A built-in error keeps its key, so a shown error re-formats in another
// language.
func TestLocalizedError(t *testing.T) {
	err := &localizedError{key: "tooManyFiles", args: map[string]any{"count": 2}}
	if got := err.in("en"); got != "Choose at most 2 files" {
		t.Errorf("en: %q", got)
	}
	if got := err.in("zh-Hans"); got != "最多选择 2 个文件" {
		t.Errorf("zh-Hans: %q", got)
	}
	if err.Error() == "" {
		t.Error("no text in the process language")
	}
}

// An application's override of a former key keeps working (D10): of an
// empty state's "noResults", which an empty Listbox says, and of the
// "{name} content" a tab panel was named. Registration is process-wide, so the check runs in a child process.
func TestLegacyOverridesStillApply(t *testing.T) {
	if os.Getenv("NUI_LEGACY_OVERRIDE_CHILD") != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestLegacyOverridesStillApply$", "-test.count=1")
		cmd.Env = append(os.Environ(), "NUI_LEGACY_OVERRIDE_CHILD=1", "CGO_ENABLED=0")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("child: %v\n%s", err, out)
		}
		return
	}
	app, err := i18n.NewCatalog(fstest.MapFS{"en.json": {Data: []byte(`{"@@locale": "en", "nuxtui.noResults": "Nothing matched", "nuxtui.contentNamed": "{name} panel"}`)}}, "en")
	if err != nil {
		t.Fatal(err)
	}
	i18n.Register(app)
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			ui.Text(emptyMessage("noData", "noResults"))
			ui.Text(tabPanelName(func() string { return "Account" }))
			Listbox(App(AppConfig{}), ui.NewSignal(""), []ListboxItem(nil), ListboxOptions{Label: "Empty"})
		})
	}, 300, 300)
	t.Cleanup(tt.Close)
	tt.SetLocale("en")
	tt.Frame()
	// Texts lists the list's name, "Empty", after what it shows.
	if got := tt.Texts(); !slices.Equal(got, []string{"Nothing matched", "Account panel", "Nothing matched", "Empty"}) {
		t.Fatalf("the application's overrides were ignored: %q", got)
	}
}

func TestFormatFileSize(t *testing.T) {
	for bytes, want := range map[int64]string{-1: "0B", 0: "0B", 512: "512B", 1023: "1023B", 1024: "1KB", 1536: "2KB", 12 * 1024: "12KB", 3 << 20: "3MB", 5 << 40: "5TB", 5 << 50: "5120TB"} {
		if got := formatFileSize(bytes); got != want {
			t.Errorf("formatFileSize(%d) = %q, want %q", bytes, got, want)
		}
	}
}

func TestShortcutKeys(t *testing.T) {
	for in, want := range map[string][]string{
		"": nil, "Ctrl+O": {"Ctrl", "O"}, "Ctrl+Shift+P": {"Ctrl", "Shift", "P"},
		"Ctrl + O": {"Ctrl", "O"}, "Ctrl++": {"Ctrl", "+"}, "+": {"+"}, "⌘K": {"⌘K"}, "Ctrl S": {"Ctrl S"},
	} {
		if got := shortcutKeys(in); !slices.Equal(got, want) {
			t.Errorf("shortcutKeys(%q) = %q, want %q", in, got, want)
		}
	}
}

// A status changed in place is read once, and siblings coming and going
// before it neither make it anew nor have it read again.
func TestStatusTextKeepsIdentity(t *testing.T) {
	text := ui.NewSignal("Saved 1 file")
	banner := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			ui.Show(banner.Get, func() { ui.Text("Banner") })
			statusText(text.Get)
		})
	}, 240, 120)
	t.Cleanup(tt.Close)
	tt.UseScreenReader()
	tt.Frame()
	if got := tt.Announcements(); len(got) != 0 {
		t.Errorf("a status shown read %q", got)
	}
	text.Set("Saved 2 files")
	tt.Frame()
	if got := tt.Announcements(); !slices.Equal(got, []string{"Saved 2 files"}) {
		t.Errorf("changed status read %q, want it once", got)
	}
	made := tt.Stats().Made
	banner.Set(true)
	tt.Frame()
	banner.Set(false)
	tt.Frame()
	tt.Frame()
	if got := tt.Announcements(); len(got) != 0 {
		t.Errorf("an unchanged status was read again: %q", got)
	}
	if n := tt.Stats().Made - made; n != 1 {
		t.Errorf("the banner made %d nodes; the status must keep its own", n)
	}
	if !tt.HasExactText("Saved 2 files") {
		t.Error("the status went")
	}
}

// An empty persistent status takes no room and is read when a message
// fills it.
func TestPersistentStatusText(t *testing.T) {
	text := ui.NewSignal("")
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			ui.Text("Above")
			persistentStatusText(text.Get)
			ui.Text("Below")
		})
	}, 240, 120)
	t.Cleanup(tt.Close)
	tt.UseScreenReader()
	tt.Frame()
	above, _ := tt.Find("Above")
	below, _ := tt.Find("Below")
	if below.Y != above.Y+above.H {
		t.Errorf("the empty status took room: Above %v, Below %v", above, below)
	}
	text.Set("Uploading 2 files")
	tt.Frame()
	if got := tt.Announcements(); !slices.Equal(got, []string{"Uploading 2 files"}) {
		t.Errorf("read %q, want the message once", got)
	}
	tt.Frame()
	if got := tt.Announcements(); len(got) != 0 {
		t.Errorf("read again: %q", got)
	}
	if moved, _ := tt.Find("Below"); moved.Y <= below.Y {
		t.Errorf("the message took no room: %v", moved)
	}
}

// A transient message is announced each time it starts showing, not as its
// text changes while it shows nor as it clears.
func TestAnnounceShown(t *testing.T) {
	show := ui.NewSignal(false)
	text := ui.NewSignal("Searching")
	var shown func() bool
	tt := ui.NewTester(func() {
		shown = announceShown(show.Get, text.Get)
		ui.Show(func() bool { return shown() }, func() { ui.Text(text.Get) })
	}, 240, 120)
	t.Cleanup(tt.Close)
	tt.UseScreenReader()
	tt.Frame()
	step := func(name string, fn func(), want ...string) {
		t.Helper()
		fn()
		tt.Frame()
		if got := tt.Announcements(); !slices.Equal(got, want) {
			t.Errorf("%s: read %q, want %q", name, got, want)
		}
	}
	step("show", func() { show.Set(true) }, "Searching")
	if !shown() || !tt.HasExactText("Searching") {
		t.Error("the message does not show")
	}
	step("change while shown", func() { text.Set("Searching 3 sources") })
	step("hide", func() { show.Set(false) })
	step("empty text", func() { text.Set(""); show.Set(true) })
	if shown() {
		t.Error("an empty message shows")
	}
	step("show again", func() { text.Set("Searching again") }, "Searching again")
}
