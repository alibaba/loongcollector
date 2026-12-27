# Overview

Each table lists plugins in **ascending order by Type**, the identifier in backticks.

## Event support

Use the following guide to interpret the event support columns in the plugin tables.

**Symbols**

- `✓` means supported. `—` means unsupported or unimplemented.

**Native inputs**

- **Log / Metric / Span** lists the `PipelineEvent` types produced by the native input.

**Go inputs**

- **Log / Metric / Span** lists the event types that enter the pipeline after collection or reception.

**Native processors and flushers**

- **Log / Metric / Span** lists the `PipelineEvent` types the plugin explicitly handles, based on `IsSupportedEvent` or its serialization and routing paths.

**Go processors and extensions**

- Go processors receive event groups through `Process`. `Pass through` means that the processor preserves that event type. `Event tags` means that only tags change. `To metrics` and `To spans` identify the event type after conversion.
- Extensions implement the caller's interface. `Entire request` applies to the whole request. `Filter by group` accepts or rejects a whole event group. `Depends on the input protocol` means that `Format` determines the decoded event type.

**Go flushers and aggregators**

- Aggregators receive event groups through `Record` and submit results through `Record` or `GetResult`. Go flushers receive a batch of event groups through `Export`.
- **Log / Metric / Span** shows support for each event type. `As log records` converts event content to log format. `Depends on the output protocol` indicates that support varies with the encoding. `Basic fields` emits only common event fields.

When debugging with [`flusher_stdout`](flusher/extended/flusher-stdout.md), the time prefix and group information may appear separately. Raw byte fields print as byte sequences. Plugin examples usually show only relevant fields and display raw bytes as text. Field order, timestamps, host information, and generated IDs may vary.

## Input

### Native plugins

> See [Event support](#event-support) for a description of the columns.

| Name | Maintainer | Log | Metric | Span | Overview |
| --- | --- | --- | --- | --- | --- |
| `input_agentsight`<br>[AgentSight](input/native/input_agentsight.md) | SLS team | ✓ | — | — | Collects AgentSight telemetry. |
| `input_container_stdio`<br>[Container stdout and stderr](input/native/input-container-stdio.md) | SLS team | ✓ | — | — | Collects logs from container stdout and stderr. |
| `input_cpu_profiling`<br>[CPU Profiling](input/native/input-cpu-profiling.md) | SLS team | ✓ | — | — | Collects CPU profiles with eBPF. |
| `input_file`<br>[Text files](input/native/input-file.md) | SLS team | ✓ | — | — | Reads text files. |
| `input_file_security`<br>[eBPF file security events](input/native/input-file-security.md) | SLS team | ✓ | — | — | Collects file security events with eBPF. |
| `input_forward`<br>[Forwarded events](input/native/input-forward.md) | SLS team | ✓ | ✓ | ✓ | Receives forwarded logs, single-value metrics, and spans. The current parser skips the value field of multi-value metrics. |
| `input_host_meta`<br>[Host metadata](input/native/input-host-meta.md) | SLS team | ✓ | — | — | Periodically collects metadata about hosts, processes, and their relationships. |
| `input_host_monitor`<br>[Host metrics](input/native/input-host-monitor.md) | SLS team | — | ✓ | — | Collects CPU, memory, disk, and network metrics from the host. |
| `input_internal_agent_logs_onetime`<br>[Local diagnostics (one-time)](input/native/input-internal-agent-logs.md) | SLS team | ✓ | — | — | Collects local runtime logs and text configuration files once. |
| `input_internal_alarms`<br>[Internal alarms](input/native/input-internal-alarms.md) | SLS team | ✓ | — | — | Exports internal alarms. |
| `input_internal_config_container_info`<br>[Container matches](input/inputs.md#native-plugins) | SLS team | ✓ | — | — | Exports a snapshot of containers matched to collection configurations. |
| `input_internal_metrics`<br>[Internal metrics](input/native/input-internal-metrics.md) | SLS team | — | ✓ | — | Exports internal metrics. |
| `input_network_observer`<br>[eBPF network observability](input/native/input-network-observer.md) | SLS team | ✓ | ✓ | ✓ | Collects network telemetry with eBPF. |
| `input_network_security`<br>[eBPF network security events](input/native/input-network-security.md) | SLS team | ✓ | — | — | Collects network security events with eBPF. |
| `input_process_security`<br>[eBPF process security events](input/native/input-process-security.md) | SLS team | ✓ | — | — | Collects process security events with eBPF. |
| `input_prometheus`<br>[Prometheus scraping](input/native/input-prometheus.md) | SLS team | — | ✓ | — | Scrapes metrics according to `ScrapeConfig`. |
| `input_static_file_onetime`<br>[One-time file collection](input/native/input-static-file-onetime.md) | SLS team | ✓ | — | — | Reads files once. |

### Go plugins

> See [Event support](#event-support) for a description of the columns.

| Name | Maintainer | Log | Metric | Span | Overview |
| --- | --- | --- | --- | --- | --- |
| `input_command`<br>[Collect script output](input/extended/input-command.md) | Community<br>[didachuxing](https://github.com/didachuxing) | ✓ | — | — | Runs a script periodically and captures stdout. Included by default in Linux builds only. |
| `metric_debug_file`<br>[Text logs for debugging](input/extended/metric-debug-file.md) | SLS team | ✓ | — | — | Reads file contents for debugging. |
| `metric_input_example`<br>[MetricInput example plugin](input/extended/metric-input-example.md) | SLS team | — | ✓ | — | Demonstrates how to implement a MetricInput. |
| `metric_input_netping`<br>[Network connectivity](input/extended/metric-input-netping.md) | Community | — | ✓ | — | Checks connectivity over ICMP, TCP, and HTTP and emits metrics. |
| `metric_meta_host`<br>[Host metadata](input/extended/metric-meta-host.md) | SLS team | ✓ | — | — | Collects host metadata. |
| `metric_mock`<br>[Mock metrics for debugging](input/extended/metric-mock.md) | SLS team | — | ✓ | — | Periodically generates single-value and multi-value test metrics. |
| `metric_system_v2`<br>[Host metrics](input/extended/metric-system.md) | SLS team | — | ✓ | — | Collects host metrics. |
| `service_canal`<br>[MySQL Binlog](input/extended/service-canal.md) | SLS team | ✓ | — | — | Reads MySQL binary logs into LoongCollector. |
| `service_docker_stdout`<br>[Container stdout and stderr](input/extended/service-docker-stdout.md) | SLS team | ✓ | — | — | Collects logs from container stdout and stderr. |
| `service_etw`<br>[Windows ETW events](input/extended/service-etw.md) | SLS team | ✓ | — | — | Collects real-time Event Tracing for Windows (ETW) events. |
| `service_go_profile`<br>[Go profiling](input/extended/service-goprofile.md) | SLS team | ✓ | — | — | Collects Go pprof profiles. |
| `service_gpu_metric`<br>[GPU metrics](input/extended/service-gpu.md) | SLS team | ✓ | — | — | Collects NVIDIA GPU metrics. |
| `service_http_server`<br>[HTTP receiver](input/extended/service-http-server.md) | SLS team | ✓ | ✓ | ✓ | Receives HTTP requests over TCP or Unix domain sockets. Supports formats such as SLS and OTLP. |
| `service_input_example`<br>[ServiceInput example plugin](input/extended/service-input-example.md) | SLS team | ✓ | — | — | Demonstrates how to implement a ServiceInput. |
| `service_journal`<br>[Journal logs](input/extended/service-journal.md) | SLS team | ✓ | — | — | Reads Linux systemd journal logs from binary journal files. |
| `service_kafka`<br>[Kafka](input/extended/service-kafka.md) | SLS team | ✓ | ✓ | ✓ | Decodes Kafka messages into logs, metrics, or spans based on `Format`.
| `service_kubernetes_meta`<br>[Kubernetes metadata](input/extended/service-kubernetesmeta-v2.md) | SLS team | ✓ | — | — | Collects Kubernetes resource metadata inside a cluster and provides a query interface. The documentation path includes v2. The plugin type remains `service_kubernetes_meta`. |
| `service_mock`<br>[Mock logs for debugging](input/extended/service-mock.md) | SLS team | ✓ | — | — | Generates test logs at the specified rate. |
| `service_mssql`<br>[SQL Server queries](input/extended/service-mssql.md) | SLS team | ✓ | — | — | Collects SQL Server query results. |
| `service_otlp`<br>[OTLP receiver](input/extended/service-otlp.md) | Community<br>[Zhu Shunjia](https://github.com/shunjiazhu) | ✓ | ✓ | ✓ | Receives OTLP data over HTTP or gRPC. |
| `service_pgsql`<br>[PostgreSQL queries](input/extended/service-pgsql.md) | SLS team | ✓ | — | — | Collects PostgreSQL query results. |
| `service_snmp`<br>[Collect device information over SNMP](input/extended/service-snmp.md) | SLS team | ✓ | — | — | Retrieves device information over SNMP. |
| `service_syslog`<br>[Syslog](input/extended/service-syslog.md) | SLS team | ✓ | — | — | Collects Syslog messages. |
| `service_wineventlog`<br>[Windows Event Log](input/extended/service-wineventlog.md) | SLS team | ✓ | — | — | Subscribes to Windows event log channels. |

## Processing

### SPL processing

| Name | Maintainer | Overview |
| -------------------------------------------------------------------- | -------- | --------------------- |
| `processor_spl`<br>[SPL processing](processor/spl/processor-spl-native.md) | SLS team | Processes events with SPL. |

### Native plugins

> See [Event support](#event-support) for a description of the columns.

| Name | Maintainer | Log | Metric | Span | Overview |
| --- | --- | --- | --- | --- | --- |
| `processor_desensitize_native`<br>[Native redaction](processor/native/processor-desensitize-native.md) | SLS team | ✓ | — | — | Redacts the contents of selected fields. |
| `processor_filter_regex_native`<br>[Native filtering](processor/native/processor-filter-regex-native.md) | SLS team | ✓ | — | — | Filters events by field content. |
| `processor_parse_apsara_native`<br>[Parse Apsara logs](processor/native/processor-parse-apsara-native.md) | SLS team | ✓ | — | — | Parses timestamps and basic fields in Apsara format and extracts key-value pairs. |
| `processor_parse_delimiter_native`<br>[Native delimiter parsing](processor/native/processor-parse-delimiter-native.md) | SLS team | ✓ | — | — | Extracts fields from delimited content. |
| `processor_parse_json_native`<br>[Native JSON parsing](processor/native/processor-parse-json-native.md) | SLS team | ✓ | — | — | Extracts fields from JSON content. |
| `processor_parse_regex_native`<br>[Native regular expression parsing](processor/native/processor-parse-regex-native.md) | SLS team | ✓ | — | — | Extracts fields by applying a regular expression to a specified field. |
| `processor_parse_timestamp_native`<br>[Native timestamp parsing](processor/native/processor-parse-timestamp-native.md) | SLS team | ✓ | — | — | Parses the specified field and updates the event timestamp. |
| `processor_timestamp_filter_native`<br>[Native timestamp filtering](processor/native/processor-timestamp-filter-native.md) | SLS team | ✓ | — | — | Drops events with timestamps outside the specified range. |

### Go plugins

> See [Event support](#event-support) for a description of the columns.

| Name | Maintainer | Log | Metric | Span | Overview |
| --- | --- | --- | --- | --- | --- |
| `processor_add_fields`<br>[Add fields](processor/extended/processor-add-fields.md) | SLS team | ✓ | Pass through | Pass through | Adds fields. |
| `processor_anchor`<br>[Anchor parsing](processor/extended/processor-anchor.md) | SLS team | ✓ | Pass through | Pass through | Extracts fields between start and end anchors. |
| `processor_appender`<br>[Append fields](processor/extended/processor-appender.md) | SLS team | ✓ | Pass through | Pass through | Appends fields. |
| `processor_base64_decoding`<br>[Decode Base64](processor/extended/processor-base64-decoding.md) | SLS team | ✓ | Pass through | Pass through | Decodes Base64 field values. |
| `processor_base64_encoding`<br>[Encode Base64](processor/extended/processor-base64-encoding.md) | SLS team | ✓ | Pass through | Pass through | Encodes field values in Base64. |
| `processor_cloud_meta`<br>[Add cloud resource metadata](processor/extended/processor-cloudmeta.md) | SLS team | ✓ | ✓ | ✓ | Adds cloud metadata as PipelineEventGroup tags for all event types. |
| `processor_csv`<br>[Parse CSV](processor/extended/processor-csv.md) | SLS team | ✓ | Pass through | Pass through | Parses CSV fields. |
| `processor_default`<br>[Raw data](processor/extended/processor-default.md) | SLS team | Pass through | Pass through | Pass through | Passes events through unchanged. |
| `processor_desensitize`<br>[Mask sensitive data](processor/extended/processor-desensitize.md) | SLS team<br>Takuka0311 | ✓ | Pass through | Pass through | Redacts sensitive data. |
| `processor_dict_map`<br>[Map field values](processor/extended/processor-dict-map.md) | SLS team | ✓ | Pass through | Pass through | Maps a field value using a lookup table. |
| `processor_drop`<br>[Drop fields](processor/extended/processor-drop.md) | SLS team | ✓ | Pass through | Pass through | Drops fields. |
| `processor_drop_last_key`<br>[Remove a field conditionally](processor/extended/processor-drop-last-key.md) | SLS team | ✓ | Pass through | Pass through | Drops the field named by `DropKey` if any field listed in `Include` is present. |
| `processor_encrypt`<br>[Encrypt fields](processor/extended/processor-encrypy.md) | SLS team | ✓ | Pass through | Pass through | Encrypts selected fields. |
| `processor_fields_with_condition`<br>[Process fields conditionally](processor/extended/processor-fields-with-condition.md) | Community<br>[pj1987111](https://github.com/pj1987111) | ✓ | Pass through | Pass through | Adds or removes fields based on log field values. With DropIfNotMatchCondition=true, drops logs that do not match. |
| `processor_filter_key_regex`<br>[Filter by field name](processor/extended/processor-filter-key-regex.md) | SLS team | ✓ | Pass through | Pass through | Filters logs by matching field names against a regular expression. Drops nonmatching logs and passes metrics and spans through. |
| `processor_filter_regex`<br>[Filter logs](processor/extended/processor-filter-regex.md) | SLS team | ✓ | Pass through | Pass through | Filters logs with a regular expression. Drops nonmatching logs and passes metrics and spans through. |
| `processor_geoip`<br>[IP geolocation](processor/extended/processor-geoip.md) | SLS team | ✓ | Pass through | Pass through | Enriches records with location data based on IP addresses. |
| `processor_gotime`<br>[Extract timestamps with Go layouts](processor/extended/processor-gotime.md) | SLS team | ✓ | Pass through | Pass through | Parses a log timestamp using a Go time layout. |
| `processor_grok`<br>[Grok](processor/extended/processor-grok.md) | SLS team<br>Takuka0311 | ✓ | Pass through | Pass through | Parses data with Grok patterns. |
| `processor_json`<br>[JSON](processor/extended/processor-json.md) | SLS team | ✓ | Pass through | Pass through | Parses JSON logs. |
| `processor_log_to_sls_metric`<br>[Convert logs to SLS metrics](processor/extended/processor-log-to-sls-metric.md) | SLS team | To metrics | Pass through | Pass through | Converts logs to SLS metrics. |
| `processor_md5`<br>[MD5](processor/extended/processor-md5.md) | SLS team | ✓ | Pass through | Pass through | Computes the MD5 digest of a field value. |
| `processor_otel_metric`<br>[OpenTelemetry metric conversion](processor/extended/processor-otel-metric.md) | SLS team | To metrics | Pass through | Pass through | Converts logs in OpenTelemetry format to metrics. |
| `processor_otel_trace`<br>[OpenTelemetry trace conversion](processor/extended/processor-otel-trace.md) | SLS team | To spans | Pass through | Pass through | Converts logs in OpenTelemetry format to spans. |
| `processor_packjson`<br>[Pack fields](processor/extended/processor-packjson.md) | SLS team | ✓ | Pass through | Pass through | Packs one or more selected fields into a single JSON field. |
| `processor_pick_key`<br>[Keep or remove fields](processor/extended/processor-pick-key.md) | SLS team | ✓ | Pass through | Pass through | Keeps or removes specified fields. Drops logs left with no fields and passes metrics and spans through. |
| `processor_rate_limit`<br>[Rate limit logs](processor/extended/processor-rate-limit.md) | SLS team | ✓ | Pass through | Pass through | Applies a token bucket to each combination of field values and drops logs over the rate limit. |
| `processor_regex`<br>[Regular expression](processor/extended/processor-regex.md) | SLS team | ✓ | Pass through | Pass through | Extracts fields from text logs using a regular expression. |
| `processor_rename`<br>[Rename fields](processor/extended/processor-rename.md) | SLS team | ✓ | Event tags | Event tags | Renames fields. |
| `processor_split_char`<br>[Delimiter](processor/extended/processor-delimiter.md) | SLS team | ✓ | Pass through | Pass through | Extracts fields using a single-character delimiter. |
| `processor_split_key_value`<br>[Key-value pairs](processor/extended/processor-split-key-value.md) | SLS team | ✓ | Pass through | Pass through | Extracts fields by splitting key-value pairs. |
| `processor_split_log_regex`<br>[Split multiline logs](processor/extended/processor-split-log-regex.md) | SLS team | ✓ | Pass through | Pass through | Splits a log into multiple records using a pattern, for example for multiline Java logs. |
| `processor_split_log_string`<br>[Split log strings](processor/extended/processor-split-log-string.md) | SLS team | ✓ | Pass through | Pass through | Splits one log into multiple records using a delimiter. Passes metrics and spans through. |
| `processor_split_string`<br>[Delimiter](processor/extended/processor-delimiter.md) | SLS team | ✓ | Pass through | Pass through | Extracts fields using a multi-character delimiter. |
| `processor_string_replace`<br>[Replace strings](processor/extended/processor-string-replace.md) | SLS team<br>[pj1987111](https://github.com/pj1987111) | ✓ | Pass through | Pass through | Replaces text using literal matches, regular expressions, or escape sequence decoding. |
| `processor_strptime`<br>[Extract timestamps with strptime](processor/extended/processor-strptime.md) | SLS team | ✓ | Pass through | Pass through | Parses a timestamp from a specified field using [Linux strptime](http://man7.org/linux/man-pages/man3/strptime.3.html) syntax. |

## Batching

> See [Event support](#event-support) for a description of the columns.

| Name | Maintainer | Log | Metric | Span | Overview |
| --- | --- | --- | --- | --- | --- |
| `aggregator_base`<br>[Basic aggregation](aggregator/aggregator-base.md) | SLS team | ✓ | ✓ | ✓ | Aggregates individual records. |
| `aggregator_content_value_group`<br>[Group by key](aggregator/aggregator-content-value-group.md) | Community<br>[snakorse](https://github.com/snakorse) | ✓ | Selected metric fields | Pass through | Groups records by the specified key. |
| `aggregator_context`<br>[Group by context](aggregator/aggregator-context.md) | SLS team | ✓ | ✓ | ✓ | Aggregates records by source. |
| `aggregator_metadata_group`<br>[Group by metadata](aggregator/aggregator-metadata-group.md) | Community<br>[urnotsally](https://github.com/urnotsally) | ✓ | ✓ | ✓ | Regroups records by the specified metadata keys. |

## Output

### Native plugins

> See [Event support](#event-support) for a description of the columns.

| Name | Maintainer | Log | Metric | Span | Overview |
| --- | --- | --- | --- | --- | --- |
| `flusher_blackhole`<br>[Black hole](flusher/native/flusher-blackhole.md) | SLS team | ✓ | ✓ | ✓ | Discards collected events. This native flusher is primarily for testing. |
| `flusher_file`<br>[Local file](flusher/native/flusher-file.md) | SLS team | ✓ | ✓ | ✓ | Writes data to a local file. |
| `flusher_kafka_native`<br>[Kafka](flusher/native/flusher-kafka.md) | <br>[ChaoEcho](https://github.com/ChaoEcho) | ✓ | ✓ | ✓ | Serializes events as JSON and sends them to Kafka on Linux. Use static topics for metrics and spans. |
| `flusher_sls`<br>[SLS](flusher/native/flusher-sls.md) | SLS team | ✓ | ✓ | ✓ | Sends data to SLS. |
| `Match`<br>[Routing to multiple flushers](flusher/native/router.md) | SLS team | ✓ | ✓ | ✓ | Routes events by type or tag in native processing pipelines with supported flushers. |

### Go plugins

> See [Event support](#event-support) for a description of the columns.

| Name | Maintainer | Log | Metric | Span | Overview |
| --- | --- | --- | --- | --- | --- |
| `flusher_aliyun_datahub`<br>[DataHub](flusher/extended/flusher-aliyun-datahub.md) | Community<br>[panjx](https://github.com/panjxhhhhh) | ✓ | As log records | As log records | Writes to Alibaba Cloud DataHub. |
| `flusher_aliyun_odps`<br>[ODPS](flusher/extended/flusher-aliyun-odps.md) | Community<br>[panjx](https://github.com/panjxhhhhh) | ✓ | As log records | As log records | Writes to Alibaba Cloud MaxCompute (ODPS). |
| `flusher_clickhouse`<br>[ClickHouse](flusher/extended/flusher-clickhouse.md) | Community<br>[kl7sn](https://github.com/kl7sn) | ✓ | As log records | As log records | Writes data to ClickHouse. |
| `flusher_doris`<br>[Apache Doris](flusher/extended/flusher-doris.md) | Community | ✓ | As log records | As log records | Writes data to Apache Doris through Stream Load. |
| `flusher_elasticsearch`<br>[Elasticsearch](flusher/extended/flusher-elasticsearch.md) | Community<br>[joeCarf](https://github.com/joeCarf) | ✓ | As log records | As log records | Writes data to Elasticsearch. |
| `flusher_http`<br>[HTTP](flusher/extended/flusher-http.md) | Community<br>[snakorse](https://github.com/snakorse) | Depends on the output protocol | Depends on the output protocol | Depends on the output protocol | Sends data to the specified backend over HTTP. |
| `flusher_kafka_v2`<br>[Kafka V2](flusher/extended/flusher-kafka-v2.md) | Community<br>[shalousun](https://github.com/shalousun) | ✓ | As log records | As log records | Sends data to Kafka. |
| `flusher_loki`<br>[Loki](flusher/extended/flusher-loki.md) | Community<br>[abingcbc](https://github.com/abingcbc) | ✓ | As log records | As log records | Sends data to Loki. |
| `flusher_otlp`<br>[OTLP](flusher/extended/flusher-otlp.md) | Community<br>[liuhaoyang](https://github.com/liuhaoyang) | ✓ | ✓ | ✓ | Sends logs, metrics and traces to an OTLP backend. |
| `flusher_prometheus`<br>[Prometheus](flusher/extended/flusher-prometheus.md) | Community<br> | — | ✓ | — | Sends processed data to a Prometheus remote write endpoint over HTTP. |
| `flusher_pulsar`<br>[Pulsar](flusher/extended/flusher-pulsar.md) | Community<br>[shalousun](https://github.com/shalousun) | ✓ | As log records | As log records | Sends data to Pulsar. |
| `flusher_stdout`<br>[Stdout or file](flusher/extended/flusher-stdout.md) | SLS team | ✓ | ✓ | Basic fields | Writes data to stdout or a file. |

## Extensions

Extensions are sorted by **Type**. See each page for the extension's role.

> See [Event support](#event-support) for a description of the columns.

| Name | Maintainer | Log | Metric | Span | Overview |
| --- | --- | --- | --- | --- | --- |
| `ext_basicauth`<br>[Basic authentication](extension/ext-basicauth.md) | Community<br>[snakorse](https://github.com/snakorse) | Entire request | Entire request | Entire request | A ClientAuthenticator that supplies Basic authentication for HTTP-based flushers. |
| `ext_default_decoder`<br>[Default decoder](extension/ext-default-decoder.md) | Community<br>[snakorse](https://github.com/snakorse) | Depends on the input protocol | Depends on the input protocol | Depends on the input protocol | A Decoder that exposes the built-in format decoders as an extension. |
| `ext_default_encoder`<br>[Default encoder](extension/ext-default-encoder.md) | Community<br>[yuanshuai.1900](https://github.com/aiops1900) | — | ✓ | — | An Encoder that encodes metric event groups in Prometheus format. |
| `ext_groupinfo_filter`<br>[GroupInfo filtering](extension/ext-groupinfo-filter.md) | Community<br>[snakorse](https://github.com/snakorse) | Filter by group | Filter by group | Filter by group | A FlushInterceptor that filters outgoing data by GroupInfo. |
| `ext_request_breaker`<br>[Request circuit breaker](extension/ext-request-breaker.md) | Community<br>[snakorse](https://github.com/snakorse) | Entire request | Entire request | Entire request | A RequestInterceptor that provides a circuit breaker for HTTP-based flushers. |
