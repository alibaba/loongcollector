# Kafka

## Overview

The legacy Go `flusher_kafka` plugin has been removed. For new configurations, use [`flusher_kafka_v2`](flusher-kafka-v2.md). All-native pipelines can also use [`flusher_kafka_native`](../native/flusher-kafka.md).

## Stability

[Removed](../../stability-level.md). To migrate, follow the new plugin's examples to configure brokers, topics, serialization, partitioning and authentication. Verify message content, keys and partition distribution on a test topic before switching production traffic. Changing only `Type` may leave old parameters ineffective.
