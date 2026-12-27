# 原始数据

## 简介

`processor_default` 插件原样传递事件。[源代码](https://github.com/alibaba/loongcollector/blob/main/plugins/processor/defaultone/processor_default.go)

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| 透传 | 透传 | 透传 |

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.0.27 及以上

## 配置参数

| 参数 | 类型，默认值 | 说明 |
| - | - | - |
| Type | string，无默认值（必填） | 插件类型，固定为 `processor_default` |

## 样例

以下输出仅列出相关字段，字节内容按文本展示。请先创建日志目录，单独加载每个示例，再向文件追加测试数据。

采集 `/home/test-log/` 路径下的 `default.log` 文件，提取文件的原始数据。

* 输入

```bash
echo "2022/07/14/11:32:47 test log" >> /home/test-log/default.log
```

* 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/default.log
processors:
  - Type: processor_default
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出

```json
{
    "content":"2022/07/14/11:32:47 test log"
}
```
