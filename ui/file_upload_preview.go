package nui

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
)

func (b *uploadView) snapshot(files []UploadFile) []UploadFile {
	out := slices.Clone(files)
	locale := ui.Untrack(b.c.Locale)
	for i := range out {
		out[i].localizeError(locale)
	}
	return out
}

func (b *uploadView) previews() {
	ui.Show(func() bool {
		o := b.opts()
		return valueOr(o.Preview, true) && valueOr(o.PreviewHeight, float32(320)) > 0 && len(b.keys.Get()) > 0
	}, func() {
		pending := ""
		// Capture the old focused business ID before a layout branch unmounts.
		ui.Watch(func() UploadLayout { return b.opts().Layout }, func(_, _ UploadLayout) {
			if action, ok := b.actions[b.active]; ok && action.Focused() {
				pending = b.active
			}
		})
		ui.DynamicOn(func() UploadLayout { return b.opts().Layout }, func(layout UploadLayout) {
			grid := layout == UploadGrid
			desired := ui.NewSignal(float32(0))
			// Only mounted rows contribute. A large, removed or rescaled row
			// must not leave oversized grid cells behind.
			heights := map[ui.Element]float32{}
			measure := func() {
				var tallest float32
				for _, h := range heights {
					tallest = max(tallest, h)
				}
				desired.Set(tallest)
			}
			mounted, pendingMeasure := true, false
			ui.OnCleanup(func() { mounted = false })
			var list ui.Element
			var scroll func(int)
			row := func(id string, r ui.ListRow) {
				r.Element().Label(func() string { return b.files.Get()[id].Name }).Style(s.Padding(0), s.Align(s.Stretch), s.Justify(s.Start))
				item := b.row(id, grid, func(action ui.Element) {
					b.actions[id] = action
					action.OnFocus(func(focused bool) {
						if focused {
							b.active = id
						}
					})
					ui.OnCleanup(func() {
						if b.actions[id] == action {
							delete(b.actions, id)
						}
					})
					if pending == id {
						pending = ""
						b.c.Post(func() {
							if !b.closed && b.actions[id] == action {
								action.Focus()
							}
						})
					}
				})
				if grid {
					size := item.Size()
					ui.Watch(func() float32 { return size.Get().Height }, func(h, _ float32) {
						if h > 0 {
							heights[item] = h
							measure()
						}
					})
					ui.OnCleanup(func() {
						delete(heights, item)
						if !pendingMeasure {
							pendingMeasure = true
							b.c.Post(func() {
								pendingMeasure = false
								if mounted {
									measure()
								}
							})
						}
					})
				}
			}
			key := func(id string) string { return id }
			if grid {
				native := ui.GridView(b.keys, key, row)
				ui.Watch(func() [2]float32 {
					return [2]float32{b.t.Get().spacing(220), max(uploadGridHeight(b.t.Get(), b.opts().Size), desired.Get())}
				}, func(v, _ [2]float32) { native.CellSize(v[0], v[1]) })
				list = native.Element
				scroll = func(i int) { native.ScrollTo(i, s.Start) }
			} else {
				native := ui.List(b.keys, key, row).EstimatedRowHeight(80)
				list = native.Element
				scroll = func(i int) { native.ScrollTo(i, s.Start) }
			}
			list.Label(message("filePreviews")).Style(partStyle(b.t, ComponentFileUpload, List, b.slots, func() (look, s.Attr) {
				h := valueOr(b.opts().PreviewHeight, float32(320))
				return look{base: part{Gap: Set(b.t.Get().spacing(8))}}, s.Of(s.MinWidth(0), s.AlignSelf(s.Stretch), s.Height(h), s.Basis(h), s.NoShrink(true), s.Padding(0))
			}))
			ui.WatchFunc(b.keys.Get, func(ids, _ []string) {
				if pending != "" {
					if i := slices.Index(ids, pending); i >= 0 {
						scroll(i)
					} else {
						pending = ""
						b.focusPicker(false)
					}
				}
			}, slices.Equal[[]string])
		})
	})
}

func uploadGridHeight(t Tokens, size Size) float32 {
	m := buttonMetrics(t, size)
	return avatarSize(t, XL) + 4*m.Line + 2*m.Y + t.text(16) + t.spacing(60)
}
func (b *uploadView) row(id string, grid bool, bind func(ui.Element)) ui.Element {
	t, opts := b.t, b.opts
	file := func() UploadFile { f := b.files.Get()[id]; f.localizeError(b.c.Locale()); return f }
	name := func() string { return file().Name }
	progressName, cancelName, removeName := namedMessage("progressNamed", name), namedMessage("cancelNamed", name), namedMessage("removeNamed", name)
	cancelLabel := message("cancel")
	row := ui.Row().Role(ui.RoleGroup).Label(func() string { return file().Name }).Description(func() string { return file().Error }).Style(partStyle(t, ComponentFileUpload, Item, b.slots, func() (look, s.Attr) {
		tk := t.Get()
		a := s.Of(s.MinWidth(0), s.NoShrink(true), s.Align(s.Center), s.Width(s.Fill))
		if grid {
			a = s.Of(a, s.Direction(s.Vertical), s.Align(s.Stretch), s.MinHeight(uploadGridHeight(tk, opts().Size)))
		}
		return look{base: part{Gap: Set(tk.spacing(8)), BorderWidth: Set(float32(1)), BorderColor: Set(tk.Border), Radius: Set(tk.radius(6)), PaddingX: Set(tk.spacing(12)), PaddingY: Set(tk.spacing(8))}}, a
	}))
	row.Children(func() {
		avatar(t, func() AvatarOptions {
			f, o := file(), opts()
			a := AvatarOptions{Icon: o.FileIcon, Size: o.Size, Alt: f.Name}
			if valueOr(o.FileImage, true) && f.Avatar != nil {
				a = *f.Avatar
				if a.Size == SizeDefault {
					a.Size = o.Size
				}
				if a.Alt == "" {
					a.Alt = f.Name
				}
			}
			if a.Image == nil && a.Icon == nil && a.Text == "" {
				a.Icon = o.FileIcon
				if a.Icon == nil {
					a.Icon = lucide.File()
				}
			}
			return a
		}, nil, true).Style(partStyle(t, ComponentFileUpload, ItemLeadingSlot, b.slots, func() (look, s.Attr) { return look{}, s.NoShrink(true) }))
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Dynamic(func() s.Attr { return s.Gap(t.Get().spacing(4)) })).Children(func() {
			ui.Text(func() string { return file().Name }).Description(func() string { return file().Path }).Style(partStyle(t, ComponentFileUpload, ItemLabelSlot, b.slots, func() (look, s.Attr) {
				tk := t.Get()
				m := buttonMetrics(tk, opts().Size)
				return look{base: part{Foreground: Set(tk.Text), Font: Set(tk.Font), FontSize: Set(m.Font), LineHeight: Set(m.Line / m.Font)}}, s.SingleLine(true)
			}))
			ui.Text(formatMessage("fileSize", func() map[string]any {
				f := file()
				return map[string]any{"size": formatFileSize(f.Size), "status": uploadStatusLabel(b.c.Locale(), f.Status)}
			})).Style(partStyle(t, ComponentFileUpload, StatusSlot, b.slots, func() (look, s.Attr) {
				return look{base: part{Foreground: Set(t.Get().Muted), FontSize: Set(t.Get().text(12)), LineHeight: Set(float32(4.0 / 3))}}, s.SingleLine(grid)
			}))
			ui.Show(func() bool { return file().Error != "" }, func() {
				e := ui.Text(func() string { return file().Error }).Description(func() string { return file().Error }).Tooltip(func() string { return file().Error }).Style(partStyle(t, ComponentFileUpload, ErrorSlot, b.slots, func() (look, s.Attr) {
					tk := t.Get()
					m := buttonMetrics(tk, opts().Size)
					return look{base: part{Foreground: Set(tk.Error), Font: Set(tk.Font), FontSize: Set(m.Font), LineHeight: Set(m.Line / m.Font)}}, s.Attr{}
				}))
				if grid {
					e.Focusable().Style(s.MaxLines(2))
				}
			})
			ui.Show(func() bool { return file().Status == UploadRunning }, func() {
				Progress(t, func() float64 { return file().Progress * 100 }, func() ProgressOptions {
					return ProgressOptions{Label: progressName()}
				})
			})
		})
		ui.Show(func() bool { return file().Status == UploadRunning || valueOr(opts().FileDelete, true) }, func() {
			var action ui.Element
			action = Button(t, func() string {
				if file().Status == UploadRunning {
					return cancelLabel()
				}
				return ""
			}, func() ButtonOptions {
				f, o := file(), opts()
				if f.Status == UploadRunning {
					return ButtonOptions{AccessibleLabel: cancelName(), Variant: Ghost, Color: Neutral, Size: o.Size}
				}
				d := ButtonOptions{Square: true, Variant: LinkVariant, Color: Neutral, Size: o.Size}
				if o.Layout == UploadGrid {
					d.Variant, d.Size = Solid, XS
				}
				if o.FileDeleteOptions != nil {
					custom := *o.FileDeleteOptions
					if custom.Variant == VariantDefault {
						custom.Variant = d.Variant
					}
					if custom.Color == ColorDefault {
						custom.Color = d.Color
					}
					if custom.Size == SizeDefault {
						custom.Size = d.Size
					}
					d = custom
				}
				if d.AccessibleLabel == "" {
					d.AccessibleLabel = removeName()
				}
				if d.Leading == nil && d.Trailing == nil {
					d.Trailing = o.FileDeleteIcon
					if d.Trailing == nil {
						d.Trailing = lucide.X()
					}
				}
				return d
			}).OnClick(func() {
				if b.closed || ui.Untrack(opts).Disabled {
					return
				}
				f := ui.Untrack(file)
				o := ui.Untrack(opts)
				pointer := action.Focused() && !action.FocusVisible()
				if f.Status == UploadRunning {
					b.state.Cancel(id)
					b.focusPicker(pointer)
					if o.OnCancel != nil {
						o.OnCancel(id)
					}
				} else {
					b.state.Remove(id)
					b.focusPicker(pointer)
					if o.OnChange != nil {
						o.OnChange(b.snapshot(b.state.Files.Peek()))
					}
					if o.OnRemove != nil {
						o.OnRemove(id)
					}
				}
			}).Style(partStyle(t, ComponentFileUpload, ItemTrailingSlot, b.slots, func() (look, s.Attr) { return look{}, s.NoShrink(true) }))
			bind(action)
		})
	})
	return row
}
func uploadStatusLabel(locale string, status UploadStatus) string {
	key := "uploadReady"
	switch status {
	case UploadRunning:
		key = "uploadRunning"
	case UploadDone:
		key = "uploadDone"
	case UploadFailed:
		key = "uploadFailed"
	case UploadCanceled:
		key = "uploadCanceled"
	case UploadRejected:
		key = "uploadRejected"
	}
	return componentMessages().Format(locale, key, nil)
}
