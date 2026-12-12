# Runbook: SLO burn-rate alert

**Alerts:** `CatalogAvailabilityBurnRatePage`, `CatalogAvailabilityBurnRateTicket`,
`CatalogLatencyBurnRatePage`, `CatalogLatencyBurnRateTicket`

## What it means
catalog-api is using up its 30-day error budget faster than it can afford to.
The `window` label tells you how fast:

| Severity | Burn rate | Long / short window | Budget consumed |
|----------|-----------|---------------------|-----------------|
| page     | 14.4x     | 1h / 5m             | 2% in 1 hour    |
| page     | 6x        | 6h / 30m            | 5% in 6 hours   |
| ticket   | 3x        | 1d / 2h             | 10% in 1 day    |
| ticket   | 1x        | 3d / 6h             | 10% in 3 days   |

The short window lets the alert clear quickly once the problem is fixed.

## Triage (first 10 minutes)
1. Open the **catalog-api / SLOs** Grafana dashboard. Is it errors (availability) or slowness (latency)?
2. Check **Responses by status code** and **Latency percentiles**. Is one route responsible?
3. Did anything change? `helm history catalog-api -n catalog`, recent merges, config changes.
4. Check pod health: `kubectl -n catalog get pods`, `kubectl -n catalog describe deploy/catalog-api`,
   restarts, OOMKills, HPA stuck at max replicas.

## Mitigate
- **Recent deploy:** roll back first, debug later: `helm rollback catalog-api -n catalog`.
- **Saturation:** HPA pinned at `maxReplicas`: raise it or scale manually.
- **Local lab:** fault injection may be on: `make chaos-off`.

## Afterwards
Write a blameless postmortem if more than 20% of the monthly budget was consumed,
and review whether the SLO and alert thresholds still match what users expect.
