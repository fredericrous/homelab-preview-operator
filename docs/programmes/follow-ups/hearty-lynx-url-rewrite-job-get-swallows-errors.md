+++
type = "task"
mode = "afk"
status = "open"
blocked_by = []
repos = ["homelab-preview-operator"]
+++
# URL rewrite Job Get swallows errors

## Question

`runURLRewriteJob` (`internal/controller/config_volume.go`) checks whether the
rewrite Job already succeeded with a `Get`, and treats every error from it as
"no Job yet", not only NotFound. A Forbidden or a timeout then goes on to a
Create that hides the real cause. Should a non-NotFound error be returned?

## Look at

- `internal/controller/config_volume.go`, the first `h.client.Get` in `runURLRewriteJob`.
- `internal/controller/setup_split_test.go`: the `swallowedKind: "Job"` case pins today's behaviour, and its goldens change with a fix.

## Answer looks like

A one-line fix returning `fmt.Errorf(...)` when `!errors.IsNotFound(err)`, the
characterization goldens regenerated for the Job Get failure cases, and a test
that a Forbidden Get fails the reconcile. Found by the backend review of t177.
