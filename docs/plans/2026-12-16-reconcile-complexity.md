---
canonical: homelab:docs/plans/2026-12-16-reconcile-complexity.md
phases: [1]
status: done
branch: prog/follow-ups/t67-preview-operator-reconcile-complexity
repos: [homelab-preview-operator]
adrs: []
ticket: homelab:follow-ups/t67-preview-operator-reconcile-complexity
---
# Split the operator's Reconcile functions and main under gocognit 15

## Goal

Behaviour-preserving extraction: `KustomizationReconciler.Reconcile` (64),
`PreviewCheckReconciler.Reconcile` (24), `MigrationCheckReconciler.Reconcile`
(19) and `main` (19) each drop to gocognit 15 or less (the limit in
`greengate.conf`). Other functions over 15 are out of scope.

## Phase 1

Extract helper methods/functions from each of the four; no change to
signatures, flags, requeue results or log messages. Existing tests stay
unchanged and green.

## Code review
- homelab-preview-operator: backend, lang:go (no manifest, chart or CLI change)

## Implementation review

- implementation-review (opus): approve-with-changes, no behaviour change found; two plan-table findings fixed.

- Phase 1 also adds `internal/controller/kustomization_reconcile_test.go`.
- code-review-backend / lang:go round 1: approve-with-changes. Fixed: characterization tests for `KustomizationReconciler.Reconcile` (`kustomization_reconcile_test.go`, pass on origin/main's version and on this branch), `newCheckEnv` precondition documented. Round 2 fixed: no bool flag in the test helper, helpers read annotations from ks, `f` renamed `flags`, deletion test, patches in the config-changed test. Round 3 renamed `ctx` to `requestContext` and `mgr` to `manager` in the new helper declarations (`Reconcile` keeps the `ctx` of its interface), and the test helper returns nil for a deleted object (every test but the deletion one fails on nil via `requireFound`). Declined: moving `os.Exit` out of `optionalSecretRef`/`registerControllers` (the exits were inline in `main` and the plan forbids behaviour change); noted for a follow-up with the requeue-plus-error returns.

## Verification

| Check | Input | Expected | Actual |
|---|---|---|---|
| Reconcile characterization | `go test ./internal/controller -run TestKustomizationReconcile -race` | same result on origin/main and branch | ok on both |
| gocognit | `gocognit -over 15` on the four functions | none listed | empty for Kustomization, PreviewCheck and MigrationCheck Reconcile and main |
| Unit tests | `go test ./api/... ./internal/... ./cmd/... -race` | pass, tests unmodified | ok, tests unmodified (internal/controller 308 s) |
