package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPreviewServer(t *testing.T) {
	root := t.TempDir()
	for path, body := range map[string]string{
		"404.html":                     "missing",
		"index.html":                   "home",
		"components/button/index.html": "button",
		"app.0123456789abcdef.wasm":    "binary",
		"favicon.0123456789abcdef.svg": "<svg/>",
	} {
		file := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	h := serve(root, "/project/")
	for _, tc := range []struct {
		path, content, assetType string
		code                     int
	}{
		{"/project/", "home", "", 200},
		{"/project/components/button?ref=example", "button", "", 200},
		{"/project/components/button/", "button", "", 200},
		{"/project/components/missing/", "missing", "", 404},
		{"/project/app.0123456789abcdef.wasm", "binary", "application/wasm", 200},
		{"/project/favicon.0123456789abcdef.svg", "<svg/>", "image/svg+xml", 200},
		{"/projects/", "", "", 404},
		{"/project/../secret", "", "", 404},
		{"/project/%2e%2e%5csecret", "", "", 404},
	} {
		req := httptest.NewRequest("GET", tc.path, nil)
		res := httptest.NewRecorder()
		h.ServeHTTP(res, req)
		if res.Code != tc.code || tc.content != "" && res.Body.String() != tc.content {
			t.Error(tc.path, res.Code, res.Body.String())
		}
		if tc.assetType != "" && (res.Header().Get("Content-Type") != tc.assetType || !strings.Contains(res.Header().Get("Cache-Control"), "immutable")) {
			t.Fatal(res.Header())
		}
	}
}
