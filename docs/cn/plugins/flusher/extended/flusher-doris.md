# Doris

## 简介

`flusher_doris` 通过 Stream Load 将处理后的事件写入 Apache Doris。插件支持并发发送、Group Commit 和进度统计。

源代码：[flusher_doris.go](https://github.com/alibaba/loongcollector/blob/main/plugins/flusher/doris/flusher_doris.go)

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | 日志记录 | 日志记录 |

## 版本

[Alpha](../../stability-level.md)

## 版本说明

* 推荐版本：LoongCollector v3.2.6 及以上
* **Apache Doris**：v2.0 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 说明 |
| --- | --- | --- | --- |
| Type | string | 是 | 固定为 `flusher_doris`。 |
| Addresses | []string | 是 | Doris FE 地址列表，格式为 `http://主机:端口`，至少提供一个地址。采集器还需要能访问 FE 重定向到的 BE 地址。 |
| Database | string | 是 | 已存在的目标数据库名。请在插件顶层设置，`Authentication.PlainText.Database` 不生效。 |
| Table | string | 是 | 已存在的目标表名。 |
| Authentication | object | 是 | 连接认证配置。 |
| Authentication.PlainText | object | 是 | HTTP 基本认证配置。 |
| Authentication.PlainText.Username | string | 是 | 非空用户名。使用仅有目标表写入权限的专用账号。 |
| Authentication.PlainText.Password | string | 否 | 账号密码，默认为空。请使用非空密码并通过环境变量传入。 |
| Convert | object | 否 | 事件转换配置。默认将每条事件编码为一个 JSON 对象。 |
| Convert.Protocol | string | 否 | 默认 `custom_single`。使用 `custom_single_flatten` 可将日志内容与标签展开到顶层，需调整表结构并避免重名。 |
| Convert.Encoding | string | 否 | 使用默认的 `json`，与 Stream Load 使用的逐行 JSON 格式一致。 |
| Convert.TagFieldsRename | map[string]string | 否 | 映射组标签名。 |
| Convert.ProtocolFieldsRename | map[string]string | 否 | 重命名 `custom_single` 中的 `contents`、`tags` 和 `time` 字段。 |
| LoadProperties | map[string]string | 否 | 额外的 Stream Load 请求头，例如 `strict_mode`、`max_filter_ratio` 和 `timeout`。值均为字符串。 |
| LogProgressInterval | int | 否 | 进度日志的输出间隔，单位为秒，默认 `10`。设为 `0` 可关闭进度统计日志。 |
| GroupCommit | string | 否 | `off`（默认，关闭）、`sync`（等待组提交）或 `async`（异步提交，响应时数据可能尚不可见）。使用前请确认目标 Doris 版本和表支持此模式。 |
| Concurrency | int | 否 | 发送工作协程数。默认 `1`，同步发送。大于 `1` 时，插件将任务放入队列，由多个工作协程并发处理。 |
| QueueCapacity | int | 否 | 并发模式下的待发送任务数上限，默认 `1024`。队列满时阻塞。每个任务可包含多组事件。 |

**连接限制**：当前版本依赖的 [Doris Go SDK](https://github.com/apache/doris/blob/ff9100777811/sdk/go-doris-sdk/pkg/load/loader/request_builder.go) 提取主机和端口后通过 HTTP 构造首次写入请求。即使地址以 `https://` 开头，也不能保证凭证和数据被加密。插件创建该客户端时未应用 `Authentication.TLS`。以下示例仅用于隔离的本机测试，请使用临时账号和合成数据，并限制配置及日志的访问权限。

**发送结果**：并发模式下，任务入队后插件即可返回。后续写入失败会记录告警，队列阻塞不能保证数据零丢失。`GroupCommit` 控制 Doris 端的提交行为，独立于插件的 `Concurrency`。根据可接受的延迟、内存开销和失败处理要求选择配置，并核对目标表中的行数。

## 样例

### 基础配置

在隔离环境中以有建表权限的账号准备测试表。此处采用单副本设置，仅供单节点测试。默认协议将 Unix 秒时间戳写入 `time`，日志字段和组标签分别写入 `contents` 和 `tags`。

```sql
CREATE DATABASE example_db;
CREATE TABLE example_db.example_table (
  `time` BIGINT,
  contents JSON,
  tags JSON
) ENGINE=OLAP
DUPLICATE KEY(`time`)
DISTRIBUTED BY HASH(`time`) BUCKETS 1
PROPERTIES ("replication_num" = "1");
```

创建可写入该表的 `lc_writer` 账号，在启动采集器前为其进程设置 `DORIS_PASSWORD`。预先创建 `/home/test-log/app.log` 并确保采集器可读。下列四份配置每次加载一份。

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/app.log
flushers:
  - Type: flusher_doris
    Addresses:
      - http://127.0.0.1:8030
    Database: example_db
    Table: example_table
    Authentication:
      PlainText:
        Username: lc_writer
        Password: "${DORIS_PASSWORD}"
```

加载配置后，每次追加一条带有独立标记的记录。

```bash
printf '%s\n' 'doris-docs-check' >> /home/test-log/app.log
```

等待采集和提交完成，再查询最近的记录。检查 `contents` 中的 `content` 是否与输入一致。

```sql
SELECT `time`, contents, tags
FROM example_db.example_table
ORDER BY `time` DESC LIMIT 10;
```

### 配合 Aggregator 攒批

通过 `aggregator_base` 将多条事件组成一组发送。配置中的数量是上限，到达刷新时间时也可以发送较小的批次。

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/app.log
aggregators:
  - Type: aggregator_base
    MaxLogCount: 1000
    MaxLogGroupCount: 4
flushers:
  - Type: flusher_doris
    Addresses:
      - http://127.0.0.1:8030
    Database: example_db
    Table: example_table
    Authentication:
      PlainText:
        Username: lc_writer
        Password: "${DORIS_PASSWORD}"
```

### 高性能并发配置

下面用两个工作协程演示并发写入。先用基础配置确认可以写入，再逐步调整并发数和队列长度，比较端到端延迟、吞吐量、采集器内存和发送告警。需要调用方等待写入结果时，请使用同步发送。

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/app.log
aggregators:
  - Type: aggregator_base
    MaxLogCount: 1000
    MaxLogGroupCount: 4
flushers:
  - Type: flusher_doris
    Addresses:
      - http://127.0.0.1:8030
    Database: example_db
    Table: example_table
    Authentication:
      PlainText:
        Username: lc_writer
        Password: "${DORIS_PASSWORD}"
    Concurrency: 2
    QueueCapacity: 16
    GroupCommit: async
    LogProgressInterval: 5
```

### 自定义 Stream Load 属性

使用字符串设置 [Stream Load](https://doris.apache.org/docs/3.x/data-operate/import/import-way/stream-load-manual/) 请求头。下例开启严格模式，将允许的过滤比例设为零。核对导入结果时，请同时检查采集器日志和 Doris 的错误信息。

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/app.log
flushers:
  - Type: flusher_doris
    Addresses:
      - http://127.0.0.1:8030
    Database: example_db
    Table: example_table
    Authentication:
      PlainText:
        Username: lc_writer
        Password: "${DORIS_PASSWORD}"
    LoadProperties:
      strict_mode: "true"
      max_filter_ratio: "0"
      timeout: "60"
```
