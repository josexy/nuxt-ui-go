package nui

import (
	"math"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestFormatFileSize(t *testing.T) {
	for bytes, want := range map[int64]string{-1: "0B", 0: "0B", 512: "512B", 1023: "1023B", 1024: "1KB", 1536: "2KB", 12 * 1024: "12KB", 3 << 20: "3MB", 5 << 40: "5TB", 5 << 50: "5120TB"} {
		if got := formatFileSize(bytes); got != want {
			t.Errorf("formatFileSize(%d) = %q, want %q", bytes, got, want)
		}
	}
}

func TestShortcutKeys(t *testing.T) {
	for in, want := range map[string][]string{
		"": nil, "Ctrl+O": {"Ctrl", "O"}, "Ctrl+Shift+P": {"Ctrl", "Shift", "P"},
		"Ctrl + O": {"Ctrl", "O"}, "Ctrl++": {"Ctrl", "+"}, "+": {"+"}, "⌘K": {"⌘K"}, "Ctrl S": {"Ctrl S"},
	} {
		if got := shortcutKeys(in); !slices.Equal(got, want) {
			t.Errorf("shortcutKeys(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestHighContrastDefaultAccentText(t *testing.T) {
	luminance := func(c s.Color) float64 {
		linear := func(v uint8) float64 {
			x := float64(v) / 255
			if x <= .04045 {
				return x / 12.92
			}
			return math.Pow((x+.055)/1.055, 2.4)
		}
		return .2126*linear(c.R) + .7152*linear(c.G) + .0722*linear(c.B)
	}
	for _, tk := range []Tokens{Light(), Dark()} {
		tk = tk.FollowPreferences(ui.Preferences{HighContrast: true})
		for _, accent := range []s.Color{tk.Primary, tk.Secondary, tk.Success, tk.Info, tk.Warning, tk.Error} {
			x, y := luminance(accent), luminance(tk.Inverted)
			if ratio := (math.Max(x, y) + .05) / (math.Min(x, y) + .05); ratio < 4.5 {
				t.Errorf("dark=%v high contrast solid text %.2f:1", tk.Dark, ratio)
			}
		}
	}
}

func TestBlackPrimaryTheme(t *testing.T) {
	palettes := DefaultPalettes()
	palettes.Neutral = MauvePalette()
	for _, dark := range []bool{false, true} {
		original := NewTokens(dark, palettes).WithComponent(ComponentButton, ComponentTheme{Size: XL})
		original.Radius, original.Density = 10, .8
		tk := original.WithBlackPrimary()
		want := s.Hex("#000000")
		if dark {
			want = s.Hex("#ffffff")
		}
		for _, highContrast := range []bool{false, true} {
			prefs := ui.Preferences{HighContrast: highContrast}
			got, baseline := tk.FollowPreferences(prefs), original.FollowPreferences(prefs)
			if got.Primary != want || got.Native().Accent != want || got.Native().AccentText != baseline.Inverted {
				t.Fatalf("incorrect Black primary/foreground: dark=%v highContrast=%v", dark, highContrast)
			}
			if got.Background != baseline.Background || got.Success != baseline.Success || got.Warning != baseline.Warning || got.Palettes.Neutral != palettes.Neutral {
				t.Fatal("Black primary changed other theme colors")
			}
			if got.Radius != 10 || got.Density != .8 || got.Component(ComponentButton).Size != XL {
				t.Fatal("Black primary discarded theme customization")
			}
		}
		if original.Palettes != palettes || original.Primary == want {
			t.Fatal("Black primary mutated the original snapshot")
		}
	}
}
