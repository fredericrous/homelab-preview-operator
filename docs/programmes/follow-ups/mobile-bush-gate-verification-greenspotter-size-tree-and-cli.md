+++
type = "task"
mode = "afk"
status = "open"
blocked_by = []
repos = ["homelab-preview-operator"]
+++
# Gate verification: greenspotter size-tree and cli-probe

## Question

Why did the `greenspotter-size-tree` gate fail on the push of PR #71 (branch `prog/follow-ups/oval-brick-reword-the-observedat-doc-and-gate-detail`), and does `greenspotter-cli-probe`, which was deferred on that push, pass when run on main? Both only warn, so this decides whether the failure is a real size regression.

## Look at

- The gate output of the PR #71 push: the `greenspotter-size-tree` failure and the deferred `greenspotter-cli-probe`.
- The commit `0fba506` and the merge `d8381cc` on origin/main, the size-tree and cli-probe measures they touch.

## Answer looks like

A Resolution that names the failing size measure, its cause, and whether it is a real regression. It also records the `greenspotter-cli-probe` result on origin/main with its exit code. If the regression is real, the `gist:` line proposes the fix as a follow-up.
