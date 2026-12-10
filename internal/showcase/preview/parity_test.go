package preview

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

// The migration's parity check: each migrated example, at its default
// settings, renders as the 0.x baseline did. NUI_PARITY_BASELINE names the
// directory of the baseline images (<id>-light.png and <id>-dark.png), which
// the 0.x harness rendered with these settings: 760 DIP wide at scale 2, a
// fixed clock, animations off, and the view padded by 24 with a gap of 16.

const (
	// parityTolerance is how far a channel may differ before a pixel counts
	// as changed: antialiasing differs slightly between the renderers.
	parityTolerance = 24
	// parityLimit is the share of changed pixels a page may have.
	parityLimit = 0.001
)

// parityExceptions are the examples whose content changed on purpose, with
// the reason; they are rendered and measured, but not held to the limit.
var parityExceptions = map[string]string{
	"app":          "the example shows MyGo's ui.Switch until nui Switch migrates; the card and the button match",
	"card":         "the example's editor is MyGo's ui.TextInput until nui Input migrates; the card above it matches",
	"container":    "the example's editor is MyGo's ui.TextInput until nui Input migrates; the container's padding and width match",
	"avatar-group": "the 0.x baseline stretched the Reverse avatars button across the page without its label; the avatars match",
	"user":         "the example adds an interactive User below the display one, as whether a User is a button is decided when it is made; the first matches",
}

var parityNow = time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC)

func TestParityWithTheBaseline(t *testing.T) {
	dir := os.Getenv("NUI_PARITY_BASELINE")
	if dir == "" {
		t.Skip("NUI_PARITY_BASELINE is not set")
	}
	out := os.Getenv("NUI_PARITY_OUT")
	for _, demo := range showcase.Catalog() {
		for _, mode := range []string{"light", "dark"} {
			name := demo.ID + "-" + mode
			t.Run(name, func(t *testing.T) {
				want, err := readPNG(filepath.Join(dir, name+".png"))
				if err != nil {
					t.Fatal(err)
				}
				got := renderForParity(t, demo, mode)
				if out != "" {
					writePNG(t, filepath.Join(out, name+".png"), got)
				}
				if got.Bounds() != want.Bounds() {
					t.Fatalf("size %v, baseline %v", got.Bounds(), want.Bounds())
				}
				changed := changedPixels(got, want)
				share := float64(changed) / float64(want.Bounds().Dx()*want.Bounds().Dy())
				reason, excepted := parityExceptions[demo.ID]
				switch {
				case excepted:
					t.Logf("%.3f%% changed (%d pixels), accepted: %s", share*100, changed, reason)
				case share > parityLimit:
					t.Errorf("%.3f%% changed (%d pixels), over %.1f%%", share*100, changed, parityLimit*100)
				default:
					t.Logf("%.3f%% changed (%d pixels)", share*100, changed)
				}
			})
		}
	}
}

func renderForParity(t *testing.T, demo showcase.Demo, mode string) *image.RGBA {
	t.Helper()
	example, err := New(demo.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer example.Dispose()
	settings, err := demo.Normalize(showcase.Settings{Mode: mode})
	if err != nil {
		t.Fatal(err)
	}
	cfg := demo.NewConfig(settings)
	tt := ui.NewTesterWith(func() {
		theme := nui.App(func() nui.AppConfig {
			config := cfg.Theme()
			config.DisableAnimations = true
			return config
		})
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { example.View(theme, cfg) })
	}, 760, float32(demo.Height), ui.TesterOptions{Now: parityNow, Dark: mode == "dark"})
	defer tt.Close()
	tt.SetScale(2)
	tt.Advance(time.Second)
	tt.Frame()
	img := tt.Image()
	return img
}

func changedPixels(a, b *image.RGBA) int {
	n := 0
	for i := 0; i+3 < len(a.Pix); i += 4 {
		if slices.ContainsFunc([]int{0, 1, 2, 3}, func(c int) bool {
			d := int(a.Pix[i+c]) - int(b.Pix[i+c])
			return d > parityTolerance || d < -parityTolerance
		}) {
			n++
		}
	}
	return n
}

func readPNG(path string) (*image.RGBA, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	decoded, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if rgba, ok := decoded.(*image.RGBA); ok {
		return rgba, nil
	}
	rgba := image.NewRGBA(decoded.Bounds())
	for y := decoded.Bounds().Min.Y; y < decoded.Bounds().Max.Y; y++ {
		for x := decoded.Bounds().Min.X; x < decoded.Bounds().Max.X; x++ {
			rgba.Set(x, y, decoded.At(x, y))
		}
	}
	return rgba, nil
}

func writePNG(t *testing.T, path string, img image.Image) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(fmt.Errorf("%s: %w", path, err))
	}
	if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}
