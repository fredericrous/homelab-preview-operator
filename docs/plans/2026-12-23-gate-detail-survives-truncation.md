---
status: active
branch: prog/follow-ups/frank-goat-flux-status-message-truncates-the-gate-detail
ticket: homelab-preview-operator:follow-ups/frank-goat-flux-status-message-truncates-the-gate-detail
repos: [homelab-preview-operator]
adrs: []
plan-id: p-01MAHX4Q0K4K1BDESXPDV642KH
---
# Keep the transition time under the message cap

## Review panel

👉 **Decide:** none — growth past ×1.25 kept (inconclusive clauses), `decided-by: agent (ADR-0080)`.
📍 homelab-preview-operator · 1 phase · next: Phase 1. Panel: backend, lang:go, tui, unix (sonnet).
**Changed by review:** live inconclusive clauses also go first; stronger test; `make lint`.
**Verdicts:** 3 approve-with-changes, 1 approve; round 2: 2 approve-with-changes; 2 carried; words 241 → 344 (×1.43).

## Picture

```
now    not Ready: <reason>: <message> (... transitioned at T ...)
                                                ^ cap 4096 cuts T off
after  not Ready: <reason> (... transitioned at T ...): <message>
                                                ^ cap cuts message only
```
Only the order changes; the fixed parts go first.

## Goal
A Ready=False gate detail keeps its fixed parts (reason, transition time, inconclusive clause) in `status.message` whatever the length of the Flux message.

## Non-goals
No change to `truncateMessage`, `maxCheckMessage` or `maxFailureMessageBytes`. No release.

## Code review
- homelab-preview-operator: backend, lang:go (unix, tui left out: a controller, not a command line)

## Behaviour
- Latched-failure detail: `preview Kustomization is not Ready: <reason> (that Ready=False last transitioned at <RFC3339>; Ready is Unknown between retries): <message>`.
- Live inconclusive details put the fixed clause first: `preview Kustomization is not Ready: <reason> (inconclusive, not the PR's fault): <message>` and `preview Kustomization is not Ready: <reason> (it attempted "<attempted>", not the requested revision "<revision>"; inconclusive): <message>`. The plain live detail is unchanged.

## Phases
- [ ] Phase 1 — in `internal/controller/previewcheck_controller.go` (`judgeKustomization`), move the parenthesised clause before the Flux message, and in `kustomizationReadyFalse` move both inconclusive clauses before it; in `internal/controller/previewcheck_controller_test.go`, add a test that runs the latched path with a Ready=False message of at least 4096 bytes and asserts `Status.Message` contains the reason and `that Ready=False last transitioned at <RFC3339>`, and that the phase is Failed, the start of the Flux message follows `between retries): `, and `Status.Message` is exactly `maxCheckMessage` bytes ending in `...`, and that the recorded Warning Event contains the transition time; and for each of the two inconclusive details, a case with an equally long message asserting the clause survives in `Status.Message`.

## Verification
- The new tests before the controller edit → fail on the missing transition time and clauses.
- After the edit, `go test ./internal/controller/... -count=1` (with envtest assets) → exit 0.
- `go build ./... && go vet ./...` → exit 0.
- `make lint` (pinned golangci-lint, as CI runs it) → exit 0.

## Full reviews (reference)

Carried into implementation: update the `"(inconclusive)"` assertion in
`previewcheck_controller_test.go` to `"; inconclusive)"` (backend, lang:go, medium);
the picture omits the live path (backend, low).

- backend: approve-with-changes (28k, 25 s), then approve-with-changes (32k, 26 s).
- lang:go: approve-with-changes (33k, 34 s), then approve-with-changes (26k, 24 s).
- tui: approve-with-changes (30k, 29 s): inconclusive clauses truncated too; assert the Event.
- unix: approve (27k, 23 s).
- codex: skipped (not run for a two-line reorder).

<!-- panel: repos=homelab-preview-operator reviewers=backend,lang:go,tui,unix body-sha=39bdf717c992 -->
