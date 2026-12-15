package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/josexy/nuxt-ui-go/internal/website"
)

const entryAssets = 5 // favicon, stylesheet, loader, Go runtime and WASM binary

var resource = regexp.MustCompile(`(?:src|href|data-wasm|data-runtime)="([^"]+\.(?:css|js|svg|wasm))"`)

// Check the finished HTML, including the loader tag injected after the Go
// compiler returns. A single release must use one matching runtime pair.
func checkBundle(dir, base string) error {
	assets := map[string]bool{}
	catalog := website.NewCatalog()
	for _, lang := range website.Languages {
		for i := -1; i < len(catalog.Demos); i++ {
			route := website.Route{Lang: lang}
			if i >= 0 {
				route.ID = catalog.Demos[i].ID
			}
			file := filepath.Join(dir, route.Path(""), "index.html")
			data, err := os.ReadFile(file)
			if err != nil {
				return err
			}
			links := resource.FindAllSubmatch(data, -1)
			if len(links) != entryAssets || bytes.Contains(data, []byte(`<template id="boot"`)) || bytes.Contains(data, []byte("<iframe")) {
				return fmt.Errorf("bad application entry %s", file)
			}
			for _, match := range links {
				name, ok := strings.CutPrefix(string(match[1]), base)
				if !ok || !hashed.MatchString(name) || !filepath.IsLocal(name) {
					return fmt.Errorf("unexpected asset %s", match[1])
				}
				if assets[name] {
					continue
				}
				asset, err := os.ReadFile(filepath.Join(dir, name))
				if err != nil {
					return err
				}
				hash := sha256.Sum256(asset)
				if !strings.Contains(name, fmt.Sprintf(".%x.", hash[:8])) {
					return fmt.Errorf("stale asset %s", name)
				}
				assets[name] = true
			}
		}
	}
	if len(assets) != entryAssets {
		return fmt.Errorf("inconsistent application assets")
	}
	return nil
}
