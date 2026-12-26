# tcpdump text logs

[Chinese version](linux-tcpdump.md)

## Contributor

[`jyf111`](https://github.com/jyf111)

## Description

Use this example with sanitized tcpdump text only. It cannot read binary packet captures. The `processor_filter_regex` processor keeps lines whose `Flags` contain `S` (SYN) or `F` (FIN), including combinations with ACK.

## Sample input

Use an isolated [test installation](../../docs/en/installation/quick-start.md). Create `samples/` in the installation directory and load the YAML below. Once the configuration takes effect, append the following UTF-8 text to `./samples/tcpdump.log`. End the last line with a newline.

```text
13:45:51.894506 IP 192.0.2.10.30001 > 192.0.2.20.80: Flags [S], seq 100, win 64240, length 0
13:45:51.895010 IP 192.0.2.20.80 > 192.0.2.10.30001: Flags [.], ack 1, win 8192, length 0
13:45:51.900007 IP 192.0.2.10.30001 > 192.0.2.20.80: Flags [F.], seq 3, ack 7, win 4100, length 0
```

## Sample output

The JSON below shows only the application fields from [standard output](../../docs/en/plugins/flusher/extended/flusher-stdout.md). The ACK-only line is filtered out.

```json
[
  {
    "flags": "S",
    "endpoints": "192.0.2.10.30001 > 192.0.2.20.80"
  },
  {
    "flags": "F.",
    "endpoints": "192.0.2.10.30001 > 192.0.2.20.80"
  }
]
```

## Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/tcpdump.log
processors:
  - Type: processor_filter_regex
    Include:
      content: ' Flags \[[^\]]*[SF][^\]]*\]'
  - Type: processor_regex
    SourceKey: content
    Regex: '^\S+ IP6? (.+ > .+): Flags \[([^\]]+)\], .*$'
    Keys: [endpoints, flags]
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```
