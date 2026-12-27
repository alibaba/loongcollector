# iLogtail 2.x release notes

This page preserves historical changes and configuration details. For new deployments, see the [current release](release-notes.md) and [quick start](../quick-start.md).

For later releases in this series, see [v2.0.4](https://github.com/alibaba/loongcollector/releases/tag/v2.0.4) and [v2.0.7](https://github.com/alibaba/loongcollector/releases/tag/v2.0.7).

Release dates follow the original project records and may differ from the dates on GitHub.

## 2.0.0

### Release history

Release date — 2024-01-12

iLogtail 2.0 changed the collection architecture. Some 1.x configurations require changes. See the upgrade guide in [#1294](https://github.com/alibaba/loongcollector/discussions/1294)

Version 2.0 introduced collection configurations that chain multiple native C++ plugins or combine native C++ and Go plugins. It also introduced [SLS Processing Language (SPL)](https://help.aliyun.com/zh/sls/user-guide/spl-overview) for processing data at the source.

New features

* Added V2 collection configurations. [#1185](https://github.com/alibaba/loongcollector/pull/1185)
* Added data processing with SPL statements. [#1278](https://github.com/alibaba/loongcollector/pull/1278)
* Added native input and flusher interfaces for fully native pipelines. [#1184](https://github.com/alibaba/loongcollector/pull/1184)
* With Go plugins, tags now go into log metadata by default. To keep writing tags to the log content, set `UsingOldContentTag` to `true`. [#1169](https://github.com/alibaba/loongcollector/pull/1169)
* Added JSON Lines output. [#1265](https://github.com/alibaba/loongcollector/pull/1265)
* Switched to the 2.0 configuration management API for collection configurations created through environment variables. [#1282](https://github.com/alibaba/loongcollector/pull/1282)

Improvements

* Added queue buffering and asynchronous interception options to `flusher_http`. [#1203](https://github.com/alibaba/loongcollector/pull/1203)
* The Go profiling plugin now reports data using the host's actual IP address. [#1281](https://github.com/alibaba/loongcollector/pull/1281)
* Improved the VS Code development environment. [#1219](https://github.com/alibaba/loongcollector/pull/1219)
* Added the `MaxOpenRequests` option to the Kafka flusher. [#1224](https://github.com/alibaba/loongcollector/pull/1224)
* Added tags to plugin self-monitoring metrics. [#1240](https://github.com/alibaba/loongcollector/pull/1240)
* Added an option to send only the log content in the Loki flusher. [#1256](https://github.com/alibaba/loongcollector/pull/1256)

Bug fixes

* Fixed intermittent empty container IPs for Kubernetes pods using host networking. [#1280](https://github.com/alibaba/loongcollector/pull/1280)
* Fixed an intermittent libcurl crash by setting `CURLOPT_NOSIGNAL`. [#1283](https://github.com/alibaba/loongcollector/pull/1283)
* Fixed incorrect field alignment when the native delimiter parser encountered leading spaces. [#1289](https://github.com/alibaba/loongcollector/pull/1289)
* Fixed time zone handling when native plugins dropped expired logs. [#1293](https://github.com/alibaba/loongcollector/pull/1293)
* Fixed an issue where the native JSON parser retained the original `content` field when the parsed object contained a `content` key. [#1296](https://github.com/alibaba/loongcollector/pull/1296)
* Fixed a memory leak in the native delimiter parser. [#1300](https://github.com/alibaba/loongcollector/pull/1300)
* Fixed duplicate records caused by saving checkpoints before registering directories. [#1291](https://github.com/alibaba/loongcollector/pull/1291)
* Fixed parsing of timestamps containing commas in the Apsara log parser. [#1285](https://github.com/alibaba/loongcollector/pull/1285)
* When native parsing fails and raw log retention is enabled, the collector now keeps the original log only in `__raw_log__` to avoid duplicating it in `content`. [#1304](https://github.com/alibaba/loongcollector/pull/1304)
* Fixed parsing errors in the multithreaded native Apsara log parser. [#1305](https://github.com/alibaba/loongcollector/pull/1305)

[Full changelog](https://github.com/alibaba/loongcollector/blob/main/changes/v2.0.0.md)

### Downloads

| File | Operating system | Architecture | SHA-256 checksum |
| --- | --- | --- | --- |
| [ilogtail-2.0.0.linux-amd64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/2.0.0/ilogtail-2.0.0.linux-amd64.tar.gz) | Linux | x86-64 | 0bcd191bc82f1e33d0d4a032ff2c9ea9e75de1dee04f11418107dde9d05b4185 |
| [ilogtail-2.0.0.linux-arm64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/2.0.0/ilogtail-2.0.0.linux-arm64.tar.gz) | Linux | arm64  | fc825b4879fd1c00bcba94ed19a4484555ced1f9b778f78786bc3e2bfc9ebad8 |

### Docker images

Pull the image with the following command.

``` bash
docker pull sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/ilogtail-community-edition/ilogtail:2.0.0
```

## Version 1.x

[iLogtail 1.x release notes](release-notes-ilogtail-1x.md)
