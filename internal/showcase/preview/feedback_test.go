package preview

import (
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

// The Alert preview's action keeps its focus as the avatar and orientation
// change, its close button follows the close controls and reports each
// close once, and the app shows the alert again.
func TestAlertPreviewActionsCloseAndLayout(t *testing.T) {
	r := start(t, "alert", nil)
	closes := r.record(t, "AlertOptions.OnClose")
	click(t, r.tt, "Review changes")
	if !r.tt.HasText("Changes reviewed") || closes() != 0 {
		t.Fatalf("the action did not run: %v", r.tt.Texts())
	}
	r.set(t, func(st *showcase.Settings) { st.Values["avatar"], st.Values["orientation"] = true, "horizontal" })
	if !r.tt.HasText("Ada Lovelace") || !r.tt.Focused("Review changes") {
		t.Fatal("the avatar and orientation changes lost the action's focus")
	}
	label := "Dismiss Changes saved"
	r.value(t, "closeDisabled", true)
	click(t, r.tt, label)
	if !r.tt.HasText("Review changes") {
		t.Fatal("a disabled close button hid the alert")
	}
	r.set(t, func(st *showcase.Settings) { st.Values["closeDisabled"], st.Values["customCloseIcon"] = false, true })
	click(t, r.tt, label)
	if r.tt.HasText("Review changes") || closes() != 1 {
		t.Fatalf("close did not hide the alert and report once: %v", r.tt.Texts())
	}
	click(t, r.tt, "Reopen notice")
	if !r.tt.HasText("Review changes") || closes() != 1 {
		t.Fatal("reopening did not show the alert, or reported a close")
	}
	// A recorded OnClose is a handler too, and would keep the button.
	delete(r.calls, "AlertOptions.OnClose")
	r.option(t, "AlertOptions", nil)
	r.value(t, "closable", false)
	if _, ok := r.tt.AccessNamed(label); ok {
		t.Fatal("turning close off left the close button")
	}
	clean(t, r.tt)
}

// The Empty preview's custom header and body replace the defaults and update
// the same footer, and its leading part follows the avatar, icon, loading
// and slot controls.
func TestEmptyPreviewBuildersAvatarAndActions(t *testing.T) {
	r := start(t, "empty", nil)
	click(t, r.tt, "Create project")
	if !r.tt.HasText("Project created") {
		t.Fatal("the default action did not update the footer")
	}
	r.set(t, func(st *showcase.Settings) { st.Values["customHeader"], st.Values["customBody"] = true, true })
	if !r.tt.HasText("Custom header content") || r.tt.HasText("No projects yet") || r.tt.HasText("Create project") {
		t.Fatalf("the custom header and body did not replace the defaults: %v", r.tt.Texts())
	}
	r.example.(*emptyExample).Created.Set(false)
	click(t, r.tt, "Complete custom body")
	if !r.tt.HasText("Project created") {
		t.Fatal("the custom body did not update the footer")
	}
	r.set(t, func(st *showcase.Settings) {
		st.Values["customHeader"], st.Values["customBody"] = false, false
		st.Values["avatar"], st.Values["icon"], st.Values["size"] = true, false, "xl"
	})
	if a := named(t, r.tt, "Empty preview avatar"); a.W != 48 || a.H != 48 || !r.tt.HasText("NU") {
		t.Fatalf("the avatar or size control was ignored: %+v %v", a, r.tt.Texts())
	}
	r.value(t, "icon", true)
	if r.tt.HasText("NU") {
		t.Fatal("the empty state's icon did not take the text avatar's place")
	}
	r.set(t, func(st *showcase.Settings) {
		st.Values["avatar"], st.Values["icon"], st.Values["loading"] = true, false, true
	})
	if r.tt.HasText("NU") || !r.tt.HasText("Project created") {
		t.Fatal("loading lost its priority or the footer's result")
	}
	// The turning spinner is anti-aliased: count the pixels near the color.
	want := rgba(nui.Light().Error)
	red := func() int { return countPixels(r.tt.Image(), func(c color.RGBA) bool { return near(c, want, 40) }) }
	if n := red(); n != 0 {
		t.Fatalf("%d red pixels before the Leading slot is set", n)
	}
	r.value(t, "loadingColor", true)
	if red() == 0 {
		t.Fatal("the Leading slot did not color the spinner")
	}
	clean(t, r.tt)
}

// The Progress preview's maximum, neutral color and direction reach the
// painted bar, which follows them without making anything.
func TestProgressPreviewMaximumDirectionAndNeutral(t *testing.T) {
	r := start(t, "progress", nil)
	r.set(t, func(st *showcase.Settings) {
		st.Values["max"], st.Values["value"] = float64(200), float64(50)
		st.Values["color"], st.Values["customNeutral"] = "neutral", true
	})
	for _, mode := range []string{"light", "dark"} {
		r.set(t, func(st *showcase.Settings) { st.Mode, st.Values["inverted"] = mode, false })
		b := named(t, r.tt, "Progress")
		y := b.Y + b.H/2
		fill, rest := pixelAt(r.tt, b.X+b.W*.1, y), pixelAt(r.tt, b.X+b.W*.5, y)
		want := color.RGBA{126, 34, 206, 255}
		if mode == "dark" {
			want = color.RGBA{192, 132, 252, 255}
		}
		if fill != want || fill == rest {
			t.Fatalf("%s: the maximum or neutral color was ignored: %v / %v", mode, fill, rest)
		}
		if n := made(r.tt, func() { r.value(t, "inverted", true) }); n != 0 {
			t.Fatalf("inverting made %d elements", n)
		}
		if pixelAt(r.tt, b.X+b.W*.1, y) != rest || pixelAt(r.tt, b.X+b.W*.9, y) != fill {
			t.Fatalf("%s: inverting did not reverse the bar", mode)
		}
	}
	if n := made(r.tt, func() { r.value(t, "value", float64(80)) }); n != 0 {
		t.Fatalf("a new value made %d elements", n)
	}
	clean(t, r.tt)
}

// The ProgressGroup preview's maximum updates the legend in place, the
// neutral color and a segment's Slots reach the track, and the track stays
// without segments.
func TestProgressGroupPreviewColorsMaximumAndEmptyItems(t *testing.T) {
	r := start(t, "progress-group", nil)
	r.set(t, func(st *showcase.Settings) {
		st.Values["color"], st.Values["customNeutral"], st.Values["customSegment"] = "neutral", true, true
	})
	if n := made(r.tt, func() { r.value(t, "max", float64(200)) }); n != 0 {
		t.Fatalf("a new maximum made %d elements", n)
	}
	if !r.tt.HasText("23%") || !r.tt.HasText("15%") || !r.tt.HasText("8%") {
		t.Fatalf("the maximum did not update the legend: %v", r.tt.Texts())
	}
	b := named(t, r.tt, "Project progress")
	for _, sample := range []struct {
		at   float32
		want color.RGBA
	}{{.1, color.RGBA{126, 34, 206, 255}}, {.3, color.RGBA{249, 115, 22, 255}}} {
		if got := pixelAt(r.tt, b.X+b.W*sample.at, b.Y+b.H/2); got != sample.want {
			t.Fatalf("the fill at %g ignored its configuration: %v", sample.at, got)
		}
	}
	r.value(t, "hideLegend", true)
	if r.tt.HasText("Code") || r.tt.HasText("23%") {
		t.Fatal("hiding the legend left its rows")
	}
	r.option(t, "ProgressGroupItems", []any{})
	named(t, r.tt, "Project progress")
	clean(t, r.tt)
}

// The Skeleton preview's radius control rounds the placeholder through its
// Root slot.
func TestSkeletonPreviewRadius(t *testing.T) {
	r := start(t, "skeleton", nil)
	r.value(t, "radius", float64(30))
	b := named(t, r.tt, "Loading…")
	corner := func() color.RGBA { return pixelAt(r.tt, b.X+3, b.Y+3) }
	center := func() color.RGBA { return pixelAt(r.tt, b.X+b.W/2, b.Y+b.H/2) }
	if corner() == center() {
		t.Fatal("the radius did not round the placeholder")
	}
	r.value(t, "radius", float64(0))
	if corner() != center() {
		t.Fatalf("a radius of 0 left round corners: %v != %v", corner(), center())
	}
	clean(t, r.tt)
}

func TestBannerPreviewNativeOptionsAndActions(t *testing.T) {
	r := start(t, "banner", nil)
	selections := r.record(t, "BannerOptions.OnSelect")
	closes := r.record(t, "BannerOptions.OnClose")
	click(t, r.tt, "Release notes")
	if !r.tt.HasText("Release notes opened") {
		t.Fatal("banner action", r.tt.Texts())
	}
	r.value(t, "color", "info")
	r.value(t, "label", "Release available")
	if !r.tt.Focused("Release notes") {
		t.Fatal("banner options replaced focused action")
	}
	r.value(t, "selectable", true)
	if err := r.tt.Focus("Release available"); err != nil {
		t.Fatal(err)
	}
	r.tt.Key(0, ui.KeyEnter)
	r.value(t, "customClose", true)
	renderChoicePopup(t, r, "banner")
	r.tt.Resize(1200, 340)
	renderChoicePopup(t, r, "banner-wide")
	click(t, r.tt, "Close update")
	if selections() != 1 || closes() != 1 || !r.tt.HasText("Banner opened") {
		t.Fatal("banner action/close counts")
	}
	click(t, r.tt, "Show banner")
	click(t, r.tt, "Release notes")
	if selections() != 1 || closes() != 1 || !r.tt.HasText("Release notes opened") {
		t.Fatal("reopen or child action notified banner")
	}
	clean(t, r.tt)
}

func TestErrorPreviewNativeRetryAndCustomActions(t *testing.T) {
	r := start(t, "error", nil)
	retries := r.record(t, "ErrorOptions.OnRetry")
	click(t, r.tt, "Try again")
	r.value(t, "label", "Connection unavailable")
	r.value(t, "customRetry", true)
	if !r.tt.Focused("Try again") {
		t.Fatal("error options replaced retry")
	}
	r.tt.Key(0, ui.KeyEnter)
	renderChoicePopup(t, r, "error")
	r.value(t, "clear", false)
	r.value(t, "customActions", true)
	click(t, r.tt, "Recover locally")
	if retries() != 2 || !r.tt.HasText("Recovered locally") {
		t.Fatal("error action counts")
	}
	renderChoicePopup(t, r, "error-actions")
	clean(t, r.tt)
}

func TestToastPreviewNativeOptionsAndViewport(t *testing.T) {
	r := start(t, "toast", nil)
	actions := r.record(t, "ToastOptions.OnAction")
	closes := r.record(t, "ToastOptions.OnClose")
	r.value(t, "persistent", true)
	click(t, r.tt, "Show notification")
	r.tt.Advance(time.Second)
	if err := r.tt.Focus("Undo"); err != nil {
		t.Fatal(err)
	}
	r.value(t, "width", float64(320))
	r.value(t, "position", "top-left")
	if !r.tt.Focused("Undo") {
		t.Fatal("viewport edit replaced the action")
	}
	renderChoicePopup(t, r, "toast")
	r.value(t, "label", "Replacement")
	click(t, r.tt, "Show notification")
	r.tt.Advance(time.Second)
	if !r.tt.HasText("Replacement") || actions() != 0 || closes() != 0 {
		t.Fatal("same ID did not replace silently")
	}
	click(t, r.tt, "Undo")
	if !r.tt.HasText("Change undone") || actions() != 1 || closes() != 1 {
		t.Fatal("action or close callback count")
	}
	r.set(t, func(s *showcase.Settings) {
		s.Options["ToastOptions"] = map[string]any{"Title": "Edited title", "Action": "Apply"}
	})
	click(t, r.tt, "Show notification")
	r.tt.Advance(time.Second)
	if !r.tt.HasText("Edited title") || !r.tt.HasText("Apply") {
		t.Fatal("Toast value service ignored All fields edits")
	}
	click(t, r.tt, "Apply")
	r.value(t, "sameID", false)
	for range 4 {
		click(t, r.tt, "Show notification")
	}
	r.tt.Advance(time.Second)
	statuses := 0
	for _, n := range r.tt.AccessAll() {
		if n.Role == ui.RoleStatus && n.Name == "Edited title" {
			statuses++
		}
	}
	if statuses != 3 {
		t.Fatalf("native queue: %d statuses", statuses)
	}
	click(t, r.tt, "Clear notifications")
	if actions() != 2 || closes() != 6 {
		t.Fatalf("clear-all callbacks: %d actions, %d closes", actions(), closes())
	}
	clean(t, r.tt)
}
