package showcase

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestRecordedSourceCapturesHandlerAndReportsEarlyReturnAndNil(t *testing.T) {
	source := `package main
import "fmt"
var made, calls int
func choose() func(int) { made++; return func(n int) { if n==0 { return }; calls+=n } }
func main() {
 callback := ` + recordedCall("choose()", reflect.TypeFor[func(int)](), "event") + `
 callback(2); callback(0)
 empty := ` + recordedCall("nil", reflect.TypeFor[func(int)](), "empty") + `
 empty(3)
 fmt.Println("totals", made, calls)
}`
	path := filepath.Join(t.TempDir(), "main.go")
	if err := os.WriteFile(path, []byte(source), 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CGO_ENABLED", "0")
	out, err := exec.Command("go", "run", path).CombinedOutput()
	if err != nil {
		t.Fatalf("copied callback does not run: %v\n%s\n%s", err, out, source)
	}
	if strings.ReplaceAll(string(out), "\r\n", "\n") != "event 2\nevent 0\nempty 3\ntotals 1 2\n" {
		t.Fatalf("callback behavior differs from the preview: %s", out)
	}
}
