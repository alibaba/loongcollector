# IoTDB

## 简介

`flusher_iotdb` 插件用于将采集到的 Metric 数据写入 Apache IoTDB 2.x 的 Table 模型。使用前需要在 IoTDB 中创建目标数据库和数据表。

源代码：[flusher_iotdb.go](https://github.com/alibaba/loongcollector/blob/main/plugins/flusher/iotdb/flusher_iotdb.go)

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| — | ✓ | — |

## 版本

[Alpha](../../stability-level.md)

## 版本说明

* 推荐版本：【待发布】
* **Apache IoTDB**：2.0 及以上

## 前置条件

插件启动时会读取目标表的结构，因此需要提前创建数据库和数据表。例如：

```sql
CREATE DATABASE IF NOT EXISTS observability;
USE observability;
CREATE TABLE metrics (
  metric STRING TAG,
  service STRING TAG,
  value DOUBLE FIELD,
  index DOUBLE FIELD,
  temperature DOUBLE FIELD,
  healthy BOOLEAN FIELD,
  status STRING FIELD
);
```

IoTDB Table 模型的时间列由 IoTDB 隐式提供，不需要在 `CREATE TABLE` 中声明。

## 配置参数

| 参数                  | 类型       | 是否必选 | 说明                                                                                       |
|---------------------|----------|------|------------------------------------------------------------------------------------------|
| Type                | string   | 是    | 插件类型，固定为 `flusher_iotdb`                                                                    |
| Addresses           | String数组 | 是    | IoTDB RPC 地址列表，格式为 `host:port`，例如 `127.0.0.1:6667`；配置多个地址时使用集群会话                     |
| Username            | string   | 是    | IoTDB 用户名                                                                                |
| Password            | string   | 否    | IoTDB 密码，默认为空                                                                           |
| Database            | string   | 是    | 目标数据库名称，仅支持字母、数字和下划线，且不能以数字开头                                                          |
| Table               | string   | 是    | 目标表名称，仅支持字母、数字和下划线，且不能以数字开头                                                              |
| MetricNameColumn    | string   | 否    | 用于写入 Metric 名称的 TAG 列名，默认为空；配置后该列必须是目标表的 TAG 列                                             |
| ValueColumn         | string   | 否    | 单值 Metric 写入的数值 FIELD 列名，默认 `value`；该列的类型需为 `DOUBLE`、`FLOAT`、`INT32` 或 `INT64`                |
| BatchSize           | int      | 否    | 单个 Tablet 写入的最大行数，默认 `1024`                                                                |
| ConnectTimeoutMs    | int      | 否    | 建立连接的超时时间，单位为毫秒，默认 `10000`                                                                    |
| TLS.Enabled         | bool     | 否    | 是否启用 TLS，默认 `false`                                                                      |
| TLS.CAFile          | string   | 否    | CA 证书文件路径                                                                               |
| TLS.CertFile        | string   | 否    | 客户端证书文件路径，与 `TLS.KeyFile` 需同时配置                                                          |
| TLS.KeyFile         | string   | 否    | 客户端私钥文件路径                                                                               |
| Retry.Enable        | bool     | 否    | 是否对连接类错误进行重试，默认 `true`                                                                  |
| Retry.MaxRetryTimes | int      | 否    | 最大重试次数，默认 `3`                                                                          |
| Retry.InitialDelayMs | int      | 否    | 首次重试间隔，单位为毫秒，默认 `1000`，后续间隔按 2 倍递增                                                    |
| Retry.MaxDelayMs    | int      | 否    | 最大重试间隔，单位为毫秒，默认 `30000`                                                                 |

## 字段映射

插件根据目标表结构写入数据，列名匹配不区分大小写：

* 事件的 timestamp 写入 IoTDB 时间列，插件会自动适配服务端的 `timestamp_precision`（ms、us、ns）。
* TAG 列按同名 Metric 标签或事件组标签写入；Metric 标签优先于事件组标签。配置 `MetricNameColumn` 后，该列写入 Metric 名称。
* 单值 Metric 的值写入 `ValueColumn`；多值 Metric 的每个数值字段、带类型 Metric 的每个字段，按同名列写入对应的 FIELD 列。
* 支持写入 `DOUBLE`、`FLOAT`、`INT32`、`INT64`、`STRING`、`TEXT`、`BOOLEAN` 类型的 FIELD 列。
* 表中不存在的标签或字段不会写入；缺失的列写入空值。

## 样例

使用 `metric_mock` 生成 Metric 数据，并写入 Apache IoTDB。

```yaml
enable: true
inputs:
  - Type: metric_mock
    Tags:
      service: example
    Fields:
      temperature: 20.5
      healthy: true
      status: running
flushers:
  - Type: flusher_iotdb
    Addresses:
      - 127.0.0.1:6667
    Username: root
    Password: root
    Database: observability
    Table: metrics
    MetricNameColumn: metric
    ValueColumn: value
    BatchSize: 1024
```

写入后可以在 IoTDB 中查询：

```sql
SELECT time, metric, service, value, index, temperature, healthy, status
FROM metrics
ORDER BY time DESC
LIMIT 10;
```

输出示例（时间列省略）：

| metric                   | service | value | index | temperature | healthy | status  |
|--------------------------|---------|-------|-------|-------------|---------|---------|
| single_metrics_mock      | example | 1     | null  | null        | null    | null    |
| multi_values_metrics_mock | example | null  | 1     | 20.5        | true    | running |
