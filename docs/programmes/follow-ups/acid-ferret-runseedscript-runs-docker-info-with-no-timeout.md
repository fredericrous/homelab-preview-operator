+++
type = "task"
mode = "afk"
status = "open"
blocked_by = []
repos = ["homelab-preview-operator"]
+++
# runSeedScript runs docker info with no timeout

## Question

`runSeedScript` in `internal/controller/config_volume_nfs_test.go` (near line 379) runs its own `docker info` with no timeout. A docker daemon that hangs stalls `go test` before the Makefile's `seed-test-note` step, now bounded at 5 s by homelab-preview-operator#86, is reached. Should the test bound its call?

## Look at

- `runSeedScript` in `internal/controller/config_volume_nfs_test.go`.
- `exec.CommandContext` with a few-second deadline.

## Answer looks like

With a stub `docker` that sleeps past the bound on `PATH`, the test skips or reports the daemon as absent within the bound instead of hanging; with a working or absent daemon its behaviour is unchanged.
