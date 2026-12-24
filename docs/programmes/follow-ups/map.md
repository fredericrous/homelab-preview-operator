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

## Not yet specified

## Out of scope
