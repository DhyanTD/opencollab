package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"agent-bridge/internal/config"
)

func TestProjectListKeepsLocalPathsPrivate(t *testing.T) {
	root := t.TempDir()
	checkout := filepath.Join(root, "private-repo", ".git")
	path := filepath.Join(t.TempDir(), "config.json")
	cfg := config.Projects{Version: 1, MachineID: "private-machine", Roots: []config.Root{{Path: root}}}
	data, err := json.Marshal(cfg)
	if err != nil || os.MkdirAll(checkout, 0700) != nil || os.WriteFile(path, data, 0600) != nil {
		t.Fatal("cannot create project fixture")
	}
	var out bytes.Buffer
	if err := listProjects(path, &out); err != nil {
		t.Fatal(err)
	}
	var list []map[string]string
	if json.Unmarshal(out.Bytes(), &list) != nil || len(list) != 1 || len(list[0]) != 2 {
		t.Fatal("expected one ID and label")
	}
	if list[0]["projectId"] == "" || list[0]["label"] == "" || bytes.Contains(out.Bytes(), []byte("private")) || bytes.Contains(out.Bytes(), []byte(root)) {
		t.Fatal("invalid public project")
	}
}
