
# statusline Project Rules

## Build & Test Commands

- Build: `go build -o statusline ./cmd/statusline`
- Test: `go test -v ./...`
- Test single package: `go test -v ./internal/adapter`
- Quota collect (one-shot): `./statusline collect --provider=zai`
- Tray widget (macOS / Windows Git Bash): `mise run tray` (builds the binary first)
- Tray widget on Windows PowerShell without sh in PATH: `go build -o statusline.exe ./cmd/statusline`, then `.\statusline.exe tray`.
- Windows startup tray install/update (`~/.local/bin/statusline-tray.exe`, `-H=windowsgui` build): `mise run tray-install` (kills running tray first — Windows locks running exes).
- mise task items run via cmd.exe: use `\"` quoting for powershell payloads (single quotes don't protect `|` from cmd).

## Development Principles

- Use TDD for Go feature additions and adapters. Format changed Go files with `gofmt` and run `go test ./...`.
- KISS & DRY: The render path is a pure I/O stream filter — no network calls, no daemons (5ms budget). `tray` and `collect` are separate processes, never linked into rendering; the render path only fire-and-forget spawns `collect` when the quota cache is stale (5min TTL).
- Fail-soft: Never emit raw tracebacks or error logs to stdout; output clean minimal fallback on pipe/JSON errors.
- Target execution speed: <5ms rendering budget for the statusline rendering path.
