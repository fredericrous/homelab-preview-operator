---
status: active
branch: prog/follow-ups/f283-homelab-preview-nfs-seed-tests-skip-locally
ticket: decisions:follow-ups/f283-homelab-preview-nfs-seed-tests-skip-locally
repos: [homelab-preview-operator]
phases: [1]
---
# The local gate says when the NFS seed tests were skipped

## Goal

A laptop without a running docker daemon does not read the NFS seed-script tests as a pass: the local gate prints that they were skipped and why. CI is unchanged (it already fails the tests instead of skipping, `skipOrFailInCI`).

## Steps

1. Makefile: target `seed-test-note` prints a NOTE when `docker info` fails; `test` and `test-unit` run it last.

## Non-goals

No change to the tests; they keep skipping (they need docker and alpine:3.21).

## Verification

1. input: `make seed-test-note` with docker stopped → expected: the NOTE line → actual: the NOTE printed, exit 0.
2. input: `make seed-test-note` with docker up → expected: no output → actual: none (stub `docker info` exiting 0), exit 0.

## Code review

Declared code review for homelab-preview-operator: none — one Makefile target.
