package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"agent-bridge/internal/projects"
	"agent-bridge/internal/protocol"
	"agent-bridge/internal/transport"
)

type proof struct {
	Port       uint16          `json:"port"`
	Credential string          `json:"credential"`
	Event      json.RawMessage `json:"event"`
}

func main() {
	if len(os.Args) > 1 {
		if len(os.Args) != 3 || os.Args[1] != "projects" {
			fmt.Fprintln(os.Stderr, "usage: bridge projects CONFIG")
			os.Exit(2)
		}
		if err := listProjects(os.Args[2], os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	var p proof
	err := json.NewDecoder(io.LimitReader(os.Stdin, 8192)).Decode(&p)
	if err != nil || p.Port == 0 || p.Credential == "" {
		fmt.Fprintln(os.Stderr, "invalid transport input")
		os.Exit(1)
	}
	client := transport.Client{Port: p.Port, Credential: p.Credential}
	if err := protocol.Deliver(p.Event, client.Exchange); err != nil {
		fmt.Fprintln(os.Stderr, "transport proof failed")
		os.Exit(1)
	}
}

func listProjects(path string, out io.Writer) error {
	catalog := projects.Catalog{ConfigPath: path}
	list, err := catalog.List()
	if err != nil {
		return err
	}
	return json.NewEncoder(out).Encode(list)
}
