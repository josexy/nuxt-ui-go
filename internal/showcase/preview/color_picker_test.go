package preview

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestColorPickerPreviewNativeAndChannels(t *testing.T) {
	r := start(t, "color-picker", nil)
	r.value(t, "throttle", "0")
	click(t, r.tt, "Hex")
	r.tt.Key(ui.Ctrl, ui.KeyA)
	r.tt.Type("#FF000080")
	click(t, r.tt, "Accent color R")
	r.tt.Key(ui.Ctrl, ui.KeyA)
	r.tt.Type("128")
	if !r.tt.HasText("Color: #80000080") || !r.tt.HasText("Last: #80000080 · Changes: 2") {
		t.Fatal(r.tt.Texts())
	}
	r.value(t, "styled", true)
	r.value(t, "size", "lg")
	if !r.tt.Focused("Accent color R") {
		t.Fatal("appearance reset channel focus")
	}
	renderChoicePopup(t, r, "color-channels")
	r.value(t, "rtl", true)
	if !r.tt.HasText("Color: #80000080") || !r.tt.HasText("Last: #80000080 · Changes: 2") {
		t.Fatal("layout setup lost app signals")
	}
	renderChoicePopup(t, r, "color-rtl")
	click(t, r.tt, "Set translucent blue")
	if !r.tt.HasText("Color: #11223344") || !r.tt.HasText("Last: #80000080 · Changes: 2") {
		t.Fatal("app assignment notified")
	}
	r.value(t, "disabled", true)
	renderChoicePopup(t, r, "color-disabled")
	click(t, r.tt, "Accent color R")
	r.tt.Key(0, ui.KeyUp)
	r.tt.Advance(time.Second)
	if !r.tt.HasText("Color: #11223344") {
		t.Fatal("disabled color changed")
	}
	clean(t, r.tt)
}
