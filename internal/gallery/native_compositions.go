package gallery

import (
	"fmt"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	"github.com/josexy/nuxt-ui-go/internal/databrowser"
	"github.com/josexy/nuxt-ui-go/internal/settings"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
	"github.com/josexy/nuxt-ui-go/internal/showcase/preview"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

var directory = func() []showcase.Demo {
	return append(showcase.Catalog(),
		showcase.Demo{ID: "example/workspace", Name: "Workspace", Category: "examples", Description: showcase.Text{EN: "Save a workspace and manage its documents.", ZH: "保存工作区并管理文档。"}, Height: 660},
		showcase.Demo{ID: "example/settings", Name: "Settings", Category: "examples", Description: showcase.Text{EN: "Edit application settings and validate a project.", ZH: "编辑应用设置并验证项目。"}, Height: 720},
		showcase.Demo{ID: "example/task-browser", Name: "Task browser", Category: "examples", Description: showcase.Text{EN: "Filter, sort and edit tasks by stable identity.", ZH: "按稳定标识筛选、排序和编辑任务。"}, Height: 600})
}()

func findDemo(id string) (showcase.Demo, bool) {
	for _, demo := range directory {
		if demo.ID == id {
			return demo, true
		}
	}
	return showcase.Demo{}, false
}
func groupLabel(category string) string {
	return map[string]string{"foundations": "Foundations", "inputs": "Inputs", "overlays": "Overlays & navigation", "data": "Forms & data", "advanced": "Advanced & layout", "examples": "Composition examples"}[category]
}

type composition struct {
	build               func(nui.Theme)
	deactivate, dispose func()
}

func (p *composition) View(t nui.Theme, _ showcase.Config) { p.build(t) }
func (p *composition) SetWindow(*mygo.Window)              {}
func (p *composition) SetHostedToastViewport(bool)         {}
func (p *composition) SetReport(func(string, []string))    {}
func (p *composition) Dispose() {
	if p.dispose != nil {
		p.dispose()
	}
}
func (p *composition) Deactivate() {
	if p.deactivate != nil {
		p.deactivate()
	}
}

func (a *State) newExample(id string) (preview.Example, error) {
	switch id {
	case "example/workspace":
		return a.workspaceExample(), nil
	case "example/settings":
		model := settings.New()
		return &composition{build: func(t nui.Theme) { model.Panel(t).Style(s.Height(s.Fill)) }, deactivate: model.Deactivate, dispose: model.Dispose}, nil
	case "example/task-browser":
		model := databrowser.New(10000)
		return &composition{build: func(t nui.Theme) { model.Panel(t).Style(s.Height(s.Fill)) }, deactivate: model.Deactivate, dispose: model.Dispose}, nil
	default:
		return preview.New(id)
	}
}

func (a *State) workspaceExample() *composition {
	saved, document, message := ui.NewSignal(0), ui.NewSignal(false), ui.NewSignal("")
	return &composition{build: func(t nui.Theme) {
		nui.Card(t, nui.CardOptions{Title: "NuxtUI Go", Description: "Reusable native components for everyday desktop tools.", Footer: func() {
			nui.Button(t, "Save workspace", nui.ButtonOptions{Leading: lucide.Check()}).OnClick(func() {
				saved.Set(saved.Peek() + 1)
				message.Set(fmt.Sprintf("Workspace saved %d times", saved.Peek()))
			})
			nui.Button(t, "Preferences", nui.ButtonOptions{Variant: nui.Outline, Leading: lucide.Settings()}).OnClick(func() { a.Navigate("theme") })
		}}, func() {
			nui.User(t, nui.UserOptions{Name: "Desktop team", Description: "4 members · updated today", Avatar: nui.AvatarOptions{Text: "DT"}})
			ui.Row().Style(s.Gap(8)).Children(func() {
				nui.Badge(t, "Private", nui.BadgeOptions{Color: nui.Neutral, Variant: nui.Soft})
				nui.Badge(t, "Ready for review", nui.BadgeOptions{Color: nui.Success, Variant: nui.Soft})
			})
			nui.ProgressGroup(t, []nui.ProgressSegment{{ID: "design", Label: "Design", Value: 30, Color: nui.Secondary}, {ID: "implementation", Label: "Implementation", Value: 35, Color: nui.Primary}, {ID: "review", Label: "Review", Value: 15, Color: nui.Warning}}, nui.ProgressGroupOptions{Label: "Milestone completion"})
		})
		ui.Show(document.Get, func() {
			nui.Card(t, nui.CardOptions{Title: "Documents"}, func() {
				ui.Row().Style(s.Wrap(true), s.Gap(12), s.Align(s.Center)).Children(func() {
					nui.Icon(t, lucide.FolderOpen(), nui.IconOptions{})
					nui.Link(t, "Foundation component notes", nui.LinkOptions{}).OnClick(func() { message.Set("Document opened") })
					nui.Button(t, "Remove document", nui.ButtonOptions{Color: nui.Error, Variant: nui.Ghost, Size: nui.SM}).OnClick(func() { document.Set(false) })
				})
			})
		}, func() {
			nui.Empty(t, nui.EmptyOptions{Title: "No documents yet", Description: "Create an example document to see the empty state become a workspace.", Icon: lucide.FolderOpen(), Actions: func() {
				nui.Button(t, "Add example document", nui.ButtonOptions{Leading: lucide.Plus()}).OnClick(func() { document.Set(true) })
			}})
		})
		ui.Text(message).Role(ui.RoleStatus)
	}}
}
