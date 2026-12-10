package nui

import (
	"embed"
	"io/fs"
	"strings"
	"sync"

	"github.com/egoist/mygo/i18n"
	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/egoist/mygo/ui"
)

// The pilot keeps a copy of ui/locales: go:embed cannot reach the parent
// package's files.
//
//go:embed locales/en.json locales/zh-Hans.json
var localeFiles embed.FS

var componentMessages = sync.OnceValue(func() *i18n.Catalog {
	files, err := fs.Sub(localeFiles, "locales")
	if err != nil {
		panic(err)
	}
	catalog, err := i18n.NewLibraryCatalog(files, "en", "nuxtui")
	if err != nil {
		panic(err)
	}
	return catalog
})

// message is a binding's function saying key in the window's language: it
// reads the language, so a binding given it says the message again as the
// language changes, without making the view anew.
func message(key string) func() string {
	c := ui.Current()
	return func() string { return componentMessages().Format(c.Locale(), key, nil) }
}

// namedMessage is message with a {name} argument that may follow a signal.
func namedMessage(key string, name func() string) func() string {
	c := ui.Current()
	return func() string {
		return strings.TrimSpace(componentMessages().Format(c.Locale(), key, map[string]any{"name": name()}))
	}
}
