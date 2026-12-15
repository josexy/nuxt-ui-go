// Package website provides the bilingual component site, including the URL
// and catalog conventions shared by the HTML entry points and the WASM app.
package website

import (
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/josexy/nuxt-ui-go/internal/showcase"
	"github.com/josexy/nuxt-ui-go/internal/showcaseui"
)

const (
	Chinese    = "zh-Hans"
	English    = "en"
	Repository = "https://github.com/josexy/nuxt-ui-go"
	Install    = "go get github.com/josexy/nuxt-ui-go/ui"
)

var Sections = []string{"preview", "parameters", "code", "usage", "api"}
var Languages = []string{Chinese, English}

type Route struct {
	Lang    string
	ID      string // empty on the overview
	Section string
}

func (r Route) OtherLanguage() Route {
	if r.Lang == English {
		r.Lang = Chinese
	} else {
		r.Lang = English
	}
	return r
}
func (r Route) Page(id string) Route    { r.ID = id; r.Section = ""; return r }
func (r Route) At(section string) Route { r.Section = section; return r }

// Path excludes query and fragment and always names a static directory.
func (r Route) Path(base string) string {
	if r.Lang == English {
		base += "en/"
	}
	if r.ID != "" {
		base += "components/" + r.ID + "/"
	}
	return base
}
func (r Route) URL(base string) string {
	u := url.URL{Path: r.Path(base), Fragment: r.Section}
	return u.String()
}

var segmentPattern = regexp.MustCompile(`^[[:alnum:]_.-]+$`)

func BasePath(raw string) (string, error) {
	if raw == "" || raw == "/" {
		return "/", nil
	}
	for _, part := range strings.Split(strings.TrimSuffix(strings.TrimPrefix(raw, "/"), "/"), "/") {
		if !segmentPattern.MatchString(part) || part == "." || part == ".." {
			return "", fmt.Errorf("invalid website base path %q", raw)
		}
	}
	return "/" + strings.Trim(raw, "/") + "/", nil
}

type Catalog struct {
	Demos []showcase.Demo
	Index map[string]int
}

func NewCatalog() Catalog {
	all := showcase.Catalog()
	c := Catalog{Demos: showcaseui.Ordered(all), Index: make(map[string]int, len(all))}
	if len(c.Demos) != len(all) {
		panic("website: component missing from the directory")
	}
	for i, d := range c.Demos {
		if !segmentPattern.MatchString(d.ID) || d.ID == "." || d.ID == ".." {
			panic("invalid component path " + d.ID)
		}
		c.Index[d.ID] = i
	}
	return c
}

// Parse takes a path, search and fragment relative to this origin. Ignore
// unrelated query parameters and unknown anchors, never an unknown page.
func (c Catalog) Parse(base, address string) (Route, bool) {
	r := Route{Lang: Chinese}
	u, err := url.Parse(address)
	if err != nil || u.IsAbs() || u.Host != "" || u.RawPath != "" {
		return r, false
	}
	path := strings.TrimSuffix(u.Path, "/") + "/"
	path, ok := strings.CutPrefix(path, base)
	if !ok {
		return r, false
	}
	if tail, en := strings.CutPrefix(path, "en/"); en {
		r.Lang = English
		path = tail
	}
	if path == "" {
		return r, true
	}
	id, ok := strings.CutPrefix(strings.TrimSuffix(path, "/"), "components/")
	if _, known := c.Index[id]; !known || !ok {
		return r, false
	}
	r.ID = id
	if slices.Contains(Sections, u.Fragment) {
		r.Section = u.Fragment
	}
	return r, true
}
