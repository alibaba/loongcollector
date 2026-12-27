# Outputs

A flusher is the final stage of a collection pipeline. It writes **events and event groups** to a destination such as a logging service, message queue, time series database, search engine, analytics service, local file or stdout. Each pipeline needs **at least one flusher**. You can configure **multiple flushers** to send events to several destinations.

LoongCollector provides two types of flushers.

- **Native flushers (C++)** run in the collector core and support native routing.
- **Go flushers** load through the plugin runtime and integrate with open source and custom systems.

## Types of flushers

### Native plugins

Native flushers are written in C++.

- They share the collector's runtime and can send data directly from a native pipeline.
- Use `flusher_sls` for SLS, `flusher_blackhole` to discard events during tests, `flusher_file` for local files and `flusher_kafka_native` for Kafka.
- All-native pipelines support [routing to multiple flushers](native/router.md). Set `Match` on each flusher. No separate `router` plugin is needed.

| Name | Maintainer | Description |
| --- | --- | --- |
| `flusher_blackhole`<br>[Black hole](native/flusher-blackhole.md) | SLS team | Discards events, typically for load tests or as a placeholder. |
| `flusher_file`<br>[Local file](native/flusher-file.md) | SLS team | Writes data such as self-monitoring metrics to a local file. |
| `flusher_kafka_native`<br>[Kafka](native/flusher-kafka.md) | [ChaoEcho](https://github.com/ChaoEcho) | Sends data to Kafka with the native C++ implementation. |
| `flusher_sls`<br>[SLS](native/flusher-sls.md) | SLS team | Writes to Alibaba Cloud Simple Log Service (SLS). |

The table is sorted by plugin **Type**.

### Go plugins

Go flushers offer the following integrations and options.

- Destinations include HTTP, ClickHouse, Doris, Elasticsearch, Kafka, Loki, OTLP, Prometheus Remote Write and Pulsar.
- Check each plugin's guide for batching, retries and authentication. Tune these settings for your destination.
- For **extensions** such as `ext_basicauth` and `ext_request_breaker`, see [Extensions in the plugin overview](../overview.md#extensions).

| Name | Maintainer | Description |
| --- | --- | --- |
| `flusher_aliyun_datahub`<br>[DataHub](extended/flusher-aliyun-datahub.md) | Community<br>[panjx](https://github.com/panjxhhhhh) | Writes to Alibaba Cloud DataHub. |
| `flusher_aliyun_odps`<br>[ODPS](extended/flusher-aliyun-odps.md) | Community<br>[panjx](https://github.com/panjxhhhhh) | Writes to Alibaba Cloud MaxCompute (ODPS). |
| `flusher_clickhouse`<br>[ClickHouse](extended/flusher-clickhouse.md) | Community<br>[kl7sn](https://github.com/kl7sn) | Writes to ClickHouse. |
| `flusher_doris`<br>[Apache Doris](extended/flusher-doris.md) | Community | Writes to Apache Doris with Stream Load. |
| `flusher_elasticsearch`<br>[ElasticSearch](extended/flusher-elasticsearch.md) | Community<br>[joeCarf](https://github.com/joeCarf) | Writes to Elasticsearch. |
| `flusher_http`<br>[HTTP](extended/flusher-http.md) | Community<br>[snakorse](https://github.com/snakorse) | Sends data to a custom HTTP backend. |
| `flusher_kafka_v2`<br>[Kafka V2](extended/flusher-kafka-v2.md) | Community<br>[shalousun](https://github.com/shalousun) | Recommended Go flusher for Kafka. |
| `flusher_loki`<br>[Loki](extended/flusher-loki.md) | Community<br>[abingcbc](https://github.com/abingcbc) | Pushes logs to Grafana Loki. |
| `flusher_otlp`<br>[OTLP](extended/flusher-otlp.md) | Community<br>[liuhaoyang](https://github.com/liuhaoyang) | Sends logs, metrics and traces to an OTLP backend. |
| `flusher_prometheus`<br>[Prometheus](extended/flusher-prometheus.md) | Community | Sends metrics to a Prometheus-compatible database using Remote Write. |
| `flusher_pulsar`<br>[Pulsar](extended/flusher-pulsar.md) | Community<br>[shalousun](https://github.com/shalousun) | Writes to Apache Pulsar. |
| `flusher_stdout`<br>[Stdout or file](extended/flusher-stdout.md) | SLS team | Writes to stdout or a file for local debugging and troubleshooting. |

The table is sorted by plugin **Type**. See the [plugin overview](../overview.md) for stability levels and related links.

## Feature comparison

| Feature | Native flusher | Go flushers |
| --- | --- | --- |
| Implementation language | C++ | Golang |
| Typical uses | SLS, routing, local files, discarding events and native Kafka | Open source systems, custom HTTP endpoints and SDK integrations |
| Loading | Built into the core | Loaded dynamically by the plugin runtime |
| Routing with `Match` | All-native pipelines only | Unsupported |

## Usage

- Each [collection configuration](../../configuration/collection-config.md) needs at least one entry in `flushers`. Check that the destination supports the event types and encoding.
- If a pipeline uses a Go input, processor or flusher, its only allowed native output is a single `flusher_sls`. For example, `service_mock` can feed `flusher_stdout` but cannot feed `flusher_file` directly.
- With multiple outputs on the same Go delivery path, the framework waits for all outputs to be ready, then calls them in turn. One unavailable output can block the others. If a plugin's `Export` returns an error, the framework does not automatically resend the entire batch. Check each plugin's retry and queue settings.
- An all-native pipeline can route events by type or group tag using each flusher's [`Match`](native/router.md) setting.
- Configure credentials before writing to SLS. For HTTP authentication and circuit breaking, see [Extensions](../overview.md#extensions).

## Choosing a flusher

1. **Alibaba Cloud SLS**. Use the native `flusher_sls` and configure the endpoint, project, Logstore and settings such as `TelemetryType`.
2. **Local debugging or CI**. Use `flusher_stdout` to inspect serialized output. For throughput testing without a downstream service, use `flusher_blackhole`.
3. **Kafka**. Evaluate `flusher_kafka_v2` first for new deployments. For an all-native pipeline, consider the C++ `flusher_kafka_native`.
4. **ClickHouse, Doris, Elasticsearch, Loki, Pulsar, HTTP, OTLP or Prometheus**. Choose the corresponding Go flusher and configure batching, retries, TLS and authentication for the destination.
5. **Multiple destinations**. Check each flusher's matching conditions to avoid unintentional duplicates from overlapping rules. For legacy Kafka configurations, see the [migration notes](extended/flusher-kafka.md).
