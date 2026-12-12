package settings

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func nativeSettings(t *testing.T, width float32, setup func(*State)) (*State, *ui.Tester) {
	t.Helper()
	a := New()
	a.Animations.Set(false)
	if setup != nil {
		setup(a)
	}
	tt := ui.NewTester(a.View, width, 900)
	t.Cleanup(func() { tt.Close(); a.Dispose() })
	return a, tt
}
func cleanSettings(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if v := tt.Untracked(); len(v) > 0 {
		t.Fatal("untracked", v)
	}
	if v := tt.OwnedWrites(); len(v) > 0 {
		t.Fatal("writes", v)
	}
	if v := tt.StaticEffects(); len(v) > 0 {
		t.Fatal("static", v)
	}
	if v := tt.DisposedMemos(); len(v) > 0 {
		t.Fatal("disposed memos", v)
	}
}
func clickSettings(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	v, ok := tt.AccessNamed(name)
	if !ok {
		r, found := tt.Find(name)
		if !found {
			t.Fatalf("missing %s: %q", name, tt.Texts())
		}
		v.Bounds = r
	}
	tt.ClickAt(ui.Point{X: v.Bounds.X + min(float32(4), v.Bounds.W/2), Y: v.Bounds.Y + v.Bounds.H/2})
}

func TestSettingsNativeEditConfirmationUndoAndFilters(t *testing.T) {
	a, tt := nativeSettings(t, 960, nil)
	click := func(name string) { t.Helper(); clickSettings(t, tt, name) }
	click("Actions")
	tt.Key(0, ui.KeyEnter)
	if !a.EditOpen.Peek() {
		t.Fatal("menu edit")
	}
	click("Profile name")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	click("Apply profile")
	if !a.EditOpen.Peek() || !tt.HasText("Enter your display name.") {
		t.Fatal("invalid draft accepted")
	}
	click("Profile name")
	tt.Type("New profile")
	click("Apply profile")
	if a.Name.Peek() != "New profile" || a.EditOpen.Peek() || !tt.Focused("Actions") {
		t.Fatal("apply/focus")
	}
	tt.Advance(6 * time.Second)
	click("Edit profile")
	click("Profile name")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Unsaved draft")
	tt.Key(0, ui.KeyEscape)
	if a.Name.Peek() != "New profile" || !tt.Focused("Edit profile") {
		t.Fatal("cancel/focus", a.Name.Peek(), a.EditOpen.Peek(), tt.Focused("Edit profile"), tt.Focused("Actions"))
	}
	a.Notify.Set(false)
	a.Volume.Set(85)
	a.Channels.Replace("desktop")
	tt.Frame()
	click("Actions")
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	click("Reset notifications")
	if !a.Notify.Peek() || a.Volume.Peek() != 40 || !tt.Focused("Actions") {
		t.Fatal("reset")
	}
	click("Undo reset")
	if a.Notify.Peek() || a.Volume.Peek() != 85 || !a.Channels.PeekHas("desktop") || a.Channels.PeekHas("email") {
		t.Fatal("undo snapshot")
	}
	click("Notification filters")
	click("Deliver notifications")
	click("Sound")
	click("Filter volume")
	tt.Key(0, ui.KeyHome)
	click("Advanced delivery")
	click("Done filtering")
	if a.FiltersOpen.Peek() || !a.Notify.Peek() || a.Volume.Peek() != 0 || !tt.Focused("Notification filters") {
		t.Fatal("filters")
	}
	cleanSettings(t, tt)
}

func TestSettingsNativeValidationSectionsAndIsolation(t *testing.T) {
	a, tt := nativeSettings(t, 960, nil)
	a.Name.Set("")
	tt.Frame()
	clickSettings(t, tt, "Save changes")
	if a.Saved.Peek() != 0 || !tt.HasText("Enter your display name.") {
		t.Fatal("invalid save")
	}
	a.Name.Set("Release team")
	a.Email.Set("broken")
	tt.Frame()
	clickSettings(t, tt, "Save changes")
	if a.Saved.Peek() != 0 || !tt.HasText("Enter an email address with @.") {
		t.Fatal("invalid email")
	}
	a.Email.Set("release@example.com")
	a.Policy.Set(false)
	tt.Frame()
	clickSettings(t, tt, "Save changes")
	if a.Page.Peek() != 1 || a.Saved.Peek() != 0 {
		t.Fatal("policy validation")
	}
	a.Policy.Set(true)
	a.Page.Set(0)
	tt.Frame()
	clickSettings(t, tt, "Save changes")
	if a.Saved.Peek() != 1 {
		t.Fatal("valid save")
	}
	tt.Advance(6 * time.Second)
	for i := range 4 {
		a.Page.Set(i)
		tt.Frame()
	}
	a.Page.Set(1)
	tt.Frame()
	clickSettings(t, tt, "Enable notifications")
	clickSettings(t, tt, "Desktop")
	if a.Notify.Peek() || a.Channels.PeekHas("desktop") {
		t.Fatal("disabled notification channel changed")
	}
	a.Page.Set(2)
	tt.Frame()
	region, ok := tt.AccessByRole(ui.RolePopUpButton, "Region")
	if !ok {
		t.Fatal("region popup button missing")
	}
	tt.ClickAt(ui.Point{X: region.Bounds.X + region.Bounds.W/2, Y: region.Bounds.Y + region.Bounds.H/2})
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if a.Region.Peek() != nui.Set("ap") {
		t.Fatal("region identity", a.Region.Peek())
	}
	clickSettings(t, tt, "Workspace owner")
	tt.Type("Taipei")
	tt.Key(0, ui.KeyEnter)
	if a.Owner.Peek() != "alex-taipei" {
		t.Fatal("owner identity", a.Owner.Peek())
	}
	clickSettings(t, tt, "About workspace access")
	if !a.Help.Peek() {
		t.Fatal("help", tt.Texts())
	}
	clickSettings(t, tt, "Got it")
	b, tb := nativeSettings(t, 720, nil)
	if b.Name.Peek() == a.Name.Peek() {
		t.Fatal("shared model")
	}
	cleanSettings(t, tt)
	cleanSettings(t, tb)
}

func TestSettingsNativeWizardValidationCancelAndHiddenFields(t *testing.T) {
	a, tt := nativeSettings(t, 960, func(a *State) { a.Page.Set(3) })
	click := func(name string) { t.Helper(); clickSettings(t, tt, name) }
	click("Continue")
	if a.Wizard.Step.Peek() != "details" || !tt.Focused("Project name input") {
		t.Fatal("empty project advanced")
	}
	tt.Type("Release")
	click("Custom project key")
	click("Continue")
	if a.Wizard.Step.Peek() != "details" {
		t.Fatal("invalid visible key")
	}
	click("Custom project key")
	click("Continue")
	if a.Wizard.Step.Peek() != "schedule" {
		t.Fatal("hidden field blocked step")
	}
	if a.Wizard.Start.Peek().IsZero() || a.Wizard.End.Peek().Before(a.Wizard.Start.Peek()) {
		t.Error("invalid initial calendar dates")
	}
	a.Wizard.Start.Set(time.Time{})
	a.Wizard.End.Set(time.Time{})
	tt.Frame()
	click("Create project")
	if a.Wizard.Pending.Peek() {
		t.Fatal("empty schedule")
	}
	a.Wizard.Start.Set(time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC))
	a.Wizard.End.Set(time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC))
	tt.Frame()
	click("Create project")
	if a.Wizard.Pending.Peek() {
		t.Fatal("reverse schedule")
	}
	a.Wizard.End.Set(time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC))
	tt.Frame()
	click("Create project")
	if !a.Wizard.Pending.Peek() {
		t.Fatal("valid schedule")
	}
	old := a.Wizard.Ticket
	click("Cancel creation")
	if a.Wizard.Form.CompleteAsync(old, nil) || a.Wizard.Form.Submitting.Peek() {
		t.Fatal("stale completion")
	}
	click("Create project")
	click("Confirm project")
	if a.Wizard.Status.Peek() != "Project created" {
		t.Fatal("confirmation")
	}
	tt.Advance(6 * time.Second)
	click("Back")
	if a.Wizard.Name.Peek() != "Release" {
		t.Fatal("hidden model lost")
	}
	a.Deactivate()
	tt.Frame()
	cleanSettings(t, tt)
}

func TestSettingsNativeNarrowTextScaleAndTheme(t *testing.T) {
	a, tt := nativeSettings(t, 720, func(a *State) {
		a.Name.Set("很长的显示名称 / A long profile name for a narrow window")
	})
	tt.SetPreferences(ui.Preferences{TextScale: 1.5, ReduceMotion: true})
	clickSettings(t, tt, "Edit profile")
	for _, label := range []string{"Profile name", "Apply profile"} {
		v, ok := tt.AccessNamed(label)
		if !ok || v.Bounds.X < 0 || v.Bounds.Y < 0 || (v.Bounds.X+v.Bounds.W) > 720 || (v.Bounds.Y+v.Bounds.H) > 900 {
			t.Fatal("modal clipping", label, v.Bounds)
		}
	}
	a.Dark.Set(true)
	tt.Frame()
	clickSettings(t, tt, "Apply profile")
	clickSettings(t, tt, "Notification filters")
	if tt.HasText("Profile updated") {
		t.Fatal("opening a new modal action retained the previous notification")
	}
	for _, label := range []string{"Deliver notifications", "Done filtering"} {
		v, ok := tt.AccessNamed(label)
		if !ok || v.Bounds.X < 0 || v.Bounds.Y < 0 || v.Bounds.X+v.Bounds.W > 720 || v.Bounds.Y+v.Bounds.H > 900 {
			t.Fatal("side panel clipping", label, v.Bounds)
		}
	}
	clickSettings(t, tt, "Done filtering")
	if a.FiltersOpen.Peek() {

		t.Fatal("notification blocked the side-panel footer")
	}
	a.Animations.Set(true)
	tt.Frame()
	a.Animations.Set(false)
	tt.Frame()
	tt.Advance(time.Second)
	if !a.Dark.Peek() {
		t.Fatal("theme state")
	}
	cleanSettings(t, tt)
}

func TestSettingsNativeVisualArtifacts(t *testing.T) {
	dir := os.Getenv("NUI_ARTIFACTS")
	if dir == "" {
		t.Skip("NUI_ARTIFACTS not set")
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	for _, dark := range []bool{false, true} {
		for page := range 4 {
			t.Run(fmt.Sprintf("dark-%v-page-%d", dark, page), func(t *testing.T) {
				_, tt := nativeSettings(t, 720, func(a *State) { a.Page.Set(page); a.Dark.Set(dark) })
				tt.SetScale(2)
				tt.SetPreferences(ui.Preferences{TextScale: 1.5, ReduceMotion: true})
				f, err := os.Create(filepath.Join(dir, fmt.Sprintf("settings-dark-%v-page-%d.png", dark, page)))
				if err != nil {
					t.Fatal(err)
				}
				err = png.Encode(f, tt.Image())
				closeErr := f.Close()
				if err != nil || closeErr != nil {
					t.Fatal(err, closeErr)
				}
				cleanSettings(t, tt)
			})
		}
	}
}
