//go:build nui_legacy

package nui_test

import (
	"context"
	"errors"
	"fmt"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func TestCommandSearchAndCancellation(t *testing.T) {
	metadata := []nui.CommandAction{{ID: "description", Label: "Create", Description: "空白发票", Kbds: []string{"Ctrl", "N"}}, {ID: "suffix", Label: "Workspace", Suffix: "Local"}}
	metadataIndex := nui.NewCommandIndex(metadata)
	metadata[0].Description = "changed"
	metadata[0].Kbds[0] = "changed"
	if hits := metadataIndex.Search(context.Background(), "发票", "", 10); len(hits) != 1 || fmt.Sprint(hits[0].DescriptionHighlights) != "[2 3]" || hits[0].Action.Kbds[0] != "Ctrl" {
		t.Fatalf("description search or index ownership: %+v", hits)
	}
	if hits := metadataIndex.Search(context.Background(), "local", "", 10); len(hits) != 1 || len(hits[0].SuffixHighlights) != 5 {
		t.Fatalf("suffix search: %+v", hits)
	}
	actions := make([]nui.CommandAction, 100000)
	for i := range actions {
		actions[i] = nui.CommandAction{ID: fmt.Sprint(i), Label: fmt.Sprintf("Build %06d", i)}
	}
	actions = append(actions, nui.CommandAction{ID: "unicode", Label: "打开工作区"})
	index := nui.NewCommandIndex(actions)
	matches := index.Search(context.Background(), "打工", "", 20)
	if len(matches) != 1 || fmt.Sprint(matches[0].Highlights) != "[0 2]" {
		t.Fatalf("rune highlights: %+v", matches)
	}
	if n := len(index.Search(context.Background(), "build", "", 100)); n != 100 {
		t.Fatal(n)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if len(index.Search(ctx, "build", "", 100)) != 0 {
		t.Fatal("canceled search")
	}
	var s nui.CommandPaletteState
	s.SetIndex(index)
	selected := ""
	limit := 10
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.CommandPalette(c, th, &s, nui.CommandPaletteOptions{Limit: limit, OnSelect: func(id string) { selected = id }})
	}, 700, 600)
	tt.Key(ui.Ctrl, ui.KeyK)
	awaitCommandResults(t, tt, func() bool { return !s.Results.Loading })
	limit = 25
	tt.Frame()
	awaitCommandResults(t, tt, func() bool { return !s.Results.Loading })
	if len(s.Results.Items) != 25 {
		t.Fatalf("updated command limit: %d", len(s.Results.Items))
	}
	click(t, tt, "Search Command palette")
	tt.Type("打工")
	awaitCommandResults(t, tt, func() bool { return !s.Results.Loading })
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if selected != "unicode" || s.Open {
		t.Fatalf("activation %q open %v", selected, s.Open)
	}
	s.Open = true
	tt.Frame()
	oldCtx, ticket := s.Results.Start(context.Background(), "old")
	s.Close()
	if oldCtx.Err() == nil || s.Results.Complete(ticket, matches, nil) {
		t.Fatal("close accepted old results")
	}
	tt.Frame()
}

func TestNestedCommandsAndShortcut(t *testing.T) {
	var s nui.CommandPaletteState
	var returnFocus ui.Handle
	called := 0
	keepOpen, prevent := false, false
	events := 0
	s.SetIndex(nui.NewCommandIndex([]nui.CommandAction{{ID: "appearance", Label: "Appearance", Children: []nui.CommandAction{{ID: "dark", Label: "Dark", OnSelect: func() { called++ }}}}, {ID: "quick", Label: "Quick", Key: ui.KeyJ, Mods: ui.Ctrl, OnSelect: func() { called += 10 }}}))
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Button(c.Key("target"), th, "Focus destination", nui.ButtonOptions{}).Bind(&returnFocus)
		nui.Button(c.Key("opener"), th, "Open nested commands", nui.ButtonOptions{}).OnClick(func() { s.Open = true })
		nui.CommandPalette(c, th, &s, nui.CommandPaletteOptions{CloseOnSelect: nui.Set(!keepOpen), OnSelectEvent: func(e *nui.CommandEvent) {
			events++
			if prevent {
				e.PreventDefault()
			}
		}, Modal: nui.ModalOptions{ReturnFocus: &returnFocus}})
	}, 700, 600)
	tt.Key(ui.Ctrl, ui.KeyJ)
	if called != 10 {
		t.Fatal("action shortcut")
	}
	click(t, tt, "Open nested commands")
	awaitCommandResults(t, tt, func() bool { return !s.Results.Loading })
	click(t, tt, "Appearance")
	awaitCommandResults(t, tt, func() bool { return !s.Results.Loading })
	click(t, tt, "Dark")
	if called != 11 || s.Open {
		t.Fatal("nested activation")
	}
	tt.Frame()
	if !tt.Focused("Focus destination") {
		t.Fatal("palette skipped explicit return focus")
	}
	s.Open = true
	tt.Frame()
	awaitCommandResults(t, tt, func() bool { return !s.Results.Loading })
	click(t, tt, "Search Command palette")
	tt.Key(0, ui.KeyBackspace)
	awaitCommandResults(t, tt, func() bool { return !s.Results.Loading })
	if !tt.HasText("Appearance") {
		t.Fatal("empty Backspace did not return to parent commands")
	}
	keepOpen, prevent = true, true
	tt.Frame()
	before := called
	click(t, tt, "Quick")
	if called != before || !s.Open {
		t.Fatal("canceled command executed or closed")
	}
	prevent = false
	tt.Frame()
	click(t, tt, "Quick")
	click(t, tt, "Quick")
	if called != before+20 || !s.Open || events != 5 {
		t.Fatalf("repeat keep-open activation: calls=%d events=%d open=%v", called, events, s.Open)
	}
}

func TestCommandPendingDoesNotActivateOldResult(t *testing.T) {
	var s nui.CommandPaletteState
	var ticket nui.QueryTicket
	var queryCtx context.Context
	called := 0
	delay := time.Duration(0)
	disabled := false
	s.Open = true
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.CommandPalette(c, th, &s, nui.CommandPaletteOptions{SearchDelay: delay, Disabled: disabled, Search: func(ctx context.Context, next nui.QueryTicket, query, parent string) { queryCtx, ticket = ctx, next }})
	}, 700, 600)
	if !s.Results.Complete(ticket, []nui.CommandMatch{{Action: nui.CommandAction{ID: "old", Label: "Old result", OnSelect: func() { called++ }}}}, nil) {
		t.Fatal("initial result")
	}
	tt.Frame()
	click(t, tt, "Search Command palette")
	tt.Type("new query")
	tt.Key(0, ui.KeyEnter)
	if called != 0 || !s.Open || !s.Results.Loading {
		t.Fatal("stale action activated")
	}
	old := ticket
	tt.Key(0, ui.KeyEscape)
	if queryCtx.Err() == nil || s.Results.Complete(old, nil, nil) {
		t.Fatal("external search survived close")
	}
	s.Open = true
	tt.Frame()
	old = ticket
	s.Close()
	s.Open = true
	tt.Frame()
	if ticket == old || !s.Results.Loading {
		t.Fatal("same-frame close/reopen did not start a fresh search")
	}
	if !s.Results.Complete(ticket, []nui.CommandMatch{{Action: nui.CommandAction{ID: "parent", Label: "Parent command", Children: []nui.CommandAction{{ID: "leaf", Label: "Leaf command"}}}}}, nil) {
		t.Fatal("parent result rejected")
	}
	tt.Frame()
	click(t, tt, "Parent command")
	old = ticket
	s.Back()
	if queryCtx.Err() == nil || s.Results.Complete(old, nil, nil) {
		t.Fatal("back did not immediately cancel its child request")
	}
	tt.Frame()
	old = ticket
	oldCtx := queryCtx
	delay = 100 * time.Millisecond
	tt.Frame()
	click(t, tt, "Search Command palette")
	tt.Type("x")
	if oldCtx.Err() == nil || ticket != old || !s.Searching() {
		t.Fatal("debounce did not cancel immediately and defer dispatch")
	}
	tt.Advance(50 * time.Millisecond)
	tt.Type("y")
	tt.Advance(99 * time.Millisecond)
	if ticket != old {
		t.Fatal("debounce did not restart after another keystroke")
	}
	tt.Advance(time.Millisecond)
	tt.Frame()
	if ticket == old || ticket.Query != "xy" {
		t.Fatalf("trailing search was lost: ticket=%+v query=%q", ticket, s.Query)
	}
	disabled = true
	tt.Frame()
	if queryCtx.Err() == nil || s.Results.Complete(ticket, nil, nil) {
		t.Fatal("disabled palette accepted its pending result")
	}
	tt.Key(ui.Ctrl, ui.KeyK)
	if !s.Open {
		t.Fatal("disabled palette accepted its global shortcut")
	}
}

func TestHorizontalNavigationKeyboard(t *testing.T) {
	active := "overview"
	prevent := true
	navigations, events := 0, 0
	var state nui.NavigationState
	items := []nui.NavigationItem{{ID: "overview", Label: "Overview", Icon: lucide.House()}, {ID: "tools", Label: "Tools", Children: []nui.NavigationItem{{ID: "export", Label: "Export report"}}}}
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.NavigationMenu(c, th, &active, &state, items, nui.NavigationOptions{Compact: true, OnSelect: func(e *nui.NavigationEvent) {
			events++
			if prevent {
				e.PreventDefault()
			}
		}, OnNavigate: func(string) { navigations++ }})
	}, 500, 400)
	if bounds(t, tt, "Overview").W < 70 {
		t.Fatal("horizontal navigation incorrectly hid its label in Compact mode")
	}
	click(t, tt, "Overview")
	events = 0
	tt.Key(0, ui.KeyLeft)
	if !tt.Focused("Overview") {
		t.Fatal("horizontal navigation wrapped at its start")
	}
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Tools") {
		t.Fatal("horizontal focus group")
	}
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Tools") {
		t.Fatal("horizontal navigation wrapped at its end")
	}
	tt.Key(0, ui.KeyEnter)
	click(t, tt, "Export report")
	if active != "overview" || !tt.HasText("Export report") {
		t.Fatal("canceled navigation changed destination or closed its menu")
	}
	prevent = false
	tt.Frame()
	click(t, tt, "Export report")
	if active != "export" || navigations != 1 || events != 2 {
		t.Fatalf("nested navigation callback: active=%s navigations=%d events=%d", active, navigations, events)
	}
	tt.Frame()
	items = items[:1]
	tt.Frame()
	if !tt.Focused("Overview") {
		t.Fatal("removing the focused navigation item lost focus")
	}
}

func TestUploadsValidationDropAndTasks(t *testing.T) {
	for _, accept := range [][]string{{"*"}, {"*/*"}, {" , "}, {".tar.gz"}, {".png, .TAR.GZ"}, {"application/*"}} {
		if err := (nui.UploadRules{Accept: accept}).Validate(nui.UploadFile{Name: "ARCHIVE.TAR.GZ", MIME: "application/gzip; charset=binary", Size: 1}); err != nil {
			t.Fatalf("accepted type %v: %v", accept, err)
		}
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "review.txt")
	if err := os.WriteFile(path, []byte("review"), 0600); err != nil {
		t.Fatal(err)
	}
	var s nui.FileUploadState
	rules := nui.UploadRules{Accept: []string{".txt"}, MaxBytes: 10, MaxFiles: 2}
	chooseCalls, rejected, chooses := 0, 0, 0
	dropzone, empty := true, false
	inside := false
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		position := nui.UploadOutside
		if inside {
			position = nui.UploadInside
		}
		nui.FileUpload(c, th, &s, nui.FileUploadOptions{Label: "Attachments", Rules: rules, Layout: nui.UploadList, Position: position, Dropzone: nui.Set(dropzone), Choose: func(ctx context.Context) ([]nui.UploadFile, error) {
			chooses++
			if empty {
				return nil, nil
			}
			return nui.InspectUploadFiles(ctx, []string{path})
		}, OnChange: func([]nui.UploadFile) { chooseCalls++ }, OnReject: func(files []nui.UploadFile) { rejected += len(files) }}).Width(450)
	}, 500, 600)
	// The interactive area is the picker's button (D7).
	click(t, tt, "Attachments")
	awaitCommandResults(t, tt, func() bool { return !s.Pending() })
	if len(s.Files) != 1 || s.Files[0].Status != nui.UploadReady || chooseCalls != 1 {
		t.Fatalf("picker %+v", s.Files)
	}
	click(t, tt, "Attachments")
	awaitCommandResults(t, tt, func() bool { return !s.Pending() })
	empty = true
	click(t, tt, "Attachments")
	awaitCommandResults(t, tt, func() bool { return !s.Pending() })
	if chooseCalls != 1 || chooses != 3 {
		t.Fatalf("duplicate/canceled picker emitted change: %d/%d", chooseCalls, chooses)
	}
	empty = false
	dropzone = false
	tt.Frame()
	r, _ := tt.Find("Attachments")
	if tt.DropFiles(r.X+r.W/2, r.Y+10, path) {
		t.Fatal("disabled dropzone registered a target")
	}
	dropzone, inside = true, true
	tt.Frame()
	file := s.Files[0]
	ctx, ticket := s.Begin(file.ID)
	s.Report(ticket, .5, false, nil)
	tt.Frame()
	click(t, tt, "Cancel review.txt")
	if ctx.Err() == nil || s.Report(ticket, 1, true, nil) {
		t.Fatal("canceled upload accepted completion")
	}
	_, retry := s.Begin(file.ID)
	if !s.Report(retry, .4, false, errors.New("Connection lost")) || s.Files[0].Status != nui.UploadFailed {
		t.Fatal("failure")
	}
	tt.Frame() // Publish the asynchronous status and changed button geometry.
	click(t, tt, "Remove review.txt")
	if len(s.Files) != 0 {
		t.Fatal("remove")
	}
	if !tt.Focused("Attachments") {
		t.Fatal("removing a file did not return focus to picker")
	}
	if chooses != 3 {
		t.Fatal("nested file action reopened picker")
	}
	r, ok := tt.Find("Attachments")
	if !ok {
		t.Fatal("drop zone")
	}
	if !tt.DropFiles(r.X+r.W/2, r.Y+10, path) {
		t.Fatal("drop refused")
	}
	awaitCommandResults(t, tt, func() bool { return !s.Pending() })
	if len(s.Files) != 1 {
		t.Fatal("dropped file")
	}
	rules.MaxFiles = 1
	other := filepath.Join(dir, "extra.txt")
	if err := os.WriteFile(other, []byte("extra"), 0600); err != nil {
		t.Fatal(err)
	}
	tt.DropFiles(r.X+r.W/2, r.Y+10, other)
	awaitCommandResults(t, tt, func() bool { return !s.Pending() })
	if len(s.Files) != 2 || rejected != 1 || s.Files[1].Status != nui.UploadRejected {
		t.Fatalf("count limit/reject: %+v, %d", s.Files, rejected)
	}
	s.Remove(s.Files[1].ID)
	s.Add([]nui.UploadFile{{Path: "big.txt", Name: "big.txt", Size: 11}, {Path: "image.png", Name: "image.png", Size: 2}, {Path: "missing.txt", Name: "missing.txt", Error: "Not found"}}, rules)
	for _, f := range s.Files[1:] {
		if f.Status != nui.UploadRejected || f.Error == "" {
			t.Fatal("validation", f)
		}
	}
	s.Add([]nui.UploadFile{file}, rules)
	if len(s.Files) != 4 {
		t.Fatal("duplicate paths")
	}
	s.Dispose()
	var seeded nui.FileUploadState
	seeded.Files = []nui.UploadFile{{ID: "file-1", Name: "existing.txt"}}
	seeded.Add([]nui.UploadFile{{Name: "new.txt"}}, nui.UploadRules{})
	if seeded.Files[0].ID == seeded.Files[1].ID {
		t.Fatal("generated identity collides with supplied metadata")
	}
}

func TestUploadDisposeIgnoresLatePicker(t *testing.T) {
	for _, mode := range []string{"dispose", "disabled", "parent"} {
		t.Run(mode, func(t *testing.T) {
			var s nui.FileUploadState
			started := make(chan struct{})
			release := make(chan struct{})
			returned := make(chan struct{})
			disabled, changes := false, 0
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.App(c, nui.AppConfig{})
				ui.Column(c).Disabled(disabled && mode == "parent").Children(func() {
					nui.FileUpload(c, th, &s, nui.FileUploadOptions{Label: "Files", Disabled: disabled && mode == "disabled", OnChange: func([]nui.UploadFile) { changes++ }, Choose: func(ctx context.Context) ([]nui.UploadFile, error) {
						close(started)
						<-release
						defer close(returned)
						return []nui.UploadFile{{Name: "late.txt", Size: 1}}, nil
					}})
				})
			}, 500, 400)
			click(t, tt, "Files")
			<-started
			if mode == "dispose" {
				s.Dispose()
			} else {
				disabled = true
				tt.Frame()
			}
			close(release)
			<-returned
			tt.Frame()
			if s.Pending() || len(s.Files) != 0 || changes != 0 {
				t.Fatal("late picker retained")
			}
		})
	}
}

func TestChartScaleGapsAndKeyboard(t *testing.T) {
	var s nui.ChartState
	if err := s.SetData([]float64{0, 1, 2, 3, 4}, []nui.ChartSeries{{ID: "a", Label: "Builds", Values: []float64{1, 2, math.NaN(), -1, 3}}, {ID: "b", Label: "Reviews", Values: []float64{3, 2, 1, 2, 1}}}); err != nil {
		t.Fatal(err)
	}
	kind := nui.ChartLine
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Chart(c, th, &s, nui.ChartOptions{Label: "Activity", Kind: kind}).Width(600)
	}, 640, 400)
	click(t, tt, "Activity")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyRight)
	if s.Selected != 1 {
		t.Fatalf("chart selected %d", s.Selected)
	}
	// Both series must paint: a second Draw callback must not replace the first.
	im := tt.Image()
	green, blue := 0, 0
	for y := 0; y < im.Bounds().Dy(); y++ {
		for x := 0; x < im.Bounds().Dx(); x++ {
			r, g, b, _ := im.At(x, y).RGBA()
			if g > r*2 && g > b*13/10 {
				green++
			}
			if b > r*2 && b > g*11/10 {
				blue++
			}
		}
	}
	if green < 50 || blue < 50 {
		t.Fatalf("series colors green=%d blue=%d", green, blue)
	}
	for _, k := range []nui.ChartKind{nui.ChartBar, nui.ChartArea} {
		kind = k
		tt.Frame()
		_ = tt.Image()
	}
	if err := s.SetData([]float64{1, 0}, nil); err == nil {
		t.Fatal("unsorted X")
	}
	if err := s.SetData(nil, nil); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.Find("No chart data"); !ok {
		t.Fatal("empty")
	}
}

func TestChartWorkload(t *testing.T) {
	for _, n := range []int{100, 10000, 100000} {
		var s nui.ChartState
		x, y := make([]float64, n), make([]float64, n)
		for i := range x {
			x[i] = float64(i)
			y[i] = math.Sin(float64(i) / 25)
		}
		if err := s.SetData(x, []nui.ChartSeries{{ID: "a", Values: y}}); err != nil {
			t.Fatal(err)
		}
		s.Prepare(640)
		if s.SampleCount() > 2564 {
			t.Fatalf("unbounded samples %d", s.SampleCount())
		}
		t.Logf("points=%d sampled=%d", n, s.SampleCount())
		for i := range y {
			if i%2 == 0 {
				y[i] = math.NaN()
			}
		}
		_ = s.SetData(x, []nui.ChartSeries{{ID: "a", Values: y}})
		s.Prepare(640)
		if s.SampleCount() > 2564 {
			t.Fatal("unbounded sparse samples")
		}
	}
}

func TestDrawerDragAndKeyboard(t *testing.T) {
	s := nui.DrawerState{Open: true}
	closed := 0
	snaps, prevented := 0, 0
	dismissible := true
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		th.Motion.Reduce = true
		nui.Drawer(c, th, &s, nui.DrawerOptions{Title: "Inspector", Dismissible: nui.Set(dismissible), OnClose: func() { closed++ }, OnClosePrevent: func() { prevented++ }, OnSnap: func(int) { snaps++ }, SnapPoints: []float32{.4, .8}}, func(t nui.Theme) {
			for range 20 {
				ui.Text(c, "Scrollable content")
			}
		})
	}, 800, 600)
	click(t, tt, "Resize Inspector")
	tt.Key(0, ui.KeyHome)
	if snaps != 0 {
		t.Fatal("unchanged drawer snap emitted a notification")
	}
	tt.Key(0, ui.KeyEnd)
	if s.Snap != 1 {
		t.Fatal("keyboard snap")
	}
	r, _ := tt.Find("Resize Inspector")
	tt.Press(r.X+20, r.Y+8)
	tt.Move(r.X+20, r.Y+160)
	tt.SetFocused(false)
	tt.SetFocused(true)
	tt.Frame()
	if !s.Open || s.Snap != 1 {
		t.Fatalf("canceled drag changed state: %+v", s)
	}
	click(t, tt, "Resize Inspector")
	tt.Key(0, ui.KeyHome)
	dismissible = false
	tt.Frame()
	r, _ = tt.Find("Resize Inspector")
	tt.Press(r.X+20, r.Y+8)
	tt.Move(r.X+20, r.Y+180)
	tt.Advance(time.Second)
	tt.Release(r.X+20, r.Y+180)
	tt.Advance(time.Second)
	if !s.Open || closed != 0 || prevented != 1 {
		t.Fatalf("prevented drawer drag: open=%v closed=%d prevented=%d", s.Open, closed, prevented)
	}
	dismissible = true
	tt.Frame()
	r, _ = tt.Find("Resize Inspector")
	tt.Press(r.X+20, r.Y+8)
	tt.Move(r.X+20, r.Y+180)
	tt.Advance(time.Second)
	tt.Release(r.X+20, r.Y+180)
	tt.Advance(time.Second)
	if s.Open || closed != 1 {
		t.Fatalf("drag close open=%v count=%d", s.Open, closed)
	}
	s.Open = true
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if s.Open {
		t.Fatal("escape")
	}
}

func TestCarouselMotionAndRemoval(t *testing.T) {
	var s nui.CarouselState
	active, show := true, true
	watch, stop := true, true
	changes := 0
	items := []nui.CarouselItem{{ID: "one", Label: "One"}, {ID: "two", Label: "Two"}, {ID: "three", Label: "Three"}}
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		if show {
			nui.Carousel(c, th, &s, items, nui.CarouselOptions{Label: "Guide", Autoplay: time.Second, Active: nui.Set(active), Wrap: true, WatchDrag: nui.Set(watch), StopOnInteraction: nui.Set(stop), OnChange: func(int) { changes++ }}).Width(400)
		}
	}, 500, 400)
	tt.Move(490, 390)
	tt.Frame()
	tt.Advance(1100 * time.Millisecond)
	if s.Index != 1 {
		t.Fatalf("autoplay %d", s.Index)
	}
	viewport, _ := tt.Find("Guide slides")
	slide, _ := tt.Find("Two")
	if changes != 1 || slide.X < viewport.X || slide.X+slide.W > viewport.X+viewport.W+1 {
		t.Fatalf("autoplay model/display mismatch: changes=%d slide=%+v view=%+v", changes, slide, viewport)
	}
	click(t, tt, "Pause Guide")
	index := s.Index
	tt.Move(490, 390)
	tt.Advance(2 * time.Second)
	if s.Index != index {
		t.Fatal("pause")
	}
	s.Paused = false
	click(t, tt, "Guide slides")
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyRight)
	if s.Index != 0 {
		t.Fatal("wrapped keyboard")
	}
	if !s.Paused {
		t.Fatal("navigation did not stop autoplay")
	}
	r, _ := tt.Find("Guide slides")
	tt.Press(r.X+300, r.Y+30)
	tt.Move(r.X+50, r.Y+30)
	tt.Advance(time.Second)
	tt.Release(r.X+50, r.Y+30)
	if s.Index != 1 {
		t.Fatalf("drag %d", s.Index)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Press(r.X+300, r.Y+30)
	tt.Move(r.X+50, r.Y+30)
	tt.Advance(time.Second)
	tt.Release(r.X+50, r.Y+30)
	if s.Index != 2 {
		t.Fatalf("drag wrapped at the final slide: %d", s.Index)
	}
	watch = false
	tt.Frame()
	tt.Press(r.X+50, r.Y+30)
	tt.Move(r.X+300, r.Y+30)
	tt.Release(r.X+300, r.Y+30)
	if s.Index != 2 {
		t.Fatal("disabled WatchDrag changed slide")
	}
	watch, stop = true, false
	s.Paused = false
	tt.Frame()
	tt.Key(0, ui.KeyHome)
	if s.Paused {
		t.Fatal("StopOnInteraction=false still stopped autoplay")
	}
	s.Paused = false
	active = false
	tt.Frame()
	index = s.Index
	tt.Advance(3 * time.Second)
	if s.Index != index || tt.FramePending() {
		t.Fatal("inactive animation")
	}
	active = true
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Advance(3 * time.Second)
	if s.Index != index {
		t.Fatal("reduced motion")
	}
	draft := "kept"
	items[2].Build = func(c *ui.Context, th nui.Theme) { nui.Input(c, th, &draft, nui.InputOptions{Label: "Third draft"}) }
	s.Index = 2
	tt.Frame()
	click(t, tt, "Third draft")
	beforeRemoval := changes
	items = items[:1]
	tt.Frame()
	if s.Index != 0 {
		t.Fatal("content removal")
	}
	if !tt.Focused("Guide slides") || changes != beforeRemoval {
		t.Fatal("external removal lost focus or emitted a navigation event")
	}
	show = false
	tt.Frame()
	tt.Advance(3 * time.Second)
	if tt.FramePending() {
		t.Fatal("unmounted carousel running")
	}
}

func TestMarqueeStops(t *testing.T) {
	var s nui.MarqueeState
	active, show := true, true
	disabled := false
	key := "a"
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		if show {
			ui.Box(c).Disabled(disabled).Children(func() {
				nui.Marquee(c, th, &s, nui.MarqueeOptions{Label: "Updates", Active: nui.Set(active), ContentKey: key}, func() { ui.Text(c, strings.Repeat("Build passed   ", 30)).NoWrap() }).Width(300)
			})
		}
	}, 400, 200)
	tt.Move(390, 190)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame() // Offset is the phase as of the last build.
	if s.Offset == 0 {
		t.Fatal("marquee did not advance")
	}
	disabled = true
	tt.Frame()
	disabledOffset := s.Offset
	tt.Advance(time.Second)
	if s.Offset != disabledOffset || tt.FramePending() {
		t.Fatal("disabled ancestor did not stop the marquee")
	}
	disabled = false
	s.Paused = true
	tt.Frame()
	before := s.Offset
	tt.Advance(time.Second)
	if s.Offset != before {
		t.Fatal("pause")
	}
	s.Paused = false
	active = false
	tt.Frame()
	tt.Advance(time.Second)
	if s.Offset != before || tt.FramePending() {
		t.Fatal("inactive")
	}
	key = "b"
	tt.Frame()
	if s.Offset != 0 {
		t.Fatal("content reset")
	}
	active = true
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Advance(time.Second)
	if s.Offset != 0 || tt.FramePending() {
		t.Fatal("reduced")
	}
	show = false
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("unmounted")
	}
}

func TestNavigationSplitterAndLayouts(t *testing.T) {
	active := "one"
	var nav nui.NavigationState
	collapsed := false
	value := float32(50)
	count := 0
	splitChanges := 0
	items := []nui.NavigationItem{{ID: "one", Label: "Overview"}, {ID: "group", Label: "Manage", Children: []nui.NavigationItem{{ID: "two", Label: "Members"}, {ID: "disabled", Label: "Unavailable", Disabled: true}}}}
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Fill().Children(func() {
			nui.HeaderLayout(c, th, nui.HeaderOptions{Title: "Workspace with a long title"})
			ui.Row(c).Grow(1).MinHeight(0).Children(func() {
				nui.Sidebar(c, th, &collapsed, nui.SidebarOptions{Title: "Workspace"}, func(c *ui.Context, th nui.Theme, compact bool) {
					nui.NavigationMenu(c, th, &active, &nav, items, nui.NavigationOptions{Vertical: true, OnNavigate: func(string) { count++ }})
				})
				nui.Splitter(c, th, &value, nui.SplitterOptions{Percent: true, Min: nui.Set(float32(30)), Max: nui.Set(float32(70)), OnChange: func(float32) { splitChanges++ }}, func() { ui.Text(c, "First") }, func() { ui.Text(c, "Second") }).Grow(1)
			})
			nui.FooterLayout(c, th, nui.FooterOptions{Text: "Ready"})
		})
	}, 800, 500)
	click(t, tt, "Manage")
	tt.Advance(250 * time.Millisecond) // the children's height reveal
	click(t, tt, "Members")
	if active != "two" || count != 1 {
		t.Fatal("navigation")
	}
	click(t, tt, "Unavailable")
	if active != "two" {
		t.Fatal("disabled")
	}
	click(t, tt, "Members")
	nav.Expanded["group"] = false
	tt.Frame()
	if !tt.Focused("Manage") {
		t.Fatal("external collapse lost child focus")
	}
	click(t, tt, "Toggle sidebar")
	if !collapsed {
		t.Fatal("sidebar")
	}
	// The focusable divider is one DIP wide; pressing its wider grip focuses it.
	clickOver(t, tt, "Divider")
	for range 20 {
		tt.Key(0, ui.KeyRight)
	}
	if value > 70 {
		t.Fatalf("split limit %g", value)
	}
	atLimit := splitChanges
	tt.Key(0, ui.KeyRight)
	if splitChanges != atLimit {
		t.Fatal("splitter notified repeatedly at Max")
	}
	for range 30 {
		tt.Key(0, ui.KeyLeft)
	}
	if value < 30 {
		t.Fatal("split min")
	}
	tt.SetSize(400, 600)
	tt.SetPreferences(ui.Preferences{TextScale: 1.5})
	_ = tt.Image()
	t.Run("nested splitter junction", func(t *testing.T) {
		for _, vert := range []bool{false, true} {
			for _, rtl := range []bool{false, true} {
				outer, inner := float32(40), float32(55)
				style := func(label string) func(nui.Slot, ui.Element) {
					return func(slot nui.Slot, e ui.Element) {
						if slot == nui.Indicator {
							e.Label(label)
						}
					}
				}
				p := ui.NewTester(func(c *ui.Context) {
					th := nui.App(c, nui.AppConfig{})
					nui.Splitter(c.Key("outer"), th, &outer, nui.SplitterOptions{Percent: true, Vertical: vert, Style: style("Outer line")}, nil, func() {
						nui.Splitter(c.Key("inner"), th, &inner, nui.SplitterOptions{Percent: true, Vertical: !vert, Style: style("Inner line")}, nil, nil).Fill()
					}).Fill()
				}, 500, 300)
				if rtl {
					p.SetDirection(ui.RightToLeft)
				}
				p.Frame()
				a, b := bounds(t, p, "Outer line"), bounds(t, p, "Inner line")
				gap := b.X - (a.X + a.W)
				if vert {
					gap = b.Y - (a.Y + a.H)
				} else if rtl {
					gap = a.X - (b.X + b.W)
				}
				if math.Abs(float64(gap)) > .01 {
					t.Fatalf("nested lines leave a gap: vertical=%t rtl=%t gap=%g", vert, rtl, gap)
				}
				for _, offset := range []float32{-2, 2} {
					a = bounds(t, p, "Outer line")
					x, y, dx, dy := a.X+a.W/2+offset, a.Y+10, float32(12), float32(0)
					if vert {
						x, y, dx, dy = a.X+10, a.Y+a.H/2+offset, 0, 12
					}
					before := outer
					p.Press(x, y)
					p.Move(x+dx, y+dy)
					p.Release(x+dx, y+dy)
					if outer == before || inner != 55 {
						t.Fatalf("divider hit area failed: vertical=%t rtl=%t offset=%g", vert, rtl, offset)
					}
				}
				parityScreenshot(t, p, fmt.Sprintf("splitter-junction-vertical-%t-rtl-%t", vert, rtl))
			}
		}
	})
	t.Run("splitter contract", func(t *testing.T) {
		value, changes := float32(50), 0
		disabled, parentDisabled, vert := true, false, false
		draft := "draft"
		step := float32(5)
		lo, hi := float32(30), float32(70)
		var editor ui.Handle
		p := ui.NewTester(func(c *ui.Context) {
			th := nui.App(c, nui.AppConfig{})
			ui.Box(c).Fill().Disabled(parentDisabled).Children(func() {
				nui.Splitter(c.Key("split"), th, &value, nui.SplitterOptions{
					Percent: true, Vertical: vert, Disabled: disabled, Min: nui.Set(lo), Max: nui.Set(hi), KeyboardResizeBy: nui.Set(step),
					OnChange: func(float32) { changes++ },
				}, func() {
					nui.Input(c.Key("editor"), th, &draft, nui.InputOptions{Label: "Pane editor"}).Bind(&editor)
				}, func() { ui.Text(c, "Preview").Label("Second pane") }).Fill()
			})
		}, 500, 300)
		click(t, p, "Pane editor")
		p.Key(ui.Ctrl, ui.KeyA)
		p.Type("editable while locked")
		if draft != "editable while locked" {
			t.Fatalf("Disabled also disabled the panel: %q", draft)
		}
		clickOver(t, p, "Divider") // its grip takes the press
		p.Key(0, ui.KeyRight)
		if value != 50 || changes != 0 {
			t.Fatal("disabled divider moved")
		}
		disabled = false
		p.Frame()
		clickOver(t, p, "Divider")
		p.Key(0, ui.KeyRight)
		if math.Abs(float64(value-55)) > .01 || changes != 1 {
			t.Fatalf("keyboard step: %g, %d changes", value, changes)
		}
		p.Key(0, ui.KeyEnd)
		before := changes
		for range 3 {
			p.Key(0, ui.KeyRight)
		}
		if value != 70 || changes != before {
			t.Fatalf("boundary repeated change: %g, %d -> %d", value, before, changes)
		}
		p.SetDirection(ui.RightToLeft)
		p.Key(0, ui.KeyRight)
		if math.Abs(float64(value-65)) > .01 {
			t.Fatalf("RTL physical right: %g", value)
		}
		vert = true
		p.Frame()
		p.Key(0, ui.KeyUp)
		if math.Abs(float64(value-60)) > .01 {
			t.Fatalf("vertical up: %g", value)
		}
		step = 0
		p.Frame()
		before = changes
		beforeValue := value
		p.Key(0, ui.KeyDown)
		if value != beforeValue || changes != before {
			t.Fatal("explicit zero arrow step moved")
		}
		click(t, p, "Pane editor")
		vert = false
		p.SetSize(300, 200)
		p.SetPreferences(ui.Preferences{TextScale: 1.5})
		if !p.Focused("Pane editor") || draft != "editable while locked" {
			t.Fatal("layout change lost pane draft or focus")
		}
		parentDisabled = true
		p.Frame()
		click(t, p, "Pane editor")
		p.Type("blocked")
		if draft != "editable while locked" {
			t.Fatal("disabled ancestor did not disable contents")
		}
		lo, hi, value = 0, 0, 50
		p.Frame()
		if value != 0 || changes != before {
			t.Fatal("explicit zero range or external clamp emitted a change")
		}
	})
}

func TestSplitterPointerHighlightClearsAfterDrag(t *testing.T) {
	theme := nui.Light()
	size, changes := float32(120), 0
	tt := ui.NewTester(func(c *ui.Context) {
		nui.Splitter(c.Key("splitter"), theme, &size, nui.SplitterOptions{
			Label:    "Panel divider",
			Max:      nui.Set(float32(180)),
			OnChange: func(float32) { changes++ },
		}, nil, nil).Fill()
	}, 320, 120)

	checkHighlight := func(stage string, want bool) {
		t.Helper()
		r := bounds(t, tt, "Panel divider")
		if got := strokePixels(tt.Image(), r, 1, true, rgba(theme.Primary)) > 0; got != want {
			t.Fatalf("%s: highlighted = %t, want %t", stage, got, want)
		}
	}
	checkHighlight("idle", false)
	r := bounds(t, tt, "Panel divider")
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Move(x, y)
	checkHighlight("hover", true)
	tt.Press(x, y)
	tt.Move(x+100, y)
	checkHighlight("held beyond the resize limit", true)
	tt.Release(x+100, y)
	checkHighlight("released outside the drag target", false)
	if size != 180 || changes != 1 {
		t.Fatalf("drag size = %g, changes = %d", size, changes)
	}

	tt.Key(0, ui.KeyLeft)
	if size != 170 || changes != 2 {
		t.Fatalf("keyboard resize after drag: size = %g, changes = %d", size, changes)
	}
	tt.ClickAt(x+100, y)
	tt.Key(0, ui.KeyTab)
	checkHighlight("keyboard focus with pointer outside", true)
}

func TestFileUploadFieldDisablingCancelsPending(t *testing.T) {
	var state nui.FileUploadState
	defer state.Dispose()
	disabled := true
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.FormField(c, th, nui.FormFieldOptions{Label: "Files", Disabled: disabled}, func(th nui.Theme) {
			nui.FileUpload(c, th, &state, nui.FileUploadOptions{ChooseLabel: "Choose", Choose: func(ctx context.Context) ([]nui.UploadFile, error) { <-ctx.Done(); return nil, ctx.Err() }})
		})
	}, 500, 350)
	click(t, tt, "Choose")
	if state.Pending() {
		t.Fatal("inherited disabled allowed file picker")
	}
	disabled = false
	tt.Frame()
	click(t, tt, "Choose")
	if !state.Pending() {
		t.Fatal("enabled picker did not start")
	}
	disabled = true
	tt.Frame()
	if state.Pending() {
		t.Fatal("disabled form left file picker task active")
	}
}

func TestFileUploadAreaIsTheButton(t *testing.T) {
	var s nui.FileUploadState
	calls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(20).Children(func() {
			nui.Button(c, th, "Before", nui.ButtonOptions{})
			nui.FileUpload(c, th, &s, nui.FileUploadOptions{Label: "Attachments", Choose: func(context.Context) ([]nui.UploadFile, error) { calls++; return nil, nil }}).Width(300)
		})
	}, 400, 400)
	t.Cleanup(s.Dispose)
	if tt.HasText("Choose files") {
		t.Fatal("the interactive area still shows a Choose button")
	}
	click(t, tt, "Before")
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Attachments") {
		t.Fatal("the area is not focusable")
	}
	tt.Key(0, ui.KeyEnter)
	awaitCommandResults(t, tt, func() bool { return !s.Pending() })
	tt.Key(0, ui.KeySpace)
	awaitCommandResults(t, tt, func() bool { return !s.Pending() })
	if calls != 2 {
		t.Fatalf("Enter and Space opened the picker %d times, want 2", calls)
	}
}

func TestMarqueeDefaults(t *testing.T) {
	var s nui.MarqueeState
	builds := 0
	repeat := nui.Optional[int]{}
	parts := 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		builds, parts = 0, 0
		nui.Marquee(c, th, &s, nui.MarqueeOptions{Label: "News", Repeat: repeat, Style: func(slot nui.Slot, e ui.Element) {
			if slot == nui.Body {
				parts++
				e.Background(ui.RGB(230, 240, 250))
			}
		}}, func() {
			builds++
			ui.Text(c, "Short").TextColor(ui.RGB(0, 0, 0))
		}).Width(400)
	}, 500, 100)
	tt.Frame() // Geometry is committed after the first frame.
	tt.Advance(time.Second)
	tt.Frame() // Offset is the phase as of the last build.
	if s.Offset == 0 {
		t.Fatal("short content does not scroll")
	}
	if builds != 4 {
		t.Fatalf("content built %d times, want four copies", builds)
	}
	// The edges fade into the background: the first pixel is the background.
	if c := tt.Image().RGBAAt(1, 22); c != white {
		t.Fatalf("edge pixel %v, want the faded background", c)
	}
	region, _ := tt.Find("News")
	content, _ := tt.Find("Short")
	if dy := content.Y + content.H/2 - region.Y - region.H/2; dy < -.1 || dy > .1 {
		t.Fatalf("marquee content is not centered across its motion axis: region=%v content=%v", region, content)
	}
	s.Paused = true
	for _, copies := range []int{1, 2, 6, 0, 4} {
		repeat = nui.Set(copies)
		s.Offset = -1000
		tt.Frame()
		if builds != copies || parts != copies {
			t.Fatalf("Repeat=%d: content=%d, styled parts=%d", copies, builds, parts)
		}
		if s.Offset < 0 || s.Offset >= 464 {
			t.Fatalf("phase outside the content period: %g", s.Offset)
		}
		if copies == 0 && (s.Offset != 0 || tt.HasText("Short")) {
			t.Fatal("Repeat=0 retained content or phase")
		}
	}
}

func TestCarouselPositionIsAccessibleNotVisible(t *testing.T) {
	var s nui.CarouselState
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Carousel(c, th, &s, []nui.CarouselItem{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}}, nui.CarouselOptions{Label: "Slides"}).Width(300)
	}, 400, 300)
	if tt.HasText("1 / 2") {
		t.Fatal("the visible counter is still shown")
	}
	if !tt.HasText("Slides") {
		t.Fatal("the carousel lost its name")
	}
}

func TestCommandPaletteShowsDescriptions(t *testing.T) {
	var s nui.CommandPaletteState
	s.SetIndex(nui.NewCommandIndex([]nui.CommandAction{{ID: "new", Label: "New file", Description: "Create an empty document"}}))
	s.Open = true
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.CommandPalette(c, th, &s, nui.CommandPaletteOptions{})
	}, 700, 500)
	awaitCommandResults(t, tt, func() bool { return tt.HasText("New file") })
	if !tt.HasText("Create an empty document") {
		t.Fatalf("command description missing: %v", tt.Texts())
	}
	// Find returns the labeled row, which must grow to hold both lines.
	row, description := bounds(t, tt, "New file"), bounds(t, tt, "Create an empty document")
	if description.Y < row.Y+row.H/2 || description.Y+description.H > row.Y+row.H {
		t.Fatalf("description %v is not the lower line of row %v", description, row)
	}
}

func TestLayoutChromeRecipes(t *testing.T) {
	editor, leading, activeLink, narrowColumns := false, false, false, false
	draft, footerLabel := "", "Intro"
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		ui.Column(c).Children(func() {
			header := nui.HeaderOptions{Title: "Workspace"}
			footer := nui.FooterOptions{Text: "Ready"}
			if editor {
				header.Actions = func(c *ui.Context, t nui.Theme) {
					nui.Input(c.Key("draft"), t, &draft, nui.InputOptions{Label: "Header draft"}).Width(180)
				}
				footer.Actions = func(c *ui.Context, t nui.Theme) { nui.Button(c, t, "Footer sample action", nui.ButtonOptions{}) }
				footer.UI = nui.Styles{nui.Actions: {PaddingX: nui.Set(float32(10))}}
				footer.Style = func(slot nui.Slot, e ui.Element) {
					if slot == nui.Actions {
						e.Label("Footer actions")
					}
				}
			}
			if leading {
				header.Leading = func(c *ui.Context, t nui.Theme) { ui.Text(c, "Mark") }
			}
			nui.HeaderLayout(c.Key("header"), th, header)
			nui.FooterLayout(c.Key("footer"), th, footer)
			columns := []nui.FooterColumn{{ID: "docs", Title: "Docs", Items: []nui.NavigationItem{{ID: "a", Label: footerLabel, Active: activeLink}, {ID: "b", Label: "Guide"}}}}
			if narrowColumns {
				columns = append(columns, nui.FooterColumn{ID: "more", Title: "More", Items: []nui.NavigationItem{{ID: "extra", Label: "Extra"}}})
			}
			footerHost := ui.Column(c.Key("footer-host")).FillWidth().MinWidth(0)
			var columnStyles nui.Styles
			if narrowColumns {
				footerHost.Width(120)
				columnStyles = nui.Styles{nui.Body: {PaddingX: nui.Set(float32(12))}}
			}
			footerHost.Children(func() {
				nui.FooterColumns(c.Key("columns"), th, columns, nui.FooterColumnsOptions{UI: columnStyles})
			})
		})
	}, 600, 400)
	title, ready := bounds(t, tt, "Workspace"), bounds(t, tt, "Ready")
	if title.H != 28 {
		t.Fatalf("header title line %v, want the 20/28 title", title.H)
	}
	// The 64 DIP header with its bottom border, and no border above the footer.
	if c := tt.Image().RGBAAt(300, 63); c != rgba(nui.Light().Border) {
		t.Fatalf("header is not 64 DIPs with a bottom border: %v", c)
	}
	if ready.Y < 64 || countColor(tt.Image(), ui.Rect{X: 0, Y: 64, W: 600, H: ready.Y - 64}, rgba(nui.Light().Border)) != 0 {
		t.Fatal("the footer still has a top border")
	}
	docs, intro, guide := bounds(t, tt, "Docs"), bounds(t, tt, "Intro"), bounds(t, tt, "Guide")
	if intro.Y-(docs.Y+docs.H) != 24 || guide.Y-(intro.Y+intro.H) != 16 || intro.X != docs.X {
		t.Fatalf("footer columns: title %v, links %v %v; want gaps 24 and 16, aligned", docs, intro, guide)
	}
	editor = true
	tt.Frame()
	click(t, tt, "Header draft")
	tt.Type("persistent")
	leading = true
	tt.Frame()
	if !tt.Focused("Header draft") || draft != "persistent" {
		t.Fatal("header leading content changed the action editor identity")
	}
	actions, action := bounds(t, tt, "Footer actions"), bounds(t, tt, "Footer sample action")
	if action.X-actions.X != 10 || actions.W-action.W != 20 {
		t.Fatalf("footer Actions padding did not reach its container: %v / %v", actions, action)
	}
	editor, leading, activeLink, narrowColumns = false, false, true, true
	footerLabel = "较长的组件使用说明与完整导航链接"
	tt.SetSize(120, 400)
	link := bounds(t, tt, footerLabel)
	if link.X < 0 || link.X+link.W > 120.1 {
		t.Fatalf("footer column overflowed a narrow view: %v", link)
	}
	if bounds(t, tt, "More").Y <= bounds(t, tt, "Docs").Y {
		t.Fatal("footer columns ignored their minimum width when wrapping")
	}
	if countColor(tt.Image(), link, rgba(nui.Light().Primary)) == 0 {
		t.Fatal("active footer link did not use the primary color")
	}
}

func TestFileUploadDashedZoneAndSizes(t *testing.T) {
	var s nui.FileUploadState
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		ui.Column(c).Padding(20).Children(func() {
			nui.FileUpload(c, th, &s, nui.FileUploadOptions{Label: "Attachments", Description: "Drop files here"}).Width(300)
		})
	}, 400, 400)
	zone := bounds(t, tt, "Attachments")
	th := nui.Light()
	// A dashed edge alternates the border color with the background.
	border, gaps := 0, 0
	for x := int(zone.X) + 20; x < int(zone.X+zone.W)-20; x++ {
		switch tt.Image().RGBAAt(x, int(zone.Y)) {
		case rgba(th.Border):
			border++
		case white:
			gaps++
		}
	}
	if border == 0 || gaps == 0 {
		t.Fatalf("drop zone edge has %d border and %d gap pixels; want dashes", border, gaps)
	}
}

func TestParityCarouselRTL(t *testing.T) {
	var state nui.CarouselState
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Carousel(c, th, &state, []nui.CarouselItem{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}, {ID: "c", Label: "Gamma"}}, nui.CarouselOptions{Label: "Guide", OnChange: func(int) { changes++ }}).Width(400)
	}, 500, 300)
	tt.SetDirection(ui.RightToLeft)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyLeft)
	if state.Index != 1 || changes != 1 {
		t.Fatalf("RTL left: index=%d changes=%d", state.Index, changes)
	}
	tt.Key(0, ui.KeyRight)
	if state.Index != 0 || changes != 2 {
		t.Fatal("RTL right should return to first")
	}
	r := bounds(t, tt, "Guide")
	tt.Press(r.X+120, r.Y+50)
	tt.Move(r.X+320, r.Y+50)
	tt.Release(r.X+320, r.Y+50)
	tt.Advance(time.Second)
	if state.Index != 1 || changes != 3 {
		t.Fatalf("RTL drag right: index=%d changes=%d", state.Index, changes)
	}
}

func TestPropsFileUploadPresentationAndInteraction(t *testing.T) {
	var state nui.FileUploadState
	var calls atomic.Int32
	interactive, preview, remove := false, true, false
	choose := func(context.Context) ([]nui.UploadFile, error) {
		calls.Add(1)
		return []nui.UploadFile{{ID: "one", Name: "one.txt", Size: 12}}, nil
	}
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.FileUpload(c, th, &state, nui.FileUploadOptions{Label: "Files", Interactive: nui.Set(interactive), Preview: nui.Set(preview), FileDelete: nui.Set(remove), Dropzone: nui.Set(false), Layout: nui.UploadGrid, Choose: choose}).Width(450)
	}, 500, 400)
	t.Cleanup(state.Dispose)
	r := bounds(t, tt, "Files")
	tt.Press(r.X+10, r.Y+10)
	tt.Release(r.X+10, r.Y+10)
	if calls.Load() != 0 || state.Pending() {
		t.Fatal("interactive=false opened picker")
	}
	click(t, tt, "Choose files")
	until := time.Now().Add(time.Second)
	for state.Pending() && time.Now().Before(until) {
		time.Sleep(time.Millisecond)
		tt.Frame()
	}
	if calls.Load() != 1 || !tt.HasText("one.txt") || tt.HasText("Remove one.txt") {
		t.Fatal("choose/fileDelete behavior")
	}
	preview = false
	tt.Frame()
	if tt.HasText("one.txt") || len(state.Files) != 1 {
		t.Fatal("preview=false changed file data")
	}
	preview, remove = true, true
	tt.Frame()
	click(t, tt, "Remove one.txt")
	if len(state.Files) != 0 {
		t.Fatal("remove option")
	}
}

var sidebarItems = []nui.NavigationItem{
	{ID: "home", Label: "Home", Group: "Workspace", Icon: lucide.House()},
	{ID: "settings", Label: "Settings", Icon: lucide.Settings(), Children: []nui.NavigationItem{
		{ID: "members", Label: "Members"},
		{ID: "blocked", Label: "Unavailable", Disabled: true},
		{ID: "team", Label: "Team", Children: []nui.NavigationItem{{ID: "roles", Label: "Roles"}}},
	}},
}

func TestSidebarResizeCollapseAndPersistence(t *testing.T) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		for _, side := range []nui.Side{nui.SideLeft, nui.SideRight} {
			t.Run(fmt.Sprint(dir, side), func(t *testing.T) {
				var state nui.SidebarState
				collapsed, mounted, disabled := false, true, false
				resizes, collapses := 0, 0
				tt := ui.NewTester(func(c *ui.Context) {
					th := nui.App(c, nui.AppConfig{})
					ui.Row(c).Fill().Children(func() {
						if side == nui.SideRight {
							ui.Box(c.Key("spacer")).Grow(1)
						}
						if mounted {
							nui.Sidebar(c.Key("sidebar"), th, &collapsed, nui.SidebarOptions{Title: "Files", State: &state, Side: nui.Set(side), Width: nui.Set(float32(220)), MinWidth: nui.Set(float32(160)), MaxWidth: nui.Set(float32(360)), Resizable: true, Disabled: disabled, OnResize: func(float32) { resizes++ }, OnCollapsedChange: func(bool) { collapses++ }}, func(c *ui.Context, th nui.Theme, compact bool) {
								nui.Button(c, th, "Entry", nui.ButtonOptions{})
							})
						}
					})
				}, 900, 600)
				tt.SetDirection(dir)
				right := (side == nui.SideRight) != (dir == ui.RightToLeft)
				grow := ui.KeyRight
				delta := float32(1)
				if right {
					grow, delta = ui.KeyLeft, -1
				}
				click(t, tt, "Resize sidebar")
				tt.Key(0, grow)
				if state.Width.Value != 230 || resizes != 1 {
					t.Fatalf("keyboard resize: %+v, callbacks %d", state, resizes)
				}
				click(t, tt, "Toggle sidebar")
				tt.Advance(250 * time.Millisecond) // the width's collapse
				if !collapsed || bounds(t, tt, "Files").W != 64 {
					t.Fatal("collapse width")
				}
				click(t, tt, "Toggle sidebar")
				tt.Advance(250 * time.Millisecond)
				if collapsed || bounds(t, tt, "Files").W != 230 || collapses != 2 {
					t.Fatal("restore width")
				}
				r := bounds(t, tt, "Resize sidebar")
				x, y := r.X+r.W/2, r.Y+r.H/2
				tt.Press(x, y)
				tt.Move(x+40*delta, y)
				tt.Move(x+80*delta, y)
				tt.Release(x+80*delta, y)
				if state.Width.Value != 310 {
					t.Fatalf("pointer resize: %v", state.Width)
				}
				// Drag through the collapse threshold, then restore the remembered size.
				r = bounds(t, tt, "Resize sidebar")
				x = r.X + r.W/2
				tt.Press(x, y)
				tt.Move(x-260*delta, y)
				tt.Release(x-260*delta, y)
				if !collapsed || state.Width.Value != 310 {
					t.Fatal("drag collapse discarded width")
				}
				click(t, tt, "Toggle sidebar")
				tt.Advance(250 * time.Millisecond)
				if bounds(t, tt, "Files").W != 310 {
					t.Fatal("drag restore width")
				}
				click(t, tt, "Resize sidebar")
				tt.Key(0, ui.KeyEnd)
				if state.Width.Value != 360 {
					t.Fatal("max constraint")
				}
				before := resizes
				tt.Key(0, grow)
				if resizes != before {
					t.Fatal("callback at unchanged maximum")
				}
				tt.Key(0, ui.KeyHome)
				if !collapsed {
					t.Fatal("Home should collapse")
				}
				tt.Key(0, ui.KeyEnter)
				if collapsed || state.Width.Value != 360 {
					t.Fatal("Enter should restore")
				}
				mounted = false
				tt.Frame()
				mounted = true
				tt.Frame()
				if bounds(t, tt, "Files").W != 360 {
					t.Fatal("unmount lost external width")
				}
				disabled = true
				tt.Frame()
				before = resizes
				click(t, tt, "Resize sidebar")
				tt.Key(0, ui.KeyHome)
				click(t, tt, "Toggle sidebar")
				if collapsed || resizes != before {
					t.Fatal("disabled sidebar changed")
				}
			})
		}
	}
}

func TestSidebarCompactNavigation(t *testing.T) {
	var state nui.SidebarState
	var nav nui.NavigationState
	active := "home"
	collapsed := false
	selections := 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Row(c).Fill().Children(func() {
			nui.Sidebar(c.Key("sidebar"), th, &collapsed, nui.SidebarOptions{Title: "Files", State: &state}, func(c *ui.Context, th nui.Theme, compact bool) {
				nui.NavigationMenu(c.Key("nav"), th, &active, &nav, sidebarItems, nui.NavigationOptions{Vertical: true, Compact: compact, OnNavigate: func(string) { selections++ }})
			})
			nui.Button(c, th, "Outside", nui.ButtonOptions{})
		})
	}, 900, 600)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	click(t, tt, "Settings")
	click(t, tt, "Members")
	// An application-controlled collapse while a child has focus moves focus to its parent.
	collapsed = true
	tt.Frame()
	if !tt.Focused("Settings") {
		t.Fatal("collapse lost child focus")
	}
	if tt.HasText("Members") {
		t.Fatal("compact children should not be inline")
	}
	tt.Key(0, ui.KeyRight)
	if !tt.HasText("Members") {
		t.Fatal("keyboard failed to open compact popover")
	}
	if !tt.Focused("Members") {
		t.Fatal("keyboard opening did not focus first child")
	}
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused("Settings") {
		t.Fatal("Escape lost trigger focus")
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	tt.Advance(250 * time.Millisecond)
	if tt.HasText("Members") || !tt.Focused("Settings") {
		t.Fatalf("keyboard selection popup visible=%v, trigger focused=%v, selections=%d", tt.HasText("Members"), tt.Focused("Settings"), selections)
	}
	// Choosing the already active leaf still emits exactly one navigation action.
	if selections != 2 {
		t.Fatal("keyboard navigation callback count")
	}
	tt.Key(0, ui.KeyRight)
	click(t, tt, "Unavailable")
	if active != "members" || selections != 2 {
		t.Fatal("disabled navigation activated")
	}
	click(t, tt, "Team")
	click(t, tt, "Roles")
	if active != "roles" || selections != 3 {
		t.Fatal("nested popover navigation")
	}
	if !tt.Focused("Settings") {
		t.Fatal("selection failed to restore trigger focus")
	}
	tt.Key(0, ui.KeyEscape)
	click(t, tt, "Outside")
	// Hover opens a side-facing submenu and allows crossing the anchor/panel gap.
	r := bounds(t, tt, "Settings")
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("Members") {
		t.Fatal("hover failed to open submenu")
	}
	members := bounds(t, tt, "Members")
	if members.X < r.X+r.W {
		t.Fatalf("popover not beside sidebar: %v %v", r, members)
	}
	tt.Move(members.X+4, members.Y+4)
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("Members") {
		t.Fatal("crossing popup gap dismissed it")
	}
	tt.Key(0, ui.KeyEscape)
	click(t, tt, "Outside")
	r = bounds(t, tt, "Home")
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Advance(time.Second)
	if !tt.HasText("Home") {
		t.Fatal("compact item has no tooltip")
	}
	collapsed = false
	tt.Frame()
	if !tt.HasText("Members") {
		t.Fatal("expansion state lost after compact navigation")
	}
}

func TestSidebarControlledSlotsAndZeroWidth(t *testing.T) {
	state := nui.SidebarState{}
	collapsed, toggle, collapsible := false, true, true
	var draft string
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Row(c).Fill().Children(func() {
			nui.Sidebar(c.Key("sidebar"), th, &collapsed, nui.SidebarOptions{Title: "Files", State: &state, Toggle: nui.Set(toggle), Collapsible: nui.Set(collapsible), CollapsedWidth: nui.Set(float32(0)), Resizable: true, HeaderContent: func(c *ui.Context, th nui.Theme, scope nui.SidebarScope) {
				nui.Input(c.Key("search"), th, &draft, nui.InputOptions{Label: "Search"})
			}}, nil)
		})
	}, 900, 600)
	click(t, tt, "Search")
	tt.Type("retained")
	state.Width = nui.Set(float32(320))
	tt.Frame()
	if !tt.Focused("Search") || draft != "retained" {
		t.Fatal("width change lost editor state")
	}
	collapsed = true
	tt.Frame()
	tt.Advance(250 * time.Millisecond) // the width's collapse
	if r := bounds(t, tt, "Files"); r.W != 0 {
		t.Fatal("explicit zero width ignored")
	}
	if _, ok := tt.Find("Search"); ok {
		t.Fatal("zero-width sidebar still builds content")
	}
	if !tt.Focused("Resize sidebar") {
		t.Fatal("collapsing to zero discarded editor focus instead of moving it to the remaining resize handle")
	}
	collapsed, toggle, collapsible = false, false, false
	tt.Frame()
	if _, ok := tt.Find("Toggle sidebar"); ok {
		t.Fatal("toggle disabled")
	}
	click(t, tt, "Resize sidebar")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	if collapsed || state.Width.Value != 160 {
		t.Fatal("non-collapsible resize should stop at minimum")
	}
	t.Run("header regions", func(t *testing.T) {
		collapsed, showHeader := false, false
		actions := 0
		p := ui.NewTester(func(c *ui.Context) {
			th := nui.App(c, nui.AppConfig{})
			o := nui.SidebarOptions{Toggle: nui.Set(false), Style: func(slot nui.Slot, e ui.Element) {
				if slot == nui.Root {
					e.Label("Sidebar frame")
				}
			}}
			if showHeader {
				o.Description = "Workspace tools"
				o.Actions = func(c *ui.Context, t nui.Theme, scope nui.SidebarScope) {
					nui.Button(c, t, "Sidebar refresh", nui.ButtonOptions{}).OnClick(func() { actions++ })
				}
			}
			ui.Row(c).Fill().Children(func() {
				nui.Sidebar(c, th, &collapsed, o, func(c *ui.Context, t nui.Theme, compact bool) { ui.Text(c, "Sidebar body") })
			})
		}, 400, 300)
		root, body := bounds(t, p, "Sidebar frame"), bounds(t, p, "Sidebar body")
		if body.Y-root.Y != 16 {
			t.Fatalf("empty sidebar retained a header gap: root=%v body=%v", root, body)
		}
		showHeader = true
		p.Frame()
		if !p.HasText("Workspace tools") {
			t.Fatal("sidebar description is missing")
		}
		click(t, p, "Sidebar refresh")
		if actions != 1 {
			t.Fatal("sidebar header action did not run")
		}
	})
}

func TestSidebarResponsiveModes(t *testing.T) {
	for _, mode := range []nui.SidebarMode{nui.SidebarSlideover, nui.SidebarModal, nui.SidebarDrawer} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			var state nui.SidebarState
			collapsed := true
			active, draft := "home", "draft"
			changes := 0
			var scopes []nui.SidebarScope
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.App(c, nui.AppConfig{})
				ui.Row(c).Fill().Children(func() {
					nui.Sidebar(c.Key("sidebar"), th, &collapsed, nui.SidebarOptions{Title: "Files", State: &state, Breakpoint: nui.Set(float32(700)), Mode: mode, NavigationKey: active, OnOpenChange: func(bool) { changes++ }, HeaderContent: func(c *ui.Context, th nui.Theme, scope nui.SidebarScope) {
						scopes = append(scopes, scope)
						ui.Text(c, "Header")
					}, FooterContent: func(c *ui.Context, th nui.Theme, scope nui.SidebarScope) {
						nui.Button(c, th, "Close from footer", nui.ButtonOptions{}).OnClick(func() { scope.SetOpen(false) })
					}}, func(c *ui.Context, th nui.Theme, compact bool) {
						if !compact {
							nui.Input(c.Key("draft"), th, &draft, nui.InputOptions{Label: "Draft"})
							nui.Button(c.Key("navigate"), th, "Navigate", nui.ButtonOptions{}).OnClick(func() { active = "members" })
						}
					})
					nui.Button(c.Key("outside"), th, "Outside", nui.ButtonOptions{})
				})
			}, 600, 600)
			tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
			click(t, tt, "Toggle sidebar")
			if !state.Open || changes != 1 || !tt.HasText("Navigate") {
				t.Fatalf("open: %+v callbacks %d", state, changes)
			}
			if footer := bounds(t, tt, "Close from footer"); footer.Y < 500 {
				t.Fatalf("footer is not pinned below the scrolling body: %v", footer)
			}
			if last := scopes[len(scopes)-1]; !last.Mobile || last.Collapsed {
				t.Fatal("overlay scope must be expanded")
			}
			click(t, tt, "Draft")
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Type("kept")
			click(t, tt, "Navigate")
			tt.Frame()
			if state.Open || changes != 2 || !tt.Focused("Toggle sidebar") {
				t.Fatal("navigation should close and restore focus")
			}
			click(t, tt, "Toggle sidebar")
			tt.Key(0, ui.KeyEscape)
			if state.Open || changes != 4 {
				t.Fatalf("Escape: open %v callbacks %d", state.Open, changes)
			}
			click(t, tt, "Toggle sidebar")
			click(t, tt, "Close from footer")
			if state.Open || changes != 6 {
				t.Fatal("footer close")
			}
			click(t, tt, "Toggle sidebar")
			tt.SetSize(900, 600)
			tt.Frame()
			if state.Open || !collapsed || draft != "kept" {
				t.Fatal("breakpoint lost model state or left overlay open")
			}
			if _, ok := tt.Find("Close sidebar"); ok {
				t.Fatal("overlay remained mounted on desktop")
			}
			click(t, tt, "Outside")
			if !tt.Focused("Outside") {
				t.Fatal("modal focus scope leaked")
			}
		})
	}
}

func TestSidebarExternalOpenerAndAnimatedClose(t *testing.T) {
	var state nui.SidebarState
	var opener ui.Handle
	collapsed, mounted := false, true
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Fill().Children(func() {
			nui.Button(c.Key("opener"), th, "Open navigation", nui.ButtonOptions{}).Bind(&opener).OnClick(func() { state.Open = true })
			if mounted {
				nui.Sidebar(c.Key("sidebar"), th, &collapsed, nui.SidebarOptions{State: &state, Title: "Files", Breakpoint: nui.Set(float32(700)), Toggle: nui.Set(false), ReturnFocus: &opener, OnOpenChange: func(bool) { changes++ }}, func(c *ui.Context, th nui.Theme, compact bool) {
					nui.Button(c, th, "Link", nui.ButtonOptions{})
				})
			}
		})
	}, 600, 600)
	click(t, tt, "Open navigation")
	tt.Advance(250 * time.Millisecond)
	click(t, tt, "Link")
	tt.Key(0, ui.KeyEscape)
	if state.Open || changes != 1 {
		t.Fatal("animated dismissal did not update external state exactly once")
	}
	tt.Advance(300 * time.Millisecond)
	if !tt.Focused("Open navigation") {
		t.Fatal("animated close did not restore external opener")
	}
	if tt.FramePending() {
		t.Fatal("closed sidebar continues scheduling frames")
	}
	click(t, tt, "Open navigation")
	tt.Advance(250 * time.Millisecond)
	mounted = false
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	click(t, tt, "Open navigation")
	if !tt.Focused("Open navigation") {
		t.Fatal("unmount left a modal input scope")
	}
}

// The resize handle's line draws over the sidebar's edge border, so the edge
// shows one separator rather than the border with a second line beside it.
func TestSidebarResizeLineCoversEdgeBorder(t *testing.T) {
	for _, side := range []struct {
		name string
		side nui.Side
	}{{"left", nui.SideLeft}, {"right", nui.SideRight}} {
		for _, dir := range []struct {
			name string
			dir  ui.Direction
		}{{"ltr", ui.LeftToRight}, {"rtl", ui.RightToLeft}} {
			for _, scale := range []float32{1, 2} {
				t.Run(fmt.Sprintf("%s/%s/x%v", side.name, dir.name, scale), func(t *testing.T) {
					collapsed := false
					tt := ui.NewTester(func(c *ui.Context) {
						th := nui.App(c, nui.AppConfig{})
						ui.Row(c).Fill().Children(func() {
							body := func() { ui.Column(c.Key("body")).Grow(1) }
							if side.side == nui.SideRight {
								body()
							}
							nui.Sidebar(c.Key("sidebar"), th, &collapsed, nui.SidebarOptions{Title: "Files", Side: nui.Set(side.side), Width: nui.Set(float32(200)), Resizable: true}, nil)
							if side.side == nui.SideLeft {
								body()
							}
						})
					}, 500, 200)
					tt.SetDirection(dir.dir)
					tt.SetScale(scale)
					r := bounds(t, tt, "Resize sidebar")
					img := tt.Image()
					// Below the header, the handle crosses only the edge.
					y := int(150 * scale)
					x0, x1 := int(r.X*scale), int((r.X+r.W)*scale)
					background := img.RGBAAt(x0, y)
					drawn := 0
					for x := x0; x < x1; x++ {
						if img.RGBAAt(x, y) != background {
							drawn++
						}
					}
					if drawn != int(scale) {
						t.Fatalf("edge draws %d device pixels across the handle, want one DIP line (%d)", drawn, int(scale))
					}
				})
			}
		}
	}
}

func TestSidebarVisualArtifacts(t *testing.T) {
	dir := os.Getenv("NUI_ARTIFACTS")
	if dir == "" {
		t.Skip("NUI_ARTIFACTS not set")
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	for _, dark := range []bool{false, true} {
		for _, scene := range []string{"expanded", "compact", "popover", "mobile", "rtl"} {
			var nav nui.NavigationState
			state := nui.SidebarState{Open: scene == "mobile"}
			collapsed := scene == "compact" || scene == "popover"
			active := "members"
			tt := ui.NewTester(func(c *ui.Context) {
				mode := nui.LightMode
				if dark {
					mode = nui.DarkMode
				}
				th := nui.App(c, nui.AppConfig{Mode: mode})
				ui.Row(c).Fill().Children(func() {
					nui.Sidebar(c.Key("sidebar"), th, &collapsed, nui.SidebarOptions{Title: "Workspace", State: &state, Resizable: true, Breakpoint: nui.Set(float32(700)), FooterContent: func(c *ui.Context, th nui.Theme, scope nui.SidebarScope) {
						label := "Alex Morgan"
						if scope.Collapsed {
							label = ""
						}
						nui.Button(c, th, label, nui.ButtonOptions{Leading: lucide.User(), AccessibleLabel: "Account", Variant: nui.Ghost}).FillWidth()
					}}, func(c *ui.Context, th nui.Theme, compact bool) {
						nui.NavigationMenu(c.Key("nav"), th, &active, &nav, sidebarItems, nui.NavigationOptions{Vertical: true, Compact: compact})
					})
					ui.Column(c).Grow(1).Padding(32).Gap(16).Children(func() {
						ui.Text(c, "Workspace overview").FontSize(24).FontWeight(600)
						ui.Text(c, "Projects, people, and settings.").TextColor(th.Muted)
					})
				})
			}, 1000, 640)
			tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
			if scene == "rtl" {
				tt.SetDirection(ui.RightToLeft)
				tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1.5})
			}
			if scene == "mobile" {
				tt.SetSize(600, 640)
			}
			if scene == "popover" {
				click(t, tt, "Settings")
			}
			tt.Frame()
			file, err := os.Create(filepath.Join(dir, fmt.Sprintf("sidebar-%s-dark-%v.png", scene, dark)))
			if err != nil {
				t.Fatal(err)
			}
			err = png.Encode(file, tt.Image())
			closeErr := file.Close()
			if err != nil {
				t.Fatal(err)
			}
			if closeErr != nil {
				t.Fatal(closeErr)
			}
		}
	}
}
