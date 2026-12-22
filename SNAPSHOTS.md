# Docker Stats Snapshots

## 2026-12-22 09:31 — Phase 0 (No Timestamp Index, Locust CSV)

### Locust Stats

**Total RPS:** 199.5 | **Failures:** 0 (0.00%)

| Method | Endpoint | Requests | Failures | RPS | Avg (ms) | p95 (ms) | p99 (ms) |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| POST | `/purchases` | 7348 | 0 | 167.9 | 16.0 | 39 | 61 |
| GET | `/purchases/ranking` | 1384 | 0 | 31.6 | 4862.2 | 7500 | 7600 |
| - | `Aggregated` | 8732 | 0 | 199.5 | 784.1 | 7200 | 7500 |

## 2026-12-22 09:35 — Phase 1 (Timestamp Index, Locust CSV)

### Locust Stats

**Total RPS:** 307.5 | **Failures:** 0 (0.00%) | **DB Size:** ~246,490 records (estimated)

| Method | Endpoint | Requests | Failures | RPS | Avg (ms) | p95 (ms) | p99 (ms) |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| POST | `/purchases` | 12318 | 0 | 258.3 | 18.7 | 48 | 67 |
| GET | `/purchases/ranking` | 2345 | 0 | 49.2 | 1682.5 | 2500 | 2600 |
| - | `Aggregated` | 14663 | 0 | 307.5 | 284.8 | 2100 | 2500 |
