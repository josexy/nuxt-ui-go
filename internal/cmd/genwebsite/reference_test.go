package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/josexy/nuxt-ui-go/internal/showcase"
)

func TestReferenceFiles(t *testing.T) {
	out := t.TempDir()
	pages := collectPages("../../..")
	m := references(out, "/project/", "test", pages)
	if len(m.API) != len(showcase.Catalog()) {
		t.Fatal("incomplete reference")
	}
	for _, p := range pages {
		data, err := os.ReadFile(filepath.Join(out, m.API[p.ID]))
		if err != nil {
			t.Fatal(err)
		}
		sha := sha256.Sum256(data)
		if m.API[p.ID] != fmt.Sprintf("api/%s.%x.json", p.ID, sha[:8]) {
			t.Fatal("hash", p.ID)
		}
		var entries []api
		if err = json.Unmarshal(data, &entries); err != nil || !reflect.DeepEqual(p.API, entries) || len(entries) == 0 {
			t.Fatal(p.ID, err)
		}
		for _, entry := range entries {
			if entry.Line <= 0 || !strings.HasPrefix(entry.File, "ui/") || entry.Signature == "" {
				t.Fatal(p.ID, entry.Name)
			}
			for _, f := range entry.Fields {
				if f.Name == "" || f.Type == "" || f.Zero == "" {
					t.Fatal(p.ID, f)
				}
			}
		}
	}
}
