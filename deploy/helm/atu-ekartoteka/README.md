# atu-ekartoteka

ATU Ekartoteka app - Deployment, Service, ConfigMap, Gateway API routes, migrations hook and optional NetworkPolicy

Deploys the ATU Ekartoteka app: Deployment, Service, ConfigMap, Gateway API
HTTPRoutes, a migrations PreSync hook, and an optional NetworkPolicy.

Published to `oci://ghcr.io/nasus20202/atu-ekartoteka/helm` on every `vX.Y.Z`
release. The chart version and `appVersion` match the app version.

Infrastructure that is not app-owned (Postgres cluster, backups, SealedSecrets,
Envoy `BackendTrafficPolicy`) is not rendered by this chart.

The defaults are the ones the app needs. Environment-specific settings such as
resources, hostnames and config go in the values file of the deploying
environment.

## Install

```sh
helm install ekartoteka oci://ghcr.io/nasus20202/atu-ekartoteka/helm/atu-ekartoteka \
  --version 0.12.6 -f values-staging.yaml
```

## Values

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| configMap.data | object | `{}` | Non-secret configuration, one key per setting. A change rolls the pods. |
| configMap.name | string | `"ekartoteka-config"` | Name of the ConfigMap that is loaded into the app container with `envFrom`. |
| containerPort | int | `3000` | Port the app listens on inside the container. |
| env | list | `[]` | Extra plain environment variables for the app container, as `name`/`value` entries. |
| fullnameOverride | string | `"ekartoteka"` | Overrides the name of the Deployment, Service, HTTPRoutes and migrations Job. The default keeps the names the application has always used, so an existing release can be adopted without renaming resources. |
| gateway.enabled | bool | `false` | Create Gateway API HTTPRoutes attached to an existing Gateway. |
| gateway.hsts.maxAge | int | `86400` | `max-age` of the Strict-Transport-Security header, in seconds. |
| gateway.http.sectionName | string | `""` | Listener `sectionName` for the HTTP-to-HTTPS redirect. Required when `gateway.enabled` is true. |
| gateway.https.sectionName | string | `""` | Listener `sectionName` for the HTTPS route. Required when `gateway.enabled` is true. |
| gateway.importTimeout | string | `"360s"` | Request timeout for `/api/admin/import`. Envoy cuts requests after 15s by default, and an import can hold its transaction for several minutes. |
| gateway.parentRef | object | `{"name":"public-gateway","namespace":"envoy-gateway-system"}` | Gateway the routes attach to. |
| gateway.parentRef.name | string | `"public-gateway"` | Gateway name. |
| gateway.parentRef.namespace | string | `"envoy-gateway-system"` | Gateway namespace. |
| image.digest | string | `""` | Image digest in the form `sha256:...`. When set, the reference is pinned to it. |
| image.pullPolicy | string | `"IfNotPresent"` | Image pull policy. |
| image.repository | string | `"ghcr.io/nasus20202/atu-ekartoteka"` | Image repository. |
| image.tag | string | `""` | Image tag. Defaults to the chart's `appVersion`. |
| migrations.backoffLimit | int | `3` | Retries before the migrations Job is marked failed. |
| migrations.enabled | bool | `true` | Run the database migrations as an Argo CD PreSync hook. |
| migrations.resources | object | `{}` | Resource requests and limits for the migrations container. Empty means none are set. |
| migrations.ttlSecondsAfterFinished | int | `3600` | Seconds to keep the finished migrations Job before it is garbage-collected. |
| networkPolicy.enabled | bool | `false` | Create a NetworkPolicy that limits ingress to the gateway and egress to the dependencies. Enable it only after checking the traffic in the target environment. |
| networkPolicy.gatewayNamespace | string | `"envoy-gateway-system"` | Namespace of the Envoy Gateway proxies, allowed to reach the app. |
| networkPolicy.telemetryNamespace | string | `"grafana"` | Namespace of the OTLP receiver. |
| networkPolicy.telemetryPort | int | `4317` | Port of the OTLP gRPC receiver. |
| podSecurityContext | object | `{"runAsGroup":65532,"runAsNonRoot":true,"runAsUser":65532}` | Pod-level security context. |
| postgres.database | string | `"ekartoteka"` | Database name. |
| postgres.port | int | `5432` | Postgres port. |
| postgres.readHost | string | `"ekartoteka-postgres-ro"` | Service that the app reads from when a replica is available. |
| postgres.secretName | string | `"pg-ekartoteka"` | Secret with the `username` and `password` keys used to connect to Postgres. |
| postgres.writeHost | string | `"ekartoteka-postgres-rw"` | Service that the app writes to. |
| probes.liveness | object | `{"failureThreshold":30,"httpGet":{"path":"/api/health/liveness","port":"http"},"initialDelaySeconds":10,"periodSeconds":10}` | Liveness probe. Failing it restarts the container. |
| probes.readiness | object | `{"failureThreshold":3,"httpGet":{"path":"/api/health/readiness","port":"http"},"initialDelaySeconds":10,"periodSeconds":10}` | Readiness probe. Failing it removes the pod from the Service. |
| replicaCount | int | `2` | Number of app replicas. |
| resources | object | `{}` | Resource requests and limits for the app container. Empty means none are set. |
| secretRefs | list | `[]` | Names of Secrets loaded into the app container with `envFrom`. They are created outside this chart, for example as SealedSecrets. |
| securityContext | object | `{"allowPrivilegeEscalation":false,"capabilities":{"drop":["ALL"]},"readOnlyRootFilesystem":true}` | Container-level security context. |
| service.port | int | `3000` | Service port. |
| service.type | string | `"ClusterIP"` | Service type. |
| strategy | object | `{}` | Deployment update strategy. Empty leaves the Kubernetes default. |
