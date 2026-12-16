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

## Verification

| Check | Input | Expected | Actual |
|---|---|---|---|
| gocognit | `gocognit -over 15` on the four functions | none listed | empty for Kustomization, PreviewCheck and MigrationCheck Reconcile and main |
| Unit tests | `go test ./api/... ./internal/... ./cmd/... -race` | pass, tests unmodified | ok, tests unmodified (internal/controller 308 s) |
