package app

import (
	"strings"
	"time"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/syntax"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func (a *App) codePanel(t nui.Theme, p *page) {
	code := func() string {
		if p.tab.Get() == "complete" {
			return p.program.Get().source
		}
		return p.program.Get().snippet
	}
	copyCode := a.clipboard(code, p.canCopy)
	ui.Column().Role(ui.RoleTabPanel).Label(func() string {
		if p.tab.Get() == "complete" {
			return a.text("complete")
		}
		return a.text("code")
	}).Style(s.MinWidth(0), s.Gap(8)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(12), s.MinWidth(0)).Children(func() {
			note(t, func() string {
				switch {
				case p.pending.Get():
					return a.text("codePending")
				case !p.canCopy():
					return a.text("defaultCode")
				case p.tab.Get() == "complete":
					return a.text("codeHint")
				}
				return ""
			}).Style(s.Grow(1), s.FontSize(13))
			copyCode.button(t, a)
		})
		copyCode.failure(t, a)
		codeBlock(t, a.label("code"), code, 420)
	})
}

type clipboardAction struct {
	enabled func() bool
	status  *ui.Signal[string]
	copy    func()
}

func (a *App) clipboard(text func() string, allowed func() bool) clipboardAction {
	c := ui.Current()
	if allowed == nil {
		allowed = func() bool { return true }
	}
	status := ui.NewSignal("")
	var ticket uint64
	var cancel func()
	clear := func() {
		ticket++
		if cancel != nil {
			cancel()
			cancel = nil
		}
	}
	ui.OnCleanup(clear)
	// Discard feedback for an older tab, edit or page.
	ui.Watch(func() string {
		if !allowed() {
			return ""
		}
		return a.Route.Get().Lang + "\n" + text()
	}, func(_, _ string) { clear(); status.Set("") })
	return clipboardAction{allowed, status, func() {
		if !ui.Untrack(allowed) {
			return
		}
		clear()
		current := ticket
		status.Set("")
		c.WriteClipboardThen(ui.Untrack(text), func(err error) {
			if current != ticket {
				return
			}
			msg := "copied"
			if err != nil {
				msg = "copyFailed"
			} else {
				cancel = c.After(2*time.Second, func() {
					if current == ticket {
						status.Set("")
					}
				})
			}
			status.Set(msg)
			if a.Host.Announce != nil {
				a.Host.Announce(a.Route.Peek().Text(msg))
			}
		})
	}}
}
func (b clipboardAction) button(t nui.Theme, a *App) {
	nui.Button(t, func() string {
		if b.status.Get() == "copied" {
			return a.text("copied")
		}
		return a.text("copy")
	}, func() nui.ButtonOptions {
		icon := lucide.Copy()
		if b.status.Get() == "copied" {
			icon = lucide.Check()
		}
		return nui.ButtonOptions{Disabled: !b.enabled(), Leading: icon, Variant: nui.Outline, Size: nui.SM}
	}).Style(s.NoShrink(true)).OnClick(b.copy)
}
func (b clipboardAction) failure(t nui.Theme, a *App) {
	ui.Show(func() bool { return b.status.Get() == "copyFailed" }, func() {
		ui.Text(a.label("copyFailed")).Role(ui.RoleAlert).Style(s.MinWidth(0), t.Style(func(v nui.Tokens) s.Attr { return s.TextColor(v.Error) }))
	})
}

func panel(t nui.Theme) s.Attr {
	return t.Style(func(v nui.Tokens) s.Attr { return s.Of(s.Background(v.MutedBackground), s.Radius(9)) })
}
func codeBlock(t nui.Theme, label, code func() string, height float32) {
	scroll := ui.NewScrollState()
	ui.ScrollView().TrackScroll(scroll).Focusable().Label(label).FocusRing(true).OnKey(scrollKeys(scroll)).
		Style(panel(t), s.MinWidth(0), s.MaxHeight(height), s.Overflow(s.ScrollBoth), s.NoShrink(true)).Children(func() {
		ui.Spans(func() []ui.Span {
			text := strings.TrimRight(code(), "\n")
			lang := syntax.LanguageNamed("go")
			if lang == nil {
				return []ui.Span{{Text: text}}
			}
			return highlight(text, lang.Tokenizer, t.Get())
		}).Style(s.Font(nui.Light().MonoFont), s.FontSize(13), s.LineHeight(1.5), s.Padding(15), s.NoWrap(true), s.NoShrink(true)).Selectable()
	})
}
func scrollKeys(scroll *ui.ScrollState) func(ui.KeyEvent) bool {
	return func(k ui.KeyEvent) bool {
		x, y := ui.Untrack(scroll.X), ui.Untrack(scroll.Y)
		switch k.Key {
		case ui.KeyLeft:
			x -= 48
		case ui.KeyRight:
			x += 48
		case ui.KeyUp:
			y -= 36
		case ui.KeyDown:
			y += 36
		default:
			return false
		}
		scroll.ScrollTo(x, y)
		return true
	}
}

func highlight(code string, lexer syntax.Tokenizer, tk nui.Tokens) []ui.Span {
	plain := []ui.Span{{Text: code}}
	if lexer == nil || len(code) > 128<<10 {
		return plain
	}
	shade := 700
	if tk.Dark {
		shade = 300
	}
	colors := map[syntax.TokenKind]s.Color{
		syntax.TokenKeyword:  nui.VioletPalette().Shade(shade),
		syntax.TokenFunction: nui.BluePalette().Shade(shade),
		syntax.TokenNumber:   nui.OrangePalette().Shade(shade),
		syntax.TokenString:   tk.Primary, syntax.TokenComment: tk.Muted,
		syntax.TokenType: nui.TealPalette().Shade(shade),
	}
	var out []ui.Span
	var state uint64
	var tokens []syntax.Token
	for part := range strings.SplitAfterSeq(code, "\n") {
		line := strings.TrimSuffix(part, "\n")
		tokens, state = lexer.Tokenize(line, state, tokens[:0])
		start := 0
		for _, token := range tokens {
			if token.End < start || token.End > len(line) || (token.End < len(line) && !utf8.RuneStart(line[token.End])) {
				return plain
			}
			span := ui.Span{Text: line[start:token.End]}
			if color, ok := colors[token.Kind]; ok {
				span.Style = s.TextColor(color)
			}
			out = append(out, span)
			start = token.End
		}
		if start < len(part) {
			out = append(out, ui.Span{Text: part[start:]})
		}
	}
	return out
}
