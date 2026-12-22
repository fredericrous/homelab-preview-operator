---
phases: [1]
status: done
branch: prog/follow-ups/t179-operator-ci-golangci-lint-cache
repos: [homelab-preview-operator]
adrs: []
ticket: homelab:follow-ups/t179-operator-ci-golangci-lint-cache
---
# Cache golangci-lint's cache in CI and give the run more headroom

## Goal

A cold-cache `make lint` printed `0 issues.` but hit the Makefile's
`--timeout 5m`. CI does not cache `~/.cache/golangci-lint`, so every PR run is
cold. Cache it, and raise the timeout so a cold run still finishes inside it.

## Phases

- [x] Phase 1 — `.github/workflows/pr.yml`: an `actions/cache@v4` step for
  `~/.cache/golangci-lint`, keyed on the runner OS, the Makefile's pinned
  version, `go.sum` and `.golangci.yml`, with an OS-prefixed restore key.
  `Makefile`: `lint` timeout `5m` -> `10m` (the job's `timeout-minutes` is 20).

## Non-goals

No change to `.golangci.yml`, the linter pin, or source files.

## Verification

`make lint` locally; the Validate PR run on the PR passes.
