# atu-ekartoteka

ATU Ekartoteka app - Deployment, Service, ConfigMap, Gateway API routes, migrations hook and optional NetworkPolicy

A generic chart for the ATU Ekartoteka app. The defaults create a Deployment and a
Service. Routes, network policy, migrations, database wiring and every
environment-specific setting are opt-in and come from the values file of the
environment that deploys the chart.

Published to `oci://ghcr.io/nasus20202/atu-ekartoteka/helm/atu-ekartoteka` on
every build, under the same tags as the image. A release `vX.Y.Z` publishes
chart `X.Y.Z` with `appVersion` `X.Y.Z`.

## Install

```sh
helm install ekartoteka oci://ghcr.io/nasus20202/atu-ekartoteka/helm/atu-ekartoteka \
  --version 0.0.0
```

## Values

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| affinity | object | `{}` | Affinity rules for the pods. |
| commonLabels | object | `{}` | Labels added to every resource. |
| configMap | object | `{"data":{},"name":""}` | Non-secret configuration, loaded with `envFrom`. A change rolls the pods. |
| configMap.data | object | `{}` | Key/value pairs in the ConfigMap. |
| configMap.name | string | `""` | Name of the ConfigMap. Empty means `<fullname>-config`. |
| containerName | string | `"app"` | Name of the app container. |
| containerPort | int | `3000` | Port the app listens on inside the container. |
| database.name | string | `""` | Database name. |
| database.port | int | `5432` | Database port. |
| database.readHost | string | `""` | Host the app reads from when a replica is available. Defaults to `writeHost`. |
| database.secretName | string | `""` | Secret with the `username` and `password` keys. Used only when `writeHost` is set. |
| database.writeHost | string | `""` | Host the app writes to. When empty, the database variables are not set. |
| env | list | `[]` | Extra plain environment variables for the app container, as `name`/`value` entries. |
| extraEnvFrom | list | `[]` | Extra `envFrom` sources for the app container, in the Kubernetes format. |
| extraVolumeMounts | list | `[]` | Extra volume mounts for the app container. |
| extraVolumes | list | `[]` | Extra volumes for the pod. |
| fullnameOverride | string | `""` | Overrides the full resource name. Defaults to the release name. |
| httpRoutes | list | `[]` | Gateway API HTTPRoutes. Each entry is rendered as one HTTPRoute: `name` (required), `parentRefs` (required), `hostnames` (optional), and `rules`. Without `rules`, traffic goes to the app Service on `service.port`. Empty creates no routes. |
| image.digest | string | `""` | Image digest in the form `sha256:...`. When set, the reference is pinned to it. |
| image.pullPolicy | string | `"IfNotPresent"` | Image pull policy. |
| image.repository | string | `"ghcr.io/nasus20202/atu-ekartoteka"` | Image repository. |
| image.tag | string | `""` | Image tag. Defaults to the chart's `appVersion`. |
| imagePullSecrets | list | `[]` | Secrets used to pull the image from a private registry. |
| ingress | object | `{"annotations":{},"className":"","enabled":false,"hosts":[],"tls":[]}` | Kubernetes Ingress for the app. Use it when routing goes through an Ingress controller instead of Gateway API. |
| ingress.annotations | object | `{}` | Annotations added to the Ingress. |
| ingress.className | string | `""` | IngressClass name. |
| ingress.enabled | bool | `false` | Create an Ingress. |
| ingress.hosts | list | `[]` | Hosts and paths. Required when enabled. Example:   - host: app.example.com     paths:       - path: /         pathType: Prefix |
| ingress.tls | list | `[]` | TLS configuration, in the Kubernetes format. Example:   - secretName: app-tls     hosts: [app.example.com] |
| migrations.backoffLimit | int | `3` | Retries before the migrations Job is marked failed. |
| migrations.command | list | `["/app/bin/ekartoteka","migrate"]` | Command run in the app image. |
| migrations.enabled | bool | `true` | Run the migrations as an Argo CD PreSync hook Job. Rendered only when `database.writeHost` is set, since the Job needs a database to migrate. |
| migrations.resources | object | `{}` | Resource requests and limits for the migrations container. Empty means none are set. |
| migrations.ttlSecondsAfterFinished | int | `3600` | Seconds to keep the finished migrations Job before it is garbage-collected. |
| nameOverride | string | `""` | Overrides the chart name used in resource names. |
| networkPolicy.allowDNS | bool | `true` | Allow outbound DNS (UDP and TCP 53) to the cluster DNS. |
| networkPolicy.allowDatabase | bool | `true` | Allow outbound traffic to the database port of pods in the same namespace. Applies when `database.writeHost` is set. |
| networkPolicy.allowHTTPS | bool | `true` | Allow outbound HTTPS (TCP 443) to any destination, for external services such as OAuth providers and APIs. |
| networkPolicy.egress | list | `[]` | Extra egress rules, in the `NetworkPolicy.spec.egress` format. |
| networkPolicy.enabled | bool | `false` | Create a NetworkPolicy for the app pods. Ingress is denied unless rules are added to `ingress`. |
| networkPolicy.ingress | list | `[]` | Extra ingress rules, in the `NetworkPolicy.spec.ingress` format. |
| networkPolicy.policyTypes | list | `["Ingress","Egress"]` | Policy types to enforce. |
| nodeSelector | object | `{}` | Node selector for the pods. |
| podAnnotations | object | `{}` | Annotations added to the pod template. |
| podDisruptionBudget.enabled | bool | `false` | Create a PodDisruptionBudget for the app pods. |
| podDisruptionBudget.maxUnavailable | string | `""` | Maximum number of pods that may be unavailable. Takes precedence over `minAvailable` when set. |
| podDisruptionBudget.minAvailable | int | `1` | Minimum number of pods that must stay available. Used when `maxUnavailable` is empty. |
| podLabels | object | `{}` | Labels added to the pod template. |
| podSecurityContext | object | `{"runAsGroup":65532,"runAsNonRoot":true,"runAsUser":65532,"seccompProfile":{"type":"RuntimeDefault"}}` | Pod-level security context. |
| probes.liveness | object | `{"failureThreshold":30,"httpGet":{"path":"/api/health/liveness","port":"http"},"initialDelaySeconds":10,"periodSeconds":10}` | Liveness probe. Failing it restarts the container. |
| probes.readiness | object | `{"failureThreshold":3,"httpGet":{"path":"/api/health/readiness","port":"http"},"initialDelaySeconds":10,"periodSeconds":10}` | Readiness probe. Failing it removes the pod from the Service. |
| replicaCount | int | `1` | Number of replicas. |
| resources | object | `{}` | Resource requests and limits for the app container. Empty means none are set. |
| secretRefs | list | `[]` | Names of existing Secrets loaded with `envFrom`. The secrets are created outside this chart, for example as SealedSecrets. |
| securityContext | object | `{"allowPrivilegeEscalation":false,"capabilities":{"drop":["ALL"]},"readOnlyRootFilesystem":true}` | Container-level security context. |
| service.port | int | `3000` | Service port. |
| service.type | string | `"ClusterIP"` | Service type. |
| serviceAccount.annotations | object | `{}` | Annotations added to the ServiceAccount. |
| serviceAccount.create | bool | `true` | Create a ServiceAccount for the pods. When migrations render, it is also created as a PreSync hook so the migrations Job can use it. |
| serviceAccount.name | string | `""` | Name of the ServiceAccount. Empty means the fullname. |
| strategy | object | `{}` | Deployment update strategy. Empty leaves the Kubernetes default. |
| terminationGracePeriodSeconds | int | `30` | Seconds the pod is given to stop after SIGTERM. |
| tolerations | list | `[]` | Tolerations for the pods. |
| topologySpreadConstraints | list | `[]` | Topology spread constraints for the pods. |
