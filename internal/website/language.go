package website

import (
	"embed"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/josexy/nuxt-ui-go/internal/showcase"
)

//go:embed locales/*.json
var locales embed.FS

type Messages map[string]string

var placeholder = regexp.MustCompile(`\{[A-Za-z]+\}`)

func validateMessages(zh, en Messages) error {
	if len(zh) != len(en) {
		return fmt.Errorf("website message counts differ (%d and %d)", len(zh), len(en))
	}
	fields := func(s string) []string { m := placeholder.FindAllString(s, -1); slices.Sort(m); return m }
	for k, v := range zh {
		if strings.TrimSpace(v) == "" || strings.TrimSpace(en[k]) == "" {
			return fmt.Errorf("missing website message %s", k)
		}
		args := fields(v)
		if !slices.Equal(args, fields(en[k])) {
			return fmt.Errorf("website message %s has different placeholders", k)
		}
		if len(args) > 0 && !slices.Equal(args, []string{"{count}"}) && !slices.Equal(args, []string{"{name}"}) {
			return fmt.Errorf("unexpected placeholders in %s", k)
		}
	}
	for key, arg := range map[string]string{"count": "{count}", "heroDescription": "{count}", "signature": "{name}", "fields": "{name}"} {
		if !slices.Equal(fields(zh[key]), []string{arg}) {
			return fmt.Errorf("website message %s must use %s", key, arg)
		}
	}
	return nil
}

var allMessages = sync.OnceValue(func() map[string]Messages {
	result := map[string]Messages{}
	for lang, file := range map[string]string{Chinese: "zh", English: "en"} {
		b, err := locales.ReadFile("locales/" + file + ".json")
		if err != nil {
			panic(err)
		}
		var m Messages
		if err = json.Unmarshal(b, &m); err != nil {
			panic(err)
		}
		result[lang] = m
	}
	if err := validateMessages(result[Chinese], result[English]); err != nil {
		panic(err)
	}
	return result
})

func (r Route) Local(s showcase.Text) string {
	if r.Lang == English {
		return s.EN
	}
	return s.ZH
}

func (r Route) Text(key string) string {
	v := allMessages()[r.Lang][key]
	if v == "" {
		panic("missing " + r.Lang + " website message " + key)
	}
	return v
}
func (r Route) Count(key string, n int) string {
	return strings.ReplaceAll(r.Text(key), "{count}", fmt.Sprint(n))
}
func (r Route) Named(key, name string) string { return strings.ReplaceAll(r.Text(key), "{name}", name) }
