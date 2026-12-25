---
status: done
plan-id: p-01MA6Y8YXJKN25YNBZFZFRVT5R
branch: prog/follow-ups/t114-oidc-secret-name-single-source
repos: [homelab-preview-operator]
adrs: []
ticket: homelab:follow-ups/t114-oidc-secret-name-single-source
---
# One function and one key constant for the OIDC client Secret name

## Review panel

👉 **Decide:** none — approve if the Secret name and key render byte-identical for every PR number.
📍 homelab-preview-operator · 1 phase · 1 PR · next: Phase 1. Panel: backend, go, platform, tui, unix (all sonnet).
**Changed by review:** the OIDCClient `secretRef` joins the single key (preview_handler.go:446-449); a key-grep row added; the tests-unchanged check uses the merge-base.
**Verdicts:** round 1: 3 approve-with-changes, 2 approve; round 2: 5 approve; 4 low findings carried into implementation; words 294 → 360 (×1.22).

## Goal

The OIDC client Secret name `preview-oidc-client-secret-<prNumber>` and its
key `client_secret` are written in two places today: the Secret is created in
`internal/controller/preview_handler.go` (`oidcSecretName`), and the env
`SecretKeyRef` that points at it is built in
`internal/controller/kustomization_patches.go` (`withOIDCSecretRef`). Both
sites must derive the name from one function and the key from one constant,
so a rename cannot leave the reference and the Secret disagreeing.

Ticket t114 answers: "Both files use the one function and constant, tests
unchanged and green, merged." Behaviour is unchanged: the same Secret name
and key are produced for every PR number.

## Phase 1

- In `internal/controller/kustomization_patches.go`, add
  `oidcClientSecretKey = "client_secret"` and
  `oidcClientSecretName(prNumber string) string`, returning
  `fmt.Sprintf("preview-oidc-client-secret-%s", prNumber)`.
- `withOIDCSecretRef` uses both in its `SecretKeyRef`.
- `preview_handler.go` (the Secret creation near line 424) uses
  `oidcClientSecretName(prNumber)` and `oidcClientSecretKey` for the Secret
  name and its `StringData` key. The OIDCClient `spec.secretRef` (near lines
  446-449) uses the same name variable and `oidcClientSecretKey` instead of
  the literal `"client_secret"`, so the CR reference cannot drift from the
  Secret it names.
- Out of scope: the unsuffixed `preview-oidc-client-secret` base name passed
  to `secretEnvPatch` in `buildEnvPatches` (around line 908). It is a
  different name shape and a different path; changing it would change
  behaviour and is not part of this ticket. Its key literal `"client_secret"`
  (in `preview_handler.go`) takes `oidcClientSecretKey` too: same key, no
  behaviour change.
- No test file changes. The existing literal-string assertions in
  `kustomization_patches_test.go` stay as they are and pin the format.

## Code review
- homelab-preview-operator: lang:go

## Verification

| Check | Input | Expected | Actual |
|---|---|---|---|
| Build and vet | `go vet ./internal/controller/` | no output | no output |
| Unit tests | `go test ./api/... ./internal/... ./cmd/... -race` | pass, tests unmodified | ok (274.8s), no test file touched; PR `7` → `preview-oidc-client-secret-7`, key `client_secret` (`kustomization_patches_test.go:390`, `:393`); PR `42` → `preview-oidc-client-secret-42` (`:419`); Secret and `secretRef` side checked by reading the substitution (no test pins `setupOIDC`) |
| Tests unchanged | `git diff --stat $(git merge-base origin/main HEAD) -- "*_test.go"` | empty | empty |
| Single source (name) | `grep -rn 'preview-oidc-client-secret-%s' internal/` | only the helper's format string | `kustomization_patches.go:523` only |
| Single source (key) | `grep -rn '"client_secret"' internal --include='*.go' --exclude='*_test.go'` | only the `oidcClientSecretKey` definition | `kustomization_patches.go:517` only |

## Implementation review

- implementation-review: round 1 approve-with-changes, 3 low (comment overstated, test row thin, status); comment narrowed, row and status fixed; Delta approve-with-changes, plan-only items fixed here (75k+26k, 35s+19s).
- lang:go: round 1 approve-with-changes, 1 low (same comment), fixed; Delta approve (45k+15k, 29s+9s).
- Not in scope, filed as a follow-up: `appAndOIDCEnvPatches` emits the unsuffixed `preview-oidc-client-secret`, which `patchDeployment` applies without `withOIDCSecretRef`.

## Full reviews (reference)

- backend: round 1 approve-with-changes (medium: secretRef key literal); round 2 approve.
- lang:go: round 1 approve-with-changes (medium: secretRef key literal; low helper test rejected, it breaks tests-unchanged); round 2 approve.
- platform: round 1 approve-with-changes (medium: secretRef key literal); round 2 approve.
- tui: round 1 approve, no findings; round 2 approve.
- unix: round 1 approve, no findings; round 2 approve.
- Carried into implementation (low): the Out-of-scope wording at the 908 key literal; the key grep may need a justified extra match; the test-diff check.

<!-- panel: repos=homelab-preview-operator adds=lang:go reviewers=backend,lang:go,platform,tui,unix body-sha=efc71496f4e3 -->
