# Runbook: CatalogTargetDown

Prometheus has not been able to scrape a catalog-api instance for 2 minutes.

1. Is the pod running? `kubectl -n catalog get pods -o wide`
2. Is the liveness probe failing? `kubectl -n catalog describe pod <pod>` (look at Events).
3. Check logs: `kubectl -n catalog logs <pod> --previous`
4. Did a NetworkPolicy or ServiceMonitor change? Compare with the previous Helm release.

If every instance is down, treat it as a full outage: page the incident commander and
roll back the most recent change.
