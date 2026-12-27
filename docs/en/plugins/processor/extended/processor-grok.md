# Grok

## Overview

[`processor_grok`](https://github.com/alibaba/loongcollector/blob/main/plugins/processor/grok/processor_grok.go) extracts fields from text logs using Grok expressions.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | Pass through | Pass through |

> Extracts fields from each log event with Grok patterns. Metrics and spans pass through unchanged.

## Stability

[Beta](../../stability-level.md)

## Recommended version

* Use iLogtail v1.4.0 or later.

## Configuration parameters

| Parameter | Type and default | Description |
| - | - | - |
| Type | string, required | Set to `processor_grok`. |
| CustomPatternDir | []string, `[]` | File or directory containing custom patterns. Reload the plugin after editing pattern files. |
| CustomPatterns | map[string]string, `{}` | Custom pattern definitions. Keys are pattern names and values are Grok expressions. |
| SourceKey | string, `content` | Field to match. Set explicitly to an empty string to match each original field separately. |
| Match | []string, `[]` | Grok expressions to try in order. The processor uses the first result with a nonempty named capture. Specify at least one expression that extracts a field. |
| TimeoutMilliSeconds | int64, `100` | Matching time budget per source field in milliseconds, shared by all expressions. An omitted value, `0`, or a negative value selects 100 ms. |
| IgnoreParseFailure | bool, `true` | On a failed match or timeout, `true` keeps the source field and `false` deletes it. The event and its other fields still pass to downstream plugins. |
| KeepSource | bool, `true` | Keep the source field after a successful match. If an extracted field has the same name as the source, the extracted value takes precedence. |
| NoKeyError | bool, `false` | Warn if the source field is missing. |
| NoMatchError | bool, `true` | Warn if none of the expressions match. |
| TimeoutError | bool, `true` | Warn if matching times out. |

Warnings about failed matches and timeouts may include the full source value. When processing sensitive logs, restrict access to runtime logs and redact them before sharing.

## Examples

The output shows only the relevant fields, with byte values displayed as text. Create the log directory first. Load one example at a time, then append the test data to the file.

Collect `processor-grok.log` from `/home/test-log/` and extract fields according to the configured patterns.

* Collection configuration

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

* Input 1

```bash
echo 'begin 123.456 end' >> /home/test-log/processor-grok.log
```

* Output 1

```json
{
  "word1":"begin",
  "request_time":"123.456",
  "word2":"end"
}
```

* Input 2

```bash
echo '2019 June 24 "I am iron man"' >> /home/test-log/processor-grok.log
```

* Output 2

```json
{
  "year":"2019",
  "month":"June",
  "day":"24",
  "motto":"\"I am iron man\""
}
```

* Input 3

```bash
echo 'WRONG LOG' >> /home/test-log/processor-grok.log
```

* Output 3

```json
{
}
```

* Input 4

```bash
echo '10.0.0.0 GET /index.html 15824 0.043' >> /home/test-log/processor-grok.log
```

* Output 4

```json
{
  "client":"10.0.0.0",
  "method":"GET",
  "request":"/index.html",
  "bytes":"15824",
  "duration":"0.043"
}
```

* Interpreting the output

Inputs 1, 2, and 4 match expressions 2, 3, and 1 in `Match` respectively. The `KeepSource: false` setting removes the original `content` field. Input 3 matches no expression. With `IgnoreParseFailure: false`, the only content field is deleted, leaving an empty object for the event content.

## Grok patterns

Use [built-in Grok patterns](https://github.com/alibaba/loongcollector/blob/main/plugins/processor/grok/processor_grok_default_patterns.go) such as `IP`, `WORD`, and `NUMBER` directly. For example, `%{IP:client}` matches the `IP` pattern and writes the result to `client`. See the [examples directory](https://github.com/alibaba/loongcollector/tree/main/example_config/processor_grok_patterns) for more patterns and the file format.

## Performance tuning

### Regular expression engine

The plugin uses [regexp2](https://github.com/dlclark/regexp2) to compile expressions. With the default timeout, some expressions can also use an optimized path for ASCII text.

### Reduce the cost of failed matches

* Add `^` and `$` anchors when matching a whole line to avoid repeated attempts at unrelated positions.
* Choose patterns with a well-defined scope. Avoid complete expressions that can match an empty string.
* Measure processing time for typical logs, nonmatching logs, and long lines before setting `TimeoutMilliSeconds`. Check timeout warnings and output fields as well.

### Optimize multiple patterns

If several rules share a prefix, extract common fields first and match the remaining text separately. Each extra processing stage adds overhead. Choose based on traffic and match rates. See the [benchmark](https://github.com/alibaba/loongcollector/blob/main/plugins/processor/grok/processor_grok_benchmark_test.go).

* Input

Replace `processors` in the full example above with either of the following configurations. Load only one at a time, then append these three lines to the same test file.

```text
192.0.2.8 process-name[666]: a b 1 2 a lot of text at the end
192.0.2.8 process-name[667]: a 1 2 3 a lot of text near the end;4
192.0.2.8 process-name[421]: a completely different format | 1111
```

* Single-stage configuration

Each expression matches the entire log. Since `WORD` also matches digits, try the format with a semicolon and a fourth number first.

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

* Two-stage configuration

First extract `clientip`, `process_name`, and `process_id`. Save the remaining text in `content_2`, then handle the three formats separately.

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

With either configuration, the three lines should produce `process_id` values of `666`, `667`, and `421` respectively. The second line should produce `number_4: "4"`, and the third line should produce `number: "1111"`. The two configurations may retain different fields on nonmatching logs. Test each before deployment.
