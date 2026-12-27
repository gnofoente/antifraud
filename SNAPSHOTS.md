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

## 2026-12-22 18:53 — Phase 1b (Covering Index / Index Only Scan, Locust CSV)

### Locust Stats

**Total RPS:** 477.2 | **Failures:** 0 (0.00%)

| Method | Endpoint | Requests | Failures | RPS | Avg (ms) | p95 (ms) | p99 (ms) |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| POST | `/purchases` | 12056 | 0 | 397.4 | 73.4 | 110 | 130 |
| GET | `/purchases/ranking` | 2422 | 0 | 79.8 | 114.1 | 240 | 330 |
| - | `Aggregated` | 14478 | 0 | 477.2 | 80.2 | 140 | 270 |

## 2026-12-23 06:54 — Phase 1b (Covering Index, 750 Users / 562.7 RPS Peak, Locust CSV)

### Locust Stats

**Users:** 750 | **Peak RPS:** 562.7 (Run Avg: 533.6) | **Failures:** 0 (0.00%)

| Method | Endpoint | Requests | Failures | RPS | Avg (ms) | p95 (ms) | p99 (ms) |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| POST | `/purchases` | 11013 | 0 | 456.7 | 31.0 | 85 | 120 |
| GET | `/purchases/ranking` | 1854 | 0 | 76.9 | 2146.2 | 3500 | 3700 |
| - | `Aggregated` | 12867 | 0 | 533.6 | 335.8 | 2900 | 3500 |
