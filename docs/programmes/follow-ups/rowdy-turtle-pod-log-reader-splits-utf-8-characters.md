+++
type = "task"
mode = "afk"
status = "open"
blocked_by = []
repos = ["homelab-preview-operator"]
+++
# Pod log reader splits UTF-8 characters

## Question

The pod log reader (`readContainer` in `internal/controller/previewcheck_logs.go`) has its own byte limit. On a pod with several containers it can cut the last character of a log in half. The log then stays under the cap of `TruncateLogTail`, so nothing removes the partial character. Make the reader's cut land on a rune boundary, keeping its byte cap, and add a table test with a multibyte log over the cap that asserts `utf8.ValidString` on the result. Follow the approach of PR #81 (`ToValidUTF8`).

## Look at

- `readContainer` in `internal/controller/previewcheck_logs.go`.
- `TruncateLogTail` in `internal/previewcheck/eval.go`, to see what cap applies after the reader.
- PR #81 (`internal/enrichment/client.go`, `internal/githubapp/client.go`, `internal/previewcheck/eval.go`, `internal/controller/migrationcheck_report.go`): the same cut fixed in the other helpers, with its table tests.

## Answer looks like

`readContainer` returns no split UTF-8 sequence on a multi-container pod, still stays within its byte cap, and a table test with a multibyte log over the cap asserts `utf8.ValidString` on the result. `go test ./...` passes.
