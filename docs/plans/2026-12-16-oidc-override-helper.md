---
phases: [1]
status: done
branch: prog/follow-ups/t71-preview-operator-oidc-override-helper
repos: [homelab-preview-operator]
adrs: []
ticket: homelab:follow-ups/t71-preview-operator-oidc-override-helper
plan-id: p-01M9ZVD8QY8XT3VC46WR4CA91B
---
# One helper for the OIDC secret override

## Review panel

👉 **Decide:** none — approve if one helper beats two identical ten-line loops.
📍 homelab-preview-operator · 1 phase · next: Phase 1. Panel: backend, lang:go, tui, unix (sonnet), codex.
**Changed by review:** plain-builder test written first; helper cases pinned; `make lint` row.
**Verdicts:** 4 approve, codex approve; 1 carried; words 251 → 327 (×1.30, test additions fix an unverified claim); remove 0, merge 0.

## Picture

```
 today                          after this plan
 -----                          ---------------
 helmAppPatches  -> [loop]      helmAppPatches  -+
 plainAppPatches -> [loop]      plainAppPatches -+-> withOIDCSecretRef
```

The OIDC secret override used to be written twice, once in each patch
builder; after this plan both builders call one helper.

## Goal

`helmAppPatches` and `plainAppPatches` (split out in PR #54) each carry the
same loop that points the env var named by `EnvMapping.OIDCClientSecret` at
the operator-created Secret `preview-oidc-client-secret-<pr>` (key
`client_secret`). Fold that loop into one helper both call, behaviour
unchanged. Purpose: the Secret name and key are a contract with the
operator that creates the Secret, so they belong in one place. The map `follow-ups` has no Goal anchor.

## Phases

- [x] Phase 1 — fold the two copies into one helper.
  `internal/controller/kustomization_patches.go`,
  `internal/controller/kustomization_patches_test.go`.
  Add `withOIDCSecretRef(envPatches []EnvPatch, envName, prNumber string) []EnvPatch`
  holding the loop as written on a returned copy, and call it from both functions in place of
  the two copies. Tests: the helper rewrites the match to Secret
  `preview-oidc-client-secret-<pr>`, key `client_secret`, keeps the others,
  and covers no match and an empty `envName`; a plain-deployment
  `buildAllPatches` test with `OIDCClientSecret` set, written first and green
  on the old code (the Helm path is `TestBuildAllPatchesHelmWithEnvMapping`).
  Existing tests stay unchanged and green.

## Non-goals

No change to the Secret name, its key, the env var match or patch output.
`preview_handler.go` and other duplication are left alone.

## Code review
- homelab-preview-operator: backend, lang:go (unix, tui left out: no command-line or output change)

## Verification

| Check | Input | Expected | Actual |
|---|---|---|---|
| Helper test (gate) | `go test ./internal/controller -run TestWithOIDCSecretRef` | pass | ok, 3 subtests, input slice unchanged |
| Unit tests (gate) | `go test ./api/... ./internal/... ./cmd/...` | pass, existing tests unmodified | ok, 347 PASS, 3 env-gated SKIPs; test diff only adds |
| Both builders | `go test ./internal/controller -run TestBuildAllPatches` | Helm and plain output name `preview-oidc-client-secret-<pr>` | ok on origin/main's code and on the branch; mutant (plain call removed) fails `TestBuildAllPatchesPlainWithEnvMapping` |
| Vet | `go vet ./...` | clean | clean |
| Lint | `make lint` | 0 issues | not run locally: the pinned golangci-lint 2.11.4 (go1.26 build) panics on this host's go1.27.5 stdlib; CI's `make lint` in pr.yml is the check |

## Implementation review

- implementation-review (opus): approve, no findings; helper matches both removed loops.
- code-review-backend (sonnet): approve. One low finding, declined: the empty-`envName` subtest records the existing behaviour on purpose, because the plan forbids a behaviour change.
- code-review-language lang:go (sonnet): approve-with-changes, all low, all declined. Ownership of the slice: both callers pass a fresh `buildEnvPatches` slice. Shared name and key constants: the other user, `preview_handler.go`, is a non-goal. The empty-`envName` guard would change behaviour. `strings.Contains` on YAML is the file's existing style.
- Implementation review (opus, with brief) round 1: approve-with-changes. Blocking: the helper mutated its argument (`values.immutable-by-default`), so it became `withOIDCSecretRef`, which returns a copy and has a test that the input is unchanged. Low: the suite rows are now labelled as gates.
- Profiles with briefs: backend approve (the shared Secret-name constant with `preview_handler.go` goes to the follow-up); lang:go approve.
- Open follow-up: whether an unset `OIDCClientSecret` should skip the override instead of matching an unnamed env patch.

## Full reviews (reference)

- backend (sonnet): r1 approve-with-changes (26k, 14 s): #1 verify both builders, accepted; #2 pin helper cases, rejected as a duplicate of lang:go#2. r2 approve (28k, 7 s): #1 [low] name the plain test `TestBuildAllPatchesPlainWithEnvMapping` so the `-run` prefix catches it, carried into implementation.
- lang:go (sonnet): r1 approve-with-changes (27k, 20 s): plain-deployment builder test (medium), helper cases, purpose sentence, lint row, all accepted. r2 approve (29k, 6 s).
- tui (sonnet): r1 approve (20k, 10 s): diff the two loops first, rejected (read: identical apart from the comment). r2 approve.
- unix (sonnet): r1 approve (21k, 10 s): #1 duplicate of lang:go#1; #2 aliasing, rejected (helper mutates in place like the loop). r2 approve.
- codex: approve, no findings.

<!-- panel: repos=homelab-preview-operator reviewers=backend,lang:go,tui,unix,codex body-sha=e4056c54b7f5 -->
