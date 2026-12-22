---
status: done
branch: prog/follow-ups/t178-preview-operator-result-structs
ticket: homelab:follow-ups/t178-preview-operator-result-structs
repos: [homelab-preview-operator]
phases: [1]
---
# Return small structs from fetchCloneCredentials, scanReports and readProdSnapshotMetadata

## Review panel

none — a behaviour-neutral refactor of three private functions and their callers.

## Code review

none — mechanical, compiler-checked.

## Goal
Replace the 4–5 value returns of the three functions with named structs
(`cloneCredentials`, `scanResult`, `snapshotMetadata`); behaviour unchanged.

## Steps
1. `fetchCloneCredentials` returns `(cloneCredentials, error)`; `state` becomes `notReady`.
2. `scanReports` returns `(scanResult, error)` with ids, matched, step, done.
3. `readProdSnapshotMetadata` returns `(snapshotMetadata, error)`.
4. Update callers and tests; `go build ./... && go test ./...` green.

## Verification
`go build ./...`, `go vet ./internal/controller` and `go test ./internal/controller/` run on the final tree: all pass (controller package ok, 13.7s).
