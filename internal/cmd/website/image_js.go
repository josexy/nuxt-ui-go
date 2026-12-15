//go:build js && wasm

package main

import (
	"syscall/js"

	"github.com/josexy/nuxt-ui-go/internal/showcase"
)

func pickImage(done func(data, problem string)) func() {
	g := js.Global()
	input := g.Get("document").Call("createElement", "input")
	input.Set("type", "file")
	input.Set("hidden", true)
	g.Get("document").Get("body").Call("appendChild", input)
	input.Set("accept", "image/jpeg,image/png,image/gif")
	reader := g.Get("FileReader").New()
	var handle js.Func
	closed := false
	release := func() {
		if closed {
			return
		}
		closed = true
		input.Call("remove")
		input.Set("onchange", nil)
		input.Set("oncancel", nil)
		reader.Set("onload", nil)
		reader.Set("onerror", nil)
		if reader.Get("readyState").Int() == 1 {
			reader.Call("abort")
		}
		handle.Release()
	}
	handle = js.FuncOf(func(_ js.Value, args []js.Value) any {
		var data, problem string
		switch args[0].Get("type").String() {
		case "change":
			files := input.Get("files")
			if files.Length() > 0 {
				file := files.Index(0)
				if file.Get("size").Float() > showcase.MaxImageBytes {
					problem = "imageSize"
				} else {
					reader.Call("readAsDataURL", file)
					return nil
				}
			}
		case "load":
			data = reader.Get("result").String()
		case "error":
			problem = "imageError"
		}
		release()
		done(data, problem)
		return nil
	})
	input.Set("onchange", handle)
	input.Set("oncancel", handle)
	reader.Set("onload", handle)
	reader.Set("onerror", handle)
	input.Call("click")
	return release
}
