---
status: active
branch: prog/follow-ups/t233-teardown-snapshots-deleted-app-namespace
ticket: homelab:follow-ups/t233-teardown-snapshots-deleted-app-namespace
repos: [homelab-preview-operator]
adrs: []
---
# Delete the CNPG preview snapshot when the app namespace is gone

## Goal
`TeardownSnapshots` finds and deletes the CNPG preview VolumeSnapshot even when the app's production namespace has been deleted.

## Non-goals
Scoping snapshot names per app (they are keyed by PR number only, as today); RBAC changes (volumesnapshots list is already granted).

## Design
The clone labels the snapshot `preview.homelab/pr=<n>` and `preview.homelab/type=database`. On namespace NotFound, list VolumeSnapshots with those labels and delete the ones named `postgres-preview-pr-<n>`, whatever namespace they sit in. Other errors still requeue.

## Verification
New unit test: namespace absent, labelled snapshot in `db` is deleted; another PR's and an unlabelled one stay. `go test ./internal/controller`.

## Review panel
implementation-review at F4b.

## Results

`go test ./internal/controller -run Teardown` ok (146 s), with `TestTeardownSnapshotsNamespaceGoneDeletesLabelledCNPGSnapshot` (also asserting the labelled restore snapshot `postgres-preview-snapshot` stays) and `...ListErrorIsReturned`. implementation-review (opus): approve-with-changes; the two test gaps are fixed. Left as accepted in the plan: snapshot names are PR-keyed, so with several apps on one PR the fallback shares that existing key.
