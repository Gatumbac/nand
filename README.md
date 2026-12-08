# nand

A small, zero-dependency agent harness in Go, built from scratch to understand and explain how coding agents work: the agent loop, tool calling, permission gates, context management, and observability.

Built for the CIAP club at ESPOL for **Semana CIAP (December 14–18, 2026)**.

## Features

- **Pure Go standard library** — no third-party dependencies.
- **OpenAI-compatible provider client** (`provider/openai`) — configurable base URL, API key, and model (Gemini, OpenRouter, DeepSeek, etc.) with exponential backoff (`2s, 4s, 8s, 16s`) on `429`/`503` responses and opaque provider field preservation (e.g. Gemini `thought_signature`).
- **Bounded agent loop** (`loop.go`) — hard turn limit (`MaxTurns`), multi-tool-call turns, and clean error propagation back to the model.
- **Fail-closed permission gates** (`permission.go`) — read-only tools run automatically; `write` and `exec` tools require explicit approval (and are denied if no `Approver` is configured).
- **Built-in coding tools** (`tools/`) — `read`, `write`, `edit`, and `bash` (with execution timeout).
- **Context & observability** (`context.go`, `trace.go`) — tool output truncation, automatic context compaction of older tool results, token/cost tracking, and JSONL session traces.

## Architecture

```text
nand/
├── message.go          # Neutral Message, ToolCall, Usage, opaque ProviderData
├── tool.go             # Tool interface, PermissionLevel, Registry
├── provider.go         # Provider interface (Complete)
├── permission.go       # Approver interface (fail-closed permission gates)
├── context.go          # Output truncation and context compaction
├── loop.go             # Bounded agent loop
├── session.go          # Conversation history and cumulative usage
├── trace.go            # JSONL session logger and token/cost estimator
├── provider/openai/    # OpenAI-compatible HTTP client and retry logic
├── tools/              # Built-in coding tools (read, write, edit, bash)
└── cmd/nand/           # CLI entry point and terminal approver
```

Core contracts live in the root `nand` package so external domain repositories can import `nand` and register custom tools via the `Tool` interface without depending on the built-in coding tools or CLI.

## Quickstart

### 1. Configure environment

Copy `.env.example` to `.env` and fill in your credentials:

```bash
cp .env.example .env
```

Supported environment variables:

| Variable | Required | Description |
| --- | --- | --- |
| `NAND_BASE_URL` | Yes | OpenAI-compatible API base URL |
| `NAND_API_KEY` | Yes | Provider API key |
| `NAND_MODEL` | Yes | Model identifier |
| `NAND_SYSTEM_PROMPT` | No | Default system prompt (overridable via `-system`) |
| `NAND_INPUT_PRICE_PER_M` | No | Input token price in USD per 1M tokens |
| `NAND_OUTPUT_PRICE_PER_M` | No | Output token price in USD per 1M tokens |

### 2. Run the CLI

```bash
dotenv -e .env -- go run ./cmd/nand "Summarize the package layout in this repository"
```

With session tracing and token/cost stats:

```bash
dotenv -e .env -- go run ./cmd/nand -stats -trace run.jsonl "Inspect go.mod and explain its dependencies"
```

### CLI Flags

| Flag | Default | Description |
| --- | --- | --- |
| `-system` | `$NAND_SYSTEM_PROMPT` | System prompt |
| `-max-turns` | `10` | Maximum number of agent turns |
| `-max-output` | `16384` | Maximum tool output size in bytes before truncation |
| `-max-context` | `120000` | Context compaction threshold in chars (`0` disables) |
| `-trace` | `""` | Path to write JSONL session trace |
| `-stats` | `false` | Print turn, token, and estimated cost summary to stderr |

## Development

```bash
go build ./...
go vet ./...
go test -race ./...
```

## Documentation

- [Overview](docs/overview.md) — project goals, two-repo architecture, and how `nand` fits with domain tools.
- [Roadmap & Architecture](docs/roadmap.md) — package layout, design principles, and implementation phases.
- [AGENTS.md](AGENTS.md) — rules, conventions, and commands for coding agents working on this repo.
