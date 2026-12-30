package projects

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"agent-bridge/internal/config"
)

const (
	maxEntries = 10000
	maxDepth   = 4
)

type scanner struct {
	root      *os.Root
	machine   string
	remaining int
	entries   map[string]Binding
}

func (s *scanner) scanRoot(root config.Root, target string) error {
	canonical, err := filepath.EvalSymlinks(root.Path)
	if err != nil || canonical != root.Path {
		return ErrUnavailable
	}
	s.root, err = os.OpenRoot(canonical)
	if err != nil {
		return ErrUnavailable
	}
	defer s.root.Close()
	for _, project := range root.Projects {
		if err := s.include(project); err != nil {
			return err
		}
	}
	if target != "" {
		return s.recheck(target)
	}
	return s.walk(".", 0)
}

func (s *scanner) include(project config.Mapping) error {
	path, err := filepath.EvalSymlinks(filepath.Join(s.root.Name(), project.Path))
	if err != nil {
		return ErrUnavailable
	}
	relative, err := filepath.Rel(s.root.Name(), path)
	if err != nil || !filepath.IsLocal(relative) || relative == "." {
		return ErrUnavailable
	}
	for _, part := range strings.Split(relative, string(filepath.Separator)) {
		if skipped(part) {
			return ErrUnavailable
		}
	}
	return s.add(relative, project.Label)
}

func skipped(name string) bool {
	switch name {
	case ".git", "node_modules", "vendor", ".venv", "venv", ".pnpm-store", ".yarn", ".turbo", ".next", "dist", "build", "out", "target", "__pycache__":
		return true
	}
	return false
}

func (s *scanner) recheck(target string) error {
	relative, err := filepath.Rel(s.root.Name(), target)
	if err != nil || !filepath.IsLocal(relative) || relative == "." {
		return nil
	}
	parts := strings.Split(relative, string(filepath.Separator))
	if len(parts) > maxDepth {
		return nil
	}
	for _, part := range parts {
		if skipped(part) {
			return nil
		}
	}
	return s.includeGit(relative)
}

func (s *scanner) includeGit(relative string) error {
	git, err := s.worktree(relative)
	if err != nil || !git {
		return err
	}
	return s.add(relative, "")
}

func (s *scanner) walk(relative string, depth int) error {
	if depth > 0 {
		if err := s.includeGit(relative); err != nil {
			return err
		}
	}
	if depth == maxDepth {
		return nil
	}
	entries, err := s.children(relative)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if !entry.IsDir() || skipped(entry.Name()) {
			continue
		}
		if err := s.walk(filepath.Join(relative, entry.Name()), depth+1); err != nil {
			return err
		}
	}
	return nil
}

func (s *scanner) children(relative string) ([]os.DirEntry, error) {
	dir, err := s.root.Open(relative)
	if err != nil {
		return nil, ErrUnavailable
	}
	defer dir.Close()
	entries, err := dir.ReadDir(s.remaining + 1)
	if err != nil && err != io.EOF {
		return nil, ErrUnavailable
	}
	s.remaining -= len(entries)
	if s.remaining < 0 {
		return nil, ErrLimit
	}
	return entries, nil
}

func (s *scanner) worktree(relative string) (bool, error) {
	marker := filepath.Join(relative, ".git")
	info, err := s.root.Lstat(marker)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, ErrUnavailable
	}
	if !info.Mode().IsRegular() {
		return info.IsDir(), nil
	}
	file, err := s.root.Open(marker)
	if err != nil {
		return false, ErrUnavailable
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 4097))
	if err != nil {
		return false, ErrUnavailable
	}
	target, ok := bytes.CutPrefix(data, []byte("gitdir: "))
	return ok && len(data) <= 4096 && len(bytes.TrimSpace(target)) > 0, nil
}
