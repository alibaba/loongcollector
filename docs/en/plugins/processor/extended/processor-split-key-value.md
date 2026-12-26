# Key-value pairs

## Overview

`processor_split_key_value` extracts fields by splitting key-value pairs.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | Pass through | Pass through |

> Splits each log event into key-value pairs. Metrics and spans pass through unchanged.

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.5.0 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
| ---------------------------- | ------- | -------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Type | string | Yes | Set to `processor_split_key_value`. |
| SourceKey | string | No | Name of the source field. If omitted, the processor reads the first content field. Specify a name to avoid relying on field order. |
| Delimiter | string | No | Delimiter between pairs. Defaults to a tab (`\t`). |
| Separator | string | No | Separator between the key and value in each pair. Defaults to a colon (`:`). |
| KeepSource | bool | No | Keep the source field. Defaults to `true`. |
| ErrIfKeyIsEmpty | bool | No | Warn when the key is an empty string. Defaults to true. |
| EmptyKeyPrefix | string | No | Prefix for field names generated for empty keys. Defaults to `empty_key_`. Numbering starts at 0. |
| DiscardWhenSeparatorNotFound | bool | No | Drop entries with no `Separator`. Defaults to `false`. |
| NoSeparatorKeyPrefix | string | No | Generate a field name for a retained entry with no `Separator`. The default prefix is `no_separator_key_` and numbering starts at 0. |
| ErrIfSourceKeyNotFound | bool | No | Warn if the source field is missing. Defaults to true. |
| ErrIfSeparatorNotFound | bool | No | Warn if the configured separator (Separator) is missing. Defaults to true. |
| Quote | string | No | Quotation string around a value. Supports multiple characters and is disabled by default. Delimiters inside quotes do not split the value. A backslash-escaped quotation string is preserved along with its backslash. |

Warnings about missing separators or empty keys can contain the source value. If your input includes standalone entries without keys, set `ErrIfSeparatorNotFound: false` as in the quotation example below. This option controls warnings only. The `DiscardWhenSeparatorNotFound` setting controls whether such entries are kept.

## Examples

The output shows only the relevant fields, with byte values displayed as text. Create the log directory first. Load one example at a time, then append the test data to the file.

### Split tab-delimited key-value pairs

Read `key_value.log` from `/home/test-log/`. Use tabs (`\t`) between pairs and a colon (`:`) between each key and value.

* Input

```bash
printf 'class:main\tuserid:123456\tmethod:get\tmessage:"wrong user"\n' >> /home/test-log/key_value.log
```

* Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/key_value.log
processors:
  - Type: processor_split_key_value
    SourceKey: content
    Delimiter: "\t"
    Separator: ":"
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output

```json
{
    "class": "main",
    "userid": "123456",
    "method": "get",
    "message": "\"wrong user\""
}
```

### Split key-value pairs with quoted values

Use spaces between entries and a colon between keys and values. The following example shows how quoting preserves spaces inside a value.

* Input

```bash
printf 'class:main http_user_agent:"User Agent" "café" "hello\t\\"loongcollector\\"\tworld"\n' >> /home/test-log/key_value.log
```

* Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/key_value.log
processors:
  - Type: processor_split_key_value
    SourceKey: content
    Delimiter: " "
    Separator: ":"
    ErrIfSeparatorNotFound: false
    Quote: "\""
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output

```json
{
    "class": "main",
    "http_user_agent": "User Agent",
    "no_separator_key_0": "café",
    "no_separator_key_1": "hello\t\\\"loongcollector\\\"\tworld"
}
```

### Split key-value pairs with multi-character quotation strings

Use spaces between entries and a colon between keys and values. The following example shows how quoting preserves spaces inside a value.

* Input

```bash
printf 'class:main http_user_agent:"""User Agent""" """café"""\n' >> /home/test-log/key_value.log
```

* Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/key_value.log
processors:
  - Type: processor_split_key_value
    SourceKey: content
    Delimiter: " "
    Separator: ":"
    ErrIfSeparatorNotFound: false
    Quote: "\"\"\""
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output

```json
{
    "class": "main",
    "http_user_agent": "User Agent",
    "no_separator_key_0": "café"
}
```
