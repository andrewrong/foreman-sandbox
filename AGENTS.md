# AGENTS.md

Go module `example.com/foreman-sandbox` (small pure functions in `calc/`).

## Build and test
- Build: `go build ./...`
- Test: `go test ./...`
- Static checks: `gofmt -l .` (must print nothing) and `go vet ./...`

## Code conventions
- Format with gofmt; keep `go vet` silent.
- Wrap errors with context (`fmt.Errorf("...: %w", err)`); compare with `errors.Is`/`errors.As`.
- Prefer the standard library; add no dependencies.
- Tests are table-driven with `t.Run`; no real clock, no network, no sleeps.
- One function per file in `calc/`, with a matching `_test.go`.

## Do not touch
- `.github/workflows/` (CI and secret-scan configuration)
- `go.mod` / `go.sum` unless a new dependency is truly required
- `mise.toml`
- Never commit secrets or `.env` files.
