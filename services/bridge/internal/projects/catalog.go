package projects

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"syscall"

	"agent-bridge/internal/config"
)

var (
	ErrUnavailable = errors.New("project is unavailable or no longer approved")
	ErrAmbiguous   = errors.New("conflicting project bindings")
	ErrLimit       = errors.New("approved root exceeds the scan limit")
)

type Catalog struct {
	ConfigPath string
}

type Project struct {
	ID    string `json:"projectId"`
	Label string `json:"label"`
}

type Binding struct {
	catalog Catalog
	Project
	directory string
}

func (c Catalog) List() ([]Project, error) {
	entries, err := c.scan("")
	if err != nil {
		return nil, err
	}
	list := make([]Project, 0, len(entries))
	for _, entry := range entries {
		project := entry.Project
		if project.Label == "" {
			project.Label = "Project " + project.ID[4:12]
		}
		list = append(list, project)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	return list, nil
}

func (c Catalog) Resolve(id string) (Binding, error) {
	entries, err := c.scan("")
	if err != nil {
		return Binding{}, err
	}
	entry, ok := entries[id]
	if !ok {
		return Binding{}, ErrUnavailable
	}
	entry.catalog = c
	return entry, nil
}

func (b Binding) Directory() (string, error) {
	entries, err := b.catalog.scan(b.directory)
	if err != nil {
		return "", err
	}
	entry, ok := entries[b.ID]
	if !ok || entry.directory != b.directory {
		return "", ErrUnavailable
	}
	return entry.directory, nil
}

func (c Catalog) scan(target string) (map[string]Binding, error) {
	cfg, err := config.LoadProjects(c.ConfigPath)
	if err != nil {
		return nil, err
	}
	entries := make(map[string]Binding)
	for _, root := range cfg.Roots {
		s := scanner{machine: cfg.MachineID, remaining: maxEntries, entries: entries}
		if err := s.scanRoot(root, target); err != nil {
			return nil, err
		}
	}
	return entries, nil
}

func (s *scanner) add(relative, label string) error {
	path := filepath.Join(s.root.Name(), relative)
	canonical, err := filepath.EvalSymlinks(path)
	if err != nil || path != canonical {
		return ErrUnavailable
	}
	info, err := s.root.Stat(relative)
	if err != nil || !info.IsDir() {
		return ErrUnavailable
	}
	current, err := os.Stat(path)
	if err != nil || !os.SameFile(info, current) {
		return ErrUnavailable
	}
	stat := info.Sys().(*syscall.Stat_t)
	digest := sha256.Sum256(fmt.Appendf(nil, "%s\x00%s\x00%d:%d", s.machine, path, stat.Dev, stat.Ino))
	id := fmt.Sprintf("prj_%x", digest[:16])
	if previous, ok := s.entries[id]; ok {
		if previous.directory != path || previous.Label != "" && label != "" && previous.Label != label {
			return ErrAmbiguous
		}
		if label == "" {
			return nil
		}
	}
	s.entries[id] = Binding{Project: Project{id, label}, directory: path}
	return nil
}
