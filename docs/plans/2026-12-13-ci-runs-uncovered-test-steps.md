---
canonical: decisions:docs/plans/2026-12-13-ci-runs-uncovered-test-steps.md
phases: [4]
ticket: decisions:follow-ups/f184-ci-skips-different-command-steps
canonical-plan-id: p-01M9Q0JGSKQCJ2V4N5BFG3YEV7
status: active
---
Part of [CI runs uncovered test steps](https://github.com/fredericrous/decisions/blob/main/docs/plans/2026-12-13-ci-runs-uncovered-test-steps.md).

This repository's phase drops the `if: ${{ !contains(fromJSON(steps.attest.outputs.gates), '<gate>') }}`
lines greengate's tree-parity check flags: those steps run another command
than the laptop gate, so no attestation covers them.

## Code review

- homelab-preview-operator: backend, platform (CI workflow `if:` lines, no code)
