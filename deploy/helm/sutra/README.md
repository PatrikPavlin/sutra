# Sutra Helm chart

This chart creates a Deployment and a ClusterIP Service. Supply an external PostgreSQL database, a reachable server image and an existing Secret. Workers are separate application processes. The chart does not provision a database, TLS endpoint or public ingress.

For production, use a highly available PostgreSQL. More server replicas do not protect you from a database failure. See [production database](../../../docs/guides/self-hosting.md#production-database).

The chart defaults to `ghcr.io/debrajrout/sutra:0.1.0-beta.6` on Linux amd64. Use the matching Go SDK.

## Prepare a namespace

Choose a dedicated namespace. Provision a Secret there named `sutra-server` from your secret manager. It must contain SUTRA_DATABASE_URL with a TLS-verified PostgreSQL DSN and SUTRA_BOOTSTRAP_ADMIN_KEY with a unique secret. The chart imports all keys in this Secret. Keep unrelated credentials out of it. See the [settings reference](../../../docs/reference/settings.md).

## Render and review

```sh
helm lint deploy/helm/sutra
helm template beta deploy/helm/sutra --namespace workflows \
  --set image.repository=registry.example.org/workflows/sutra \
  --set existingSecret=sutra-server
```

Replace the example registry with one your nodes can pull from. For the packaged Linux amd64 image, schedule on compatible nodes. The default image is the published Linux amd64 build.

| Value | Default | Purpose |
| --- | --- | --- |
| nodeSelector | Linux amd64 | Override for a custom build on another architecture. |
| replicas | 1 | Number of server pods. Budget database connections for surge pods. |
| image.repository | ghcr.io/debrajrout/sutra | Image name without tag |
| image.tag | Chart appVersion | Explicit matching version |
| image.pullPolicy | IfNotPresent | Kubernetes pull strategy |
| imagePullSecrets | [] | Existing registry Secrets in the release namespace, as a list of `name` entries. |
| existingSecret | sutra-server | Secret in the release namespace |
| config | {} | Ordinary server settings by name. They override the Secret. |
| terminationGracePeriodSeconds | 60 | Time a pod has to stop. Keep it above `SUTRA_SHUTDOWN_GRACE`. |
| resources | {} | Container requests and limits. Size from measured workloads. |
| podAnnotations | {} | Annotations on the server pods. Changing one starts a rollout. |
| serviceMonitor.enabled | false | Create a ServiceMonitor. Needs the Prometheus Operator in the cluster. |
| serviceMonitor.interval | 15s | How often Prometheus scrapes each pod. |
| serviceMonitor.labels | {} | Extra labels, for a Prometheus that selects ServiceMonitors by label. |

If your registry needs a login, create its Secret first and add `--set 'imagePullSecrets[0].name=registry-login'`. The chart does not accept registry passwords. Sutra reads its Secret only at startup, so a tool that restarts pods after a Secret change can use `--set-string 'podAnnotations.example\.org/restart=1'`.

## Scrape metrics with the Prometheus Operator

Set `serviceMonitor.enabled=true` to let the Operator find the server pods. Many installations of the Operator only pick up ServiceMonitors with a certain label, often the name of their own release:

```sh
helm template beta deploy/helm/sutra --namespace workflows \
  --set serviceMonitor.enabled=true \
  --set serviceMonitor.labels.release=prometheus
```

Targets get `job="sutra"`, as the [alert rules](../../prometheus/sutra-alerts.yml) expect. A cluster without the Operator rejects the ServiceMonitor, so it is off by default. Prometheus must be able to reach port 7233 on the pods.

## Change server settings

Put ordinary settings in `config`, so that a change shows up in a review of your values file:

```yaml
config:
  SUTRA_STICKY: "on"
  SUTRA_DB_MAX_CONNS: 40
  SUTRA_SHUTDOWN_GRACE: 90s
terminationGracePeriodSeconds: 120
```

The chart passes every entry as a string, because Kubernetes rejects numbers and booleans there. Put `on` and `off` in quotes: YAML reads the bare words as true and false. An entry in `config` overrides the same name in the Secret. An entry with no value is left out, so the server uses the Secret or its own default. Write `""` to set an empty value. The [settings reference](../../../docs/reference/settings.md) lists the names.

Everyone who can read the Deployment can read `config`. Keep the database URL, the bootstrap key and other passwords in the Secret.

Kubernetes stops a pod after `terminationGracePeriodSeconds`. Raise it together with `SUTRA_SHUTDOWN_GRACE`, so that the server can finish first.

## Install and verify

After reviewing the render and database backup, use the same values with `helm upgrade --install beta deploy/helm/sutra --namespace workflows`. Check `kubectl -n workflows rollout status deployment/beta-sutra`, then forward the service with `kubectl -n workflows port-forward service/beta-sutra 7233:7233`. Check /readyz and authenticate in the console.

The startup probe checks the process on /healthz. The readiness probe uses /readyz, which also checks database access. A rollout can add one pod and waits for five seconds of readiness before retiring an old pod. Plan for the additional connections and ensure the schema permits overlap. Use a maintenance window for incompatible versions.

The server runs as a normal user without Linux capabilities, on a read-only root filesystem. It writes no local files.

Restrict ingress and network access. Use a proxy timeout above the configured long poll. Restart pods after Secret changes. A Helm rollback does not undo database migrations. Follow the [upgrade guide](../../../docs/guides/upgrades.md) before changing versions.
