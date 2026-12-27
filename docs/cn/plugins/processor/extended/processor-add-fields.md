# 添加字段

## 简介

`processor_add_fields` 添加日志字段。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | 透传 | 透传 |

> 对每条 Log 事件添加字段，Metric/Span 事件原样透传。

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.0.27 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 说明 |
| ------------- | ------- | -------- | -------------------------------------------------------------------- |
| Type | string | 是 | 固定为 `processor_add_fields`。 |
| Fields | map[string]string | 是 | 至少指定一个字段。字段名和值均为字符串，例如 `status: "200"` 或 `active: "true"`。 |
| IgnoreIfExist | bool | 否 | 默认 `false`，覆盖同名字段。设为 `true` 时保留已有值。 |

## 样例

以下输出仅列出相关字段，字节内容按文本展示。请先创建日志目录，单独加载每个示例，再向文件追加测试数据。

采集 `/home/test-log/` 路径下的 `test.log` 文件，并添加字段 `service: A`，标识日志所属服务。

* 输入

```bash
echo 'this is a test log' >> /home/test-log/test.log
```

* 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/test.log
processors:
  - Type: processor_add_fields
    Fields:
      service: A
    IgnoreIfExist: false
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出

```json
{
    "content": "this is a test log",
    "service": "A"
}
```
