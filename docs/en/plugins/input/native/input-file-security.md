# input_file_security plugin

## Overview

`input_file_security` uses eBPF probes to record file reads, writes, truncation, memory mapping, and related events.

Use an eBPF-capable Linux x86-64 host. The default environment check requires kernel 4.19 or later. Verify BTF availability, the driver, and runtime permissions, then check the collector logs. The instance switch `enable_ebpf_file_secure` is on by default. This input is a global singleton. Configure it as the only input in its pipeline.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## Stability

[Beta](../../stability-level.md)

## Recommended version

* Use LoongCollector v3.1.6 or later.

## Configuration parameters

| **Parameter** | **Type** | **Required** | **Default** | **Description** |
| --- | --- | --- | --- | --- |
| Type | string | Yes | / | Set to `input_file_security`. |
| ProbeConfig | object | No | Empty | Probe filter settings. Omit to disable file path filtering. |
| ProbeConfig.FilePathFilter | string array | No | Empty | List of path prefixes. Any matching prefix is sufficient. The plugin removes duplicates and keeps up to 64 distinct prefixes by default. |

The filter matches path prefixes byte by byte. The current driver truncates each prefix to 255 bytes. Use short prefixes that uniquely identify the desired directories or files. To match files under a directory, keep the trailing `/`. For example, use `/var/log/app/` to avoid matching `/var/log/app-test/` as well.

An incorrect configuration type may produce only a warning and leave path filtering inactive. Test in an isolated environment first. Check warnings and the scope of the events you receive. Events may contain command-line arguments. Do not rely on this filter to isolate sensitive data.

## Output format

| Field | Type | Description |
| --- | --- | --- |
| call\_name | string | Operation or probe name, including `read`, `write`, `security_file_permission`, `security_path_truncate`, and `security_mmap_file`. |
| file.path | string | Full file path |

For other fields, see the [input_process_security plugin](input-process-security.md).

## Examples

### Collect file security events

* Input

After loading the configuration below, create a temporary file on the test host and write one line to it. This test uses only the file it creates.

```bash
test_file="$(mktemp /tmp/loongcollector-file-demo.XXXXXXXX)"
printf 'example\n' >> "$test_file"
cat "$test_file"
rm "$test_file"
```

* Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file_security
    ProbeConfig:
      FilePathFilter:
        - /tmp/loongcollector-file-demo.
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```

* Output

Check `file.path` and `call_name` in the write event. The suffix should match the temporary file created in this run. Only selected fields are shown.

```json
{
  "file.path": "/tmp/loongcollector-file-demo.a1b2c3d4",
  "call_name": "write"
}
```
