package website

import (
	"maps"
	"strconv"
	"strings"
	"testing"
)

func TestLanguages(t *testing.T) {
	zh, en := allMessages()[Chinese], allMessages()[English]
	for name, corrupt := range map[string]func(Messages, Messages){
		"missing":       func(z, e Messages) { delete(z, "next") },
		"mismatch":      func(z, e Messages) { e["signature"] = "{value}" },
		"literal count": func(z, e Messages) { z["count"] = "75"; e["count"] = "75" },
		"empty":         func(z, e Messages) { z["onThisPage"] = "" },
	} {
		t.Run(name, func(t *testing.T) {
			z, e := maps.Clone(zh), maps.Clone(en)
			corrupt(z, e)
			if validateMessages(z, e) == nil {
				t.Fatal("invalid translation accepted")
			}
		})
	}
	for _, lang := range Languages {
		r := Route{Lang: lang}
		for _, count := range []int{len(NewCatalog().Demos), 123} {
			for _, key := range []string{"heroDescription", "count"} {
				if !strings.Contains(r.Count(key, count), strconv.Itoa(count)) {
					t.Fatal(lang, key, count)
				}
			}
		}
	}
}
