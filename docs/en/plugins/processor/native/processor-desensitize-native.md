# Native redaction processor

## Overview

`processor_desensitize_native` redacts content in a specified event field.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v2.0.0 or later.

## Configuration parameters

| **Parameter** | **Type** | **Required** | **Default** | **Description** |
| --- | --- | --- | --- | --- |
| Type | string | Yes | / | Set to `processor_desensitize_native`. |
| SourceKey | string | Yes | / | Name of the source field. |
| Method | string | Yes | / | `const` replaces matches with a fixed string. `md5` replaces them with the MD5 digest of the matched content. |
| ReplacingString | string | Required when `Method` is `const` | / | Constant string used to replace sensitive content. |
| ContentPatternBeforeReplacedString | string | Yes | / | Pattern for the prefix to preserve, such as the field name and separator. |
| ReplacedContentPattern | string | Yes | / | Pattern for the text to replace immediately after the prefix. |
| ReplacingAll | bool | No | true | Replaces every match by default. Set to `false` to replace only the first match. |

## Examples

The output shows only the relevant fields, with byte values displayed as text. Create the log directory first. Load one example at a time, then append the test data to the file.

Read `/home/test-log/sen.log`, replace the password in the test log with `******`, and write the result to stdout.

The plugin uses RE2. It captures and preserves the prefix and replaces the matching text that follows. The patterns below target the compact JSON format in the example. Changes in whitespace, escaped quotes, or field names may leave some original text in place. Test input variations with synthetic data and inspect the output. Remove passwords and other sensitive data at the source whenever possible.

* Input

```json
{"account":"1812213231432969","password":"04a23f38"}
```

* Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/sen.log
processors:
  - Type: processor_desensitize_native
    SourceKey: content
    Method: const
    ReplacingString: '******'
    ContentPatternBeforeReplacedString: 'password":"'
    ReplacedContentPattern: '[^"]+'
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output

```json
{
    "content": "{\"account\":\"1812213231432969\",\"password\":\"******\"}"
}
```
