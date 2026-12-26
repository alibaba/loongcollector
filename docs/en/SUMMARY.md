# Table of contents

## About <a href="#about" id="about"></a>

* [What is LoongCollector?](README.md)
* [Project history](about/brief-history.md)
* [Benefits](about/benefits.md)
* [Open source license](about/license.md)
* [Community and Enterprise editions](about/compare-editions.md)

## Installation <a href="#installation" id="installation"></a>

* [Quick start](installation/quick-start.md)
* [Run with Docker](installation/start-with-container.md)
* [Run on Kubernetes](installation/start-with-k8s.md)
* [Run as a daemon](installation/daemon.md)
* [Directory layout](installation/loongcollector-dir.md)
* [Logtail compatibility mode](installation/logtail-mode.md)
* [Supported operating systems](installation/os.md)
* Source code
  * [Downloads](installation/sources/download.md)
  * [Build from source](installation/sources/build.md)
  * [Docker images](installation/sources/docker-image.md)
  * [Build dependencies](installation/sources/dependencies.md)
* Release history
  * [LoongCollector release history](installation/release-notes/release-notes.md)
  * [iLogtail 2.x release history](installation/release-notes/release-notes-ilogtail-2x.md)
  * [iLogtail 1.x release history](installation/release-notes/release-notes-ilogtail-1x.md)

## Configuration <a href="#configuration" id="configuration"></a>

* [Collection configuration](configuration/collection-config.md)
* [System parameters](configuration/system-config.md)
* [Logs](configuration/logging.md)

## Plugins <a href="#plugins" id="plugins"></a>

* [Overview](plugins/overview.md)
* [Plugin stability](plugins/stability-level.md)
* Inputs
  * [How inputs work](plugins/input/inputs.md)
  * Native inputs
    * [Container stdout and stderr](plugins/input/native/input-container-stdio.md)
    * [Text files](plugins/input/native/input-file.md)
    * [eBPF file security events](plugins/input/native/input-file-security.md)
    * [Forwarded events](plugins/input/native/input-forward.md)
    * [Host metadata collection](plugins/input/native/input-host-meta.md)
    * [Host metrics](plugins/input/native/input-host-monitor.md)
    * [Local diagnostics (one-time)](plugins/input/native/input-internal-agent-logs.md)
    * [Internal alarms](plugins/input/native/input-internal-alarms.md)
    * [Internal metrics](plugins/input/native/input-internal-metrics.md)
    * [eBPF network observability](plugins/input/native/input-network-observer.md)
    * [eBPF network security events](plugins/input/native/input-network-security.md)
    * [eBPF process security events](plugins/input/native/input-process-security.md)
    * [Prometheus scraping](plugins/input/native/input-prometheus.md)
    * [One-time file collection](plugins/input/native/input-static-file-onetime.md)
  * Go inputs
    * [Collect script output](plugins/input/extended/input-command.md)
    * [Text file input for debugging](plugins/input/extended/metric-debug-file.md)
    * [MetricInput example](plugins/input/extended/metric-input-example.md)
    * [Network connectivity](plugins/input/extended/metric-input-netping.md)
    * [Host metadata](plugins/input/extended/metric-meta-host.md)
    * [Mock metrics for debugging](plugins/input/extended/metric-mock.md)
    * [Host metrics](plugins/input/extended/metric-system.md)
    * [MySQL Binlog](plugins/input/extended/service-canal.md)
    * [Container stdout and stderr](plugins/input/extended/service-docker-stdout.md)
    * [Windows ETW events](plugins/input/extended/service-etw.md)
    * [Windows Event Log](plugins/input/extended/service-wineventlog.md)
    * [Go profiling](plugins/input/extended/service-goprofile.md)
    * [GPU metrics](plugins/input/extended/service-gpu.md)
    * [HTTP receiver](plugins/input/extended/service-http-server.md)
    * [ServiceInput example](plugins/input/extended/service-input-example.md)
    * [Journal logs](plugins/input/extended/service-journal.md)
    * [Kafka](plugins/input/extended/service-kafka.md)
    * [Kubernetes metadata](plugins/input/extended/service-kubernetesmeta-v2.md)
    * [Mock logs for debugging](plugins/input/extended/service-mock.md)
    * [SQL Server queries](plugins/input/extended/service-mssql.md)
    * [OTLP receiver](plugins/input/extended/service-otlp.md)
    * [PostgreSQL queries](plugins/input/extended/service-pgsql.md)
    * [Collect device information over SNMP](plugins/input/extended/service-snmp.md)
    * [Syslog](plugins/input/extended/service-syslog.md)
* Processors
  * [How processors work](plugins/processor/processors.md)
  * SPL processor
    * [SPL processing](plugins/processor/spl/processor-spl-native.md)
  * Native processors
    * [Mask sensitive data](plugins/processor/native/processor-desensitize-native.md)
    * [Filter events](plugins/processor/native/processor-filter-regex-native.md)
    * [Parse Apsara logs](plugins/processor/native/processor-parse-apsara-native.md)
    * [Parse delimited text](plugins/processor/native/processor-parse-delimiter-native.md)
    * [Parse JSON](plugins/processor/native/processor-parse-json-native.md)
    * [Parse with a regular expression](plugins/processor/native/processor-parse-regex-native.md)
    * [Parse timestamps](plugins/processor/native/processor-parse-timestamp-native.md)
    * [Filter by timestamp](plugins/processor/native/processor-timestamp-filter-native.md)
  * Go processors
    * [Add fields](plugins/processor/extended/processor-add-fields.md)
    * [Anchor parsing](plugins/processor/extended/processor-anchor.md)
    * [Append fields](plugins/processor/extended/processor-appender.md)
    * [Decode Base64](plugins/processor/extended/processor-base64-decoding.md)
    * [Encode Base64](plugins/processor/extended/processor-base64-encoding.md)
    * [Add cloud resource metadata](plugins/processor/extended/processor-cloudmeta.md)
    * [Parse CSV](plugins/processor/extended/processor-csv.md)
    * [Raw data](plugins/processor/extended/processor-default.md)
    * [Mask sensitive data](plugins/processor/extended/processor-desensitize.md)
    * [Map field values](plugins/processor/extended/processor-dict-map.md)
    * [Drop fields](plugins/processor/extended/processor-drop.md)
    * [Remove a field conditionally](plugins/processor/extended/processor-drop-last-key.md)
    * [Encrypt fields](plugins/processor/extended/processor-encrypy.md)
    * [Process fields conditionally](plugins/processor/extended/processor-fields-with-condition.md)
    * [Filter by field name](plugins/processor/extended/processor-filter-key-regex.md)
    * [Filter logs](plugins/processor/extended/processor-filter-regex.md)
    * [IP geolocation](plugins/processor/extended/processor-geoip.md)
    * [Extract timestamps with Go layouts](plugins/processor/extended/processor-gotime.md)
    * [Grok](plugins/processor/extended/processor-grok.md)
    * [JSON](plugins/processor/extended/processor-json.md)
    * [MD5](plugins/processor/extended/processor-md5.md)
    * [Convert logs to SLS metrics](plugins/processor/extended/processor-log-to-sls-metric.md)
    * [Convert OpenTelemetry metrics](plugins/processor/extended/processor-otel-metric.md)
    * [Convert OpenTelemetry traces](plugins/processor/extended/processor-otel-trace.md)
    * [Pack fields](plugins/processor/extended/processor-packjson.md)
    * [Keep or remove fields](plugins/processor/extended/processor-pick-key.md)
    * [Rate limit logs](plugins/processor/extended/processor-rate-limit.md)
    * [Regular expression](plugins/processor/extended/processor-regex.md)
    * [Rename fields](plugins/processor/extended/processor-rename.md)
    * [Delimiter](plugins/processor/extended/processor-delimiter.md)
    * [Key-value pairs](plugins/processor/extended/processor-split-key-value.md)
    * [Split multiline logs](plugins/processor/extended/processor-split-log-regex.md)
    * [Split log strings](plugins/processor/extended/processor-split-log-string.md)
    * [Replace strings](plugins/processor/extended/processor-string-replace.md)
    * [Extract timestamps with strptime](plugins/processor/extended/processor-strptime.md)
* Aggregators
  * [How aggregators work](plugins/aggregator/aggregators.md)
  * [Basic aggregation](plugins/aggregator/aggregator-base.md)
  * [Group by field value](plugins/aggregator/aggregator-content-value-group.md)
  * [Group by context](plugins/aggregator/aggregator-context.md)
  * [Group by GroupMetadata](plugins/aggregator/aggregator-metadata-group.md)
* Outputs
  * [How outputs work](plugins/flusher/flushers.md)
  * Native outputs
    * [Blackhole for debugging](plugins/flusher/native/flusher-blackhole.md)
    * [Local files](plugins/flusher/native/flusher-file.md)
    * [Kafka (C++)](plugins/flusher/native/flusher-kafka.md)
    * [SLS](plugins/flusher/native/flusher-sls.md)
    * [Route to multiple outputs](plugins/flusher/native/router.md)
  * Go outputs
    * [DataHub](plugins/flusher/extended/flusher-aliyun-datahub.md)
    * [ODPS](plugins/flusher/extended/flusher-aliyun-odps.md)
    * [ClickHouse](plugins/flusher/extended/flusher-clickhouse.md)
    * [Apache Doris](plugins/flusher/extended/flusher-doris.md)
    * [Elasticsearch](plugins/flusher/extended/flusher-elasticsearch.md)
    * [HTTP](plugins/flusher/extended/flusher-http.md)
    * [Migrate the legacy Kafka output](plugins/flusher/extended/flusher-kafka.md)
    * [Kafka V2](plugins/flusher/extended/flusher-kafka-v2.md)
    * [Loki](plugins/flusher/extended/flusher-loki.md)
    * [OTLP](plugins/flusher/extended/flusher-otlp.md)
    * [Prometheus](plugins/flusher/extended/flusher-prometheus.md)
    * [Pulsar](plugins/flusher/extended/flusher-pulsar.md)
    * [Standard output or file](plugins/flusher/extended/flusher-stdout.md)
* Extensions
  * [How extensions work](plugins/extension/extensions.md)
  * [HTTP Basic authentication](plugins/extension/ext-basicauth.md)
  * [Decoding and deserialization](plugins/extension/ext-default-decoder.md)
  * [Encoding and serialization](plugins/extension/ext-default-encoder.md)
  * [Filter data](plugins/extension/ext-groupinfo-filter.md)
  * [Request circuit breaker](plugins/extension/ext-request-breaker.md)

## How it works <a href="#principle" id="principle"></a>

* [Plugin system](principle/plugin-system.md)

## Developer guide <a href="#developer-guide" id="developer-guide"></a>

* [Development environment](developer-guide/development-environment.md)
* [Coding style](developer-guide/codestyle.md)
* [C++ data model](developer-guide/data-model-cpp.md)
* [Go data model](developer-guide/data-model-golang.md)
* Log protocols
  * [How log protocols work](developer-guide/log-protocol/log-protocol.md)
  * [Protocol conversion](developer-guide/log-protocol/converter.md)
  * [Add a log protocol](developer-guide/log-protocol/How-to-add-new-protocol.md)
  * Protocols
    * [SLS protocol](developer-guide/log-protocol/protocol-spec/sls.md)
    * [Single-record protocol](developer-guide/log-protocol/protocol-spec/custom-single.md)
    * [Raw protocol](developer-guide/log-protocol/protocol-spec/raw.md)
* Self-monitoring
  * Metrics
    * [Internal metric reference](developer-guide/self-monitor/metrics/internal-metrics-description.md)
    * [Collect internal metrics](developer-guide/self-monitor/metrics/how-to-collect-internal-metrics.md)
    * [Add internal metrics](developer-guide/self-monitor/metrics/how-to-add-internal-metrics.md)
  * Alarms
    * [Internal alarm reference](developer-guide/self-monitor/alarms/internal-alarms-description.md)
* Plugin development
  * [Contribute a plugin](developer-guide/plugin-development/plugin-development-guide.md)
  * Native plugin development
    * [Write a native input](developer-guide/plugin-development/native-plugins/how-to-write-native-input-plugins.md)
    * [Write a native flusher](developer-guide/plugin-development/native-plugins/how-to-write-native-flusher-plugins.md)
  * Go plugin development
    * [Write a Go input](developer-guide/plugin-development/extended-plugins/how-to-write-input-plugins.md)
    * [Write a Go processor](developer-guide/plugin-development/extended-plugins/how-to-write-processor-plugins.md)
    * [Write a Go aggregator](developer-guide/plugin-development/extended-plugins/how-to-write-aggregator-plugins.md)
    * [Write a Go flusher](developer-guide/plugin-development/extended-plugins/how-to-write-flusher-plugins.md)
    * [Write an extension](developer-guide/plugin-development/extended-plugins/how-to-write-extension-plugins.md)
    * [Develop a private plugin outside the repository](developer-guide/plugin-development/extended-plugins/how-to-write-external-plugins.md)
    * [Select plugins to include in a build](developer-guide/plugin-development/extended-plugins/how-to-custom-builtin-plugins.md)
    * [Plugin configuration guidelines](developer-guide/plugin-development/extended-plugins/principles-of-plugin-configuration.md)
  * Plugin documentation
    * [Generate plugin documentation](developer-guide/plugin-development/plugin-docs/how-to-generate-plugin-docs.md)
    * [Plugin documentation guidelines](developer-guide/plugin-development/plugin-docs/plugin-doc-templete.md)
  * Debug plugins
    * [Logger interface](developer-guide/plugin-development/plugin-debug/logger-api.md)
    * [Go self-monitoring API](developer-guide/plugin-development/plugin-debug/plugin-self-monitor-guide.md)
* Testing
  * [Unit tests](developer-guide/test/unit-test.md)
  * [End-to-end tests](developer-guide/test/e2e-test.md)
  * [Add a test step](developer-guide/test/e2e-test-step.md)
  * [Write a subscriber](developer-guide/test/How-to-add-subscriber.md)
  * [Benchmarks](developer-guide/test/benchmark.md)
* Code checks
  * [Check coding style](developer-guide/code-check/check-codestyle.md)
  * [Check file licenses](developer-guide/code-check/check-license.md)
  * [Check dependency licenses](developer-guide/code-check/check-dependency-license.md)

## Contributing <a href="#contributing-guide" id="contributing-guide"></a><a id="controbuting-guide"></a>

* [Contributing](contributing/CONTRIBUTING.md)
* [Developers](contributing/developer.md)
* [Milestones](contributing/achievement.md)

## Performance tests <a href="#benchmark" id="benchmark"></a>

* [iLogtail and Filebeat performance in containers](benchmark/performance-compare-with-filebeat.md)

## Centralized management <a href="#config-server" id="config-server"></a>

* [Getting started](config-server/usage-instructions.md)
* [Communication protocol](config-server/communication-protocol.md)

## Community events <a href="#event" id="event"></a>

* Open Source Promotion Plan 2024
  * [About OSPP 2024](events/summer-ospp-2024/summer-ospp-2024.md)
  * Projects
    * [iLogtail community projects](events/summer-ospp-2024/projects/summer-ospp-2024-projects.md)
    * [Improve iLogtail throughput](events/summer-ospp-2024/projects/summer-ospp-2024-projects-ilogtail-io.md)
    * [Extend ConfigServer and improve usability (full stack)](events/summer-ospp-2024/projects/summer-ospp-2024-projects-config-server.md)

## Awesome LoongCollector <a href="#awesome-loongcollector" id="awesome-loongcollector"></a>

* [Explore LoongCollector Community Edition](awesome-loongcollector/awesome-loongcollector.md)
* [Developing and using LoongCollector Community Edition](awesome-loongcollector/awesome-loongcollector-getting-started.md)
