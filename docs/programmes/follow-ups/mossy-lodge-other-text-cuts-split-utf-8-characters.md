+++
type = "task"
mode = "afk"
status = "closed"
blocked_by = []
repos = ["homelab-preview-operator"]
+++
# Other text cuts split UTF-8 characters

## Question

PR #78 fixed `truncateMessage` so it no longer splits a multibyte character. Four other helpers still cut text by bytes and can split one. Make each cut land on a rune boundary, keeping its byte cap, and test each with a multibyte input over the cap. Two of them keep the end of the text, so their cut must be fixed at the start of the kept part.

## Look at

- `truncate` in `internal/enrichment/client.go` (keeps the start).
- `statusError` in `internal/githubapp/client.go` (keeps the start).
- `TruncateLogTail` in `internal/previewcheck/eval.go` (keeps the end).
- The log tail cut in `internal/controller/migrationcheck_report.go` (keeps the end).
- PR #78: `truncateMessage` in `internal/controller/previewcheck_controller.go` uses `strings.ToValidUTF8`, with `TestTruncateMessage_CutsOnARuneBoundary`.

## Answer looks like

None of the four returns a split UTF-8 sequence, and each still stays within its byte cap. A table test per helper feeds a multibyte input over the cap and asserts `utf8.ValidString` on the result. `go test ./...` passes.

## Resolution

gist: `truncate`, `statusError`, `TruncateLogTail` and the check run text now drop the character a byte cut would split.

Each cut passes through the standard library's `ToValidUTF8`, as `truncateMessage` does since PR #78. The caps still apply to the kept input; `truncate` and `TruncateLogTail` still add their ellipsis on top. One table test per helper covers 1- to 4-byte characters at every cut offset. Before the edits, each failed on the 6 offsets that split a character.

Not covered: the pod log reader (`readContainer` in `internal/controller/previewcheck_logs.go`) has its own byte limit. On a pod with several containers it can split the last character of a log that then stays under the cap of `TruncateLogTail`, so nothing removes the partial character.
