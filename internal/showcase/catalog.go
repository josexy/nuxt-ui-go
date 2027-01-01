// Package showcase owns the website's examples: their templates, quick
// parameters and All fields editors, the copyable Go code made from them, and
// the views internal/cmd/genwebsite generates for the live previews.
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
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"

	nui "github.com/josexy/nuxt-ui-go/ui"
)

//go:embed catalog.json
var catalogJSON []byte

//go:embed api-notes.json
var notesJSON []byte

var apiNotes = sync.OnceValue(func() map[string]Text {
	var notes map[string]Text
	if err := json.Unmarshal(notesJSON, &notes); err != nil {
		panic(err)
	}
	return notes
})

// APINotes returns bilingual descriptions keyed by field name or "Type.Field".
func APINotes() map[string]Text {
	return maps.Clone(apiNotes())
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

// MaxQuick is how many parameters the website shows beside a preview.
const MaxQuick = 6

// Demo is one catalog entry. State lists the fields of the example's model,
// Setup fills them once before the view is made, Data makes the example's
// collections (rerun only when their All fields value changes), and Body is
// the view. Quick orders the controls the website shows beside the preview; an
// entry with no more than MaxQuick controls may omit it to show them all.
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
	Quick       []string  `json:"quick,omitempty"`
	State       string    `json:"state"`
	Setup       string    `json:"setup"`
	Data        string    `json:"data,omitempty"`
	Body        string    `json:"body"`
	Height      int       `json:"height"`
}

// QuickControls returns the controls shown beside the preview, in reading
// order, and the rest in catalog order.
func (d Demo) QuickControls() (quick, more []Control) {
	if len(d.Quick) == 0 {
		return d.Controls, nil
	}
	quick = make([]Control, len(d.Quick))
	for _, c := range d.Controls {
		if i := slices.Index(d.Quick, c.Key); i >= 0 {
			quick[i] = c
		} else {
			more = append(more, c)
		}
	}
	return quick, more
}

func (d Demo) validateQuick() error {
	if quick, _ := d.QuickControls(); len(quick) > MaxQuick {
		return fmt.Errorf("catalog entry %s shows %d quick parameters, more than %d; choose them in quick", d.ID, len(quick), MaxQuick)
	}
	for i, key := range d.Quick {
		if slices.Contains(d.Quick[:i], key) || !slices.ContainsFunc(d.Controls, func(c Control) bool { return c.Key == key }) {
			return fmt.Errorf("catalog entry %s has an unknown or repeated quick parameter %s", d.ID, key)
		}
	}
	return nil
}

func all() []Demo {
	var demos []Demo
	if err := json.Unmarshal(catalogJSON, &demos); err != nil {
		panic(err)
	}
	return demos
}

// Catalog returns every entry in catalog order. Stale generated descriptors are
// an error, never permission to hide an example from the website or Gallery.
func Catalog() []Demo {
	demos := all()
	if err := validateCatalog(demos, activeDemos); err != nil {
		panic(err)
	}
	return demos
}

func validateCatalog(demos []Demo, registered []string) error {
	seen := map[string]bool{}
	for _, d := range demos {
		if seen[d.ID] {
			return fmt.Errorf("duplicate catalog entry %s", d.ID)
		}
		seen[d.ID] = true
		if !slices.Contains(registered, d.ID) {
			return fmt.Errorf("catalog entry %s has no generated descriptor; run genshowcase", d.ID)
		}
		if err := d.validateQuick(); err != nil {
			return err
		}
	}
	if len(registered) != len(demos) {
		return fmt.Errorf("catalog has %d entries but %d generated descriptors; run genshowcase", len(demos), len(registered))
	}
	return nil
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
