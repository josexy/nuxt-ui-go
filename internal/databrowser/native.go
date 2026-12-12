// Package databrowser demonstrates filtering, paging and editing by stable ID.
package databrowser

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type Task struct{ ID, Name, Status, Team string }
type State struct {
	All                                *ui.Signal[[]Task]
	Query, EditName, Message           *ui.Signal[string]
	Page, Total                        *ui.Signal[int]
	ActiveOnly, Filters, Editing, Dark *ui.Signal[bool]
	Selected, Teams, Expanded          *ui.Set[string]
	Sort                               *ui.Signal[ui.SortOrder]
	EditID                             string
}

func New(count int) *State {
	all := make([]Task, max(0, count))
	for i := range all {
		status := "Active"
		if i%3 == 0 {
			status = "Draft"
		}
		all[i] = Task{fmt.Sprintf("task-%d", i), fmt.Sprintf("Task %05d", i+1), status, []string{"Design", "Engineering", "Operations"}[i%3]}
	}
	a := &State{All: ui.NewSignalFunc(all, slices.Equal), Query: ui.NewSignal(""), EditName: ui.NewSignal(""), Message: ui.NewSignal(""), Page: ui.NewSignal(1), Total: ui.NewSignal(len(all)), ActiveOnly: ui.NewSignal(false), Filters: ui.NewSignal(false), Editing: ui.NewSignal(false), Dark: ui.NewSignal(false), Selected: ui.NewSet[string](), Teams: ui.NewSet[string](), Expanded: ui.NewSet[string](), Sort: ui.NewSignal(ui.SortOrder{})}
	a.Expanded.Add("teams")
	return a
}

func (a *State) selected() string {
	if a.Selected.PeekLen() != 1 {
		return ""
	}
	return a.Selected.PeekKeys()[0]
}
func (a *State) SelectedIDs() []string { ids := a.Selected.PeekKeys(); slices.Sort(ids); return ids }
func (a *State) beginEdit() {
	a.edit(a.selected())
}
func (a *State) edit(id string) {
	for _, task := range a.All.Peek() {
		if task.ID == id {
			a.EditID = id
			a.EditName.Set(task.Name)
			a.Editing.Set(true)
			return
		}
	}
}
func (a *State) save() {
	all := slices.Clone(a.All.Peek())
	for i := range all {
		if all[i].ID == a.EditID {
			all[i].Name = strings.TrimSpace(a.EditName.Peek())
			a.All.Set(all)
			a.Message.Set("Task updated")
			break
		}
	}
	a.Editing.Set(false)
}
func (a *State) Deactivate() { a.Filters.Set(false); a.Editing.Set(false) }
func (a *State) Dispose()    {}

func (a *State) View() {
	t := nui.App(func() nui.AppConfig {
		mode := nui.LightMode
		if a.Dark.Get() {
			mode = nui.DarkMode
		}
		return nui.AppConfig{Mode: mode}
	})
	nui.ToastViewport(t, nui.ToastViewportOptions{})
	nui.Main(t, func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(12)).Children(func() {
			ui.Text("Task browser").Role(ui.RoleHeading).Level(1).Style(s.FontSize(24), s.Grow(1))
			nui.Switch(t, a.Dark, nui.SwitchOptions{Label: "Dark theme"})
		})
		a.Panel(t).Style(s.Grow(1))
	}).Style(s.Padding(24), s.Gap(16), s.Height(s.Fill))
}

func (a *State) Panel(t nui.Theme) ui.Element {
	c := ui.Current()
	rows := ui.NewMemoFunc(func() []Task {
		query, active := strings.ToLower(a.Query.Get()), a.ActiveOnly.Get()
		teams := a.Teams.Keys()
		wanted := map[string]bool{}
		for _, team := range teams {
			wanted[team] = true
		}
		out := []Task{}
		for _, task := range a.All.Get() {
			if active && task.Status != "Active" || query != "" && !strings.Contains(strings.ToLower(task.Name), query) || len(wanted) > 0 && !wanted["teams"] && !wanted[task.Team] {
				continue
			}
			out = append(out, task)
		}
		return out
	}, slices.Equal)
	ui.Watch(func() string {
		keys := a.Teams.Keys()
		slices.Sort(keys)
		return a.Query.Get() + fmt.Sprint(a.ActiveOnly.Get(), keys)
	}, func(string, string) { a.Page.Set(1) })
	ui.Watch(func() int { return len(rows.Get()) }, func(count, _ int) { a.Total.Set(count); a.Page.Set(max(1, min(a.Page.Peek(), max(1, (count+99)/100)))) })
	items := func() []Task {
		all := rows.Get()
		page := max(1, min(a.Page.Get(), max(1, (len(all)+99)/100)))
		start := min(len(all), (page-1)*100)
		return all[start:min(len(all), start+100)]
	}
	return ui.Column().Style(s.MinWidth(0), s.MinHeight(0), s.Gap(16)).Children(func() {
		ui.Row().Style(s.Wrap(true), s.Gap(8)).Children(func() {
			nui.Input(t, a.Query, nui.InputOptions{Label: "Search tasks", Placeholder: "Search tasks", Leading: lucide.Search(), Clearable: true}).Style(s.Grow(1), s.MinWidth(160))
			nui.Button(t, "Filters", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { a.Filters.Set(true) })
			nui.Button(t, "Edit task", func() nui.ButtonOptions { return nui.ButtonOptions{Disabled: a.Selected.Len() != 1} }).OnClick(a.beginEdit)
		})
		ui.Row().Style(s.Gap(12), s.MinWidth(0)).Children(func() {
			nui.TreeMultiple(t, a.Teams, a.Expanded, []nui.TreeNode{{ID: "teams", Label: "Teams", Children: []nui.TreeNode{{ID: "Design", Label: "Design"}, {ID: "Engineering", Label: "Engineering"}, {ID: "Operations", Label: "Operations"}}}}, nui.TreeOptions{Label: "Task teams", Height: 360}).Style(s.Width(150), s.MinWidth(110))
			columns := []nui.TableColumn[Task]{
				{ID: "name", Title: "Task", Width: 300, MinWidth: 160, Value: func(v Task) string { return v.Name }, Compare: func(a, b Task) int { return strings.Compare(a.Name, b.Name) }},
				{ID: "team", Title: "Team", Width: 150, Value: func(v Task) string { return v.Team }, Compare: func(a, b Task) int { return strings.Compare(a.Team, b.Team) }},
				{ID: "status", Title: "Status", Width: 120, Value: func(v Task) string { return v.Status }, Cell: func(task Task) {
					color := nui.Success
					if task.Status == "Draft" {
						color = nui.Neutral
					}
					nui.Badge(t, task.Status, nui.BadgeOptions{Color: color, Variant: nui.Soft})
				}},
			}
			nui.Table(t, items, func(task Task) string { return task.ID }, columns, nui.TableOptions{Label: "Task table", Height: 360, Selected: a.Selected, Sort: a.Sort, OnActivate: a.edit}).Style(s.Grow(1), s.MinWidth(0))
		})
		nui.Pagination(t, a.Page, func() nui.PaginationOptions { return nui.PaginationOptions{Total: a.Total.Get(), PageSize: 100} })
		ui.Textf("%d matching tasks", a.Total)
		ui.Text(a.Message).Role(ui.RoleStatus)
		nui.Slideover(t, a.Filters, nui.SlideoverOptions{Title: "Task filters", Footer: func(t nui.Theme) {
			nui.Button(t, "Apply filters", nui.ButtonOptions{}).OnClick(func() { a.Filters.Set(false) })
		}}, func(t nui.Theme) {
			nui.Checkbox(t, a.ActiveOnly, nui.CheckboxOptions{Label: "Active tasks only"})
			nui.Button(t, "Clear filters", nui.ButtonOptions{Variant: nui.Ghost}).OnClick(func() { a.ActiveOnly.Set(false); a.Teams.Clear(); a.Query.Set("") })
		})
		nui.Modal(t, a.Editing, nui.ModalOptions{Title: "Edit task details", Footer: func(t nui.Theme) {
			nui.Button(t, "Cancel task edit", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { a.Editing.Set(false) })
			nui.Button(t, "Save task", func() nui.ButtonOptions {
				return nui.ButtonOptions{Disabled: strings.TrimSpace(a.EditName.Get()) == ""}
			}).OnClick(func() {
				a.save()
				nui.Toast(c, t, nui.ToastOptions{Title: "Task updated", Description: strings.TrimSpace(a.EditName.Peek()), Color: nui.Success})
			})
		}}, func(t nui.Theme) { nui.Input(t, a.EditName, nui.InputOptions{Label: "Task name"}) })
	})
}
