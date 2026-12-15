package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDeploymentPrefix(t *testing.T) {
	for _, tc := range []struct{ current, old, want string }{{"", "", "/"}, {"", "/project/", "/project/"}, {"/new/", "/old/", "/new/"}, {"/", "/old/", "/"}} {
		t.Setenv("WEBSITE_BASE_PATH", tc.current)
		t.Setenv("NUXT_APP_BASE_URL", tc.old)
		if got := basePath(); got != tc.want {
			t.Error(tc, got)
		}
	}
}
func TestOutputPath(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, tc := range []struct {
		mode, requested, want string
	}{
		{"check", "", ""},
		{"check", "website/dist", "website/dist"},
		{"check", ".work/website/verified", ".work/website/verified"},
		{"build", "", "website/dist"},
		{"dev", "", "website/dist"},
		{"serve", "", "website/dist"},
	} {
		t.Run(tc.mode+"/"+tc.requested, func(t *testing.T) {
			out, err := outputPath(tc.mode, tc.requested)
			if err != nil || out != tc.want {
				t.Fatalf("output %q, %v, want %q", out, err, tc.want)
			}
		})
	}
	if _, err := outputPath("check", "website"); err == nil {
		t.Fatal("check accepted the source directory as its output")
	}
}

func TestInstall(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, path := range []string{"..", "website", "website/dist-other", "website/dist/../src", ".work/website/../../unknown", "/tmp/out"} {
		if err := checkOutput(path); err == nil {
			t.Error("accepted", path)
		}
	}
	if err := makeParent(work); err != nil {
		t.Fatal(err)
	}
	makeStage := func(value string) string {
		t.Helper()
		tmp, err := os.MkdirTemp(work, "test-")
		if err != nil {
			t.Fatal(err)
		}
		d := filepath.Join(tmp, "site")
		if err = os.Mkdir(d, 0755); err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(d, "index.html"), []byte(value), 0644); err != nil {
			t.Fatal(err)
		}
		return d
	}
	out := "website/dist"
	for _, v := range []string{"first", "first", "second"} {
		if err := install(makeStage(v), out); err != nil {
			t.Fatal(err)
		}
		if data, err := os.ReadFile(filepath.Join(out, "index.html")); err != nil || string(data) != v {
			t.Error(string(data), err)
		}
	}
	for _, file := range []string{"custom.txt", "index.html"} {
		path := filepath.Join(out, file)
		if err := os.WriteFile(path, []byte("keep"), 0644); err != nil {
			t.Fatal(err)
		}
		if err := install(makeStage("third"), out); err == nil {
			t.Error("replaced local change")
		}
		if data, err := os.ReadFile(path); err != nil || string(data) != "keep" {
			t.Error("lost local data", err)
		}
		if file == "custom.txt" {
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
		}
	}
}
func TestContentAddressedAssets(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.wasm")
	dir := t.TempDir()
	save := func(s string) string {
		if err := os.WriteFile(path, []byte(s), 0644); err != nil {
			t.Fatal(err)
		}
		name, err := asset(dir, path)
		if err != nil {
			t.Fatal(err)
		}
		return name
	}
	first := save("A")
	if !hashed.MatchString(first) || save("A") != first || save("B") == first {
		t.Fatal(first)
	}
}
