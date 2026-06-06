package main

import (
	"encoding/json"
	"io"
	"os"

	"github.com/publishwith-ai/publishwithai-cli/internal/clipub"
)

// app carries the cross-command dependencies. The client is resolved lazily so
// `--help`/`--version` work without an API key. Tests inject a fake newClient,
// buffers, and a fixed isTTY.
type app struct {
	newClient func() (*clipub.Client, error)
	out       io.Writer
	errOut    io.Writer
	isTTY     bool
}

func defaultApp() *app {
	return &app{
		newClient: clipub.FromEnv,
		out:       os.Stdout,
		errOut:    os.Stderr,
		isTTY:     clipub.IsTTY(os.Stdout),
	}
}

// render writes a command result, TTY-aware (raw JSON when piped or --json).
func (a *app) render(raw json.RawMessage, human string, jsonFlag bool) {
	clipub.Render(a.out, raw, human, jsonFlag, a.isTTY)
}
