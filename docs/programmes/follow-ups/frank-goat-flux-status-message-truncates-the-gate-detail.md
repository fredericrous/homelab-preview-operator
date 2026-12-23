+++
type = "task"
mode = "afk"
status = "closed"
blocked_by = []
repos = ["homelab-preview-operator"]
+++
# Flux status message truncates the gate detail

## Question

When the Flux Ready=False message is near 4096 bytes, the gate detail built in `judgeKustomization` puts the message before the "that Ready=False last transitioned at …" clause, so `truncateMessage(…, maxCheckMessage)` cuts the end of `status.message`, transition time included. This predates PR #71. How should the detail be built so the reason and the transition time always survive the cap?

## Look at

- `internal/controller/previewcheck_controller.go`: `judgeKustomization` (the detail format), `kustomizationFailure` and `maxFailureMessageBytes` (4 KiB cap on the kept Flux message), `maxCheckMessage` (4096) and `truncateMessage`, and where `pc.Status.Message` is set.
- The session report of ticket oval-brick (PR #71), which named this leftover.

## Answer looks like

One pull request that keeps the reason and the transition time in `status.message` whatever the Flux message length (for example, the fixed parts first, or the Flux message trimmed to leave room), with a test feeding a Flux message of at least 4096 bytes and asserting the transition time is in the stored message.

## Done when

- A test with a Flux message of at least 4096 bytes finds the transition time in `status.message`.
- `go test ./internal/controller/...` passes.

## Resolution

gist: Not-Ready gate details now put reason, transition time and inconclusive clause before the Flux message.

`notReadyDetail` builds every "preview Kustomization is not Ready" detail with the Flux message last, so `truncateMessage` cuts only that message's tail. The latched and both inconclusive details are covered by `TestReconcile_LongFluxMessageKeepsTheFixedParts`.
