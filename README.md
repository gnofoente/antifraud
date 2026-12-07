# Antifraud Distributed System

Containerized distributed system simulation built with minimal CPU, memory, and disk overhead.

## Current Components

- **`kafka` (`antifraud-kafka`)**: Single-node Apache Kafka in KRaft mode (no ZooKeeper) using `apache/kafka-native:3.9.0`.
  - **Container-to-container**: `kafka:9092` (on `antifraud-net` bridge network)
  - **Host access**: `localhost:9094`
  - **Resource limits**: 0.50 CPU, 256 MiB RAM, 10 MiB log segments, 50 MiB retention per partition
- **`kafka-init` (`antifraud-kafka-init`)**: One-shot init container (`deviceinsight/kafkactl:latest`) that creates the `antifraud.events` topic (3 partitions, persisted in `./data/kafka`).

## Usage

Start the stack:

```bash
docker compose up -d
```

Check container status and resource usage:

```bash
docker compose ps
docker stats --no-stream antifraud-kafka
```

Produce a test event:

```bash
echo '{"event_id":"1","amount":42.50}' | docker run --rm -i --network antifraud-net \
  -e CONTEXTS_DEFAULT_BROKERS=kafka:9092 \
  deviceinsight/kafkactl:latest produce antifraud.events
```

Consume persisted events from the beginning:

```bash
docker run --rm --network antifraud-net \
  -e CONTEXTS_DEFAULT_BROKERS=kafka:9092 \
  deviceinsight/kafkactl:latest consume antifraud.events --from-beginning --exit
```

Stop the stack (keeps persisted events in volume):

```bash
docker compose down
```
