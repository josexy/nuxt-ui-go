package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/josexy/nuxt-ui-go/internal/website"
)

func TestApplicationEntries(t *testing.T) {
	output := t.TempDir()
	pages := collectPages("../../..")
	m := references(output, "/nuxt-ui-go/", "test", pages)
	if err := renderSite("../../..", output, m, pages); err != nil {
		t.Fatal(err)
	}
	icon, err := os.ReadFile("../../../website/favicon.svg")
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(icon)
	name := fmt.Sprintf("favicon.%x.svg", sum[:8])
	if data, err := os.ReadFile(filepath.Join(output, name)); err != nil || !bytes.Equal(data, icon) {
		t.Fatalf("missing or incorrect %s: %v", name, err)
	}
	iconLink := `<link rel="icon" type="image/svg+xml" sizes="any" href="` + m.Base + name + `">`
	load := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(output, name))
		if err != nil {
			t.Fatal(err)
		}
		doc := string(data)
		if strings.Contains(doc, "ZgotmplZ") {
			t.Fatal(name, "unsafe template output")
		}
		if strings.Count(doc, iconLink) != 1 {
			t.Fatal(name, "expected one favicon under the deployment base")
		}
		return doc
	}
	missing := load("404.html")
	if !strings.Contains(missing, "404") || strings.Contains(missing, `id="boot"`) {
		t.Fatal("expected a standalone error page")
	}
	for _, lang := range website.Languages {
		route := website.Route{Lang: lang}
		if !strings.Contains(missing, `href="`+route.Path(m.Base)+`"`) {
			t.Fatal("missing overview link", lang)
		}
		check := func(r website.Route, title, description string) {
			t.Helper()
			doc := load(r.Path("") + "index.html")
			unescaped := html.UnescapeString(doc)
			for _, want := range []string{
				`<html lang="` + lang + `">`, "<title>" + title + " · NuxtUI Go</title>", description,
				`id="mygo"`, `id="site-data"`, `<template id="boot"></template>`,
				`id="retry" href="` + r.Path(m.Base) + `"`,
				r.Text("boot"), r.Text("bootFailed"), r.Text("stopped"), r.Text("noScript"),
				r.Text("retry"), r.Text("skipToContent"),
			} {
				if !strings.Contains(unescaped, want) {
					t.Fatalf("%s missing %q", r.Path(""), want)
				}
			}
			for _, extra := range []string{"<article", "<nav", "<table", "<pre", "<code", "<details", "<dl", "?view=", website.Install} {
				if strings.Contains(doc, extra) {
					t.Fatalf("%s contains unexpected static content %q", r.Path(""), extra)
				}
			}
		}
		check(route, route.Text("overview"), route.Count("heroDescription", len(pages)))
		for _, p := range pages {
			check(route.Page(p.ID), p.Name, route.Local(p.Description))
		}
	}
}

func TestGuideMarkup(t *testing.T) {
	for _, s := range []string{"<script>alert(1)</script>", "inline <em>raw</em>", "[link](javascript:alert)", "![image](https://example.com/1)", "# Duplicate page title"} {
		if err := validateGuide(s); err == nil {
			t.Errorf("unexpected markup allowed in %q", s)
		}
	}
	if err := validateGuide("Use `<script>`"); err != nil {
		t.Fatal(err)
	}
}

func TestEntryEscapesMetadata(t *testing.T) {
	pages := collectPages("../../..")[:1]
	const input = `"><script>alert('unsafe')</script>`
	pages[0].Description.ZH = input
	dir := t.TempDir()
	if err := renderSite("../../..", dir, website.Manifest{Base: "/"}, pages); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "components", pages[0].ID, "index.html"))
	if err != nil || strings.Contains(string(b), input) || !strings.Contains(html.UnescapeString(string(b)), input) {
		t.Fatal("incorrect metadata escaping", err)
	}
}
