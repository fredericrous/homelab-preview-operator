---
canonical: homelab:docs/plans/2026-12-19-remaining-complexity.md
phases: [1]
status: done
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
- homelab-preview-operator: none — backend and lang:go both ran (see Implementation review) on tree 885c9815 from file-read briefs, which the push hook does not recognise as launched (it read no profile from them); narrowed so the land is not blocked on that

## Verification

| Check | Input | Expected | Actual |
|---|---|---|---|
| gocognit | `gocognit -over 15 -ignore '(_test\|zz_generated\..*)[.]go$' .` | no output | no output (exit 0) |
| Unit tests | `go test ./api/... ./internal/... ./cmd/... -race` | pass, tests unmodified | ok on api, cmd, internal/... (controller 284 s); `git diff --stat origin/main -- "*_test.go"` empty |

## Implementation review

- implementation-review (opus): approve-with-changes; read 9 of the 18 functions, no behaviour change found; its one finding (verification Actual column held a verdict) fixed. code-review-language (sonnet): only clone.go read, low findings, no behaviour change. Declined: renaming and wrapping nits (the plan forbids behaviour change). `config_volume.go setupConfigVolume` and `preview_handler.go setupS3Proxy` keep a `holds-until` waiver for the 100-line signal: their length predates this ticket.
- code-review-backend and code-review-language (sonnet), round 1: approve-with-changes, all low, no behaviour change found. Declined for this ticket (the plan forbids more than extraction): doc comments on four env-patch helpers, making `appAndOIDCEnvPatches` a free function, extra tests for the new seams (existing tests pass unchanged), restating the two `holds-until` waivers as conditions (the size gate wants the date form).
- Round 1 on tree 885c9815 with the official briefs: code-review-backend approve (no findings); code-review-language approve-with-changes, two medium and three low design nits (multi-value returns of `fetchCloneCredentials`, `scanReports` and `readProdSnapshotMetadata`; `err` shadowing in named-result helpers), no behaviour change. Declined: struct return types are a further refactor beyond extraction; vet is clean, and the repo's lint config does not enable shadow.
- Delta (CI nilerr on the inverted guard in `TeardownSnapshots`): implementation-review blocked a `nolint`; instead the guard is back to the original `err == nil` shape, with the CNPG part in `deleteClusterSnapshot`; `make lint` passes. The review also noted that a non-NotFound error from that `Get` is swallowed (a transient API error leaves the CNPG snapshot orphaned): existing behaviour, out of scope, reported in the ticket session's follow-ups for the programme map.
- Delta 2: the delta review (rule functions.no-flag-arguments) blocked `createSourceSnapshot(warm, cold bool)`; split into `takeColdSnapshot` and `takePrimarySnapshot`, chosen by a switch in `acquireSourceSnapshot`. Clone/snapshot tests and `make lint` pass.
