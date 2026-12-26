# Grok

## 简介

[`processor_grok`](https://github.com/alibaba/loongcollector/blob/main/plugins/processor/grok/processor_grok.go) 使用 Grok 表达式从文本日志中提取字段。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | 透传 | 透传 |

> 对每条 Log 事件以 Grok 语法提取字段，Metric/Span 事件原样透传。

## 版本

[Beta](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.4.0 及以上

## 配置参数

| 参数 | 类型，默认值 | 说明 |
| - | - | - |
| Type | string，必填 | 固定为 `processor_grok`。 |
| CustomPatternDir | []string，`[]` | 自定义模式所在的文件或目录。修改模式文件后，请重新加载插件以读取新内容。 |
| CustomPatterns | map[string]string，`{}` | 自定义模式。键为模式名，值为 Grok 表达式。 |
| SourceKey | string，`content` | 待匹配的字段。显式设为空字符串时，对原有的每个字段分别执行匹配。 |
| Match | []string，`[]` | 按顺序尝试的 Grok 表达式，使用第一个提取到非空命名字段的结果。请至少配置一条提取字段的表达式。 |
| TimeoutMilliSeconds | int64，`100` | 每个源字段的匹配时间预算，单位为毫秒。多个表达式共享预算。省略、设为 `0` 或负数时均使用 100 毫秒。 |
| IgnoreParseFailure | bool，`true` | 匹配失败或超时时，`true` 保留源字段，`false` 删除源字段。其他字段及日志事件仍会传给后续插件。 |
| KeepSource | bool，`true` | 匹配成功后是否保留源字段。如果提取的字段与源字段同名，则保留提取结果。 |
| NoKeyError | bool，`false` | 找不到源字段时是否记录告警。 |
| NoMatchError | bool，`true` | 所有表达式均未匹配时是否记录告警。 |
| TimeoutError | bool，`true` | 匹配超时时是否记录告警。 |

匹配失败和超时的告警可能包含源字段的完整值。处理敏感日志时，请限制运行日志的访问权限，并在分享前脱敏。

## 样例

以下输出仅列出相关字段，字节内容按文本展示。请先创建日志目录，单独加载每个示例，再向文件追加测试数据。

采集 `/home/test-log/` 路径下的 `processor-grok.log` 文件，根据指定的配置选项提取日志信息。

* 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/processor-grok.log
processors:
  - Type: processor_grok
    SourceKey: content
    KeepSource: false
    CustomPatterns:
      HTTP: '%{IP:client} %{WORD:method} %{URIPATHPARAM:request} %{NUMBER:bytes} %{NUMBER:duration}'
    Match:
      - '%{HTTP}'
      - '%{WORD:word1} %{NUMBER:request_time} %{WORD:word2}'
      - '%{YEAR:year} %{MONTH:month} %{MONTHDAY:day} %{QUOTEDSTRING:motto}'
    IgnoreParseFailure: false
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输入 1

```bash
echo 'begin 123.456 end' >> /home/test-log/processor-grok.log
```

* 输出 1

```json
{
  "word1":"begin",
  "request_time":"123.456",
  "word2":"end"
}
```

* 输入 2

```bash
echo '2019 June 24 "I am iron man"' >> /home/test-log/processor-grok.log
```

* 输出 2

```json
{
  "year":"2019",
  "month":"June",
  "day":"24",
  "motto":"\"I am iron man\""
}
```

* 输入 3

```bash
echo 'WRONG LOG' >> /home/test-log/processor-grok.log
```

* 输出 3

```json
{
}
```

* 输入 4

```bash
echo '10.0.0.0 GET /index.html 15824 0.043' >> /home/test-log/processor-grok.log
```

* 输出 4

```json
{
  "client":"10.0.0.0",
  "method":"GET",
  "request":"/index.html",
  "bytes":"15824",
  "duration":"0.043"
}
```

* 输出说明

输入 1、2 和 4 分别命中 `Match` 中的第 2、3 和 1 条表达式。`KeepSource: false` 会删除原始 `content` 字段。输入 3 未命中任何表达式，`IgnoreParseFailure: false` 删除了唯一的内容字段，所以该事件的内容为空对象。

## Grok 模式

可以直接使用[内置 Grok 模式](https://github.com/alibaba/loongcollector/blob/main/plugins/processor/grok/processor_grok_default_patterns.go)，例如 `IP`、`WORD` 和 `NUMBER`。`%{IP:client}` 使用 `IP` 模式并将结果写入 `client` 字段。其他模式和文件写法见[示例目录](https://github.com/alibaba/loongcollector/tree/main/example_config/processor_grok_patterns)。

## 效率与优化

### 正则引擎

插件通过 [regexp2](https://github.com/dlclark/regexp2) 编译表达式。在默认超时设置下，部分适用的表达式还可以使用针对 ASCII 文本的优化路径。

### 优化匹配失败时间

* 如果需要匹配整行，添加 `^` 和 `$` 锚点，避免在不相关的位置重复尝试。
* 优先使用匹配范围明确的模式。避免使用能匹配空字符串的完整表达式。
* 用正常日志、未匹配日志和长行评估处理耗时，设置合适的 `TimeoutMilliSeconds`。同时检查超时告警和输出字段。

### 多项匹配优化

当多条规则有相同前缀时，可以先提取公共字段，再匹配剩余内容。额外的处理阶段也有开销，请根据实际流量和命中率选择方案。参考[基准测试](https://github.com/alibaba/loongcollector/blob/main/plugins/processor/grok/processor_grok_benchmark_test.go)。

* 输入

下列两段配置可分别替换前面完整示例中的 `processors`。每次只加载一种配置，加载后向同一个测试文件追加以下三行。

```text
192.0.2.8 process-name[666]: a b 1 2 a lot of text at the end
192.0.2.8 process-name[667]: a 1 2 3 a lot of text near the end;4
192.0.2.8 process-name[421]: a completely different format | 1111
```

* 常规配置

每条表达式都匹配完整日志。`WORD` 也能匹配数字，因此先尝试带分号和第 4 个数字的格式。

```yaml
processors:
  - Type: processor_grok
    SourceKey: content
    Match:
      - '^%{IPORHOST:clientip} %{DATA:process_name}\[%{NUMBER:process_id}\]: %{WORD:word_1} %{NUMBER:number_1} %{NUMBER:number_2} %{NUMBER:number_3} %{DATA:data};%{NUMBER:number_4}$'
      - '^%{IPORHOST:clientip} %{DATA:process_name}\[%{NUMBER:process_id}\]: %{WORD:word_1} %{WORD:word_2} %{NUMBER:number_1} %{NUMBER:number_2} %{GREEDYDATA:data}$'
      - '^%{IPORHOST:clientip} %{DATA:process_name}\[%{NUMBER:process_id}\]: %{DATA:data} \| %{NUMBER:number}$'
    KeepSource: false
```

* 优化配置

先提取 `clientip`、`process_name` 和 `process_id`，将剩余内容写入 `content_2`，再分别处理三种格式。

```yaml
processors:
  - Type: processor_grok
    SourceKey: content
    Match:
      - '^%{IPORHOST:clientip} %{DATA:process_name}\[%{NUMBER:process_id}\]: %{GREEDYDATA:content_2}$'
    KeepSource: false
  - Type: processor_grok
    SourceKey: content_2
    Match:
      - '^%{WORD:word_1} %{NUMBER:number_1} %{NUMBER:number_2} %{NUMBER:number_3} %{DATA:data};%{NUMBER:number_4}$'
      - '^%{WORD:word_1} %{WORD:word_2} %{NUMBER:number_1} %{NUMBER:number_2} %{GREEDYDATA:data}$'
      - '^%{DATA:data} \| %{NUMBER:number}$'
    KeepSource: false
```

两种写法处理上述三行时，`process_id` 应分别为 `666`、`667` 和 `421`。第二行应得到 `number_4: "4"`，第三行应得到 `number: "1111"`。对于未匹配的日志，两种方案可能保留不同的字段。上线前应分别验证。
