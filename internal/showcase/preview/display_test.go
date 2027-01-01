package preview

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

// redPNG is a 1×1 opaque red PNG, as the image field editor gives it.
const redPNG = "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR4nGP4z8DwHwAFAAH/iZk9HQAAAABJRU5ErkJggg=="

// named is the box of what assistive technology knows as name.
func named(t *testing.T, tt *ui.Tester, name string) ui.Rect {
	t.Helper()
	a, ok := tt.AccessNamed(name)
	if !ok {
		t.Fatalf("nothing is named %q: %v", name, tt.Texts())
	}
	return a.Bounds
}

// The Avatar preview falls back from an icon to its text to the initials
// of its name, and an image fills a root its slot enlarges.
func TestAvatarPreviewFallbacksAndImageResize(t *testing.T) {
	r := start(t, "avatar", nil)
	if !r.tt.HasExactText("AL") {
		t.Fatalf("no initials: %v", r.tt.Texts())
	}
	r.value(t, "text", "+12")
	if !r.tt.HasExactText("+12") || r.tt.HasExactText("AL") {
		t.Fatalf("the text did not replace the initials: %v", r.tt.Texts())
	}
	r.value(t, "icon", "user")
	if r.tt.HasExactText("+12") {
		t.Fatal("the icon did not replace the text")
	}
	r.set(t, func(st *showcase.Settings) {
		st.Values["chip"], st.Values["enlarge"] = true, true
		st.Options["AvatarOptions"] = map[string]any{"Image": redPNG}
	})
	b := named(t, r.tt, "Ada Lovelace")
	if b.W != 64 || b.H != 64 {
		t.Fatalf("the enlarged root is %+v", b)
	}
	for _, offset := range []float32{8, 56} {
		if got := pixelAt(r.tt, b.X+offset, b.Y+32); !near(got, color.RGBA{255, 0, 0, 255}, 8) {
			t.Fatalf("the image does not fill the enlarged root at %g: %v", offset, got)
		}
	}
	r.set(t, func(st *showcase.Settings) { st.Values["enlarge"], st.Values["chip"] = false, false })
	if b := named(t, r.tt, "Ada Lovelace"); b.W != 32 || b.H != 32 {
		t.Fatalf("clearing the slot left %+v, want MD's 32", b)
	}
	clean(t, r.tt)
}

// The AvatarGroup preview reorders its avatars, keeping them, and shows
// them all at a maximum of 0.
func TestAvatarGroupPreviewReorderAndZeroLimit(t *testing.T) {
	r := start(t, "avatar-group", nil)
	if _, ok := r.tt.AccessNamed("1 more person"); !ok {
		t.Fatalf("no overflow avatar: %v", r.tt.Texts())
	}
	if _, ok := r.tt.AccessNamed("Lin Chen"); ok {
		t.Fatal("the third avatar shows past the maximum")
	}
	n := made(r.tt, func() { click(t, r.tt, "Reverse avatars") })
	if _, ok := r.tt.AccessNamed("Ada Lovelace"); ok {
		t.Fatal("reversing did not change the visible avatars")
	}
	named(t, r.tt, "Lin Chen")
	if n > 8 {
		t.Errorf("reversing made %d nodes, more than the avatar it shows", n)
	}
	r.set(t, func(st *showcase.Settings) { st.Values["maximum"], st.Values["memberStyle"] = float64(0), true })
	if _, ok := r.tt.AccessNamed("1 more person"); ok {
		t.Fatal("a maximum of 0 kept the overflow avatar")
	}
	if named(t, r.tt, "Lin Chen").X >= named(t, r.tt, "Ada Lovelace").X {
		t.Fatal("changing the options lost the reversed order")
	}
	clean(t, r.tt)
}

// The Badge preview's avatar gives way to an icon, and an icon-only badge
// is square.
func TestBadgePreviewAvatarAndAutomaticSquare(t *testing.T) {
	r := start(t, "badge", nil)
	r.value(t, "avatar", true)
	named(t, r.tt, "Ada Lovelace")
	r.value(t, "icon", "check")
	if _, ok := r.tt.AccessNamed("Ada Lovelace"); ok {
		t.Fatal("the icon did not replace the avatar")
	}
	r.value(t, "label", "")
	// The solid badge is the only primary fill: measure it.
	primary := rgba(nui.Light().Primary)
	minX, minY, maxX, maxY := 1<<30, 1<<30, -1, -1
	im := r.tt.Image()
	for y := im.Rect.Min.Y; y < im.Rect.Max.Y; y++ {
		for x := im.Rect.Min.X; x < im.Rect.Max.X; x++ {
			if near(im.RGBAAt(x, y), primary, 4) {
				minX, minY, maxX, maxY = min(minX, x), min(minY, y), max(maxX, x), max(maxY, y)
			}
		}
	}
	if w, h := maxX-minX+1, maxY-minY+1; w < 22 || w > 24 || w != h {
		t.Fatalf("an icon-only MD badge is %d×%d, want a 24 DIP square", w, h)
	}
	clean(t, r.tt)
}

// The Chip preview's host keeps its focus as the chip hides,
// and both chips follow the text and the Indicator slot.
func TestChipPreviewHostAndStandalone(t *testing.T) {
	r := start(t, "chip", nil)
	host := "Notifications 3"
	// An inset chip covers the host's top right corner and lets the click through.
	r.value(t, "inset", true)
	b := named(t, r.tt, host)
	r.tt.ClickAt(ui.Point{X: b.X + b.W - 4, Y: b.Y + 4})
	r.tt.Frame()
	if !r.tt.HasText("Notifications opened") {
		t.Fatalf("the chip blocked its host's click: %v", r.tt.Texts())
	}
	r.value(t, "hidden", true)
	if !r.tt.Focused(host) {
		t.Fatal("hiding the chip lost the host's focus")
	}
	if r.tt.HasExactText("3") {
		t.Fatal("hidden chips still show")
	}
	r.set(t, func(st *showcase.Settings) {
		st.Values["hidden"], st.Values["styledText"], st.Values["label"] = false, true, "999+"
	})
	count := 0
	for _, text := range r.tt.Texts() {
		if text == "999+" {
			count++
		}
	}
	if count != 2 || !r.tt.Focused("Notifications 999+") {
		t.Fatalf("both chips should show the text and the focus stay: %d chips, %v", count, r.tt.Texts())
	}
	clean(t, r.tt)
}

// The Kbd preview follows its platform and its key list from All fields;
// command and win keep their symbols on every platform.
func TestKbdPreviewPlatformAndExplicitSymbols(t *testing.T) {
	r := start(t, "kbd", nil)
	r.value(t, "platform", "macos")
	if !r.tt.HasExactText("⌘") || r.tt.HasExactText("CTRL") {
		t.Fatalf("the platform did not change the primary modifier: %v", r.tt.Texts())
	}
	r.option(t, "KbdItems", []any{"command", "win", "f12"})
	for _, text := range []string{"⌘", "⊞", "F12"} {
		if !r.tt.HasExactText(text) {
			t.Fatalf("key %q missing: %v", text, r.tt.Texts())
		}
	}
	r.value(t, "platform", "windows")
	if !r.tt.HasExactText("⌘") || !r.tt.HasExactText("⊞") {
		t.Fatal("command and win changed with the platform")
	}
	clean(t, r.tt)
}

// The Badge, Kbd and Alert previews' custom neutral parameter sets the
// inverted background their neutral solid look shows, in both appearances.
func TestNeutralSolidPreviews(t *testing.T) {
	for _, id := range []string{"button", "badge", "kbd", "alert"} {
		t.Run(id, func(t *testing.T) {
			r := start(t, id, nil)
			r.set(t, func(st *showcase.Settings) {
				st.Values["color"], st.Values["variant"], st.Values["customNeutral"] = "neutral", "solid", true
			})
			for _, mode := range []string{"light", "dark"} {
				r.set(t, func(st *showcase.Settings) { st.Mode = mode })
				want := color.RGBA{126, 34, 206, 255}
				if mode == "dark" {
					want = color.RGBA{192, 132, 252, 255}
				}
				if countPixels(r.tt.Image(), func(c color.RGBA) bool { return c == want }) == 0 {
					t.Fatalf("the %s preview ignored its custom inverted background", mode)
				}
			}
			clean(t, r.tt)
		})
	}
}

// The User preview's second user activates, not while disabled; the chip
// and Body parameters reach both users.
func TestUserPreviewActivationChipAndContent(t *testing.T) {
	r := start(t, "user", nil)
	activations := r.record(t, "UserOptions2.OnActivate")
	r.value(t, "chip", true)
	count := 0
	for _, text := range r.tt.Texts() {
		if text == "3" {
			count++
		}
	}
	if count != 2 {
		t.Fatalf("the chip parameter made %d chips, want one on each user: %v", count, r.tt.Texts())
	}
	// Only the second user is a button.
	if a, ok := r.tt.AccessByRole(ui.RoleButton, "Ada Lovelace"); !ok {
		t.Fatalf("the interactive user is no button: %+v", a)
	} else {
		r.tt.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
		r.tt.Frame()
	}
	if !r.tt.HasText("Profile opened") || activations() != 1 {
		t.Fatalf("the user did not activate: %v", r.tt.Texts())
	}
	r.value(t, "disabled", true)
	a, _ := r.tt.AccessByRole(ui.RoleButton, "Ada Lovelace")
	r.tt.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
	r.tt.Key(0, ui.KeySpace)
	r.tt.Frame()
	if activations() != 1 {
		t.Fatal("a disabled user activated")
	}
	r.set(t, func(st *showcase.Settings) { st.Values["avatar"], st.Values["customBody"] = false, true })
	if r.tt.HasExactText("3") || r.tt.HasText("Maintainer") || !r.tt.HasText("Custom user content") {
		t.Fatalf("the avatar or Body parameter was ignored: %v", r.tt.Texts())
	}
	clean(t, r.tt)
}
