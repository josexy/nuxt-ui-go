package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"strings"
)

// Keep the static layer readable without requiring a frontend package
// manager. For HTML, CSS, SVG and loader.js only normalize line endings and
// trailing whitespace. Avoid reformatting template text as generic HTML.
func formatSources(write bool) error {
	paths := []string{"website/index.html", "website/site.css", "website/favicon.svg", "website/loader.js"}
	for _, glob := range []string{"internal/website/locales/*.json", "internal/website/*.go", "internal/website/app/*.go", "internal/showcaseui/*.go", "internal/cmd/website/*.go", "internal/cmd/genwebsite/*.go", "internal/cmd/buildwebsite/*.go"} {
		matches, err := filepath.Glob(glob)
		if err != nil {
			return err
		}
		paths = append(paths, matches...)
	}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		normalized := bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
		var want []byte
		switch filepath.Ext(path) {
		case ".go":
			want, err = format.Source(normalized)
		case ".json":
			var buf bytes.Buffer
			err = json.Indent(&buf, bytes.TrimSpace(normalized), "", "  ")
			want = append(buf.Bytes(), '\n')
		default:
			lines := strings.Split(strings.TrimRight(string(normalized), "\n"), "\n")
			for i, line := range lines {
				lines[i] = strings.TrimRight(line, " \t")
			}
			want = []byte(strings.Join(lines, "\n") + "\n")
		}
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if !bytes.Equal(want, normalized) {
			if !write {
				return fmt.Errorf("%s needs formatting. Run task fmt:website", path)
			}
			if err = os.WriteFile(path, want, 0644); err != nil {
				return err
			}
		}
	}
	return nil
}
