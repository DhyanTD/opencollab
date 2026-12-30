package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Projects struct {
	Version   int    `json:"version"`
	MachineID string `json:"machineId"`
	Roots     []Root `json:"roots"`
}

type Root struct {
	Path     string    `json:"path"`
	Projects []Mapping `json:"projects,omitempty"`
}

type Mapping struct {
	Path  string `json:"path"`
	Label string `json:"label,omitempty"`
}

var ErrInvalid = errors.New("invalid local project configuration")
var machineID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)

func LoadProjects(path string) (Projects, error) {
	file, err := os.Open(path)
	if err != nil {
		return Projects{}, ErrInvalid
	}
	defer file.Close()
	const limit = 64 << 10
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil || len(data) > limit || !utf8.Valid(data) {
		return Projects{}, ErrInvalid
	}
	var cfg Projects
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&cfg) != nil || decoder.Decode(new(json.RawMessage)) != io.EOF {
		return Projects{}, ErrInvalid
	}
	if cfg.Version != 1 || !machineID.MatchString(cfg.MachineID) || cfg.Roots == nil {
		return Projects{}, ErrInvalid
	}
	for _, root := range cfg.Roots {
		if !root.valid() {
			return Projects{}, ErrInvalid
		}
	}
	return cfg, nil
}

func (root Root) valid() bool {
	if !filepath.IsAbs(root.Path) || filepath.Clean(root.Path) != root.Path || filepath.Dir(root.Path) == root.Path {
		return false
	}
	for _, project := range root.Projects {
		if !filepath.IsLocal(project.Path) || filepath.Clean(project.Path) != project.Path || project.Path == "." {
			return false
		}
		if project.Label != "" && !validLabel(project.Label) {
			return false
		}
	}
	return true
}

func validLabel(label string) bool {
	if utf8.RuneCountInString(label) > 80 || strings.TrimSpace(label) != label || strings.ContainsAny(label, `/\`) {
		return false
	}
	for _, r := range label {
		if !unicode.IsPrint(r) {
			return false
		}
	}
	return true
}
