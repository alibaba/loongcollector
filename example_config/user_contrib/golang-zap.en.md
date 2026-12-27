# Go zap logs

[Chinese version](golang-zap.md)

## Contributor

[`jyf111`](https://github.com/jyf111)

## Description

`zap` is a high-performance logging library for Go. It can write JSON logs and supports levels such as Debug, Info, Warn, Error, Fatal, and Panic.

This example assumes that zap writes one JSON object per line. After a panic, the runtime may append a plain-text stack trace. Use `Multiline` to group continuation lines, extract the first line and the optional stack trace, then use `processor_json` to parse the first line into fields.

Each object must start with `{` at the beginning of a line. Continuation lines in a stack trace must not start with the same marker. The example prefixes JSON keys with `zap.` to avoid conflicts with event attributes.

## Sample input

Use an isolated [test installation](../../docs/en/installation/quick-start.md). Create `samples/` in the installation directory and load the YAML below. Once the configuration takes effect, append the following UTF-8 text to `./samples/zap.log`. End the last line with a newline. Allow time for the collector to flush the last multiline event.

```text
{"level":"info","msg":"request complete","status":"ok"}
{"level":"panic","msg":"panic message"}
panic: panic message

goroutine 1 [running]:
main.main()
```

## Sample output

The JSON below shows only the application fields from [standard output](../../docs/en/plugins/flusher/extended/flusher-stdout.md). Each object represents a separate event.

```json
[
  {
    "zap.level": "info",
    "zap.msg": "request complete",
    "zap.status": "ok"
  },
  {
    "zap.level": "panic",
    "zap.msg": "panic message",
    "stack": "panic: panic message\n\ngoroutine 1 [running]:\nmain.main()"
  }
]
```

## Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/zap.log
    Multiline:
      StartPattern: '^\{.*\}$'
    FlushTimeoutSecs: 5
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^(\{[^\n]*\})(?:\n([\s\S]+))?$'
    Keys: [payload, stack]
  - Type: processor_json
    SourceKey: payload
    Prefix: zap
    ExpandConnector: "."
    ExpandDepth: 1
    KeepSource: false
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```
