+++
type = "task"
mode = "afk"
status = "closed"
blocked_by = []
repos = ["homelab-preview-operator"]
+++
# truncateMessage cuts Flux messages mid-character

## Question

`truncateMessage` in `internal/controller/previewcheck_controller.go` cuts by bytes, so a multibyte Flux message can be split in the middle of a UTF-8 character. Make the cut land on a rune boundary, keeping the result within the byte cap, and add a test with a multibyte message that asserts the stored message is valid UTF-8. This predates PR #74.

## Look at

- `internal/controller/previewcheck_controller.go`: `truncateMessage`, `maxCheckMessage`, `maxFailureMessageBytes`, `kustomizationFailure`.
- PR #74 (`notReadyDetail`, `TestReconcile_LongFluxMessageKeepsTheFixedParts`) for the existing test style.

## Answer looks like

`truncateMessage` never returns a split UTF-8 sequence and still returns at most the byte cap, with a test feeding a multibyte message over the cap and asserting `utf8.ValidString` on the result. `go test ./internal/controller/...` passes.

## Resolution

gist: `truncateMessage` now drops the character a byte cut would split, so stored messages stay whole and within the cap.

`truncateMessage` passes the cut text through `strings.ToValidUTF8`. In the stored status the old bug never showed as invalid UTF-8: JSON turns each split byte into U+FFFD, which also pushed the message over its cap. `TestReconcile_LongMultibyteFluxMessageIsNotSplit` therefore asserts no U+FFFD and the cap on both stored fields; `TestTruncateMessage_CutsOnARuneBoundary` asserts `utf8.ValidString` on the result itself.
