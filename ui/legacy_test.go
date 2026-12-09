package nui

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestLegacyFiles lists the files of this package that still carry the
// nui_legacy build tag, which the MyGo 1.0 migration has yet to move. The
// migration's last phase makes it fail while any is left.
func TestLegacyFiles(t *testing.T) {
	names, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var tagged []string
	for _, name := range names {
		f, err := os.Open(name)
		if err != nil {
			t.Fatal(err)
		}
		line, _ := bufio.NewReader(f).ReadString('\n')
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(line, "//go:build") && strings.Contains(line, "nui_legacy") {
			tagged = append(tagged, name)
		}
	}
	t.Logf("%d files still tagged nui_legacy: %s", len(tagged), strings.Join(tagged, " "))
}
