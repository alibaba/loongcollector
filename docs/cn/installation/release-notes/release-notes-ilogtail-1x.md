# iLogtail 1.x 发布历史

以下记录保留了各版本发布时使用的名称、配置和下载信息。部署新实例请参考[当前版本](release-notes.md)和[快速开始](../quick-start.md)。

该系列后续版本见 [v1.8.8](https://github.com/alibaba/loongcollector/releases/tag/v1.8.8)。

## 1.8.4

### 发布记录

GitHub 发布日期（UTC）：2024-01-02

优化

* Go 性能剖析插件使用本机的实际 IP 地址上报数据 [#1281](https://github.com/alibaba/loongcollector/pull/1281)

问题修复

* 修复正则配置中 `time_key` 未默认为 `time` 的兼容性问题 [#1272](https://github.com/alibaba/loongcollector/pull/1272)
* 修复 libcurl 未设置 `CURLOPT_NOSIGNAL` 偶发崩溃的问题 [#1286](https://github.com/alibaba/loongcollector/pull/1286)
* 修复原生分隔符解析插件解析行首有空格的日志时字段错乱的问题 [#1288](https://github.com/alibaba/loongcollector/pull/1288)
* 修复原生插件丢弃超时日志时区处理错误的问题 [#1293](https://github.com/alibaba/loongcollector/pull/1293)
* 修复原生 JSON 解析器处理带 `content` 键的对象时错误保留原始 `content` 字段的问题 [#1295](https://github.com/alibaba/loongcollector/pull/1295)
* 修复原生分隔符解析插件的内存泄漏 [#1299](https://github.com/alibaba/loongcollector/pull/1299)
* 修复因检查点转储早于目录注册导致的日志重复问题 [#1301](https://github.com/alibaba/loongcollector/pull/1301)
* 修复飞天日志解析器无法识别带逗号的时间戳的问题 [#1302](https://github.com/alibaba/loongcollector/pull/1302)
* 如果原生解析失败并选择保留原始日志，原始日志仅保留在 `__raw_log__` 中，避免与 `content` 字段重复 [#1304](https://github.com/alibaba/loongcollector/pull/1304)
* 修复 Kubernetes Pod 使用主机网络时容器 IP 偶尔为空的问题 [#1280](https://github.com/alibaba/loongcollector/pull/1280)

[详细变更记录](https://github.com/alibaba/loongcollector/blob/main/changes/v1.8.4.md)

### 下载

| 文件名 | 系统 | 架构 | SHA-256 校验值 |
| --- | --- | --- | --- |
| [ilogtail-1.8.4.linux-amd64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.8.4/ilogtail-1.8.4.linux-amd64.tar.gz) | Linux | x86-64 | c4b079d01b8dd840f49d4d4387df24c268b4736995c2065a740edd9f2d727356 |
| [ilogtail-1.8.4.linux-arm64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.8.4/ilogtail-1.8.4.linux-arm64.tar.gz) | Linux | arm64  | c4c7bb1ccec34cf19424c70f3447121a2dd0285c428bc78308e76ca10348c025 |

### Docker 镜像

拉取镜像：

``` bash
docker pull sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/ilogtail-community-edition/ilogtail:1.8.4
```

## 1.8.3

### 发布记录

GitHub 发布日期（UTC）：2023-12-07

问题修复

* 修复 #1216 引入的日志重复采集问题 [#1232](https://github.com/alibaba/loongcollector/pull/1232)
* 修复容器信息中存在 `nil` 字段时插件崩溃的问题 [#1247](https://github.com/alibaba/loongcollector/pull/1247)
* 修复 `ProcessorParseDelimiterNative` 误读下一行数据的问题 [#1250](https://github.com/alibaba/loongcollector/pull/1250)
* 修复发生反压时文件可能无法读完的问题 [#1251](https://github.com/alibaba/loongcollector/pull/1251)
* 修复 `plugin_export` 发生 panic 时插件崩溃的问题 [#1252](https://github.com/alibaba/loongcollector/pull/1252)
* 修复解析飞天日志时可能崩溃的问题 [#1253](https://github.com/alibaba/loongcollector/pull/1253)
* 修复飞天日志解析结果相互粘连的问题 [#1255](https://github.com/alibaba/loongcollector/pull/1255)

[详细变更记录](https://github.com/alibaba/loongcollector/blob/main/changes/v1.8.3.md)

### 下载

| 文件名 | 系统 | 架构 | SHA-256 校验值 |
| --- | --- | --- | --- |
| [ilogtail-1.8.3.linux-amd64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.8.3/ilogtail-1.8.3.linux-amd64.tar.gz) | Linux | x86-64 | 1cd352dec783247c4500074f77d8cfb88b607e28f6c95039c8f3da2a7b5880e3 |
| [ilogtail-1.8.3.linux-arm64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.8.3/ilogtail-1.8.3.linux-arm64.tar.gz) | Linux | arm64  | 6d77b86ed4b38605ed9e87b3d3ec049da5497b8c48e2cb9ec5334324ef26f0aa |

### Docker 镜像

拉取镜像：

``` bash
docker pull sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/ilogtail-community-edition/ilogtail:1.8.3
```

## 1.8.1

### 发布记录

GitHub 发布日期（UTC）：2023-11-08

问题修复

* 修复字符串内存复用导致 Prometheus 插件发送错误指标名的问题 [#1201](https://github.com/alibaba/loongcollector/pull/1201)
* 修复采集多个 SkyWalking 实例时丢失 JVM 指标的问题 [#1163](https://github.com/alibaba/loongcollector/pull/1163)
* 修复 Elasticsearch 输出插件开启 TLS 后启动失败的问题 [#1157](https://github.com/alibaba/loongcollector/issues/1157)
* 修复 Java 和 Go 调用栈相同时性能剖析数据类型错误的问题 [#1187](https://github.com/alibaba/loongcollector/pull/1187)
* 修复从 1.3 之前的版本升级时本地发送缓冲区丢失的问题 [#1199](https://github.com/alibaba/loongcollector/pull/1199)
* 修复 `strptime_ns` 解析 `%c` 时与 `strptime` 行为不一致的问题 [#1204](https://github.com/alibaba/loongcollector/pull/1204)
* 修复提取 Topic 的键名不支持下划线的问题 [#1205](https://github.com/alibaba/loongcollector/pull/1205)
* 修复配置多个 JMXFetch 实例时进程状态异常的问题 [#1210](https://github.com/alibaba/loongcollector/pull/1210)
* 修复被采集容器的工作集内存（WSS）持续增长的问题 [#1216](https://github.com/alibaba/loongcollector/pull/1216)
* 修复采集路径黑名单配置错误没有日志提示的问题 [#1218](https://github.com/alibaba/loongcollector/pull/1218)

[详细变更记录](https://github.com/alibaba/loongcollector/blob/main/changes/v1.8.1.md)

### 下载

| 文件名 | 系统 | 架构 | SHA-256 校验值 |
| --- | --- | --- | --- |
| [ilogtail-1.8.1.linux-amd64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.8.1/ilogtail-1.8.1.linux-amd64.tar.gz) | Linux | x86-64 | b659e711b1960db995787b306c9d87c615345df562affdaa1a090dad7cb453f4 |
| [ilogtail-1.8.1.linux-arm64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.8.1/ilogtail-1.8.1.linux-arm64.tar.gz) | Linux | arm64  | a44ef5a4affcbff27dd551c57224c8e8447be37ad6c36292b63790673bba0b7c |

### Docker 镜像

拉取镜像：

``` bash
docker pull sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/ilogtail-community-edition/ilogtail:1.8.1
```

## 1.8.0

### 发布记录

GitHub 发布日期（UTC）：2023-10-11

新功能

* 重构 C++ 流水线，将处理阶段插件化 [#995](https://github.com/alibaba/loongcollector/pull/995)
* 多行切分新增 `continue` 和 `end` 模式，支持组合多种模式 [#978](https://github.com/alibaba/loongcollector/pull/978)
* 支持在读取超时后切分日志行 [#1067](https://github.com/alibaba/loongcollector/pull/1067)
* SLS 输出插件支持纳秒级日志时间 [#1097](https://github.com/alibaba/loongcollector/issues/1097)
* 新增全局主机路径黑名单 [#1073](https://github.com/alibaba/loongcollector/pull/1073)
* 新增 OpenTelemetry 指标解析插件 `processor_otel_metric` [#1130](https://github.com/alibaba/loongcollector/pull/1130)
* 通过环境变量创建采集配置时支持添加资源标签

优化

* 构建镜像中的 GCC 升级到 9.3.1 [#1108](https://github.com/alibaba/loongcollector/pull/1108)
* Kafka V2 输出插件支持为消息添加消息头 [#1065](https://github.com/alibaba/loongcollector/issues/1065)
* 缓存未构成完整行的日志，减少读取文件时的系统调用 [#1142](https://github.com/alibaba/loongcollector/pull/1142)
* 支持使用环境变量控制日志打印级别 [#959](https://github.com/alibaba/loongcollector/issues/959)
* 输出插件支持将数据展开为扁平结构 [#1112](https://github.com/alibaba/loongcollector/pull/1112)
* SkyWalking 插件支持采集 `db.connection_string` 标签 [#1131](https://github.com/alibaba/loongcollector/pull/1131)
* 统一 V1 指标模型的格式化方式 [#1060](https://github.com/alibaba/loongcollector/pull/1060)
* 校验网卡 IP，提高主机 IP 的识别准确性 [#1019](https://github.com/alibaba/loongcollector/pull/1019)

问题修复

* 修复挂载卷的 StatefulSet 迁移到其他节点时重复采集的问题 [#1081](https://github.com/alibaba/loongcollector/issues/1081)
* 修复 JSON 处理插件支持数组解析后引入的兼容性问题 [#1088](https://github.com/alibaba/loongcollector/issues/1088)
* 修复空文件复用 inode 后采集结果中的文件名错误的问题 [#1102](https://github.com/alibaba/loongcollector/issues/1102)
* 修复根据检查点重新打开文件导致容器无法退出的问题 [#1109](https://github.com/alibaba/loongcollector/pull/1109)
* 修复标准输出文件路径为符号链接时无法采集容器标准输出的问题 [#1037](https://github.com/alibaba/loongcollector/issues/1037)
* 修复飞天日志时间无法调整时区的问题 [#1123](https://github.com/alibaba/loongcollector/pull/1123)
* 修复 JSON 日志末尾没有换行符时可能解析错误的问题 [#1126](https://github.com/alibaba/loongcollector/issues/1126)
* 修复数据开头包含无效 JSON 时解析异常的问题 [#1161](https://github.com/alibaba/loongcollector/issues/1161)

[详细变更记录](https://github.com/alibaba/loongcollector/blob/main/changes/v1.8.0.md)

### 下载

| 文件名 | 系统 | 架构 | SHA-256 校验值 |
| --- | --- | --- | --- |
| [ilogtail-1.8.0.linux-amd64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.8.0/ilogtail-1.8.0.linux-amd64.tar.gz) | Linux | x86-64 | 90f60c372379311880d78a30609e76924f07d1fc8fdbcb944a78c01cc94de891 |
| [ilogtail-1.8.0.linux-arm64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.8.0/ilogtail-1.8.0.linux-arm64.tar.gz) | Linux | arm64  | 6737c2f59f4a462d98e46fe5dca8d471a6634531e2cd8a2feb4a6beaaff22d20 |

### Docker 镜像

拉取镜像：

``` bash
docker pull sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/ilogtail-community-edition/ilogtail:1.8.0
```

## 1.7.1

### 发布记录

GitHub 发布日期（UTC）：2023-08-21

新功能

* 新增命令输出采集插件 `input_command` [#925](https://github.com/alibaba/loongcollector/pull/925)
* 新增将日志转成 SLS 指标的插件 `processor_log_to_sls_metric` [#955](https://github.com/alibaba/loongcollector/pull/955)
* 新增 OpenTelemetry 链路解析插件 `processor_otel_trace` [#1028](https://github.com/alibaba/loongcollector/pull/1028)
* Elasticsearch 输出插件支持批量写入和动态索引 [#979](https://github.com/alibaba/loongcollector/pull/979)
* HTTP 服务输入插件支持接收原始文本 [#976](https://github.com/alibaba/loongcollector/issues/976)
* JSON 处理插件支持解析数组 [#972](https://github.com/alibaba/loongcollector/pull/972)

优化

* `service_prometheus` 支持在 Kubernetes 中扩缩容 [#932](https://github.com/alibaba/loongcollector/pull/932)
* containerd 容器采集支持自定义和自动发现根文件系统路径 [#985](https://github.com/alibaba/loongcollector/pull/985)
* 优化纳秒时间戳解析性能，并支持 Windows [#1026](https://github.com/alibaba/loongcollector/pull/1026)
* 避免文件连续 30 天未更新后重新写入时触发重复采集
* 新增 C++ 核心单元测试的持续集成流程 [#951](https://github.com/alibaba/loongcollector/pull/951)

问题修复

* 修复 `service_go_profile` 可能发生 panic 的问题 [#1036](https://github.com/alibaba/loongcollector/pull/1036)
* 修复使用 Zstandard 压缩时批量发送失败的问题 [#1006](https://github.com/alibaba/loongcollector/pull/1006)
* 修复 `service_otlp` 插件无法退出的问题
* 修复通过环境变量创建配置时 TTL 值非法与留空的处理方式不一致的问题 [#1045](https://github.com/alibaba/loongcollector/issues/1045)
* 修复仅收到容器删除事件时，文件描述符未释放导致容器无法退出的问题 [#986](https://github.com/alibaba/loongcollector/issues/986)
* 为 `metric_system_v2` 采集磁盘指标设置超时，防止阻塞其他指标的采集 [#933](https://github.com/alibaba/loongcollector/pull/933)
* 修复存在 `apsara_log_conf.json` 时未创建 `snapshot` 目录的问题 [#944](https://github.com/alibaba/loongcollector/issues/944)
* 修复 OTLP 输出插件发送的时间戳始终对应 1970-01-01 的问题 [#1031](https://github.com/alibaba/loongcollector/issues/1031)
* 修复配置更新后 ConfigServer 误发删除指令的问题 [#1023](https://github.com/alibaba/loongcollector/pull/1023)

[详细变更记录](https://github.com/alibaba/loongcollector/blob/main/changes/v1.7.1.md)

### 下载

| 文件名 | 系统 | 架构 | SHA-256 校验值 |
| --- | --- | --- | --- |
| [ilogtail-1.7.1.linux-amd64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.7.1/ilogtail-1.7.1.linux-amd64.tar.gz) | Linux | x86-64 | 13029900e0bdd4f6db858d97b31d30f1659145fc40bfceb97f7946f35c94c232 |
| [ilogtail-1.7.1.linux-arm64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.7.1/ilogtail-1.7.1.linux-arm64.tar.gz) | Linux | arm64  | fe5e2e2b69cb664ed0fc0578d1fdec95e94ab00711b547c7b90591f0a07853e1 |
| [ilogtail-1.7.1.windows-amd64.zip](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.7.1/ilogtail-1.7.1.windows-amd64.zip)   | Windows | x86-64 | 4da00cd50a883ecfa47f1affa86329ee131fb7a02d60d485d425d73cb185601d |

### Docker 镜像

拉取镜像：

``` bash
docker pull sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/ilogtail-community-edition/ilogtail:1.7.1
```

## 1.7.0

### 发布记录

GitHub 发布日期（UTC）：2023-07-03

新功能

* 写入 SLS 时支持纳秒级时间戳 [#952](https://github.com/alibaba/loongcollector/pull/952)

优化

* Go 版本升级到 1.19 [#936](https://github.com/alibaba/loongcollector/pull/936)
* 为 `metric_system_v2` 采集磁盘指标设置超时，防止阻塞其他指标的采集 [#933](https://github.com/alibaba/loongcollector/pull/933)
* 新增超长日志切分失败告警 [#915](https://github.com/alibaba/loongcollector/pull/915)

[详细变更记录](https://github.com/alibaba/loongcollector/blob/main/changes/v1.7.0.md)

### 下载

| 文件名 | 系统 | 架构 | SHA-256 校验值 |
| --- | --- | --- | --- |
| [ilogtail-1.7.0.linux-amd64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.7.0/ilogtail-1.7.0.linux-amd64.tar.gz) | Linux | x86-64 | d64061f9b5dc33e40f385c5514000157cc530c5b1f325afb3552267231334cd8 |
| [ilogtail-1.7.0.linux-arm64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.7.0/ilogtail-1.7.0.linux-arm64.tar.gz) | Linux | arm64  | 27f9a34df79869bffb1c1be639c3602f1bd021c068e97fc3e287ef9cbabb3834 |

### Docker 镜像

拉取镜像：

``` bash
docker pull sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/ilogtail-community-edition/ilogtail:1.7.0
```

## 1.6.0

### 发布记录

GitHub 发布日期（UTC）：2023-06-09

新功能

* 支持将 `service_otlp` 和 `service_http_server` 采集的 OpenTelemetry 指标转换为 SLS 指标并写入时序库
* 新增 InfluxDB 格式的 `DecodeV2` 解码方法 [#846](https://github.com/alibaba/loongcollector/pull/846)
* 纯 Go 模式支持从文件读取并将结果写入文件的测试
* `metric_meta_kubernetes` 支持采集 [Kruise](https://github.com/openkruise/kruise) 自定义资源的元数据 [#878](https://github.com/alibaba/loongcollector/pull/878)
* 新增 ConfigServer UI 使用说明，将浏览器传递请求体的接口从 GET 改为 POST [#894](https://github.com/alibaba/loongcollector/pull/894)
* `service_otlp` 支持 gzip 解压缩 [#875](https://github.com/alibaba/loongcollector/issues/875)
* 为 Prometheus 增加更多服务发现方式 [#890](https://github.com/alibaba/loongcollector/pull/890)

优化

* 改善 `flusher_pulsar` 和 `flusher_kafka_v2` 使用固定 Topic 时的性能 [#824](https://github.com/alibaba/loongcollector/pull/824)
* 将 Kafka 客户端 Sarama 升级到 1.38.1，并适配相关插件 [#600](https://github.com/alibaba/loongcollector/issues/600)
* 优化 Prometheus 协议解析，原版本测试报告的性能提升约为 20% [#866](https://github.com/alibaba/loongcollector/pull/866)
* 改进 `processor_desensitize` 的处理性能

问题修复

* 修复 `metric_system_v2` 在多分区场景下重复计算磁盘容量的问题 [#835](https://github.com/alibaba/loongcollector/pull/835)
* 修复读取已退出容器的环境变量并应用其采集配置的问题 [#825](https://github.com/alibaba/loongcollector/pull/825)
* 修复将日志转换为 JSON 时意外进行 HTML 转义的问题 [#857](https://github.com/alibaba/loongcollector/pull/857)
* 修复可能导致 ConfigServer 崩溃的多个问题
* 修复多份采集配置监控同一容器目录时，文件描述符未关闭导致容器无法退出的问题 [#872](https://github.com/alibaba/loongcollector/issues/872)
* 修复 `processor_gotime` 无法将目标时区设为 UTC 的问题 [#829](https://github.com/alibaba/loongcollector/issues/829)
* 修复多行正则加速模式下开头不匹配的日志行丢失的问题 [#902](https://github.com/alibaba/loongcollector/issues/902)
* 修复多行正则切分后行尾多出换行符的问题 [#896](https://github.com/alibaba/loongcollector/issues/896)
* 修复 `processor_string_replace` 正则表达式未匹配时字段丢失的问题

[详细变更记录](https://github.com/alibaba/loongcollector/blob/main/changes/v1.6.0.md)

### 下载

| 文件名 | 系统 | 架构 | SHA-256 校验值 |
| --- | --- | --- | --- |
| [ilogtail-1.6.0.linux-amd64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.6.0/ilogtail-1.6.0.linux-amd64.tar.gz) | Linux | x86-64 | 392766fc6b2f96df2da4bbd1ffcfc48e2027fc4613138236c7df72dde84d077f |
| [ilogtail-1.6.0.linux-arm64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.6.0/ilogtail-1.6.0.linux-arm64.tar.gz) | Linux | arm64  | 50993809b1b741aad4779be7cce3798adb12c1aa8b455538129c15607e186642 |
| [ilogtail-1.6.0.windows-amd64.zip](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.6.0/ilogtail-1.6.0.windows-amd64.zip)   | Windows | x86-64 | f0da617f09ed1db2cd41135a581fddff64c0572a708fba0ae1b1fc27540b817f |

### Docker 镜像

拉取镜像：

``` bash
docker pull sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/ilogtail-community-edition/ilogtail:1.6.0
```

## 1.5.0

### 发布记录

GitHub 发布日期（UTC）：2023-05-02

新功能

* 新增扩展插件机制 [#648](https://github.com/alibaba/loongcollector/pull/648)
* `flusher_http` 支持通过扩展插件自定义鉴权、过滤和熔断策略 [#648](https://github.com/alibaba/loongcollector/pull/648)
* 新增 Loki 输出插件 `flusher_loki` [#259](https://github.com/alibaba/loongcollector/issues/259)
* 新增字符串替换插件 `processor_string_replace` [#757](https://github.com/alibaba/loongcollector/pull/757)
* C++ 加速模式支持从文件读取标签并添加到数据中 [#812](https://github.com/alibaba/loongcollector/issues/812)
* 新增 SLS 数据服务地址的切换策略 [#802](https://github.com/alibaba/loongcollector/issues/802)
* 支持通过网络代理获取配置和发送数据 [#806](https://github.com/alibaba/loongcollector/issues/806)
* 新增 Windows 构建脚本，支持 x86 和 x86-64 架构 [#327](https://github.com/alibaba/loongcollector/issues/327)
* 支持通过拉取 Go pprof 数据进行性能剖析 [#730](https://github.com/alibaba/loongcollector/issues/730)
* V2 流水线支持 OTLP 日志模型 [#779](https://github.com/alibaba/loongcollector/issues/779)

优化

* 默认启用 `enable_env_ref_in_config`，支持在配置中引用环境变量 [#746](https://github.com/alibaba/loongcollector/pull/746)
* 优化 `processor_split_key_value` 性能，支持解析带引号的值 [#762](https://github.com/alibaba/loongcollector/issues/762)

问题修复

* 修复 `flusher_kafka_v2` 和 `flusher_pulsar` 中 `TagFieldsRename` 无法重命名部分标签的问题 [#744](https://github.com/alibaba/loongcollector/issues/744)
* 修复创建查询模式的 Logstore 时无法自动创建索引的问题 [#798](https://github.com/alibaba/loongcollector/issues/798)
* 修复 `processor_filter_key` 指定多个键时误过滤已匹配日志的问题 [#816](https://github.com/alibaba/loongcollector/issues/816)

[详细变更记录](https://github.com/alibaba/loongcollector/blob/main/changes/v1.5.0.md)

### 下载

| 文件名 | 系统 | 架构 | SHA-256 校验值 |
| --- | --- | --- | --- |
| [ilogtail-1.5.0.linux-amd64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.5.0/ilogtail-1.5.0.linux-amd64.tar.gz) | Linux | x86-64 | ccb7e637bc7edc4e9fe22ab3ac79cedee63d80678711e0efc77122387ec73882 |
| [ilogtail-1.5.0.linux-arm64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.5.0/ilogtail-1.5.0.linux-arm64.tar.gz) | Linux | arm64  | f1d7940e08ee51f2c66d963d91c16903658ab1e0fc856002351248c94d0e6b0a |
| [ilogtail-1.5.0.windows-amd64.zip](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.5.0/ilogtail-1.5.0.windows-amd64.zip)   | Windows | x86-64 | 7b3ccbfcca18e1ffeb2e5db06b32fbcac3e8b7ecf8113a7006891bbe3c1a5a84 |

### Docker 镜像

拉取镜像：

``` bash
docker pull sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/ilogtail-community-edition/ilogtail:1.5.0
```

## 1.4.0

### 发布记录

GitHub 发布日期（UTC）：2023-03-22

新功能

* 新增 Pulsar 输出插件 `flusher_pulsar` [#540](https://github.com/alibaba/loongcollector/issues/540)
* 新增 ClickHouse 输出插件 `flusher_clickhouse` [#112](https://github.com/alibaba/loongcollector/issues/112)
* 新增 Elasticsearch 输出插件 `flusher_elasticsearch` [#202](https://github.com/alibaba/loongcollector/issues/202)
* 新增 OpenTelemetry 输入插件 `service_otlp` [#637](https://github.com/alibaba/loongcollector/issues/637)
* 支持使用 `plugins.yml` 裁剪插件，使用 `external_plugins.yml` 引入外部插件库 [#625](https://github.com/alibaba/loongcollector/issues/625)
* 新增云主机实例元数据处理插件 `processor_cloud_meta` [#692](https://github.com/alibaba/loongcollector/pull/692)
* OpenTelemetry 输出插件更名为 `flusher_otlp`，新增指标和链路支持 [#646](https://github.com/alibaba/loongcollector/pull/646)
* HTTP 输入服务支持 Pyroscope 协议 [#653](https://github.com/alibaba/loongcollector/issues/653)

优化

* Kafka V2 输出插件支持 TLS 和 Kerberos 认证 [#601](https://github.com/alibaba/loongcollector/issues/601)
* HTTP 输出插件支持动态请求头 [#643](https://github.com/alibaba/loongcollector/pull/643)
* 通过环境变量配置 SLS 时支持设置冷存储等 Logstore 参数 [#687](https://github.com/alibaba/loongcollector/issues/687)

问题修复

* 修复使用系统时间或日志时间解析失败时仍调整时区的问题 [#550](https://github.com/alibaba/loongcollector/issues/550)
* 修复 inode 复用导致重复采集或文件名错乱的问题 [#597](https://github.com/alibaba/loongcollector/issues/597)
* Prometheus 输入插件支持 Prometheus 2.x 的序列失效标记 [#684](https://github.com/alibaba/loongcollector/pull/684)
* 修复 Grok 插件解析中文时可能卡住的问题 [1.4.0 变更记录](https://github.com/alibaba/loongcollector/blob/main/changes/v1.4.0.md)
* 修复 1.2.1 引入的容器发现内存占用过高的问题 [#661](https://github.com/alibaba/loongcollector/issues/661)

[详细变更记录](https://github.com/alibaba/loongcollector/blob/main/changes/v1.4.0.md)

### 下载

| 文件名 | 系统 | 架构 | SHA-256 校验值 |
| --- | --- | --- | --- |
| [ilogtail-1.4.0.linux-amd64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.4.0/ilogtail-1.4.0.linux-amd64.tar.gz) | Linux | x86-64 | d48fc6e8c76f117651487a33648ab6de0e2d8dd24ae399d9a7f534b81d639a61 |
| `ilogtail-1.4.0.linux-arm64.tar.gz` | Linux | ARM64 | 该下载地址实际提供 x86-64 程序，不能作为 ARM64 安装包使用。请从[当前发布记录](release-notes.md)选择 ARM64 版本。 |

### Docker 镜像

拉取镜像：

```bash
docker pull sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/ilogtail-community-edition/ilogtail:1.4.0
```

## 1.3.1

### 发布记录

GitHub 发布日期（UTC）：2022-12-14

新功能

优化

问题修复

* 修复获取 IP 失败时可能崩溃的问题 [#576](https://github.com/alibaba/loongcollector/issues/576)
* 修复 ARM 版本无法在 Ubuntu 20.04 上运行的问题 [#570](https://github.com/alibaba/loongcollector/issues/570)

[详细变更记录](https://github.com/alibaba/loongcollector/blob/main/changes/v1.3.1.md)

### 下载

| 文件名 | 系统 | 架构 | SHA-256 校验值 |
| --- | --- | --- | --- |
| [ilogtail-1.3.1.linux-amd64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.3.1/ilogtail-1.3.1.linux-amd64.tar.gz) | Linux | x86-64 | d74e2e8683fa9c01fcaa155e65953936c18611bcd068bcbeced84a1d7f170bd1 |
| [ilogtail-1.3.1.linux-arm64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.3.1/ilogtail-1.3.1.linux-arm64.tar.gz) | Linux | arm64  | d9a72b2ed836438b9d103d939d11cf1b0a73814e6bb3d0349dc0b6728b981eaf |

### Docker 镜像

拉取镜像：

```bash
docker pull sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/ilogtail-community-edition/ilogtail:1.3.1
```

## 1.3.0

### 发布记录

GitHub 发布日期（UTC）：2022-12-02

新功能

* 新增支持自定义输出格式的 Kafka 输出插件 [#218](https://github.com/alibaba/loongcollector/issues/218)
* 支持通过 gRPC 输出 OpenTelemetry 日志 [#418](https://github.com/alibaba/loongcollector/pull/418)
* 支持通过 HTTP 接收 OpenTelemetry 日志 [#421](https://github.com/alibaba/loongcollector/issues/421)
* 新增脱敏插件 `processor_desensitize`
* 写入 SLS 时支持 Zstandard 压缩 [#526](https://github.com/alibaba/loongcollector/issues/526)

优化

* 减小发布包中可执行文件的体积 [#433](https://github.com/alibaba/loongcollector/pull/433)
* 通过环境变量创建 SLS 资源时支持 HTTPS [#505](https://github.com/alibaba/loongcollector/pull/505)
* 创建 SLS Logstore 时可选择查询模式 [#502](https://github.com/alibaba/loongcollector/pull/502)
* 使用插件处理日志时支持输出日志在文件中的偏移量 [#395](https://github.com/alibaba/loongcollector/issues/395)
* 采集容器标准输出时默认保持上下文连续 [#522](https://github.com/alibaba/loongcollector/pull/522)
* 降低接入 Prometheus 数据时的内存开销 [#524](https://github.com/alibaba/loongcollector/pull/524)

问题修复

* 修复 Docker 环境下可能的文件描述符泄漏和事件遗漏问题 [#529](https://github.com/alibaba/loongcollector/issues/529)
* 修复更新配置时文件句柄泄漏的问题 [#420](https://github.com/alibaba/loongcollector/issues/420)
* 修复某些主机名导致 IP 解析错误的问题 [#517](https://github.com/alibaba/loongcollector/pull/517)
* 修复多份配置的路径存在父子目录关系时重复采集的问题 [#533](https://github.com/alibaba/loongcollector/issues/533)

[详细变更记录](https://github.com/alibaba/loongcollector/blob/main/changes/v1.3.0.md)

### 下载

| 文件名 | 系统 | 架构 | SHA-256 校验值 |
| --- | --- | --- | --- |
| [ilogtail-1.3.0.linux-amd64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.3.0/ilogtail-1.3.0.linux-amd64.tar.gz) | Linux | x86-64 | 5ef5672a226089aa98dfb71dc48b01254b9b77c714466ecc1b6c4d9c0df60a50 |
| [ilogtail-1.3.0.linux-arm64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.3.0/ilogtail-1.3.0.linux-arm64.tar.gz) | Linux | arm64  | 73d33d4cac90543ea5c2481928e090955643c6dc6839535f53bfa54b6101704d |

### Docker 镜像

拉取镜像：

```bash
docker pull sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/ilogtail-community-edition/ilogtail:1.3.0
```

## 1.2.1

### 发布记录

GitHub 发布日期（UTC）：2022-10-13

新功能

* 新增 PostgreSQL 采集插件
* 新增 SQL Server 采集插件
* 新增 Grok 处理插件
* 支持采集 JMX 性能指标
* 新增日志上下文聚合插件，支持在处理后浏览上下文和提取日志主题

优化

* 支持采集启动后很快退出的容器的标准输出
* 缩短已退出容器的文件句柄释放时间

问题修复

* 修复飞天日志中微秒时间戳的时区处理问题

[详细变更记录](https://github.com/alibaba/loongcollector/blob/main/changes/v1.2.1.md)

### 下载

| 文件名 | 系统 | 架构 | SHA-256 校验值 |
| --- | --- | --- | --- |
| [ilogtail-1.2.1.linux-amd64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.2.1/ilogtail-1.2.1.linux-amd64.tar.gz) | Linux | x86-64 | 8a5925f1bc265fd5f55614fcb7cebd571507c2c640814c308f62c498b021fe8f |
| [ilogtail-1.2.1.linux-arm64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.2.1/ilogtail-1.2.1.linux-arm64.tar.gz) | Linux | arm64  | 04be03f03eb722a3c9ba1b45b32c9be8c92cecabbe32bdc4672d229189e80c2f |

### Docker 镜像

拉取镜像：

```bash
docker pull sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/ilogtail-community-edition/ilogtail:1.2.1
```

## 1.1.1

### 发布记录

GitHub 发布日期（UTC）：2022-08-22

新功能

* 新增 Logtail CSV 处理插件
* 支持使用 eBPF 分析四层和七层网络流量，覆盖 HTTP、MySQL、PostgreSQL、Redis 和 DNS 协议

[详细变更记录](https://github.com/alibaba/loongcollector/blob/main/changes/v1.1.1.md)

### 下载

| 文件名 | 系统 | 架构 | SHA-256 校验值 |
| --- | --- | --- | --- |
| [ilogtail-1.1.1.linux-amd64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.1.1/ilogtail-1.1.1.linux-amd64.tar.gz) | Linux | x86-64 | 2330692006d151f4b83e4b8be0bfa6b68dc8d9a574c276c1beb6637c4a2939ec |

### Docker 镜像

拉取镜像：

```bash
docker pull sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/ilogtail-community-edition/ilogtail:1.1.1
```

## 1.1.0

### 发布记录

GitHub 发布日期（UTC）：2022-07-14

新功能

* 开源 C++ 核心模块代码
* `netping` 插件支持 HTTP 探测和 DNS 解析耗时统计

[详细变更记录](https://github.com/alibaba/loongcollector/blob/main/changes/v1.1.0.md)

### 下载

| 文件名 | 系统 | 架构 | SHA-256 校验值 |
| --- | --- | --- | --- |
| [ilogtail-1.1.0.linux-amd64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/1.1.0/ilogtail-1.1.0.linux-amd64.tar.gz) | Linux | x86-64 | 2f4eadd92debe17aded998d09b6631db595f5f5aec9c8ed6001270b1932cad7d |

### Docker 镜像

> `1.1.0` 镜像缺少必要的环境变量，不支持容器内文件采集和检查点。复现此版本的部署时，请使用修复镜像 `1.1.0-k8s-patch`。

拉取镜像：

```bash
docker pull sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/ilogtail-community-edition/ilogtail:1.1.0-k8s-patch
```
