package nui

import (
	"testing"

	s "github.com/egoist/mygo/style"
)

// The generated palettes give the shades the MyGo 1.0 pilot copied from the
// 0.x palettes, value for value.
func TestPalettesMatchPilot(t *testing.T) {
	for _, c := range []struct {
		name      string
		got, want Palette
	}{
		{"RedPalette", RedPalette(), Palette{s.Oklch(0.97100, 0.013, 17.38), s.Oklch(0.93600, 0.032, 17.717), s.Oklch(0.88500, 0.062, 18.334), s.Oklch(0.80800, 0.114, 19.571), s.Oklch(0.70400, 0.191, 22.216), s.Oklch(0.63700, 0.237, 25.331), s.Oklch(0.57700, 0.245, 27.325), s.Oklch(0.50500, 0.213, 27.518), s.Oklch(0.44400, 0.177, 26.899), s.Oklch(0.39600, 0.141, 25.723), s.Oklch(0.25800, 0.092, 26.042)}},
		{"YellowPalette", YellowPalette(), Palette{s.Oklch(0.98700, 0.026, 102.212), s.Oklch(0.97300, 0.071, 103.193), s.Oklch(0.94500, 0.129, 101.54), s.Oklch(0.90500, 0.182, 98.111), s.Oklch(0.85200, 0.199, 91.936), s.Oklch(0.79500, 0.184, 86.047), s.Oklch(0.68100, 0.162, 75.834), s.Oklch(0.55400, 0.135, 66.442), s.Oklch(0.47600, 0.114, 61.907), s.Oklch(0.42100, 0.095, 57.708), s.Oklch(0.28600, 0.066, 53.813)}},
		{"GreenPalette", GreenPalette(), Palette{s.Oklch(0.98200, 0.018, 155.826), s.Oklch(0.96200, 0.044, 156.743), s.Oklch(0.92500, 0.084, 155.995), s.Oklch(0.87100, 0.15, 154.449), s.Oklch(0.79200, 0.209, 151.711), s.Oklch(0.72300, 0.219, 149.579), s.Oklch(0.62700, 0.194, 149.214), s.Oklch(0.52700, 0.154, 150.069), s.Oklch(0.44800, 0.119, 151.328), s.Oklch(0.39300, 0.095, 152.535), s.Oklch(0.26600, 0.065, 152.934)}},
		{"BluePalette", BluePalette(), Palette{s.Oklch(0.97000, 0.014, 254.604), s.Oklch(0.93200, 0.032, 255.585), s.Oklch(0.88200, 0.059, 254.128), s.Oklch(0.80900, 0.105, 251.813), s.Oklch(0.70700, 0.165, 254.624), s.Oklch(0.62300, 0.214, 259.815), s.Oklch(0.54600, 0.245, 262.881), s.Oklch(0.48800, 0.243, 264.376), s.Oklch(0.42400, 0.199, 265.638), s.Oklch(0.37900, 0.146, 265.522), s.Oklch(0.28200, 0.091, 267.935)}},
		{"SlatePalette", SlatePalette(), Palette{s.Oklch(0.98400, 0.003, 247.858), s.Oklch(0.96800, 0.007, 247.896), s.Oklch(0.92900, 0.013, 255.508), s.Oklch(0.86900, 0.022, 252.894), s.Oklch(0.70400, 0.04, 256.788), s.Oklch(0.55400, 0.046, 257.417), s.Oklch(0.44600, 0.043, 257.281), s.Oklch(0.37200, 0.044, 257.287), s.Oklch(0.27900, 0.041, 260.031), s.Oklch(0.20800, 0.042, 265.755), s.Oklch(0.12900, 0.042, 264.695)}},
	} {
		for i := range c.want {
			if c.got[i] != c.want[i] {
				t.Errorf("%s shade %d: %+v, want %+v", c.name, i, c.got[i], c.want[i])
			}
		}
	}
	if got, want := DefaultPalettes().Primary.Shade(500), GreenPalette()[5]; got != want {
		t.Errorf("default primary 500: %+v, want green 500 %+v", got, want)
	}
}
