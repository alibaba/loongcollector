# 字段值映射处理

## 简介

`processor_dict_map` 插件可对指定字段的值查表映射

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | 透传 | 透传 |

> 对每条 Log 事件进行字段值映射，Metric/Span 事件原样透传。

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.0.27 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 参数说明 |
| ------------- | ------ | -------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Type | string | 是 | 插件类型，固定为 `processor_dict_map`。 |
| DictFilePath | string | 否 | 本地 CSV 文件路径。每行恰好两列，依次为原值和目标值。使用逗号分隔、双引号引用，不要写表头。同一原值不能映射到不同目标值。 |
| MapDict | map[string]string | 否 | 在配置中直接填写映射。与 `DictFilePath` 至少配置一项。两项均有值时，插件仍会检查 `MapDict` 大小，随后只使用文件中的映射。 |
| SourceKey | string | 是 | 原数据在日志中的字段名。 |
| DestKey | string | 否 | 结果字段名。省略或与 `SourceKey` 相同时，命中映射就直接覆盖源字段，即使 `Mode` 为 `fill` 也如此。 |
| HandleMissing | bool | 否 | 仅在源字段不存在时用 `Missing` 填充目标，默认 `false`。源字段存在但字典未命中时保持原样。 |
| Missing | string | 否 | 处理日志中缺失源字段的情况时的填充值，默认为 `"Unknown"`。 |
| Mode | string | 否 | 当目标字段与源字段不同时，`overwrite`（默认）覆盖已有目标值，`fill` 仅补充不存在的目标字段。 |
| MaxDictSize | int | 否 | 默认 `1000`。`MapDict` 超限会导致初始化失败。CSV 读取循环最多读取 `MaxDictSize + 1` 条记录，后续行被忽略。请在加载前确认记录数不超过配置值。 |

## 样例

### 采集配置

下列配置片段适用于已包含 `_ip_` 字段的结构化日志。`DictFilePath` 和 `MapDict` 至少配置一项。同时配置时，以文件内容为准。

```yaml
processors:
  - Type: processor_dict_map
    SourceKey: _ip_
    DestKey: _processed_ip_
    DictFilePath: /home/ipExample.csv
    Mode: overwrite
    HandleMissing: true
    Missing: "Not Detected"
```

### 映射表文件示例

将以下内容保存为采集进程可读的 UTF-8 文件 `/home/ipExample.csv`。每行两列，不带表头，第一列为原值，第二列为映射值。建议将文件保存在安装目录之外，避免升级时覆盖。

```csv
"127.0.0.1","localhost"
"192.168.0.1","gateway"
```

### 处理日志示例

以下三条日志依次演示命中、未命中和缺少源字段三种情况。

```json
{"_ip_":"192.168.0.1","Index":"1"}
{"_ip_":"192.0.2.1","Index":"2"}
{"Index":"3"}
```

### 配置后结果

```json
{"_ip_":"192.168.0.1","Index":"1","_processed_ip_":"gateway"}
{"_ip_":"192.0.2.1","Index":"2"}
{"Index":"3","_processed_ip_":"Not Detected"}
```

`HandleMissing` 只处理缺少源字段的日志。已有源字段但字典中没有该值时，不会写入 `Missing`。
