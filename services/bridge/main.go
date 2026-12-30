package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strconv"

	"agent-bridge/internal/projects"
	"agent-bridge/internal/protocol"
	"agent-bridge/internal/provider/opencode"
	"agent-bridge/internal/transport"
)

type proof struct {
	Port       uint16          `json:"port"`
	Credential string          `json:"credential"`
	Event      json.RawMessage `json:"event"`
}

func main() {
	if len(os.Args) > 1 {
		if err := localCommand(os.Args[1:], os.Stdout); err != nil && !errors.Is(err, context.Canceled) {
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

func localCommand(args []string, out io.Writer) error {
	if len(args) == 2 && args[0] == "projects" {
		return listProjects(args[1], out)
	}
	if len(args) != 5 || args[0] != "observe" {
		return errors.New("usage: bridge projects CONFIG | bridge observe CONFIG PROJECT_ID INSTANCE_ID PORT")
	}
	port, err := strconv.ParseUint(args[4], 10, 16)
	if err != nil || port == 0 {
		return errors.New("invalid OpenCode port")
	}
	client, err := opencode.NewClient(uint16(port), os.Getenv("OPENCODE_PASSWORD"))
	if err != nil {
		return err
	}
	defer client.Close()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	encoder := json.NewEncoder(out)
	catalog := projects.Catalog{ConfigPath: args[1]}
	return client.Observe(ctx, catalog, args[2], args[3], func(change opencode.Change) error {
		return encoder.Encode(change)
	})
}
