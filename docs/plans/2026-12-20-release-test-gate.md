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
2. input: `KUBEBUILDER_ASSETS="$(make -s envtest-assets)" go test ./...` in this worktree → expected: the envtest suite runs and passes → actual: `internal/controller` ok in 15.2s (the envtest suite ran, not skipped), `cmd`, `internal/*` ok.
3. input: `make test` (the release step, no `|| true`) → expected: non-zero exit when a spec fails → actual (authelia-oidc-operator, same Makefile target in all four): exit 1, `make: *** [test] Error 1`, after the Ginkgo spec "Should reconcile on updates" failed (3 passed, 1 failed). A rerun of `go test ./...` passed, so that spec is flaky; the ticket report lists it as a leftover.

Not a row: the PR's own CI run. main.yml and pr.yml read the pin through the same target.

## Code review

Declared code review for homelab-preview-operator: none — CI configuration and one Makefile target; the PR's own checks run the changed step.
