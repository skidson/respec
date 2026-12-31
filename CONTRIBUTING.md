# Contributing to respec

Contributions are welcome — especially new harness adapters, conformance fixtures, documentation verification against live harness releases, and bug fixes.

## Development Setup

`respec` is written in pure Go with zero external dependencies (Go 1.24+).

```bash
# Run all unit, integration, and conformance tests
go test ./...

# Build the CLI
go build -o bin/respec ./cmd/respec
```

## Adding a New Harness Adapter

1. Create a new package under `internal/adapter/<harness>/` implementing `adapter.HarnessAdapter`.
2. Register the adapter in `internal/cli/cli.go` (`NewApp`).
3. Follow the portability rules:
   - Preserve pure Agent Skills `SKILL.md` byte-for-byte when no harness-specific translation is required.
   - Never auto-grant shell, network, or write permissions from `portable.capabilities`.
   - Report `native`, `translated`, `approximate`, or `unsupported` honestly in `Compatibility()`.
   - Keep `Build()` deterministic.
4. Add unit tests in `internal/adapter/<harness>/<harness>_test.go` and include the adapter in `conformance/conformance_test.go`.
5. Update `docs/compatibility-matrix.md` and `docs/adapters.md` with documentation-backed details.

## Pull Request Checklist

- [ ] `go test ./...` passes with zero errors.
- [ ] `./bin/respec validate` passes on `skills/` and `testdata/conformance/`.
- [ ] Documentation updated for any schema, adapter, or CLI change.
- [ ] No approximate mapping is silently labeled as `native` or `translated`.
