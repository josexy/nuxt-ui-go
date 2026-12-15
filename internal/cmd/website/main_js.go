//go:build js && wasm

// Website runs the NuxtUI Go component site in one MyGo browser window.
package main

import (
	"encoding/json"
	"log"
	"strings"
	"syscall/js"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/internal/website"
	"github.com/josexy/nuxt-ui-go/internal/website/app"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func main() {
	doc := js.Global().Get("document")
	var manifest website.Manifest
	if err := json.Unmarshal([]byte(doc.Call("getElementById", "site-data").Get("textContent").String()), &manifest); err != nil {
		log.Fatal(err)
	}
	catalog := website.NewCatalog()
	loc := js.Global().Get("location")
	r, ok := catalog.Parse(manifest.Base, loc.Get("pathname").String()+loc.Get("hash").String())
	if !ok {
		return
	}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale(r.Lang)
		root := doc.Get("documentElement")
		inputName := func(name string) {
			input := doc.Call("querySelector", "#mygo textarea")
			if input.Truthy() {
				if name == "" {
					name = doc.Get("title").String()
				}
				input.Call("setAttribute", "aria-label", name)
			}
		}
		mac := strings.HasPrefix(js.Global().Get("navigator").Get("platform").String(), "Mac")
		shortcut := "Ctrl K"
		if mac {
			shortcut = "⌘ K"
		}
		model := app.New(catalog, manifest, r, root.Get("dataset").Get("mygoTheme").String(), app.Host{
			PickImage: pickImage, InputName: inputName, Shortcut: shortcut, LoadAPI: fetchReference,
			Push: func(next website.Route) {
				js.Global().Get("history").Call("pushState", nil, "", next.URL(manifest.Base))
			},
			Present: func(next website.Route, title, desc string) {
				doc.Set("title", title)
				current := next.Text("currentPage") + " · " + title
				doc.Call("getElementById", "current").Set("textContent", current)
				doc.Call("getElementById", "announce").Set("textContent", current)
				inputName("")
				doc.Call("querySelector", "meta[name=description]").Set("content", desc)
				root.Set("lang", next.Lang)
				mygo.App.SetLocale(next.Lang)
				doc.Call("getElementById", "startup").Get("dataset").Set("stopped", next.Text("stopped"))
				doc.Call("getElementById", "retry").Set("textContent", next.Text("retry"))
				doc.Call("getElementById", "skip").Set("textContent", next.Text("skipToContent"))
			},
			Appearance: func(mode string) {
				doc.Call("dispatchEvent", js.Global().Get("CustomEvent").New("site-mode", map[string]any{"detail": mode}))
			},
			Open:     func(url string) { js.Global().Call("open", url, "_blank", "noopener") },
			Announce: func(text string) { doc.Call("getElementById", "announce").Set("textContent", text) },
		})
		w := mygo.NewWindow(mygo.WindowOptions{Title: doc.Get("title").String(), Hidden: true, Content: ui.View(model.View)})
		model.SetWindow(w)
		restore := js.FuncOf(func(_ js.Value, _ []js.Value) any {
			next, ok := catalog.Parse(manifest.Base, loc.Get("pathname").String()+loc.Get("hash").String())
			if !ok {
				loc.Call("reload")
				return nil
			}
			w.Update(func() { model.Restore(next) })
			return nil
		})
		js.Global().Call("addEventListener", "popstate", restore)
		js.Global().Call("addEventListener", "hashchange", restore)
		w.OnClosed(func() {
			js.Global().Call("removeEventListener", "popstate", restore)
			js.Global().Call("removeEventListener", "hashchange", restore)
			restore.Release()
		})
		w.OnReadyToShow(func() {
			bindKeyboard(doc, w, model, mac)
			inputName("")
			doc.Call("dispatchEvent", js.Global().Get("Event").New("site-ready"))
		})
		// The web backend skips frames while the window is hidden. Keep
		// #mygo concealed in CSS until it draws, without stealing focus.
		w.ShowInactive()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// Once the window has focus MyGo owns keyboard dispatch and modal scopes.
// Before that, forward just the site shortcut to the same dispatcher.
func bindKeyboard(doc js.Value, w *mygo.Window, model *app.App, mac bool) {
	input := doc.Call("querySelector", "#mygo textarea")
	input.Set("tabIndex", 0)
	skip := doc.Call("getElementById", "skip")
	ready := func() bool { return doc.Get("documentElement").Get("dataset").Get("site").String() == "ready" }
	activate := js.FuncOf(func(_ js.Value, args []js.Value) any {
		if ready() {
			args[0].Call("preventDefault")
			input.Call("focus")
			w.Update(model.Skip)
		}
		return nil
	})
	composing := false
	composition := js.FuncOf(func(_ js.Value, args []js.Value) any {
		composing = args[0].Get("type").String() == "compositionstart"
		return nil
	})
	key := js.FuncOf(func(_ js.Value, args []js.Value) any {
		e := args[0]
		if !ready() || e.Get("code").String() != "KeyK" || e.Get("ctrlKey").Bool() == mac || e.Get("metaKey").Bool() != mac || e.Get("altKey").Bool() || e.Get("shiftKey").Bool() {
			return nil
		}
		if composing || e.Get("isComposing").Bool() || e.Get("keyCode").Int() == 229 || e.Get("repeat").Bool() {
			e.Call("stopPropagation")
			return nil
		}
		if !input.Equal(e.Get("target")) {
			e.Call("preventDefault")
			input.Call("focus")
			input.Call("dispatchEvent", js.Global().Get("KeyboardEvent").New("keydown", e))
		}
		return nil
	})
	skip.Call("addEventListener", "click", activate)
	input.Call("addEventListener", "compositionstart", composition)
	input.Call("addEventListener", "compositionend", composition)
	doc.Call("addEventListener", "keydown", key, true)
	w.OnClosed(func() {
		skip.Call("removeEventListener", "click", activate)
		input.Call("removeEventListener", "compositionstart", composition)
		input.Call("removeEventListener", "compositionend", composition)
		doc.Call("removeEventListener", "keydown", key, true)
		activate.Release()
		composition.Release()
		key.Release()
	})
}
