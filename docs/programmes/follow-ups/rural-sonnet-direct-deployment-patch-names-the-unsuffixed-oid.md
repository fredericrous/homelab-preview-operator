+++
type = "task"
mode = "afk"
status = "open"
blocked_by = []
repos = ["homelab-preview-operator"]
+++
# Direct Deployment patch names the unsuffixed OIDC Secret

## Question

On the direct Deployment path, does the pod's OIDC client secret env resolve?
`appAndOIDCEnvPatches` (`internal/controller/preview_handler.go`, the
`secretEnvPatch(mapping.OIDCClientSecret, "preview-oidc-client-secret", …)`
line) names the unsuffixed Secret `preview-oidc-client-secret`, and
`patchDeployment` applies it through `buildEnvPatches` without
`withOIDCSecretRef`. `setupOIDC` only creates `preview-oidc-client-secret-<pr>`,
so that reference may point at a Secret that does not exist. Found by the t114
implementation review; t114 kept it out of scope because fixing it changes
behaviour.

## Look at

- `internal/controller/preview_handler.go`: `appAndOIDCEnvPatches`,
  `buildEnvPatches`, `patchDeployment`, `setupOIDC`.
- `internal/controller/kustomization_patches.go`: `oidcClientSecretName`,
  `withOIDCSecretRef`.

## Answer looks like

Either a test showing the direct path never ships the unsuffixed name (and the
comment saying why), or a fix that routes it through `oidcClientSecretName`,
with a test that pins the suffixed name on that path. Merged.
