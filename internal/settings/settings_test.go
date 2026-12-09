//go:build nui_legacy

package settings

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func TestSettingsEditConfirmationUndoAndFilters(t *testing.T) {
	a := New()
	tt := ui.NewTester(a.View, 960, 900)
	press(t, tt, "Actions")
	tt.Key(0, ui.KeyEnter)
	if !a.EditOpen {
		t.Fatal("menu did not open edit dialog")
	}
	// "Profile name *" names the whole field; its visible label focuses the input.
	press(t, tt, "Profile name")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	press(t, tt, "Apply profile")
	if !a.EditOpen || !tt.HasText("Enter your display name.") {
		t.Fatal("invalid edit accepted")
	}
	press(t, tt, "Profile name")
	tt.Type("New profile")
	press(t, tt, "Apply profile")
	if a.Name != "New profile" || a.EditOpen || !tt.Focused("Actions") || !tt.HasText("Profile updated") {
		t.Fatal("apply, toast or menu opener focus")
	}
	press(t, tt, "Edit profile")
	press(t, tt, "Profile name")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Unsaved draft")
	tt.Key(0, ui.KeyEscape)
	if a.EditOpen || a.Name != "New profile" || !tt.Focused("Edit profile") {
		t.Fatal("cancel edit/focus")
	}
	a.Notify, a.Volume, a.Channels = false, 85, []string{"desktop"}
	tt.Frame()
	press(t, tt, "Actions")
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if !a.ConfirmReset {
		t.Fatal("reset confirmation missing")
	}
	press(t, tt, "Reset notifications")
	if !a.Notify || a.Volume != 40 || !tt.Focused("Actions") {
		t.Fatal("reset or focus restore")
	}
	tt.Advance(200 * time.Millisecond)
	press(t, tt, "Undo reset")
	if a.Notify || a.Volume != 85 || !slices.Equal(a.Channels, []string{"desktop"}) {
		t.Fatal("undo lost old preferences")
	}
	press(t, tt, "Notification filters")
	tt.Advance(250 * time.Millisecond)
	press(t, tt, "Deliver notifications")
	press(t, tt, "Sound")
	press(t, tt, "Filter volume")
	tt.Key(0, ui.KeyHome)
	press(t, tt, "Advanced delivery")
	tt.Advance(250 * time.Millisecond)
	press(t, tt, "Done filtering")
	tt.Advance(250 * time.Millisecond)
	if a.FiltersOpen || !a.Notify || a.Volume != 0 || !tt.Focused("Notification filters") {
		t.Fatalf("filters open=%v notify=%v volume=%v focus=%v", a.FiltersOpen, a.Notify, a.Volume, tt.Focused("Notification filters"))
	}
}

func TestSettingsNarrowOverlays(t *testing.T) {
	a := New()
	a.Name = "很长的显示名称 / A long profile name for a narrow window"
	tt := ui.NewTester(a.View, 720, 900)
	tt.SetPreferences(ui.Preferences{TextScale: 1.5, ReduceMotion: true})
	press(t, tt, "Edit profile")
	for _, label := range []string{"Close Edit profile details", "Profile name *", "Apply profile"} {
		r, ok := tt.Find(label)
		if !ok || r.X < 0 || r.Y < 0 || r.X+r.W > 720 || r.Y+r.H > 900 {
			t.Fatalf("%s outside narrow modal: %v", label, r)
		}
	}
	press(t, tt, "Apply profile")
	press(t, tt, "Notification filters")
	for _, label := range []string{"Deliver notifications", "Done filtering"} {
		r, ok := tt.Find(label)
		if !ok || r.X < 0 || r.Y < 0 || r.X+r.W > 720 || r.Y+r.H > 900 {
			t.Fatalf("%s outside narrow side panel: %v", label, r)
		}
	}
	// The preceding save toast stays below the modal layer and cannot swallow this click.
	press(t, tt, "Done filtering")
	if a.FiltersOpen {
		t.Fatal("toast or layout blocked the side-panel footer")
	}
}

func press(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
}

func TestSettingsSaveValidationAndSections(t *testing.T) {
	a := New()
	tt := ui.NewTester(a.View, 960, 900)
	press(t, tt, "Clear display name")
	tt.Scroll(800, 400, 0, 800)
	press(t, tt, "Save changes")
	if a.Saved != 0 || !a.Attempted || a.Message != "Review the highlighted fields." {
		t.Fatal("invalid form was saved")
	}
	tt.Scroll(800, 400, 0, -2000)
	press(t, tt, "Display name *")
	tt.Type("Updated name")
	tt.Scroll(800, 400, 0, 1000)
	press(t, tt, "Save changes")
	if a.Saved != 1 {
		t.Fatal("valid settings not saved")
	}
	press(t, tt, "Notifications")
	press(t, tt, "I accept the workspace policy")
	tt.Scroll(800, 400, 0, 800)
	press(t, tt, "Save changes")
	if a.Saved != 1 || !tt.HasText("Accept the workspace policy to save.") {
		t.Fatal("required checkbox was not validated")
	}
	press(t, tt, "I accept the workspace policy")
	tt.Scroll(800, 400, 0, -2000)
	press(t, tt, "Enable notifications")
	if a.Notify {
		t.Fatal("switch state")
	}
	press(t, tt, "Desktop")
	if len(a.Channels) != 1 {
		t.Fatal("dependent disabled channel changed")
	}
	press(t, tt, "Workspace")
	press(t, tt, "Region")
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if a.Region != nui.Set("ap") {
		t.Fatalf("region %v", a.Region)
	}
	press(t, tt, "Workspace owner")
	tt.Type("Taipei")
	tt.Key(0, ui.KeyEnter)
	if a.Owner.Selected != "alex-taipei" {
		t.Fatal("owner identity")
	}
	tt.Scroll(800, 400, 0, 900)
	press(t, tt, "About workspace access")
	if !tt.HasText("Got it") {
		t.Fatal("help popup")
	}
	tt.Key(0, ui.KeyEscape)
}

func TestSettingsNarrowTextScaleAndIsolation(t *testing.T) {
	a, b := New(), New()
	first, second := ui.NewTester(a.View, 720, 900), ui.NewTester(b.View, 720, 900)
	first.SetPreferences(ui.Preferences{TextScale: 1.5, ReduceMotion: true})
	for _, label := range []string{"Notifications", "Workspace", "Profile"} {
		press(t, first, label)
		first.Scroll(600, 400, 0, 2000)
		press(t, first, "Save changes")
	}
	if a.Saved != 3 || b.Saved != 0 {
		t.Fatal("window model leaked")
	}
	second.Frame()
	for _, width := range []int{1440, 720, 960} {
		first.SetSize(width, 900)
		first.Scroll(float32(width-100), 400, 0, -4000)
		press(t, first, "Display name *")
		first.Key(ui.Ctrl, ui.KeyA)
		first.Type(fmt.Sprintf("Name %d", width))
	}
	if a.Name != "Name 960" || b.Name != "Lin Chen / 林晓" {
		t.Fatal("responsive editor state")
	}
}

func TestSettingsVisualArtifacts(t *testing.T) {
	dir := os.Getenv("NUI_ARTIFACTS")
	if dir == "" {
		t.Skip("NUI_ARTIFACTS not set")
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	for _, dark := range []bool{false, true} {
		for _, scale := range []float32{1, 1.25, 1.5, 2} {
			for page := range 4 {
				a := New()
				a.Page = page
				if dark {
					a.Config.Mode = nui.DarkMode
				} else {
					a.Config.Mode = nui.LightMode
				}
				tt := ui.NewTester(a.View, 960, 1000)
				tt.SetScale(scale)
				f, err := os.Create(filepath.Join(dir, fmt.Sprintf("settings-dark-%v-page-%d-scale-%g.png", dark, page, scale)))
				if err != nil {
					t.Fatal(err)
				}
				err = png.Encode(f, tt.Image())
				closeErr := f.Close()
				if err != nil {
					t.Fatal(err)
				}
				if closeErr != nil {
					t.Fatal(closeErr)
				}
			}
		}
	}
	a := New()
	tt := ui.NewTester(a.View, 720, 900)
	tt.SetPreferences(ui.Preferences{TextScale: 1.5, ReduceMotion: true})
	f, err := os.Create(filepath.Join(dir, "settings-narrow-text-150.png"))
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(f, tt.Image())
	closeErr := f.Close()
	if err != nil {
		t.Fatal(err)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
}

func TestSettingsAnimationsSwitch(t *testing.T) {
	// painted counts the pixels of the Collapsible's content that show.
	painted := func(tt *ui.Tester) int {
		r, ok := tt.Find("Sync notification filters")
		if !ok {
			t.Fatal("missing the Collapsible's content")
		}
		im := tt.Image()
		bg := im.RGBAAt(int(r.X+r.W)+4, int(r.Y+r.H/2))
		n := 0
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				if im.RGBAAt(x, y) != bg {
					n++
				}
			}
		}
		return n
	}
	open := func(off bool) (*State, *ui.Tester) {
		a := New()
		tt := ui.NewTester(a.View, 960, 900)
		if off {
			press(t, tt, "Animations")
			if !a.Config.DisableAnimations {
				t.Fatal("the Animations switch did not disable animations")
			}
		}
		press(t, tt, "Notification filters")
		tt.Advance(250 * time.Millisecond)
		press(t, tt, "Advanced delivery")
		return a, tt
	}
	// With animations on, the content opens from no height.
	if _, tt := open(false); painted(tt) != 0 {
		t.Fatal("the Collapsible opened in one frame with animations on")
	}
	a, tt := open(true)
	if painted(tt) == 0 {
		t.Fatal("the Collapsible did not open in one frame with animations off")
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("frames were requested with animations off")
	}
	press(t, tt, "Done filtering")
	press(t, tt, "Animations")
	if a.Config.DisableAnimations {
		t.Fatal("the Animations switch did not turn animations back on")
	}
}

func TestWizardValidationCancelAndHiddenFields(t *testing.T) {
	a := New()
	a.Page = 3
	tt := ui.NewTester(a.View, 960, 900)
	press(t, tt, "Continue")
	if a.Wizard.Step != 0 || !tt.Focused("Project name input") {
		t.Fatal("empty project advanced")
	}
	tt.Type("Release")
	press(t, tt, "Custom project key")
	press(t, tt, "Continue")
	if a.Wizard.Step != 0 {
		t.Fatal("invalid visible key")
	}
	press(t, tt, "Custom project key")
	press(t, tt, "Continue")
	if a.Wizard.Step != 1 {
		t.Fatal("hidden field blocked step")
	}
	press(t, tt, "Create project")
	if a.Wizard.Pending {
		t.Fatal("empty schedule accepted")
	}
	a.Wizard.Start = nui.Set(nui.Date{Year: 2026, Month: 11, Day: 10})
	a.Wizard.End = nui.Set(nui.Date{Year: 2026, Month: 11, Day: 1})
	tt.Frame()
	press(t, tt, "Create project")
	if a.Wizard.Pending {
		t.Fatal("reverse schedule accepted")
	}
	a.Wizard.End = nui.Set(nui.Date{Year: 2026, Month: 11, Day: 20})
	tt.Frame()
	press(t, tt, "Create project")
	if !a.Wizard.Pending {
		t.Fatal("valid schedule rejected")
	}
	press(t, tt, "Cancel creation")
	if a.Wizard.Form.Submitting {
		t.Fatal("cancel pending")
	}
	press(t, tt, "Create project")
	press(t, tt, "Confirm project")
	if a.Wizard.Status != "Project created" {
		t.Fatal("confirm")
	}
	press(t, tt, "Back")
	if a.Wizard.Name != "Release" {
		t.Fatal("hidden model lost")
	}
}
