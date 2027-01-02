// Package nativeprobe exercises the built gallery through MyGo's opt-in socket.
package nativeprobe

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image/png"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"time"

	"github.com/josexy/nuxt-ui-go/internal/showcase"
)

type node struct {
	Description            string
	Min, Max, Now          *float64
	ID, Role, Label, Value string
	Key                    any
	States                 []string
	Actions                []string
	Bounds                 struct{ X, Y, Width, Height float64 }
}
type tree struct {
	Focus string
	Nodes []node
}
type client struct {
	t      *testing.T
	conn   net.Conn
	dec    *json.Decoder
	enc    *json.Encoder
	window int
}

func (c *client) call(method string, params map[string]any, out any) {
	c.t.Helper()
	if params == nil {
		params = map[string]any{}
	}
	if method != "windows" {
		params["window"] = c.window
	}
	if err := c.conn.SetDeadline(time.Now().Add(10 * time.Second)); err != nil {
		c.t.Fatal(err)
	}
	if err := c.enc.Encode(map[string]any{"id": 1, "method": method, "params": params}); err != nil {
		c.t.Fatal(err)
	}
	var reply struct {
		Result json.RawMessage
		Error  *struct{ Code, Message string }
	}
	if err := c.dec.Decode(&reply); err != nil {
		c.t.Fatal(method, err)
	}
	if reply.Error != nil {
		c.t.Fatalf("%s: %+v", method, reply.Error)
	}
	if out != nil {
		if err := json.Unmarshal(reply.Result, out); err != nil {
			c.t.Fatal(err)
		}
	}
}
func (c *client) idle() {
	// Windows only schedules the first frame of a hidden window. Capture uses
	// the public forced-frame path to flush pending changes. It leaves a
	// presentation pending until shown, so idle is only meaningful when visible.
	if os.Getenv("NUI_NATIVE_HIDDEN") == "1" {
		c.call("capture", nil, nil)
		return
	}
	c.call("idle", map[string]any{"timeout": 5000}, nil)
}
func (c *client) tree() tree { c.idle(); var tr tree; c.call("tree", nil, &tr); return tr }
func (c *client) find(label string) node {
	c.t.Helper()
	nodes := c.tree().Nodes
	// Virtual menu rows and their interactive children share a label. Focus
	// belongs to the menu item, not its listItem wrapper.
	for _, n := range nodes {
		if n.Label == label && strings.HasPrefix(n.Role, "menuItem") {
			return n
		}
	}
	for _, n := range nodes {
		if n.Label == label && n.Role != "text" && n.Role != "group" {
			return n
		}
	}
	for _, n := range nodes {
		if n.Label == label {
			return n
		}
	}
	labels := []string{}
	for _, n := range nodes {
		labels = append(labels, n.Label)
	}
	c.t.Fatalf("window %d: missing %q in %v", c.window, label, labels)
	return node{}
}
func (c *client) press(label string) {
	n := c.find(label)
	for _, candidate := range c.tree().Nodes {
		if n.Role == "listItem" && !slices.Contains(n.Actions, "press") && candidate.Label == label && slices.Contains(candidate.Actions, "press") {
			n = candidate
			break
		}
	}
	c.call("act", map[string]any{"id": n.ID, "action": "scrollIntoView"}, nil)
	c.idle()
	if slices.Contains(n.States, "focusable") {
		c.call("act", map[string]any{"id": n.ID, "action": "focus"}, nil)
		c.idle()
	}
	c.call("act", map[string]any{"id": n.ID, "action": "press"}, nil)
	c.idle()
}
func (c *client) key(key string) {
	c.call("input", map[string]any{"events": []any{map[string]any{"type": "key", "key": key}}}, nil)
	c.idle()
}

func (c *client) edit(label, value string) {
	c.focus(label)
	c.key("CmdOrCtrl+A")
	c.key("Backspace")
	if value != "" {
		c.call("input", map[string]any{"events": []any{map[string]any{"type": "text", "text": value}}}, nil)
		c.idle()
	}
}
func (c *client) navigate(id, label string) {
	if !c.has("Search components") {
		c.press("Open component directory")
	}
	search := c.find("Search components")
	// Directory lookup is test setup. Set its filter directly so an unrelated
	// editor's focus cannot turn navigation into typing in the component under test.
	c.call("act", map[string]any{"id": search.ID, "action": "setValue", "text": id}, nil)
	c.idle()
	search = c.find("Search components")
	for _, n := range c.tree().Nodes {
		if n.Label == label && (n.Role == "button" || n.Role == "link") && n.Bounds.Y > search.Bounds.Y && n.Bounds.X < search.Bounds.X+search.Bounds.Width {
			c.call("act", map[string]any{"id": n.ID, "action": "scrollIntoView"}, nil)
			c.idle()
			c.call("act", map[string]any{"id": n.ID, "action": "focus"}, nil)
			c.idle()
			c.call("act", map[string]any{"id": n.ID, "action": "press"}, nil)
			c.idle()
			if c.has("Search components") {
				c.call("act", map[string]any{"id": c.find("Search components").ID, "action": "setValue", "text": ""}, nil)
				c.idle()
			}
			return
		}
	}
	c.t.Fatalf("directory is missing %s (%s): filter=%q focus=%s", label, id, search.Value, c.tree().Focus)
}
func (c *client) has(label string) bool {
	for _, n := range c.tree().Nodes {
		if n.Label == label {
			return true
		}
	}
	return false
}

func (c *client) capture(name string) []byte {
	c.t.Helper()
	c.idle()
	var result struct {
		PNG           string
		Width, Height int
	}
	c.call("capture", nil, &result)
	data, err := base64.StdEncoding.DecodeString(result.PNG)
	if err != nil {
		c.t.Fatal(err)
	}
	if result.Width < 100 || result.Height < 100 {
		c.t.Fatal("empty capture")
	}
	if dir := os.Getenv("NUI_NATIVE_ARTIFACTS"); dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			c.t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name+".png"), data, 0644); err != nil {
			c.t.Fatal(err)
		}
		tr, _ := json.MarshalIndent(c.tree(), "", "  ")
		if err := os.WriteFile(filepath.Join(dir, name+".json"), tr, 0644); err != nil {
			c.t.Fatal(err)
		}
	}
	c.t.Logf("%s: %dx%d", name, result.Width, result.Height)
	return data
}

// focus and click use the visible element after scrolling; input coordinates
// are native DIPs. The probe does not mutate application state behind the UI.
func (c *client) focus(label string) {
	n := c.find(label)
	c.call("act", map[string]any{"id": n.ID, "action": "scrollIntoView"}, nil)
	c.idle()
	c.call("act", map[string]any{"id": n.ID, "action": "focus"}, nil)
	c.idle()
}
func (c *client) click(label string) {
	n := c.find(label)
	c.call("act", map[string]any{"id": n.ID, "action": "scrollIntoView"}, nil)
	c.idle()
	n = c.find(label)
	c.call("input", map[string]any{"events": []any{map[string]any{"type": "click", "x": n.Bounds.X + n.Bounds.Width/2, "y": n.Bounds.Y + n.Bounds.Height/2}}}, nil)
	c.idle()
}
func (c *client) contains(text string) bool {
	for _, n := range c.tree().Nodes {
		if strings.Contains(n.Label, text) || strings.Contains(n.Value, text) {
			return true
		}
	}
	return false
}
func (c *client) expect(text string) {
	c.t.Helper()
	if !c.contains(text) {
		c.capture("missing-text")
		c.t.Fatalf("missing text %q", text)
	}
}
func (c *client) choose(label, choice string) {
	c.press(label)
	c.press(choice)
}
func (c *client) parameters(label string) {
	if !c.has("Parameter " + label) {
		c.press("Example parameters")
	}
}
func (c *client) checkCatalog() {
	demos := showcase.Catalog()
	if len(demos) != 74 {
		c.t.Fatalf("catalog has %d entries", len(demos))
	}
	for _, d := range demos {
		c.navigate(d.ID, d.Name)
		heading := false
		for _, n := range c.tree().Nodes {
			if n.Role == "heading" && n.Label == d.Name {
				heading = true
			}
		}
		if !heading {
			c.t.Fatalf("catalog page %s did not mount", d.ID)
		}
	}
	c.t.Log("All 74 current catalog pages mounted through native directory navigation")
}
func (c *client) checkThemeChoices() {
	c.click("Appearance")
	last := c.find("system")
	for _, n := range c.tree().Nodes {
		if n.Role == "list" && n.Label == "Appearance" && n.Bounds.Y+n.Bounds.Height-last.Bounds.Y-last.Bounds.Height > 4 {
			c.t.Fatal("short appearance menu reserves empty space")
		}
	}
	c.capture("appearance-menu")
	c.key("Escape")
	c.click("Primary color")
	c.capture("primary-color-menu")
	c.key("End")
	c.key("Enter")
	colors := showcase.PrimaryColors()
	if c.find("Primary color").Value != colors[len(colors)-1] {
		c.t.Fatal("last palette is not reachable")
	}
	c.click("Primary color")
	c.key("Home")
	for range slices.Index(colors, "green") {
		c.key("Down")
	}
	c.key("Enter")
	if c.find("Primary color").Value != "green" {
		c.t.Fatal("palette selection did not return to green")
	}
	c.click("Neutral color")
	c.capture("neutral-color-menu")
	c.key("Escape")
}

func (c *client) checkInputMenuSizing() {
	c.navigate("input-menu", "InputMenu")
	c.click("Project name")
	c.key("Down")
	c.capture("input-menu-options")
	c.edit("Project name", "Rust")
	last := c.find("Rust")
	found := false
	for _, n := range c.tree().Nodes {
		if n.Role == "list" && n.Label == "Project name" {
			found = true
			if n.Bounds.Y+n.Bounds.Height-last.Bounds.Y-last.Bounds.Height > 4 {
				c.t.Fatal("filtered suggestions reserve empty space")
			}
		}
	}
	if !found {
		c.t.Fatal("missing filtered suggestions")
	}
	c.capture("input-menu-filtered")
	c.key("Enter")
	c.expect("Selected: rust")
}

func (c *client) checkOtherPopupSizing() {
	c.navigate("select-menu", "SelectMenu")
	c.click("Languages")
	c.edit("Search languages", "Rust")
	c.capture("select-menu-filtered")
	c.key("Enter")
	c.expect("Selected: rust")
	c.navigate("command-palette", "CommandPalette")
	c.press("Open commands")
	c.edit("Search Command palette", "invoice")
	c.capture("command-palette-filtered")
	c.key("Escape")
	c.navigate("dropdown-menu", "DropdownMenu")
	c.click("Actions")
	c.capture("dropdown-menu-measured")
	c.click("Export")
	c.capture("submenu-measured")
	c.key("Escape")
	c.key("Escape")
	c.navigate("context-menu", "ContextMenu")
	c.focus("Right click here")
	c.key("Shift+F10")
	c.capture("context-menu-measured")
	c.key("Escape")
}

func (c *client) checkMenuEditingAndNavigation() {
	for _, tc := range []struct{ id, name, trigger string }{
		{"dropdown-menu", "DropdownMenu", "Actions"},
		{"context-menu", "ContextMenu", "Right click here"},
	} {
		c.navigate(tc.id, tc.name)
		c.parameters("Filter input")
		c.press("Parameter Filter input")
		c.focus(tc.trigger)
		if tc.id == "context-menu" {
			c.key("Shift+F10")
		} else {
			c.key("Down")
		}
		// Native accessibility can report the highlighted descendant as focused.
		c.capture(tc.id + "-search-focus")
		c.key("Space")
		if !c.has("Action search") {
			c.t.Fatal(tc.name, "Space selected an action")
		}
		c.key("CmdOrCtrl+A")
		c.call("input", map[string]any{"events": []any{map[string]any{"type": "text", "text": "Change project"}}}, nil)
		c.idle()
		c.expect("Edit")
		if c.has("Duplicate") || c.find("Action search").Value != "Change project" {
			c.t.Fatal(tc.name, "query did not filter")
		}
		c.capture(tc.id + "-editing")
		c.key("Escape")
		c.expect("Duplicate")
		c.key("Escape")
		if c.tree().Focus != c.find(tc.trigger).ID {
			c.t.Fatal(tc.name, "focus not restored")
		}
	}
	c.navigate("navigation-menu", "NavigationMenu")
	c.parameters("Vertical")
	c.press("Parameter Vertical")
	c.focus("Overview")
	c.key("Down")
	if c.tree().Focus != c.find("Projects").ID {
		c.t.Fatal("vertical mode lost arrow navigation")
	}
	c.press("Parameter Vertical")
	// The directory also contains a Settings example.
	var trigger string
	for _, n := range c.tree().Nodes {
		if n.Label == "Settings" && n.Role == "menuButton" {
			trigger = n.ID
			break
		}
	}
	if trigger == "" {
		c.t.Fatal("missing horizontal Settings menu button")
	}
	c.call("act", map[string]any{"id": trigger, "action": "focus"}, nil)
	c.idle()
	c.key("Down")
	c.expect("Members")
	c.key("Escape")
}

func (c *client) checkRangeAndTagFocus() {
	c.navigate("slider", "Slider")
	c.click("Volume")
	c.capture("slider-pointer")
	before := c.find("Volume").Now
	c.key("Right")
	after := c.find("Volume")
	if c.tree().Focus != after.ID || before == nil || after.Now == nil || *after.Now <= *before {
		c.t.Fatal("keyboard adjustment after click lost slider focus or value")
	}
	c.capture("slider-keyboard")
	c.parameters("Minimum range gap in steps")
	c.edit("Parameter Minimum range gap in steps", "0")
	c.key("Enter")
	c.focus("Price range minimum")
	c.key("End")
	c.expect("Range: 80–80")
	thumb := c.find("Price range maximum")
	x, y := thumb.Bounds.X+thumb.Bounds.Width/2, thumb.Bounds.Y+thumb.Bounds.Height/2
	for _, ev := range []map[string]any{{"type": "pointerDown", "x": x, "y": y}, {"type": "pointerMove", "x": x - 70, "y": y}, {"type": "pointerUp", "x": x - 70, "y": y}} {
		c.call("input", map[string]any{"events": []any{ev}}, nil)
		c.idle()
	}
	lo, hi := c.find("Price range minimum"), c.find("Price range maximum")
	if lo.Now == nil || hi.Now == nil || *lo.Now >= 80 || *hi.Now != 80 {
		c.t.Fatal("overlapping range thumbs did not separate")
	}
	c.capture("range-separated")
	c.navigate("popover", "Popover")
	c.parameters("Prevent click-through")
	const outside = "Disable popup motion"
	c.click("Open details")
	c.expect("Popover draft")
	c.click(outside)
	if c.has("Popover draft") || !slices.Contains(c.find(outside).States, "checked") {
		c.t.Fatal("default outside press did not close the popover and toggle the switch")
	}
	c.press("Parameter Prevent click-through")
	c.click("Open details")
	c.expect("Popover draft")
	c.click(outside)
	if c.has("Popover draft") || !slices.Contains(c.find(outside).States, "checked") {
		c.t.Fatal("outside press should close only the popover")
	}
	c.click(outside)
	c.press("Parameter Prevent click-through")
	c.parameters("Trigger mode")
	c.choose("Parameter Trigger mode", "hover")
	c.focus("Open details")
	deadline := time.Now().Add(2 * time.Second)
	for !c.has("Popover draft") && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	c.expect("Popover draft")
	c.key("Escape")
	time.Sleep(250 * time.Millisecond)
	if c.has("Popover draft") {
		c.t.Fatal("stale hover timer reopened a dismissed popup")
	}
	c.navigate("input-menu", "InputMenu")
	c.parameters("Multiple")
	c.press("Parameter Multiple")
	c.edit("Project name", "Rust")
	c.key("Enter")
	c.key("Escape")
	c.focus("Project name")
	c.key("Shift+Tab")
	if c.tree().Focus != c.find("Remove Rust").ID {
		c.t.Fatal("Shift+Tab missed the selected tag")
	}
	c.key("Shift+Tab")
	if focus := c.tree().Focus; focus == c.find("Project name").ID || focus == c.find("Remove Rust").ID {
		c.t.Fatal("Shift+Tab trapped in tags")
	}
}

func (c *client) checkButtonInputAndSwitch() {
	c.navigate("button", "Button")
	c.click("Save changes")
	c.expect("Clicked 1 times")
	c.key("Space")
	c.expect("Clicked 2 times")
	c.parameters("Disabled")
	c.press("Parameter Disabled")
	if !slices.Contains(c.find("Save changes").States, "disabled") {
		c.t.Fatal("disabled button remained enabled")
	}
	c.press("Parameter Disabled")
	c.navigate("input", "Input")
	c.edit("Project name", "native draft")
	c.key("CmdOrCtrl+Z")
	if field := c.find("Project name"); field.Value != "" || c.tree().Focus != field.ID {
		c.t.Fatal("undo did not restore the focused input")
	}
	c.key("CmdOrCtrl+Shift+Z")
	if field := c.find("Project name"); field.Value != "native draft" || c.tree().Focus != field.ID {
		c.t.Fatal("redo did not restore the focused draft")
	}
	c.expect("Value: native draft")
	c.parameters("Highlight")
	c.press("Parameter Highlight")
	if c.find("Project name").Value != "native draft" {
		c.t.Fatal("presentation reset input")
	}
	c.choose("Appearance", "dark")
	if c.find("Project name").Value != "native draft" {
		c.t.Fatal("theme reset input")
	}
	c.capture("input-dark")
	c.navigate("switch", "Switch")
	before := slices.Contains(c.find("Enable notifications").States, "checked")
	c.click("Enable notifications")
	if slices.Contains(c.find("Enable notifications").States, "checked") == before {
		c.t.Fatal("switch did not toggle")
	}
	c.navigate("input", "Input")
	if c.find("Project name").Value != "native draft" {
		c.t.Fatal("navigation lost app draft")
	}
	c.choose("Appearance", "light")
}
func (c *client) checkDialogsAndToast() {
	c.navigate("modal", "Modal")
	c.press("Open dialog")
	c.edit("Project name", "native modal draft")
	c.key("Escape")
	if c.tree().Focus != c.find("Open dialog").ID {
		c.t.Fatal("modal did not restore focus")
	}
	c.press("Open dialog")
	if c.find("Project name").Value != "native modal draft" {
		c.t.Fatal("modal reopening lost draft")
	}
	c.capture("modal-native")
	c.press("Save")
	if c.tree().Focus != c.find("Open dialog").ID {
		c.t.Fatal("saving did not close the modal and restore focus")
	}
	c.navigate("slideover", "Slideover")
	c.press("Open panel")
	c.edit("Panel draft", "native side panel")
	c.key("Escape")
	if c.tree().Focus != c.find("Open panel").ID {
		c.t.Fatal("Escape did not close the slideover and restore focus")
	}
	c.navigate("drawer", "Drawer")
	c.press("Open drawer")
	c.edit("Drawer draft", "native drawer")
	grip := c.find("Resize Quick actions").Bounds
	x, y := grip.X+grip.Width/2, grip.Y+grip.Height/2
	for _, ev := range []map[string]any{{"type": "pointerDown", "x": x, "y": y}, {"type": "pointerMove", "x": x, "y": y - 50}, {"type": "pointerUp", "x": x, "y": y - 50}} {
		c.call("input", map[string]any{"events": []any{ev}}, nil)
		c.idle()
	}
	c.capture("drawer-native")
	after := c.find("Resize Quick actions").Bounds
	focus, editor := c.tree().Focus, c.find("Drawer draft").ID
	if after.Y >= grip.Y || focus != editor {
		c.t.Fatalf("drawer grip y=%v after dragging from %v, focus=%v, want editor %v", after.Y, grip.Y, focus, editor)
	}
	c.press("Done")
	c.press("Open drawer")
	if c.find("Drawer draft").Value != "native drawer" {
		c.t.Fatal("drawer lost draft")
	}
	c.key("Escape")
	if c.tree().Focus != c.find("Open drawer").ID {
		c.t.Fatal("Escape did not close the drawer and restore focus")
	}
	c.navigate("toast", "Toast")
	c.parameters("Persistent notification")
	c.press("Parameter Persistent notification")
	c.press("Show notification")
	c.capture("toast-native")
	c.press("Undo")
	c.expect("Change undone")
}
func (c *client) checkTableAndTree() {
	c.navigate("table", "Table")
	c.click("NuxtUI Go")
	c.key("Enter")
	c.expect("Selected: 1")
	c.expect("Activated: NuxtUI Go")
	c.press("Sort Project descending")
	c.expect("Selected: 1")
	c.press("Open table popup")
	c.capture("table-popup-native")
	c.press("Close table popup")
	c.expect("Selected: 1")
	c.press("Add a project")
	c.expect("Selected: 1")
	// Resize the native separator with pointer capture, then verify its geometry.
	header := c.find("Project")
	c.call("act", map[string]any{"id": header.ID, "action": "scrollIntoView"}, nil)
	c.idle()
	header = c.find("Project")
	x, y := header.Bounds.X+header.Bounds.Width-2, header.Bounds.Y+header.Bounds.Height/2
	for _, ev := range []map[string]any{{"type": "pointerDown", "x": x, "y": y}, {"type": "pointerMove", "x": x + 25, "y": y}, {"type": "pointerUp", "x": x + 25, "y": y}} {
		c.call("input", map[string]any{"events": []any{ev}}, nil)
		c.idle()
	}
	if c.find("Project").Bounds.Width <= header.Bounds.Width {
		c.t.Fatal("native table separator did not resize")
	}
	c.capture("table-resized-native")
	c.navigate("tree", "Tree")
	c.click("main.go")
	c.expect("Selected: main")
	c.capture("tree-pointer")
	c.key("Down")
	c.expect("Selected: main")
	c.capture("tree-keyboard")
	c.key("Enter")
	c.expect("Selected: theme")
	c.press("Publish cached child")
	c.click("Remote files")
	c.expect("downloaded.go")
	c.click("downloaded.go")
	c.expect("Selected: remote-child")
	c.press("Reset remote")
	c.expect("Remote reset")
	c.capture("tree-native")
}
func (c *client) checkCommandsAndCollections() {
	c.navigate("command-palette", "CommandPalette")
	c.press("Open commands")
	c.key("Home")
	c.key("Enter")
	c.expect("Command: create")
	c.navigate("carousel", "Carousel")
	c.edit("Preview Design draft", "slide draft")
	c.press("Go to slide 2")
	c.expect("Index: 1")
	c.press("Go to slide 1")
	if c.find("Preview Design draft").Value != "slide draft" {
		c.t.Fatal("carousel navigation lost draft")
	}
	c.capture("carousel-native")
	c.navigate("file-upload", "FileUpload")
	c.press("Project files")
	deadline := time.Now().Add(5 * time.Second)
	for !c.contains("Rejected: application.exe") && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	c.expect("Rejected: application.exe")
	c.expect("notes.txt")
	c.press("Load 10,000 previews")
	if len(c.tree().Nodes) > 700 {
		c.t.Fatal("file preview mounted the entire collection")
	}
	c.capture("file-upload-bounded")
	c.t.Log("FileUpload uses sample metadata; no OS file chooser is verified by this probe")
}
func (c *client) checkSplittersAndCompositions() {
	c.navigate("splitter", "Splitter")
	c.edit("Pane draft", "splitter draft")
	c.focus("Panel divider")
	c.key("Right")
	c.expect("Value: 45")
	if c.find("Pane draft").Value != "splitter draft" {
		c.t.Fatal("resize lost pane draft")
	}
	c.capture("splitter-native")
	c.navigate("example/settings", "Settings")
	c.press("Edit profile")
	c.edit("Profile name *", "Native profile")
	c.press("Apply profile")
	c.press("Notification filters")
	c.press("Done filtering")
	c.navigate("example/task-browser", "Task browser")
	c.click("Task 00001")
	c.press("Edit task")
	c.edit("Task name", "Native task")
	c.press("Save task")
	c.expect("Native task")
	c.navigate("example/settings", "Settings")
	c.expect("Native profile")
	c.capture("settings-native")
}
func TestNativeGallery(t *testing.T) {
	socket := os.Getenv("NUI_AUTOMATION_SOCKET")
	if socket == "" {
		t.Skip("run task test:native, or python3 scripts/test-native.py")
	}
	var conn net.Conn
	var err error
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
		conn, err = net.DialTimeout("unix", socket, 250*time.Millisecond)
		if err == nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := conn.Close(); err != nil {
			t.Errorf("close automation connection: %v", err)
		}
	}()
	c := client{t: t, conn: conn, dec: json.NewDecoder(conn), enc: json.NewEncoder(conn)}
	var windows struct {
		Windows []struct {
			ID          int
			Kind, Title string
		}
	}
	c.call("windows", nil, &windows)
	if len(windows.Windows) != 1 || windows.Windows[0].Kind != "content" {
		t.Fatalf("windows: %+v", windows)
	}
	c.window = windows.Windows[0].ID
	first := c.window
	c.capture("components-light")
	c.expect("NuxtUI Go Gallery")
	c.expect("Clicked 0 times")
	if os.Getenv("NUI_NATIVE_HIDDEN") == "1" {
		t.Log("hidden window: first-frame smoke only; run without the hidden-smoke option for interaction")
		return
	}

	run := func(name string, check func()) bool {
		ok := t.Run(name, func(child *testing.T) { c.t = child; check() })
		c.t = t
		return ok
	}
	// The catalog is mounted through the same directory and per-page lifecycle
	// as normal navigation. Focus/editing and callback paths below use native UI.
	if !run("theme-choices", c.checkThemeChoices) {
		return
	}
	if !run("catalog", c.checkCatalog) {
		return
	}
	if !run("input-menu-sizing", c.checkInputMenuSizing) {
		return
	}
	if !run("other-popup-sizing", c.checkOtherPopupSizing) {
		return
	}
	if !run("menu-editing-navigation", c.checkMenuEditingAndNavigation) || !run("range-tag-focus", c.checkRangeAndTagFocus) {
		return
	}
	if !run("button-input-switch", c.checkButtonInputAndSwitch) {
		return
	}
	if !run("dialogs-toast", c.checkDialogsAndToast) {
		return
	}
	if !run("table-tree", c.checkTableAndTree) {
		return
	}
	if !run("commands-collections", c.checkCommandsAndCollections) {
		return
	}
	if !run("splitters-compositions", c.checkSplittersAndCompositions) {
		return
	}
	if os.Getenv("NUI_NATIVE_NARROW") == "1" {
		c.navigate("button", "Button")
		c.press("Open component directory")
		c.key("Escape")
		if c.tree().Focus != c.find("Open component directory").ID {
			t.Fatal("mobile directory did not restore focus")
		}
		c.capture("gallery-narrow")
		return
	}
	c.navigate("button", "Button")
	c.press("New window")
	c.call("windows", nil, &windows)
	if len(windows.Windows) != 2 {
		t.Fatal("second native window missing")
	}
	second := windows.Windows[0].ID
	if second == first {
		second = windows.Windows[1].ID
	}
	c.choose("Appearance", "dark")
	darkPNG := c.capture("first-window-dark")
	c.window = second
	c.expect("Clicked 0 times")
	lightPNG := c.capture("second-window-light")
	dark, err := png.Decode(bytes.NewReader(darkPNG))
	if err != nil {
		t.Fatal(err)
	}
	light, err := png.Decode(bytes.NewReader(lightPNG))
	if err != nil {
		t.Fatal(err)
	}
	if dark.At(2, 2) == light.At(2, 2) {
		t.Fatal("appearance leaked across windows")
	}
	c.window = first
	c.expect("Clicked 2 times")
}
