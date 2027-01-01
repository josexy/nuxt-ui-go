package website

import (
	"fmt"
	"strings"

	"github.com/josexy/nuxt-ui-go/internal/showcase"
)

// Manifest is the only build metadata the browser needs. Reference files
// contain both languages, so changing language never requires a second load.
type Manifest struct {
	Base string            `json:"base"`
	MyGo string            `json:"mygo"`
	API  map[string]string `json:"api"`
}

type Field struct {
	Name        string        `json:"name"`
	Type        string        `json:"type"`
	Comment     string        `json:"comment"`
	Description showcase.Text `json:"description"`
}
type Entry struct {
	Name      string  `json:"name"`
	Signature string  `json:"signature"`
	Fields    []Field `json:"fields"`
	File      string  `json:"file"`
	Line      int     `json:"line"`
}

func (entry Entry) SourceURL() string {
	return fmt.Sprintf("%s/blob/main/%s#L%d", Repository, entry.File, entry.Line)
}

// Guide splits a component's guide into the basics shown on its page and the
// details a visitor opens: the remaining sections, the notes and the limits of
// the browser preview. The basics go without their heading, since the page
// shows them directly below its own.
func (r Route) Guide(d showcase.Demo) (basics, details string) {
	basics, details, _ = strings.Cut(r.Local(d.Guide), "\n### ")
	_, basics, _ = strings.Cut(basics, "\n")
	if details != "" {
		details = "### " + details + "\n\n"
	}
	if note := r.Local(d.Note); note != "" {
		details += "### " + r.Text("usageNotes") + "\n\n" + note + "\n\n"
	}
	return strings.TrimSpace(basics), details + "### " + r.Text("platform") + "\n\n" + r.Text("platformNote")
}
