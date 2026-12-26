---
canonical: homelab:docs/plans/2026-12-22-preview-operator-size-split.md
canonical-plan-id: p-01MADV39A0G5X2BX28TDR0FA7G
phases: [1]
status: done
branch: prog/follow-ups/t177-size-split-finish
repos: [homelab-preview-operator]
adrs: []
ticket: homelab:follow-ups/t177-preview-operator-size-waivers
---
# Split setupConfigVolume and setupS3Proxy under 100 lines

Phase 1, all of it in this repository: a characterization test, then the two
functions split by extraction with their waivers removed. Behaviour unchanged.

## Code review
- homelab-preview-operator: backend, lang:go

## Phases

- [x] Phase 1 — characterization test (`4df19c4`..`7382626`), then the split
  (`ff5dc86`): `snapshotProdConfig`, `cloneSnapshotToPreview`,
  `createClonedPVC`; `s3proxyCredentialsSecret`, `s3proxyDeployment`,
  `s3proxyContainer`, `s3proxyProbe`, `s3proxyService`. Both waivers removed.

## Verification

| Check | Input | Expected | Actual |
|---|---|---|---|
| Same calls, objects and errors | `go test ./internal/controller/ -run TestSetupSplit` on `7382626` (pre-split) and on the split | passes on both, test unchanged | ok on both; `git diff 7382626 HEAD -- internal/controller/setup_split_test.go internal/controller/testdata` empty |
| Size signal | `greenspotter size --tree`, waivers removed | no function line for the two or a helper; rest as the baseline | output identical to the pre-split baseline (3 package-group lines only) |
| Unit tests | `make vet test-unit lint` | pass | ok (49.0s) |
| Complexity | `gocognit -over 15` on both files | no finding | no output, exit 0 |

## Implementation review

- implementation-review: approve-with-changes, 2 findings; plan record filled here; pack refresh `deliberate: worktree-task Start rides the refresh on the branch` (122k, 60s).
- backend: approve, no findings; noted `runURLRewriteJob` ignores a non-NotFound Job `Get` error (pre-existing), filed as a follow-up (71k, 31s).
- lang:go: approve, 1 low (adjacent string params); `deliberate: call sites correct, custom-names scenario pins the order` (46k, 32s).
