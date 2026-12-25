+++
type = "task"
mode = "afk"
status = "open"
blocked_by = []
repos = ["homelab-preview-operator"]
+++
# Release action-gh-release v1 is too old

## Question

`actionlint` reports that `.github/workflows/release.yml` pins `softprops/action-gh-release@v1`, whose runner is too old to run on GitHub Actions. Which version should the release job pin, and does the next tag still publish its GitHub release?

## Look at

- `.github/workflows/release.yml`: the `uses: softprops/action-gh-release@v1` step and the inputs it passes.
- `actionlint .github/workflows/release.yml`: the `[action]` finding. Its other findings are shellcheck infos and are out of scope.
- The last release run's log: whether the step ran on a forced newer Node, with a deprecation warning.

## Answer looks like

One pull request that pins a current major of `softprops/action-gh-release`, with its inputs checked against that version's changelog.

## Done when

- `actionlint .github/workflows/release.yml` no longer reports the `[action]` finding.
- The inputs the step passes exist in the pinned version.
