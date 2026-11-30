<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# FileUpload

Pick or drop files, validate them, and display upload status and progress.

- Category: Advanced interaction and layout
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `FileUpload`
- Types: `FileUploadOptions`, `UploadStatus`
- Theme key: `nui.ComponentFileUpload` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Store queued files in `FileUploadState` and drive real transfers via `Begin` and `Report`. `Rules` validates file type, size, and count, keeping rejected entries with reasons. `OnChange` reports queue updates; `OnReject` reports newly rejected files.

#### Bounded file previews

PreviewHeight sets the height of the scrolling file list (320 DIP by default; 0 hides it). Click Load 10,000 previews to try scrolling and switching between list and grid.

List mode measures visible rows. Grid mode uses fixed cards sized from the theme/text scale, single-line names/status and at most two error lines. Complete names/errors remain in accessibility text; the error can receive keyboard focus and its tooltip contains the full message. Try Show long error. The native grid updates its columns after layout; file action focus is restored across layout changes and removal/cancel returns focus to the picker. Custom FileDeleteOptions, component Style callbacks or row typography/spacing overrides use the measured List fallback. Grid Avatar decorations must fit the declared avatar size; use UploadList for arbitrary avatar sizing. Builders only create visible previews and native overscan.

## Things to know

- `Dialog.Multiple` only enables multi-select inside one OS dialog; use `Rules.MaxFiles` to cap total queued files.
- `Position` applies only to `UploadArea` / `UploadList`. The component does not read file bytes or perform network uploads; call `Dispose` on unmount.

## API

```go
func FileUpload(c *ui.Context, t Theme, s *FileUploadState, o FileUploadOptions) ui.Element
```

### FileUploadOptions

```go
type FileUploadOptions struct {
	Label, Description, ChooseLabel            string
	Disabled, Highlight                        bool
	Icon, FileIcon, FileDeleteIcon             *ui.SVG
	ShowIcon, FileImage                        Optional[bool]
	FileDeleteOptions                          *ButtonOptions
	Dropzone, Interactive, FileDelete, Preview Optional[bool]
	// PreviewHeight bounds the file viewport in DIP. Unset is 320; zero hides
	// previews. Negative and nonfinite values are invalid.
	PreviewHeight Optional[float32]
	Variant       UploadVariant
	Layout        UploadLayout
	Position      UploadPosition
	Color         Color
	Size          Size
	Rules         UploadRules
	Dialog        mygo.OpenDialogOptions
	// Choose overrides the native dialog. It executes on a worker and must not mutate UI state.
	Choose             func(context.Context) ([]UploadFile, error)
	OnChange           func([]UploadFile)
	OnReject           func([]UploadFile)
	OnCancel, OnRemove func(string)
	Decoration
}
```

### UploadStatus

```go
type UploadStatus uint8

const (
	UploadReady UploadStatus = iota
	UploadRunning
	UploadDone
	UploadFailed
	UploadCanceled
	UploadRejected
)
```

### Related types

```go
type FileUploadState struct {
	Files []UploadFile
	Error string
	// contains filtered or unexported fields
}

// Add validates metadata and adds rejected entries with their reason. Duplicate paths are ignored.
func (s *FileUploadState) Add(files []UploadFile, r UploadRules)

func (s *FileUploadState) Begin(id string) (context.Context, UploadTicket)

func (s *FileUploadState) Cancel(id string)

// Dispose cancels pending inspections and application upload contexts. Call on hiding/unmount/close.
func (s *FileUploadState) Dispose()

func (s *FileUploadState) Pending() bool

func (s *FileUploadState) Remove(id string)

// Report must run on the UI thread (e.g. Window.Update). Stale, canceled and removed jobs are ignored.
func (s *FileUploadState) Report(ticket UploadTicket, progress float64, done bool, err error) bool
```

```go
type UploadVariant uint8

const (
	UploadArea UploadVariant = iota
	UploadButton
)
```

```go
type UploadLayout uint8

const (
	UploadLayoutDefault UploadLayout = iota
	UploadList
	UploadGrid
)
```

```go
type UploadPosition uint8

const (
	UploadOutside UploadPosition = iota
	UploadInside
)
```

```go
type UploadRules struct {
	Accept   []string
	MaxBytes int64
	MaxFiles int
}

func (r UploadRules) Validate(f UploadFile) error
```

```go
// UploadFile owns metadata only. MIME is advisory (extension-derived by InspectUploadFiles).
// The application owns file handles, preview images, upload transports and cleanup.
type UploadFile struct {
	ID, Path, Name, MIME, Error string
	Avatar                      *AvatarOptions
	Size                        int64
	Progress                    float64
	Status                      UploadStatus
	// contains filtered or unexported fields
}

// InspectUploadFiles runs outside rendering, preferably on a worker. It never opens file content.
func InspectUploadFiles(ctx context.Context, paths []string) ([]UploadFile, error)

// PickUploadFiles uses the OS dialog; cancel returns an empty result. The OS dialog itself
// is not forcibly closed by context cancellation; its eventual result is ignored.
func PickUploadFiles(ctx context.Context, o mygo.OpenDialogOptions) ([]UploadFile, error)
```

```go
type UploadTicket struct {
	// contains filtered or unexported fields
}
```

Types documented in other references: `AvatarOptions` → [avatar.md](avatar.md), `ButtonOptions` → [button.md](button.md), `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md), `Variant` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Advanced interaction, charts, and layout

#### FileUpload and resource ownership

##### The component handles selection and state; your app handles transfer

FileUpload provides file selection, rule checks, a file list, and progress display. **Selecting files does not upload them**; your app implements the transfer.

`FileUploadState.Files` holds metadata, not open files: Path, Name, MIME, Size, status, Progress (0–1), Error, and an optional Avatar. Add assigns stable IDs and ignores duplicate paths; if you assign Files directly, provide unique IDs yourself. The component does not load preview images.

| Option | Purpose |
| --- | --- |
| UploadRules.Accept | Extensions, MIME types, or categories such as `.png`, `text/plain`, or `image/*`, comma-separated and case-insensitive. Empty allows everything |
| MaxBytes / MaxFiles | Per-file size and accepted file count; 0 or less means no limit |
| Dialog | The native picker's parent window, multiple selection, and filters |
| Choose(ctx) | Replaces the default file source |
| Variant / Layout / Position | UploadArea or UploadButton / UploadGrid (default) or UploadList / where the list sits |
| Icon / FileIcon / FileImage / FileDelete | The entry icon, file icons, preview accessories, and delete buttons |
| Preview / PreviewHeight | Show the file list (default true); its scrolling height, 320 DIP by default (0 hides it) |

Files that break a rule or cannot be read are listed as Rejected with the reason and do not count toward MaxFiles. FileUpload inherits Disabled, Size, label, and error from its FormField. OnChange fires once with a copy of the list when the user's selection or removal changes it, and OnReject reports new rejections first. After a removal, focus returns to the picker.

`Dialog.Multiple` only lets one dialog return several files; it does not limit the queue. The file list builds only visible rows. Grid cards have a fixed height, so overrides that change fonts or spacing switch the grid to list rows.

##### How files are checked

By default, choosing calls `mygo.Dialog.Open` in the background and checks each path with `os.Stat`; dropped files go through the same rules. MIME types come from the extension only, and Accept is not converted into dialog filters; validate content yourself if it matters. `Dropzone: false` registers no drop target. An empty Choose result is a cancel; an error sets State.Error.

##### Start, cancel, and retry uploads

```go
// After creating the window, set the parent window and register cleanup.
options.Dialog = mygo.OpenDialogOptions{Parent: window, Multiple: true}
window.OnClosed(state.Files.Dispose)

// Start the task in your app's upload action; your app implements upload.
ctx, ticket := state.Files.Begin(fileID)
go func() {
    err := upload(ctx, path)
    window.Update(func() {
        state.Files.Report(ticket, 1, true, err)
    })
}()
```

Begin starts a task, and Report publishes progress, completion, or an error from `Window.Update`; background code must not touch Files. The statuses are Ready, Uploading, Complete, Failed, Canceled, and Rejected. Call Begin again to retry.

Cancel(id) cancels the task's context and Remove(id) also removes the file; older tickets can no longer report. Close any streams, temporary files, and connections you opened.

##### Cleaning up on hide and close

Call Dispose when the component unmounts or the window closes. Disabling the field cancels pending checks. Cancelling cannot close an open native dialog, but its result is discarded. Your app manages macOS sandbox permissions.

#### State and part index (excerpt)

| Component | Persistent state or data | Parts |
| --- | --- | --- |
| FileUpload | FileUploadState | Root, Body, Leading, Label, Description, Trigger, List, Item, ItemLeadingSlot, ItemLabelSlot, StatusSlot, ErrorSlot, ItemTrailingSlot |

### Options and defaults

#### Unset, zero, and default values › Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| Carousel / FileUpload | Arrows=false / Layout=UploadGrid; Dropzone, Interactive, FileDelete, and Preview true; PreviewHeight 320 DIP |

### Compatibility and known limitations

#### Feature scope › Data and files (excerpt)

| Area | Supported | Not provided, or left to the app |
| --- | --- | --- |

#### Accessibility and motion (excerpt)

`ui.RoleStatus` is a polite, atomic live region. The library's progress, error, empty, and loading messages keep stable identities, so each is read once when its text changes and stays silent when it first appears, clears, or rebuilds unchanged. CommandPalette and FileUpload also announce their messages once when they appear while exposed, Alert and Banner read a changed title or description once, and Chart announces keyboard selection but not pointer hover. These rules are checked headlessly; what VoiceOver, NVDA, Narrator, and Orca actually say has not been verified.

## Complete example

A runnable program. App state lives in `example`, outside the view, and the view only builds UI.

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type example struct {
	Files             nui.FileUploadState
	Changes, Rejected int
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	ui.Row(c.Key("samples")).Wrap().Gap(8).Children(func() {
		nui.Button(c.Key("large"), t, "Load 10,000 previews", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() {
			s.Files.Dispose()
			files := make([]nui.UploadFile, 10000)
			for i := range files {
				files[i] = nui.UploadFile{ID: fmt.Sprintf("sample-%d", i), Name: fmt.Sprintf("Sample %05d.txt", i), Size: 1024}
			}
			s.Files.Files = files
		})
		nui.Button(c.Key("error"), t, "Show long error", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() {
			if len(s.Files.Files) > 0 {
				s.Files.Files[0].Status = nui.UploadFailed
				s.Files.Files[0].Error = strings.Repeat("The remote service could not store this file. ", 12)
			}
		})
	})
	outcome := "files"
	o := nui.FileUploadOptions{Label: "Project files", Description: "Sample metadata; no file reads or network upload", Interactive: nui.Set(true), Dropzone: nui.Set(true), Preview: nui.Set(true), PreviewHeight: nui.Set(float32(320)), FileImage: nui.Set(true), ShowIcon: nui.Set(true), Variant: nui.UploadArea, Layout: nui.UploadList, Position: nui.UploadOutside, Rules: nui.UploadRules{Accept: []string{".md, .txt, .png"}, MaxFiles: 3, MaxBytes: 2 << 20}, Choose: func(context.Context) ([]nui.UploadFile, error) {
		if outcome == "cancel" {
			return nil, nil
		}
		if outcome == "error" {
			return nil, errors.New("sample selection failed")
		}
		return []nui.UploadFile{{Path: "sample/notes.txt", Name: "notes.txt", Size: 512}, {Path: "sample/application.exe", Name: "application.exe", Size: 1024}}, nil
	}, OnChange: func([]nui.UploadFile) { s.Changes++ }, OnReject: func(files []nui.UploadFile) { s.Rejected += len(files) }}

	nui.FileUpload(c.Key("files"), t, &s.Files, o)
	ui.Textf(c, "Changes: %d · Rejected: %d", s.Changes, s.Rejected)
}

func main() {
	s := &example{}

	s.Files.Files = []nui.UploadFile{{ID: "readme", Path: "sample/README.md", Name: "README.md", Size: 2048, Status: nui.UploadDone, Avatar: &nui.AvatarOptions{Text: "MD", Color: nui.Info}}, {ID: "design", Path: "sample/design.png", Name: "design.png", Size: 184320, Status: nui.UploadReady}}
	defer s.Files.Dispose()
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "FileUpload · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
