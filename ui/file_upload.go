package nui

import (
	"context"
	"math"
	"slices"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
)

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
type FileUploadProps interface {
	FileUploadOptions | func() FileUploadOptions
}
type UploadVariant uint8

const (
	UploadArea UploadVariant = iota
	UploadButton
)

type UploadLayout uint8

const (
	UploadLayoutDefault UploadLayout = iota
	UploadList
	UploadGrid
)

type UploadPosition uint8

const (
	UploadOutside UploadPosition = iota
	UploadInside
)

type uploadView struct {
	t                     Theme
	c                     *ui.Context
	state                 *FileUploadState
	opts                  func() FileUploadOptions
	files                 *ui.Memo[map[string]UploadFile]
	keys                  *ui.Memo[[]string]
	root, picker          ui.Element
	pickerMounted, closed bool
	actions               map[string]ui.Element
	active                string
	pickerPointer         *ui.Signal[bool]
	chooseText            func() string
}

// FileUpload keeps metadata in application signals and UI handles in this
// mounted instance. Native lists/grids bound preview construction to the viewport.
func FileUpload[P FileUploadProps](t Theme, state *FileUploadState, props P) ui.Element {
	if state == nil || state.Files == nil || state.Error == nil || state.loading == nil {
		panic("nui: initialize FileUploadState with NewFileUploadState")
	}
	raw := options[FileUploadOptions](props)
	opts := func() FileUploadOptions {
		o := raw()
		height := valueOr(o.PreviewHeight, float32(320))
		if height < 0 || math.IsNaN(float64(height)) || math.IsInf(float64(height), 0) {
			panic("nui: invalid file upload preview height")
		}
		if o.Layout == UploadLayoutDefault {
			o.Layout = UploadGrid
		}
		if o.Variant > UploadButton || o.Layout > UploadGrid || o.Position > UploadInside {
			panic("nui: invalid file upload appearance")
		}
		config := configure(t.Get(), ComponentFileUpload, ComponentTheme{Color: Primary, Size: MD}, ComponentTheme{Color: o.Color, Size: t.sizeIn(o.Size)})
		o.Color, o.Size = config.Color, config.Size
		o.Disabled = o.Disabled || t.disabledIn()
		return o
	}
	b := &uploadView{t: t, c: ui.Current(), state: state, opts: opts, actions: map[string]ui.Element{}, chooseText: message("chooseFiles")}
	b.files = ui.NewMemoFunc(func() map[string]UploadFile {
		files := make(map[string]UploadFile, len(state.Files.Get()))
		for _, f := range state.Files.Get() {
			if f.ID == "" {
				panic("nui: upload files require non-empty IDs")
			}
			if _, ok := files[f.ID]; ok {
				panic("nui: duplicate upload file ID")
			}
			files[f.ID] = f
		}
		return files
	}, nil)
	b.keys = ui.NewMemoFunc(func() []string {
		b.files.Get()
		keys := make([]string, len(state.Files.Get()))
		for i, f := range state.Files.Get() {
			keys[i] = f.ID
		}
		return keys
	}, slices.Equal[[]string])
	b.root = ui.Column().Disabled(func() bool { return opts().Disabled }).Style(partStyle(t, ComponentFileUpload, Root, b.slots, func() (look, s.Attr) {
		return look{base: part{Gap: Set(t.Get().spacing(8))}}, s.Of(s.MinWidth(0), s.Disabled(s.Opacity(.75)))
	}))
	ui.OnCleanup(func() { b.closed = true; state.Dispose() })
	ui.Watch(func() bool { return opts().Disabled }, func(disabled, _ bool) {
		if disabled {
			state.stopInspection()
		}
	})
	ui.WatchFunc(b.keys.Get, func(keys, _ []string) {
		files := b.files.Peek()
		for id, j := range state.jobs {
			if _, exists := files[id]; !exists {
				j.cancel()
				delete(state.jobs, id)
			}
		}
	}, slices.Equal[[]string])
	b.root.Children(func() {
		ui.DynamicOn(func() uploadShape {
			o := opts()
			return uploadShape{o.Variant == UploadArea && valueOr(o.Interactive, true), o.Position == UploadInside && o.Layout == UploadList && o.Variant == UploadArea, o.Variant}
		}, b.body)
		reading := message("readingFiles")
		persistentStatusText(func() string {
			if state.Pending() {
				return reading()
			}
			return ""
		}).Style(t.Style(func(tk Tokens) s.Attr { return s.TextColor(tk.Muted) }))
		persistentStatusText(state.Error.Get).Style(t.Style(func(tk Tokens) s.Attr { return s.TextColor(tk.Error) }))
	})
	return b.root
}
func (b *uploadView) slots() Slots { return b.opts().Slots }
func (b *uploadView) choose() {
	if b.closed || ui.Untrack(b.opts).Disabled || b.state.loading.Peek() {
		return
	}
	o := ui.Untrack(b.opts)
	job := o.Choose
	if job == nil {
		dialog := o.Dialog
		job = func(ctx context.Context) ([]UploadFile, error) { return PickUploadFiles(ctx, dialog) }
	}
	b.load(job)
}
func (b *uploadView) load(job func(context.Context) ([]UploadFile, error)) {
	if b.closed || ui.Untrack(b.opts).Disabled {
		return
	}
	state := b.state
	state.stopInspection()
	ctx, cancel := context.WithCancel(context.Background())
	state.cancelInspection = cancel
	serial := state.inspection
	state.Error.Set("")
	state.loading.Set(true)
	go func() {
		files, err := job(ctx)
		if ctx.Err() != nil {
			return
		}
		// The worker's returned slice is owned by the publication, not its caller.
		files = slices.Clone(files)
		b.c.Post(func() {
			if b.closed || ctx.Err() != nil || state.inspection != serial {
				return
			}
			state.cancelInspection = nil
			cancel()
			state.loading.Set(false)
			if ui.Untrack(b.opts).Disabled {
				return
			}
			if err != nil {
				state.Error.Set(err.Error())
				return
			}
			before := len(state.Files.Peek())
			o := ui.Untrack(b.opts)
			state.Add(files, o.Rules)
			all := state.Files.Peek()
			if len(all) == before {
				return
			}
			snapshot := b.snapshot(all)
			rejected := []UploadFile{}
			for _, f := range snapshot[before:] {
				if f.Status == UploadRejected {
					rejected = append(rejected, f)
				}
			}
			if len(rejected) > 0 && o.OnReject != nil {
				o.OnReject(rejected)
			}
			if o.OnChange != nil {
				o.OnChange(snapshot)
			}
		})
	}()
}

type uploadShape struct {
	area, inside bool
	variant      UploadVariant
}

func (b *uploadView) body(shape uploadShape) {
	t, opts := b.t, b.opts
	hover, over := ui.NewSignal(false), ui.NewSignal(false)
	pointer := ui.NewSignal(false)
	b.pickerPointer = pointer
	var zone ui.Element
	if shape.area && !shape.inside {
		zone = actionBase()
	} else {
		zone = ui.Column().Role(ui.RoleGroup)
	}
	zone.OnHover(hover.Set)
	name := func() string {
		if o := opts(); o.Label != "" {
			return o.Label
		}
		return b.chooseLabel()
	}
	bindPicker := func(target ui.Element, label func() string) {
		target.Label(label).Description(func() string { return opts().Description }).OnClick(b.choose)
		// Removing a preview moves focus here. Preserve the source of
		// that action until a key arrives or the picker loses focus.
		resetOnKeyOrBlur(target, func() {
			if pointer.Peek() {
				pointer.Set(false)
				if shape.area {
					target.FocusRing(true)
				}
			}
		})
		bindField(t, target, label)
		b.picker, b.pickerMounted = target, true
		ui.OnCleanup(func() {
			if b.picker == target {
				b.pickerMounted = false
			}
		})
	}
	if shape.area && !shape.inside {
		bindPicker(zone, name)
	}
	ui.Watch(func() bool { return valueOr(opts().Dropzone, true) && shape.variant == UploadArea && !opts().Disabled }, func(enabled, _ bool) {
		if enabled {
			zone.OnFileDrop(func(paths []string) {
				paths = slices.Clone(paths)
				b.load(func(ctx context.Context) ([]UploadFile, error) { return InspectUploadFiles(ctx, paths) })
			}).OnFileDragOver(over.Set)
		} else {
			zone.OnFileDrop(nil).OnFileDragOver(nil)
			over.Set(false)
		}
	})
	zone.Style(partStyle(t, ComponentFileUpload, Body, b.slots, func() (look, s.Attr) {
		tk, o := t.Get(), opts()
		color := tk.Border
		background := tk.Background
		if !o.Disabled && (over.Get() || shape.area && hover.Get()) {
			background = tk.Elevated
		}
		if o.Highlight || shape.area && zone.FocusWithin() && b.picker.FocusVisible() && !pointer.Get() {
			color = fieldColor(tk, o.Color)
		}
		if inheritedFieldError(t, "") != "" {
			color = tk.Error
		}
		p := part{Background: Set(background), Radius: Set(tk.radius(8)), PaddingX: Set(tk.spacing(16)), PaddingY: Set(tk.spacing(16)), Gap: Set(tk.spacing(8))}
		a := s.Of(s.Direction(s.Vertical), s.MinWidth(0), s.Align(s.Center), s.BorderWidth(1), s.BorderColor(color), tk.fadeColors())
		if shape.variant == UploadButton {
			p.PaddingX = Set(float32(0))
			p.PaddingY = Set(float32(0))
			a = s.Of(a, s.BorderWidth(0), s.Align(s.Start))
		} else if valueOr(o.Dropzone, true) {
			a = s.Of(a, s.BorderStyle(s.Dashed))
		}
		return look{base: p}, a
	}))
	zone.Children(func() {
		if shape.inside {
			b.previews()
		}
		build := func() {
			if shape.variant == UploadArea {
				ui.Show(func() bool { return valueOr(opts().ShowIcon, true) }, func() {
					avatar(t, func() AvatarOptions {
						icon := opts().Icon
						if icon == nil {
							icon = lucide.Upload()
						}
						return AvatarOptions{Icon: icon, Size: opts().Size}
					}, nil, true).Style(partStyle(t, ComponentFileUpload, Leading, b.slots, func() (look, s.Attr) { return look{}, s.MarginBottom(t.Get().spacing(4)) }))
				})
				ui.Show(func() bool { return opts().Label != "" }, func() {
					ui.Text(func() string { return opts().Label }).Style(partStyle(t, ComponentFileUpload, Label, b.slots, func() (look, s.Attr) {
						return look{base: part{Weight: Set(500), Foreground: Set(t.Get().Text), FontSize: Set(buttonMetrics(t.Get(), opts().Size).Font)}}, s.Attr{}
					}))
				})
				ui.Show(func() bool { return opts().Description != "" }, func() {
					ui.Text(func() string { return opts().Description }).Style(partStyle(t, ComponentFileUpload, Description, b.slots, func() (look, s.Attr) {
						return look{base: part{Foreground: Set(t.Get().Muted), FontSize: Set(buttonMetrics(t.Get(), opts().Size).Font)}}, s.Attr{}
					}))
				})
			}
			if !shape.area {
				button := makeButton(t, b.chooseLabel, func() ButtonOptions {
					o := opts()
					icon := o.Icon
					if icon == nil {
						icon = lucide.Upload()
					}
					if !valueOr(o.ShowIcon, true) {
						icon = nil
					}
					return ButtonOptions{Variant: Outline, Color: o.Color, Size: o.Size, Leading: icon, Disabled: b.state.Pending(),
						Slots: Slots{Root: slotOverride(t, ComponentFileUpload, Trigger, o.Slots)}}
				}, pointer.Get)
				bindPicker(button, b.chooseLabel)
			}
		}
		if shape.area && shape.inside {
			picker := actionBase().Style(partStyle(t, ComponentFileUpload, Trigger, b.slots, func() (look, s.Attr) {
				return look{}, s.Of(s.Direction(s.Vertical), s.MinWidth(0), s.AlignSelf(s.Stretch), s.Align(s.Center), s.Gap(t.Get().spacing(8)))
			}))
			bindPicker(picker, name)
			picker.Children(build)
		} else {
			build()
		}
	})
	if !shape.inside {
		b.previews()
	}
}
func (b *uploadView) chooseLabel() string {
	if v := b.opts().ChooseLabel; v != "" {
		return v
	}
	return b.chooseText()
}
func (b *uploadView) focusPicker(pointer bool) {
	if !b.closed && b.pickerMounted {
		b.picker.Focus()
		if pointer && b.picker.Focused() {
			b.pickerPointer.Set(true)
			b.picker.FocusRing(false)
		}
	}
}
