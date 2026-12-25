+++
type = "task"
mode = "afk"
status = "open"
blocked_by = []
repos = ["homelab-preview-operator"]
+++
# Post the greensummit/push-gate status from CI

## Question

The repository is in `rnd` mode (`set mode rnd` in `greengate.conf`), where the decided rule `ci.mode-decides-green` makes a pull request green only when the commit status `greensummit/push-gate` on its head is success, and that status is posted only by CI's verify-only job after it verifies the head tree's push-gate attestations. No CI job posts it today, yet PR #71 and PR #73 merged on the three CI checks alone. How should CI's verify-only job post that status on each pull request?

## Look at

- `.github/workflows/pr.yml`: no step posts `greensummit/push-gate`. Its unread, fail-open "Attestation check" step (`greenharness/greensummit@v2`) was removed by f280 (PR #64): that action only skips work and never fails a job, so the verify-only job needs a check of its own that can fail.
- `greengate.conf` (`set mode rnd`), the decided rules `ci.mode-decides-green` and `ci.presence` (an `rnd` pull request runs only the verify-only job; the full check runs on merges to main) in `.adr/packs/decisions.pack`.
- PR #71 and PR #73: the checks each merged on, and whether a `greensummit/push-gate` status was on their head.

## Answer looks like

One pull request that adds CI's verify-only job, which verifies the head tree's push-gate attestations and posts a `greensummit/push-gate` status with an explicit success or failure conclusion on each pull request.

## Done when

- A pull request run shows a `greensummit/push-gate` status posted by the verify-only job, with an explicit conclusion.
- The job's check of the push-gate attestations is in the workflow, not only the status.
- On a pull request, `generated` and `validate` no longer run in `rnd` mode, and any check that main runs and the pull request does not moves to the verify-only job or to main.
- The repository's checks pass locally before the push.
