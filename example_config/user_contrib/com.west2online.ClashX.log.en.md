# ClashX TCP access logs

[Chinese version](com.west2online.ClashX.log.md)

## Contributor

[liuw515](https://github.com/liuw515)

## Description

ClashX records network activity in `com.west2online.ClashX.log` when it connects through a network node. The log includes the local IP address and port, the destination domain, and the node in use. Look for the log file under `Library/Logs/ClashX` in your home directory.

Extract the connection time, source IPv4 address and port, destination host and port, matching rule, and node from an exported `com.west2online.ClashX.log` sample. This example handles only entries with the `[info] [TCP]` prefix that contain both `match` and `using`. Redact domain and node names first.

## Sample input

Use an isolated [test installation](../../docs/en/installation/quick-start.md). Create `samples/` in the installation directory and load the YAML below. Once the configuration takes effect, append the following UTF-8 text to `./samples/clashx.log`. End the last line with a newline.

```text
2023/07/13 12:33:52.881  [info] [TCP] 127.0.0.1:64873 --> api.example.org:443 match DomainSuffix(example.org) using Select[Node A]
2023/07/13 12:33:53.010  [info] [UDP] 127.0.0.1:64874 --> 192.0.2.1:53
```

## Sample output

The JSON below shows only the application fields from [standard output](../../docs/en/plugins/flusher/extended/flusher-stdout.md). After parsing, `Include` keeps entries with an extracted `event_time` field. The unmatched UDP line is discarded.

```json
{
  "event_time": "2023/07/13 12:33:52.881",
  "ip_address": "127.0.0.1",
  "port": "64873",
  "domain_accessed": "api.example.org",
  "destination_port": "443",
  "method": "DomainSuffix(example.org)",
  "internet_node": "Select[Node A]"
}
```

## Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/clashx.log
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^(\d{4}/\d{2}/\d{2} \d{2}:\d{2}:\d{2}\.\d{3})\s+\[info\] \[TCP\] ([0-9.]+):(\d+) --> ([^:\s]+):(\d+) match (\S+) using (.+)$'
    Keys: [event_time, ip_address, port, domain_accessed, destination_port, method, internet_node]
    NoMatchError: false
  - Type: processor_filter_regex
    Include:
      event_time: '.+'
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

By default, `processor_regex` can retain unmatched text and write excerpts to the collector log. This example sets `NoMatchError: false` to suppress warnings for mismatches and uses a filter to discard unmatched lines. Use sanitized text to check which entries match and restrict access to logs. To send data to SLS, verify the [destination and credentials](../../docs/en/plugins/flusher/native/flusher-sls.md) before replacing the local debug output.
