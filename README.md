# Antifraud Distributed System

Containerized distributed system simulation built with minimal CPU, memory, and disk overhead.

## Current Components

- **`kafka` (`antifraud-kafka`)**: Single-node Apache Kafka in KRaft mode (no ZooKeeper) using `apache/kafka-native:3.9.0`.
  - **Container-to-container**: `kafka:9092` (on `antifraud-net`)
  - **Host access**: `localhost:9094`
  - **Config & persistence**: `kafka/kafka.env`, persisted in `./data/kafka` (`0.50` CPU, `256 MiB` RAM limit)
- **`kafka-init` (`antifraud-kafka-init`)**: One-shot `deviceinsight/kafkactl:latest` container running `kafka/init-topics.sh` to create `antifraud.events` (3 partitions).
- **`postgres` (`antifraud-postgres`)**: PostgreSQL 17 (`postgres:17-alpine`) tuned for low memory.
  - **Container-to-container**: `postgres:5432` (on `antifraud-net`)
  - **Host access**: `localhost:5433`
  - **Config & persistence**: `postgres/postgres.env`, persisted in `./data/postgres` (`0.50` CPU, `128 MiB` RAM limit)
- **`postgres-migrate` (`antifraud-postgres-migrate`)**: One-shot `migrate/migrate:latest` container applying `migrations/*.sql`.
- **`redis`**: Redis (`redis:alpine`) with AOF persistence (`--appendonly yes`).
  - **Container-to-container**: `redis:6379` (on `antifraud-net`)
  - **Host access**: `localhost:6379`
  - **Persistence**: `./data/redis` (`0.25` CPU, `64 MiB` RAM limit)
- **`worker`**: Go consumer (`cmd/worker/`) reading `antifraud.events` in the `antifraud-worker` consumer group and persisting idempotently to Postgres (`0.25` CPU, `64 MiB` RAM limit).
- **`server`**: Go HTTP server (`cmd/server/`) on `localhost:8080` (`0.25` CPU, `64 MiB` RAM limit):
  - `POST /purchases` — validates `PurchaseEvent` and publishes to `antifraud.events` (`202 Accepted`)
  - `GET /purchases/ranking` — returns top 100 `customer_id`s by purchase count in the last hour (30s Redis cache-aside on `purchases:ranking:1h`)

## Event Contract

Defined in `schemas/antifraud.events.v1.schema.json` and `internal/events/purchase_event.go`:

- `purchase_id` (UUID)
- `customer_id` (UUID)
- `merchant_id` (UUID)
- `timestamp` (RFC 3339 date-time)

## Usage

### 1. Start the stack

```bash
docker compose up -d --build
```

Check container status and resource usage:

```bash
docker compose ps
docker stats --no-stream
```

### 2. Smoke-test the API

Send a purchase (`202 Accepted`):

```bash
curl -i -X POST http://localhost:8080/purchases \
  -H 'Content-Type: application/json' \
  -d '{"purchase_id":"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa","customer_id":"22222222-2222-4222-8222-222222222222","merchant_id":"33333333-3333-4333-8333-333333333333","timestamp":"2026-12-16T17:00:00Z"}'
```

Query the last-hour top 100 customer ranking:

```bash
curl -s http://localhost:8080/purchases/ranking
```

### 3. Run Locust load tests

Install Locust (once):

```bash
brew install locust
```

Start Locust against `http://localhost:8080` (`5:1` write/read ratio, `1` req/s per user via `constant_pacing(1)`):

```bash
locust -f loadtest/locustfile.py --host http://localhost:8080
```

Open `http://localhost:8089` to configure users and start the test, or run headless (e.g. 10 users for 30s):

```bash
locust -f loadtest/locustfile.py --host http://localhost:8080 --headless -u 10 -r 5 -t 30s
```

Monitor container CPU, RAM, and I/O while load testing:

```bash
docker stats
```

### 4. Inspect Kafka, Postgres, and Tests

```bash
# Watch worker logs
docker compose logs -f worker

# Consume persisted Kafka events
export CONTEXTS_DEFAULT_BROKERS=localhost:9094
kafkactl consume antifraud.events --from-beginning --exit

# Connect to PostgreSQL
docker exec -it antifraud-postgres psql -U antifraud -d antifraud

# Run Go unit tests
go test ./...
```

### 5. Stop the stack

Stops all containers while keeping persisted Kafka and Postgres data in `./data/`:

```bash
docker compose down
```

## Database Migrations

Install `migrate` locally (once) if you prefer running it outside Docker:

```bash
brew install golang-migrate
```

1. **Create a new sequential migration** (generates `.up.sql` and `.down.sql` in `migrations/`):

   ```bash
   # Local CLI
   migrate create -ext sql -dir migrations -seq <migration_name>

   # Or via Docker
   docker run --rm -v "$(pwd)/migrations:/migrations" migrate/migrate:latest \
     create -ext sql -dir /migrations -seq <migration_name>
   ```

2. **Apply pending migrations**:

   ```bash
   # Local CLI (against host port 5433)
   migrate -path migrations -database "postgres://antifraud:antifraud@localhost:5433/antifraud?sslmode=disable" up

   # Or via Compose
   docker compose up -d postgres-migrate
   docker compose logs postgres-migrate
   ```

3. **Roll back the last migration** (`down 1`):

   ```bash
   # Local CLI
   migrate -path migrations -database "postgres://antifraud:antifraud@localhost:5433/antifraud?sslmode=disable" down 1

   # Or via Docker
   docker run --rm --network antifraud-net \
     -v "$(pwd)/migrations:/migrations:ro" \
     migrate/migrate:latest \
     -path=/migrations \
     -database="postgres://antifraud:antifraud@postgres:5432/antifraud?sslmode=disable" \
     down 1
   ```
