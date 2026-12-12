package nui

import (
	"context"
	"fmt"
	"math"
	"mime"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type UploadStatus uint8

const (
	UploadReady UploadStatus = iota
	UploadRunning
	UploadDone
	UploadFailed
	UploadCanceled
	UploadRejected
)

// formatFileSize is Nuxt's formatFileSize: 1024-based units, whole numbers,
// no space: "0B", "512B", "12KB", "3MB".
func formatFileSize(bytes int64) string {
	if bytes <= 0 {
		return "0B"
	}
	units := []string{"B", "KB", "MB", "GB", "TB"}
	i := min(int(math.Floor(math.Log(float64(bytes))/math.Log(1024))), len(units)-1)
	value := float64(bytes) / math.Pow(1024, float64(i))
	if i == 0 {
		return strconv.FormatInt(bytes, 10) + units[0]
	}
	return strconv.FormatFloat(math.Round(value), 'f', 0, 64) + units[i]
}

// UploadFile owns metadata only. MIME is advisory (extension-derived by InspectUploadFiles).
// The application owns file handles, preview images, upload transports and cleanup.
type UploadFile struct {
	ID, Path, Name, MIME, Error string
	Avatar                      *AvatarOptions
	Size                        int64
	Progress                    float64
	Status                      UploadStatus
	validation                  *localizedError
	validationText              string
}

func (f *UploadFile) setError(err error) {
	f.validation, _ = err.(*localizedError)
	f.validationText = ""
	f.Error = err.Error()
	if f.validation != nil {
		f.validationText = f.Error
	}
}

func (f *UploadFile) localizeError(locale string) {
	if f.validation == nil {
		return
	}
	if f.Error != f.validationText {
		// The caller replaced the error; never translate caller-owned text.
		f.validation, f.validationText = nil, ""
		return
	}
	f.Error = f.validation.in(locale)
	f.validationText = f.Error
}

type UploadRules struct {
	Accept   []string
	MaxBytes int64
	MaxFiles int
}

func (r UploadRules) Validate(f UploadFile) error {
	if f.Error != "" {
		if f.validation != nil && f.Error == f.validationText {
			return f.validation
		}
		return fmt.Errorf("%s", f.Error)
	}
	if f.Size < 0 {
		return &localizedError{key: "unknownFileSize"}
	}
	if r.MaxBytes > 0 && f.Size > r.MaxBytes {
		return &localizedError{key: "fileTooLarge", args: map[string]any{"size": r.MaxBytes}}
	}
	if len(r.Accept) == 0 {
		return nil
	}
	name := strings.ToLower(f.Name)
	kind := strings.ToLower(strings.TrimSpace(strings.Split(f.MIME, ";")[0]))
	filtered := false
	for _, accept := range r.Accept {
		for entry := range strings.SplitSeq(accept, ",") {
			a := strings.ToLower(strings.TrimSpace(entry))
			if a == "" {
				continue
			}
			filtered = true
			if a == "*" || a == "*/*" || (strings.HasPrefix(a, ".") && strings.HasSuffix(name, a)) || (strings.HasSuffix(a, "/*") && strings.HasPrefix(kind, strings.TrimSuffix(a, "*"))) || a == kind {
				return nil
			}
		}
	}
	if !filtered {
		return nil
	}
	return &localizedError{key: "fileTypeNotAccepted"}
}

// InspectUploadFiles runs outside rendering, preferably on a worker. It never opens file content.
func InspectUploadFiles(ctx context.Context, paths []string) ([]UploadFile, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	out := make([]UploadFile, 0, len(paths))
	for _, path := range paths {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		f := UploadFile{Path: filepath.Clean(path), Name: filepath.Base(path)}
		info, err := os.Stat(path)
		switch {
		case err != nil:
			f.Error = err.Error()
		case !info.Mode().IsRegular():
			f.setError(&localizedError{key: "regularFileRequired"})
		default:
			f.Size = info.Size()
			f.MIME = mime.TypeByExtension(strings.ToLower(filepath.Ext(path)))
		}
		out = append(out, f)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// PickUploadFiles uses the OS dialog; cancel returns an empty result. The OS dialog itself
// is not forcibly closed by context cancellation; its eventual result is ignored.
func PickUploadFiles(ctx context.Context, o mygo.OpenDialogOptions) ([]UploadFile, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	paths, err := mygo.Dialog.Open(o)
	if err != nil {
		return nil, err
	}
	return InspectUploadFiles(ctx, paths)
}

type UploadTicket struct {
	owner   *byte
	id      string
	version uint64
}
type uploadJob struct {
	version uint64
	cancel  context.CancelFunc
}

// FileUploadState owns metadata and cancellation, never elements or a window.
// Initialize it with NewFileUploadState and keep one per mounted FileUpload.
// Publish immutable Files snapshots and call its methods on the UI thread.
type FileUploadState struct {
	Files                       *ui.Signal[[]UploadFile]
	Error                       *ui.Signal[string]
	loading                     *ui.Signal[bool]
	jobs                        map[string]uploadJob
	identity                    *byte
	serial, version, inspection uint64
	cancelInspection            context.CancelFunc
}

func NewFileUploadState() *FileUploadState {
	return &FileUploadState{Files: ui.NewSignalFunc([]UploadFile(nil), nil), Error: ui.NewSignal(""), loading: ui.NewSignal(false), identity: new(byte), jobs: make(map[string]uploadJob)}
}

// Add admits files against the current collection. Duplicates are ignored;
// rejected entries remain visible with their reason and do not consume quota.
func (s *FileUploadState) Add(files []UploadFile, rules UploadRules) {
	if len(files) == 0 {
		return
	}
	next := slices.Clone(s.Files.Peek())
	paths, ids := map[string]bool{}, map[string]bool{}
	accepted := 0
	for _, f := range next {
		paths[f.Path] = true
		ids[f.ID] = true
		if f.Status != UploadRejected {
			accepted++
		}
	}
	before := len(next)
	for _, f := range files {
		if f.Path != "" && paths[f.Path] {
			continue
		}
		for {
			s.serial++
			f.ID = fmt.Sprintf("file-%d", s.serial)
			if !ids[f.ID] {
				break
			}
		}
		f.Progress = 0
		f.Status = UploadReady
		if err := rules.Validate(f); err != nil {
			f.Status = UploadRejected
			f.setError(err)
		} else if rules.MaxFiles > 0 && accepted >= rules.MaxFiles {
			f.Status = UploadRejected
			f.setError(&localizedError{key: "tooManyFiles", args: map[string]any{"count": rules.MaxFiles}})
		}
		next = append(next, f)
		paths[f.Path] = true
		ids[f.ID] = true
		if f.Status != UploadRejected {
			accepted++
		}
	}
	if len(next) != before {
		s.Files.Set(next)
	}
}

func (s *FileUploadState) Begin(id string) (context.Context, UploadTicket) {
	s.stopJob(id)
	next := slices.Clone(s.Files.Peek())
	for i := range next {
		f := &next[i]
		if f.ID != id || f.Status == UploadRejected {
			continue
		}
		s.version++
		ctx, cancel := context.WithCancel(context.Background())
		s.jobs[id] = uploadJob{s.version, cancel}
		f.Status = UploadRunning
		f.Progress = 0
		f.Error = ""
		f.validation = nil
		f.validationText = ""
		s.Files.Set(next)
		return ctx, UploadTicket{s.identity, id, s.version}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx, UploadTicket{}
}

// Report belongs in Context.Post or Window.Update, never the upload worker.
// A removed, canceled, completed or superseded ticket cannot publish again.
func (s *FileUploadState) Report(ticket UploadTicket, progress float64, done bool, err error) bool {
	if math.IsNaN(progress) || math.IsInf(progress, 0) {
		return false
	}
	j, ok := s.jobs[ticket.id]
	if !ok || ticket.owner != s.identity || ticket.version != j.version {
		return false
	}
	next := slices.Clone(s.Files.Peek())
	for i := range next {
		f := &next[i]
		if f.ID != ticket.id {
			continue
		}
		f.Progress = max(0, min(1, progress))
		if err != nil {
			f.Status = UploadFailed
			f.setError(err)
		} else if done {
			f.Status = UploadDone
			f.Progress = 1
		}
		if err != nil || done {
			s.stopJob(ticket.id)
		}
		s.Files.Set(next)
		return true
	}
	s.stopJob(ticket.id)
	return false
}

// Restarting or removing a job publishes only the final file state.
func (s *FileUploadState) stopJob(id string) bool {
	if j, ok := s.jobs[id]; ok {
		j.cancel()
		delete(s.jobs, id)
		return true
	}
	return false
}

func (s *FileUploadState) Cancel(id string) {
	if !s.stopJob(id) {
		return
	}
	files := s.Files.Peek()
	for i := range files {
		if files[i].ID == id {
			next := slices.Clone(files)
			next[i].Status = UploadCanceled
			s.Files.Set(next)
			return
		}
	}
}

func (s *FileUploadState) Remove(id string) {
	s.stopJob(id)
	old := s.Files.Peek()
	next := slices.DeleteFunc(slices.Clone(old), func(f UploadFile) bool { return f.ID == id })
	if len(next) != len(old) {
		s.Files.Set(next)
	}
}
func (s *FileUploadState) stopInspection() {
	s.inspection++
	if s.cancelInspection != nil {
		s.cancelInspection()
		s.cancelInspection = nil
	}
	s.loading.Set(false)
}

// Dispose cancels inspection and upload jobs. FileUpload also calls it when
// unmounted. Metadata stays available for later mounting or application use.
func (s *FileUploadState) Dispose() {
	s.stopInspection()
	if len(s.jobs) == 0 {
		return
	}
	files := s.Files.Peek()
	var next []UploadFile
	for i, file := range files {
		if s.stopJob(file.ID) {
			if next == nil {
				next = slices.Clone(files)
			}
			next[i].Status = UploadCanceled
		}
	}
	// The app may have replaced Files while an upload was running.
	for id := range s.jobs {
		s.stopJob(id)
	}
	if next != nil {
		s.Files.Set(next)
	}
}
func (s *FileUploadState) Pending() bool { return s.loading.Get() }
