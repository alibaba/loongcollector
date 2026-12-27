# iLogtail 1.x release history

These notes preserve the names, settings and download information for each release. For new deployments, see the [current release](release-notes.md) and [quick start](../quick-start.md).

For a later release in this series, see [v1.8.8](https://github.com/alibaba/loongcollector/releases/tag/v1.8.8).

Release dates follow the original project records and may differ from the dates on GitHub.

## 1.8.4

### Release history

Release date — 2024-01-02

Improvements

* The Go profiling plugin now reports data using the host's actual IP address. [#1281](https://github.com/alibaba/loongcollector/pull/1281)

Bug fixes

* Restored `time_key`'s default value of `time` in regex configurations for compatibility. [#1272](https://github.com/alibaba/loongcollector/pull/1272)
* Fixed an intermittent libcurl crash by setting `CURLOPT_NOSIGNAL`. [#1286](https://github.com/alibaba/loongcollector/pull/1286)
* Fixed incorrect field alignment when the native delimiter parser encountered leading spaces. [#1288](https://github.com/alibaba/loongcollector/pull/1288)
* Fixed time zone handling when native plugins dropped expired logs. [#1293](https://github.com/alibaba/loongcollector/pull/1293)
* Fixed an issue where the native JSON parser retained the original `content` field when the parsed object contained a `content` key. [#1295](https://github.com/alibaba/loongcollector/pull/1295)
* Fixed a memory leak in the native delimiter parser. [#1299](https://github.com/alibaba/loongcollector/pull/1299)
* Fixed duplicate records caused by saving checkpoints before registering directories. [#1301](https://github.com/alibaba/loongcollector/pull/1301)
* Fixed parsing of timestamps containing commas in the Apsara log parser. [#1302](https://github.com/alibaba/loongcollector/pull/1302)
* When native parsing fails and raw log retention is enabled, the collector now keeps the original log only in `__raw_log__` to avoid duplicating it in `content`. [#1304](https://github.com/alibaba/loongcollector/pull/1304)
* Fixed intermittent empty container IPs for Kubernetes pods using host networking. [#1280](https://github.com/alibaba/loongcollector/pull/1280)

[Full changelog](https://github.com/alibaba/loongcollector/blob/main/changes/v1.8.4.md)

### Downloads

| File | Operating system | Architecture | SHA-256 checksum |
| --- | --- | --- | --- |
| [ilogtail-1.8.4.linux-amd64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.8.4/ilogtail-1.8.4.linux-amd64.tar.gz) | Linux | x86-64 | c4b079d01b8dd840f49d4d4387df24c268b4736995c2065a740edd9f2d727356 |
| [ilogtail-1.8.4.linux-arm64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.8.4/ilogtail-1.8.4.linux-arm64.tar.gz) | Linux | arm64  | c4c7bb1ccec34cf19424c70f3447121a2dd0285c428bc78308e76ca10348c025 |

### Docker images

Pull the image with the following command.

``` bash
docker pull sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/ilogtail-community-edition/ilogtail:1.8.4
```

## 1.8.3

### Release history

Release date — 2023-12-07

Bug fixes

* Fixed duplicate log collection introduced by #1216. [#1232](https://github.com/alibaba/loongcollector/pull/1232)
* Fixed a plugin crash caused by `nil` fields in container metadata. [#1247](https://github.com/alibaba/loongcollector/pull/1247)
* Fixed a read into the next line by `ProcessorParseDelimiterNative`. [#1250](https://github.com/alibaba/loongcollector/pull/1250)
* Fixed incomplete file reads under backpressure. [#1251](https://github.com/alibaba/loongcollector/pull/1251)
* Fixed a plugin crash when `plugin_export` panicked. [#1252](https://github.com/alibaba/loongcollector/pull/1252)
* Fixed a potential crash when parsing Apsara logs. [#1253](https://github.com/alibaba/loongcollector/pull/1253)
* Fixed a bug that joined separate Apsara log parsing results. [#1255](https://github.com/alibaba/loongcollector/pull/1255)

[Full changelog](https://github.com/alibaba/loongcollector/blob/main/changes/v1.8.3.md)

### Downloads

| File | Operating system | Architecture | SHA-256 checksum |
| --- | --- | --- | --- |
| [ilogtail-1.8.3.linux-amd64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.8.3/ilogtail-1.8.3.linux-amd64.tar.gz) | Linux | x86-64 | 1cd352dec783247c4500074f77d8cfb88b607e28f6c95039c8f3da2a7b5880e3 |
| [ilogtail-1.8.3.linux-arm64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.8.3/ilogtail-1.8.3.linux-arm64.tar.gz) | Linux | arm64  | 6d77b86ed4b38605ed9e87b3d3ec049da5497b8c48e2cb9ec5334324ef26f0aa |

### Docker images

Pull the image with the following command.

``` bash
docker pull sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/ilogtail-community-edition/ilogtail:1.8.3
```

## 1.8.1

### Release history

Release date — 2023-11-08

Bug fixes

* Fixed incorrect metric names sent by the Prometheus plugin due to reused string storage. [#1201](https://github.com/alibaba/loongcollector/pull/1201)
* Fixed missing JVM metrics when collecting from multiple SkyWalking instances. [#1163](https://github.com/alibaba/loongcollector/pull/1163)
* Fixed Elasticsearch flusher startup failures with TLS enabled. [#1157](https://github.com/alibaba/loongcollector/issues/1157)
* Fixed incorrect profile data types when Java and Go call stacks matched. [#1187](https://github.com/alibaba/loongcollector/pull/1187)
* Fixed loss of the local send buffer when upgrading from versions earlier than 1.3. [#1199](https://github.com/alibaba/loongcollector/pull/1199)
* Aligned `strptime_ns` with the behavior of `strptime` when parsing `%c`. [#1204](https://github.com/alibaba/loongcollector/pull/1204)
* Fixed support for underscores in key names used to extract topics. [#1205](https://github.com/alibaba/loongcollector/pull/1205)
* Fixed incorrect process state when multiple JMXFetch instances were configured. [#1210](https://github.com/alibaba/loongcollector/pull/1210)
* Fixed continuous growth in the working set size (WSS) of monitored containers. [#1216](https://github.com/alibaba/loongcollector/pull/1216)
* Added a log message for invalid collection path exclusion settings. [#1218](https://github.com/alibaba/loongcollector/pull/1218)

[Full changelog](https://github.com/alibaba/loongcollector/blob/main/changes/v1.8.1.md)

### Downloads

| File | Operating system | Architecture | SHA-256 checksum |
| --- | --- | --- | --- |
| [ilogtail-1.8.1.linux-amd64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.8.1/ilogtail-1.8.1.linux-amd64.tar.gz) | Linux | x86-64 | b659e711b1960db995787b306c9d87c615345df562affdaa1a090dad7cb453f4 |
| [ilogtail-1.8.1.linux-arm64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.8.1/ilogtail-1.8.1.linux-arm64.tar.gz) | Linux | arm64  | a44ef5a4affcbff27dd551c57224c8e8447be37ad6c36292b63790673bba0b7c |

### Docker images

Pull the image with the following command.

``` bash
docker pull sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/ilogtail-community-edition/ilogtail:1.8.1
```

## 1.8.0

### Release history

Release date — 2023-10-10

New features

* Refactored the C++ pipeline to support plugins at the processing stage. [#995](https://github.com/alibaba/loongcollector/pull/995)
* Added `continue` and `end` modes for multiline splitting and allowed multiple modes to be combined. [#978](https://github.com/alibaba/loongcollector/pull/978)
* Added support for splitting log lines after a read timeout. [#1067](https://github.com/alibaba/loongcollector/pull/1067)
* Added nanosecond log timestamps to the SLS flusher. [#1097](https://github.com/alibaba/loongcollector/issues/1097)
* Added global host path exclusions. [#1073](https://github.com/alibaba/loongcollector/pull/1073)
* Added `processor_otel_metric` for parsing OpenTelemetry metrics. [#1130](https://github.com/alibaba/loongcollector/pull/1130)
* Added support for resource tags when creating collection configurations through environment variables. [#1147](https://github.com/alibaba/loongcollector/commit/0a93461c595d1381f45bb8393da474cb6aaafd16)

Improvements

* Upgraded GCC in the build image to 9.3.1. [#1108](https://github.com/alibaba/loongcollector/pull/1108)
* Added message header support to the Kafka V2 flusher. [#1065](https://github.com/alibaba/loongcollector/issues/1065)
* Buffered partial log lines to reduce system calls during file reads. [#1142](https://github.com/alibaba/loongcollector/pull/1142)
* Added an environment variable to control log verbosity. [#959](https://github.com/alibaba/loongcollector/issues/959)
* Added support for flattening data in flushers. [#1112](https://github.com/alibaba/loongcollector/pull/1112)
* Added support for collecting the `db.connection_string` tag in the SkyWalking plugin. [#1131](https://github.com/alibaba/loongcollector/pull/1131)
* Standardized formatting in the V1 metric model. [#1060](https://github.com/alibaba/loongcollector/pull/1060)
* Validated network interface IP addresses to improve host IP detection. [#1019](https://github.com/alibaba/loongcollector/pull/1019)

Bug fixes

* Fixed duplicate collection when a StatefulSet with mounted volumes moved to another node. [#1081](https://github.com/alibaba/loongcollector/issues/1081)
* Fixed a compatibility issue introduced by JSON array parsing. [#1088](https://github.com/alibaba/loongcollector/issues/1088)
* Fixed incorrect file names in collected data after an empty file reused an inode. [#1102](https://github.com/alibaba/loongcollector/issues/1102)
* Fixed an issue where reopening files from checkpoints prevented containers from exiting. [#1109](https://github.com/alibaba/loongcollector/pull/1109)
* Fixed container stdout collection when the log path was a symbolic link. [#1037](https://github.com/alibaba/loongcollector/issues/1037)
* Fixed time zone adjustment for Apsara log timestamps. [#1123](https://github.com/alibaba/loongcollector/pull/1123)
* Fixed a possible JSON parsing error when the last line lacked a newline. [#1126](https://github.com/alibaba/loongcollector/issues/1126)
* Fixed parsing errors when input started with invalid JSON. [#1161](https://github.com/alibaba/loongcollector/issues/1161)

[Full changelog](https://github.com/alibaba/loongcollector/blob/main/changes/v1.8.0.md)

### Downloads

| File | Operating system | Architecture | SHA-256 checksum |
| --- | --- | --- | --- |
| [ilogtail-1.8.0.linux-amd64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.8.0/ilogtail-1.8.0.linux-amd64.tar.gz) | Linux | x86-64 | 90f60c372379311880d78a30609e76924f07d1fc8fdbcb944a78c01cc94de891 |
| [ilogtail-1.8.0.linux-arm64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.8.0/ilogtail-1.8.0.linux-arm64.tar.gz) | Linux | arm64  | 6737c2f59f4a462d98e46fe5dca8d471a6634531e2cd8a2feb4a6beaaff22d20 |

### Docker images

Pull the image with the following command.

``` bash
docker pull sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/ilogtail-community-edition/ilogtail:1.8.0
```

## 1.7.1

### Release history

Release date — 2023-08-20

New features

* Added `input_command` to collect command output. [#925](https://github.com/alibaba/loongcollector/pull/925)
* Added `processor_log_to_sls_metric` to convert logs to SLS metrics. [#955](https://github.com/alibaba/loongcollector/pull/955)
* Added `processor_otel_trace` to parse OpenTelemetry traces. [#1028](https://github.com/alibaba/loongcollector/pull/1028)
* Added bulk writes and dynamic indexing to the Elasticsearch flusher. [#979](https://github.com/alibaba/loongcollector/pull/979)
* Added raw text support to the HTTP server input. [#976](https://github.com/alibaba/loongcollector/issues/976)
* Added array parsing to the JSON processor. [#972](https://github.com/alibaba/loongcollector/pull/972)

Improvements

* Added Kubernetes scaling support to `service_prometheus`. [#932](https://github.com/alibaba/loongcollector/pull/932)
* Added automatic discovery and manual configuration of root filesystem paths for containerd. [#985](https://github.com/alibaba/loongcollector/pull/985)
* Improved nanosecond timestamp parsing performance and added Windows support. [#1026](https://github.com/alibaba/loongcollector/pull/1026)
* Prevented duplicate collection when writes resumed after 30 days of inactivity. [#1039](https://github.com/alibaba/loongcollector/commit/f50c7a8175b9593d7bcddc4854366d9358288d61)
* Added continuous integration for C++ core unit tests. [#951](https://github.com/alibaba/loongcollector/pull/951)

Bug fixes

* Fixed a potential panic in `service_go_profile`. [#1036](https://github.com/alibaba/loongcollector/pull/1036)
* Fixed batch delivery failures with Zstandard compression. [#1006](https://github.com/alibaba/loongcollector/pull/1006)
* Fixed an issue that prevented `service_otlp` from stopping. [#1040](https://github.com/alibaba/loongcollector/commit/5eb99e8a2b5417116569437813705beda40872aa)
* Made handling of invalid and empty TTL values consistent when creating configurations from environment variables. [#1045](https://github.com/alibaba/loongcollector/issues/1045)
* Fixed a file descriptor leak that prevented containers from exiting when the collector received only a container deletion event. [#986](https://github.com/alibaba/loongcollector/issues/986)
* Added a timeout to disk metric collection in `metric_system_v2` so it cannot block other metrics. [#933](https://github.com/alibaba/loongcollector/pull/933)
* Fixed an issue where profiles for files with the same path in different containers overwrote each other. [#1034](https://github.com/alibaba/loongcollector/issues/1034)
* Fixed a failure to create the `snapshot` directory when `apsara_log_conf.json` existed. [#944](https://github.com/alibaba/loongcollector/issues/944)
* Fixed timestamps in the OTLP flusher that always fell on 1970-01-01. [#1031](https://github.com/alibaba/loongcollector/issues/1031)
* Fixed spurious deletion commands sent by ConfigServer after configuration updates. [#1023](https://github.com/alibaba/loongcollector/pull/1023)

[Full changelog](https://github.com/alibaba/loongcollector/blob/main/changes/v1.7.1.md)

### Downloads

| File | Operating system | Architecture | SHA-256 checksum |
| --- | --- | --- | --- |
| [ilogtail-1.7.1.linux-amd64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.7.1/ilogtail-1.7.1.linux-amd64.tar.gz) | Linux | x86-64 | 13029900e0bdd4f6db858d97b31d30f1659145fc40bfceb97f7946f35c94c232 |
| [ilogtail-1.7.1.linux-arm64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.7.1/ilogtail-1.7.1.linux-arm64.tar.gz) | Linux | arm64  | fe5e2e2b69cb664ed0fc0578d1fdec95e94ab00711b547c7b90591f0a07853e1 |
| [ilogtail-1.7.1.windows-amd64.zip](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.7.1/ilogtail-1.7.1.windows-amd64.zip)   | Windows | x86-64 | 4da00cd50a883ecfa47f1affa86329ee131fb7a02d60d485d425d73cb185601d |

### Docker images

Pull the image with the following command.

``` bash
docker pull sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/ilogtail-community-edition/ilogtail:1.7.1
```

## 1.7.0

### Release history

Release date — 2023-07-02

New features

* Added nanosecond timestamps for writes to SLS. [#952](https://github.com/alibaba/loongcollector/pull/952)

Improvements

* Upgraded Go to 1.19. [#936](https://github.com/alibaba/loongcollector/pull/936)
* Added a timeout to disk metric collection in `metric_system_v2` so it cannot block other metrics. [#933](https://github.com/alibaba/loongcollector/pull/933)
* Added an alarm for failures to split oversized logs. [#915](https://github.com/alibaba/loongcollector/pull/915)

[Full changelog](https://github.com/alibaba/loongcollector/blob/main/changes/v1.7.0.md)

### Downloads

| File | Operating system | Architecture | SHA-256 checksum |
| --- | --- | --- | --- |
| [ilogtail-1.7.0.linux-amd64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.7.0/ilogtail-1.7.0.linux-amd64.tar.gz) | Linux | x86-64 | d64061f9b5dc33e40f385c5514000157cc530c5b1f325afb3552267231334cd8 |
| [ilogtail-1.7.0.linux-arm64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.7.0/ilogtail-1.7.0.linux-arm64.tar.gz) | Linux | arm64  | 27f9a34df79869bffb1c1be639c3602f1bd021c068e97fc3e287ef9cbabb3834 |

### Docker images

Pull the image with the following command.

``` bash
docker pull sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/ilogtail-community-edition/ilogtail:1.7.0
```

## 1.6.0

### Release history

Release date — 2023-06-08

New features

* Added conversion of OpenTelemetry metrics from `service_otlp` and `service_http_server` to SLS metrics for storage in a Metricstore. [#827](https://github.com/alibaba/loongcollector/commit/9cb373bb755fdcb5a455a9f472466dc4d0afb815)
* Added `DecodeV2` decoding for InfluxDB data. [#846](https://github.com/alibaba/loongcollector/pull/846)
* Added file-to-file tests in pure Go mode. [#869](https://github.com/alibaba/loongcollector/commit/5f664c348e8a7ef215b24136784830e2b4baf6a2)
* Added support in `metric_meta_kubernetes` for metadata from [Kruise](https://github.com/openkruise/kruise) custom resources. [#878](https://github.com/alibaba/loongcollector/pull/878)
* Added ConfigServer UI instructions and changed browser APIs that send request bodies from GET to POST. [#894](https://github.com/alibaba/loongcollector/pull/894)
* Added gzip decompression to `service_otlp`. [#875](https://github.com/alibaba/loongcollector/issues/875)
* Added more Prometheus service discovery options. [#890](https://github.com/alibaba/loongcollector/pull/890)

Improvements

* Improved the performance of `flusher_pulsar` and `flusher_kafka_v2` with fixed topics. [#824](https://github.com/alibaba/loongcollector/pull/824)
* Upgraded the Sarama Kafka client to 1.38.1 and updated the related plugins. [#600](https://github.com/alibaba/loongcollector/issues/600)
* Optimized Prometheus protocol parsing. The original release reported a performance increase of about 20% in its tests. [#866](https://github.com/alibaba/loongcollector/pull/866)
* Improved the performance of `processor_desensitize` by 20–80%. [#891](https://github.com/alibaba/loongcollector/commit/00d6e7e6b515c17571948b75ca1f6d610012e1ef)
* Added ConfigName and Tag to SLS monitoring statistics logs to distinguish configurations and containers. [#905](https://github.com/alibaba/loongcollector/pull/905) [#840](https://github.com/alibaba/loongcollector/pull/840)

Bug fixes

* Fixed excessive requests to the ECS metadata service during network failures. [#851](https://github.com/alibaba/loongcollector/issues/851)
* Fixed double counting of disk capacity across partitions in `metric_system_v2`. [#835](https://github.com/alibaba/loongcollector/pull/835)
* Stopped reading environment variables from exited containers and applying their collection configurations. [#825](https://github.com/alibaba/loongcollector/pull/825)
* Fixed unintended HTML escaping during log conversion to JSON. [#857](https://github.com/alibaba/loongcollector/pull/857)
* Fixed several potential ConfigServer crashes. [#876](https://github.com/alibaba/loongcollector/commit/22fa8ae8cbdba0b7e63f75fb352b99e02fc50b71)
* Fixed a file descriptor leak that prevented containers from exiting when multiple collection configurations monitored the same container directory. [#872](https://github.com/alibaba/loongcollector/issues/872)
* Fixed support for UTC as the target time zone in `processor_gotime`. [#829](https://github.com/alibaba/loongcollector/issues/829)
* Fixed a cache expiration issue for collection configurations defined through environment variables. [#845](https://github.com/alibaba/loongcollector/issues/845)
* Fixed loss of leading nonmatching lines in accelerated multiline regex mode. [#902](https://github.com/alibaba/loongcollector/issues/902)
* Removed extra trailing newlines after multiline regex splitting. [#896](https://github.com/alibaba/loongcollector/issues/896)
* Fixed lost container labels when a file providing container information was updated. [#906](https://github.com/alibaba/loongcollector/pull/906)
* Fixed field loss in `processor_string_replace` when the regular expression did not match. [#892](https://github.com/alibaba/loongcollector/commit/db20a02fee4a619f770b891546083b7435273c7b)

[Full changelog](https://github.com/alibaba/loongcollector/blob/main/changes/v1.6.0.md)

### Downloads

| File | Operating system | Architecture | SHA-256 checksum |
| --- | --- | --- | --- |
| [ilogtail-1.6.0.linux-amd64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.6.0/ilogtail-1.6.0.linux-amd64.tar.gz) | Linux | x86-64 | 392766fc6b2f96df2da4bbd1ffcfc48e2027fc4613138236c7df72dde84d077f |
| [ilogtail-1.6.0.linux-arm64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.6.0/ilogtail-1.6.0.linux-arm64.tar.gz) | Linux | arm64  | 50993809b1b741aad4779be7cce3798adb12c1aa8b455538129c15607e186642 |
| [ilogtail-1.6.0.windows-amd64.zip](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.6.0/ilogtail-1.6.0.windows-amd64.zip)   | Windows | x86-64 | f0da617f09ed1db2cd41135a581fddff64c0572a708fba0ae1b1fc27540b817f |

### Docker images

Pull the image with the following command.

``` bash
docker pull sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/ilogtail-community-edition/ilogtail:1.6.0
```

## 1.5.0

### Release history

Release date — 2023-05-01

New features

* Introduced extension plugins. [#648](https://github.com/alibaba/loongcollector/pull/648)
* Added support in `flusher_http` for custom authentication, filtering and circuit breaking through extensions. [#648](https://github.com/alibaba/loongcollector/pull/648)
* Added the Loki flusher `flusher_loki`. [#259](https://github.com/alibaba/loongcollector/issues/259)
* Added the string replacement processor `processor_string_replace`. [#757](https://github.com/alibaba/loongcollector/pull/757)
* Added support for reading tags from a file and attaching them to events in C++ acceleration mode. [#812](https://github.com/alibaba/loongcollector/issues/812)
* Added a strategy for switching between SLS data endpoints. [#802](https://github.com/alibaba/loongcollector/issues/802)
* Added support for fetching configurations and sending data through a network proxy. [#806](https://github.com/alibaba/loongcollector/issues/806)
* Added a Windows build script for x86 and x86-64. [#327](https://github.com/alibaba/loongcollector/issues/327)
* Added profiling by fetching Go pprof data. [#730](https://github.com/alibaba/loongcollector/issues/730)
* Added the OTLP log model to the V2 pipeline. [#779](https://github.com/alibaba/loongcollector/issues/779)

Improvements

* Enabled `enable_env_ref_in_config` by default to support environment variable references in configurations. [#746](https://github.com/alibaba/loongcollector/pull/746)
* Improved `processor_split_key_value` performance and added support for quoted values. [#762](https://github.com/alibaba/loongcollector/issues/762)

Bug fixes

* Fixed cases where `TagFieldsRename` failed to rename some tags in `flusher_kafka_v2` and `flusher_pulsar`. [#744](https://github.com/alibaba/loongcollector/issues/744)
* Fixed automatic index creation for new query-mode Logstores. [#798](https://github.com/alibaba/loongcollector/issues/798)
* Fixed an issue where `processor_filter_key` dropped matching logs when multiple keys were specified. [#816](https://github.com/alibaba/loongcollector/issues/816)

[Full changelog](https://github.com/alibaba/loongcollector/blob/main/changes/v1.5.0.md)

### Downloads

| File | Operating system | Architecture | SHA-256 checksum |
| --- | --- | --- | --- |
| [ilogtail-1.5.0.linux-amd64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.5.0/ilogtail-1.5.0.linux-amd64.tar.gz) | Linux | x86-64 | ccb7e637bc7edc4e9fe22ab3ac79cedee63d80678711e0efc77122387ec73882 |
| [ilogtail-1.5.0.linux-arm64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.5.0/ilogtail-1.5.0.linux-arm64.tar.gz) | Linux | arm64  | f1d7940e08ee51f2c66d963d91c16903658ab1e0fc856002351248c94d0e6b0a |
| [ilogtail-1.5.0.windows-amd64.zip](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.5.0/ilogtail-1.5.0.windows-amd64.zip)   | Windows | x86-64 | 7b3ccbfcca18e1ffeb2e5db06b32fbcac3e8b7ecf8113a7006891bbe3c1a5a84 |

### Docker images

Pull the image with the following command.

``` bash
docker pull sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/ilogtail-community-edition/ilogtail:1.5.0
```

## 1.4.0

### Release history

Release date — 2023-03-21

New features

* Added the Pulsar flusher `flusher_pulsar`. [#540](https://github.com/alibaba/loongcollector/issues/540)
* Added the ClickHouse flusher `flusher_clickhouse`. [#112](https://github.com/alibaba/loongcollector/issues/112)
* Added the Elasticsearch flusher `flusher_elasticsearch`. [#202](https://github.com/alibaba/loongcollector/issues/202)
* Added the OpenTelemetry input `service_otlp`. [#637](https://github.com/alibaba/loongcollector/issues/637)
* Added plugin selection through `plugins.yml` and support for external plugin libraries through `external_plugins.yml`. [#625](https://github.com/alibaba/loongcollector/issues/625)
* Added the cloud instance metadata processor `processor_cloud_meta`. [#692](https://github.com/alibaba/loongcollector/pull/692)
* Renamed the OpenTelemetry flusher to `flusher_otlp` and added support for metrics and traces. [#646](https://github.com/alibaba/loongcollector/pull/646)
* Added Pyroscope protocol support to the HTTP server input. [#653](https://github.com/alibaba/loongcollector/issues/653)

Improvements

* Added TLS and Kerberos authentication to the Kafka V2 flusher. [#601](https://github.com/alibaba/loongcollector/issues/601)
* Added dynamic request headers to the HTTP flusher. [#643](https://github.com/alibaba/loongcollector/pull/643)
* Added Logstore settings such as cold storage when configuring SLS through environment variables. [#687](https://github.com/alibaba/loongcollector/issues/687)

Bug fixes

* Fixed unwanted time zone adjustments when using system time or when log timestamp parsing failed. [#550](https://github.com/alibaba/loongcollector/issues/550)
* Fixed duplicate collection and incorrect file names caused by inode reuse. [#597](https://github.com/alibaba/loongcollector/issues/597)
* Fixed a hang when the Prometheus input automatically switched to streaming mode. [#607](https://github.com/alibaba/loongcollector/pull/607)
* Added support for Prometheus 2.x staleness markers to the Prometheus input. [#684](https://github.com/alibaba/loongcollector/pull/684)
* Fixed a potential hang in the Grok plugin when parsing Chinese text. [1.4.0 changelog](https://github.com/alibaba/loongcollector/blob/main/changes/v1.4.0.md)
* Fixed excessive memory usage in container discovery introduced in 1.2.1. [#661](https://github.com/alibaba/loongcollector/issues/661)

[Full changelog](https://github.com/alibaba/loongcollector/blob/main/changes/v1.4.0.md)

### Downloads

| File | Operating system | Architecture | SHA-256 checksum |
| --- | --- | --- | --- |
| [ilogtail-1.4.0.linux-amd64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.4.0/ilogtail-1.4.0.linux-amd64.tar.gz) | Linux | x86-64 | d48fc6e8c76f117651487a33648ab6de0e2d8dd24ae399d9a7f534b81d639a61 |
| `ilogtail-1.4.0.linux-arm64.tar.gz` | Linux | ARM64 | This download contains an x86-64 executable and cannot be used on ARM64. Choose an ARM64 package from the [current releases](release-notes.md). |

### Docker images

Pull the image with the following command.

```bash
docker pull sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/ilogtail-community-edition/ilogtail:1.4.0
```

## 1.3.1

### Release history

Release date — 2022-12-13

New features

Improvements

Bug fixes

* Fixed a potential crash when IP address lookup failed. [#576](https://github.com/alibaba/loongcollector/issues/576)
* Fixed a compatibility issue that prevented the ARM build from running on Ubuntu 20.04. [#570](https://github.com/alibaba/loongcollector/issues/570)

[Full changelog](https://github.com/alibaba/loongcollector/blob/main/changes/v1.3.1.md)

### Downloads

| File | Operating system | Architecture | SHA-256 checksum |
| --- | --- | --- | --- |
| [ilogtail-1.3.1.linux-amd64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.3.1/ilogtail-1.3.1.linux-amd64.tar.gz) | Linux | x86-64 | d74e2e8683fa9c01fcaa155e65953936c18611bcd068bcbeced84a1d7f170bd1 |
| [ilogtail-1.3.1.linux-arm64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.3.1/ilogtail-1.3.1.linux-arm64.tar.gz) | Linux | arm64  | d9a72b2ed836438b9d103d939d11cf1b0a73814e6bb3d0349dc0b6728b981eaf |

### Docker images

Pull the image with the following command.

```bash
docker pull sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/ilogtail-community-edition/ilogtail:1.3.1
```

## 1.3.0

### Release history

Release date — 2022-11-30

New features

* Added a Kafka flusher with customizable output formats. [#218](https://github.com/alibaba/loongcollector/issues/218)
* Added support for sending OpenTelemetry logs over gRPC. [#418](https://github.com/alibaba/loongcollector/pull/418)
* Added support for receiving OpenTelemetry logs over HTTP. [#421](https://github.com/alibaba/loongcollector/issues/421)
* Added the data masking processor `processor_desensitize`. [#525](https://github.com/alibaba/loongcollector/commit/22d4315f6b73667273719572fe96a1f798377a73)
* Added Zstandard compression for writes to SLS. [#526](https://github.com/alibaba/loongcollector/issues/526)

Improvements

* Reduced the size of the binaries in release packages. [#433](https://github.com/alibaba/loongcollector/pull/433)
* Added HTTPS support for creating SLS resources through environment variables. [#505](https://github.com/alibaba/loongcollector/pull/505)
* Added a query mode option when creating SLS Logstores. [#502](https://github.com/alibaba/loongcollector/pull/502)
* Added the file offset to the available output fields when processing logs with plugins. [#395](https://github.com/alibaba/loongcollector/issues/395)
* Enabled context continuity by default for container stdout collection. [#522](https://github.com/alibaba/loongcollector/pull/522)
* Reduced memory usage during Prometheus ingestion. [#524](https://github.com/alibaba/loongcollector/pull/524)

Bug fixes

* Fixed potential file descriptor leaks and missed events in Docker environments. [#529](https://github.com/alibaba/loongcollector/issues/529)
* Fixed a file handle leak during configuration updates. [#420](https://github.com/alibaba/loongcollector/issues/420)
* Fixed incorrect IP resolution for certain hostnames. [#517](https://github.com/alibaba/loongcollector/pull/517)
* Fixed duplicate collection when multiple configurations covered parent and child directories. [#533](https://github.com/alibaba/loongcollector/issues/533)

[Full changelog](https://github.com/alibaba/loongcollector/blob/main/changes/v1.3.0.md)

### Downloads

| File | Operating system | Architecture | SHA-256 checksum |
| --- | --- | --- | --- |
| [ilogtail-1.3.0.linux-amd64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.3.0/ilogtail-1.3.0.linux-amd64.tar.gz) | Linux | x86-64 | 5ef5672a226089aa98dfb71dc48b01254b9b77c714466ecc1b6c4d9c0df60a50 |
| [ilogtail-1.3.0.linux-arm64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.3.0/ilogtail-1.3.0.linux-arm64.tar.gz) | Linux | arm64  | 73d33d4cac90543ea5c2481928e090955643c6dc6839535f53bfa54b6101704d |

### Docker images

Pull the image with the following command.

```bash
docker pull sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/ilogtail-community-edition/ilogtail:1.3.0
```

## 1.2.1

### Release history

Release date — 2022-09-28

New features

* Added a PostgreSQL input.
* Added a SQL Server input.
* Added a Grok processor.
* Added JMX performance metric collection.
* Added a log context aggregator for viewing surrounding logs and extracting log topics after processing.

Improvements

* Added stdout collection for containers that exit shortly after startup.
* Reduced the time to release file handles after containers exit.

Bug fixes

* Fixed time zone handling for microsecond timestamps in Apsara logs.

[Full changelog](https://github.com/alibaba/loongcollector/blob/main/changes/v1.2.1.md)

### Downloads

| File | Operating system | Architecture | SHA-256 checksum |
| --- | --- | --- | --- |
| [ilogtail-1.2.1.linux-amd64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.2.1/ilogtail-1.2.1.linux-amd64.tar.gz) | Linux | x86-64 | 8a5925f1bc265fd5f55614fcb7cebd571507c2c640814c308f62c498b021fe8f |
| [ilogtail-1.2.1.linux-arm64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.2.1/ilogtail-1.2.1.linux-arm64.tar.gz) | Linux | arm64  | 04be03f03eb722a3c9ba1b45b32c9be8c92cecabbe32bdc4672d229189e80c2f |

### Docker images

Pull the image with the following command.

```bash
docker pull sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/ilogtail-community-edition/ilogtail:1.2.1
```

## 1.1.1

### Release history

Release date — 2022-08-22

New features

* Added the Logtail CSV processor.
* Added eBPF analysis of Layer 4 and Layer 7 network traffic covering HTTP, MySQL, PostgreSQL, Redis and DNS.

[Full changelog](https://github.com/alibaba/loongcollector/blob/main/changes/v1.1.1.md)

### Downloads

| File | Operating system | Architecture | SHA-256 checksum |
| --- | --- | --- | --- |
| [ilogtail-1.1.1.linux-amd64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.1.1/ilogtail-1.1.1.linux-amd64.tar.gz) | Linux | x86-64 | 2330692006d151f4b83e4b8be0bfa6b68dc8d9a574c276c1beb6637c4a2939ec |

### Docker images

Pull the image with the following command.

```bash
docker pull sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/ilogtail-community-edition/ilogtail:1.1.1
```

## 1.1.0

### Release history

Release date — 2022-06-29

New features

* Released the C++ core as open source.
* Added HTTP probes and DNS resolution timing to `netping`.

[Full changelog](https://github.com/alibaba/loongcollector/blob/main/changes/v1.1.0.md)

### Downloads

| File | Operating system | Architecture | SHA-256 checksum |
| --- | --- | --- | --- |
| [ilogtail-1.1.0.linux-amd64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.1.0/ilogtail-1.1.0.linux-amd64.tar.gz) | Linux | x86-64 | 2f4eadd92debe17aded998d09b6631db595f5f5aec9c8ed6001270b1932cad7d |

### Docker images

> The `1.1.0` image lacks required environment variables and does not support in-container file collection or checkpoints. To reproduce a deployment of this version, use the patched `1.1.0-k8s-patch` image.

Pull the image with the following command.

```bash
docker pull sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/ilogtail-community-edition/ilogtail:1.1.0-k8s-patch
```
