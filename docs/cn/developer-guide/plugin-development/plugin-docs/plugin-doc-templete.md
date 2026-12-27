# 插件文档规范

插件文档应让使用者能够判断插件是否适用，独立完成配置，并通过可观察的结果验证采集流程。

## 格式说明

### 正文

#### 文件命名

新文档一般按插件的 `Type` 命名，将下划线替换为连字符。例如 `metric_mock` 对应 `docs/cn/plugins/input/extended/metric-mock.md`。在 `docs/en` 下使用相同的相对路径。更新已有页面时请沿用原路径。

#### 标题部分

中文标题使用清晰的插件名称，英文标题保留相应产品名和技术术语。

#### 简介部分

给出准确的 `Type`、用途和源码链接。说明支持的事件类型、操作系统、外部依赖和必要权限。事件能力表的符号和列含义见[插件概览](../../../plugins/overview.md#事件能力列说明)。

#### 版本说明

标明插件的[成熟度](../../../plugins/stability-level.md)。对照[发行记录](https://github.com/alibaba/loongcollector/releases)和相应版本的源码确认示例所需版本。新参数晚于插件首次发布时，请单独标注参数可用版本。仅在开发分支提供的功能应注明适用分支，发布后更新为已验证的版本。

#### 配置参数部分

1. 按配置中的大小写逐项说明参数、类型、必填条件、默认值和含义，包括嵌套对象、数组元素类型和映射的键值类型。
2. 区分没有默认值、继承全局值、空字符串 `""`、空数组 `[]` 和空映射 `{}`。用数字和单位说明时间、大小及速率。
3. 给出枚举取值、合法范围、互斥关系、启用条件和失败时的处理方式。将外部服务的凭证与示例分开。

#### 样例部分

依次交代前置条件、完整采集配置、产生输入的方法和预期结果。使用 `yaml` 标记采集配置，使用 `bash` 标记命令。NDJSON 输入每行写一个对象。输出可以在同一个 `json` 代码块中用空行分隔多个对象。若只展示部分字段，或将调试输出中的字节转为文本，请明确说明。

#### 参考

参见 [metric_mock](../../../plugins/input/extended/metric-mock.md) 和 [service_journal](../../../plugins/input/extended/service-journal.md)。

### 汇总页

在对应语言的插件分类页、`plugins/overview.md` 和 `SUMMARY.md` 中同步维护链接、排序和事件能力。提交前在仓库根目录执行以下检查，需要 Python 3 和 PyYAML。

```bash
python3 scripts/check_docs_cn_relative_links.py
python3 scripts/validate_docs_cn_plugin_samples.py
```

这两个脚本检查中文文档的相对链接和插件示例语法。还需实际加载配置并核对输出。

## 文档模版

以下以 `metric_mock` 为例。模板内使用完整链接，编写插件页面时可以改为相对于该页面的路径。

````markdown
# 模拟指标（调试）

## 简介

`metric_mock` 按固定周期生成模拟指标，便于验证处理、聚合和输出配置。[源代码](https://github.com/alibaba/loongcollector/blob/main/plugins/input/mock/input_mock.go)

## 事件能力

列含义见 [概览 · 事件能力列说明](https://github.com/alibaba/loongcollector/blob/main/docs/cn/plugins/overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| — | ✓ | — |

## 版本

[Stable](https://github.com/alibaba/loongcollector/blob/main/docs/cn/plugins/stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.0.27 及以上

## 配置参数

| 参数 | 类型，默认值 | 说明 |
| - | - | - |
| Type | string，无默认值（必填） | 插件类型，固定为 `metric_mock`。 |
| GroupMeta | map[string]string，`{}` | 设置事件组元数据，供后续聚合或筛选使用。 |
| GroupTags | map[string]string，`{}` | 设置事件组标签。 |
| IntervalMs | int，继承全局设置 | 生成指标的周期，单位为毫秒。 |
| Tags | map[string]string，`{}` | 为每个指标设置事件标签。 |
| Fields | map[string]any， `{}` | 自定义多值指标字段，支持数值、布尔值和字符串。 |
| Index | int64，`0` | 计数器初始值，第一次输出为 `Index + 1`。 |

## 样例

每次采集产生单值计数器 `single_metrics_mock` 和包含 `Index` 及配置字段的多值指标 `multi_values_metrics_mock`。下面配置从 `Index: 100` 开始递增，并将事件打印到标准输出。模拟日志时请用 [`service_mock`](https://github.com/alibaba/loongcollector/blob/main/docs/cn/plugins/input/extended/service-mock.md)。

```yaml
enable: true
inputs:
  - Type: metric_mock
    Index: 100
    Tags:
      service: example
    Fields:
      temperature: 20.5
      healthy: true
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

首次采集时的输出如下，仅列出相关字段。每次采集后计数增加 1，重建插件实例时从配置的初始值重新开始。

```json
{"name":"single_metrics_mock","tags":{"service":"example"},"metricType":"Counter","value":101}

{"name":"multi_values_metrics_mock","tags":{"service":"example"},"metricType":"Untyped","values":{"temperature":20.5,"Index":101,"healthy":true}}
```
````
