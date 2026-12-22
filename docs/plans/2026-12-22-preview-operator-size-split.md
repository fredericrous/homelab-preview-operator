---
canonical: homelab:docs/plans/2026-12-22-preview-operator-size-split.md
canonical-plan-id: p-01MADV39A0G5X2BX28TDR0FA7G
phases: [1]
status: active
branch: prog/follow-ups/t177-preview-operator-size-waivers
repos: [homelab-preview-operator]
adrs: []
ticket: homelab:follow-ups/t177-preview-operator-size-waivers
---
# Split setupConfigVolume and setupS3Proxy under 100 lines

Phase 1, all of it in this repository: a characterization test, then the two
functions split by extraction with their waivers removed. Behaviour unchanged.

## Code review
- homelab-preview-operator: backend, lang:go
