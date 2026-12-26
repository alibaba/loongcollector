# Benefits

LoongCollector combines a C++ collection core, Go plugins, and SPL processing in a single pipeline. To evaluate it, use a representative log line or a set of real metrics. Keep the source and destination the same as you check each capability.

| Category | What to check | How to verify it in LoongCollector |
| --- | --- | --- |
| Collection | Logs | The [file input](../plugins/input/native/input-file.md) handles file rotation, multiline records, and container discovery. Specify exactly one path in `FilePaths`. Use wildcards in that path to match multiple files. |
| Collection | Containers | Filter [container output](../plugins/input/native/input-container-stdio.md) by namespace, Pod, container name, or label. Keep the metadata you need in group tags. |
| Collection | Metrics and traces | Scrape metrics with [Prometheus](../plugins/input/native/input-prometheus.md) or receive telemetry over [OTLP](../plugins/input/extended/service-otlp.md). Check which event types the output plugin supports. |
| Performance and reliability | Throughput and resource use | Measure CPU usage, memory, backlog, and actual writes on the target host. See the [container collection benchmark](../benchmark/performance-compare-with-filebeat.md) for a comparison method. |
| Performance and reliability | Restart recovery | Store checkpoints in a persistent, writable [data directory](../installation/loongcollector-dir.md). Write sequentially numbered test records and check for gaps or duplicates across restarts and file rotations. |
| Programmability | Plugins and processing languages | Write [C++ or Go plugins](../developer-guide/plugin-development/plugin-development-guide.md) or express log processing rules in [SPL](../plugins/processor/spl/processor-spl-native.md). |
| Management | Local and centralized configuration | Continuous collection configurations reload when local files change. Use [ConfigServer](../config-server/usage-instructions.md) to distribute configurations centrally. |
| Management | Kubernetes deployment | Deploy a [DaemonSet](../installation/start-with-k8s.md) on the nodes and distribute configuration through a ConfigMap. Verify output from one test container before broadening the filters. |

Other collectors have different configuration models. When comparing [Fluent Bit pipelines](https://docs.fluentbit.io/manual/concepts/data-pipeline), [OpenTelemetry Collector components](https://opentelemetry.io/docs/collector/), and [Vector data flows](https://vector.dev/docs/introduction/concepts/), check protocols, field types, filters, retries, and persistence separately.
