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

// Render migration evidence at a fixed clock, scale 2 and 760 DIP width.
// NUI_PARITY_OUT saves <id>-light.png and <id>-dark.png for visual review.
// NUI_PARITY_BASELINE optionally compares them with the old renderer's
// images. Differences are diagnostic: styling, clipping and readability
// are reviewed separately, without a pixel-percentage acceptance gate.

// Ignore small antialiasing differences when reporting changed pixels.
const parityTolerance = 24

var parityNow = time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC)

func TestParityWithTheBaseline(t *testing.T) {
	dir := os.Getenv("NUI_PARITY_BASELINE")
	out := os.Getenv("NUI_PARITY_OUT")
	if dir == "" && out == "" {
		t.Skip("set NUI_PARITY_OUT to render or NUI_PARITY_BASELINE to compare")
	}
	for _, demo := range showcase.Catalog() {
		for _, mode := range []string{"light", "dark"} {
			name := demo.ID + "-" + mode
			t.Run(name, func(t *testing.T) {
				got := renderForParity(t, demo, mode)
				if out != "" {
					writePNG(t, filepath.Join(out, name+".png"), got)
				}
				if dir == "" {
					t.Logf("rendered %v for visual review", got.Bounds())
					return
				}
				want, err := readPNG(filepath.Join(dir, name+".png"))
				if err != nil {
					t.Fatal(err)
				}
				if got.Bounds() != want.Bounds() {
					t.Logf("size %v, baseline %v; review the layout difference", got.Bounds(), want.Bounds())
					return
				}
				changed := changedPixels(got, want)
				share := float64(changed) / float64(want.Bounds().Dx()*want.Bounds().Dy())
				t.Logf("%.3f%% changed (%d pixels); diagnostic only, requires visual review", share*100, changed)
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
	clean(t, tt)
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
