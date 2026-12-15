package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const marker = ".nuxt-ui-go"

// Resolve one directory at a time. A junction, including a link to an
// existing directory, must not redirect the staging area or installation.
func makeParent(parent string) error {
	path := "."
	for _, part := range strings.Split(filepath.ToSlash(filepath.Clean(parent)), "/") {
		path = filepath.Join(path, part)
		if err := os.Mkdir(path, 0755); err != nil && !os.IsExist(err) {
			return err
		}
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		if _, err = os.Readlink(path); err == nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("expected real directory at %s", path)
		}
	}
	return nil
}
func checkOutput(out string) error {
	path := filepath.ToSlash(filepath.Clean(out))
	if !filepath.IsLocal(out) || path != "website/dist" && !strings.HasPrefix(path, work+"/") {
		return fmt.Errorf("unexpected output %s", out)
	}
	return makeParent(filepath.Dir(out))
}

// A file added to an old distribution (even an empty directory), or
// modified since the last build, invalidates our permission to replace it.
func fingerprint(dir string) (string, error) {
	hash := sha256.New()
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		if name == "." || name == marker {
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("unexpected link %s", path)
		}
		if d.IsDir() {
			_, _ = fmt.Fprintf(hash, "dir %q\n", filepath.ToSlash(name))
			return nil
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("unexpected file %s", path)
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer func() { _ = f.Close() }()
		content := sha256.New()
		if _, err := io.Copy(content, f); err != nil {
			return err
		}
		_, _ = fmt.Fprintf(hash, "%x %q\n", content.Sum(nil), filepath.ToSlash(name))
		return nil
	})
	return fmt.Sprintf("%x\n", hash.Sum(nil)), err
}

func install(stage, out string) error {
	if err := checkOutput(out); err != nil {
		return err
	}
	out = filepath.Clean(out)
	digest, err := fingerprint(stage)
	if err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(stage, marker), []byte(digest), 0644); err != nil {
		return err
	}
	info, err := os.Lstat(out)
	if os.IsNotExist(err) {
		return moveSite(stage, out)
	}
	if err != nil {
		return err
	}
	if _, linkErr := os.Readlink(out); linkErr == nil {
		// Nuxt's dist junction is an alias. Leave its target intact.
		previous, err := os.Stat(out)
		legacy, oldErr := os.Stat("website/.output/public")
		if out != filepath.Clean("website/dist") || err != nil || oldErr != nil || !os.SameFile(previous, legacy) {
			return fmt.Errorf("unrecognized output link %s", out)
		}
		if err = os.Remove(out); err != nil {
			return err
		}
		return moveSite(stage, out)
	}
	if !info.IsDir() {
		return fmt.Errorf("expected output directory at %s", out)
	}
	known, err := os.ReadFile(filepath.Join(out, marker))
	if err != nil {
		return fmt.Errorf("existing output %s is not a generated site", out)
	}
	actual, err := fingerprint(out)
	if err != nil {
		return err
	}
	if actual != string(known) {
		return fmt.Errorf("existing output %s has local changes, leaving it intact", out)
	}
	backup := filepath.Join(filepath.Dir(stage), "previous")
	if err = moveSite(out, backup); err != nil {
		return err
	}
	if err = moveSite(stage, out); err != nil {
		if restore := moveSite(backup, out); restore != nil {
			return fmt.Errorf("install: %v, previous site remains at %s: %w", err, backup, restore)
		}
		return err
	}
	// Only remove a backup that is still exactly the generated release.
	if sum, err := fingerprint(backup); err != nil || sum != actual {
		return fmt.Errorf("changed backup preserved at %s", backup)
	}
	return os.RemoveAll(backup)
}
