package nui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// statusText makes text a polite live status (ui.RoleStatus). Elements
// last as long as their component, so the status keeps its identity while
// siblings come and go before it: a status reads its whole text when it
// changes, and nothing when it first shows or clears.
func statusText(text func() string) ui.Element {
	return ui.Text(text).Role(ui.RoleStatus)
}

// hiddenStatus is a status that takes no room and no input while text is
// empty.
var hiddenStatus = s.Of(s.Position(s.Absolute), s.Width(0), s.Height(0))

// persistentStatusText keeps an empty live region in the accessibility tree
// without taking layout space. Adding a message is then a native status change,
// so MyGo filters hidden/inaccessible parents before deciding what to read.
// A newly mounted or newly exposed region keeps native status semantics: its
// existing text is accessible, but is not announced as a change.
func persistentStatusText(text func() string) ui.Element {
	empty := func() bool { return text() == "" }
	return statusText(text).Style(s.When(empty, hiddenStatus)).IgnoreInput(empty)
}

// announceShown announces a transient message each time it starts showing,
// which its status does not read: while show is true and text is not
// empty. A change of its text while it shows is the status's to read, and
// nothing is read as it clears. It returns whether the message shows.
func announceShown(show func() bool, text func() string) func() bool {
	shown := func() string {
		if show() {
			return text()
		}
		return ""
	}
	ui.Watch(shown, func(v, prev string) {
		if v != "" && prev == "" {
			ui.Current().Announce(v)
		}
	})
	return func() bool { return shown() != "" }
}
