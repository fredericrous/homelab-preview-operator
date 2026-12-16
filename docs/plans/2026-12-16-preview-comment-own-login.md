---
canonical: homelab:docs/plans/2026-12-16-preview-comment-own-login.md
canonical-plan-id: p-01M9YNBGK4J3S61JG7NRXZXHHD
phases: [1]
status: done
branch: prog/agents-many-nodes/an-t245-preview-comment-own-login
repos: [homelab-preview-operator]
adrs: []
ticket: homelab:agents-many-nodes/an-t245-preview-comment-own-login
---
# The preview operator edits only its own PR comment

Pointer to the canonical plan in homelab. This repository carries Phase 1
only: `FindComment` matches a marker comment only when its author is the
token's own login (`GET /user`), failing closed when the login cannot be
read; tests; then release v0.14.0.

## Code review
- homelab-preview-operator: backend, lang:go (platform, unix, tui left out: no manifest, chart or command-line change, only the comment client and its tests)

## Verification

| Check | Input | Expected | Actual |
|---|---|---|---|
| Unit tests | `go test ./api/... ./internal/... -race` | pass, every Phase 1 case | pass (controller 16.6 s), incl. mixed-author list on both providers |
| Tests bite | author check to `if true`; return nil on first foreign marker | ownership test fails | `TestPostPRCommentOwnership` failed for each; file restored |

## Implementation review

- implementation-review (opus): round 1 approve-with-changes, 2 blocking fixed (close reason, swallowed test errors), Secret-name assert added (98k, 184 s); delta: `ctx` rename fixed (54k, 227 s); confirming delta approve-with-changes, plan-only items (62k, 21 s).
- deliberate: non-marker fixture comments carry no `user.login`: only marker comments are matched on author.
- backend (sonnet): approve-with-changes, 3 low fixed (UTF-8 cut, key-based log assert, bounded /user decode) (57k, 33 s); delta approve (27k, 16 s).
- lang:go (sonnet): approve-with-changes, 4 fixed; deliberate: no typed status error, no caller branches on it (40k, 21 s); delta approve (26k, 11 s).
