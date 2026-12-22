---
status: active
branch: prog/follow-ups/t176-teardown-snapshots-namespace-read-errors
ticket: homelab:follow-ups/t176-teardown-snapshots-namespace-read-errors
repos: [homelab-preview-operator]
phases: [1]
---
# TeardownSnapshots stops ignoring transient namespace read errors

## Review panel

none — a small guard and two tests; the behaviour change is what the ticket asks for.

## Goal
`TeardownSnapshots` reads the production namespace to find the CNPG cluster
namespace annotation. It ignores every error from that read, so a transient API
error leaves the CNPG preview VolumeSnapshot behind while the finalizer is
removed. NotFound keeps tearing down (the CNPG snapshot cannot be located and may be left behind, as before); any
other error is returned, so the reconcile requeues and the finalizer stays.

## Phase 1
- `internal/controller/preview_handler.go`: on a failed Get, return nil only for
  NotFound, else a wrapped error.
- `internal/controller/teardown_rerender_test.go`: a NotFound test (namespace
  absent: no error, config snapshot still deleted) and a transient-error test
  (interceptor fails Get on Namespace: error returned, CNPG snapshot kept).
- Verify: `go test ./internal/controller/...`.

## Verification
- `go test ./internal/controller/` (234 s, ok): `TestTeardownSnapshotsNamespaceNotFound`
  passes (no error, config snapshot deleted); `TestTeardownSnapshotsNamespaceReadError`
  passes (error returned, CNPG snapshot kept); `TestTeardownSnapshots` unchanged and passing.
- The caller returns the error before `RemoveFinalizer`; the ClusterRole grants `get` on namespaces.
