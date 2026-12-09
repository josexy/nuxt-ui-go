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

//go:embed locales/en.json locales/zh-Hans.json
var localeFiles embed.FS

// A library catalog follows the application's locale without changing its
// supported languages. Applications can override entries with nuxtui.<key>.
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

// SupportedLocales returns the bundled component languages, English first.
// An app without its own catalogs can declare these with
// mygo.App.SetLanguages(SupportedLocales()...) and switch all its windows with
// mygo.App.SetLocale("zh-Hans"), SetLocale("en"), or SetLocale("") for the system.
// Applications with catalogs declare their own languages instead.
func SupportedLocales() []string { return componentMessages().Languages() }

// bundledMessages are the library's own messages, without application overrides.
var bundledMessages = sync.OnceValue(func() *i18n.Catalog {
	files, err := fs.Sub(localeFiles, "locales")
	if err != nil {
		panic(err)
	}
	catalog, err := i18n.NewCatalog(files, "en")
	if err != nil {
		panic(err)
	}
	return catalog
})

// The lookups below return a function saying a message in the window's
// language, for a binding: it reads the language, so the binding says the
// message again when the language changes, without making anything anew.
// Call them while a view is made or in a handler; a message read in a view's
// body would be said once.

// message says key.
func message(key string) func() string {
	c := ui.Current()
	return func() string { return componentMessages().Format(c.Locale(), key, nil) }
}

// formatMessage says key with the arguments args gives, which may follow
// signals.
func formatMessage(key string, args func() map[string]any) func() string {
	c := ui.Current()
	return func() string { return componentMessages().Format(c.Locale(), key, args()) }
}

// namedMessage says key with a {name} argument, which may follow signals.
func namedMessage(key string, name func() string) func() string {
	c := ui.Current()
	return func() string {
		return strings.TrimSpace(componentMessages().Format(c.Locale(), key, map[string]any{"name": name()}))
	}
}

// emptyMessage says key, Nuxt's "noData" or "noMatch", unless the
// application overrides legacy, the key the component used before, which it
// keeps.
func emptyMessage(key, legacy string) func() string {
	c := ui.Current()
	return func() string {
		locale := c.Locale()
		if text := componentMessages().Format(locale, legacy, nil); text != bundledMessages().Format(locale, legacy, nil) {
			return text
		}
		return componentMessages().Format(locale, key, nil)
	}
}

// tabPanelName names a tab panel after its tab, as ARIA's Tabs pattern
// does, unless the application overrides "contentNamed", the "{name}
// content" name panels had before, which it keeps.
func tabPanelName(label func() string) func() string {
	c := ui.Current()
	return func() string {
		locale, name := c.Locale(), label()
		args := map[string]any{"name": name}
		bundled := strings.TrimSpace(bundledMessages().Format(locale, "contentNamed", args))
		if text := strings.TrimSpace(componentMessages().Format(locale, "contentNamed", args)); text != bundled {
			return text
		}
		return name
	}
}

// Keep the identity of built-in errors so a language change can reformat an
// already displayed error. External errors remain application-owned text.
type localizedError struct {
	key  string
	args map[string]any
}

func (e *localizedError) Error() string { return e.in(i18n.Locale()) }
func (e *localizedError) in(locale string) string {
	return componentMessages().Format(locale, e.key, e.args)
}
