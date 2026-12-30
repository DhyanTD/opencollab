package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"agent-bridge/internal/protocol"
	"agent-bridge/internal/transport"
)

type proof struct {
	Port       uint16          `json:"port"`
	Credential string          `json:"credential"`
	Event      json.RawMessage `json:"event"`
}

func main() {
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
