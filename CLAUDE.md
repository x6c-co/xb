# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

`xb` is a Go CLI tool that queries a BIRD (Bird Internet Routing Daemon) socket and displays BGP peer information in a formatted table.

## Build & Run

```bash
make                   # builds to ./bin/xb
go build -o ./bin/xb ./cmd/xb
./bin/xb               # default socket: /var/run/bird/bird.ctl
./bin/xb -socket /path/to/bird.ctl
BIRD_SOCKET=/path/to/bird.ctl ./bin/xb
./bin/xb -debug
./bin/xb -version
```

There are no tests or linting targets configured.

## Architecture

The entire application is a single file: `cmd/xb/main.go`.

**Data flow:**
1. Parse flags (`-socket`, `-debug`, `-version`) and `BIRD_SOCKET` env var
2. Connect to BIRD Unix socket
3. Send `show protocols all` command
4. Parse the text response line-by-line, identifying BGP protocol entries by prefix markers (`1002-`)
5. Extract fields: session name, state, since, neighbor address, AS number, import/export counts
6. Render as a formatted table via `tablewriter`

**Key dependencies:**
- `github.com/czerwonk/bird_socket` — BIRD socket communication
- `github.com/olekukonko/tablewriter` — table rendering

## Releases

GoReleaser (`.goreleaser.yaml`) builds static binaries (CGO disabled) for FreeBSD, Linux, NetBSD, OpenBSD on amd64/arm64. Releases are triggered by git tag pushes via `.github/workflows/release.yml`.
