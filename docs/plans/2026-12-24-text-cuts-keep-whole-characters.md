---
status: done
branch: prog/follow-ups/mossy-lodge-other-text-cuts-split-utf-8-characters
ticket: homelab-preview-operator:follow-ups/mossy-lodge-other-text-cuts-split-utf-8-characters
repos: [homelab-preview-operator]
adrs: []
plan-id: p-01MAK6JFKNE38CXYYBX8R7PHZY
---
# Text cuts keep whole characters

## Review panel

👉 **Decide:** none — approve if dropping the cut character is better than splitting it.
📍 homelab-preview-operator · 1 phase · Phase 1 shipped · next: none. Panel: backend, lang:go, tui, unix (sonnet).
**Changed by review:** Goal narrowed to the helpers' own cuts; log reader named out of scope; exact output for the split-input case.
**Verdicts:** 4 approve-with-changes; round 2: 4 approve; 0 carried; words 526 → 583 (×1.11); remove 0, merge 0.

## Picture

```
keeps the start   a a [E2 82|AC] ...    cut inside the "€": drop E2 82
keeps the end     ... [E2|82 AC] a a    cut inside the "€": drop 82 AC
```
Either way the partial character goes, so the kept text only gets shorter and stays within its cap.

## Goal
A cut made by the four remaining helpers never splits a UTF-8 character, and each still keeps at most its byte cap of the input.

## Non-goals
No change to the caps, to the added `...`, `...\n` and code fences, or to where ASCII text is cut. `truncateMessage` was fixed in PR #78. No release. The pod log reader (`readContainer`) is not one of the ticket's four helpers: with several containers its smaller limits can split a character in a log that stays within the cap, so that split remains and is reported as a follow-up.

## Code review
- homelab-preview-operator: backend, lang:go (unix, tui left out: a controller, not a command line)

## Behaviour
- Text within the cap is returned as it is today.
- Longer text is cut at the cap, then the partial character at the cut is dropped: at the end of the kept part for `truncate` and `statusError`, at its start for `TruncateLogTail` and the check run text. Valid input loses at most 3 more bytes.
- `TruncateLogTail` still starts at the next line when the kept part has one, and still adds `...\n` on top of its cap, as today.

## Stock option
The standard library's `ToValidUTF8` (`strings`, `bytes`) does the work, as in `truncateMessage`; no hand-written rune loop and no shared helper for a one-line call. When a cut text already held invalid bytes, those are dropped too. That is wanted: the pod log reader's own byte limit can split the last character of a log, and a single-container log that hits this limit is normally over the cap of `TruncateLogTail`.

## Phases
- [x] Phase 1 — four edits, each with a table test over 1-, 2-, 3- and 4-byte characters (`x`, `é`, `€`, `🚀`) and every byte offset of the cut inside the character. Each test asserts `utf8.ValidString`, the byte cap with a lower bound of 3 bytes less, and that the kept text is a prefix (or suffix) of the input.
  - `internal/enrichment/client.go`: `truncate` returns `strings.ToValidUTF8(s[:n], "") + "..."`; test in `internal/enrichment/client_test.go`.
  - `internal/githubapp/client.go`: `statusError` cuts with `bytes.ToValidUTF8(snippet[:errBodyLimit], nil)`; test in `internal/githubapp/client_test.go`.
  - `internal/previewcheck/eval.go`: `TruncateLogTail` cuts with `strings.ToValidUTF8(s[len(s)-maxBytes:], "")`; test in `internal/previewcheck/eval_test.go`, on single-line input so the line search cannot hide the split, plus one case where the input itself ends in a split character, asserted against its exact expected output (`...\n` and the kept tail without the trailing partial bytes) instead of the suffix and lower-bound checks.
  - `internal/controller/migrationcheck_report.go`: `checkRunFor` cuts the tail with `strings.ToValidUTF8(tail[len(tail)-checkRunTextBytes:], "")`; test in `internal/controller/migrationcheck_probe_test.go` through `checkRunFor`, on the text inside the code fence.

## Verification
- New tests before the four edits → each fails with invalid UTF-8 on the offsets that split a character → each failed on 6 offsets (`truncate` returned `"…€\xe2\x82..."`), and the split-input case of `TruncateLogTail` failed too.
- `truncate`, 33 `€` at cap 32 → 10 whole `€` and `...` → `"€€€€€€€€€€..."`.
- `statusError`, 200 `€` at cap 512 → 170 whole `€` → 510 bytes, ending `"€€"`.
- `TruncateLogTail`, 33 `€` at cap 32 → `...\n` and 10 whole `€` → `"...\n€€€€€€€€€€"`.
- `checkRunFor`, a log tail of 3000 `€` at cap 8192 → 2730 whole `€` in the fence → 8190 bytes, starting `"€€"`.
- After the edits, `go test ./... -count=1` with the envtest assets → every package `ok` → all 5 packages with tests `ok`.
- `go build ./...`, `go vet ./...`, `make lint` → each exits 0 → each exited 0, lint reports 0 issues.

## Decision log
- 2026-12-24 — the ticket's "stays within its byte cap" is read as the cap on the kept input, since `truncate` and `TruncateLogTail` have always added their ellipsis on top of it and an existing test allows it.
- 2026-12-24 — the branch also refreshes the generated block of `AGENTS.md`, in its own commit, because a stale block rides the next task branch.

## Implementation review
- implementation-review: approve-with-changes; concrete output per helper and the closed status recorded here (85k, 38 s, opus).
- backend: approve (57k, 18 s, sonnet). lang:go: approve (52k, 14 s, sonnet).

## Outcome
Error snippets, stored log tails and check run text that these helpers cut now begin and end on a whole character.

## Full reviews (reference)

- backend: approve-with-changes (36k, 38 s), then approve (17k, 18 s). The reader-limit claim was false for multi-container pods; the split-input case needed its own expected value.
- lang:go: approve-with-changes (26k, 32 s), then approve (18k, 12 s). Same two findings.
- tui: approve-with-changes (26k, 37 s), then approve (17k, 16 s). Same first finding; asked for a `readContainer` edit, rejected as outside the ticket and reported as a follow-up.
- unix: approve-with-changes (22k, 40 s), then approve (17k, 13 s). Same as tui.
- codex: skipped (not run for four one-line edits).

<!-- panel: repos=homelab-preview-operator reviewers=backend,lang:go,tui,unix body-sha=d2f8a80ddfe0 -->
