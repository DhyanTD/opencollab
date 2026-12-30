package projects

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"agent-bridge/internal/config"
)

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func configure(t *testing.T, c Catalog, machine string, roots ...config.Root) {
	t.Helper()
	data, err := json.Marshal(config.Projects{Version: 1, MachineID: machine, Roots: append([]config.Root{}, roots...)})
	check(t, err)
	check(t, os.WriteFile(c.ConfigPath, data, 0600))
}

func setup(t *testing.T, dirs ...string) (Catalog, string) {
	t.Helper()
	root := t.TempDir()
	for _, dir := range dirs {
		check(t, os.MkdirAll(filepath.Join(root, dir), 0700))
	}
	c := Catalog{ConfigPath: filepath.Join(t.TempDir(), "projects.json")}
	configure(t, c, "machine", config.Root{Path: root})
	return c, root
}

func listed(t *testing.T, c Catalog, count int) []Project {
	t.Helper()
	got, err := c.List()
	check(t, err)
	if len(got) != count {
		t.Fatalf("got %d projects, expected %d", len(got), count)
	}
	return got
}

func TestBoundedDiscovery(t *testing.T) {
	c, root := setup(t, "one/.git", "two", "a/b/c/d/.git", "a/b/c/d/e/.git", "plain",
		"node_modules/app/.git", "vendor/repo/.git", "dist/repo/.git", "build/repo/.git", "broken")
	check(t, os.WriteFile(filepath.Join(root, "two/.git"), []byte("gitdir: ../one/.git/worktrees/two\n"), 0600))
	check(t, os.WriteFile(filepath.Join(root, "broken/.git"), []byte("invalid"), 0600))
	paths := []string{}
	for _, p := range listed(t, c, 3) {
		bound, err := c.Resolve(p.ID)
		check(t, err)
		path, err := bound.Directory()
		check(t, err)
		paths = append(paths, strings.TrimPrefix(path, root+"/"))
		if !strings.HasPrefix(p.Label, "Project ") {
			t.Fatal("missing neutral label")
		}
	}
	slices.Sort(paths)
	if !slices.Equal(paths, []string{"a/b/c/d", "one", "two"}) {
		t.Fatal("discovered unexpected projects")
	}
}

func TestAliasesAndDuplicateLabels(t *testing.T) {
	c, root := setup(t, "private-a/.git", "private-b")
	check(t, os.Symlink(filepath.Join(root, "private-a"), filepath.Join(root, "alias")))
	check(t, os.Symlink("private-b", filepath.Join(root, "alias-b")))
	mapping := config.Root{Path: root, Projects: []config.Mapping{
		{Path: "alias", Label: "Review"}, {Path: "private-a", Label: "Review"},
		{Path: "alias-b", Label: "Review"}, {Path: "private-b"},
	}}
	configure(t, c, "machine", mapping)
	got := listed(t, c, 2)
	if got[0].Label != "Review" || got[1].Label != "Review" || got[0].ID == got[1].ID {
		t.Fatal("labels changed identity")
	}
	mapping.Projects[0].Label = "conflict"
	configure(t, c, "machine", mapping)
	if list, err := c.List(); err != ErrAmbiguous || list != nil {
		t.Fatal("conflicting aliases produced results")
	}
}

func TestSkipEscapesAndRejectExplicitEscapes(t *testing.T) {
	c, root := setup(t, "inside/.git", "node_modules/repo/.git", "fake")
	outside := root + "-other"
	check(t, os.MkdirAll(filepath.Join(outside, ".git"), 0700))
	check(t, os.Symlink(outside, filepath.Join(root, "escape")))
	check(t, os.Symlink(outside, filepath.Join(root, "fake/.git")))
	check(t, os.Symlink("loop", filepath.Join(root, "loop")))
	listed(t, c, 1)
	for _, path := range []string{"escape", "loop", "missing", "node_modules/repo"} {
		configure(t, c, "machine", config.Root{Path: root, Projects: []config.Mapping{{Path: path}}})
		if list, err := c.List(); err != ErrUnavailable || list != nil {
			t.Fatal("invalid mapping did not fail closed")
		}
	}
}

func TestRestartMachineAndRevocation(t *testing.T) {
	c, root := setup(t, "app/.git")
	id := listed(t, c, 1)[0].ID
	check(t, os.WriteFile(filepath.Join(root, "app/file"), []byte("edit"), 0600))
	other := Catalog{ConfigPath: c.ConfigPath}
	if listed(t, other, 1)[0].ID != id {
		t.Fatal("project identity changed on restart or edit")
	}
	configure(t, c, "second", config.Root{Path: root})
	if listed(t, c, 1)[0].ID == id {
		t.Fatal("project identity shared across machines")
	}
	configure(t, c, "machine")
	listed(t, c, 0)
	if _, err := other.Resolve(id); err != ErrUnavailable {
		t.Fatal("revoked root resolved")
	}
}

func TestMovedOrReplacedProject(t *testing.T) {
	c, root := setup(t, "app/.git")
	id := listed(t, c, 1)[0].ID
	app := filepath.Join(root, "app")
	check(t, os.Rename(app, filepath.Join(root, "moved")))
	if listed(t, c, 1)[0].ID == id {
		t.Fatal("renamed project kept old ID")
	}
	check(t, os.MkdirAll(filepath.Join(app, ".git"), 0700))
	listed(t, c, 2)
	if _, err := c.Resolve(id); err != ErrUnavailable {
		t.Fatal("replacement inherited project selection")
	}
}

func TestScanBudget(t *testing.T) {
	_, root := setup(t, "a", "b", "c")
	s := scanner{remaining: 2, entries: make(map[string]Binding)}
	if err := s.scanRoot(config.Root{Path: root}, ""); err != ErrLimit {
		t.Fatal("scan exceeded budget")
	}
}

func TestRecheckRejectsSwappedDirectory(t *testing.T) {
	c, root := setup(t, "app/.git", "other/.git")
	configure(t, c, "machine", config.Root{Path: root, Projects: []config.Mapping{{Path: "app", Label: "Review"}}})
	for _, p := range listed(t, c, 2) {
		if p.Label != "Review" {
			continue
		}
		selected, err := c.Resolve(p.ID)
		check(t, err)
		app := filepath.Join(root, "app")
		check(t, os.Rename(app, filepath.Join(root, "moved")))
		check(t, os.Symlink("other", app))
		if dir, err := selected.Directory(); dir != "" || err == nil {
			t.Fatal("stale binding followed a swapped directory")
		}
		return
	}
	t.Fatal("missing labelled project")
}

func TestRecheckRemovedExplicitMapping(t *testing.T) {
	c, root := setup(t, "notes")
	configure(t, c, "machine", config.Root{Path: root, Projects: []config.Mapping{{Path: "notes"}}})
	bound, err := c.Resolve(listed(t, c, 1)[0].ID)
	check(t, err)
	configure(t, c, "machine", config.Root{Path: root})
	if dir, err := bound.Directory(); dir != "" || err != ErrUnavailable {
		t.Fatal("removed non-Git mapping still resolved")
	}
}
