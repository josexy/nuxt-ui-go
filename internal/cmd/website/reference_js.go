//go:build js && wasm

package main

import (
	"encoding/json"
	"errors"
	"syscall/js"

	site "github.com/josexy/nuxt-ui-go/internal/website"
)

// Fetch only the active component's bilingual reference. Release both
// callbacks also on network failure or cancellation.
func fetchReference(path string, done func([]site.Entry, error)) func() {
	g := js.Global()
	controller := g.Get("AbortController").New()
	var read, finish js.Func
	read = js.FuncOf(func(_ js.Value, args []js.Value) any {
		if !args[0].Get("ok").Bool() {
			return nil
		}
		return args[0].Call("text")
	})
	finish = js.FuncOf(func(_ js.Value, args []js.Value) any {
		defer read.Release()
		defer finish.Release()
		if controller.Get("signal").Get("aborted").Bool() {
			return nil
		}
		if args[0].Type() != js.TypeString {
			done(nil, errors.New("reference unavailable"))
			return nil
		}
		var entries []site.Entry
		err := json.Unmarshal([]byte(args[0].String()), &entries)
		done(entries, err)
		return nil
	})
	g.Call("fetch", path, map[string]any{"signal": controller.Get("signal")}).Call("then", read).Call("then", finish, finish)
	return func() { controller.Call("abort") }
}
