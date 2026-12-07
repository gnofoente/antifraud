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
- **`worker`**: Go consumer (`cmd/worker/`) reading `antifraud.events` in the `antifraud-worker` consumer group.

## Event Contract

Defined in `schemas/antifraud.events.v1.schema.json` and `internal/events/purchase_event.go`:

- `purchase_id` (UUID)
- `customer_id` (UUID)
- `merchant_id` (UUID)
- `timestamp` (RFC 3339 date-time)

## Usage

Build and start the stack:

```bash
docker compose up -d --build
```

Check container status, resource usage, and worker logs:

```bash
docker compose ps
docker stats --no-stream
docker compose logs -f worker
```

Produce a test `PurchaseEvent` (using local `kafkactl`):

```bash
export CONTEXTS_DEFAULT_BROKERS=localhost:9094
echo '{"purchase_id":"11111111-1111-4111-8111-111111111111","customer_id":"22222222-2222-4222-8222-222222222222","merchant_id":"33333333-3333-4333-8333-333333333333","timestamp":"2026-12-07T23:00:00Z"}' | kafkactl produce antifraud.events
```

Consume persisted events from the beginning:

```bash
kafkactl consume antifraud.events --from-beginning --exit
```

Inspect PostgreSQL:

```bash
docker exec -it antifraud-postgres psql -U antifraud -d antifraud -c "\d purchases"
```

Run Go tests:

```bash
go test ./...
```

Stop the stack (keeps persisted Kafka and Postgres data in `./data/`):

```bash
docker compose down
```
