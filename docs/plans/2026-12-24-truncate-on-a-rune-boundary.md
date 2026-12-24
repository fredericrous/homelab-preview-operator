---
status: done
branch: prog/follow-ups/nifty-honey-truncatemessage-cuts-flux-messages-mid-character
ticket: homelab-preview-operator:follow-ups/nifty-honey-truncatemessage-cuts-flux-messages-mid-character
repos: [homelab-preview-operator]
adrs: []
plan-id: p-01MAK0HN3M6QJYBDR0MJV1VNX0
---
# Truncate on a rune boundary

## Review panel

👉 **Decide:** none — approve if a dropped partial character is better than U+FFFD.
📍 homelab-preview-operator · 1 phase · Phase 1 shipped · next: none. Panel: backend, lang:go, tui, unix (sonnet).
**Changed by review:** reconcile test asserts no U+FFFD and the cap, since JSON hides split bytes; stricter table test.
**Verdicts:** 4 approve-with-changes; round 2: 4 approve; 0 carried; words 316 → 398 (×1.26, fixes of an unverifiable test).

## Picture

```
cap        ........|          bytes kept before "..."
now    ... a  [E2 82|AC]      cut inside the 3-byte "€": invalid UTF-8
after  ... a |[E2 82 AC]      cut moves back to the start of the "€"
```
The cut moves back by at most 3 bytes, so the result stays within the cap.

## Goal
`truncateMessage` never splits a UTF-8 character of a Flux message, and still returns at most the byte cap.

## Non-goals
No change to the caps, to the `...` suffix, or to the other packages' own truncation helpers. No release.

## Code review
- homelab-preview-operator: backend, lang:go (unix, tui left out: a controller, not a command line)

## Behaviour
- A message within the cap is returned unchanged.
- A longer valid UTF-8 message is cut at the last rune boundary at or before `max-3` bytes, then gets `...`. The result is valid UTF-8 and `max-3` to `max` bytes long. An ASCII message is cut exactly where it is today.

## Stock option
The standard library's `strings.ToValidUTF8` does the work; no hand-written rune loop. On input that is already invalid UTF-8 it also drops the invalid bytes, which a status string must not hold anyway.

## Phases
- [x] Phase 1 — in `internal/controller/previewcheck_controller.go`, make `truncateMessage` return `strings.ToValidUTF8(s[:max-3], "") + "..."`, which drops the partial character the cut leaves; in `internal/controller/previewcheck_controller_test.go`, add a table test over the byte offsets of 2-, 3- and 4-byte characters asserting `utf8.ValidString`, a length from `max-3` to `max` bytes, the `...` suffix, that the text before it is a prefix of the input, and that an input within the cap comes back unchanged, and a reconcile test that feeds an over-cap multibyte Flux message (repeated `€`, run with 0, 1 and 2 leading pad bytes so the cut splits a character whatever the prefix length) and asserts, on the stored `Status.Message` and on `LastKustomizationFailure.Message`, that there is no `utf8.RuneError` and that `len` is within the cap. `utf8.ValidString` alone cannot fail there: the client's JSON round-trip replaces invalid bytes with U+FFFD.

## Verification
- New tests before the controller edit → the table test failed with invalid UTF-8 (`"...€\xe2\x82..."`) on the 6 offsets that split a character; the reconcile test failed on all 3 offsets (U+FFFD in a stored message, 4098 or 4100 bytes).
- Ready=False message of 4096 `€` (12288 bytes), reconciled → expected `lastKustomizationFailure.message` whole and at most 4096 bytes → 4095 bytes ending `€€...`, no U+FFFD (before the fix: 4098 bytes ending in U+FFFD and `...`). `status.message` → 4096 bytes, same ending.
- After the edit, `go test ./internal/controller/... -count=1` (envtest assets) → `ok`.
- `go build ./...`, `go vet ./...`, `make lint` → each exited 0.

## Decision log
- 2026-12-24 — the branch also refreshes `.adr/packs/decisions.pack` with `greentopo add`, in its own commit, because a vendored pack that is behind rides the next task branch.

## Implementation review
- implementation-review: approve-with-changes; concrete stored value and the pack refresh recorded here (76k, 25s).
- backend: approve (58k, 23s). lang:go: approve (41k, 23s).

## Outcome
A Flux message cut at the cap ends on a whole character, in the recorded failure and in `status.message`.

## Full reviews (reference)

- backend: approve-with-changes (41k, 52 s), then approve (28k, 26 s). `utf8.ValidString` cannot fail on a stored field; the obvious input lands on a boundary.
- lang:go: approve-with-changes (34k, 49 s), then approve (19k, 23 s). Same, plus the `max-3` lower bound and the unchanged case.
- tui: approve-with-changes (19k, 41 s), then approve (10k, 10 s). Same as backend.
- unix: approve-with-changes (19k, 21 s), then approve (10k, 8 s). Same as backend.
- codex: skipped (not run for a one-line change).

<!-- panel: repos=homelab-preview-operator reviewers=backend,lang:go,tui,unix body-sha=3dd152aa62f3 -->
