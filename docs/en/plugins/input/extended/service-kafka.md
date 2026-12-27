# Kafka

## Overview

`service_kafka` consumes Kafka messages, decodes them according to `Format` and submits events.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | ✓ | ✓ |

The output depends on `Format`. For example, `raw` produces logs, `otlp_metricv1` produces metrics and `otlp_tracev1` produces spans.

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use LoongCollector v3.0.5 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
|---------------------------|---------|------|---------------------------------------------------------------------------------------------------------------------------------------------|
| Type | string | Yes | Set to `service_kafka`. |
| Format | string | No | Message format, such as `raw`, `sls`, `prometheus`, `otlp_metricv1` or `otlp_tracev1`. The default `raw` writes the message value to a log field. A nonempty message key becomes the field name. An empty key selects `content`. |
| Version | string | No | Kafka protocol version. Uses Sarama's default version if omitted. |
| Brokers | Array | Yes | List of Kafka broker addresses. |
| ConsumerGroup | string | Yes | Kafka consumer group name. |
| Topics | Array | Yes | List of Kafka topics to consume. |
| ClientID | string | Yes | Consumer client ID. Set a nonempty string. |
| Offset | string | No | Initial offset. Choose `oldest` (default) to start at the earliest available offset or `newest` to start at the end. |
| SASLUsername | string | No | SASL user name. |
| SASLPassword | string | No | SASL password. |
| Assignor | string | No | Consumer group partition assignment strategy. Choose `range` (default), `roundrobin` or `sticky`. |
| FieldsExtend | bool | No | Allow additional field types when decoding InfluxDB data. Defaults to `false`. |

`Format` selects the protocol. The legacy `Decoder` and `MaxMessageLen` fields do not affect decoding. The `raw` format reads message values directly and ignores `DisableUncompress`. For OTLP, set the Kafka `Content-Type` header to `application/json` for JSON. The default is `application/x-protobuf`. Messages that fail decoding are skipped. Verify the format with a test consumer group first.

The plugin marks a message as consumed after putting it on an internal channel, before downstream acknowledgement. Check the consumer group's committed offsets, decoder alarms and actual records at the destination.

The plugin enables SASL only if both `SASLUsername` and `SASLPassword` are nonempty. This input does not enable TLS, and the Kafka flusher's TLS options do not apply here. SASL authentication alone provides no transport encryption in this plugin. Use a controlled environment that meets your transport security requirements and verify authentication on the receiver.

## Examples

Use consumer group `test-group` to read from `topicA` and `topicB` on the local Kafka broker and write to stdout.

* Input

```json
{"payload":"foo"}
```

### Collection configuration

This example assumes Kafka is listening locally on port 9092 and the topics exist. Start collection, then write a message with the value `{"payload":"foo"}` and no key to `topicA`.

```yaml
enable: true
inputs:
  - Type: service_kafka
    Version: "2.1.1"
    Brokers:
      - "127.0.0.1:9092"
    ConsumerGroup: test-group
    Topics:
      - topicA
      - topicB
    ClientID: docs-consumer
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Sample output

If the message has no key, the log's `content` field contains the entire message value.

```json
{"eventType":"log","name":"","timestamp":1700000000000000000,"observedTimestamp":0,"tags":{},"offset":0,"level":"","traceID":"","spanID":"","content":"{\"payload\":\"foo\"}"}
```
