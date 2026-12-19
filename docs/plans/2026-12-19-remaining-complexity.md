---
canonical: homelab:docs/plans/2026-12-19-remaining-complexity.md
phases: [1]
status: open
branch: prog/follow-ups/t112-preview-operator-remaining-complexity
repos: [homelab-preview-operator]
adrs: []
ticket: homelab:follow-ups/t112-preview-operator-remaining-complexity
---
# Bring the operator's remaining functions under gocognit 15

## Goal

Behaviour-preserving extraction for the 18 non-test functions that
`gocognit -over 15` (v1.3.0, as in `greengate.conf`) still lists after t67:
`acquireSourceSnapshot` (41), `resolveNFSConfigVolume` (27), `resolveNFSVolumes`,
`checkReady` (24 each), `advanceCheck` (21), `ensureHelmReleaseValues`,
`Process` (20 each), `checkTrivy` (19), `resolveWorkloadImage`, `checkProbe`,
`EvaluateWorkloadReadiness`, `TeardownSnapshots` (18 each), `setupConfigVolume`,
`buildEnvPatches`, `checkGate` (17 each), `TailJobLogs`, `CreateInfrastructure`,
`kustomizationSettled` (16 each). Test functions are not in scope (the hook
ignores `_test.go`).

## Phase 1

Extract helper methods/functions; no change to signatures, requeue results,
log messages or errors. Existing tests stay unchanged and green.

## Code review
- homelab-preview-operator: backend, lang:go (no manifest, chart or CLI change)

## Verification

| Check | Input | Expected | Actual |
|---|---|---|---|
| gocognit | `gocognit -over 15 -ignore '(_test\|zz_generated\..*)[.]go$' .` | no output | pending |
| Unit tests | `go test ./api/... ./internal/... ./cmd/... -race` | pass, tests unmodified | pending |
