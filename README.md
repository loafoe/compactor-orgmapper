# compactor-orgmapper

A Kubernetes sidecar that watches Tenant Custom Resources from [provider-orgmapper](https://github.com/loafoe/provider-orgmapper) and generates retention configuration files for Grafana LGTM stack compactors (Loki, Tempo, Mimir).

## Overview

This sidecar uses controller-runtime informers to watch namespaced Tenant CRs (`tenant.orgmapper.m.crossplane.io/v1alpha1`, provider-orgmapper v0.9.0) and automatically generates `overrides.yaml` files whenever tenants are created, updated, or deleted. Only tenants with `Ready=True` and `Synced=True` conditions are included in the output.

```
┌─────────────────────────────────────────────────────────────┐
│ Kubernetes Cluster                                          │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  Tenant CRs (from provider-orgmapper)                       │
│  ├─ tenant-a (Ready: True, Synced: True)                    │
│  ├─ tenant-b (Ready: True, Synced: True)                    │
│  └─ tenant-c (Ready: False) ← ignored                       │
│              │                                              │
│              │ Watch (controller-runtime informer)          │
│              ▼                                              │
│  ┌──────────────────────────────────────────────────────┐   │
│  │ compactor-orgmapper Sidecar                          │   │
│  │ - Watches Tenant CRs                                 │   │
│  │ - Filters for Ready=True AND Synced=True             │   │
│  │ - Converts retention to hours                        │   │
│  │ - Writes overrides.yaml                              │   │
│  └──────────────────────────────────────────────────────┘   │
│              │                                              │
│              │ Writes to shared volume                      │
│              ▼                                              │
│  /data/overrides.yaml                                       │
│              │                                              │
│              │ Watched by compactor                         │
│              ▼                                              │
│  Compactor (Loki/Tempo/Mimir) applies retention policies    │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

## Configuration

Configuration is loaded from a YAML file (default: `config.yaml`):

```yaml
compactor_orgmapper:
  # Path where the overrides.yaml file will be written
  runtime_config_file: /data/overrides.yaml
  # Compactor mode: loki | mimir | tempo
  mode: loki
  # Namespace to watch (empty = all namespaces)
  namespace: ""
  # Path to kubeconfig file (empty = in-cluster config)
  kubeconfig: ""
  # Metrics server bind address (use "0" to disable)
  metrics_bind_address: ":9180"
```

Environment variables are expanded in the config file (e.g., `${VAR}` or `$VAR`).

## Output Format

All retention values are normalized to hours.

**Loki mode:**
```yaml
overrides:
  tenant-a:
    retention_period: 720h
  tenant-b:
    retention_period: 2160h
```

**Mimir mode:**
```yaml
overrides:
  tenant-a:
    compactor_blocks_retention_period: 2160h
  tenant-b:
    compactor_blocks_retention_period: 4320h
```

**Tempo mode:**
```yaml
overrides:
  tenant-a:
    compaction:
      block_retention: 336h
  tenant-b:
    compaction:
      block_retention: 720h
```

## Retention Field Mapping

| Mode  | Tenant CR Field              |
|-------|------------------------------|
| loki  | `spec.forProvider.retention.logs`    |
| mimir | `spec.forProvider.retention.metrics` |
| tempo | `spec.forProvider.retention.traces`  |

## Building

```bash
# Build binary
make build

# Run tests
make test

# Build Docker image
make docker
```

## Container Image

Container images are available from GitHub Container Registry:

```bash
docker pull ghcr.io/loafoe/compactor-orgmapper:latest
```

### Verifying Image Signatures

All container images are signed using [cosign](https://github.com/sigstore/cosign) with keyless signing. To verify the signature:

```bash
cosign verify ghcr.io/loafoe/compactor-orgmapper:latest \
  --certificate-identity-regexp='https://github.com/loafoe/compactor-orgmapper/' \
  --certificate-oidc-issuer='https://token.actions.githubusercontent.com'
```

## Running

```bash
# Run with default config
./compactor-orgmapper --config config.yaml

# Run with custom config path
./compactor-orgmapper --config /etc/compactor/config.yaml
```

## Deployment

Deploy as a sidecar container in your compactor pod:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: loki-compactor
spec:
  template:
    spec:
      containers:
        - name: compactor
          image: grafana/loki:latest
          args:
            - -config.file=/etc/loki/config.yaml
            - -runtime-config.file=/data/overrides.yaml
          volumeMounts:
            - name: overrides
              mountPath: /data

        - name: orgmapper
          image: compactor-orgmapper:latest
          args:
            - --config=/etc/orgmapper/config.yaml
          volumeMounts:
            - name: overrides
              mountPath: /data
            - name: orgmapper-config
              mountPath: /etc/orgmapper

      volumes:
        - name: overrides
          emptyDir: {}
        - name: orgmapper-config
          configMap:
            name: orgmapper-config
```

## RBAC

The sidecar needs permissions to list and watch Tenant CRs:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: compactor-orgmapper
rules:
  - apiGroups: ["tenant.orgmapper.m.crossplane.io"]
    resources: ["tenants"]
    verbs: ["get", "list", "watch"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRoleBinding
metadata:
  name: compactor-orgmapper
subjects:
  - kind: ServiceAccount
    name: compactor-orgmapper
    namespace: default
roleRef:
  kind: ClusterRole
  name: compactor-orgmapper
  apiGroup: rbac.authorization.k8s.io
```

## License

Apache 2.0
