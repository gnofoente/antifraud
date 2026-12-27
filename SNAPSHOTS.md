# Locust Snapshots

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

**Total RPS:** 307.5 | **Failures:** 0 (0.00%)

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

## 2026-12-23 06:54 — Phase 1b (Covering Index, Locust CSV)

### Locust Stats

**Total RPS:** 533.6 | **Failures:** 0 (0.00%)

| Method | Endpoint | Requests | Failures | RPS | Avg (ms) | p95 (ms) | p99 (ms) |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| POST | `/purchases` | 11013 | 0 | 456.7 | 31.0 | 85 | 120 |
| GET | `/purchases/ranking` | 1854 | 0 | 76.9 | 2146.2 | 3500 | 3700 |
| - | `Aggregated` | 12867 | 0 | 533.6 | 335.8 | 2900 | 3500 |

## 2026-12-27 07:43 — Phase 3a (Redis 30s Cache-Aside, Locust CSV)

### Locust Stats

**Total RPS:** 721.9 | **Failures:** 0 (0.00%)

| Method | Endpoint | Requests | Failures | RPS | Avg (ms) | p95 (ms) | p99 (ms) |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| POST | `/purchases` | 40400 | 0 | 600.7 | 84.0 | 130 | 150 |
| GET | `/purchases/ranking` | 8150 | 0 | 121.2 | 56.8 | 83 | 110 |
| - | `Aggregated` | 48550 | 0 | 721.9 | 79.4 | 130 | 150 |

## 2026-12-27 07:50 — Phase 3a (Redis 30s Cache-Aside, Locust CSV)

### Locust Stats

**Total RPS:** 983.1 | **Failures:** 0 (0.00%)

| Method | Endpoint | Requests | Failures | RPS | Avg (ms) | p95 (ms) | p99 (ms) |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| POST | `/purchases` | 42887 | 0 | 818.7 | 179.4 | 250 | 280 |
| GET | `/purchases/ranking` | 8613 | 0 | 164.4 | 139.4 | 190 | 210 |
| - | `Aggregated` | 51500 | 0 | 983.1 | 172.7 | 250 | 270 |

## 2026-12-27 16:25 — Phase 3a — Singleflight (1500 RPS)

### Locust Stats

**Users:** 0 | **Total RPS:** 1425.3 | **Fail Ratio:** 0.00%

| Method | Endpoint | Requests | Failures | RPS | Avg (ms) | p95 (ms) | p99 (ms) |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| POST | `/purchases` | 96592 | 0 | 748.8 | 167.4 | 250 | 310 |
| GET | `/purchases/ranking` | 96501 | 0 | 751.2 | 155.9 | 250 | 290 |
| - | `Aggregated` | 193093 | 0 | 1500.0 | 161.6 | 250 | 300 |

## 2026-12-27 16:34 — Phase 3a — Singleflight, 0.50 vCPU (1500 RPS)

### Locust Stats

**Users:** 0 | **Total RPS:** 1399.1 | **Fail Ratio:** 0.00%

| Method | Endpoint | Requests | Failures | RPS | Avg (ms) | p95 (ms) | p99 (ms) |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| POST | `/purchases` | 67539 | 0 | 766.3 | 128.2 | 210 | 250 |
| GET | `/purchases/ranking` | 67386 | 0 | 770.6 | 100.5 | 170 | 200 |
| - | `Aggregated` | 134925 | 0 | 1536.9 | 114.4 | 190 | 240 |
