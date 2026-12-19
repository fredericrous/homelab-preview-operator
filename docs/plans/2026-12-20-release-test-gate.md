---
status: active
canonical: decisions:docs/plans/2026-12-19-operators-release-test-gate.md
branch: fix/release-test-gate
ticket: decisions:follow-ups/f278-operators-release-yml-test-step
phases: [1]
---
# The release test step gates the release (pointer)

This repository's slice of the canonical plan: release.yml runs `make test`
without `|| true`, the dead `KUBEBUILDER_ASSETS` is gone, pr.yml reads the
envtest version through `make envtest-assets` (the Makefile's one pin).

## Code review

Declared code review for homelab-preview-operator: none — CI configuration and one Makefile target; the PR's own checks run the changed step.
