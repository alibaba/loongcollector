# ClickHouse

## 简介

`flusher_clickhouse` 通过 ClickHouse 原生 TCP 接口异步写入数据。请使用 ClickHouse 22.3 或以上版本。插件创建的是一张缓冲表和一张 [Null 表](https://clickhouse.com/docs/engines/table-engines/special/null)。**默认情况下，缓冲区刷入 Null 表后不会保留数据。** 如需持久化，请在发送数据前配置物化视图和存储表，见下文样例。

[当前插件](https://github.com/alibaba/loongcollector/blob/main/plugins/flusher/clickhouse/authentication.go)在启用证书校验时没有把 TLS 配置传给驱动。单独设置 `Authentication.TLS.Enabled: true` 不能保证连接已加密。请勿关闭证书校验。以下示例仅用于隔离的本机测试。如果部署要求经过身份验证的 TLS 连接，请先确认所用版本已解决此限制。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | 日志记录 | 日志记录 |

## 版本

[Alpha](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.4.0 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 说明 |
| --- | --- | --- | --- |
| Type | string | 是 | 固定为 `flusher_clickhouse`。 |
| Addresses | []string | 是 | 原生 TCP 地址列表，每项为 `主机:端口`。本地默认端口通常为 9000。 |
| Convert | object | 否 | 数据转换协议和编码配置。 |
| Convert.Protocol | string | 否 | 每条事件生成一条记录。可使用 `custom_single`（默认）或 `custom_single_flatten`。 |
| Convert.Encoding | string | 否 | 使用默认的 `json`，不要设置为空字符串。 |
| Convert.TagFieldsRename | map[string]string | 否 | 映射组标签名，例如 `__hostname__: hostname`。 |
| Convert.ProtocolFieldsRename | map[string]string | 否 | 重命名 `custom_single` 的 `contents`、`tags` 和 `time` 字段。 |
| Authentication | object | 是 | ClickHouse 连接配置。 |
| Authentication.PlainText | object | 是 | 数据库和账号配置。 |
| Authentication.PlainText.Username | string | 否 | 连接用户名，建议使用专用账号。 |
| Authentication.PlainText.Password | string | 条件必填 | 指定非空用户名时必须提供非空密码。使用字符串，避免 YAML 将纯数字解析为数值。 |
| Authentication.PlainText.Database | string | 是 | 已存在的数据库名称。 |
| Authentication.TLS.Enabled | bool | 否 | 默认 `false`。请先阅读本页的 TLS 限制。 |
| Authentication.TLS.InsecureSkipVerify | bool | 否 | 跳过证书校验，默认 `false`，请勿开启。 |
| Authentication.TLS.CAFile | string | 否 | 受信任的 CA 证书文件路径。 |
| Authentication.TLS.CertFile | string | 否 | 客户端证书文件路径，需与私钥配套。 |
| Authentication.TLS.KeyFile | string | 否 | 客户端私钥文件路径。 |
| Authentication.TLS.MinVersion | string | 否 | 配置的最低 TLS 版本，默认 `"1.2"`。 |
| Authentication.TLS.MaxVersion | string | 否 | 配置的最高 TLS 版本，默认使用 Go TLS 库支持的最高版本。 |
| Cluster | string | 否 | 指定集群名称时，建表语句使用 `ON CLUSTER`。默认只在连接的节点建表。 |
| Table | string | 是 | 表名中的自定义部分。填写 `demo` 时，插件建表 `ilogtail_demo` 和 `ilogtail_demo_buffer`，向后者写入。 |
| MaxExecutionTime | int | 否 | 服务端 `max_execution_time`，默认 60 秒。 |
| DialTimeout | int64 | 否 | 驱动的连接超时时间，默认 10000000000 纳秒（10 秒）。 |
| MaxOpenConns | int | 否 | 最大打开连接数，默认 5。 |
| BlockBufferSize | uint8 | 否 | 客户端缓存的数据块数量，默认 10。 |
| MaxIdleConns | int | 否 | 最大空闲连接数，默认 5。 |
| ConnMaxLifetime | int64 | 否 | 连接最长使用时间，默认 600000000000 纳秒（10 分钟）。 |
| BufferNumLayers | int | 否 | 独立缓冲区的数量，默认 16。 |
| BufferMinTime | int | 否 | 最短缓冲时间，默认 10 秒。 |
| BufferMaxTime | int | 否 | 最长缓冲时间，默认 100 秒。 |
| BufferMinRows | int | 否 | 最小行数阈值，默认 10000。 |
| BufferMaxRows | int | 否 | 最大行数阈值，默认 1000000。 |
| BufferMinBytes | int | 否 | 最小字节数阈值，默认 10000000。 |
| BufferMaxBytes | int | 否 | 最大字节数阈值，默认 100000000。 |
| Compression | string | 否 | 压缩方式，默认 `lz4`。支持 `none`、`gzip`、`deflate`、`lz4`、`br` 和 `zstd`。 |

[Buffer 引擎](https://clickhouse.com/docs/engines/table-engines/special/buffer)在所有最小阈值都满足或任一最大阈值被触发时刷新。插件用 `CREATE TABLE IF NOT EXISTS` 建表。修改缓冲参数不会重建已有表，请用 `SHOW CREATE TABLE` 核对实际设置。

## 样例

在隔离测试环境中准备一个新的 `lc_docs` 数据库。下例使用 `lc_writer` 账号，需具备该库的建表和写入权限。请在启动 LoongCollector 前为其进程设置非空的 `CLICKHOUSE_PASSWORD` 环境变量，限制配置和日志的访问权限。

1. 先用有权限的账号创建接收表和物化视图。`ilogtail_demo` 接收缓冲表刷出的数据，视图将记录转存到使用 MergeTree 引擎的 `docs_events` 表。先建立视图可以避免丢失第一批数据。

   ```sql
   CREATE DATABASE lc_docs;
   CREATE TABLE lc_docs.ilogtail_demo
     (_timestamp Int64, _log String) ENGINE = Null;
   CREATE TABLE lc_docs.docs_events
     (_timestamp Int64, _log String) ENGINE = MergeTree ORDER BY _timestamp;
   CREATE MATERIALIZED VIEW lc_docs.docs_events_mv
     TO lc_docs.docs_events AS
     SELECT _timestamp, _log FROM lc_docs.ilogtail_demo;
   ```

2. 创建 `/home/test-log` 目录和空文件 `app.log`，确保采集器有读取权限。加载以下采集配置。为了缩短测试等待时间，示例将缓冲时间上限设为 5 秒。

   ```yaml
   enable: true
   inputs:
     - Type: input_file
       FilePaths:
         - /home/test-log/app.log
   flushers:
     - Type: flusher_clickhouse
       Addresses: ["127.0.0.1:9000"]
       Authentication:
         PlainText:
           Database: lc_docs
           Username: lc_writer
           Password: "${CLICKHOUSE_PASSWORD}"
       Table: demo
       DialTimeout: 10000000000
       ConnMaxLifetime: 600000000000
       BufferMinTime: 1
       BufferMaxTime: 5
   ```

3. 向文件追加一行可识别的日志。

   ```bash
   printf '%s\n' 'clickhouse-docs-check' >> /home/test-log/app.log
   ```

4. 等待采集和异步写入完成，再检查缓冲表定义和持久化结果。

   ```sql
   SHOW CREATE TABLE lc_docs.ilogtail_demo_buffer;
   SELECT _timestamp, _log
   FROM lc_docs.docs_events
   WHERE position(_log, 'clickhouse-docs-check') > 0;
   ```

`_timestamp` 是插件发送时的 Unix 秒时间戳，`_log` 是转换后的 JSON 字符串。应能在 `_log` 中找到测试标记。直接查询 `ilogtail_demo` 得到空结果是 Null 引擎的预期行为。插件异步提交，不等待服务端完成写入。请同时核对采集器的发送告警和数据库中的实际记录。
