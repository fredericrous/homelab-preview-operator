---
status: active
branch: prog/follow-ups/f283-homelab-preview-nfs-seed-tests-skip-locally
ticket: decisions:follow-ups/f283-homelab-preview-nfs-seed-tests-skip-locally
repos: [homelab-preview-operator]
phases: [1]
plan-id: p-01MA8SNX9RZVEDP9W3ZA7MHDW8
---
# The local gate says when the NFS seed tests were skipped

## Review panel

none — approve if a one-target Makefile note is enough.

📍 homelab-preview-operator · 1 phase · next: Phase 1. Panel: backend (sonnet).

**Verdicts:** 1 approve-with-changes; findings 2, 4, 5 accepted; 1 rejected (a missing alpine image is pulled by `docker run`, not skipped); 3 carried (a hung daemon blocks the note).

## Goal

A laptop without a running docker daemon does not read the NFS seed-script tests as a pass: the local gate prints that they were skipped and why. CI is unchanged (it already fails the tests instead of skipping, `skipOrFailInCI`).

## Phases

- [x] Phase 1: `Makefile`: target `seed-test-note` prints a NOTE when `docker info` fails; `test`, `test-unit` and `test-integration` run it last.

## Non-goals

No note when `go test` itself fails (the failure is already visible). No change to the tests; they keep skipping (they need docker and alpine:3.21).

## Verification

1. input: `make seed-test-note` with docker stopped → expected: the NOTE line → actual: the NOTE printed, exit 0.
2. input: `make test-integration` with docker stopped → expected: NOTE is the last output line → actual: `ok internal/controller 10.3s`, then the NOTE, exit 0.
3. input: `make seed-test-note` with docker up → expected: no output → actual: none (stub `docker info` exiting 0), exit 0.

## Code review

Declared code review for homelab-preview-operator: none — one Makefile target.
<!-- panel: repos=homelab-preview-operator -->
