# atu-ekartoteka Helm chart

Deploys the ATU Ekartoteka app: Deployment, Service, ConfigMap, Gateway API
HTTPRoutes, a migrations PreSync hook, and an optional NetworkPolicy.

Published to `oci://ghcr.io/nasus20202/atu-ekartoteka/helm` on every `vX.Y.Z`
release. The chart version and `appVersion` match the app version.

Infrastructure that is not part of the app (Postgres cluster, backups,
SealedSecrets, Envoy `BackendTrafficPolicy`) lives in the infrastructure
repository and is not rendered by this chart.

## Values

See `values.yaml` for every option with its default. The main ones:

| Key | Purpose |
| --- | --- |
| `image.tag`, `image.digest` | Image version. `tag` defaults to `appVersion`; `digest` pins the image when set. |
| `replicaCount`, `resources`, `strategy` | Scaling and sizing. |
| `configMap.data` | Non-secret config, loaded with `envFrom`. A change rolls the pods (`checksum/config`). |
| `secretRefs` | Secrets loaded with `envFrom`. They are created outside this chart. |
| `postgres.*` | Secret name and the write/read service hosts. |
| `gateway.enabled`, `gateway.https.sectionName`, `gateway.http.sectionName` | HTTPRoutes attached to an existing Gateway. |
| `migrations.enabled` | Argo CD PreSync Job that runs `ekartoteka migrate`. |
| `networkPolicy.enabled` | Restricts ingress to the gateway and egress to DNS, Postgres, OTLP and HTTPS/SMTP. Off by default. |

Resource names are fixed to `ekartoteka` by default (`fullnameOverride`), so an
existing release can be adopted without renaming anything.

## Local checks

```sh
helm lint deploy/helm/atu-ekartoteka
helm template ekartoteka deploy/helm/atu-ekartoteka -f values-env.yaml
```
