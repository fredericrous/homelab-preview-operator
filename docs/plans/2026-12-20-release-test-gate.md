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
3. pr.yml: `KUBEBUILDER_ASSETS` comes from `make -s envtest-assets`.

## Non-goals

No change to the tests themselves.

## Verification

`make -s envtest-assets` prints the 1.29.0 path; `go test ./...` with it passes; CI on the PR runs pr.yml's changed step.

## Code review

Declared code review for homelab-preview-operator: none — CI configuration and one Makefile target; the PR's own checks run the changed step.
