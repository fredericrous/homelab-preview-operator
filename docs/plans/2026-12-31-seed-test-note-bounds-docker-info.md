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
Wrap the call in `perl -e 'alarm N; exec @ARGV'`: perl ships with macOS, the alarm survives `exec`, and SIGALRM kills `docker info` (non-zero, so the NOTE prints). `N` is `SEED_NOTE_DOCKER_TIMEOUT`, default 5 s, so a test can shorten it. Only the Makefile step changes.

## Verification
Three stub `docker` binaries on PATH, plus the real daemon stopped or running: exit 0 prints nothing; exit 1 prints the NOTE; `sleep 30` returns within the bound, prints the NOTE, exits 0.
