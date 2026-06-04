// Command publishwithai is an AI-first CLI for https://publishwith.ai.
//
// It lets a terminal-resident agent publish and manage artifacts over the
// public REST API, with one capability MCP/REST cannot offer: reading a local
// folder directly instead of inlining every file into a JSON payload.
//
// Auth is the same API key as the MCP endpoint, read from PUBLISHWITHAI_API_KEY.
package main

import (
	"os"

	"github.com/spf13/cobra"
)

// version is injected at build time via -ldflags "-X main.version=...".
var version = "dev"

func newRootCmd() *cobra.Command {
	return &cobra.Command{
		Use:           "publishwithai",
		Short:         "AI-first CLI for publishwith.ai",
		Long: `publishwithai — AI-first CLI for https://publishwith.ai

Publish and manage governed HTML/Markdown artifacts over the public REST API.
Its one capability beyond MCP/REST: it reads a local folder directly instead of
inlining every file into a JSON payload.

Environment:
  PUBLISHWITHAI_API_KEY    API key (Bearer), required for all commands
  PUBLISHWITHAI_BASE_URL   override base URL (default https://publishwith.ai)`,
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: false,
		// Subcommands (publish, share, status, list, search, docs, call) are
		// registered here as they land.
	}
}

func main() {
	if err := newRootCmd().Execute(); err != nil {
		os.Exit(1)
	}
}
