package app

import (
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/syntax"
	site "github.com/josexy/nuxt-ui-go/internal/website"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func TestHistoryAndReference(t *testing.T) {
	r := site.Route{ID: "button", Lang: site.English}
	var history []site.Route
	var calls []string
	var results []func([]site.Entry, error)
	var stopped int
	a := New(site.NewCatalog(), site.Manifest{Base: "/test/", API: map[string]string{"button": "a.json", "input": "b.json"}}, r, "light", Host{
		Push: func(v site.Route) { history = append(history, v) },
		LoadAPI: func(path string, done func([]site.Entry, error)) func() {
			calls = append(calls, path)
			results = append(results, done)
			return func() { stopped++ }
		},
	})
	tt := ui.NewTester(a.View, 1440, 960)
	defer tt.Close()
	next := r.Page("input")
	a.Navigate(next)
	tt.Frame()
	if stopped != 1 || strings.Join(calls, " ") != "/test/a.json /test/b.json" {
		t.Fatal(stopped, calls)
	}
	results[0]([]site.Entry{{Name: "Old reference"}}, nil)
	results[1](nil, errors.New("network"))
	tt.Frame()
	if tt.HasText("Old reference") || !tt.HasText(next.Text("apiError")) {
		t.Fatal("stale reference or missing retry")
	}
	a.Navigate(next.At("api"))
	tt.Frame()
	tt.Frame()
	click(t, tt, "Retry")
	if len(results) != 3 {
		t.Fatal(calls)
	}
	a.Navigate(next.At("api"))
	tt.Frame()
	results[2]([]site.Entry{{Name: "New reference", Signature: "func Input()", Fields: []site.Field{{Name: "Label", Type: "string"}}}}, nil)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("New reference") {
		t.Fatal("missing fetched reference")
	}
	a.Navigate(next.At("api"))
	tt.Frame()
	a.Restore(next)
	tt.Frame()
	a.Restore(r)
	tt.Frame()
	a.Restore(next)
	tt.Frame()
	a.Restore(next.At("api"))
	tt.Frame()
	if len(history) != 2 || history[0] != next || history[1] != next.At("api") || len(calls) != 4 || !tt.HasText("New reference") {
		t.Fatal(history, calls)
	}
	clean(t, tt)
}

func TestSearchScope(t *testing.T) {
	a, tt := start(t, "command-palette")
	p := a.page.Peek()
	draft := p.draft.Peek()
	draft.Options = map[string]any{"CommandPaletteOptions": map[string]any{"DisableShortcut": false}}
	a.edit(p, draft)()
	tt.Frame()
	if err := p.problem.Peek(); err != "" {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyK)
	tt.Advance(time.Second)
	if !a.searchOpen.Peek() {
		t.Fatal("unfocused example took site shortcut")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	click(t, tt, "Open commands")
	tt.Advance(time.Second)
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if !tt.Focused("Open commands") {
		t.Fatal("example focus not restored")
	}
	tt.Key(ui.Ctrl, ui.KeyK)
	tt.Advance(time.Second)
	if a.searchOpen.Peek() || tt.Focused("Open commands") {
		t.Fatal("example did not handle shortcut")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if !tt.Focused("Open commands") {
		t.Fatal("keyboard shortcut did not open example")
	}
	a.Navigate(a.Route.Peek().Page("modal"))
	tt.Frame()
	click(t, tt, "Open dialog")
	tt.Advance(time.Second)
	tt.Key(ui.Ctrl, ui.KeyK)
	tt.Advance(time.Second)
	if a.searchOpen.Peek() || !tt.HasText("Edit project") {
		t.Fatal("search escaped modal scope")
	}
	clean(t, tt)
}

func TestHighlightKeepsText(t *testing.T) {
	code := "package main\n\n/* multi\nline */\nvar n = \"组件函数\"\n"
	for _, lexer := range []syntax.Tokenizer{nil, syntax.LanguageNamed("go").Tokenizer, syntax.TokenizerFunc(func(string, uint64, []syntax.Token) ([]syntax.Token, uint64) { return []syntax.Token{{End: 999}}, 0 })} {
		for _, tk := range []nui.Tokens{nui.Light(), nui.Dark()} {
			var b strings.Builder
			for _, sp := range highlight(code, lexer, tk) {
				b.WriteString(sp.Text)
			}
			if b.String() != code {
				t.Fatalf("lost text %q", b.String())
			}
		}
	}
}

func TestSiteContrast(t *testing.T) {
	luminance := func(c s.Color) float64 {
		linear := func(n uint8) float64 {
			v := float64(n) / 255
			if v <= 0.04045 {
				return v / 12.92
			}
			return math.Pow((v+0.055)/1.055, 2.4)
		}
		return 0.2126*linear(c.R) + 0.7152*linear(c.G) + 0.0722*linear(c.B)
	}
	cfg := siteTheme("system", true)
	if !cfg.DisableAnimations {
		t.Fatal("reduced motion ignored")
	}
	for name, tk := range map[string]nui.Tokens{"light": cfg.Light, "dark": cfg.Dark} {
		t.Run(name, func(t *testing.T) {
			for label, ink := range map[string]s.Color{"text": tk.Text, "hint": tk.Muted, "placeholder": tk.Dimmed, "link": tk.Primary, "border": tk.BorderAccented} {
				goal := 4.5
				if label == "border" {
					goal = 3
				}
				for _, bg := range []s.Color{tk.Background, tk.MutedBackground} {
					i, b := luminance(ink), luminance(bg)
					ratio := (max(i, b) + .05) / (min(i, b) + .05)
					t.Logf("%s #%02x%02x%02x on #%02x%02x%02x = %.2f", label, ink.R, ink.G, ink.B, bg.R, bg.G, bg.B, ratio)
					if ratio < goal {
						t.Errorf("%s contrast %.2f < %.1f", label, ratio, goal)
					}
				}
			}
		})
	}
}
func TestMobileSectionFocus(t *testing.T) {
	a := New(site.NewCatalog(), site.Manifest{}, site.Route{ID: "button", Lang: site.English}, "light", Host{})
	a.references["button"] = []site.Entry{{Name: "Button", Signature: strings.Repeat("long line\n", 100)}, {Name: "ButtonOptions", Signature: strings.Repeat("field\n", 100)}}
	tt := ui.NewTester(a.View, 360, 812)
	defer tt.Close()
	tt.Advance(time.Second)
	click(t, tt, "On this page")
	tt.Advance(time.Second)
	click(t, tt, "API reference")
	tt.Advance(time.Second)
	heading, ok := tt.Find("API reference")
	if !ok || heading.Y < 60 || heading.Y >= 96 || a.Route.Peek().Section != "api" {
		t.Fatal("anchor hidden after collapse", heading, a.Route.Peek())
	}
	for _, width := range []float32{1440, 390} {
		tt.Resize(width, 812)
		tt.Advance(time.Second)
		// The wide outline also contains "API reference". Check the
		// actual H2, not the link on the right.
		found := false
		for _, node := range tt.AccessAll() {
			if node.Role == ui.RoleHeading && node.Name == "API reference" && node.Bounds.Y >= 60 && node.Bounds.Y < 96 {
				found = true
			}
		}
		if !found {
			t.Errorf("lost the requested section at width %g", width)
		}
	}
	clean(t, tt)
}

func TestPlaygroundTabs(t *testing.T) {
	a, tt := start(t, "button")
	p := a.page.Peek()
	click(t, tt, "Save changes")
	click(t, tt, "Code")
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Save changes"); ok || !tt.HasText("Copy") {
		t.Fatal("code tab left the preview visible")
	}
	// Parameters stay beside the code and update it.
	a.quick(p, "label", "Publish")()
	tt.Frame()
	if !tt.HasText("Parameters") || !strings.Contains(p.program.Peek().snippet, "Publish") {
		t.Fatal("parameters do not reach the code")
	}
	tt.Key(0, ui.KeyRight)
	tt.Advance(time.Second)
	if p.tab.Peek() != "complete" || !tt.HasText(a.Route.Peek().Text("codeHint")) {
		t.Fatal("arrow key did not select the full program", p.tab.Peek())
	}
	click(t, tt, "Preview")
	tt.Advance(time.Second)
	if !tt.HasText("Publish") || !tt.HasText("Clicked 1 times") {
		t.Fatal("switching tabs restarted the example")
	}
	for _, tc := range []struct{ section, tab string }{{"code", "code"}, {"usage", "code"}, {"parameters", "preview"}} {
		a.Navigate(a.Route.Peek().At(tc.section))
		tt.Advance(time.Second)
		if p.tab.Peek() != tc.tab {
			t.Errorf("#%s shows %s, want %s", tc.section, p.tab.Peek(), tc.tab)
		}
	}
	// A reader's own choice survives a resize at the same address.
	click(t, tt, "Code")
	tt.Resize(390, 812)
	tt.Advance(time.Second)
	if p.tab.Peek() != "code" {
		t.Error("resize changed the tab")
	}
	clean(t, tt)
}

func TestPlaygroundLayout(t *testing.T) {
	a, tt := start(t, "")
	for _, d := range a.Demos {
		t.Run(d.ID, func(t *testing.T) {
			a.goTo(d.ID)
			for _, width := range []float32{1440, 1280, 1160, 768, 360} {
				tt.Resize(width, 960)
				tt.Frame()
				tt.Frame()
				var card, parameters ui.Rect
				for _, node := range tt.AccessAll() {
					if node.Role == ui.RoleRegion && node.Name == "Preview" {
						card = node.Bounds
					}
					if node.Role == ui.RoleHeading && node.Name == "Parameters" {
						parameters = node.Bounds
					}
				}
				if card.W == 0 || card.X < 0 || card.X+card.W > width || parameters.X+parameters.W > card.X+card.W {
					t.Fatalf("width %g: card %v, parameters %v", width, card, parameters)
				}
				// Only a phone puts the parameters below the preview.
				if beside := parameters.X > card.X+card.W/2; beside != (width > 360) {
					t.Errorf("width %g: parameters beside the preview = %v", width, beside)
				}
			}
		})
	}
	clean(t, tt)
}
