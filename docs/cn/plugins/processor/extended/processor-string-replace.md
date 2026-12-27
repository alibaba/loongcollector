# 字符串替换

## 简介

`processor_string_replace` 在指定日志字段中替换固定字符串或正则匹配项，也可以还原转义字符。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | 透传 | 透传 |

> 对每条 Log 事件进行字符串替换，Metric/Span 事件原样透传。

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.6.0 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 说明 |
| ------------ | -------- | ---- | ------------------------------------------------------------------------- |
| Type | string | 是 | 固定为 `processor_string_replace`。 |
| SourceKey | string | 是 | 匹配字段名 |
| Method | string | 是 | `const` 替换所有匹配的固定子串，`regex` 按正则替换，`unquote` 还原转义字符。 |
| Match | string | 条件必选 | `const` 时填写非空子串，`regex` 时填写正则表达式。`unquote` 不使用此项。 |
| RegexTimeoutMs | int | 否 | 每条日志的正则匹配超时时间，单位为毫秒。默认值为 100，非正数按默认值处理。 |
| ReplaceString | string | 否 | 默认空字符串。`const` 和 `regex` 模式下为替换值，`regex` 支持引用捕获组。`unquote` 不使用此项。 |
| DestKey | string | 否 | 省略或为空时直接修改源字段。指定其他字段名时写入目标字段并保留源字段。 |

正则匹配超时或 `unquote` 解析失败时，插件会把原值写入目标字段，告警也可能包含原文。用于敏感字段时，请同时核对源字段、目标字段和运行日志。

## 样例

以下输出仅列出相关字段，字节内容按文本展示。请先创建日志目录，单独加载每个示例，再向文件追加测试数据。

### 示例 1：全文匹配与替换

采集 `/home/test-log/` 路径下的 `string_replace.log` 文件，删除固定子串。

* 输入

```bash
echo 'hello,how old are you? nice to meet you' >> /home/test-log/string_replace.log
```

* 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/string_replace.log
processors:
  - Type: processor_string_replace
    SourceKey: content
    Method: const
    Match: 'how old are you?'
    ReplaceString: ''
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出

```json
{
    "content": "hello, nice to meet you"
}
```

### 示例 2：基本正则匹配与替换

采集 `/home/test-log/` 路径下的 `string_replace.log` 文件，测试日志内容的正则匹配与替换功能。

* 输入

```bash
printf '%s\n' '2022-09-16 09:03:31.013 \u001b[32mINFO \u001b[0;39m \u001b[34m[TID: N/A]\u001b[0;39m [\u001b[35mThread-30\u001b[0;39m] \u001b[36mc.s.govern.polygonsync.job.BlockTask\u001b[0;39m : 区块采集------结束------' >> /home/test-log/string_replace.log
```

* 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/string_replace.log
processors:
  - Type: processor_string_replace
    SourceKey: content
    Method: regex
    Match: \\u\w+\[\d{1,3};*\d{1,3}m|N/A
    ReplaceString: ''
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出

```json
{
    "content": "2022-09-16 09:03:31.013 INFO  [TID: ] [Thread-30] c.s.govern.polygonsync.job.BlockTask : 区块采集------结束------"
}
```

### 示例 3：根据正则分组匹配与替换并输出到新的字段

采集 `/home/test-log/` 路径下的 `string_replace.log` 文件，测试日志内容的正则分组匹配与替换功能。
在 `ReplaceString` 中用 `$1`、`$2` 等引用捕获组。示例保留最后一个点之前的内容和点号，追加 `*/24`，原字段不变。

* 输入

```bash
echo '10.10.239.16' >> /home/test-log/string_replace.log
```

* 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/string_replace.log
processors:
  - Type: processor_string_replace
    SourceKey: content
    Method: regex
    Match: (\d.*\.)\d+
    ReplaceString: $1*/24
    DestKey: new_ip
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出

```json
{
    "content": "10.10.239.16",
    "new_ip": "10.10.239.*/24"
}
```

### 示例 4：替换转义字符

采集 `/home/test-log/` 路径下的 `string_replace.log` 文件，还原转义字符。

* 输入

```bash
printf '%s\n' '{\x22UNAME\x22:\x22\x22,\x22GID\x22:\x22\x22,\x22PAID\x22:\x22\x22,\x22UUID\x22:\x22\x22,\x22STARTTIME\x22:\x22\x22,\x22ENDTIME\x22:\x22\x22,\x22UID\x22:\x222154212790\x22,\x22page_num\x22:1,\x22page_size\x22:10}' >> /home/test-log/string_replace.log
printf '%s\n' '\u554a\u554a\u554a' >> /home/test-log/string_replace.log
```

* 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/string_replace.log
processors:
  - Type: processor_string_replace
    SourceKey: content
    Method: unquote
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出

```json
{
    "content": "{\"UNAME\":\"\",\"GID\":\"\",\"PAID\":\"\",\"UUID\":\"\",\"STARTTIME\":\"\",\"ENDTIME\":\"\",\"UID\":\"2154212790\",\"page_num\":1,\"page_size\":10}"
}

{
    "content": "啊啊啊"
}
```
