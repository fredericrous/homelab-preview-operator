+++
type = "task"
mode = "afk"
status = "open"
blocked_by = []
repos = ["homelab-preview-operator"]
+++
# Re-run the skipped commit gates and one test

## Question

PR #71 reached main with its commit gates run without the host's slot wait, and with one test run skipped (the PR report does not name it). Run the commit gates and that test on origin/main, so the change is verified without the shortcut.

## Look at

- The PR #71 commit `0fba506` and the merge `d8381cc` on origin/main.
- The project's test and check commands in the repository's verification loop.

## Answer looks like

A Resolution that lists each command run on origin/main with its exit code. Each one passes, or it names the failing test and its output.
