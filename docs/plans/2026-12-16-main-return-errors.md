---
phases: [1]
status: in-progress
branch: prog/follow-ups/t101-preview-operator-main-os-exit
repos: [homelab-preview-operator]
adrs: []
ticket: homelab:follow-ups/t101-preview-operator-main-os-exit
---
# main's helpers return errors; one exit

## Goal

`optionalSecretRef` and `registerControllers` call `os.Exit(1)` themselves.
They return errors; `main` calls `run() error` and exits once. Behaviour is
unchanged: the same log or stderr line, exit status 1.

## Phase 1

- `optionalSecretRef` returns `(types.NamespacedName, error)`.
- `registerControllers` returns `error`, wrapping each failure with its context.
- `run()` holds the former body of `main` and returns errors; `main` logs once and exits 1.
- A test covers `optionalSecretRef` on empty, valid and malformed values.

Verify: `go build ./...`, `go vet ./cmd/...`, `go test ./cmd/...`.

Result: build, vet and `go test ./cmd/...` pass. A run with
`--forge-token-secret=bad` prints `--forge-token-secret: bad value "bad", want
namespace/name such as preview-system/forgejo-git-token` and exits 1.
