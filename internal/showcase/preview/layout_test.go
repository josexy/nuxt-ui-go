package preview

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
)

// draftOf is the text of the input assistive technology knows as name.
func draftOf(t *testing.T, tt *ui.Tester, name string) string {
	t.Helper()
	a, ok := tt.AccessNamed(name)
	if !ok {
		t.Fatalf("nothing is named %q: %v", name, tt.Texts())
	}
	return a.Value
}

// The Container preview's padding follows the window, or a fixed value,
// and keeps the draft and its focus as it changes.
func TestContainerPreviewDefaultAndExplicitPadding(t *testing.T) {
	r := start(t, "container", nil)
	check := func(want float32) {
		t.Helper()
		outer, inner := named(t, r.tt, "Container preview"), named(t, r.tt, "Content boundary")
		if got := inner.X - outer.X; got != want {
			t.Fatalf("padding %g, want %g", got, want)
		}
	}
	check(24)
	click(t, r.tt, "Container draft")
	r.tt.Key(ui.Ctrl, ui.KeyA)
	r.tt.Type("Edited draft")
	r.value(t, "padding", "0")
	check(0)
	r.value(t, "padding", "default")
	r.tt.Resize(500, 360)
	check(16)
	if !r.tt.Focused("Container draft") || draftOf(t, r.tt, "Container draft") != "Edited draft" {
		t.Fatalf("the padding changes lost the draft or its focus: %q", draftOf(t, r.tt, "Container draft"))
	}
	clean(t, r.tt)
}

// The Card preview's header collapses when it is empty, and its padding
// follows the window.
func TestCardPreviewResponsiveHeaderAndBody(t *testing.T) {
	r := start(t, "card", nil)
	r.tt.Resize(500, 360)
	r.value(t, "label", "")
	if d := named(t, r.tt, "A native Go component"); d.X != 40 || d.Y != 44 {
		t.Fatalf("a description alone is at %+v, want 24 + 16, 24 + 16 + 4", d)
	}
	r.value(t, "description", "")
	if b := named(t, r.tt, "A focused space for related content."); b.X != 40 || b.Y != 40 {
		t.Fatalf("an empty header kept its space: %+v", b)
	}
	r.tt.Resize(760, 360)
	if b := named(t, r.tt, "A focused space for related content."); b.X != 48 || b.Y != 48 {
		t.Fatalf("the wide body's padding: %+v", b)
	}
	clean(t, r.tt)
}

func TestCardPreviewEditingSurvivesHeaderRemoval(t *testing.T) {
	r := start(t, "card", nil)
	click(t, r.tt, "Card draft")
	r.tt.Key(ui.Ctrl, ui.KeyA)
	r.set(t, func(st *showcase.Settings) { st.Values["label"], st.Values["description"] = "", "" })
	if !r.tt.Focused("Card draft") {
		t.Fatal("clearing the header lost the editor's focus")
	}
	r.tt.Type("Replaced draft")
	if !r.tt.HasExactText("Draft: Replaced draft") {
		t.Fatalf("clearing the header lost the selection: %v", r.tt.Texts())
	}
	r.value(t, "label", "Restored header")
	if !r.tt.Focused("Card draft") || !r.tt.HasExactText("Restored header") {
		t.Fatal("restoring the header lost the editor's focus")
	}
	clean(t, r.tt)
}

// The Separator preview's content follows its priority, and an editor in
// it keeps its focus and selection as the layout changes.
func TestSeparatorPreviewContentAndState(t *testing.T) {
	r := start(t, "separator", nil)
	r.value(t, "avatar", true)
	if _, ok := r.tt.AccessNamed("Separator member"); ok {
		t.Fatal("the avatar replaced the label")
	}
	r.value(t, "label", "")
	if a := named(t, r.tt, "Separator member"); a.W != 20 || a.H != 20 {
		t.Fatalf("the default avatar is %+v", a)
	}
	r.value(t, "editor", true)
	if _, ok := r.tt.AccessNamed("Separator member"); ok {
		t.Fatal("the avatar replaced the content")
	}
	click(t, r.tt, "Separator draft")
	r.tt.Key(ui.Ctrl, ui.KeyA)
	n := made(r.tt, func() { r.value(t, "position", "start") })
	if !r.tt.Focused("Separator draft") {
		t.Fatal("the position change lost the editor's focus")
	}
	if n > 4 {
		t.Errorf("the position change made %d nodes, more than its lines", n)
	}
	r.tt.Type("Replaced draft")
	if !r.tt.HasExactText("Draft: Replaced draft") {
		t.Fatalf("the position change lost the selection: %v", r.tt.Texts())
	}
	r.set(t, func(st *showcase.Settings) { st.Values["orientation"], st.Values["position"] = "vertical", "end" })
	if !r.tt.Focused("Separator draft") || !r.tt.HasExactText("Draft: Replaced draft") {
		t.Fatal("the vertical layout lost the draft or its focus")
	}
	clean(t, r.tt)
}

// The Main preview's card follows its title.
func TestMainPreviewTitle(t *testing.T) {
	r := start(t, "main", nil)
	r.value(t, "label", "Inbox")
	if !r.tt.HasExactText("Inbox") || !r.tt.HasExactText("Main application content") {
		t.Fatalf("the card did not follow its title: %v", r.tt.Texts())
	}
	clean(t, r.tt)
}

func TestResizeSplitterPreviewKeepsEditorsAndCallbacks(t *testing.T) {
	r := start(t, "splitter", nil)
	changes := r.record(t, "SplitterOptions.OnChange")
	app := r.example.(*splitterExample)
	// The nested percentage panes bind the committed native layout size.
	r.tt.Frame()
	r.tt.Frame()
	renderChoicePopup(t, r, "splitter-initial")
	click(t, r.tt, "Pane draft")
	if !r.tt.Focused("Pane draft") {
		a, _ := r.tt.AccessNamed("Pane draft")
		t.Fatal("initial editor focus", a)
	}
	r.tt.Key(ui.Ctrl, ui.KeyA)
	r.tt.Type("Retained pane")
	r.value(t, "orientation", "vertical")
	r.value(t, "styled", true)
	if !r.tt.Focused("Pane draft") || app.Draft.Peek() != "Retained pane" {
		t.Fatal("orientation lost draft", r.tt.Focused("Pane draft"), app.Draft.Peek(), r.tt.Texts())
	}
	renderChoicePopup(t, r, "splitter-vertical-nested")
	click(t, r.tt, "Panel divider")
	r.tt.Key(0, ui.KeyDown)
	if app.Ratio.Peek() != 45 || changes() != 1 {
		t.Fatal("percentage key", app.Ratio.Peek(), changes())
	}
	click(t, r.tt, "External maximum")
	if app.Ratio.Peek() != 70 || changes() != 1 {
		t.Fatal("app write callback")
	}
	r.value(t, "disabled", true)
	click(t, r.tt, "Pane draft")
	r.tt.Type(" editable")
	if app.Draft.Peek() != "Retained pane editable" {
		t.Fatal("locked divider disabled pane")
	}
	r.value(t, "disabled", false)
	r.value(t, "orientation", "horizontal")
	r.value(t, "rtl", true)
	renderChoicePopup(t, r, "splitter-rtl-nested")
	click(t, r.tt, "Panel divider")
	r.tt.Key(0, ui.KeyRight)
	if app.Ratio.Peek() != 65 || changes() != 2 {
		t.Fatal("RTL key")
	}
	r.value(t, "nested", false)
	renderChoicePopup(t, r, "splitter-basic")
	clean(t, r.tt)
}

func TestResizeSidebarPreviewDesktopAndNativeModes(t *testing.T) {
	r := start(t, "sidebar", nil)
	resizes := r.record(t, "SidebarOptions.OnResize")
	collapses := r.record(t, "SidebarOptions.OnCollapsedChange")
	app := r.example.(*sidebarExample)
	click(t, r.tt, "Sidebar draft")
	r.tt.Key(ui.Ctrl, ui.KeyA)
	r.tt.Type("Kept sidebar")
	r.value(t, "side", "right")
	r.value(t, "styled", true)
	r.value(t, "label", "Files")
	if !r.tt.Focused("Sidebar draft") || app.Draft.Peek() != "Kept sidebar" {
		t.Fatal("side/style replaced editor")
	}
	renderChoicePopup(t, r, "sidebar-right")
	click(t, r.tt, "Resize sidebar")
	r.tt.Key(0, ui.KeyLeft)
	if app.Sidebar.Width.Peek().Value != 266 || resizes() != 1 {
		t.Fatal("trailing resize", app.Sidebar.Width.Peek())
	}
	click(t, r.tt, "Toggle sidebar")
	r.tt.Advance(time.Second)
	if !app.Collapsed.Peek() {
		t.Fatal("collapse")
	}
	renderChoicePopup(t, r, "sidebar-compact")
	click(t, r.tt, "Toggle sidebar")
	r.tt.Advance(time.Second)
	if app.Draft.Peek() != "Kept sidebar" || collapses() != 2 {
		t.Fatal("durable draft or collapse count")
	}
	click(t, r.tt, "Reset width")
	if app.Sidebar.Width.Peek().Set || resizes() != 1 {
		t.Fatal("silent width reset")
	}
	r.value(t, "breakpoint", float64(1200))
	r.value(t, "side", "left")
	for _, mode := range []string{"slideover", "modal", "drawer"} {
		r.value(t, "mode", mode)
		click(t, r.tt, "Toggle sidebar")
		r.tt.Advance(time.Second)
		renderChoicePopup(t, r, "sidebar-"+mode)
		click(t, r.tt, "Sidebar draft")
		if app.Draft.Peek() != "Kept sidebar" {
			t.Fatal("mobile draft")
		}
		r.tt.Key(0, ui.KeyEscape)
		r.tt.Advance(time.Second)
		if app.Sidebar.Open.Peek() || !r.tt.Focused("Toggle sidebar") {
			t.Fatal("native close", mode)
		}
	}
	click(t, r.tt, "Toggle sidebar")
	click(t, r.tt, "Projects")
	if app.Sidebar.Open.Peek() || app.Active.Peek() != "projects" {
		t.Fatal("navigation close")
	}
	clean(t, r.tt)
}

func TestResizeSidebarPreviewNarrowWorkspace(t *testing.T) {
	r := start(t, "sidebar", nil)
	r.tt.Resize(380, 520)
	r.tt.Frame()
	r.tt.Frame()
	if _, ok := r.tt.AccessNamed("Sidebar draft"); ok {
		t.Fatal("narrow default did not use the overlay")
	}
	click(t, r.tt, "Toggle sidebar")
	if _, ok := r.tt.AccessNamed("Sidebar draft"); !ok {
		t.Fatal("narrow overlay did not open")
	}
	r.tt.Key(0, ui.KeyEscape)
	r.value(t, "breakpoint", float64(0))
	r.tt.Frame()
	if r.tt.HasText("Workspace overview") {
		t.Fatal("auxiliary summary squeezed beside expanded sidebar")
	}
	click(t, r.tt, "Toggle sidebar")
	r.tt.Advance(time.Second)
	if !r.tt.HasText("Workspace overview") {
		t.Fatal("summary did not return when space was available")
	}
	clean(t, r.tt)
}

func TestShellNavigationPreviewModesAndCancellation(t *testing.T) {
	r := start(t, "navigation-menu", nil)
	visits := r.record(t, "NavigationOptions.OnNavigate")
	expansions := r.record(t, "NavigationOptions.OnExpandedChange")
	app := r.example.(*navigation_menuExample)
	click(t, r.tt, "Settings")
	renderChoicePopup(t, r, "navigation-horizontal")
	click(t, r.tt, "Protected destination")
	if visits() != 0 || app.Result.Peek() != "Navigation prevented" {
		t.Fatal("prevented menu")
	}
	click(t, r.tt, "Members")
	if app.Active.Peek() != "members" || visits() != 1 {
		t.Fatal("menu choice")
	}
	r.value(t, "vertical", true)
	click(t, r.tt, "Members")
	r.value(t, "variant", "link")
	r.value(t, "highlight", true)
	if !r.tt.Focused("Members") || visits() != 2 {
		t.Fatal("presentation changed focus")
	}
	renderChoicePopup(t, r, "navigation-vertical")
	r.value(t, "compact", true)
	if !r.tt.Focused("Settings") || r.tt.HasText("Members") {
		t.Fatal("compact focus")
	}
	r.tt.Key(0, ui.KeyRight)
	renderChoicePopup(t, r, "navigation-compact")
	r.tt.Key(0, ui.KeyEnter)
	if visits() != 3 || !r.tt.Focused("Settings") {
		t.Fatal("compact action")
	}
	r.value(t, "compact", false)
	click(t, r.tt, "Collapse Settings externally")
	if app.Expanded.PeekHas("settings") || expansions() != 0 {
		t.Fatal("external collapse notified")
	}
	r.value(t, "rtl", true)
	renderChoicePopup(t, r, "navigation-rtl")
	clean(t, r.tt)
}

func TestShellHeaderPreviewRetainsDraftAndComposesSheet(t *testing.T) {
	r := start(t, "header", nil)
	click(t, r.tt, "Header draft")
	r.tt.Type("Kept draft")
	r.value(t, "leading", true)
	r.value(t, "styled", true)
	r.value(t, "label", "Renamed workspace")
	if !r.tt.Focused("Header draft") || !r.tt.HasText("Header draft: Kept draft") {
		t.Fatal("header draft")
	}
	renderChoicePopup(t, r, "header-styled")
	click(t, r.tt, "Open composed header menu")
	r.tt.Advance(time.Second)
	click(t, r.tt, "Header menu settings")
	if !r.tt.HasText("Header page: settings") || !r.tt.Focused("Open composed header menu") {
		t.Fatal("header navigation focus", r.tt.Texts())
	}
	clean(t, r.tt)
}

func TestShellFooterPreviewsCallbacksAndWrapping(t *testing.T) {
	r := start(t, "footer", nil)
	click(t, r.tt, "Review")
	r.value(t, "styled", true)
	r.value(t, "label", "A longer workspace status with actions")
	if !r.tt.Focused("Review") || !r.tt.HasText("Review selected") {
		t.Fatal("footer identity")
	}
	renderChoicePopup(t, r, "footer-styled")
	clean(t, r.tt)
	c := start(t, "footer-columns", nil)
	visits := c.record(t, "FooterColumnsOptions.OnNavigate")
	click(t, c.tt, "Examples")
	c.value(t, "styled", true)
	if !c.tt.Focused("Examples") || !c.tt.HasText("Active: examples") || visits() != 1 {
		t.Fatal("column link identity")
	}
	c.value(t, "cancel", true)
	c.tt.Key(0, ui.KeyEnter)
	if !c.tt.HasText("Active: examples") || visits() != 1 {
		t.Fatal("column cancellation", c.tt.Texts())
	}
	c.value(t, "width", 260.0)
	renderChoicePopup(t, c, "footer-columns-styled")
	clean(t, c.tt)
}

func TestMotionCarouselPreviewNavigationRemovalAndOptions(t *testing.T) {
	r := start(t, "carousel", nil)
	changes := r.record(t, "CarouselOptions.OnChange")
	app := r.example.(*carouselExample)
	click(t, r.tt, "Preview Design draft")
	r.tt.Type("Keep me")
	r.value(t, "arrows", true)
	r.value(t, "custom", true)
	r.value(t, "avatar", true)
	if !r.tt.Focused("Preview Design draft") || app.Drafts[0].Peek() != "Keep me" {
		t.Fatal("presentation lost editor")
	}
	renderChoicePopup(t, r, "carousel-custom")
	click(t, r.tt, "Next Slides")
	if app.Index.Peek() != 1 || changes() != 1 {
		t.Fatal("arrow")
	}
	r.value(t, "orientation", "vertical")
	renderChoicePopup(t, r, "carousel-vertical")
	click(t, r.tt, "Remove Build")
	if app.Index.Peek() != 1 || changes() != 1 || !r.tt.Focused("Slides slides") {
		t.Fatal("removal focus or callback", r.tt.Texts())
	}
	click(t, r.tt, "Restore slides")
	click(t, r.tt, "Preview Design draft")
	if app.Drafts[0].Peek() != "Keep me" {
		t.Fatal("durable page draft")
	}
	r.value(t, "rtl", true)
	r.value(t, "orientation", "horizontal")
	r.value(t, "custom", false)
	r.value(t, "avatar", false)
	renderChoicePopup(t, r, "carousel-rtl")
	click(t, r.tt, "Slides slides")
	r.tt.Key(0, ui.KeyLeft)
	if app.Index.Peek() != 1 || changes() != 2 {
		t.Fatal("RTL navigation")
	}
	r.option(t, "CarouselOptions", map[string]any{"Height": float64(300)})
	if r, ok := r.tt.Find("Slides slides"); !ok || r.H != 300 {
		t.Fatal("All fields getter did not bind height", r)
	}
	r.value(t, "disabled", true)
	r.tt.Key(0, ui.KeyLeft)
	if changes() != 2 {
		t.Fatal("disabled navigation")
	}
	clean(t, r.tt)
}

func TestMotionMarqueePreviewCopiesAndActivity(t *testing.T) {
	r := start(t, "marquee", nil)
	app := r.example.(*marqueeExample)
	click(t, r.tt, "Pause / resume")
	if !app.Paused.Peek() {
		t.Fatal("pause signal")
	}
	r.value(t, "styled", true)
	r.value(t, "repeat", float64(6))
	renderChoicePopup(t, r, "marquee-styled")
	r.value(t, "orientation", "vertical")
	r.value(t, "reverse", true)
	renderChoicePopup(t, r, "marquee-vertical")
	click(t, r.tt, "Replace content")
	if app.Generation.Peek() != 1 || app.Offset.Peek() != 0 {
		t.Fatal("content reset")
	}
	r.value(t, "rtl", true)
	r.value(t, "orientation", "horizontal")
	r.value(t, "overlay", false)
	renderChoicePopup(t, r, "marquee-rtl")
	r.value(t, "repeat", float64(0))
	if r.tt.HasText("Release 1") {
		t.Fatal("zero copies")
	}
	r.value(t, "repeat", float64(4))
	r.value(t, "disabled", true)
	r.tt.Advance(time.Second)
	clean(t, r.tt)
}

func TestScrollAreaExampleKeepsOffsets(t *testing.T) {
	r := start(t, "scroll-area", nil)
	click(t, r.tt, "Scroll to end")
	r.tt.Advance(time.Second)
	if !r.tt.HasText("Scroll position: x=0 y=960") {
		t.Fatalf("did not scroll to the end: %v", r.tt.Texts())
	}
	r.value(t, "width", float64(14))
	r.value(t, "customColor", true)
	r.value(t, "rounded", false)
	if !r.tt.HasText("Scroll position: x=0 y=960") {
		t.Fatal("styling reset the scroll state")
	}
	click(t, r.tt, "Scroll to start")
	r.tt.Advance(time.Second)
	if !r.tt.HasText("Scroll position: x=0 y=0") {
		t.Fatal("did not scroll to the start")
	}
	clean(t, r.tt)
}
