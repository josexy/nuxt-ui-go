//go:build nui_legacy

package showcase

import (
	"strings"
	"testing"
)

func TestConfigurationBoundaryAndOptionalValues(t *testing.T) {
	demo, _ := Find("modal")
	cfg, err := demo.Normalize(Config{Values: map[string]any{"dismissible": false}})
	if err != nil {
		t.Fatal(err)
	}
	if value := cfg.OptionalBool("dismissible"); !value.Set || value.Value {
		t.Fatal("explicit false lost")
	}
	if cfg.OptionalBool("closeButton").Set {
		t.Fatal("unset value became explicit")
	}
	_, code, err := demo.Source(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(code, "Dismissible: nui.Set(false)") || !strings.Contains(code, "closeButton := nui.Optional[bool]{}") || !strings.Contains(code, "CloseButton: closeButton") {
		t.Fatal("copied code lost optional state")
	}
	for _, input := range []Config{{Values: map[string]any{"dismissible": "false"}}, {Values: map[string]any{"unknown": true}}, {Primary: "unknown"}, {Neutral: "black"}, {Mode: "unknown"}} {
		if _, err := demo.Normalize(input); err == nil {
			t.Fatalf("accepted invalid config: %+v", input)
		}
	}
	page, _ := Find("pagination")
	_, code, err = page.Source(Config{Values: map[string]any{"siblings": float64(0)}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(code, "SiblingCount: nui.Set(0)") {
		t.Fatal("explicit zero lost")
	}
}
