package settings

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func (a *State) overlayControls(t nui.Theme) {
	c := ui.Current()
	var edit, actions ui.Element
	var returnFocus ui.Element
	// Native notifications float above dialogs. Clear the previous result when
	// starting a new modal action so it cannot cover the new panel's controls.
	clearNotices := func() { nui.CloseToast(c, "") }
	beginEdit := func(opener *ui.Element) {
		clearNotices()
		a.EditName.Set(a.Name.Peek())
		a.EditEmail.Set(a.Email.Peek())
		a.EditAttempted.Set(false)
		returnFocus = *opener
		a.EditOpen.Set(true)
	}
	ui.Row().Style(s.Wrap(true), s.Padding(12), s.Gap(8)).Children(func() {
		edit = nui.Button(t, "Edit profile", nui.ButtonOptions{Variant: nui.Outline, Color: nui.Neutral, Size: nui.SM}).OnClick(func() { beginEdit(&edit) })
		nui.Tooltip(t, edit, "Edit your name and email together", nui.TooltipOptions{})
		actions = nui.Button(t, "Actions", nui.ButtonOptions{Variant: nui.Outline, Color: nui.Neutral, Size: nui.SM, Trailing: lucide.ChevronDown()})
		nui.DropdownMenu(t, actions, a.ActionsOpen, []nui.MenuItem{
			{ID: "edit", Label: "Edit profile details", Icon: lucide.UserRound(), OnSelect: func() { beginEdit(&actions) }},
			{ID: "notify", Label: "Notification presets", Children: []nui.MenuItem{
				{ID: "quiet", Label: "Quiet mode", Description: "Pause notification channels", OnSelect: func() {
					a.Notify.Set(false)
					nui.Toast(c, t, nui.ToastOptions{Title: "Quiet mode enabled", Color: nui.Info})
				}},
				{ID: "standard", Label: "Standard mode", Description: "Email and desktop notifications", OnSelect: func() { a.Notify.Set(true); a.Channels.Replace("email", "desktop") }},
			}},
			{ID: "divider", Kind: nui.MenuSeparator},
			{ID: "reset", Label: "Reset notification preferences", Icon: lucide.CircleAlert(), Color: nui.Error, OnSelect: func() { clearNotices(); returnFocus = actions; a.ConfirmReset.Set(true) }},
		}, nui.MenuOptions{Label: "Settings actions", Width: nui.Set(float32(300))})
		nui.Button(t, "Notification filters", nui.ButtonOptions{Variant: nui.Ghost, Color: nui.Neutral, Size: nui.SM, Leading: lucide.Settings()}).OnClick(func() { clearNotices(); a.FiltersOpen.Set(true) })
	})
	nui.Modal(t, a.EditOpen, func() nui.ModalOptions {
		return nui.ModalOptions{Title: "Edit profile details", Description: "Update how your teammates find you.", ReturnFocus: &returnFocus, Footer: func(t nui.Theme) {
			nui.Button(t, "Cancel edit", nui.ButtonOptions{Variant: nui.Outline, Color: nui.Neutral}).OnClick(func() { a.EditOpen.Set(false) })
			nui.Button(t, "Apply profile", nui.ButtonOptions{}).OnClick(func() {
				a.EditAttempted.Set(true)
				if strings.TrimSpace(a.EditName.Peek()) == "" || !strings.Contains(a.EditEmail.Peek(), "@") {
					return
				}
				a.Name.Set(a.EditName.Peek())
				a.Email.Set(a.EditEmail.Peek())
				a.EditOpen.Set(false)
				nui.Toast(c, t, nui.ToastOptions{Title: "Profile updated", Color: nui.Success})
			})
		}}
	}, func(t nui.Theme) {
		nui.FormField(t, func() nui.FormFieldOptions {
			err := ""
			if a.EditAttempted.Get() && strings.TrimSpace(a.EditName.Get()) == "" {
				err = "Enter your display name."
			}
			return nui.FormFieldOptions{Label: "Profile name", Required: true, Error: err}
		}, func(t nui.Theme) { nui.Input(t, a.EditName, nui.InputOptions{}) })
		nui.FormField(t, func() nui.FormFieldOptions {
			err := ""
			if a.EditAttempted.Get() && !strings.Contains(a.EditEmail.Get(), "@") {
				err = "Enter an email address with @."
			}
			return nui.FormFieldOptions{Label: "Profile email", Required: true, Error: err}
		}, func(t nui.Theme) { nui.Input(t, a.EditEmail, nui.InputOptions{}) })
	})
	nui.Modal(t, a.ConfirmReset, func() nui.ModalOptions {
		return nui.ModalOptions{Title: "Reset notifications?", Description: "Restore notification defaults for this window. You can undo this change.", ReturnFocus: &returnFocus, Footer: func(t nui.Theme) {
			nui.Button(t, "Keep preferences", nui.ButtonOptions{Variant: nui.Outline, Color: nui.Neutral}).OnClick(func() { a.ConfirmReset.Set(false) })
			nui.Button(t, "Reset notifications", nui.ButtonOptions{Color: nui.Error}).OnClick(func() {
				channels, notify, volume := a.Channels.PeekKeys(), a.Notify.Peek(), a.Volume.Peek()
				a.Channels.Replace("email")
				a.Notify.Set(true)
				a.Volume.Set(40)
				a.ConfirmReset.Set(false)
				nui.Toast(c, t, nui.ToastOptions{Title: "Notifications reset", Action: "Undo reset", Color: nui.Success, OnAction: func() { a.Channels.Replace(channels...); a.Notify.Set(notify); a.Volume.Set(volume) }})
			})
		}}
	}, func(nui.Theme) { ui.Text("Email notifications will be enabled and the volume will return to 40%.") })
	nui.Slideover(t, a.FiltersOpen, nui.SlideoverOptions{Title: "Notification filters", Description: "Choose which updates reach you.", Footer: func(t nui.Theme) {
		nui.Button(t, "Done filtering", nui.ButtonOptions{}).OnClick(func() { a.FiltersOpen.Set(false) })
	}, Extent: nui.Set(float32(420))}, func(t nui.Theme) {
		nui.Tabs(t, a.FilterTab, []nui.TabItem{{ID: "delivery", Label: "Delivery", Content: func(t nui.Theme) {
			nui.Switch(t, a.Notify, nui.SwitchOptions{Label: "Deliver notifications"})
			nui.Checkbox(t, a.Marketing, nui.CheckboxOptions{Label: "Include product news"})
		}}, {ID: "volume", Label: "Sound", Content: func(t nui.Theme) { nui.Slider(t, a.Volume, nui.SliderOptions{Label: "Filter volume", Step: 5}) }}}, nui.TabsOptions{Label: "Filter category"})
		nui.Collapsible(t, a.Advanced, nui.CollapsibleOptions{Label: "Advanced delivery"}, func(t nui.Theme) { nui.Switch(t, a.Sync, nui.SwitchOptions{Label: "Sync notification filters"}) })
	})
}
