# Load & Architecture Benchmark Plan

A structured plan to stress-test the antifraud pipeline, find its bottlenecks, and measure how each architectural swap changes **RPS / vCPU**, **RPS / MiB**, **p95 latency**, and **Kafka consumer lag**.

## Ground Rules for Apples-to-Apples Comparisons
- Keep container resource limits in `compose.yml` (`0.25` vCPU on `server`/`worker`, `0.50` vCPU on `postgres`/`kafka`) constant across runs.
- Keep the same Locust read/write ratio (`5:1` in `loadtest/locustfile.py`) when comparing phases.
- Record **RPS**, **p95/p99 latency**, **CPU %**, **RAM (MiB)**, and **Kafka lag** for each phase.

---

## Phase 0: Make the Services Sweat (Baseline Ceiling)

1. Start the stack:
   ```bash
   docker compose up -d --build
   ```
2. Ramp up Locust (`http://localhost:8089`):
   ```bash
   locust -f loadtest/locustfile.py --host http://localhost:8080
   ```
   - Start with `constant_pacing(1)`: test `10` → `50` → `100` → `250` users.
   - Switch `wait_time` to `constant(0)` in `loadtest/locustfile.py` to push max burst throughput until p95 spikes, errors appear, or Kafka lag climbs.
3. Monitor bottlenecks while load runs:
   ```bash
   # Container CPU, RAM, and I/O
   docker stats

   # Kafka consumer lag (is worker keeping up with server?)
   export CONTEXTS_DEFAULT_BROKERS=localhost:9094
   kafkactl describe consumer-group antifraud-worker

   # Postgres query plan as table grows
   docker exec -it antifraud-postgres psql -U antifraud -d antifraud -c \
     "EXPLAIN ANALYZE SELECT customer_id, COUNT(*) FROM purchases WHERE timestamp >= NOW() - INTERVAL '1 hour' GROUP BY customer_id ORDER BY 2 DESC LIMIT 100;"
   ```

---

## Phase 1: SQL Index (0 Extra Containers)
- **Hypothesis**: `GET /purchases/ranking` degrades into a slow `Seq Scan` on `postgres` (`0.50` vCPU) as `purchases` grows.
- **Change**: Add `migrations/002_idx_timestamp.up.sql` (`CREATE INDEX IF NOT EXISTS idx_purchases_timestamp ON purchases (timestamp DESC);`).
- **Measure**: Re-run the same Locust load and compare `GET /purchases/ranking` p95 latency and `postgres` CPU %.

## Phase 2: Batched Ingestion & Partition Scaling (`worker`)
- **Hypothesis**: 1-by-1 `INSERT` + `CommitRecords` per message limits `worker` throughput and builds Kafka lag under heavy writes.
- **Changes**:
  1. Batch all records from each `PollFetches` call using `pgx.Batch` (or `CopyFrom`), then commit offsets once per batch.
  2. Scale workers across the 3 partitions: `docker compose up -d --scale worker=3`.
- **Measure**: Max write RPS before Kafka consumer lag grows.

## Phase 3: Redis Cache / Sorted Set (`redis:7-alpine`)
- **Hypothesis**: Even with an index, repeated `GROUP BY` aggregations on Postgres burn CPU on every `GET /purchases/ranking`.
- **Change**: Add a lightweight `redis:7-alpine` container (~15 MiB RAM).
  - Option A: Cache the `GET /purchases/ranking` JSON response for a short TTL (e.g. 5s).
  - Option B: Have `worker` update a Redis Sorted Set (`ZINCRBY` / `ZREVRANGE`) so ranking reads bypass SQL entirely.
- **Measure**: `GET /purchases/ranking` RPS / vCPU and `postgres` CPU %.

## Phase 4: Pre-Aggregated Rollups / No-SQL
- **Hypothesis**: Scanning raw event rows at read time doesn't scale linearly with event volume.
- **Change**: Maintain pre-aggregated per-minute / per-hour customer counters in the stream consumer (in Redis buckets or a rollup table/columnar store) instead of aggregating raw events on read.
- **Measure**: Read latency stability as total stored events grows 10x+.

---

## Results Log

| Phase | Max Sustainable RPS | p95 Write (ms) | p95 Read (ms) | Bottleneck Service | Peak CPU % | Peak RAM (MiB) |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| Phase 0 (Baseline) | | | | | | |
| Phase 1 (Timestamp Index) | | | | | | |
| Phase 2 (Batched + 3 Workers) | | | | | | |
| Phase 3 (Redis) | | | | | | |
| Phase 4 (Rollups / No-SQL) | | | | | | |
