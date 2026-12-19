---
status: active
branch: fix/release-test-gate
ticket: decisions:follow-ups/f278-operators-release-yml-test-step
repos: [homelab-preview-operator]
phases: [1]
---
# The release test step gates the release

## Goal

A failing test fails the release before the image is built; the dead
`KUBEBUILDER_ASSETS` is gone; the envtest version is pinned once, in the
Makefile's `ENVTEST_K8S_VERSION`.

## Steps

1. Makefile: target `envtest-assets` prints the setup-envtest path.
2. release.yml: the test step is `make test` (the full suite), no `|| true`,
   no hard-coded assets path or version.
3. pr.yml and main.yml: `KUBEBUILDER_ASSETS` comes from `make -s envtest-assets` (assigned first, so a failure stops the step).

## Non-goals

No change to the tests themselves.

## Verification

1. input: `make -s envtest-assets` in this worktree → expected: the 1.29.0 envtest path → actual: `bin/k8s/1.29.0-darwin-amd64` under this worktree.
2. input: `go test ./...` with `KUBEBUILDER_ASSETS` from that target (authelia-oidc-operator) → expected: envtest suites run and pass → actual: all packages `ok`.

Out of this plan: the PR's own CI run, which is a check on the PR, not a row here. main.yml and pr.yml read the pin through the same target.

## Code review

Declared code review for homelab-preview-operator: none — CI configuration and one Makefile target; the PR's own checks run the changed step.
