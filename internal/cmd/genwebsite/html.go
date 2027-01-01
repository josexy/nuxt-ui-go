package main

import (
	"bytes"
	"fmt"
	"html/template"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/josexy/nuxt-ui-go/internal/website"
)

type document struct {
	website.Route
	Manifest           website.Manifest
	Title, Description string
	Styles, Favicon    string
	Missing            bool
}

// The WASM application renders catalog Markdown. Check the supported
// constructs and link schemes before shipping guides in the application.
func validateGuide(source string) error {
	doc := parser.Parse(source)
	for i := range doc.Len() {
		switch b := doc.Block(i); b.Kind {
		case parser.HTMLBlock:
			return fmt.Errorf("raw HTML in guide")
		case parser.Heading:
			if b.Level < 3 {
				return fmt.Errorf("guide headings must start at level 3")
			}
		}
		for _, in := range doc.Inlines(i) {
			switch in.Kind {
			case parser.HTML, parser.Image:
				return fmt.Errorf("unexpected HTML or image in guide")
			case parser.Link:
				u, err := url.Parse(in.Dest)
				if err != nil || !strings.HasPrefix(in.Dest, "#") && (u.Scheme != "https" || u.Host == "") {
					return fmt.Errorf("unsupported link %q in guide", in.Dest)
				}
			}
		}
	}
	return nil
}

func renderSite(root, out string, m website.Manifest, pages []page) error {
	assets := filepath.Join(root, "website")
	tpl, err := template.ParseFiles(filepath.Join(assets, "index.html"))
	if err != nil {
		return err
	}
	css, err := os.ReadFile(filepath.Join(assets, "site.css"))
	if err != nil {
		return err
	}
	icon, err := os.ReadFile(filepath.Join(assets, "favicon.svg"))
	if err != nil {
		return err
	}
	base := document{
		Manifest: m,
		Styles:   writeAsset(out, "site.css", css),
		Favicon:  writeAsset(out, "favicon.svg", icon),
	}
	render := func(d document) error {
		var buf bytes.Buffer
		if err := tpl.Execute(&buf, d); err != nil {
			return err
		}
		name := filepath.Join(d.Path(""), "index.html")
		if d.Missing {
			name = "404.html"
		}
		write(filepath.Join(out, name), buf.Bytes())
		return nil
	}
	for _, lang := range website.Languages {
		home := base
		home.Lang = lang
		home.Title = home.Text("overview")
		home.Description = home.Count("heroDescription", len(pages))
		if err := render(home); err != nil {
			return err
		}
		for _, p := range pages {
			basics, details := home.Guide(p.Demo)
			if basics == "" {
				return fmt.Errorf("%s %s: guide has no basic usage", p.ID, lang)
			}
			if err := validateGuide(basics + "\n\n" + details); err != nil {
				return fmt.Errorf("%s %s: %w", p.ID, lang, err)
			}
			d := home
			d.ID = p.ID
			d.Title = p.Name
			d.Description = d.Local(p.Description)
			if err := render(d); err != nil {
				return err
			}
		}
	}
	missing := base
	missing.Lang = website.Chinese
	missing.Missing = true
	missing.Title = missing.Text("notFound")
	missing.Description = missing.Title
	return render(missing)
}
