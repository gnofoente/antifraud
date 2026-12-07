#!/bin/sh
set -eu

create_topic() {
  topic="$1"
  partitions="$2"
  retention_bytes="$3"
  segment_bytes="$4"

  if ! kafkactl get topics -o compact | grep -qx "$topic"; then
    kafkactl create topic "$topic" \
      --partitions "$partitions" \
      --replication-factor 1 \
      --config "retention.bytes=$retention_bytes" \
      --config "segment.bytes=$segment_bytes"
  fi
}

# Declare topics here: <name> <partitions> <retention.bytes> <segment.bytes>
create_topic "antifraud.events" 3 52428800 10485760

echo "Topics ready:"
kafkactl get topics
