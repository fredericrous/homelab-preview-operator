+++
type = "task"
mode = "afk"
status = "closed"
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

## Resolution

gist: not a regression: size-tree fails on three package groups that were over 300 lines before PR #71, which left the counts unchanged; cli-probe exits 0 on main because no CLI program is declared.

**The failing measure** is the package-group signal of `greenspotter size --tree` (ADR-0089): each top-level package under `internal` with 300 or more production lines is a finding, and any finding exits 1. The other tree signal, the count of files over 1000 lines, did not rise (1 file). Measured on 2026-12-24 with greenspotter 0.24.0, one detached worktree per commit:

| commit | controller | githubapp | previewcheck | files over 1000 | exit |
|---|---|---|---|---|---|
| `794acb0`, main before PR #71 | 7058 | 421 | 388 | 1 | 1 |
| `524f6d6`, the pushed head of PR #71 | 7058 | 421 | 388 | 1 | 1 |
| `d8381cc`, the merge of PR #71 | 7058 | 421 | 388 | 1 | 1 |
| `e0a31f8`, origin/main now | 7066 | 421 | 388 | 1 | 1 |

**The cause** is that the group signal is an absolute limit, not a comparison with the merge-base. The same three groups were over it at the pilot on 2026-11-30 (6696, 421 and 389 lines), so the gate fails on every push that runs it. In production Go code, PR #71 replaced one line in `previewcheck_types.go` and one in `previewcheck_controller.go`. The 8 lines `controller` gained since came after PR #71.

The land output of PR #71 that is still on record says only `gate pre-push-greenspotter-size-tree did not pass (failed)` and `gate pre-push-greenspotter-cli-probe did not pass (deferred)`; the findings above come from running the command again on the pushed commit.

**`greenspotter cli-probe`** on origin/main `e0a31f8`: exit 0, `cli-probe: no [cli] programs declared`. It passes because it has nothing to probe: `greenspotter.toml` has only a `[size]` section. It was deferred on the push because the host was busy, not because of a fault.

No new fix is proposed. Two open tickets already hold the standing finding: homelab follow-ups `t237-preview-operator-file-size-warnings` (split the groups or accept the threshold) and decisions follow-ups `f218-size-package-signal-only-new-groups` (report only new or grown groups).
