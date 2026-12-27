# 目录

## 关于 <a href="#about" id="about"></a>

* [什么是 LoongCollector](README.md)
* [发展历史](about/brief-history.md)
* [产品优势](about/benefits.md)
* [开源协议](about/license.md)
* [社区版和企业版的对比说明](about/compare-editions.md)

## 安装 <a href="#installation" id="installation"></a>

* [快速开始](installation/quick-start.md)
* [使用 Docker](installation/start-with-container.md)
* [使用 Kubernetes](installation/start-with-k8s.md)
* [守护进程](installation/daemon.md)
* [目录结构说明](installation/loongcollector-dir.md)
* [Logtail 兼容模式使用指南](installation/logtail-mode.md)
* [支持的操作系统](installation/os.md)
* 源代码
  * [下载](installation/sources/download.md)
  * [编译](installation/sources/build.md)
  * [Docker 镜像](installation/sources/docker-image.md)
  * [编译依赖](installation/sources/dependencies.md)
* 发布记录
  * [LoongCollector 发布记录](installation/release-notes/release-notes.md)
  * [iLogtail 发布记录（2.x 版本）](installation/release-notes/release-notes-ilogtail-2x.md)
  * [iLogtail 发布记录（1.x 版本）](installation/release-notes/release-notes-ilogtail-1x.md)

## 配置 <a href="#configuration" id="configuration"></a>

* [采集配置](configuration/collection-config.md)
* [系统参数](configuration/system-config.md)
* [日志](configuration/logging.md)

## 插件 <a href="#plugins" id="plugins"></a>

* [概览](plugins/overview.md)
* [版本管理](plugins/stability-level.md)
* 输入插件
  * [什么是输入插件](plugins/input/inputs.md)
  * 原生输入插件
    * [容器标准输出](plugins/input/native/input-container-stdio.md)
    * [文本日志](plugins/input/native/input-file.md)
    * [eBPF 文件安全数据](plugins/input/native/input-file-security.md)
    * [转发输入插件](plugins/input/native/input-forward.md)
    * [主机元数据采集](plugins/input/native/input-host-meta.md)
    * [主机监控数据](plugins/input/native/input-host-monitor.md)
    * [本机诊断日志（一次性）](plugins/input/native/input-internal-agent-logs.md)
    * [自监控告警数据](plugins/input/native/input-internal-alarms.md)
    * [自监控指标数据](plugins/input/native/input-internal-metrics.md)
    * [eBPF 网络可观测数据](plugins/input/native/input-network-observer.md)
    * [eBPF 网络安全数据](plugins/input/native/input-network-security.md)
    * [eBPF 进程安全数据](plugins/input/native/input-process-security.md)
    * [Prometheus 抓取](plugins/input/native/input-prometheus.md)
    * [一次性文件采集](plugins/input/native/input-static-file-onetime.md)
  * 扩展输入插件
    * [脚本输出采集](plugins/input/extended/input-command.md)
    * [文本日志（调试）](plugins/input/extended/metric-debug-file.md)
    * [MetricInput 示例](plugins/input/extended/metric-input-example.md)
    * [网络连通性监控](plugins/input/extended/metric-input-netping.md)
    * [主机元数据](plugins/input/extended/metric-meta-host.md)
    * [模拟指标（调试）](plugins/input/extended/metric-mock.md)
    * [主机监控数据](plugins/input/extended/metric-system.md)
    * [MySQL Binlog](plugins/input/extended/service-canal.md)
    * [容器标准输出](plugins/input/extended/service-docker-stdout.md)
    * [Windows ETW 数据](plugins/input/extended/service-etw.md)
    * [Windows 事件日志](plugins/input/extended/service-wineventlog.md)
    * [Go 性能剖析](plugins/input/extended/service-goprofile.md)
    * [GPU 指标](plugins/input/extended/service-gpu.md)
    * [HTTP 数据](plugins/input/extended/service-http-server.md)
    * [ServiceInput 示例](plugins/input/extended/service-input-example.md)
    * [Journal 日志](plugins/input/extended/service-journal.md)
    * [Kafka](plugins/input/extended/service-kafka.md)
    * [Kubernetes 元数据采集](plugins/input/extended/service-kubernetesmeta-v2.md)
    * [模拟日志（调试）](plugins/input/extended/service-mock.md)
    * [SQL Server 查询数据](plugins/input/extended/service-mssql.md)
    * [OTLP 数据](plugins/input/extended/service-otlp.md)
    * [PostgreSQL 查询数据](plugins/input/extended/service-pgsql.md)
    * [通过 SNMP 采集设备信息](plugins/input/extended/service-snmp.md)
    * [Syslog 数据](plugins/input/extended/service-syslog.md)
* 处理插件
  * [什么是处理插件](plugins/processor/processors.md)
  * SPL 处理插件
    * [SPL 处理](plugins/processor/spl/processor-spl-native.md)
  * 原生处理插件
    * [脱敏](plugins/processor/native/processor-desensitize-native.md)
    * [过滤](plugins/processor/native/processor-filter-regex-native.md)
    * [Apsara 解析](plugins/processor/native/processor-parse-apsara-native.md)
    * [分隔符解析](plugins/processor/native/processor-parse-delimiter-native.md)
    * [JSON 解析](plugins/processor/native/processor-parse-json-native.md)
    * [正则解析](plugins/processor/native/processor-parse-regex-native.md)
    * [时间解析](plugins/processor/native/processor-parse-timestamp-native.md)
    * [时间戳过滤](plugins/processor/native/processor-timestamp-filter-native.md)
  * 扩展处理插件
    * [添加字段](plugins/processor/extended/processor-add-fields.md)
    * [锚点](plugins/processor/extended/processor-anchor.md)
    * [追加字段](plugins/processor/extended/processor-appender.md)
    * [Base64 解码](plugins/processor/extended/processor-base64-decoding.md)
    * [Base64 编码](plugins/processor/extended/processor-base64-encoding.md)
    * [添加云资产信息](plugins/processor/extended/processor-cloudmeta.md)
    * [CSV 解析](plugins/processor/extended/processor-csv.md)
    * [原始数据](plugins/processor/extended/processor-default.md)
    * [数据脱敏](plugins/processor/extended/processor-desensitize.md)
    * [字段值映射处理](plugins/processor/extended/processor-dict-map.md)
    * [丢弃字段](plugins/processor/extended/processor-drop.md)
    * [按条件删除字段](plugins/processor/extended/processor-drop-last-key.md)
    * [字段加密](plugins/processor/extended/processor-encrypy.md)
    * [条件字段处理](plugins/processor/extended/processor-fields-with-condition.md)
    * [按字段名过滤](plugins/processor/extended/processor-filter-key-regex.md)
    * [日志过滤](plugins/processor/extended/processor-filter-regex.md)
    * [IP 地理位置](plugins/processor/extended/processor-geoip.md)
    * [时间提取（Go 时间格式）](plugins/processor/extended/processor-gotime.md)
    * [Grok](plugins/processor/extended/processor-grok.md)
    * [JSON](plugins/processor/extended/processor-json.md)
    * [MD5](plugins/processor/extended/processor-md5.md)
    * [日志转 SLS 指标](plugins/processor/extended/processor-log-to-sls-metric.md)
    * [OpenTelemetry 指标格式转换](plugins/processor/extended/processor-otel-metric.md)
    * [OpenTelemetry 链路数据格式转换](plugins/processor/extended/processor-otel-trace.md)
    * [字段打包](plugins/processor/extended/processor-packjson.md)
    * [保留/剔除字段](plugins/processor/extended/processor-pick-key.md)
    * [日志限速](plugins/processor/extended/processor-rate-limit.md)
    * [正则](plugins/processor/extended/processor-regex.md)
    * [重命名字段](plugins/processor/extended/processor-rename.md)
    * [分隔符](plugins/processor/extended/processor-delimiter.md)
    * [键值对](plugins/processor/extended/processor-split-key-value.md)
    * [多行切分](plugins/processor/extended/processor-split-log-regex.md)
    * [日志字符串切分](plugins/processor/extended/processor-split-log-string.md)
    * [字符串替换](plugins/processor/extended/processor-string-replace.md)
    * [时间提取（strptime 格式）](plugins/processor/extended/processor-strptime.md)
* 聚合插件
  * [什么是聚合插件](plugins/aggregator/aggregators.md)
  * [基础聚合](plugins/aggregator/aggregator-base.md)
  * [按字段分组](plugins/aggregator/aggregator-content-value-group.md)
  * [按上下文分组](plugins/aggregator/aggregator-context.md)
  * [按 GroupMetadata 分组](plugins/aggregator/aggregator-metadata-group.md)
* 输出插件
  * [什么是输出插件](plugins/flusher/flushers.md)
  * 原生输出插件
    * [Blackhole（调试）](plugins/flusher/native/flusher-blackhole.md)
    * [本地文件](plugins/flusher/native/flusher-file.md)
    * [Kafka（C++）](plugins/flusher/native/flusher-kafka.md)
    * [SLS](plugins/flusher/native/flusher-sls.md)
    * [多输出路由](plugins/flusher/native/router.md)
  * 扩展输出插件
    * [DataHub](plugins/flusher/extended/flusher-aliyun-datahub.md)
    * [ODPS](plugins/flusher/extended/flusher-aliyun-odps.md)
    * [ClickHouse](plugins/flusher/extended/flusher-clickhouse.md)
    * [Apache Doris](plugins/flusher/extended/flusher-doris.md)
    * [Elasticsearch](plugins/flusher/extended/flusher-elasticsearch.md)
    * [HTTP](plugins/flusher/extended/flusher-http.md)
    * [旧版 Kafka 输出插件迁移](plugins/flusher/extended/flusher-kafka.md)
    * [Kafka V2](plugins/flusher/extended/flusher-kafka-v2.md)
    * [Loki](plugins/flusher/extended/flusher-loki.md)
    * [OTLP](plugins/flusher/extended/flusher-otlp.md)
    * [Prometheus](plugins/flusher/extended/flusher-prometheus.md)
    * [Pulsar](plugins/flusher/extended/flusher-pulsar.md)
    * [标准输出/文件](plugins/flusher/extended/flusher-stdout.md)
* 扩展插件
  * [什么是扩展插件](plugins/extension/extensions.md)
  * [HTTP 基本认证](plugins/extension/ext-basicauth.md)
  * [协议解码/反序列化](plugins/extension/ext-default-decoder.md)
  * [协议编码/序列化](plugins/extension/ext-default-encoder.md)
  * [数据筛选](plugins/extension/ext-groupinfo-filter.md)
  * [请求熔断](plugins/extension/ext-request-breaker.md)

## 工作原理 <a href="#principle" id="principle"></a>

* [插件系统](principle/plugin-system.md)

## 开发者指南 <a href="#developer-guide" id="developer-guide"></a>

* [开发环境](developer-guide/development-environment.md)
* [代码风格](developer-guide/codestyle.md)
* [数据模型（C++）](developer-guide/data-model-cpp.md)
* [数据模型（Go）](developer-guide/data-model-golang.md)
* 日志协议
  * [什么是日志协议](developer-guide/log-protocol/log-protocol.md)
  * [协议转换](developer-guide/log-protocol/converter.md)
  * [增加新的日志协议](developer-guide/log-protocol/How-to-add-new-protocol.md)
  * 协议
    * [SLS 协议](developer-guide/log-protocol/protocol-spec/sls.md)
    * [单条协议](developer-guide/log-protocol/protocol-spec/custom-single.md)
    * [Raw 协议](developer-guide/log-protocol/protocol-spec/raw.md)
* 自监控
  * 指标
    * [自监控指标说明](developer-guide/self-monitor/metrics/internal-metrics-description.md)
    * [如何收集自监控指标](developer-guide/self-monitor/metrics/how-to-collect-internal-metrics.md)
    * [如何添加自监控指标](developer-guide/self-monitor/metrics/how-to-add-internal-metrics.md)
  * 告警
    * [自监控告警说明](developer-guide/self-monitor/alarms/internal-alarms-description.md)
* 插件开发
  * [开源插件开发引导](developer-guide/plugin-development/plugin-development-guide.md)
  * 原生插件开发
    * [如何开发原生 Input 插件](developer-guide/plugin-development/native-plugins/how-to-write-native-input-plugins.md)
    * [如何开发原生 Flusher 插件](developer-guide/plugin-development/native-plugins/how-to-write-native-flusher-plugins.md)
  * 扩展插件开发
    * [如何开发扩展 Input 插件](developer-guide/plugin-development/extended-plugins/how-to-write-input-plugins.md)
    * [如何开发扩展 Processor 插件](developer-guide/plugin-development/extended-plugins/how-to-write-processor-plugins.md)
    * [如何开发扩展 Aggregator 插件](developer-guide/plugin-development/extended-plugins/how-to-write-aggregator-plugins.md)
    * [如何开发扩展 Flusher 插件](developer-guide/plugin-development/extended-plugins/how-to-write-flusher-plugins.md)
    * [如何开发 Extension 插件](developer-guide/plugin-development/extended-plugins/how-to-write-extension-plugins.md)
    * [如何开发外部私有插件](developer-guide/plugin-development/extended-plugins/how-to-write-external-plugins.md)
    * [如何自定义构建产物中默认包含的插件](developer-guide/plugin-development/extended-plugins/how-to-custom-builtin-plugins.md)
    * [插件配置项基本原则](developer-guide/plugin-development/extended-plugins/principles-of-plugin-configuration.md)
  * 插件文档开发
    * [如何生成插件文档](developer-guide/plugin-development/plugin-docs/how-to-generate-plugin-docs.md)
    * [插件文档规范](developer-guide/plugin-development/plugin-docs/plugin-doc-templete.md)
  * 插件调试
    * [Logger 接口](developer-guide/plugin-development/plugin-debug/logger-api.md)
    * [Go 自监控指标接口](developer-guide/plugin-development/plugin-debug/plugin-self-monitor-guide.md)
* 测试
  * [单元测试](developer-guide/test/unit-test.md)
  * [E2E 测试](developer-guide/test/e2e-test.md)
  * [E2E 测试——如何添加新的测试行为](developer-guide/test/e2e-test-step.md)
  * [E2E 测试——如何编写 Subscriber 插件](developer-guide/test/How-to-add-subscriber.md)
  * [基准测试](developer-guide/test/benchmark.md)
* 代码检查
  * [检查代码规范](developer-guide/code-check/check-codestyle.md)
  * [检查文件许可证](developer-guide/code-check/check-license.md)
  * [检查依赖包许可证](developer-guide/code-check/check-dependency-license.md)

## 贡献指南 <a href="#contributing-guide" id="contributing-guide"></a><a id="controbuting-guide"></a>

* [贡献指南](contributing/CONTRIBUTING.md)
* [开发者](contributing/developer.md)
* [成就](contributing/achievement.md)

## 性能测试 <a href="#benchmark" id="benchmark"></a>

* [容器场景下 iLogtail 与 Filebeat 的性能对比测试](benchmark/performance-compare-with-filebeat.md)

## 管控工具 <a href="#config-server" id="config-server"></a>

* [使用介绍](config-server/usage-instructions.md)
* [通信协议](config-server/communication-protocol.md)

## 社区活动 <a href="#event" id="event"></a>

* 开源之夏 2024
  * [开源之夏 2024 活动介绍](events/summer-ospp-2024/summer-ospp-2024.md)
  * 项目
    * [iLogtail 社区项目介绍](events/summer-ospp-2024/projects/summer-ospp-2024-projects.md)
    * [iLogtail 数据吞吐性能优化](events/summer-ospp-2024/projects/summer-ospp-2024-projects-ilogtail-io.md)
    * [ConfigServer 能力升级 + 体验优化（全栈）](events/summer-ospp-2024/projects/summer-ospp-2024-projects-config-server.md)

## Awesome LoongCollector <a href="#awesome-loongcollector" id="awesome-loongcollector"></a>

* [走近 LoongCollector 社区版](awesome-loongcollector/awesome-loongcollector.md)
* [LoongCollector 社区版开发使用经验](awesome-loongcollector/awesome-loongcollector-getting-started.md)
