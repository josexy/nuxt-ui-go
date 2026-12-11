<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# FileUpload

Pick or drop files, validate them, and display upload status and progress.

- Category: Advanced interaction and layout
- Functions: `FileUpload`, `NewFileUploadState`, `InspectUploadFiles`, `PickUploadFiles`
- Types: `FileUploadOptions`, `FileUploadState`, `UploadFile`, `UploadRules`, `UploadTicket`, `UploadStatus`, `UploadStatus`
- Theme key: `nui.ComponentFileUpload` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Create NewFileUploadState() outside the view, then call FileUpload(theme, state, options). Files and Error are signals; publish immutable file snapshots with unique IDs. Options accept a value or getter. Add validates metadata, creates stable IDs and ignores duplicate paths; rejected rows stay visible without consuming accepted-file quota. Selecting files does not upload them.

#### Bounded native previews

Native lists measure visible rows. Native grids use theme/text-scaled minimum card height and enlarge for measured visible content. Names/status occupy one line and errors at most two; complete names/errors remain accessible and a focused error has a native tooltip. Native layout handles scrolling and bounded overscan. File actions keep their ID through metadata changes and list/grid switching; removal/cancel restores picker focus.

#### Work and cleanup

Choose runs on a worker and must honor cancellation without touching signals. The mounted component captures its Context and publishes results with Post, rejecting canceled or obsolete generations. FileUpload.Disabled or FormField.Disabled cancels pending inspection. A plain ancestor Disabled only blocks input; this example shares the flag with FileUpload. Unmount calls Dispose automatically. App upload workers report through captured Context.Post or Window.Update, and close their own resources.

## Things to know

- Dialog.Multiple controls one OS selection; Rules.MaxFiles limits accepted queue entries. Accept checks advisory metadata and does not populate dialog filters.
- Position applies only to UploadArea/UploadList. The library stats paths and does not read file bytes, load thumbnails or upload data.
- Native dialogs require native verification; cancellation discards their eventual result without forcibly closing the OS dialog.
- Direct application Add/Remove/Cancel/Report and Files.Set are silent; OnReject precedes one effective selection OnChange. Completed, removed and superseded upload tickets cannot publish again.

## API

```go
// FileUpload keeps metadata in application signals and UI handles in this
// mounted instance. Native lists/grids bound preview construction to the viewport.
func FileUpload[P FileUploadProps](t Theme, state *FileUploadState, props P) ui.Element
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
	// PreviewHeight is the bounded viewport in DIP: unset320, zero hidden.
	PreviewHeight Optional[float32]
	Variant       UploadVariant
	Layout        UploadLayout
	Position      UploadPosition
	Color         Color
	Size          Size
	Rules         UploadRules
	Dialog        mygo.OpenDialogOptions
	// Choose runs on a worker. It must honor cancellation and never mutate UI.
	Choose             func(context.Context) ([]UploadFile, error)
	OnChange           func([]UploadFile)
	OnReject           func([]UploadFile)
	OnCancel, OnRemove func(string)
	Decoration
}
```

### FileUploadState

```go
// FileUploadState owns metadata and cancellation, never elements or a window.
// Initialize it with NewFileUploadState and keep one per mounted FileUpload.
// Publish immutable Files snapshots and call its methods on the UI thread.
type FileUploadState struct {
	Files *ui.Signal[[]UploadFile]
	Error *ui.Signal[string]
	// contains filtered or unexported fields
}

func NewFileUploadState() *FileUploadState

// Add admits files against the current collection. Duplicates are ignored;
// rejected entries remain visible with their reason and do not consume quota.
func (s *FileUploadState) Add(files []UploadFile, rules UploadRules)

func (s *FileUploadState) Begin(id string) (context.Context, UploadTicket)

func (s *FileUploadState) Cancel(id string)

// Dispose cancels inspection and upload jobs. FileUpload also calls it when
// unmounted. Metadata stays available for later mounting or application use.
func (s *FileUploadState) Dispose()

func (s *FileUploadState) Pending() bool

func (s *FileUploadState) Remove(id string)

// Report belongs in Context.Post or Window.Update, never the upload worker.
// A removed, canceled, completed or superseded ticket cannot publish again.
func (s *FileUploadState) Report(ticket UploadTicket, progress float64, done bool, err error) bool
```

### UploadFile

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

### UploadRules

```go
type UploadRules struct {
	Accept   []string
	MaxBytes int64
	MaxFiles int
}

func (r UploadRules) Validate(f UploadFile) error
```

### UploadTicket

```go
type UploadTicket struct {
	// contains filtered or unexported fields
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
type FileUploadProps interface {
	FileUploadOptions | func() FileUploadOptions
}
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

Types documented in other references: `AvatarOptions` → [avatar.md](avatar.md), `ButtonOptions` → [button.md](button.md), `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md), `Variant` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Advanced interaction, charts, and layout

#### FileUpload and resource ownership

##### The component handles selection and state; your app handles transfer

FileUpload provides file selection, rule checks, a file list, and progress display. **Selecting files does not upload them**; your app implements the transfer.

`FileUpload(theme, state, options)` takes a state created outside the view by `NewFileUploadState()` and Options as a value or getter. `FileUploadState.Files` is a `*ui.Signal[[]UploadFile]`, and Error is a string signal. Files holds metadata, not open files: Path, Name, MIME, Size, status, Progress (0–1), Error, and an optional Avatar. Add assigns stable IDs and ignores duplicate paths; when publishing an immutable snapshot with Files.Set, provide unique, non-empty IDs yourself. Keep one State per mounted instance/window; it contains no Context or Element. The component does not load preview images.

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

`Dialog.Multiple` only lets one dialog return several files; it does not limit the queue. The file list builds only visible rows. Grid cards have a theme/text-scaled minimum height and enlarge to fit measured visible content. Typography, spacing and custom delete-button slots remain supported. Names/status occupy one line and errors at most two; full errors remain accessible and focusable with a native tooltip. Layout changes restore the focused file action by ID.

##### How files are checked

By default, choosing calls `mygo.Dialog.Open` in the background and checks each path with `os.Stat`; dropped files go through the same rules. MIME types come from the extension only, and Accept is not converted into dialog filters; validate content yourself if it matters. `Dropzone: false` registers no drop target. An empty Choose result is a cancel; an error sets the State.Error signal. Results arrive through the captured Context.Post without polling; canceled, replaced and unmounted generations cannot publish.

##### Start, cancel, and retry uploads

```go
// After creating the window, set the parent window and register cleanup.
options.Dialog = mygo.OpenDialogOptions{Parent: window, Multiple: true}
window.OnClosed(state.Files.Dispose) // also safe after automatic component cleanup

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

Cancel(id) cancels the task's context and Remove(id) also removes the file; older tickets can no longer report, including tickets that already completed. Close any streams, temporary files, and connections you opened.

##### Cleaning up on hide and close

FileUpload automatically calls Dispose on unmount, canceling inspection and app upload contexts while keeping metadata. Dispose also remains available to the application. FileUpload.Disabled or its nui FormField Disabled cancels pending checks; disabling alone does not cancel app upload jobs. A plain native ancestor Disabled only blocks interaction and does not cancel independent work. Bind the same application signal to the ancestor and FileUpload.Disabled when both must stop. Cancellation cannot forcibly close an open native dialog, but its result is discarded. Your app manages macOS sandbox permissions.

#### State and part index (excerpt)

| Component | Persistent state or data | Parts |
| --- | --- | --- |
| FileUpload | NewFileUploadState() with Files/Error signals | Root, Body, Leading, Label, Description, Trigger, List, Item, ItemLeadingSlot, ItemLabelSlot, StatusSlot, ErrorSlot, ItemTrailingSlot |

### Options and defaults

#### Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| Carousel / FileUpload | Arrows=false / Layout=UploadGrid; Dropzone, Interactive, FileDelete, and Preview true; PreviewHeight 320 DIP |

### Migrating to the run-once API

#### Drawer, Carousel and Marquee › FileUpload

Create `state := nui.NewFileUploadState()` outside the view. Replace mutable Files/Error fields with `state.Files.Get()/Peek()/Set(...)` and `state.Error.Get()/Peek()/Set(...)`; Files snapshots are immutable with unique non-empty IDs. Use `FileUpload(theme, state, options)` with a value or getter, and Slots instead of UI/Style callbacks. UI elements and the captured Context stay in the mounted component; state holds metadata signals and cancellation data only.

Add, Begin, Report, Cancel, Remove and Dispose remain available. UploadTicket is specific to application transfers, not the removed QueryState/QueryTicket scheduler. Completed, removed, canceled and superseded tickets reject publication. Report belongs in a captured Context.Post or Window.Update; workers must not mutate signals directly. Selecting and inspecting use Context.Post with generation rejection, and component unmount calls Dispose automatically. Plain ancestor Disabled only blocks input; share the flag with FileUpload.Disabled to cancel inspection, or use FormField.Disabled. Disabling does not cancel app uploads by itself.

List/grid preview height remains 320 DIP by default, zero hides it, and visible construction is bounded. Native grid cards grow for measured content rather than falling back to a legacy list-style engine. Files retain their IDs across metadata changes; actions keep focus across layout changes, and removal/cancel returns focus to the picker. InspectUploadFiles and PickUploadFiles remain cancellation-aware metadata helpers; no content reading, automatic thumbnails or network transfer is added.

### Compatibility and known limitations

#### Feature scope › Data and files (excerpt)

| Area | Supported | Not provided, or left to the app |
| --- | --- | --- |

#### Accessibility and motion (excerpt)

`ui.RoleStatus` is a polite, atomic live region. The library's progress, error, empty, and loading messages keep stable identities, so each is read once when its text changes and stays silent when it first appears, clears, or rebuilds unchanged. CommandPalette and FileUpload also announce their messages once when they appear while exposed, Alert and Banner read a changed title or description once, and Chart announces keyboard selection but not pointer hover. These rules are checked headlessly; what VoiceOver, NVDA, Narrator, and Orca actually say has not been verified.

#### Native date and time boundaries › FileUpload inspection and native disabling

FileUpload retains library-owned metadata inspection and native file selection. FileUpload.Disabled or its nui FormField Disabled cancels pending selection/inspection and rejects late results. Ordinary ancestor Disabled blocks input but does not cancel independent work; share the application flag with FileUpload.Disabled when needed. TestUploadNativeAncestorDisabledOnlyBlocksInteraction guards this boundary and names these documents if it changes. Unmount cancels inspection and app upload contexts; disabling alone does not cancel app uploads. Native file dialogs cannot be forcibly closed through context cancellation, so their eventual results are discarded.

FileUpload previews are bounded native lists/grids. File metadata changes preserve action identity, and list/grid switches restore action focus by ID. Native grid height can grow to fit measured content. Complete errors stay accessible even when the visible text is limited to two lines. Browser previews use simulated metadata and provide no native OS dialog evidence.

## Complete example

A runnable program. App state lives in signals in the model `app`, made outside the view, and the view runs once.

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
	Files             *nui.FileUploadState
	Changes, Rejected *ui.Signal[int]
	Ticket            nui.UploadTicket
}

func (app *model) view(theme nui.Theme) {
	ui.Row().Style(s.Wrap(true), s.Gap(8)).Children(func() {
		nui.Button(theme, "Load 10,000 previews", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() {
			app.Files.Dispose()
			files := make([]nui.UploadFile, 10000)
			for i := range files {
				files[i] = nui.UploadFile{ID: fmt.Sprintf("sample-%d", i), Name: fmt.Sprintf("Sample %05d.txt", i), Size: 1024}
			}
			app.Files.Files.Set(files)
		})
		nui.Button(theme, "Show long error", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() {
			files := slices.Clone(app.Files.Files.Peek())
			if len(files) > 0 {
				files[0].Status = nui.UploadFailed
				files[0].Error = strings.Repeat("The remote service could not store this file. ", 12)
				app.Files.Files.Set(files)
			}
		})
		nui.Button(theme, "Start / finish first", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() {
			files := app.Files.Files.Peek()
			if len(files) == 0 {
				return
			}
			if files[0].Status == nui.UploadRunning {
				app.Files.Report(app.Ticket, 1, true, nil)
			} else {
				_, app.Ticket = app.Files.Begin(files[0].ID)
				app.Files.Report(app.Ticket, .5, false, nil)
			}
		})
	})
	ui.Column().Disabled(func() bool { return false }).Children(func() {
		nui.FileUpload(theme, app.Files, func() nui.FileUploadOptions {
			outcome := "files"
			var slots nui.Slots
			return nui.FileUploadOptions{Label: "Project files", Description: "Sample metadata; no file reads or network upload", Interactive: nui.Set(true), Dropzone: nui.Set(true), Preview: nui.Set(true), PreviewHeight: nui.Set(float32(320)), FileImage: nui.Set(true), ShowIcon: nui.Set(true), Variant: nui.UploadArea, Layout: nui.UploadList, Position: nui.UploadOutside, Decoration: nui.Decoration{Slots: slots}, Rules: nui.UploadRules{Accept: []string{".md, .txt, .png"}, MaxFiles: 3, MaxBytes: 2 << 20}, Choose: func(ctx context.Context) ([]nui.UploadFile, error) {
				if err := ctx.Err(); err != nil {
					return nil, err
				}
				if outcome == "cancel" {
					return nil, nil
				}
				if outcome == "error" {
					return nil, errors.New("sample selection failed")
				}
				return []nui.UploadFile{{Path: "sample/notes.txt", Name: "notes.txt", Size: 512}, {Path: "sample/application.exe", Name: "application.exe", Size: 1024}}, nil
			}, OnChange: func([]nui.UploadFile) { app.Changes.Set(app.Changes.Peek() + 1) }, OnReject: func(files []nui.UploadFile) { app.Rejected.Set(app.Rejected.Peek() + len(files)) }}
		})
	})
	ui.Textf("Changes: %d · Rejected: %d", app.Changes, app.Rejected)
}

func main() {
	app := &model{}
	app.Files = nui.NewFileUploadState()
	app.Changes = ui.NewSignal(0)
	app.Rejected = ui.NewSignal(0)
	app.Files.Files.Set([]nui.UploadFile{{ID: "readme", Path: "sample/README.md", Name: "README.md", Size: 2048, Status: nui.UploadDone, Avatar: &nui.AvatarOptions{Text: "MD", Color: nui.Info}}, {ID: "design", Path: "sample/design.png", Name: "design.png", Size: 184320, Status: nui.UploadReady}})
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "FileUpload · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
