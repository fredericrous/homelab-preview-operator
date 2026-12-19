---
phases: [1]
status: active
branch: prog/follow-ups/t113-oidc-helper-empty-env-name
repos: [homelab-preview-operator]
adrs: []
ticket: homelab:follow-ups/t113-oidc-helper-empty-env-name
plan-id: p-01MA6KFS8SHCG8KJ4H6Y9W6X5X
---
# withOIDCSecretRef returns early on an empty env name

## Review panel

👉 **Decide:** none — approve if an unset OIDC mapping leaving every env patch untouched is the right bet.
📍 homelab-preview-operator · 1 phase · next: Phase 1 (early return and test). Panel: backend, lang:go, tui, unix (all sonnet).
**Changed by review:** Verification names the input and expected result; the Phase 1 copy-before-return reason is stated; the test also pins `Value == "x"`.
**Verdicts:** round 1: 1 approve-with-changes, 3 approve; round 2: 4 approve; 1 optional test-name finding left out; words 252 → 294 (×1.17); remove 0, merge 0.
**Full reviews:** kept in the panel ledger; each seat's round-2 verdict is `approve`.


## Goal

`withOIDCSecretRef` (internal/controller/kustomization_patches.go, added by
t71 / operator PR 58) rewrites every env patch whose name equals `envName`.
When `EnvMapping.OIDCClientSecret` is unset, `envName` is empty, so the helper
rewrites any unnamed env patch. `buildEnvPatches` never emits an unnamed entry
today, so this is unreachable, but the helper should not depend on that. Return
early on an empty `envName`, so an unset mapping leaves the patches untouched.

## Phases

- [ ] Phase 1 — early return on an empty `envName`.
  `internal/controller/kustomization_patches.go`: in `withOIDCSecretRef`, after
  the copy (so the caller still gets a fresh slice, never an alias of its input),
  `if envName == "" { return out }`.
  `internal/controller/kustomization_patches_test.go`: the subtest "empty envName
  matches an unnamed entry only" becomes "empty envName leaves an unnamed entry
  alone": an unnamed entry keeps `ValueFrom == nil` and `Value == "x"`, and the named entry is
  untouched. The test's comment that called the old behaviour kept is removed.
  Existing `withOIDCSecretRef` subtests stay unchanged and green.

## Non-goals

No change to the Secret name, its key, the env var match, or the patch output
for any non-empty `envName`. `buildEnvPatches` is not changed to skip unnamed
entries. The duplicated Secret-name format in `preview_handler.go` is left for
a separate ticket.

## Verification

- `go test ./internal/controller/...` green, including the changed subtest.
- The changed subtest: input `[{Name:"",Value:"x"},{Name:"DB_HOST",Value:"db"}]` with envName `""` and prNumber `"42"`; expected both entries have `ValueFrom == nil` and the unnamed entry keeps `Value == "x"`. On the pre-change code `got[0].ValueFrom` is non-nil, so the subtest fails there and pins the new behaviour.
- `go vet ./...` clean. CI's lint runs on push.

## Code review
- homelab-preview-operator: backend, lang:go (unix, tui left out: no command-line or output change)

## Full reviews (reference)

- plan-review-backend: round 1 approve-with-changes (2 accepted, 1 rejected); round 2 approve.
- plan-review-language (go): round 1 approve (2 accepted); round 2 approve (1 optional name, rejected).
- plan-review-tui: round 1 approve; round 2 approve.
- plan-review-unix: round 1 approve; round 2 approve.
- Codex: not installed in this session.

<!-- panel: repos=homelab-preview-operator adds=lang:go reviewers=backend,lang:go,tui,unix body-sha=19b460177843 -->
