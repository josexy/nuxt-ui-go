package website

import (
	"fmt"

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
	Zero        string        `json:"zero"`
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
func (f Field) ZeroValue(r Route) string {
	switch f.Zero {
	case "unset":
		return r.Text("unsetValue")
	case "zero value":
		return r.Text("typeZeroValue")
	}
	return f.Zero
}
func (r Route) Guide(d showcase.Demo) string {
	content := r.Local(d.Guide)
	if note := r.Local(d.Note); note != "" {
		content += "\n\n### " + r.Text("usageNotes") + "\n\n" + note
	}
	return content
}
