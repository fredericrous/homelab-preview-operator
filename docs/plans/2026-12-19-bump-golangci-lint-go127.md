---
phases: [1]
status: done
branch: prog/follow-ups/t115-operator-lint-panics-on-go127
repos: [homelab-preview-operator]
adrs: []
ticket: homelab:follow-ups/t115-operator-lint-panics-on-go127
---
# Bump the pinned golangci-lint to a go1.27 build

## Goal

The pinned golangci-lint v2.11.4 is a go1.26 build and panics on go1.27 stdlib,
so `make lint` runs only in CI on a go1.27 workstation. Bump
`GOLANGCI_LINT_VERSION` to v2.16.0 (built with go1.27.4) so `make lint` runs
locally and in CI at the same version.

## Phases

- [x] Phase 1 — `Makefile`: `GOLANGCI_LINT_VERSION ?= v2.16.0`. No config or
  code change.

## Non-goals

No change to `.golangci.yml`, `go.mod`'s `go` line, or any source file.

## Verification

The Makefile exports `GOTOOLCHAIN=go1.26.12` (from `go.mod`), so `make lint`
runs against the go1.26.12 stdlib; the panic shows when the linter runs under
the host's go1.27.5 (`GOTOOLCHAIN=local`). Both are checked.

- input: `GOTOOLCHAIN=local golangci-lint run` (v2.11.4, host go1.27.5) →
  expected: panic → actual: `panic: file requires newer Go version go1.27
  (application built with go1.26)`, exit 2.
- input: the same command with v2.16.0 (go1.27.4 build) → expected: 0 issues →
  actual: `0 issues.`, exit 0.
- input: `make lint` with the new pin (GOTOOLCHAIN go1.26.12) → expected: 0
  issues → actual: `0 issues.`, exit 0 on a warm cache (9.6 s). A cold-cache
  first run printed `0 issues.` but hit the Makefile's `--timeout 5m`.
- CI's `make lint` runs the same pin; the lint step's conclusion and duration
  on this PR are recorded in the PR.

## Code review
- homelab-preview-operator: none — a one-line tool pin in the Makefile, no Go code changes
