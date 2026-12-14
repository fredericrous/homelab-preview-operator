---
canonical: homelab:docs/plans/2026-12-13-mcp-previews-strip-netpol.md
canonical-plan-id: p-01M9RSVGRFN89AQGHBED2N89KJ
phases: [1]
status: active
branch: prog/follow-ups/t37-mcp-previews-strip-netpol
repos: [homelab-preview-operator]
adrs: []
ticket: homelab:follow-ups/t37-mcp-previews-strip-netpol
---
# Strip NetworkPolicy and CiliumNetworkPolicy from previews

Pointer to the canonical plan in homelab. This repository carries Phase 1 only:
add the two policy kinds to `stripTargets`, with a unit test, then release.

## Code review
- homelab-preview-operator: lang:go
