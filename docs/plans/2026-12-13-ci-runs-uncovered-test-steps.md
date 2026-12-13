---
canonical: decisions:docs/plans/2026-12-13-ci-runs-uncovered-test-steps.md
phases: [4]
ticket: decisions:follow-ups/f184-ci-skips-different-command-steps
canonical-plan-id: p-01M9Q0JGSKQCJ2V4N5BFG3YEV7
status: done
---
Part of [CI runs uncovered test steps](https://github.com/fredericrous/decisions/blob/main/docs/plans/2026-12-13-ci-runs-uncovered-test-steps.md).

This repository's phase drops the `if: ${{ !contains(fromJSON(steps.attest.outputs.gates), '<gate>') }}`
lines greengate's tree-parity check flags: those steps run another command
than the laptop gate, so no attestation covers them.

## Code review

- homelab-preview-operator: backend, platform (CI workflow `if:` lines, no code)

## Verification

Observed 2026-12-13 in the worktree, before the push:

- `greengate run tree-parity --all-files`: 4 `!` lines on origin/main (main.yml:68, pr.yml:172, :182, release.yml:67) → 0 after.
- `git diff origin/main -- .github/workflows`: 4 deletions, 0 additions, all `if: ${{ !contains(…, 'pre-push-go-test') }}`.
- `make test-unit` and `make test-integration`: exit 0. `go test ./... -race -covermode=atomic -coverprofile=… -v` with an absolute envtest assets path: exit 0, every package ok, 8 `TestEnvtest_*` cases passed (not skipped); the only skips are the three NFS seed-script tests, unrelated.
- `git status --short` after the local runs: empty (a stray `coverage.out` removed).
- Baseline: last PR Validation run 287 s (unit-test step 89 s, it ran), Main Branch 260 s, Release 191 s. No test job sets `timeout-minutes` (360-minute default).
- Rebased onto #51 (go 1.26.12, x/net v0.64.0) and re-run: `make test-unit`, `-race -v` with envtest (every `TestEnvtest_*` passes) and `make test-integration` all exit 0.
- The PR merges after homelab-preview-operator#51 (go 1.26.12, x/net v0.64.0): govulncheck failed main.

## Implementation review

- implementation-review (opus): approve; Verification recorded here and in the canonical plan, phase ticked in the decisions PR (phase 7) (42k, 38 s).
- backend (sonnet): approve; the coverage step's noise on a build failure is accepted (39k, 17 s).
- platform (sonnet): approve-with-changes; the missing `timeout-minutes` and `make test || true` are deliberate: they predate this change, filed as a follow-up (38k, 15 s).
