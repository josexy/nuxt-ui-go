package nui_test

import (
	"fmt"
	"runtime"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func limitedEditor(th nui.Theme, value *ui.Signal[string], opts func() nui.InputOptions, multiline bool) {
	if multiline {
		nui.Textarea(th, value, func() nui.TextareaOptions {
			return nui.TextareaOptions{InputOptions: opts(), Rows: 2}
		}).Style(s.Width(300))
	} else {
		nui.Input(th, value, opts).Style(s.Width(300))
	}
}

func TestInputLimitCaretAndSelectedReplacement(t *testing.T) {
	for _, multiline := range []bool{false, true} {
		for _, replace := range []bool{false, true} {
			t.Run(fmt.Sprintf("multiline=%v/replace=%v", multiline, replace), func(t *testing.T) {
				value, changes := ui.NewSignal("abcd"), 0
				tt := tester(t, func() {
					limitedEditor(nui.App(nui.AppConfig{DisableAnimations: true}), value, func() nui.InputOptions {
						return nui.InputOptions{Label: "Limited", MaxLength: 4, OnChange: func(string) { changes++ }}
					}, multiline)
				}, 400, 180)
				tt.Key(0, ui.KeyTab)
				tt.Key(0, ui.KeyHome)
				tt.Key(0, ui.KeyRight)
				if replace {
					tt.Key(ui.Shift, ui.KeyRight)
					tt.Key(ui.Shift, ui.KeyRight)
					checkTextSelection(t, tt, "Limited", 1, "bc")
					tt.Type("XYZ")
					if value.Peek() != "aXYd" || changes != 1 {
						t.Fatalf("replacement: %q, changes=%d", value.Peek(), changes)
					}
					checkTextSelection(t, tt, "Limited", 3, "")
					tt.Key(0, ui.KeyBackspace)
					if value.Peek() != "aXd" || changes != 2 {
						t.Fatal("replacement moved the caret past the accepted text")
					}
				} else {
					tt.Key(0, ui.KeyRight)
					tt.Type("X")
					if value.Peek() != "abcd" || changes != 0 {
						t.Fatal("a rejected insertion changed the value or notified")
					}
					checkTextSelection(t, tt, "Limited", 2, "")
					tt.Key(0, ui.KeyBackspace)
					if value.Peek() != "acd" || changes != 1 {
						t.Fatal("a rejected insertion moved the caret")
					}
				}
				before := changes
				tt.Frame()
				tt.Frame()
				if changes != before || !tt.Focused("Limited") {
					t.Fatal("settled frames changed focus or notified")
				}
				clean(t, tt)
			})
		}
	}
}

func TestInputLimitPasteHistoryAndComposition(t *testing.T) {
	for _, multiline := range []bool{false, true} {
		for _, scenario := range []string{"paste", "rejected-history", "composition", "surrogate"} {
			t.Run(fmt.Sprintf("multiline=%v/%s", multiline, scenario), func(t *testing.T) {
				initial := map[string]string{"paste": "abcd", "composition": "a", "surrogate": "abc"}[scenario]
				value, changes := ui.NewSignal(initial), 0
				tt := tester(t, func() {
					limitedEditor(nui.App(nui.AppConfig{DisableAnimations: true}), value, func() nui.InputOptions {
						return nui.InputOptions{Label: "Limited", MaxLength: 4, OnChange: func(got string) {
							changes++
							if got != value.Peek() {
								t.Errorf("callback %q differs from accepted value %q", got, value.Peek())
							}
						}}
					}, multiline)
				}, 400, 180)
				check := func(want string, count int) {
					t.Helper()
					if value.Peek() != want || changes != count {
						t.Fatalf("value=%q changes=%d, want %q/%d", value.Peek(), changes, want, count)
					}
				}
				tt.Key(0, ui.KeyTab)
				tt.Key(0, ui.KeyEnd)
				switch scenario {
				case "paste":
					tt.Key(0, ui.KeyHome)
					tt.Key(0, ui.KeyRight)
					tt.Key(ui.Shift, ui.KeyRight)
					tt.Key(ui.Shift, ui.KeyRight)
					tt.SetClipboard("😀X")
					tt.Command("paste")
					check("a😀d", 1)
					checkTextSelection(t, tt, "Limited", 2, "")
					tt.Command("undo")
					check("abcd", 1) // Native undo/redo omit OnChange; guarded below.
					tt.Command("redo")
					check("a😀d", 1)
					tt.Key(0, ui.KeyBackspace)
					check("ad", 2)
				case "rejected-history":
					tt.Type("abcd")
					tt.Type("X")
					tt.Command("undo")
					check("", 1)
					tt.Command("redo")
					check("abcd", 1)
				case "composition":
					tt.Compose("😀XY", 4)
					check("a", 0)
					tt.Type("😀XY")
					check("a😀X", 1)
				case "surrogate":
					tt.Type("😀")
					check("abc", 0)
					tt.Type("中")
					check("abc中", 1)
				}
				clean(t, tt)
			})
		}
	}
}

// Native undo and redo restore the value without OnChange. When this changes,
// revisit docs/compatibility.md, docs/inputs.md, docs/migration.md and the
// bilingual Input/Textarea catalog notes, plus the native-text-editing spec.
func TestInputUndoRedoNativeLimitation(t *testing.T) {
	for _, multiline := range []bool{false, true} {
		for _, dark := range []bool{false, true} {
			for _, keyboard := range []bool{false, true} {
				t.Run(fmt.Sprintf("multiline=%v/dark=%v/keyboard=%v", multiline, dark, keyboard), func(t *testing.T) {
					value, changes, clears := ui.NewSignal(""), 0, 0
					tt := tester(t, func() {
						mode := nui.LightMode
						if dark {
							mode = nui.DarkMode
						}
						limitedEditor(nui.App(nui.AppConfig{Mode: mode, DisableAnimations: true}), value, func() nui.InputOptions {
							return nui.InputOptions{Label: "Limited", Clearable: true, ClearLabel: "Clear limited",
								OnChange: func(string) { changes++ }, OnClear: func() { clears++ }}
						}, multiline)
					}, 400, 180)
					history := func(redo bool) {
						if !keyboard {
							command := "undo"
							if redo {
								command = "redo"
							}
							tt.Command(command)
							return
						}
						mods, key := ui.Ctrl, ui.KeyZ
						if runtime.GOOS == "darwin" {
							mods = ui.Cmd
							if redo {
								mods |= ui.Shift
							}
						} else if redo {
							key = ui.KeyY
						}
						tt.Key(mods, key)
					}
					check := func(want string, count int) {
						t.Helper()
						if value.Peek() != want || changes != count || !tt.Focused("Limited") {
							t.Fatalf("value=%q changes=%d focused=%v; want %q/%d; revisit native undo/redo documentation if notifications changed", value.Peek(), changes, tt.Focused("Limited"), want, count)
						}
					}
					tt.Key(0, ui.KeyTab)
					tt.Type("abc")
					check("abc", 1)
					history(false)
					check("", 1)
					history(true)
					check("abc", 1)
					tt.Key(0, ui.KeyBackspace)
					check("ab", 2)
					click(t, tt, "Clear limited")
					check("", 3)
					history(false)
					check("ab", 3)
					history(true)
					check("", 3)
					value.Set("from app")
					tt.Frame()
					check("from app", 3)
					if clears != 1 {
						t.Fatal("history replay invoked the clear callback")
					}
					clean(t, tt)
				})
			}
		}
	}
}

func TestInputLimitExternalValuesAndConfiguration(t *testing.T) {
	for _, multiline := range []bool{false, true} {
		t.Run(fmt.Sprint(multiline), func(t *testing.T) {
			value, limit, changes := ui.NewSignal("abcd"), ui.NewSignal(4), 0
			tt := tester(t, func() {
				limitedEditor(nui.App(nui.AppConfig{DisableAnimations: true}), value, func() nui.InputOptions {
					return nui.InputOptions{Label: "Limited", MaxLength: limit.Get(), OnChange: func(string) { changes++ }}
				}, multiline)
			}, 400, 180)
			tt.Key(0, ui.KeyTab)
			value.Set("abcdef")
			tt.Frame()
			if value.Peek() != "abcdef" || changes != 0 {
				t.Fatal("an external oversized value was truncated or notified")
			}
			tt.Key(0, ui.KeyEnd)
			tt.Type("X")
			tt.Key(0, ui.KeyBackspace)
			if value.Peek() != "abcde" || changes != 1 {
				t.Fatal("editing an oversized value did not preserve the rejected caret")
			}
			limit.Set(2)
			tt.SetDark(true)
			tt.SetLocale("zh-Hans")
			tt.Frame()
			if value.Peek() != "abcde" || changes != 1 || !tt.Focused("Limited") {
				t.Fatal("a theme or limit update reset the editor")
			}
			tt.Key(0, ui.KeyBackspace)
			if value.Peek() != "abcd" || changes != 2 {
				t.Fatal("a limit update lost the caret")
			}
			for _, unlimited := range []int{0, -1} {
				limit.Set(unlimited)
				tt.Frame()
				before := value.Peek()
				tt.Type("😀")
				if value.Peek() != before+"😀" {
					t.Fatalf("limit %d was not unlimited", unlimited)
				}
			}
			clean(t, tt)
		})
	}
}

func TestInputLimitDisabledClearAndRemount(t *testing.T) {
	for _, multiline := range []bool{false, true} {
		for _, mode := range []string{"read-only", "disabled", "inherited-disabled"} {
			t.Run(fmt.Sprintf("multiline=%v/%s", multiline, mode), func(t *testing.T) {
				value, shown, locked := ui.NewSignal("a"), ui.NewSignal(true), ui.NewSignal(false)
				changes, clears := 0, 0
				tt := tester(t, func() {
					th := nui.App(nui.AppConfig{DisableAnimations: true})
					ui.Column().Disabled(func() bool { return locked.Get() && mode == "inherited-disabled" }).Children(func() {
						ui.Show(shown.Get, func() {
							limitedEditor(th, value, func() nui.InputOptions {
								return nui.InputOptions{Label: "Limited", MaxLength: 2, Clearable: true, ClearLabel: "Clear limited",
									ReadOnly: locked.Get() && mode == "read-only", Disabled: locked.Get() && mode == "disabled",
									OnChange: func(string) { changes++ }, OnClear: func() { clears++ }}
							}, multiline)
						})
					})
				}, 400, 180)
				tt.Key(0, ui.KeyTab)
				tt.Key(0, ui.KeyEnd)
				locked.Set(true)
				tt.Frame()
				tt.Type("b")
				tt.SetClipboard("c")
				tt.Command("paste")
				tt.Key(0, ui.KeyBackspace)
				if value.Peek() != "a" || changes != 0 || clears != 0 {
					t.Fatal("a locked editor accepted an edit")
				}
				shown.Set(false)
				tt.Frame()
				shown.Set(true)
				locked.Set(false)
				tt.Frame()
				if err := tt.Focus("Limited"); err != nil {
					t.Fatal(err)
				}
				if value.Peek() != "a" || changes != 0 {
					t.Fatal("remount changed the bound value or notified")
				}
				click(t, tt, "Clear limited")
				if value.Peek() != "" || changes != 1 || clears != 1 || !tt.Focused("Limited") {
					t.Fatal("clear did not notify once and keep editor focus")
				}
				tt.Type("😀")
				tt.Type("x")
				if value.Peek() != "😀" || changes != 2 || clears != 1 {
					t.Fatal("the remounted editor lost its limit or callback contract")
				}
				clean(t, tt)
			})
		}
	}
}
