---
status: done
branch: prog/follow-ups/t237-preview-operator-file-size-warnings
ticket: homelab:follow-ups/t237-preview-operator-file-size-warnings
repos: [homelab-preview-operator]
adrs: []
plan-id: p-01MB9T656WAJZS1B9DY53MDX2M
---
# Forge comment client gets its own package

## Review panel
📍 homelab-preview-operator · 1 phase · 547 words · next: merge; the Resolution then lands in homelab. Panel: backend (sonnet-5-6).
**Verdicts:** 1 approve-with-changes; 2 carried; words 430 → 547 (×1.27).
👉 **Decide:** none — approved by the programme (a ticket run).
**Changed by review:** sources named; size warnings expected in both packages; `go doc` surface check added.
Round 1: architect, backend, lang:go, po, tui, unix (sonnet). codex (gpt, high): approve, no findings.

## Picture
```
before                              after
internal/controller                 internal/controller
  reconciler ─┐                       reconciler ──▶ forgecomment.Post
  forge_, gitea_, github_comment.go                       │
  (REST, token: all visible)          internal/forgecomment
                                        REST, token, ownership: unexported
```

After the move the reconciler reaches the forge only through the exported surface of `forgecomment`.

## Goal
The PR-comment client (GitHub and Gitea/Forgejo REST) moves out of `internal/controller` into `internal/forgecomment`. The reconciler can then reach only `Config`, `Post`, `APIBaseURLFromCloneURL` and the two provider names. The REST types, the token lookup, the ownership check and the comment body become invisible to it. This is the one split taken for the `controller` package-group warning. It does not clear it (7103 lines drops to about 6730); the rest is a recorded partial boundary. Behaviour is unchanged.

## Non-goals
- `githubapp` (421 lines) and `previewcheck` (388 lines): no change, each is already one cohesive package behind a narrow surface.
- The rest of `controller`: recorded partial boundary. The CNPG clone keeps its single entry point (`cloneCNPGFromSnapshot` with `cnpgClone`) in the package, because its teardown names and labels live in the reconcilers and `createOrUpdate` is `PreviewHandler`'s.
- The function-length waivers in `config_volume.go` and `preview_handler.go` (t177).
- No `holds-until:` size waiver.

## Code review
- homelab-preview-operator: backend, lang:go, unix (tui left out: no CLI output or flag change)

## Stock option
None, because no new code is written: the operator's own forge client moves between packages. Adopting a published SDK (`go-github`, the Gitea SDK) would add two dependencies to replace about 370 working, tested lines, and is not what this ticket asks.

## Behaviour
Unchanged: same HTTP requests, same comment body and marker, same errors and log lines, same `--git-provider` values and default.

Exported surface of `forgecomment`: `Config{Provider, APIBaseURL, Repo}`, `Post(ctx, k8sClient, tokenRef, forge, prNumber, appName, previewURL, log)`, `APIBaseURLFromCloneURL`, `ProviderGitHub`, `ProviderGitea`. Everything else stays unexported. `ForgeConfig` becomes `forgecomment.Config` and `PostPRComment` becomes `forgecomment.Post`.

## Phases
- [x] Phase 1 — move the client and its tests, point the callers at it: `internal/forgecomment/comment.go` (from `internal/controller/forge_comment.go`), `internal/forgecomment/gitea.go` (from `internal/controller/gitea_comment.go`), `internal/forgecomment/github.go` (from `internal/controller/github_comment.go`), with `internal/controller/gitea_comment_test.go` and `internal/controller/github_comment_test.go` moved to the new test files, `internal/forgecomment/comment_test.go`, `internal/forgecomment/gitea_test.go`, `internal/forgecomment/github_test.go`, `internal/controller/kustomization_controller.go`, `internal/controller/forge_comment_test.go` (keeps the reconciler's `shouldPostComment` and `forgeConfig` tests, with `forgeScheme` and `previewKustomization`; `forgecomment` tests get their own corev1-only scheme helper, take `serveUser`, `testTokenRef` and `captureSink`, and `typeName` returns `*forgecomment.` names), `cmd/main.go`

## Verification
- `go build ./...`, `go vet ./...`, `make lint`, `go test ./internal/forgecomment/ ./internal/controller/ ./cmd/...` pass; the test function names before and after are the same set.
- `go doc ./internal/forgecomment` lists only `Config`, `Post`, `APIBaseURLFromCloneURL`, `ProviderGitHub` and `ProviderGitea`; any other symbol is a failure.
- The moved tests drive `Post` against a fake forge (`httptest`): create, update, ownership, token not echoed.
- `greenspotter size --tree` shows the new `controller` line count and the `forgecomment` line count. Both are expected to warn (`forgecomment` starts at about 370, over the 300 mark): record the real numbers, and `forgecomment` as a recorded partial boundary, one client behind one entry point.
- The ticket's Resolution (homelab, `docs/programmes/follow-ups/t237-preview-operator-file-size-warnings.md`) gives one answer each for `controller`, `githubapp` and `previewcheck`, with the new size lines.

## Verification results (2027-01-02, relais run-6640ac4e3f300-6c59, commit 78793ea2)
- `go build ./...`, `go vet ./...`: expected pass; passed. `make lint`: expected pass; passed (37 s).
- Test names in `controller` before (182) against `controller` + `forgecomment` after: expected the same set; identical.
- `go doc -all ./internal/forgecomment`: expected five symbols; `Config`, `Post`, `APIBaseURLFromCloneURL`, `ProviderGitHub`, `ProviderGitea`, nothing else.
- Moved tests drive `Post` against an `httptest` forge (create, update, ownership, token not echoed): expected pass; passed in the `go test` run below.
- `greenspotter size --tree`: `controller` 7126 -> 6754 (still warns); `forgecomment` new at 377 (warns, as expected); `githubapp` 421 and `previewcheck` 388 unchanged.

- `go test -count=1 ./internal/forgecomment/ ./internal/controller/ ./cmd/...` on the code committed as `e845097c` (commit gates run no tests here, `mode rnd`): expected all ok; `ok internal/forgecomment 0.122s`, `ok internal/controller 10.220s`, `ok cmd 0.086s`. `make lint` passed again.

## Implementation review
- implementation-review (opus): approve-with-changes twice; parameter name restored, test run recorded, plan closed; 138k/64 s, 74k/51 s.
- backend: approve; 63k/29 s. unix: approve; 73k/13 s.
- lang:go: approve-with-changes, both fixed (doc, `client.Reader`), delta approve; 57k/21 s, 19k/7 s.

## Answers per group
- `controller`: split (`forgecomment`); the rest a recorded partial boundary, and the CNPG clone not yet: its teardown names live in the reconcilers and `createOrUpdate` is `PreviewHandler`'s.
- `forgecomment`: no change; one client behind one entry point, 77 lines over the mark.
- `githubapp`: no change; one cohesive package (App auth and check runs) behind a narrow surface.
- `previewcheck`: no change; one file of pure verdict logic, nothing a split would hide.

## Decision log
- 2027-01-02 — split the forge client rather than the CNPG clone, because the client already has one caller and one entry, while moving the clone needs teardown naming moved with it.

## Full reviews (reference)
Round 1: architect approve-with-changes (40k, 40 s): sources missing, size claim contradictory, shared test helper. backend approve-with-changes (49k, 51 s): same, plus no surface check. lang:go approve-with-changes (55k, 36 s): same, plus lint. po approve-with-changes (35k, 29 s): size claim, Goal overstated, sources. tui approve-with-changes (39k, 22 s): sources. unix approve (33k, 14 s). All accepted.
Round 2: backend approve-with-changes (53k, 33 s): all resolved; carried: use `go doc -all`, and the homelab Resolution is docs only.

<!-- panel: repos=homelab-preview-operator adds=contract reviewers=architect,backend,lang:go,po,tui,unix body-sha=efca572eeca8 -->
