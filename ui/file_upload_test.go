package nui_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func awaitUpload(t testing.TB, tt *ui.Tester, done func() bool) {
	t.Helper()
	until := time.Now().Add(3 * time.Second)
	for !done() {
		if time.Now().After(until) {
			t.Fatal("upload did not publish", tt.Texts())
		}
		time.Sleep(time.Millisecond)
		tt.Frame()
	}
}
func uploadContext(t testing.TB, started <-chan context.Context) context.Context {
	t.Helper()
	select {
	case ctx := <-started:
		return ctx
	case <-time.After(3 * time.Second):
		t.Fatal("chooser did not start")
		return nil
	}
}

func TestUploadSignalsAdmissionTicketsAndInspection(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(p, []byte("sample"), 0600); err != nil {
		t.Fatal(err)
	}
	files, err := nui.InspectUploadFiles(context.Background(), []string{p, dir, filepath.Join(dir, "missing")})
	if err != nil || len(files) != 3 || files[0].Size != 6 || files[1].Error == "" || files[2].Error == "" {
		t.Fatal("inspection", files, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err = nui.InspectUploadFiles(ctx, []string{p}); !errors.Is(err, context.Canceled) {
		t.Fatal("inspection cancellation", err)
	}
	if _, err = nui.InspectUploadFiles(ctx, nil); !errors.Is(err, context.Canceled) {
		t.Fatal("empty canceled inspection", err)
	}
	st := nui.NewFileUploadState()
	t.Cleanup(st.Dispose)
	st.Add([]nui.UploadFile{files[0], files[0], {Path: "b.txt", Name: "b.txt", Size: 2}, {Path: "large.txt", Name: "large.txt", Size: 99}, {Path: "image.png", Name: "image.png", Size: 3}}, nui.UploadRules{Accept: []string{" .txt "}, MaxBytes: 10, MaxFiles: 1})
	got := st.Files.Peek()
	if len(got) != 4 || got[0].Status != nui.UploadReady || got[1].Status != nui.UploadRejected || got[2].Status != nui.UploadRejected || got[3].Status != nui.UploadRejected {
		t.Fatal("admission", got)
	}
	first := got[0].ID
	old, oldTicket := st.Begin(first)
	fresh, ticket := st.Begin(first)
	st.Add(nil, nui.UploadRules{MaxFiles: 1})
	if fresh.Err() != nil {
		t.Fatal("empty batch canceled upload")
	}
	if old.Err() == nil || st.Report(oldTicket, .5, true, nil) || !st.Report(ticket, .3, false, nil) {
		t.Fatal("superseded ticket")
	}
	if st.Report(ticket, math.NaN(), false, nil) {
		t.Fatal("nonfinite progress")
	}
	other := nui.NewFileUploadState()
	defer other.Dispose()
	other.Add([]nui.UploadFile{{Name: "other"}}, nui.UploadRules{})
	if other.Report(ticket, 1, true, nil) {
		t.Fatal("cross-instance ticket")
	}
	if !st.Report(ticket, 1, true, nil) || fresh.Err() == nil || st.Files.Peek()[0].Status != nui.UploadDone || st.Report(ticket, .4, false, nil) {
		t.Fatal("completed ticket")
	}
	active, removedTicket := st.Begin(first)
	st.Remove(first)
	if active.Err() == nil || st.Report(removedTicket, 1, true, nil) {
		t.Fatal("removed job")
	}
	st.Add([]nui.UploadFile{files[0]}, nui.UploadRules{MaxFiles: 1})
	if last := st.Files.Peek()[3]; last.ID == first || last.Status != nui.UploadReady {
		t.Fatal("rejected files consumed quota or reused identity", last)
	}
}

func TestUploadDisposeCancelsJobsAfterFilesReplacement(t *testing.T) {
	st := nui.NewFileUploadState()
	st.Add([]nui.UploadFile{{Name: "a"}, {Name: "b"}, {Name: "c"}, {Name: "idle"}}, nui.UploadRules{})
	ctxs := make([]context.Context, 3)
	tickets := make([]nui.UploadTicket, 3)
	for i := range ctxs {
		ctxs[i], tickets[i] = st.Begin(st.Files.Peek()[i].ID)
	}
	before := st.Files.Peek()[1:]
	st.Files.Set(before)
	st.Dispose()
	st.Dispose()
	for i, ctx := range ctxs {
		if ctx.Err() == nil || st.Report(tickets[i], 1, true, nil) {
			t.Fatalf("job %d survived disposal", i)
		}
	}
	after := st.Files.Peek()
	if before[0].Status != nui.UploadRunning || before[1].Status != nui.UploadRunning ||
		after[0].Status != nui.UploadCanceled || after[1].Status != nui.UploadCanceled || after[2].Status != nui.UploadReady {
		t.Fatalf("unexpected upload states before %v and after %v", before, after)
	}
}

func TestUploadNativeAsyncAdmissionAnnouncementsAndDisabling(t *testing.T) {
	st := nui.NewFileUploadState()
	disabled, show, hidden := ui.NewSignal(false), ui.NewSignal(true), ui.NewSignal(false)
	size := ui.NewSignal(nui.MD)
	started := make(chan context.Context, 4)
	type result struct {
		files []nui.UploadFile
		err   error
	}
	release := make(chan result, 4)
	changes, rejects := 0, 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		ui.Show(show.Get, func() {
			ui.Column().AccessHidden(hidden).Style(s.Width(500)).Children(func() {
				nui.FormField(th, func() nui.FormFieldOptions {
					return nui.FormFieldOptions{Label: "Attachments", Disabled: disabled.Get()}
				}, func(th nui.Theme) {
					nui.FileUpload(th, st, func() nui.FileUploadOptions {
						return nui.FileUploadOptions{Label: "Files", Size: size.Get(), Layout: nui.UploadList, Choose: func(ctx context.Context) ([]nui.UploadFile, error) {
							started <- ctx
							r := <-release
							return r.files, r.err
						}, Rules: nui.UploadRules{MaxFiles: 1}, OnChange: func([]nui.UploadFile) { changes++ }, OnReject: func(fs []nui.UploadFile) { rejects += len(fs) }}
					})
				})
			})
		})
	}, 600, 650)
	t.Cleanup(func() { clean(t, tt) })
	press := func() {
		t.Helper()
		button, ok := tt.AccessByRole(ui.RoleButton, "Files")
		if !ok {
			t.Fatal("missing picker button")
		}
		tt.ClickAt(ui.Point{X: button.Bounds.X + button.Bounds.W/2, Y: button.Bounds.Y + button.Bounds.H/2})
		tt.Frame()
	}
	tt.UseScreenReader()
	tt.Frame()
	tt.Announcements()
	press()
	if !st.Pending() {
		t.Fatal("picker did not activate", tt.AccessAll())
	}
	ctx := uploadContext(t, started)
	if !st.Pending() {
		t.Fatal("missing pending state")
	}
	if got := tt.Announcements(); len(got) != 1 || !strings.Contains(got[0], "Reading files") {
		t.Fatal("reading announcement", got)
	}
	stats := tt.Stats()
	tt.Advance(time.Second)
	if tt.Stats().Bindings != stats.Bindings {
		t.Fatal("chooser polling")
	}
	size.Set(nui.LG)
	tt.SetDark(true)
	if got := tt.Announcements(); len(got) != 0 {
		t.Fatal("repeated pending", got)
	}
	disabled.Set(true)
	tt.Frame()
	if st.Pending() || ctx.Err() == nil {
		t.Fatal("field did not cancel chooser")
	}
	release <- result{files: []nui.UploadFile{{Name: "obsolete"}}}
	disabled.Set(false)
	tt.Frame()
	press()
	uploadContext(t, started)
	release <- result{files: []nui.UploadFile{{Path: "a", Name: "A"}, {Path: "b", Name: "B"}}}
	awaitUpload(t, tt, func() bool { return !st.Pending() })
	if len(st.Files.Peek()) != 2 || changes != 1 || rejects != 1 || tt.HasText("obsolete") {
		t.Fatal("admission publication", st.Files.Peek(), changes, rejects)
	}
	press()
	uploadContext(t, started)
	release <- result{err: errors.New("Read failed")}
	tt.Announcements()
	awaitUpload(t, tt, func() bool { return !st.Pending() })
	if got := tt.Announcements(); len(got) != 1 || got[0] != "Read failed" {
		t.Fatal("error announcement", got)
	}
	hidden.Set(true)
	tt.Frame()
	tt.Announcements()
	st.Error.Set("Hidden error")
	tt.Frame()
	if got := tt.Announcements(); len(got) != 0 {
		t.Fatal("hidden status", got)
	}
	hidden.Set(false)
	tt.Frame()
	if got := tt.Announcements(); len(got) != 0 {
		t.Fatal("exposed status", got)
	}
	press()
	ctx = uploadContext(t, started)
	show.Set(false)
	tt.Frame()
	if ctx.Err() == nil || st.Pending() {
		t.Fatal("unmount cancellation")
	}
	release <- result{files: []nui.UploadFile{{Name: "late"}}}
	show.Set(true)
	tt.Frame()
	tt.Advance(time.Second)
	if len(st.Files.Peek()) != 2 {
		t.Fatal("late result after remount")
	}
}

func TestUploadRemovalFocusSource(t *testing.T) {
	for _, variant := range []nui.UploadVariant{nui.UploadArea, nui.UploadButton} {
		for _, keys := range []bool{false, true} {
			st := nui.NewFileUploadState()
			st.Add([]nui.UploadFile{{Name: "Alpha", Path: "a", Size: 12}}, nui.UploadRules{})
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{DisableAnimations: true})
				ui.Column().Style(s.Padding(16)).Children(func() {
					nui.FileUpload(th, st, nui.FileUploadOptions{Label: "Files", ChooseLabel: "Files", Variant: variant, Layout: nui.UploadList}).Style(s.Width(320))
				})
			}, 400, 370)
			if keys {
				if err := tt.Focus("Remove Alpha"); err != nil {
					t.Fatal(err)
				}
				tt.Key(0, ui.KeySpace)
			} else {
				click(t, tt, "Remove Alpha")
			}
			if len(st.Files.Peek()) != 0 || !tt.Focused("Files") {
				t.Fatal("lost picker focus after removal")
			}
			tt.MoveTo(ui.Point{X: 385, Y: 345})
			before := tt.Image()
			tt.ClickAt(ui.Point{X: 385, Y: 345})
			if bytes.Equal(before.Pix, tt.Image().Pix) == keys {
				t.Errorf("wrong picker ring for variant=%v keyboard=%v", variant, keys)
			}
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("Files") || bytes.Equal(before.Pix, tt.Image().Pix) != keys {
				t.Errorf("wrong Tab ring for variant=%v keyboard=%v", variant, keys)
			}
			clean(t, tt)
		}
	}
}

func TestUploadNativePreviewIdentityLayoutAndActions(t *testing.T) {
	st := nui.NewFileUploadState()
	st.Add([]nui.UploadFile{{Name: "Alpha", Path: "a", Size: 12}, {Name: "Beta", Path: "b", Size: 23}}, nui.UploadRules{})
	layout, position := ui.NewSignal(nui.UploadList), ui.NewSignal(nui.UploadOutside)
	changes, cancels, removes := 0, 0, 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.FileUpload(th, st, func() nui.FileUploadOptions {
			return nui.FileUploadOptions{Label: "Files", Layout: layout.Get(), Position: position.Get(), OnChange: func([]nui.UploadFile) { changes++ }, OnCancel: func(string) { cancels++ }, OnRemove: func(string) { removes++ }}
		}).Style(s.Width(500))
	}, 600, 800)
	t.Cleanup(func() { clean(t, tt) })
	click(t, tt, "Remove Alpha")
	if changes != 1 || removes != 1 || len(st.Files.Peek()) != 1 || !tt.Focused("Files") {
		t.Fatal("remove focus/callback")
	}
	id := st.Files.Peek()[0].ID
	// Removal left focus on the picker; Tab reaches the surviving action.
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Remove Beta") {
		t.Fatal("action tab focus", tt.Texts())
	}
	next := slices.Clone(st.Files.Peek())
	next[0].Name = "Gamma"
	st.Files.Set(next)
	tt.Frame()
	if !tt.Focused("Remove Gamma") {
		t.Fatal("metadata update replaced action")
	}
	layout.Set(nui.UploadGrid)
	tt.Frame()
	tt.Frame()
	tt.Frame()
	if !tt.Focused("Remove Gamma") {
		t.Fatal("layout lost action identity")
	}
	ctx, ticket := st.Begin(id)
	tt.Frame()
	if !tt.Focused("Cancel Gamma") {
		t.Fatal("status replaced focused action")
	}
	tt.Key(0, ui.KeyEnter)
	if ctx.Err() == nil || cancels != 1 || changes != 1 || !tt.Focused("Files") || st.Report(ticket, 1, true, nil) {
		t.Fatal("cancel action")
	}
	layout.Set(nui.UploadList)
	position.Set(nui.UploadInside)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessNamed("Remove Gamma"); !ok {
		t.Fatal("inside action hidden under button role")
	}
	click(t, tt, "Remove Gamma")
	if changes != 2 || removes != 2 || len(st.Files.Peek()) != 0 || !tt.Focused("Files") {
		t.Fatal("inside removal")
	}
}

func TestUploadNativeBoundedPreviews(t *testing.T) {
	for _, layout := range []nui.UploadLayout{nui.UploadList, nui.UploadGrid} {
		t.Run(fmt.Sprint(layout), func(t *testing.T) {
			st := nui.NewFileUploadState()
			files := make([]nui.UploadFile, 10000)
			for i := range files {
				files[i] = nui.UploadFile{ID: fmt.Sprint(i), Name: fmt.Sprintf("File %05d", i), Size: 10}
			}
			st.Files.Set(files)
			height := ui.NewSignal(nui.Optional[float32]{})
			tt := tester(t, func() {
				nui.FileUpload(nui.App(nui.AppConfig{DisableAnimations: true}), st, func() nui.FileUploadOptions {
					return nui.FileUploadOptions{Variant: nui.UploadButton, Layout: layout, PreviewHeight: height.Get()}
				}).Style(s.Width(500))
			}, 550, 550)
			t.Cleanup(func() { clean(t, tt) })
			tt.Frame()
			tt.Frame()
			count := 0
			for _, a := range tt.AccessAll() {
				if strings.HasPrefix(a.Name, "Remove File ") {
					count++
				}
			}
			if count < 1 || count > 30 {
				t.Fatal("unbounded visible actions", count)
			}
			fullyVisibleBounds(t, tt, ui.RoleButton, "Remove File 00000")
			r := bounds(t, tt, "File previews")
			if r.H != 320 {
				t.Fatal("default viewport")
			}
			before := tt.Stats().Made
			_, ticket := st.Begin("9999")
			st.Report(ticket, .6, false, errors.New("offscreen failure"))
			tt.Frame()
			if tt.Stats().Made != before {
				t.Fatal("offscreen progress constructed rows")
			}
			tt.Scroll(r.Center(), 0, 1e8)
			tt.Frame()
			tt.Frame()
			if !tt.HasText("offscreen failure") {
				t.Fatal("offscreen metadata not revealed", tt.Texts())
			}
			fullyVisibleBounds(t, tt, ui.RoleButton, "Remove File 09999")
			click(t, tt, "Remove File 09999")
			if len(st.Files.Peek()) != 9999 || !tt.Focused("Choose files") {
				t.Fatal("scrolled removal focus")
			}
			height.Set(nui.Set(float32(160)))
			tt.Frame()
			if bounds(t, tt, "File previews").H != 160 {
				t.Fatal("configured viewport")
			}
			height.Set(nui.Set(float32(0)))
			tt.Frame()
			if _, ok := tt.AccessNamed("File previews"); ok {
				t.Fatal("zero viewport remains")
			}
		})
	}
}

func TestUploadNativeLocaleKeepsJobsAndApplicationErrors(t *testing.T) {
	var snapshot []nui.UploadFile
	st := nui.NewFileUploadState()
	st.Add([]nui.UploadFile{{Name: "large.txt", Size: 20}, {Name: "custom.txt", Size: 1, Error: "Storage denied"}, {Name: "ok.txt", Size: 1}}, nui.UploadRules{MaxBytes: 10})
	ctx, ticket := st.Begin(st.Files.Peek()[2].ID)
	tt := tester(t, func() {
		nui.FileUpload(nui.App(nui.AppConfig{}), st, nui.FileUploadOptions{Variant: nui.UploadButton, Layout: nui.UploadList, ChooseLabel: "Browse my files", OnChange: func(files []nui.UploadFile) { snapshot = files }}).Style(s.Width(500))
	}, 560, 600)
	t.Cleanup(func() { clean(t, tt) })
	tt.SetLocale("zh-Hans")
	for _, text := range []string{"文件超过 10 字节", "Storage denied", "Browse my files", "取消ok.txt"} {
		if !tt.HasText(text) {
			t.Fatal("missing translation", text, tt.Texts())
		}
	}
	click(t, tt, "移除custom.txt")
	if len(snapshot) != 2 || snapshot[0].Error != "文件超过 10 字节" {
		t.Fatalf("remove snapshot: %+v", snapshot)
	}
	if ctx.Err() != nil || !st.Report(ticket, .5, false, nil) {
		t.Fatal("locale invalidated job")
	}
	tt.SetLocale("en")
	if !tt.HasText("File exceeds 10 bytes") || !tt.HasText("Cancel ok.txt") {
		t.Fatal("restoring locale")
	}
	next := slices.Clone(st.Files.Peek())
	next[0].Error = "Custom rejection"
	st.Files.Set(next)
	st.Report(ticket, .5, false, errors.New("Server error"))
	tt.SetLocale("zh-Hans")
	if !tt.HasText("Custom rejection") || !tt.HasText("Server error") {
		t.Fatal("application error changed")
	}
}

func TestUploadNativeInvalidPreviewHeight(t *testing.T) {
	for _, height := range []float32{-1, float32(math.NaN()), float32(math.Inf(1))} {
		t.Run(fmt.Sprint(height), func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("invalid height accepted")
				}
			}()
			st := nui.NewFileUploadState()
			defer st.Dispose()
			tt := ui.NewTester(func() {
				nui.FileUpload(nui.App(nui.AppConfig{}), st, nui.FileUploadOptions{PreviewHeight: nui.Set(height)})
			}, 400, 400)
			tt.Close()
		})
	}
}

func TestUploadNativeZoneColorMotion(t *testing.T) {
	for _, level := range []string{"full", "reduced", "off"} {
		t.Run(level, func(t *testing.T) {
			st := nui.NewFileUploadState()
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{DisableAnimations: level == "off"})
				nui.FileUpload(th, st, nui.FileUploadOptions{Label: "Files"}).Style(s.Width(400))
			}, 500, 300)
			t.Cleanup(func() { clean(t, tt) })
			if level == "reduced" {
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			}
			at := ui.Point{X: 8, Y: 8}
			before := pixel(tt, at)
			tt.DragFiles(at)
			tt.Advance(45 * time.Millisecond)
			middle := pixel(tt, at)
			tt.Advance(time.Second)
			after := pixel(tt, at)
			if before == after {
				t.Fatal("drag feedback did not change")
			}
			if level == "full" || level == "reduced" {
				if middle == after {
					t.Fatal("native color transition skipped")
				}
			} else if middle != after {
				t.Fatal("disabled transition kept moving")
			}
			tt.DragFilesOut()
			tt.Advance(time.Second)
			if pixel(tt, at) != before {
				t.Fatal("drag feedback did not clear")
			}
		})
	}
}

func TestUploadNativeDropReplacesChooserAndIgnoresDuplicates(t *testing.T) {
	st := nui.NewFileUploadState()
	enabled, disabled := ui.NewSignal(true), ui.NewSignal(false)
	started := make(chan context.Context, 1)
	release := make(chan struct{})
	changes := 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{})
		nui.FileUpload(th, st, func() nui.FileUploadOptions {
			return nui.FileUploadOptions{Label: "Files", Layout: nui.UploadList, Dropzone: nui.Set(enabled.Get()), Disabled: disabled.Get(), Choose: func(ctx context.Context) ([]nui.UploadFile, error) {
				started <- ctx
				<-release
				return []nui.UploadFile{{Name: "obsolete"}}, nil
			}, OnChange: func([]nui.UploadFile) { changes++ }}
		}).Style(s.Width(500))
	}, 600, 650)
	t.Cleanup(func() { clean(t, tt) })
	click(t, tt, "Files")
	ctx := uploadContext(t, started)
	r := bounds(t, tt, "Files")
	at := ui.Point{X: r.X + 8, Y: r.Y + 8}
	before := pixel(tt, at)
	if !tt.DragFiles(at) {
		t.Fatal("drop target not registered")
	}
	tt.Advance(time.Second)
	if pixel(tt, at) == before {
		t.Fatal("missing native drag-over feedback")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(path, []byte("hello"), 0600); err != nil {
		t.Fatal(err)
	}
	if !tt.DropFiles(at, path) {
		t.Fatal("drop not accepted")
	}
	if ctx.Err() == nil {
		t.Fatal("drop did not supersede chooser")
	}
	close(release)
	awaitUpload(t, tt, func() bool { return !st.Pending() })
	if len(st.Files.Peek()) != 1 || st.Files.Peek()[0].Name != "a.txt" || changes != 1 {
		t.Fatal("drop publication", st.Files.Peek(), changes)
	}
	tt.DropFiles(at, path)
	awaitUpload(t, tt, func() bool { return !st.Pending() })
	if changes != 1 || len(st.Files.Peek()) != 1 {
		t.Fatal("duplicate notified or admitted")
	}
	enabled.Set(false)
	tt.Frame()
	if tt.DropFiles(at, path) {
		t.Fatal("disabled dropzone accepts files")
	}
	enabled.Set(true)
	disabled.Set(true)
	tt.Frame()
	if tt.DropFiles(at, path) {
		t.Fatal("disabled control accepts files")
	}
}

func TestUploadNativeGridLongErrorsAndScaledSlots(t *testing.T) {
	st := nui.NewFileUploadState()
	long := strings.Repeat("Complete failure detail. ", 20)
	st.Files.Set([]nui.UploadFile{{ID: "a", Name: "Invoice", Size: 123, Status: nui.UploadFailed, Error: long}})
	styled := ui.NewSignal(false)
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.FileUpload(th, st, func() nui.FileUploadOptions {
			var slots nui.Slots
			if styled.Get() {
				slots = nui.Slots{nui.ItemLabelSlot: s.FontSize(30), nui.Item: s.Padding(24)}
			}
			return nui.FileUploadOptions{Variant: nui.UploadButton, Layout: nui.UploadGrid, Slots: slots}
		}).Style(s.Width(500))
	}, 600, 600)
	t.Cleanup(func() { clean(t, tt) })
	for _, scale := range []float32{1, 1.5} {
		tt.SetPreferences(ui.Preferences{TextScale: scale})
		styled.Set(scale > 1)
		tt.Advance(time.Second)
		a, ok := tt.AccessByRole(ui.RoleText, long)
		if !ok || strings.TrimSpace(a.Name) != strings.TrimSpace(long) {
			t.Fatal("full grid error not accessible", ok)
		}
		if bounds(t, tt, "File previews").H != 320 {
			t.Fatal("scaled viewport changed")
		}
		if _, ok := tt.AccessNamed("Remove Invoice"); !ok {
			t.Fatal("scaled action missing")
		}
	}
}

func TestUploadNativeAncestorDisabledOnlyBlocksInteraction(t *testing.T) {
	st := nui.NewFileUploadState()
	parent, own := ui.NewSignal(false), ui.NewSignal(false)
	started := make(chan context.Context, 2)
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{})
		ui.Column().Disabled(parent).Children(func() {
			nui.FileUpload(th, st, func() nui.FileUploadOptions {
				return nui.FileUploadOptions{Label: "Files", Disabled: own.Get(), Choose: func(ctx context.Context) ([]nui.UploadFile, error) {
					started <- ctx
					<-ctx.Done()
					return nil, ctx.Err()
				}}
			}).Style(s.Width(400))
		})
	}, 500, 400)
	t.Cleanup(func() { clean(t, tt) })
	click(t, tt, "Files")
	ctx := uploadContext(t, started)
	parent.Set(true)
	tt.Frame()
	click(t, tt, "Files")
	if !st.Pending() || ctx.Err() != nil || len(started) != 0 {
		t.Fatal("native ancestor activity boundary changed; update FileUpload docs/advanced.md and docs/compatibility.md")
	}
	own.Set(true)
	tt.Frame()
	if st.Pending() || ctx.Err() == nil {
		t.Fatal("explicit disable did not cancel inspection")
	}
}
