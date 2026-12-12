// Package settings composes forms, menus and dialogs around per-window signals.
package settings

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type State struct {
	Name, Email, Bio, Password, Slug, Plan, Owner, OwnerQuery, Message        *ui.Signal[string]
	EditName, EditEmail, FilterTab                                            *ui.Signal[string]
	Notify, Marketing, Sync, Policy, Help, Attempted                          *ui.Signal[bool]
	EditOpen, ConfirmReset, FiltersOpen, EditAttempted, Advanced, ActionsOpen *ui.Signal[bool]
	Dark, Animations                                                          *ui.Signal[bool]
	Channels                                                                  *ui.Set[string]
	Region                                                                    *ui.Signal[nui.Optional[string]]
	Volume                                                                    *ui.Signal[float64]
	Page, Saved                                                               *ui.Signal[int]
	Wizard                                                                    *WizardState
}

func New() *State {
	a := &State{Name: ui.NewSignal("Lin Chen / 林晓"), Email: ui.NewSignal("lin@example.com"), Bio: ui.NewSignal("为团队构建可复用的原生桌面工具。"), Password: ui.NewSignal(""), Slug: ui.NewSignal("desktop-team"), Plan: ui.NewSignal("team"), Owner: ui.NewSignal(""), OwnerQuery: ui.NewSignal(""), Message: ui.NewSignal(""), EditName: ui.NewSignal(""), EditEmail: ui.NewSignal(""), FilterTab: ui.NewSignal("delivery"), Notify: ui.NewSignal(true), Marketing: ui.NewSignal(false), Sync: ui.NewSignal(true), Policy: ui.NewSignal(true), Help: ui.NewSignal(false), Attempted: ui.NewSignal(false), EditOpen: ui.NewSignal(false), ConfirmReset: ui.NewSignal(false), FiltersOpen: ui.NewSignal(false), EditAttempted: ui.NewSignal(false), Advanced: ui.NewSignal(false), ActionsOpen: ui.NewSignal(false), Dark: ui.NewSignal(false), Animations: ui.NewSignal(true), Channels: ui.NewSet[string](), Region: ui.NewSignal(nui.Optional[string]{}), Volume: ui.NewSignal(float64(40)), Page: ui.NewSignal(0), Saved: ui.NewSignal(0), Wizard: newWizard()}
	a.Channels.Add("email")
	return a
}

func (a *State) Deactivate() {
	a.EditOpen.Set(false)
	a.ConfirmReset.Set(false)
	a.FiltersOpen.Set(false)
	a.ActionsOpen.Set(false)
	a.Help.Set(false)
	a.Advanced.Set(false)
	a.Wizard.Form.Cancel()
	a.Wizard.Pending.Set(false)
}
func (a *State) Dispose() { a.Wizard.Form.Cancel() }

func (a *State) View() {
	t := nui.App(func() nui.AppConfig {
		mode := nui.LightMode
		if a.Dark.Get() {
			mode = nui.DarkMode
		}
		return nui.AppConfig{Mode: mode, DisableAnimations: !a.Animations.Get()}
	})
	nui.ToastViewport(t, nui.ToastViewportOptions{})
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).Children(func() {
		ui.Row().Style(s.Wrap(true), s.Padding(16), s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.Text("Workspace settings").Role(ui.RoleHeading).Level(1).Style(s.FontSize(20), s.Grow(1))
			nui.Switch(t, a.Animations, nui.SwitchOptions{Label: "Animations"})
			nui.Switch(t, a.Dark, nui.SwitchOptions{Label: "Dark theme"})
		})
		a.Panel(t).Role(ui.RoleMain).Style(s.Grow(1))
	})
}

func heading(t nui.Theme, name, description string) {
	ui.Text(name).Role(ui.RoleHeading).Level(2).Style(s.FontSize(24), s.FontWeight(600))
	ui.Text(description).Style(t.Style(func(v nui.Tokens) s.Attr { return s.TextColor(v.Muted) }))
}

func (a *State) nameError() string {
	if a.Attempted.Get() && strings.TrimSpace(a.Name.Get()) == "" {
		return "Enter your display name."
	}
	return ""
}
func (a *State) emailError() string {
	if a.Attempted.Get() && !strings.Contains(a.Email.Get(), "@") {
		return "Enter an email address with @."
	}
	return ""
}
func (a *State) policyError() string {
	if a.Attempted.Get() && !a.Policy.Get() {
		return "Accept the workspace policy to save."
	}
	return ""
}
func (a *State) save() {
	a.Attempted.Set(true)
	if strings.TrimSpace(a.Name.Peek()) == "" || !strings.Contains(a.Email.Peek(), "@") {
		a.Page.Set(0)
		a.Message.Set("Review the highlighted fields.")
		return
	}
	if !a.Policy.Peek() {
		a.Page.Set(1)
		a.Message.Set("Review the highlighted fields.")
		return
	}
	a.Saved.Set(a.Saved.Peek() + 1)
	a.Message.Set(fmt.Sprintf("Changes saved · %d", a.Saved.Peek()))
}

func (a *State) Panel(t nui.Theme) ui.Element {
	c := ui.Current()
	ui.OnCleanup(a.Dispose)
	return ui.Column().Style(s.MinWidth(0), s.MinHeight(0)).Children(func() {
		a.overlayControls(t)
		ui.Row().Style(s.Wrap(true), s.Padding(12), s.Gap(6)).Children(func() {
			for i, label := range []string{"Profile", "Notifications", "Workspace", "Project setup"} {
				nui.Button(t, label, func() nui.ButtonOptions {
					variant := nui.Ghost
					if a.Page.Get() == i {
						variant = nui.Soft
					}
					return nui.ButtonOptions{Variant: variant, Color: nui.Neutral, AccessibleLabel: "Settings: " + label}
				}).OnClick(func() { a.Page.Set(i) })
			}
		})
		ui.ScrollView().Style(s.Grow(1), s.MinHeight(0), s.MinWidth(0)).Children(func() {
			nui.Container(t, nui.ContainerOptions{MaxWidth: nui.Set(float32(720)), Padding: nui.Set(float32(24))}, func() {
				ui.DynamicOn(a.Page.Get, func(page int) {
					switch page {
					case 0:
						a.profile(t)
					case 1:
						a.notifications(t)
					case 2:
						a.workspace(t)
					case 3:
						a.wizard(t)
					}
				})
				ui.Show(func() bool { return a.Page.Get() != 3 }, func() {
					nui.Separator(t, nui.SeparatorOptions{})
					nui.Button(t, "Save changes", nui.ButtonOptions{Leading: lucide.Check()}).OnClick(func() {
						before := a.Saved.Peek()
						a.save()
						if a.Saved.Peek() > before {
							nui.Toast(c, t, nui.ToastOptions{Title: "Settings saved", Description: "Your changes are saved in this window.", Color: nui.Success})
						}
					})
					ui.Text(a.Message).Role(ui.RoleStatus)
				})
			}).Style(s.PaddingY(16))
		})
	})
}

func (a *State) profile(t nui.Theme) {
	heading(t, "Profile", "Manage the details your teammates see.")
	nui.FormField(t, func() nui.FormFieldOptions {
		return nui.FormFieldOptions{Label: "Display name", Required: true, Error: a.nameError()}
	}, func(t nui.Theme) {
		nui.Input(t, a.Name, nui.InputOptions{Placeholder: "Your name", Clearable: true, ClearLabel: "Clear display name"})
	})
	nui.FormField(t, func() nui.FormFieldOptions {
		return nui.FormFieldOptions{Label: "Email address", Required: true, Help: "Used for invitations and account updates.", Error: a.emailError()}
	}, func(t nui.Theme) { nui.Input(t, a.Email, nui.InputOptions{Placeholder: "you@example.com"}) })
	nui.FormField(t, nui.FormFieldOptions{Label: "About you", Help: "A short introduction to your role and current work."}, func(t nui.Theme) {
		nui.Textarea(t, a.Bio, nui.TextareaOptions{Placeholder: "Tell your team about your work", Rows: 3, MaxRows: 6, AutoResize: true})
	})
	nui.FormField(t, nui.FormFieldOptions{Label: "Password", Hint: "Optional"}, func(t nui.Theme) {
		nui.Input(t, a.Password, nui.InputOptions{Password: true, Placeholder: "Enter a new password"})
	})
	nui.FormField(t, nui.FormFieldOptions{Label: "Workspace address"}, func(t nui.Theme) {
		nui.FieldGroup(t, nui.FieldGroupOptions{}, []nui.FieldGroupItem{{ID: "slug", Build: func(t nui.Theme) ui.Element {
			return nui.Input(t, a.Slug, nui.InputOptions{Placeholder: "workspace-name"}).Style(s.Grow(1))
		}}, {ID: "check", Build: func(t nui.Theme) ui.Element {
			return nui.Button(t, "Check", nui.ButtonOptions{Variant: nui.Outline, Color: nui.Neutral}).OnClick(func() {
				message := "Workspace address checked locally."
				if strings.TrimSpace(a.Slug.Peek()) == "" {
					message = "Enter a workspace address."
				}
				a.Message.Set(message)
			})
		}}})
	})
}

func (a *State) notifications(t nui.Theme) {
	heading(t, "Notifications", "Choose what reaches you and how it arrives.")
	nui.Switch(t, a.Notify, nui.SwitchOptions{Label: "Enable notifications", Description: "Receive updates about the work you follow."})
	nui.FormField(t, func() nui.FormFieldOptions {
		return nui.FormFieldOptions{Label: "Notification channels", Disabled: !a.Notify.Get()}
	}, func(t nui.Theme) {
		nui.CheckboxGroup(t, a.Channels, []nui.Option[string]{{Value: "email", Label: "Email", Description: "A summary in your inbox."}, {Value: "desktop", Label: "Desktop", Description: "Show a notification on this computer."}, {Value: "sms", Label: "SMS", Disabled: true}}, nui.CheckboxGroupOptions{Label: "Notification channels"})
	})
	nui.Checkbox(t, a.Marketing, nui.CheckboxOptions{Label: "Product announcements", Description: "Occasional news about features and releases."})
	nui.FormField(t, func() nui.FormFieldOptions {
		return nui.FormFieldOptions{Label: "Notification volume", Help: fmt.Sprintf("Current volume: %.0f%%", a.Volume.Get()), Disabled: !a.Notify.Get()}
	}, func(t nui.Theme) { nui.Slider(t, a.Volume, nui.SliderOptions{Label: "Notification volume", Step: 5}) })
	nui.FormField(t, func() nui.FormFieldOptions {
		return nui.FormFieldOptions{Label: "Workspace policy", Required: true, Error: a.policyError()}
	}, func(t nui.Theme) {
		nui.Checkbox(t, a.Policy, nui.CheckboxOptions{Label: "I accept the workspace policy"})
	})
}

func (a *State) workspace(t nui.Theme) {
	heading(t, "Workspace", "Set defaults for this team's desktop tools.")
	nui.FormField(t, nui.FormFieldOptions{Label: "Plan"}, func(t nui.Theme) {
		nui.RadioGroup(t, a.Plan, []nui.Option[string]{{Value: "personal", Label: "Personal", Description: "For individual work."}, {Value: "team", Label: "Team", Description: "Share projects with your teammates."}, {Value: "enterprise", Label: "Enterprise", Disabled: true}}, nui.RadioGroupOptions{Label: "Plan"})
	})
	nui.FormField(t, nui.FormFieldOptions{Label: "Region", Help: "Choose the default region for new projects."}, func(t nui.Theme) {
		nui.Select(t, a.Region, []nui.Option[nui.Optional[string]]{{Value: nui.Optional[string]{}, Label: "No region"}, {Value: nui.Set("eu"), Label: "Europe", Description: "Frankfurt"}, {Value: nui.Set("ap"), Label: "Asia Pacific", Description: "Singapore"}, {Value: nui.Set("us"), Label: "United States", Disabled: true}}, nui.SelectOptions{Label: "Region"})
	})
	nui.FormField(t, nui.FormFieldOptions{Label: "Workspace owner", Help: "Search by name or team. A typed draft does not change the selected owner."}, func(t nui.Theme) {
		nui.InputMenu(t, a.Owner, []nui.Option[string]{{Value: "alex-berlin", Label: "Alex Chen", Description: "Berlin team"}, {Value: "alex-taipei", Label: "Alex Chen", Description: "Taipei team"}, {Value: "lin", Label: "林晓", Description: "Desktop team", Icon: lucide.UserRound()}, {Value: "guest", Label: "Guest", Disabled: true}}, nui.InputMenuOptions{Label: "Workspace owner", Placeholder: "Search people…", Leading: lucide.Search(), SearchTerm: a.OwnerQuery, EmptyText: "No people match your search", FilterFields: []string{"label", "description"}})
	})
	nui.Switch(t, a.Sync, nui.SwitchOptions{Label: "Sync preferences", Description: "Keep these preferences available on your other computers."})
	anchor := nui.Button(t, "About workspace access", nui.ButtonOptions{Variant: nui.LinkVariant, Leading: lucide.Info()}).OnClick(func() { a.Help.Set(!a.Help.Peek()) })
	nui.Popover(t, anchor, a.Help, nui.PopoverOptions{Label: "Workspace access", Width: nui.Set(float32(300))}, func() {
		ui.Text("Workspace access").Style(s.FontWeight(600))
		ui.Text("Your administrator controls membership. Changing the owner here only changes this example's local settings.")
		nui.Button(t, "Got it", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { a.Help.Set(false) })
	})
}
