// Command publishwithai is an AI-first CLI for https://publishwith.ai.
//
// It lets a terminal-resident agent publish and manage artifacts over the
// public REST API, with one capability MCP/REST cannot offer: reading a local
// folder directly instead of inlining every file into a JSON payload.
//
// Auth is the same API key as the MCP endpoint, read from PUBLISHWITHAI_API_KEY.
package main

import (
	"fmt"
	"os"
)

// version is injected at build time via -ldflags "-X main.version=...".
var version = "dev"

const usage = `publishwithai — AI-first CLI for https://publishwith.ai

Usage:
  publishwithai <command> [flags]

Environment:
  PUBLISHWITHAI_API_KEY    API key (Bearer), required for all commands
  PUBLISHWITHAI_BASE_URL   override base URL (default https://publishwith.ai)

Flags:
  --version    print version and exit
  --help       print this help

Commands are under construction — see README.md for the roadmap.
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	switch os.Args[1] {
	case "--version", "-v", "version":
		fmt.Printf("publishwithai %s\n", version)
	case "--help", "-h", "help":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n%s", os.Args[1], usage)
		os.Exit(2)
	}
}
