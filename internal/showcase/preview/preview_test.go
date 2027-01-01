package preview

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"maps"
	"reflect"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

// running is an example in a Tester, with the Config its view follows.
type running struct {
	tt      *ui.Tester
	demo    showcase.Demo
	cfg     showcase.Config
	example Example
	// calls counts the callbacks record turned on, by Binding.Field.
	calls map[string]int
}

// host is the view the website's preview window shows: the example under
// nui.App, following the Config's appearance.
func host(example Example, cfg showcase.Config, extra func()) func() {
	return func() {
		theme := nui.App(func() nui.AppConfig {
			config := cfg.Theme()
			config.Light.Motion.Reduce = true
			config.Dark.Motion.Reduce = true
			return config
		})
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() {
			if extra != nil {
				extra()
			}
			example.View(theme, cfg)
		})
	}
}

// Reapplying keyboard focus to an already focused control must not add
// a missing outline. A mouse click alone must leave the outline off.
func TestKeyboardAfterPointer(t *testing.T) {
	for _, tc := range []struct {
		id, target string
		key        ui.Key
	}{
		{"button", "Save changes", ui.KeySpace},
		{"link", "View documentation", ui.KeyEnter},
		{"toggle", "Favorite", ui.KeySpace},
		{"toggle-group", "Center", ui.KeySpace},
		{"checkbox", "All items", ui.KeySpace},
		{"radio-group", "Rust", ui.KeySpace},
		{"slider", "Volume", ui.KeyRight},
		{"listbox", "Languages", ui.KeyDown},
		{"accordion", "Usage", ui.KeySpace},
		{"collapsible", "Advanced settings", ui.KeySpace},
		{"tabs", "Settings", ui.KeySpace},
		{"timeline", "Built", ui.KeySpace},
		{"stepper", "Team", ui.KeySpace},
		{"pagination", "Next page", ui.KeySpace},
		{"breadcrumb", "Desktop", ui.KeyEnter},
		{"pin-input", "Verification code", ui.KeyLeft},
		{"calendar", "Date", ui.KeyRight},
		{"table", "NuxtUI Go", ui.KeyHome},
		{"chart", "Visits", ui.KeySpace},
		{"chart", "Weekly activity", ui.KeyRight},
		{"carousel", "Go to slide 2", ui.KeySpace},
		{"carousel", "Slides slides", ui.KeyRight},
		{"marquee", "Technologies", ui.KeySpace},
		{"splitter", "Panel divider", ui.KeyRight},
		{"sidebar", "Resize sidebar", ui.KeyLeft},
		{"sidebar", "Toggle sidebar", ui.KeySpace},
		{"footer-columns", "Components", ui.KeyEnter},
	} {
		t.Run(tc.id+"/"+tc.target, func(t *testing.T) {
			tt := start(t, tc.id, nil).tt
			render := func() []byte {
				tt.MoveTo(ui.Point{X: 4, Y: 4})
				tt.Advance(time.Second)
				return tt.Image().Pix
			}
			press := func() {
				if tc.id == "listbox" {
					click(t, tt, "Go")
				} else if tc.id == "carousel" && tc.target == "Slides slides" {
					// The center of the current slide contains its Remove button.
					r, ok := tt.Find(tc.target)
					if !ok {
						t.Fatal("missing carousel viewport")
					}
					tt.ClickAt(ui.Point{X: r.Center().X, Y: r.Y + 10})
				} else {
					click(t, tt, tc.target)
				}
				if !tt.Focused(tc.target) {
					t.Fatalf("missing focus on %s", tc.target)
				}
			}
			press()
			tt.MoveTo(ui.Point{X: 4, Y: 4})
			tt.Key(0, tc.key)
			keys := render()
			if !tt.Focused(tc.target) {
				t.Fatalf("key moved focus away from %s", tc.target)
			}
			if err := tt.Focus(tc.target); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(keys, render()) {
				t.Error("key after click left focus invisible")
			}
			// Compare pointer and keyboard with the same value and no hover.
			press()
			mouse := render()
			if err := tt.Focus(tc.target); err != nil {
				t.Fatal(err)
			}
			if bytes.Equal(mouse, render()) {
				t.Error("pointer and keyboard indicators are indistinguishable")
			}
			clean(t, tt)
		})
	}
}

func TestNativePanelKeyboardIndicator(t *testing.T) {
	for _, tc := range []struct {
		id, panel, control string
		key                ui.Key
	}{
		{"calendar", "Date", "Next month", ui.KeySpace},
		{"color-picker", "Saturation and brightness", "Hue", ui.KeyRight},
		{"color-picker", "Saturation and brightness", "Red", ui.KeySpace},
	} {
		t.Run(tc.control, func(t *testing.T) {
			tt := start(t, tc.id, nil).tt
			r, ok := tt.Find(tc.panel)
			if !ok {
				t.Fatal("missing panel")
			}
			// Sample just outside the top edge, away from the changing contents.
			edge := func() color.RGBA {
				tt.MoveTo(ui.Point{X: 4, Y: 4})
				tt.Advance(time.Second)
				return pixelAt(tt, r.Center().X, r.Y-2)
			}
			plain := edge()
			click(t, tt, tc.control)
			if edge() != plain {
				t.Error("pointer outlined the panel")
			}
			tt.Key(0, tc.key)
			if !tt.Focused(tc.control) || edge() == plain {
				t.Error("keyboard lost focus or its indicator")
			}
			tt.Key(0, ui.KeyTab)
			if edge() != plain {
				t.Error("panel outline persisted after Tab")
			}
			clean(t, tt)
		})
	}
}

func TestOverlayDismissalRestoresKeyboardIndicator(t *testing.T) {
	for _, tc := range []struct{ id, open, close string }{
		{"modal", "Open dialog", "Close Edit project"},
		{"slideover", "Open panel", "Done"},
		{"drawer", "Open drawer", "Done"},
		{"dropdown-menu", "Actions", "Edit"},
		{"context-menu", "Right click here", "Edit"},
		{"navigation-menu", "Settings", "Members"},
		{"popover", "Open details", "Close"},
		{"header", "Open composed header menu", "Close Header navigation"},
		{"command-palette", "Open commands", "Close Command palette"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			tt := start(t, tc.id, nil).tt
			for _, keyboard := range []bool{false, true} {
				if tc.id == "context-menu" {
					click(t, tt, tc.open)
					if err := tt.RightClick(tc.open); err != nil {
						t.Fatal(err)
					}
				} else {
					click(t, tt, tc.open)
				}
				tt.Advance(time.Second)
				if _, ok := tt.Find(tc.close); !ok {
					t.Fatalf("no %s", tc.close)
				}
				if keyboard {
					tt.Key(0, ui.KeyEscape)
				} else {
					click(t, tt, tc.close)
				}
				tt.MoveTo(ui.Point{X: 4, Y: 4})
				tt.Advance(time.Second)
				if !tt.Focused(tc.open) {
					t.Fatalf("keyboard=%v: focus did not return to %s", keyboard, tc.open)
				}
				got := tt.Image()
				if err := tt.Focus(tc.open); err != nil {
					t.Fatal(err)
				}
				tt.Advance(time.Second)
				if bytes.Equal(got.Pix, tt.Image().Pix) != keyboard {
					t.Errorf("wrong return indicator after keyboard=%v", keyboard)
				}
			}
			clean(t, tt)
		})
	}
}

func start(t *testing.T, id string, extra func()) *running {
	t.Helper()
	demo, ok := showcase.Find(id)
	if !ok {
		t.Fatalf("no example %s", id)
	}
	settings, err := demo.Normalize(showcase.Settings{Locale: "en"})
	if err != nil {
		t.Fatal(err)
	}
	example, err := New(id)
	if err != nil {
		t.Fatal(err)
	}
	cfg := demo.NewConfig(settings)
	r := &running{demo: demo, cfg: cfg, example: example, calls: map[string]int{}}
	example.SetReport(func(name string, _ []string) { r.calls[name]++ })
	r.tt = ui.NewTester(host(example, cfg, extra), 760, float32(max(demo.Height, 240)))
	t.Cleanup(func() {
		r.tt.Close()
		example.Dispose()
	})
	return r
}

// set changes the example's settings as the website does: validated, then
// applied to the Config the view follows.
func (r *running) set(t *testing.T, change func(*showcase.Settings)) {
	t.Helper()
	settings := r.cfg.Settings()
	change(&settings)
	for name := range r.calls {
		binding, field, _ := strings.Cut(name, ".")
		patch, _ := settings.Options[binding].(map[string]any)
		patch = maps.Clone(patch)
		if patch == nil {
			patch = map[string]any{}
		}
		patch[field] = map[string]any{"mode": "record"}
		settings.Options[binding] = patch
	}
	normalized, err := r.demo.Normalize(settings)
	if err != nil {
		t.Fatal(err)
	}
	r.cfg.Set(normalized)
	r.tt.Frame()
	r.tt.Advance(time.Second) // past colour transitions, which reduced motion keeps
}

// record counts the calls of a callback, named Binding.Field as in the event
// log: the examples show values and results, not how often callbacks ran.
// Recording wraps the example's own callback and outlasts later options.
func (r *running) record(t *testing.T, name string) func() int {
	t.Helper()
	r.calls[name] = 0
	r.set(t, func(*showcase.Settings) {})
	return func() int { return r.calls[name] }
}

func (r *running) value(t *testing.T, key string, v any) {
	t.Helper()
	r.set(t, func(s *showcase.Settings) { s.Values[key] = v })
}

func (r *running) option(t *testing.T, id string, patch any) {
	t.Helper()
	r.set(t, func(s *showcase.Settings) {
		if patch == nil {
			delete(s.Options, id)
		} else {
			s.Options[id] = patch
		}
	})
}

func clean(t testing.TB, tt *ui.Tester) {
	t.Helper()
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("reads never followed: %v", u)
	}
	if w := tt.OwnedWrites(); len(w) > 0 {
		t.Errorf("writes outside handlers: %v", w)
	}
	if e := tt.StaticEffects(); len(e) > 0 {
		t.Errorf("effects that never run again: %v", e)
	}
	if m := tt.DisposedMemos(); len(m) > 0 {
		t.Errorf("disposed memos: %v", m)
	}
}

func made(tt *ui.Tester, fn func()) int {
	before := tt.Stats().Made
	fn()
	return tt.Stats().Made - before
}

func click(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	a, ok := tt.AccessNamed(name)
	if !ok {
		t.Fatalf("nothing is named %q: %v", name, tt.Texts())
	}
	if a.Offscreen || a.Bounds.Empty() {
		t.Fatalf("cannot click %q outside the viewport: shown %v, layout %v", name, a.Bounds, a.UnclippedBounds)
	}
	tt.ClickAt(a.Bounds.Center())
	tt.Frame()
}

func rgba(c s.Color) color.RGBA { return color.RGBA{c.R, c.G, c.B, 255} }

func pixelAt(tt *ui.Tester, x, y float32) color.RGBA {
	return tt.Image().RGBAAt(int(x), int(y))
}

func near(a, b color.RGBA, tol int) bool {
	d := func(x, y uint8) int { return max(int(x)-int(y), int(y)-int(x)) }
	return d(a.R, b.R) <= tol && d(a.G, b.G) <= tol && d(a.B, b.B) <= tol
}

func countPixels(im *image.RGBA, ok func(color.RGBA) bool) int {
	n := 0
	for i := 0; i+3 < len(im.Pix); i += 4 {
		if ok(color.RGBA{im.Pix[i], im.Pix[i+1], im.Pix[i+2], im.Pix[i+3]}) {
			n++
		}
	}
	return n
}

// Every example builds, follows each value its quick parameters offer in
// place, and reads only where MyGo follows.
func TestEveryExampleBuildsAndFollowsItsParameters(t *testing.T) {
	for _, demo := range showcase.Catalog() {
		t.Run(demo.ID, func(t *testing.T) {
			r := start(t, demo.ID, nil)
			r.set(t, func(s *showcase.Settings) { s.Mode = "dark" })
			if r.tt.Image().Bounds().Empty() {
				t.Fatal("empty render")
			}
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
				case "number", "integer":
					values = append(values, control.Min, control.Max)
				case "text":
					values = append(values, "", "中文 \"quoted\"")
				}
				for _, v := range values {
					if v == control.Default {
						continue
					}
					r.value(t, control.Key, v)
					_ = r.tt.Image()
				}
				r.value(t, control.Key, control.Default)
			}
			clean(t, r.tt)
		})
	}
}

// Scenario "Count survives a colour change", and "Count survives a palette
// change": the preview restyles the same element, keeping its state.
func TestCountSurvivesAColourChange(t *testing.T) {
	r := start(t, "button", nil)
	for range 3 {
		click(t, r.tt, "Save changes")
	}
	if !r.tt.HasText("Clicked 3 times") {
		t.Fatalf("three clicks: %v", r.tt.Texts())
	}
	r.tt.MoveTo(ui.Point{X: 700, Y: 200}) // off the button, so it rests
	r.tt.Advance(time.Second)
	before, _ := r.tt.AccessNamed("Save changes")
	restyled := r.tt.Stats().Restyled
	if n := made(r.tt, func() { r.value(t, "color", "error") }); n != 0 {
		t.Errorf("a colour change made %d elements, want the button restyled", n)
	}
	if r.tt.Stats().Restyled == restyled {
		t.Error("the colour change restyled nothing")
	}
	after, _ := r.tt.AccessNamed("Save changes")
	if after.Bounds != before.Bounds || !r.tt.HasText("Clicked 3 times") {
		t.Fatalf("the colour change lost the count or moved the button: %v", r.tt.Texts())
	}
	if got := pixelAt(r.tt, after.Bounds.X+after.Bounds.W/2, after.Bounds.Y+2); !near(got, rgba(nui.Light().Error), 12) {
		t.Errorf("button background %v, want Error %v", got, rgba(nui.Light().Error))
	}
	r.set(t, func(s *showcase.Settings) { s.Primary, s.Mode = "black", "dark" })
	r.set(t, func(s *showcase.Settings) { s.Primary, s.Mode = "blue", "light" })
	if !r.tt.HasText("Clicked 3 times") {
		t.Fatal("a palette change lost the count")
	}
	click(t, r.tt, "Save changes")
	if !r.tt.HasText("Clicked 4 times") {
		t.Fatal("the button stopped counting after the changes")
	}
	r.value(t, "disabled", true)
	click(t, r.tt, "Save changes")
	if !r.tt.HasText("Clicked 4 times") {
		t.Fatal("a disabled button activated")
	}
	clean(t, r.tt)
}

// Scenario "Typed text survives a structural change", for the framework: an
// All fields change that adds a part to the component makes only that part,
// keeping the rest of the preview with its typed text and focus.
func TestTypedTextSurvivesAStructuralChange(t *testing.T) {
	draft := ui.NewSignal("")
	r := start(t, "button", func() { ui.TextInput(draft).Label("Draft") })
	if err := r.tt.Focus("Draft"); err != nil {
		t.Fatal(err)
	}
	r.tt.Type("Draft stays")
	n := made(r.tt, func() { r.option(t, "ButtonOptions", map[string]any{"Leading": "check"}) })
	if n == 0 || n > 3 {
		t.Errorf("adding the leading icon made %d elements, want only the icon", n)
	}
	if draft.Peek() != "Draft stays" || !r.tt.Focused("Draft") {
		t.Fatalf("the change lost the draft (%q) or the focus", draft.Peek())
	}
	r.tt.Type("!")
	if draft.Peek() != "Draft stays!" {
		t.Fatalf("typing after the change: %q", draft.Peek())
	}
	clean(t, r.tt)
}

// Scenario "Set a slot background": the root slot's background is the Info
// colour, following the appearance.
func TestSetASlotBackground(t *testing.T) {
	r := start(t, "button", nil)
	r.option(t, "ButtonOptions", map[string]any{"Slots": map[string]any{"root": map[string]any{"Background": "Info"}}})
	b, _ := r.tt.AccessNamed("Save changes")
	if got, want := pixelAt(r.tt, b.Bounds.X+b.Bounds.W/2, b.Bounds.Y+2), rgba(nui.Light().Info); !near(got, want, 10) {
		t.Errorf("button background %v, want Info %v", got, want)
	}
	r.set(t, func(s *showcase.Settings) { s.Mode = "dark" })
	if got, want := pixelAt(r.tt, b.Bounds.X+b.Bounds.W/2, b.Bounds.Y+2), rgba(nui.Dark().Info); !near(got, want, 10) {
		t.Errorf("dark button background %v, want the dark Info %v", got, want)
	}
	clean(t, r.tt)
}

// Scenario "Clearing the last property": once its only property is reset,
// the slot goes and the button has nui's radius again.
func TestClearingTheLastSlotProperty(t *testing.T) {
	r := start(t, "button", nil)
	r.value(t, "color", "primary")
	b, _ := r.tt.AccessNamed("Save changes")
	corner := func() color.RGBA { return pixelAt(r.tt, b.Bounds.X+0.5, b.Bounds.Y+0.5) }
	rounded := corner()
	r.option(t, "ButtonOptions", map[string]any{"Slots": map[string]any{"root": map[string]any{"Radius": 0}}})
	if square := corner(); near(square, rounded, 8) {
		t.Fatalf("a radius of 0 left the corner %v", square)
	}
	r.option(t, "ButtonOptions", map[string]any{"Slots": map[string]any{"root": map[string]any{}}})
	if got := corner(); !near(got, rounded, 4) {
		t.Errorf("after clearing the radius the corner is %v, want nui's %v", got, rounded)
	}
	clean(t, r.tt)
}

// Each slot the editor offers for a migrated component is one the component
// styles: a background and text colour there change its pixels.
func TestSlotListsMatchTheComponents(t *testing.T) {
	magenta := s.RGB(255, 0, 255)
	theme := nui.Fixed(nui.Light())
	samples := []struct {
		options string
		view    func(nui.Slots)
	}{
		{"ButtonOptions", func(sl nui.Slots) {
			nui.Button(theme, "Go", nui.ButtonOptions{Leading: lucide.Check(), Trailing: lucide.Plus(), Slots: sl})
		}},
		{"LinkOptions", func(sl nui.Slots) { nui.Link(theme, "Docs", nui.LinkOptions{Slots: sl}) }},
		{"IconOptions", func(sl nui.Slots) {
			nui.Icon(theme, lucide.Check(), nui.IconOptions{Slots: sl})
		}},
		{"AvatarOptions", func(sl nui.Slots) {
			// One avatar of each kind: initials, an icon and a clear image.
			for i, a := range []nui.AvatarOptions{{Text: "AL"}, {Icon: lucide.User()}, {Image: clearImage(t)}} {
				a.Slots = sl
				nui.Button(theme, "", nui.ButtonOptions{AccessibleLabel: "Avatar " + string(rune('A'+i)), Avatar: &a})
			}
		}},
		{"BadgeOptions", func(sl nui.Slots) {
			nui.Badge(theme, "New", nui.BadgeOptions{Leading: lucide.Check(), Trailing: lucide.Plus(), Slots: sl})
		}},
		{"AvatarGroupOptions", func(sl nui.Slots) {
			nui.AvatarGroup(theme, []nui.AvatarItem{{ID: "a", Avatar: nui.AvatarOptions{Text: "A"}}, {ID: "b", Avatar: nui.AvatarOptions{Text: "B"}}}, nui.AvatarGroupOptions{Slots: sl})
		}},
		{"ChipOptions", func(sl nui.Slots) {
			nui.Chip(theme, nui.ChipOptions{Text: "3", Slots: sl}, func() {
				ui.Box().Style(s.Width(40), s.Height(24))
			})
		}},
		{"KbdOptions", func(sl nui.Slots) {
			nui.Kbd(theme, []string{"Ctrl", "K"}, nui.KbdOptions{Slots: sl})
		}},
		{"ContainerOptions", func(sl nui.Slots) {
			nui.Container(theme, nui.ContainerOptions{Slots: sl}, func() { ui.Text("Inside") })
		}},
		{"CardOptions", func(sl nui.Slots) {
			nui.Card(theme, nui.CardOptions{Title: "Title", Description: "Text", Footer: func() { ui.Text("Foot") }, Slots: sl}, func() { ui.Text("Body") }).Style(s.Width(160))
		}},
		{"SeparatorOptions", func(sl nui.Slots) {
			// The label and the icon are each other's alternatives: one of each.
			ui.Column().Style(s.Width(160)).Children(func() {
				nui.Separator(theme, nui.SeparatorOptions{Label: "Or", Slots: sl})
				nui.Separator(theme, nui.SeparatorOptions{Icon: lucide.Check(), Slots: sl})
			})
		}},
		{"UserOptions", func(sl nui.Slots) {
			nui.User(theme, nui.UserOptions{Name: "Ada", Description: "Maintainer", Avatar: nui.AvatarOptions{Text: "AL"}, Slots: sl})
		}},
		{"AlertOptions", func(sl nui.Slots) {
			nui.Alert(theme, nui.AlertOptions{Title: "Saved", Description: "Ready", Icon: lucide.Info(), OnClose: func() {}, Actions: func() { ui.Text("Act") }, Slots: sl}).Style(s.Width(180))
		}},
		{"EmptyOptions", func(sl nui.Slots) {
			nui.Empty(theme, nui.EmptyOptions{Title: "None", Description: "Yet", Icon: lucide.Folder(), Actions: func() { ui.Text("Act") }, Footer: func() { ui.Text("Foot") }, Slots: sl}).Style(s.Width(180))
		}},
		{"SkeletonOptions", func(sl nui.Slots) {
			nui.Skeleton(theme, nui.SkeletonOptions{Slots: sl})
		}},
		{"ProgressOptions", func(sl nui.Slots) {
			nui.Progress(theme, 50, nui.ProgressOptions{Slots: sl}).Style(s.Width(160))
		}},
		{"ProgressGroupOptions", func(sl nui.Slots) {
			nui.ProgressGroup(theme, []nui.ProgressSegment{{ID: "a", Label: "A", Value: 40, Icon: lucide.Check()}, {ID: "b", Label: "B", Value: 20}}, nui.ProgressGroupOptions{Slots: sl}).Style(s.Width(160))
		}},
		{"ToggleButtonOptions", func(sl nui.Slots) {
			nui.Toggle(theme, ui.NewSignal(false), nui.ToggleButtonOptions{Label: "Bold", Leading: lucide.Check(), Trailing: lucide.Plus(), Slots: sl})
		}},
		{"ToggleGroupOptions", func(sl nui.Slots) {
			nui.ToggleGroup(theme, ui.NewSignal("a"), []nui.ToggleGroupItem[string]{{Value: "a", Label: "A", Leading: lucide.Check(), Trailing: lucide.Plus()}}, nui.ToggleGroupOptions{Slots: sl})
		}},
		{"ToggleGroupItem[string]", func(sl nui.Slots) {
			nui.ToggleGroup(theme, ui.NewSignal("a"), []nui.ToggleGroupItem[string]{{Value: "a", Label: "A", Leading: lucide.Check(), Trailing: lucide.Plus(), Slots: sl}}, nui.ToggleGroupOptions{})
		}},
		{"InputOptions", func(sl nui.Slots) {
			nui.Input(theme, ui.NewSignal("Text"), nui.InputOptions{Label: "Field", Leading: lucide.Check(), Trailing: lucide.Plus(), Slots: sl})
		}},
		{"TextareaOptions", func(sl nui.Slots) {
			nui.Textarea(theme, ui.NewSignal("Text"), nui.TextareaOptions{Label: "Notes", Leading: lucide.Check(), Trailing: lucide.Plus(), Slots: sl})
		}},
		{"FormFieldOptions", func(sl nui.Slots) {
			ui.Column().Style(s.Width(180)).Children(func() {
				for _, err := range []string{"", "Error"} {
					nui.FormField(theme, nui.FormFieldOptions{Label: "Label", Hint: "Hint", Description: "Description", Help: "Help", Error: err, Slots: sl}, func(nui.Theme) { ui.Text("Body") })
				}
			})
		}},
		{"FieldGroupOptions", func(sl nui.Slots) {
			nui.FieldGroup(theme, nui.FieldGroupOptions{Slots: sl}, []nui.FieldGroupItem{{ID: "text", Build: func(nui.Theme) ui.Element { return ui.Text("Item") }}}).Style(s.Padding(8))
		}},
		{"ScrollAreaOptions", func(sl nui.Slots) {
			nui.ScrollArea(theme, nui.ScrollAreaOptions{Slots: sl}, func() { ui.Text("Content") }).Style(s.Width(180), s.Height(120), s.Padding(8))
		}},
		{"ListboxOptions", func(sl nui.Slots) {
			// Rows of each kind with a search field, a loading list and an
			// empty one.
			items := []nui.ListboxItem{{ID: "h", Label: "Head", Kind: nui.ListboxLabel}, {ID: "a", Label: "A", Description: "D", Icon: lucide.Check()}, {ID: "s", Kind: nui.ListboxSeparator}, {ID: "b", Label: "B"}}
			d := nui.Decoration{Slots: sl}
			ui.Column().Children(func() {
				nui.Listbox(theme, ui.NewSignal("a"), items, nui.ListboxOptions{Label: "Rows", Filter: true, Height: 150, Decoration: d}).Style(s.Width(150))
				ui.Row().Children(func() {
					nui.Listbox(theme, ui.NewSignal(""), items, nui.ListboxOptions{Label: "Loading", Loading: true, Height: 60, Decoration: d}).Style(s.Width(75))
					nui.Listbox(theme, ui.NewSignal(""), []nui.ListboxItem(nil), nui.ListboxOptions{Label: "Empty", Height: 60, Decoration: d}).Style(s.Width(75))
				})
			})
		}},
		{"ListboxItemOptions", func(sl nui.Slots) {
			o := &nui.ListboxItemOptions{Slots: sl}
			items := []nui.ListboxItem{{ID: "h", Label: "Head", Kind: nui.ListboxLabel, Options: o}, {ID: "a", Label: "A", Description: "D", Icon: lucide.Check(), Options: o}, {ID: "s", Kind: nui.ListboxSeparator, Options: o}}
			nui.Listbox(theme, ui.NewSignal("a"), items, nui.ListboxOptions{Label: "Rows", Height: 150}).Style(s.Width(150))
		}},
		{"ProgressSegment", func(sl nui.Slots) {
			// One segment with an icon, one with a dot.
			nui.ProgressGroup(theme, []nui.ProgressSegment{{ID: "a", Label: "A", Value: 40, Icon: lucide.Check(), Slots: sl}, {ID: "b", Label: "B", Value: 20, Slots: sl}}, nui.ProgressGroupOptions{}).Style(s.Width(160))
		}},
	}
	if kind := showcase.Schemas()["nui.Slots"].Kind; kind != "slots" {
		t.Fatalf("the Slots editor is %q", kind)
	}
	for _, sm := range samples {
		t.Run(sm.options, func(t *testing.T) {
			slots := showcase.SlotsOf(sm.options)
			if len(slots) == 0 {
				t.Fatal("no slots listed")
			}
			render := func(sl nui.Slots) []byte {
				tt := ui.NewTester(func() {
					ui.Row().Style(s.Padding(8)).Children(func() { sm.view(sl) })
				}, 200, 240)
				defer tt.Close()
				return tt.Image().Pix
			}
			plain := render(nil)
			for _, slot := range slots {
				if reflect.DeepEqual(render(nui.Slots{nui.Slot(slot): s.Of(s.Background(magenta), s.TextColor(magenta))}), plain) {
					t.Errorf("slot %s changed nothing", slot)
				}
			}
		})
	}
}

// clearImage is a transparent bitmap, through which an image slot's
// background shows.
func clearImage(t *testing.T) *ui.Bitmap {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewNRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	bitmap, err := ui.DecodeBitmap(b.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	return bitmap
}

// The Button's avatar gives way to a leading icon or loader, and stays
// beside a trailing loader; a loading button takes no clicks.
func TestButtonPreviewAvatarAndLoaderPriority(t *testing.T) {
	r := start(t, "button", nil)
	r.value(t, "avatar", true)
	if !r.tt.HasText("AL") {
		t.Fatalf("the avatar parameter showed no avatar: %v", r.tt.Texts())
	}
	click(t, r.tt, "Save changes")
	if !r.tt.HasText("Clicked 1 times") {
		t.Fatal("the button with an avatar did not count")
	}
	r.value(t, "icon", "check")
	if r.tt.HasText("AL") {
		t.Fatal("a leading icon did not replace the avatar")
	}
	r.set(t, func(s *showcase.Settings) { s.Values["icon"], s.Values["loading"] = "none", true })
	if r.tt.HasText("AL") {
		t.Fatal("a leading loader did not replace the avatar")
	}
	r.value(t, "loadingTrailing", true)
	if !r.tt.HasText("AL") {
		t.Fatal("a trailing loader removed the avatar")
	}
	click(t, r.tt, "Save changes")
	if !r.tt.HasText("Clicked 1 times") {
		t.Fatal("a loading button counted a click")
	}
	r.value(t, "loading", false)
	click(t, r.tt, "Save changes")
	if !r.tt.HasText("Clicked 2 times") {
		t.Fatal("the button did not count after loading")
	}
	clean(t, r.tt)
}

// A Link reports its activation, opens nothing, and ignores clicks while
// disabled.
func TestLinkPreviewActivation(t *testing.T) {
	r := start(t, "link", nil)
	r.value(t, "disabled", true)
	click(t, r.tt, "View documentation")
	if r.tt.HasText("Link activated") {
		t.Fatal("a disabled link activated")
	}
	r.value(t, "disabled", false)
	click(t, r.tt, "View documentation")
	if !r.tt.HasText("Link activated") {
		t.Fatalf("a click: %v", r.tt.Texts())
	}
	if urls := r.tt.OpenedURLs(); len(urls) > 0 {
		t.Fatalf("the preview opened %v", urls)
	}
	clean(t, r.tt)
}

// The App example's Disable animations parameter sets AppConfig's field, in
// the preview and in the copied program.
func TestAppDisableAnimationsSetsTheConfiguration(t *testing.T) {
	r := start(t, "app", nil)
	if r.cfg.Theme().DisableAnimations {
		t.Fatal("animations start disabled")
	}
	r.value(t, "disableAnimations", true)
	if !r.cfg.Theme().DisableAnimations {
		t.Fatal("the parameter did not reach the configuration")
	}
	_, full, err := r.demo.Source(r.cfg.Settings())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(full, "\tconfig.DisableAnimations = true\n") {
		t.Fatalf("the program does not disable animations:\n%s", full)
	}
	clean(t, r.tt)
}

// A reset, as the website's preview window makes it, shows a new example in
// place of the old: its state starts over, and the old one is disposed.
func TestResetStartsANewExample(t *testing.T) {
	demo, _ := showcase.Find("button")
	settings, err := demo.Normalize(showcase.Settings{Locale: "en"})
	if err != nil {
		t.Fatal(err)
	}
	cfg := demo.NewConfig(settings)
	first, err := New("button")
	if err != nil {
		t.Fatal(err)
	}
	current, run := first, ui.NewSignal(0)
	tt := ui.NewTester(func() {
		theme := nui.App(cfg.Theme)
		ui.Column().Children(func() {
			ui.DynamicOn(run.Get, func(int) { current.View(theme, cfg) })
		})
	}, 760, 240)
	defer tt.Close()
	tt.Frame()
	click(t, tt, "Save changes")
	if !tt.HasText("Clicked 1 times") {
		t.Fatalf("a click: %v", tt.Texts())
	}
	next, err := New("button")
	if err != nil {
		t.Fatal(err)
	}
	current = next
	run.Set(run.Peek() + 1)
	tt.Frame()
	if !tt.HasText("Clicked 0 times") {
		t.Fatalf("the reset kept the old state: %v", tt.Texts())
	}
	click(t, tt, "Save changes")
	if !tt.HasText("Clicked 1 times") {
		t.Fatal("the new example does not count")
	}
	clean(t, tt)
}

// The Button note's claim: the loader takes the TextColor of the Leading
// slot, or of Trailing with LoadingTrailing.
func TestSlotTextColorRecoloursTheLoader(t *testing.T) {
	theme := nui.Fixed(nui.Light())
	for _, tc := range []struct {
		name     string
		trailing bool
		slot     nui.Slot
	}{{"leading", false, nui.Leading}, {"trailing", true, nui.Trailing}} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				nui.Button(theme, "Saving", nui.ButtonOptions{Loading: true, LoadingTrailing: tc.trailing, Variant: nui.Outline, Animate: nui.Set(false),
					Slots: nui.Slots{tc.slot: s.TextColor(s.RGB(255, 0, 255))}})
			}, 200, 60)
			defer tt.Close()
			// A loading button is disabled, which MyGo draws at half
			// opacity: the loader is magenta over white.
			faded := color.RGBA{255, 128, 255, 255}
			if countPixels(tt.Image(), func(c color.RGBA) bool { return near(c, faded, 24) }) < 10 {
				t.Fatal("the loader kept nui's colour")
			}
			clean(t, tt)
		})
	}
}
