package website

import (
	"strings"
	"testing"

	"github.com/josexy/nuxt-ui-go/internal/showcase"
)

func TestRoutes(t *testing.T) {
	c := NewCatalog()
	if len(c.Index) != len(showcase.Catalog()) {
		t.Fatal("incomplete catalog")
	}
	for _, prefix := range []string{"/", "/nuxt-ui-go/"} {
		for _, lang := range Languages {
			for _, d := range append([]showcase.Demo{{}}, c.Demos...) {
				for _, key := range append([]string{""}, Sections...) {
					if d.ID == "" && key != "" {
						continue
					}
					r := Route{Lang: lang, ID: d.ID, Section: key}
					path := r.URL(prefix)
					if strings.Count(path, "nuxt-ui-go") > 1 || r.OtherLanguage().OtherLanguage() != r {
						t.Fatal(path)
					}
					noSlash := strings.TrimSuffix(r.Path(prefix), "/") + strings.TrimPrefix(path, r.Path(prefix))
					withQuery := strings.Replace(path, r.Path(prefix), r.Path(prefix)+"?ref=example", 1)
					for _, p := range []string{path, noSlash, withQuery} {
						got, ok := c.Parse(prefix, p)
						if !ok || got != r {
							t.Fatalf("%q got %+v %v, want %+v", p, got, ok, r)
						}
					}
				}
			}
		}
	}
	for _, p := range []string{"/site-mirror/components/input", "/site/components/unknown", "/site/not-found", "/site/components/table/sub/", "/site/components%2Fbutton", "https://example.org/site/", "/site/site/"} {
		if got, ok := c.Parse("/site/", p); ok {
			t.Error("bad route", p, got)
		}
	}
	if r, ok := c.Parse("/", "/en/components/tree?arg=secret#missing"); !ok || r.URL("/") != "/en/components/tree/" {
		t.Error(r, ok)
	}
}

func TestBasePath(t *testing.T) {
	for _, p := range []string{"/", "/test/", "NuxtUI-Go", "org/repo/", ""} {
		got, err := BasePath(p)
		if err != nil || got != "/"+strings.Trim(p, "/")+"/" && got != "/" {
			t.Error(p, got, err)
		}
	}
	for _, p := range []string{"//host/path", "a//b", "/../", "./sub", "/%2e%2e", "C:/dir", "/dir#api", "/dir?x"} {
		if _, err := BasePath(p); err == nil {
			t.Errorf("accepted %q", p)
		}
	}
}
