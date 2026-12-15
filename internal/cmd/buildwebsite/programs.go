package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/josexy/nuxt-ui-go/internal/website"
)

func checkPrograms(dir string) error {
	catalog := website.NewCatalog()
	defaults := filepath.Join(dir, "defaults")
	configured := filepath.Join(dir, "configured")
	for id := range catalog.Index {
		if err := program(defaults, id); err != nil {
			return err
		}
	}
	if err := goCommand(nil, "build", "-p", "2", "./"+filepath.ToSlash(defaults)+"/..."); err != nil {
		return err
	}
	fmt.Printf("Compiled %d standalone programs\n", len(catalog.Index))
	absolute, err := filepath.Abs(configured)
	if err != nil {
		return err
	}
	const cases = "^(TestAllFieldEditorsUpdateRealViews|TestClearedFieldSources|TestNestedFieldSources|TestBlackPrimaryConfiguration)$"
	if err = goCommand([]string{"SHOWCASE_SNIPPETS_DIR=" + absolute}, "test", "./internal/showcase/...", "-run", cases, "-count=1"); err != nil {
		return err
	}
	if err = verifyReports(configured, catalog.Index); err != nil {
		return err
	}
	// Match the analyzers used for the published examples. Each program
	// gets a separate package so the type checker sees its actual imports.
	args := strings.Fields("vet -p 8 -atomic -bools -buildtag -directive -errorsas -ifaceassert -nilfunc -printf -stdversion -stringintconv -tests")
	return goCommand(nil, append(args, "./"+filepath.ToSlash(configured)+"/...")...)
}

func program(root, id string) error {
	name := filepath.Join(root, id, "main.go")
	if info, err := os.Stat(name); err != nil {
		return err
	} else if !info.Mode().IsRegular() || info.Size() == 0 {
		return fmt.Errorf("empty or invalid program %s", name)
	}
	return nil
}

func verifyReports(dir string, ids map[string]int) error {
	var reports [2]map[string]int
	for i, name := range []string{"field", "nested"} {
		data, err := os.ReadFile(filepath.Join(dir, name+"-report.json"))
		if err != nil {
			return err
		}
		if err = json.Unmarshal(data, &reports[i]); err != nil {
			return err
		}
		if len(reports[i]) != len(ids) {
			return fmt.Errorf("incomplete %s report", name)
		}
	}
	var totals [2]int
	for id := range ids {
		if err := program(dir, filepath.Join(id, "cleared")); err != nil {
			return err
		}
		cases, err := os.ReadDir(filepath.Join(dir, id))
		if err != nil {
			return err
		}
		var actual [2]int
		for _, d := range cases {
			name := d.Name()
			switch {
			case strings.HasPrefix(name, "field_"), strings.HasPrefix(name, "data_"):
				actual[0]++
			case strings.HasPrefix(name, "nested_"):
				actual[1]++
			case name == "cleared":
				continue
			default:
				return fmt.Errorf("unexpected case %s/%s", id, name)
			}
			if err := program(dir, filepath.Join(id, name)); err != nil {
				return err
			}
		}
		for i, report := range reports {
			count, ok := report[id]
			if !ok || actual[i] != count {
				return fmt.Errorf("%s: missing or inconsistent case counts %v", id, actual)
			}
			totals[i] += count
		}
	}
	for _, mode := range []string{"light", "dark", "system"} {
		if err := program(dir, filepath.Join("black-primary", mode)); err != nil {
			return err
		}
	}
	fmt.Printf("Verified %d field/data, %d nested, %d cleared and 3 black primary programs\n", totals[0], totals[1], len(ids))
	return nil
}
