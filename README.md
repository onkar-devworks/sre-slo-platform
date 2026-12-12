# sre-slo-platform

[![ci](https://github.com/onkar-devworks/sre-slo-platform/actions/workflows/ci.yml/badge.svg)](https://github.com/onkar-devworks/sre-slo-platform/actions/workflows/ci.yml)
![Go](https://img.shields.io/badge/Go-1.24-00ADD8?logo=go&logoColor=white)
![Kubernetes](https://img.shields.io/badge/Kubernetes-Helm-326CE5?logo=kubernetes&logoColor=white)
![Terraform](https://img.shields.io/badge/Terraform-GKE-7B42BC?logo=terraform&logoColor=white)
![Prometheus](https://img.shields.io/badge/Prometheus-SLOs-E6522C?logo=prometheus&logoColor=white)

An end-to-end, **SLO-driven reference platform** for a containerized Go microservice:
instrumented code, multi-window multi-burn-rate alerting with unit-tested rules,
Grafana dashboards, a hardened Helm chart, Terraform for GKE Autopilot with keyless
CI/CD, and a local lab where you can inject faults and watch the alerts fire.

> This is a portfolio / reference project. Everything runs locally with Docker Compose;
> the Terraform and deploy workflow are written to be applied to a real GCP project, but
> no production deployment is claimed.

![Grafana SLO dashboard during an injected incident](docs/img/grafana-slo-dashboard.png)

<sub>The provisioned Grafana dashboard in the local lab while faults are being injected:
burn rates cross the 14.4x/6x paging thresholds and the latency SLI drops. The lab compresses
time, so the 30-day error budget shows as overspent within minutes.</sub>

---

## What it demonstrates

| Area | Implementation |
|------|----------------|
| **SLIs & SLOs** | Availability (99.9% non-5xx) and latency (99% < 300ms) SLOs over 30 days, recorded from RED metrics. Histogram buckets are aligned to the 300ms threshold so the latency SLI is exact. |
| **Alerting on SLOs** | Multi-window, multi-burn-rate alerts (14.4x/6x page, 3x/1x ticket) per the Google SRE Workbook. Alertmanager routes pages vs tickets and inhibits redundant tickets. |
| **Tested monitoring** | `promtool test rules` unit tests prove the alerts fire for real incidents and stay quiet for healthy traffic. |
| **Observability** | Provisioned Grafana dashboard: error budget remaining, burn rate per window, RED metrics, latency percentiles. |
| **Service reliability patterns** | Liveness vs readiness probes, readiness flips to 503 before graceful drain on SIGTERM, server timeouts, request body limits, low-cardinality metric labels. |
| **Chaos engineering** | Opt-in `/admin/chaos` endpoint injects errors/latency to exercise SLOs, alerts and runbooks. |
| **Kubernetes** | Helm chart with HPA, PodDisruptionBudget, zero-downtime rolling updates, topology spread, NetworkPolicy, restricted securityContext (non-root, read-only FS, no capabilities), optional ServiceMonitor + PrometheusRule. |
| **Infrastructure as Code** | Terraform: VPC, private GKE Autopilot with Managed Prometheus, Artifact Registry with cleanup policy, Workload Identity Federation for GitHub Actions (no service-account keys). |
| **CI/CD** | GitHub Actions: gofmt/vet/staticcheck, race tests, govulncheck, promtool, helm lint + kubeconform, terraform validate, image build + smoke test, push to GHCR. Manual gated deploy with `helm --atomic` rollback. |
| **Supply chain** | Multi-stage build into distroless `nonroot`, static binary, build metadata exposed as a metric. |
| **Operations** | Runbooks linked from every alert. |

## Architecture

```mermaid
flowchart LR
    subgraph lab["Local lab (docker compose)"]
        LG[loadgen] -->|HTTP| API[catalog-api<br/>Go service]
        API -->|/metrics| PROM[(Prometheus<br/>SLO recording +<br/>burn-rate rules)]
        PROM -->|alerts| AM[Alertmanager<br/>page / ticket routing]
        PROM --> GRAF[Grafana<br/>SLO dashboard]
        YOU((you)) -.->|PUT /admin/chaos| API
    end
```

```mermaid
flowchart LR
    DEV[git push] --> GHA[GitHub Actions CI<br/>test · lint · promtool<br/>helm · terraform · build]
    GHA -->|image| GHCR[(GHCR)]
    GHA -. manual deploy<br/>OIDC / WIF, no keys .-> GCP
    subgraph GCP["Google Cloud (Terraform)"]
        AR[(Artifact Registry)] --> GKE[GKE Autopilot<br/>private nodes]
        GKE --> GMP[Managed Service<br/>for Prometheus]
    end
    GHCR --> AR
```

## Quick start

Requirements: Docker with Compose. Go 1.24 for running tests.

```bash
make up                         # build and start the whole lab
open http://localhost:3000      # Grafana -> "catalog-api / SLOs"
```

| URL | What |
|-----|------|
| http://localhost:8080/v1/products | the API |
| http://localhost:9090/alerts | Prometheus alerts |
| http://localhost:9093 | Alertmanager |
| http://localhost:3000 | Grafana (anonymous viewer) |

### Break it on purpose

```bash
make chaos-errors    # 20% of requests return 503
# ~3-4 minutes later: CatalogAvailabilityBurnRatePage fires (1h and 6h windows),
# routed to "oncall-page"; the matching ticket alerts are inhibited.
make chaos-latency   # 30% of requests take 500ms -> CatalogLatencyBurnRatePage
make chaos-off
make down
```

### What you'll see

Prometheus fires the multi-window burn-rate alerts:

![Firing SLO alerts in Prometheus](docs/img/prometheus-alerts.png)

Alertmanager routes the pages to the on-call receiver, and the matching ticket alerts are inhibited:

![Alertmanager routing the page alerts](docs/img/alertmanager.png)

## The SLOs

| SLO | SLI | Objective | Error budget (30d) |
|-----|-----|-----------|--------------------|
| Availability | share of requests without a 5xx response | 99.9% | 43 min of full outage |
| Latency | share of requests served in < 300ms | 99% | 1% of requests may be slow |

Burn-rate alerts (both SLOs):

| Severity | Burn rate | Long window | Short window | Meaning |
|----------|-----------|-------------|--------------|---------|
| page | 14.4x | 1h | 5m | 2% of monthly budget in 1 hour |
| page | 6x | 6h | 30m | 5% of monthly budget in 6 hours |
| ticket | 3x | 1d | 2h | 10% of monthly budget in 1 day |
| ticket | 1x | 3d | 6h | 10% of monthly budget in 3 days |

Rules: [`observability/prometheus/slo-rules.yml`](observability/prometheus/slo-rules.yml),
tests: [`slo-rules.test.yml`](observability/prometheus/slo-rules.test.yml),
runbook: [`docs/runbooks/slo-burn-rate.md`](docs/runbooks/slo-burn-rate.md).

## API

| Method | Path | Notes |
|--------|------|-------|
| GET | `/v1/products` | list products |
| GET | `/v1/products/{id}` | 404 if missing |
| PUT | `/v1/products/{id}` | JSON body, validated, unknown fields rejected |
| GET | `/healthz` | liveness |
| GET | `/readyz` | readiness; 503 during startup and shutdown drain |
| GET | `/metrics` | Prometheus metrics |
| GET/PUT | `/admin/chaos` | only when `ENABLE_ADMIN=true` |

Configuration: `LISTEN_ADDR` (default `:8080`), `SHUTDOWN_DRAIN` (default `5s`), `ENABLE_ADMIN` (default `false`).

## Deploying to GKE (optional)

```bash
cd deploy/terraform
cp terraform.tfvars.example terraform.tfvars   # set project_id
terraform init && terraform apply
```

Then set the repository secrets `GCP_WIF_PROVIDER` and `GCP_DEPLOYER_SA` (Terraform outputs)
and the variables `GCP_PROJECT_ID`, `GCP_REGION`, `GKE_CLUSTER`, and run the **deploy**
workflow with an image SHA. To use the SLO rules with kube-prometheus-stack, install the
chart with `--set serviceMonitor.enabled=true --set prometheusRule.enabled=true`.

## Repository layout

```
cmd/catalog-api/          service entrypoint, graceful shutdown
cmd/loadgen/              synthetic traffic for the lab
internal/                 server, metrics, chaos, store (+ tests)
observability/            Prometheus config + SLO rules + tests, Alertmanager, Grafana
deploy/helm/catalog-api/  Helm chart
deploy/terraform/         GKE Autopilot, Artifact Registry, Workload Identity Federation
docs/runbooks/            on-call runbooks linked from alerts
.github/workflows/        ci.yml, deploy.yml
```

## Local checks

```bash
make test lint      # Go
make rules          # promtool check + unit tests (needs promtool)
make helm           # needs helm + kubeconform
make tf             # needs terraform
```

## License

MIT
