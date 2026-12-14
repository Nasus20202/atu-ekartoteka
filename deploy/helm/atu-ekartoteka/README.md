# atu-ekartoteka

ATU Ekartoteka app - Deployment, Service, ConfigMap, Gateway API routes, migrations hook and optional NetworkPolicy

A generic chart for the ATU Ekartoteka app. The defaults create a Deployment and a
Service. Routes, network policy, migrations, database wiring and every
environment-specific setting are opt-in and come from the values file of the
environment that deploys the chart.

Published to `oci://ghcr.io/nasus20202/atu-ekartoteka/helm` on every `vX.Y.Z`
release. The chart version and `appVersion` match the app version.

## Install

```sh
helm install ekartoteka oci://ghcr.io/nasus20202/atu-ekartoteka/helm/atu-ekartoteka \
  --version 0.12.6 -f values-staging.yaml
```

## Values

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| configMap.data | object | `{}` | Non-secret configuration, one key per setting. A change rolls the pods. |
| configMap.name | string | `""` | Name of the ConfigMap loaded into the app container with `envFrom`. Empty means `<fullname>-config`. |
| containerName | string | `"app"` | Name of the app container. |
| containerPort | int | `3000` | Port the app listens on inside the container. |
| database.name | string | `""` | Database name. |
| database.port | int | `5432` | Database port. |
| database.readHost | string | `""` | Host the app reads from when a replica is available. Defaults to `writeHost`. |
| database.secretName | string | `""` | Secret with the `username` and `password` keys. Used only when `writeHost` is set. |
| database.writeHost | string | `""` | Host the app writes to. When empty, the database variables are not set. |
| env | list | `[]` | Extra plain environment variables for the app container, as `name`/`value` entries. |
| fullnameOverride | string | `""` | Overrides the name of the Deployment, Service and other resources. Defaults to the release name. |
| httpRoutes | list | `[]` | Gateway API HTTPRoutes. Each entry is rendered as one HTTPRoute: `name` (required), `parentRefs` (required), `hostnames` (optional), and `rules`. Without `rules`, traffic goes to the app Service on `service.port`. Empty creates no routes. Example:   - name: app-route     parentRefs:       - name: public-gateway         namespace: envoy-gateway-system         sectionName: https |
| image.digest | string | `""` | Image digest in the form `sha256:...`. When set, the reference is pinned to it. |
| image.pullPolicy | string | `"IfNotPresent"` | Image pull policy. |
| image.repository | string | `"ghcr.io/nasus20202/atu-ekartoteka"` | Image repository. |
| image.tag | string | `""` | Image tag. Defaults to the chart's `appVersion`. |
| migrations.backoffLimit | int | `3` | Retries before the migrations Job is marked failed. |
| migrations.command | list | `["/app/bin/ekartoteka","migrate"]` | Command run in the app image. |
| migrations.enabled | bool | `false` | Run the migrations as an Argo CD PreSync hook Job. |
| migrations.resources | object | `{}` | Resource requests and limits for the migrations container. Empty means none are set. |
| migrations.ttlSecondsAfterFinished | int | `3600` | Seconds to keep the finished migrations Job before it is garbage-collected. |
| networkPolicy.egress | list | `[]` | Egress rules, as in `NetworkPolicy.spec.egress`. |
| networkPolicy.enabled | bool | `false` | Create a NetworkPolicy for the app pods. Empty `ingress` or `egress` means no traffic is allowed in that direction. |
| networkPolicy.ingress | list | `[]` | Ingress rules, as in `NetworkPolicy.spec.ingress`. |
| networkPolicy.policyTypes | list | `["Ingress","Egress"]` | Policy types to enforce. |
| podSecurityContext | object | `{"runAsGroup":65532,"runAsNonRoot":true,"runAsUser":65532}` | Pod-level security context. |
| probes.liveness | object | `{"failureThreshold":30,"httpGet":{"path":"/api/health/liveness","port":"http"},"initialDelaySeconds":10,"periodSeconds":10}` | Liveness probe. Failing it restarts the container. |
| probes.readiness | object | `{"failureThreshold":3,"httpGet":{"path":"/api/health/readiness","port":"http"},"initialDelaySeconds":10,"periodSeconds":10}` | Readiness probe. Failing it removes the pod from the Service. |
| replicaCount | int | `1` | Number of replicas. |
| resources | object | `{}` | Resource requests and limits for the app container. Empty means none are set. |
| secretRefs | list | `[]` | Names of Secrets loaded into the app container with `envFrom`. They are created outside this chart, for example as SealedSecrets. |
| securityContext | object | `{"allowPrivilegeEscalation":false,"capabilities":{"drop":["ALL"]},"readOnlyRootFilesystem":true}` | Container-level security context. |
| service.port | int | `3000` | Service port. |
| service.type | string | `"ClusterIP"` | Service type. |
| strategy | object | `{}` | Deployment update strategy. Empty leaves the Kubernetes default. |
