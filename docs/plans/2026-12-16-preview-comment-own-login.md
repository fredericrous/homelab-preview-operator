---
canonical: homelab:docs/plans/2026-12-16-preview-comment-own-login.md
canonical-plan-id: p-01M9YNBGK4J3S61JG7NRXZXHHD
phases: [1]
status: active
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
