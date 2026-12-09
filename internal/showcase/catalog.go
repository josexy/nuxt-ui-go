// Package showcase owns the website's examples: their templates, quick
// parameters and All fields editors, the copyable Go code made from them, and
// the views internal/cmd/genwebsite compiles them into for the live previews.
//
// A template is the body of a view, run once as every MyGo view is. Its
// {{param}} placeholders become the parameters' values in the copied code. In
// the preview they become reads of the example's Config, which the template
// may make only where MyGo follows them: inside a bound Options literal (the
// preview passes it as a function), as a whole call argument (passed as a
// function returning it), or inside a function literal that returns a value,
// such as a Derive or a binding.
package showcase

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	nui "github.com/josexy/nuxt-ui-go/ui"
)

//go:embed catalog.json
var catalogJSON []byte

//go:embed api-notes.json
var notesJSON []byte

// APINotes are the bilingual descriptions of Options fields, keyed by field
// name or by "Type.Field".
func APINotes() map[string]Text {
	var notes map[string]Text
	if err := json.Unmarshal(notesJSON, &notes); err != nil {
		panic(err)
	}
	return notes
}

type Text struct {
	ZH string `json:"zh"`
	EN string `json:"en"`
}

// Choice is one value of a select control, or of a boolean control that maps
// its two values ("false" and "true") to Go expressions.
type Choice struct {
	Value string `json:"value"`
	Go    string `json:"go"`
}

type Control struct {
	Key     string   `json:"key"`
	Label   Text     `json:"label"`
	Kind    string   `json:"kind"`
	Default any      `json:"default"`
	Choices []Choice `json:"choices,omitempty"`
	GoType  string   `json:"goType,omitempty"`
	Min     float64  `json:"min,omitempty"`
	Max     float64  `json:"max,omitempty"`
	// AppConfig names the AppConfig field the parameter sets, for one that
	// configures the window rather than a value in the view.
	AppConfig string `json:"appConfig,omitempty"`
}

// Demo is one catalog entry. State lists the fields of the example's model,
// Setup fills them once before the view is made, Data makes the example's
// collections (rerun only when their All fields value changes), and Body is
// the view.
type Demo struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Category    string    `json:"category"`
	Description Text      `json:"description"`
	Guide       Text      `json:"guide"`
	Note        Text      `json:"note"`
	Symbols     []string  `json:"symbols"`
	Types       []string  `json:"types"`
	Controls    []Control `json:"controls"`
	State       string    `json:"state"`
	Setup       string    `json:"setup"`
	Data        string    `json:"data,omitempty"`
	Body        string    `json:"body"`
	Height      int       `json:"height"`
}

func all() []Demo {
	var demos []Demo
	if err := json.Unmarshal(catalogJSON, &demos); err != nil {
		panic(err)
	}
	return demos
}

// Catalog returns the entries whose components the build includes, in
// catalog order. Entries of components not yet migrated to MyGo 1.0 are
// left out (Skipped).
func Catalog() []Demo {
	return slices.DeleteFunc(all(), func(d Demo) bool { return !slices.Contains(activeDemos, d.ID) })
}

// Skipped returns the IDs of the entries Catalog leaves out.
func Skipped() []string {
	var out []string
	for _, d := range all() {
		if !slices.Contains(activeDemos, d.ID) {
			out = append(out, d.ID)
		}
	}
	return out
}

func Find(id string) (Demo, bool) {
	for _, demo := range Catalog() {
		if demo.ID == id {
			return demo, true
		}
	}
	return Demo{}, false
}

// PrimaryColors includes the mode-dependent Black option before the color ramps.
func PrimaryColors() []string {
	return append([]string{"black"}, nui.PrimaryPaletteNames()...)
}

// Select keeps the runtime and copied expressions of a select control, or of
// a boolean control with choices, in the same descriptor.
func Select[T any](cfg Config, key string, choices map[string]T) T {
	return choices[fmt.Sprint(cfg.value(key))]
}

// expression is a control's value as Go: a read of cfg in the preview
// (runtime), its literal value in copied code.
func (c Control) expression(values map[string]any, runtime bool) string {
	key := strconv.Quote(c.Key)
	if runtime {
		if len(c.Choices) > 0 {
			var entries []string
			for _, choice := range c.Choices {
				entries = append(entries, strconv.Quote(choice.Value)+":"+choice.Go)
			}
			return "showcase.Select(cfg, " + key + ", map[string]" + c.GoType + "{" + strings.Join(entries, ",") + "})"
		}
		switch c.Kind {
		case "text":
			return "cfg.String(" + key + ")"
		case "boolean":
			return "cfg.Bool(" + key + ")"
		case "optionalBoolean":
			return "cfg.OptionalBool(" + key + ")"
		case "number":
			return "cfg.Number(" + key + ")"
		case "integer":
			return "cfg.Int(" + key + ")"
		}
	}
	value := values[c.Key]
	if len(c.Choices) > 0 {
		for _, choice := range c.Choices {
			if choice.Value == fmt.Sprint(value) {
				return choice.Go
			}
		}
	}
	switch c.Kind {
	case "text":
		return strconv.Quote(value.(string))
	case "boolean":
		return strconv.FormatBool(value.(bool))
	case "optionalBoolean":
		if value == nil {
			return "nui.Optional[bool]{}"
		}
		return "nui.Set(" + strconv.FormatBool(value.(bool)) + ")"
	case "number", "integer":
		return strconv.FormatFloat(value.(float64), 'f', -1, 64)
	}
	panic("unvalidated showcase configuration")
}

// goType is the Go type of a control's value.
func (c Control) goType() string {
	if c.GoType != "" {
		return c.GoType
	}
	switch c.Kind {
	case "text":
		return "string"
	case "boolean":
		return "bool"
	case "optionalBoolean":
		return "nui.Optional[bool]"
	case "integer":
		return "int"
	}
	return "float64"
}
