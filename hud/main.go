// hud draws the profile page. It reads the GitHub account, draws every panel
// in art/ and writes README.md and README.id.md. See README.md in this folder.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

func main() {
	root := flag.String("root", "..", "folder of the profile repository")
	api := flag.String("api", "https://api.github.com", "address of the GitHub API")
	flag.Parse()
	if err := run(*root, hub{*api, os.Getenv("GITHUB_TOKEN"), 2 * time.Second}, time.Now()); err != nil {
		fmt.Fprintln(os.Stderr, "hud:", err)
		os.Exit(1)
	}
}

// run makes everything first and writes it last, so that a failure on the
// way leaves the page as it was.
func run(root string, h hub, now time.Time) error {
	cfg, err := settings(filepath.Join(root, "profile.json"))
	if err != nil {
		return err
	}
	a, err := read(h, cfg, now)
	if err != nil {
		return err
	}
	files, err := document(h, a)
	if err != nil {
		return err
	}
	changed, err := write(root, files)
	if err != nil {
		return err
	}
	fmt.Printf("%d public repositories: %d projects, %d course labs, %d other forks, %d empty or hidden, this page: %v\n%d released, level %d, %d files changed\n",
		len(a.Public), len(a.Projects), len(a.Labs), len(a.Forks), a.others(), a.Page, a.Released, a.Level, changed)
	return nil
}

// write saves what is new or different and removes panels that nothing uses
// any more. It returns the number of files it touched.
func write(root string, files map[string][]byte) (int, error) {
	changed := 0
	for name, b := range files {
		file := filepath.Join(root, filepath.FromSlash(name))
		if old, err := os.ReadFile(file); err == nil && bytes.Equal(old, b) {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			return changed, err
		}
		if err := os.WriteFile(file, b, 0o644); err != nil {
			return changed, err
		}
		changed++
	}
	err := filepath.WalkDir(filepath.Join(root, "art"), func(file string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(file) != ".svg" {
			return err
		}
		name, err := filepath.Rel(root, file)
		if err != nil || files[filepath.ToSlash(name)] != nil {
			return err
		}
		changed++
		return os.Remove(file)
	})
	return changed, err
}
