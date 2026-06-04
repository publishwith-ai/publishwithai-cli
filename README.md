# publishwithai

An AI-first command-line tool for [publishwith.ai](https://publishwith.ai).

It lets a terminal-resident AI agent (Claude Code, Codex CLI, Cursor agents, CI
jobs) publish and manage governed HTML/Markdown artifacts over the public REST
API. Its one capability that MCP and raw REST cannot offer: it reads a **local
folder** directly, instead of forcing the agent to inline every file into a JSON
payload.

It is a thin client over the existing `/api/v1/*` endpoints, so it stays at full
feature parity with the MCP tool by construction.

## Status

Early scaffold. The binary builds and reports its version; the commands below are
on the roadmap and land incrementally.

## Install

```sh
go install github.com/stefanostraus/publishwithai-cli/cmd/publishwithai@latest
```

Or build from source:

```sh
make build      # produces ./publishwithai
```

## Auth

All commands authenticate with an API key, read from the environment (never a
flag, so it never lands in shell history):

```sh
export PUBLISHWITHAI_API_KEY=...           # from your publishwith.ai account
export PUBLISHWITHAI_BASE_URL=...          # optional, defaults to https://publishwith.ai
```

## Commands (roadmap)

| Command | Purpose |
|---------|---------|
| `publish <dir> --name <name>` | Pack a local folder and create-or-republish an artifact (one call) |
| `share <slug> [--ttl <h>] [--to <email>]` | Create a share link |
| `status <slug> --online \| --offline` | Take an artifact online or offline |
| `list [query]` | List your artifacts |
| `search <query>` | Full-text search across artifacts |
| `docs [topic]` | Print the authoring docs |
| `call <action> --arg k=v` | Generic escape hatch — invokes any REST action for full parity |

## Output

Human-readable on a TTY; raw JSON when piped or with `--json`, so an agent can
parse results directly.

## License

TODO — choose a license before the first public push.
