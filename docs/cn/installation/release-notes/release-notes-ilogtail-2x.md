# iLogtail 2.x 发布记录

本页保留历史版本的变更和配置说明。新部署请参考[当前版本](release-notes.md)和[快速开始](../quick-start.md)。

该系列后续版本见 [v2.0.4](https://github.com/alibaba/loongcollector/releases/tag/v2.0.4) 和 [v2.0.7](https://github.com/alibaba/loongcollector/releases/tag/v2.0.7)。

## 2.0.0

### 发布记录

GitHub 发布日期（UTC）：2024-01-12

iLogtail 2.0 更新了采集架构，与 1.x 的配置存在兼容性差异。升级说明见 [#1294](https://github.com/alibaba/loongcollector/discussions/1294)

2.0 引入新采集配置，支持多个 C++ 原生插件串联，以及 C++ 原生插件与 Go 插件组合，并引入 [SLS Processing Language (SPL)](https://help.aliyun.com/zh/sls/user-guide/spl-overview) 进行端上数据处理。

新功能

* 支持 V2 采集配置 [#1185](https://github.com/alibaba/loongcollector/pull/1185)
* 支持使用 SPL 语句处理数据 [#1278](https://github.com/alibaba/loongcollector/pull/1278)
* 新增原生输入和输出插件接口，支持全原生流水线 [#1184](https://github.com/alibaba/loongcollector/pull/1184)
* 使用 Go 插件时，标签默认保存在日志元数据中。将 `UsingOldContentTag` 设为 `true` 可沿用将标签写入日志内容的行为 [#1169](https://github.com/alibaba/loongcollector/pull/1169)
* 输出支持 JSON Lines 协议 [#1265](https://github.com/alibaba/loongcollector/pull/1265)
* 使用环境变量创建采集配置时，改用 2.0 配置管理接口 [#1282](https://github.com/alibaba/loongcollector/pull/1282)

优化

* `flusher_http` 新增队列缓冲和异步拦截选项 [#1203](https://github.com/alibaba/loongcollector/pull/1203)
* Go 性能剖析插件使用本机的实际 IP 地址上报数据 [#1281](https://github.com/alibaba/loongcollector/pull/1281)
* 改进 VS Code 开发环境 [#1219](https://github.com/alibaba/loongcollector/pull/1219)
* Kafka 输出插件新增 `MaxOpenRequests` 选项 [#1224](https://github.com/alibaba/loongcollector/pull/1224)
* 插件自监控指标支持标签 [#1240](https://github.com/alibaba/loongcollector/pull/1240)
* Loki 输出插件支持仅发送日志内容 [#1256](https://github.com/alibaba/loongcollector/pull/1256)

问题修复

* 修复 Kubernetes Pod 使用主机网络时容器 IP 偶尔为空的问题 [#1280](https://github.com/alibaba/loongcollector/pull/1280)
* 修复 libcurl 未设置 `CURLOPT_NOSIGNAL` 偶发崩溃的问题 [#1283](https://github.com/alibaba/loongcollector/pull/1283)
* 修复原生分隔符解析插件解析行首有空格的日志时字段错乱的问题 [#1289](https://github.com/alibaba/loongcollector/pull/1289)
* 修复原生插件丢弃超时日志时区处理错误的问题 [#1293](https://github.com/alibaba/loongcollector/pull/1293)
* 修复原生 JSON 解析器处理带 `content` 键的对象时错误保留原始 `content` 字段的问题 [#1296](https://github.com/alibaba/loongcollector/pull/1296)
* 修复原生分隔符解析插件的内存泄漏 [#1300](https://github.com/alibaba/loongcollector/pull/1300)
* 修复因检查点转储早于目录注册导致的日志重复问题 [#1291](https://github.com/alibaba/loongcollector/pull/1291)
* 修复飞天日志解析器无法识别带逗号的时间戳的问题 [#1285](https://github.com/alibaba/loongcollector/pull/1285)
* 如果原生解析失败并选择保留原始日志，原始日志仅保留在 `__raw_log__` 中，避免与 `content` 字段重复 [#1304](https://github.com/alibaba/loongcollector/pull/1304)
* 修复多线程下原生飞天日志解析插件的解析错误 [#1305](https://github.com/alibaba/loongcollector/pull/1305)

[详细变更记录](https://github.com/alibaba/loongcollector/blob/main/changes/v2.0.0.md)

### 下载

| 文件名 | 系统 | 架构 | SHA-256 校验值 |
| --- | --- | --- | --- |
| [ilogtail-2.0.0.linux-amd64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/2.0.0/ilogtail-2.0.0.linux-amd64.tar.gz) | Linux | x86-64 | 0bcd191bc82f1e33d0d4a032ff2c9ea9e75de1dee04f11418107dde9d05b4185 |
| [ilogtail-2.0.0.linux-arm64.tar.gz](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/2.0.0/ilogtail-2.0.0.linux-arm64.tar.gz) | Linux | arm64  | fc825b4879fd1c00bcba94ed19a4484555ced1f9b778f78786bc3e2bfc9ebad8 |

### Docker 镜像

拉取镜像：

``` bash
docker pull sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/ilogtail-community-edition/ilogtail:2.0.0
```

## 1.x 版本

[iLogtail 1.x 发布记录](release-notes-ilogtail-1x.md)
