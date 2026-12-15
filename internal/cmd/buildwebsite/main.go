// Buildwebsite creates a self-contained static site from the repository root.
package main

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/josexy/nuxt-ui-go/internal/website"
)

const work = ".work/website"

func main() {
	log.SetFlags(0)
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func basePath() string {
	return cmp.Or(os.Getenv("WEBSITE_BASE_PATH"), os.Getenv("NUXT_APP_BASE_URL"), "/")
}

// A plain check discards its staging directory. CI can request the exact
// bundle that passed validation by providing an explicit output directory.
func outputPath(mode, requested string) (string, error) {
	if mode == "check" && requested == "" {
		return "", nil
	}
	out := cmp.Or(requested, "website/dist")
	return out, checkOutput(out)
}

func run() error {
	output := flag.String("out", "", "output directory (default website/dist, check writes only when specified)")
	base := flag.String("base", basePath(), "deployment prefix")
	addr := flag.String("addr", "127.0.0.1:4173", "local preview address")
	flag.Parse()
	mode := flag.Arg(0)
	if mode == "fmt" || mode == "check" {
		if err := formatSources(mode == "fmt"); err != nil || mode == "fmt" {
			return err
		}
	}
	if mode != "check" && mode != "build" && mode != "dev" && mode != "serve" {
		return fmt.Errorf("usage: buildwebsite [flags] build|check|dev|serve|fmt")
	}
	prefix, err := website.BasePath(*base)
	if err != nil {
		return err
	}
	out, err := outputPath(mode, *output)
	if err != nil {
		return err
	}
	if mode == "serve" {
		if _, err := os.Readlink(out); err == nil {
			return fmt.Errorf("cannot serve output link %s", out)
		}
	} else if err := build(out, prefix, mode == "check"); err != nil || mode != "dev" {
		return err
	}
	fmt.Printf("Local: http://%s%s\n", *addr, prefix)
	srv := &http.Server{Addr: *addr, Handler: serve(out, prefix), ReadHeaderTimeout: 5 * time.Second}
	return srv.ListenAndServe()
}

func goCommand(extra []string, args ...string) error {
	cmd := exec.Command("go", args...)
	cmd.Env = append(append(os.Environ(), "CGO_ENABLED=0", "GOOS=", "GOARCH="), extra...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("go %s: %w", strings.Join(args, " "), err)
	}
	return nil
}

func build(out, base string, check bool) error {
	if err := makeParent(work); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(work, "build-")
	if err != nil {
		return err
	}
	defer func() {
		// Keep a previous release if the filesystem also refused rollback.
		if _, err := os.Lstat(filepath.Join(tmp, "previous")); os.IsNotExist(err) {
			_ = os.RemoveAll(tmp)
		}
	}()
	stage := filepath.Join(tmp, "site")
	registry := []string{"run", "./internal/cmd/genshowcase"}
	pages := []string{"run", "./internal/cmd/genwebsite", "-out", stage, "-base", base}
	if check {
		registry = append(registry, "-check")
		pages = append(pages, "-check", "-programs", filepath.Join(tmp, "defaults"))
	}
	if err = goCommand(nil, registry...); err != nil {
		return err
	}
	if err = goCommand(nil, pages...); err != nil {
		return err
	}
	wasm := filepath.Join(tmp, "app.wasm")
	if err = goCommand([]string{"GOOS=js", "GOARCH=wasm"}, "build", "-buildvcs=false", "-trimpath", "-tags=mygo_noinspector", "-ldflags=-s -w", "-o", wasm, "./internal/cmd/website"); err != nil {
		return err
	}
	goroot, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return err
	}
	runtime := filepath.Join(strings.TrimSpace(string(goroot)), "lib", "wasm", "wasm_exec.js")
	if err = bundle(stage, base, wasm, runtime); err != nil {
		return err
	}
	if err = checkBundle(stage, base); err != nil {
		return err
	}
	if check {
		if err = goCommand(nil, "test", "./internal/website/...", "./internal/showcaseui", "./internal/cmd/genwebsite", "./internal/cmd/buildwebsite"); err != nil {
			return err
		}
		if err = checkPrograms(tmp); err != nil {
			return err
		}
	}
	if out == "" {
		return nil
	}
	if err = install(stage, out); err != nil {
		return err
	}
	fmt.Printf("Static website: %s (base %s)\n", out, base)
	return nil
}

func asset(dir, path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	ext := filepath.Ext(path)
	digest := sha256.Sum256(data)
	name := fmt.Sprintf("%s.%x%s", strings.TrimSuffix(filepath.Base(path), ext), digest[:8], ext)
	fmt.Printf("%s  %d bytes\n", name, len(data))
	return name, os.WriteFile(filepath.Join(dir, name), data, 0644)
}

func bundle(dir, base, wasm, runtime string) error {
	binary, err := asset(dir, wasm)
	if err != nil {
		return err
	}
	support, err := asset(dir, runtime)
	if err != nil {
		return err
	}
	loader, err := asset(dir, "website/loader.js")
	if err != nil {
		return err
	}
	tag := fmt.Sprintf(`<script defer src="%s%s" data-runtime="%s%s" data-wasm="%s%s" onerror="document.documentElement.dataset.site='error'"></script>`, base, loader, base, support, base, binary)
	return filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.Name() != "index.html" {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		marker := []byte(`<template id="boot"></template>`)
		if bytes.Count(data, marker) != 1 {
			return fmt.Errorf("missing application slot in %s", path)
		}
		return os.WriteFile(path, bytes.Replace(data, marker, []byte(tag), 1), 0644)
	})
}

// Antivirus and search indexers may briefly hold a freshly written asset open.
func moveSite(from, to string) error {
	for attempt := 0; ; attempt++ {
		err := os.Rename(from, to)
		if err == nil || !os.IsPermission(err) || attempt == 8 {
			return err
		}
		time.Sleep(100 * time.Millisecond)
	}
}

var types = map[string]string{
	".html": "text/html; charset=utf-8",
	".css":  "text/css; charset=utf-8",
	".js":   "text/javascript; charset=utf-8",
	".wasm": "application/wasm",
	".json": "application/json",
	".svg":  "image/svg+xml",
}
var hashed = regexp.MustCompile(`\.[0-9a-f]{16}\.(js|wasm|json|css|svg)$`)

func serve(dir, base string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path, ok := strings.CutPrefix(r.URL.Path, base)
		if r.URL.Path == strings.TrimSuffix(base, "/") {
			http.Redirect(w, r, base, http.StatusPermanentRedirect)
			return
		}
		if path == "" || strings.HasSuffix(path, "/") {
			path += "index.html"
		}
		if filepath.Ext(path) == "" {
			path += "/index.html"
		}
		if !ok || !fs.ValidPath(path) || !filepath.IsLocal(path) || strings.ContainsAny(path, `\:`) || strings.HasPrefix(path, ".") {
			http.NotFound(w, r)
			return
		}
		f, err := os.OpenInRoot(dir, filepath.FromSlash(path))
		if err != nil {
			if b, err := os.OpenInRoot(dir, "404.html"); err == nil {
				defer func() { _ = b.Close() }()
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.WriteHeader(404)
				_, _ = io.Copy(w, b)
			} else {
				http.NotFound(w, r)
			}
			return
		}
		defer func() { _ = f.Close() }()
		w.Header().Set("Cache-Control", "no-cache")
		if hashed.MatchString(path) {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		if mime := types[filepath.Ext(path)]; mime != "" {
			w.Header().Set("Content-Type", mime)
		}
		http.ServeContent(w, r, path, time.Time{}, f)
	})
}
