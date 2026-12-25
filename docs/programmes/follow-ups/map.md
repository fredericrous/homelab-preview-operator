+++
status = "standing"
+++

# Follow-ups

## Destination

A standing map for follow-up work noticed while doing other tasks in this repository.

## Notes

Tickets are filed from the greenharness inbox.

## Decisions so far

- mobile-bush (PR #77, closed): the `greenspotter-size-tree` failure is not a regression. Three package groups (`controller`, `githubapp`, `previewcheck`) were already over the absolute 300-line limit, and PR #71 left their counts unchanged. `greenspotter-cli-probe` exits 0 on main because no CLI program is declared. The standing warning is covered by homelab `t237-preview-operator-file-size-warnings` and decisions `f218-size-package-signal-only-new-groups`. Landing the held PR #75 is filed as ripe-kettle.
- firm-monk (PR #73, closed): on origin/main at 665ad0b, `gofmt`, `go vet`, the full `go test ./...` and `greengate run --all-files` pass, and the manifests match the Go types. The skipped test was not named, so the whole suite ran. The missing `greensummit/push-gate` CI status is filed as elfin-crow.
- ripe-kettle (PR #75, closed): PR #75 rebased on origin/main and merged on green, with no waiver and no split; the stale worktree `/private/tmp/hpo-fold-firm-monk` is removed.

## Not yet specified

## Out of scope
