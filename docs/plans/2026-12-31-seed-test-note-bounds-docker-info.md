---
status: active
branch: prog/follow-ups/f450-seed-test-note-docker-info-hang
ticket: decisions:follow-ups/f450-seed-test-note-docker-info-hang
repos: [homelab-preview-operator]
adrs: []
---
# Bound the seed-test-note's `docker info`

## Goal
`make test`, `test-unit` and `test-integration` never stall on a docker daemon that hangs: the `seed-test-note` step gives `docker info` a bounded time, then prints its NOTE and exits 0.

## Non-goals
The NFS seed-script tests and CI behaviour (CI fails instead of skipping) stay as they are.

## Design
Perl (shipped with macOS) forks `docker info`, and on its alarm sends the child SIGKILL and exits 1, so the NOTE prints. A plain `alarm`+`exec` is not enough: docker is a Go binary and the Go runtime ignores SIGALRM. `N` is `SEED_NOTE_DOCKER_TIMEOUT`, default 5 s, so a test can shorten it. Only the Makefile step changes.

## Verification
Three stub `docker` binaries on PATH, plus the real daemon stopped or running: exit 0 prints nothing; exit 1 prints the NOTE; a stub that ignores SIGALRM and sleeps 30 s returns within the bound (timed: 2 s with a 2 s bound), prints the NOTE, exits 0.

## Review panel

unix (sonnet) and implementation-review (opus): rework on round 1 (SIGALRM ignored by Go; stub could not catch it; the Go seed tests' own `docker info` is unbounded, out of this ticket's scope and left as a leftover). Fixed the first two; round 2 approve.

## Results

ok stub: no output, rc 0. failing stub: NOTE, rc 0. SIGALRM-ignoring hang stub, bound 2 s: NOTE, rc 0, 2 s. Real host without a daemon: NOTE, rc 0.
