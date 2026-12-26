# One-time file collection

## Overview

`input_static_file_onetime` scans the specified path when the task starts and stops after reading the matching files. Use it to import existing files in batches or analyze static data once. To import all records, leave `ReadDelaySkipThresholdBytes` at its default value of `0`. To follow subsequent writes, use [input_file](input-file.md).

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## Stability

[Beta](../../stability-level.md)

## Recommended version

* Use LoongCollector v3.4.4. This page uses its configuration directories and parameters.

## Key features

### One-time execution

* **One scan.** The plugin scans for matching files at startup and stops reading when collection finishes.
* **Batch processing.** Import many files in one task without continuous monitoring.
* **Resource usage.** The plugin avoids keeping file watches active after the batch finishes.

### File discovery and filtering

* **Wildcards.** The path supports `*` and `**`.
* **Recursive search.** Configure the maximum depth for a directory search.
* **Exclusions.** Exclude files by path, file name, or directory.

## Configuration parameters

### Global parameters

| **Parameter** | **Type** | **Required** | **Default** | **Description** |
| ---------- | ---------- | -------------- | ------------ | ---------- |
| ExcutionTimeout | uint | Yes | / | One-time task timeout in seconds. Unsigned integers are clamped to the range 600 to 604800. A type error logs a warning and selects 604800 seconds. The task expires at the deadline. Manage local configuration files separately. |
| ForceRerunWhenUpdate | bool | No | false | Force a rerun after a configuration update. Set to `true` to collect again whenever the configuration hash changes. By default, only changes to `inputs` or `ExcutionTimeout` trigger a rerun. Other changes retain the original expiration time. |

### Plugin parameters

| **Parameter** | **Type** | **Required** | **Default** | **Description** |
| ---------- | ---------- | -------------- | ------------ | ---------- |
| Type | string | Yes | / | Set to `input_static_file_onetime`. |
| FilePaths | []string | Yes | None | **Only one path is allowed.** Specify it as a single-element array. Use `*` to match file names or a single directory level and `**` to match directories recursively. Use `**` at most once, immediately before the file name segment, as in `/var/log/app/**/*.log`. |
| MaxDirSearchDepth | int | No | 0 | Maximum directory depth to search with `**`, from 0 to 1000. Use a positive value to search subdirectories. |
| PreservedDirDepth | int | No | -1 | Controls directory watch retention for continuous collection. Omit it for a one-time scan. Use `MaxDirSearchDepth` to limit the search depth. |
| AllowingCollectingFilesInRootDir | bool | No | false | Allow collection of files directly under the root directory. Enabling this sets a process-wide switch. Prefer explicit application subdirectories. |
| ExcludeFilePaths | []string | No | Empty | Exclude files by absolute path. Supports the `*` wildcard. |
| ExcludeFiles | []string | No | Empty | Exclude files by name. Supports the `*` wildcard. |
| ExcludeDirs | []string | No | Empty | Exclude directories by absolute path. Supports the `*` wildcard. |
| FileEncoding | string | No | utf8 | File encoding, either `utf8` or `gbk`. |
| ReadDelayAlertThresholdBytes | uint | No | 209715200 | The default threshold is 200 MiB. After a successful read, the collector reports a delay if the unread byte count stays above the threshold for the alarm delay period (60 seconds by default). The alarm may include the first 256 bytes of the data just read. |
| ReadDelaySkipThresholdBytes | uint | No | 0 | 0 disables skipping. If the threshold is positive and the unread byte count after a read exceeds it, the collector immediately jumps to the end of the file and clears the read buffer. **Unprocessed data is lost.** Skipping triggers an immediate alarm that may include the first 256 bytes of the data just read. |
| Multiline | object | No | Empty | Multiline options. See Table 1. |
| FileOffsetKey | string | No | Omitted | Name of the field that stores the starting byte offset of the log entry. Set it to `__default__` to use `__file_offset__`. To record the inode as well, configure `Tags.FileInodeTagKey` separately. |
| Tags | map[string]string | No | Empty | Each key is a tag setting and each value is the output tag name. An empty string removes the tag. Use `__default__` for the default name. For example, `FilePathTagKey: source` writes the file path to the `source` tag. |
| EnableContainerDiscovery | bool | No | false | One-time tasks do not currently support container discovery. Leave this set to `false`. When running in a container, mount the source directory first, then specify the path visible to the collector. |
| ContainerFilters | object | No | Empty | Requires container discovery. Omit for one-time tasks. For container filtering, use [input_file](input-file.md#configuration-parameters). The `ExternalEnvTag` and `ExternalK8sLabelTag` settings are at the same level as `ContainerFilters`. |
| AllowingIncludedByMultiConfigs | bool | No | false | Controls whether files can match multiple continuous collection configurations. One-time tasks scan independently. Avoid overlapping paths and duplicate collection. |

* Table 1 lists the multiline options.

| **Parameter** | **Type** | **Required** | **Default** | **Description** |
| --- | --- | --- | --- | --- |
| Mode | string | No | custom | `custom` combines lines using regular expressions, `JSON` detects JSON spanning multiple lines, and `whole_file` reads a file as a unit. Read buffer limits can split large files. |
| IgnoringUnmatchWarning | bool | No | false | Suppress multiline mismatch warnings. This does not affect how unmatched content is handled. |
| StartPattern | string | Conditional | Empty | Regular expression for the first line. In `custom` mode, specify at least one of `StartPattern` and `EndPattern`. |
| ContinuePattern | string | No | Empty | Regular expression for continuation lines. Pair it with either a start or an end pattern. The plugin ignores this option if it is the only pattern or if all three patterns are specified. |
| EndPattern | string | Conditional | Empty | Regular expression for the last line. Can be used with `StartPattern`. |
| FileWriteMode | string | No | append | Applies only to `whole_file` mode. Choose `append` or `overwrite`. Keep files unchanged while the one-time task runs. |
| MaxWholeFileBytes | uint | No | 10485760 | Size limit in bytes when both `Mode: whole_file` and `FileWriteMode: overwrite` are set. Defaults to 10 MiB. The plugin skips the current read if the file exceeds the limit. This limit does not apply in `append` mode. |
| UnmatchedContentTreatment | string | No | single_line | `single_line` emits each unmatched line as a separate event. `discard` drops unmatched content. |

When a one-time task reads a file with one JSON object per line (NDJSON), it can combine multiple objects in the last block and fail to parse them. To process each line separately, keep the default single-line input mode, use the [regular expression parser](../../processor/native/processor-parse-regex-native.md) to extract each line, then run the [JSON parser](../../processor/native/processor-parse-json-native.md) on that line. Place the following fragment at the top level of the collection configuration. Use it only for single-line JSON objects.

```yaml
processors:
  - Type: processor_parse_regex_native
    SourceKey: content
    Regex: '(.*)'
    Keys: [line]
  - Type: processor_parse_json_native
    SourceKey: line
    KeepingSourceWhenParseFail: true
```

## Use cases

### Collect historical files

* **Log archival.** Import historical log files into a new storage system in batches.
* Import historical records into another storage system and verify the results before retiring the source data. Keep a separate backup if you need to restore the original files.
* **Auditing.** Import historical logs for review and set a retention policy at the destination.

### Migrate and process data

* **Migration.** Move data from an old system to a new one.
* **Analysis.** Collect a batch of data for analysis.
* **Cleaning.** Use processors to normalize and clean the data.
* **Conversion.** Convert the data to another format.

### Temporary collection tasks

* **One-time import.** Collect a snapshot of files for a specific investigation.
* **Testing.** Validate collection configurations against a fixed set of files.

## Examples

### Import historical files

Collect all `.log` files in `/var/log/history` and write the results to stdout.

**Configuration file** at `/opt/loongcollector/conf/onetime_pipeline_config/local/historical_logs.yaml`

```yaml
enable: true
global:
  ExcutionTimeout: 3600  # One-hour timeout
inputs:
  - Type: input_static_file_onetime
    FilePaths:
      - /var/log/history/*.log
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```

### Search directories recursively

Collect `.log` files in `/var/log/archive` and its subdirectories, up to five levels deep.

```yaml
enable: true
global:
  ExcutionTimeout: 7200  # Two-hour timeout
inputs:
  - Type: input_static_file_onetime
    FilePaths:
      - /var/log/archive/**/*.log
    MaxDirSearchDepth: 5
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```

### Process multiline logs

Collect historical files containing multiline logs and use regular expressions to combine lines into records.

```yaml
enable: true
global:
  ExcutionTimeout: 1800  # 30-minute timeout
inputs:
  - Type: input_static_file_onetime
    FilePaths:
      - /var/log/history/*.log
    Multiline:
      StartPattern: ^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}
      UnmatchedContentTreatment: single_line
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```

### Filter files

Search up to three levels below `/var/log`. Exclude files whose names start with `debug` or `trace` and skip the two specified directories.

```yaml
enable: true
global:
  ExcutionTimeout: 600  # 10-minute timeout
inputs:
  - Type: input_static_file_onetime
    FilePaths:
      - /var/log/**/*.log
    MaxDirSearchDepth: 3
    ExcludeFiles:
      - "debug*.log"
      - "trace*.log"
    ExcludeDirs:
      - "/var/log/temp"
      - "/var/log/backup"
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```

## Performance tuning

### File paths

* Use specific file paths and avoid overly broad wildcards.
* Set `MaxDirSearchDepth` to limit the depth of directory searches.
* Use `ExcludeDirs` to skip unrelated directories and `ExcludeFiles` to exclude temporary files.

### Memory management

* Split imports into batches based on file size and count. Test the largest batch first.
* Check multiline start and end patterns to avoid combining adjacent records into large blocks.
* Monitor peak collector memory usage, especially for tasks using `whole_file`.

### Concurrency

* Submit batches by directory and monitor CPU, memory, and backlog at the destination.
* Limit the number of large files processed at the same time.
* Set `ExcutionTimeout` based on the time spent reading and sending data in a trial run.

## Requirements and limits for one-time configurations

### Execution and timeouts

1. **Start time.** When LoongCollector loads a valid configuration, it scans files that already exist. Make sure the files are complete and readable before collection.
2. Use the exact spelling `ExcutionTimeout` under `global`. Without this field, the configuration is not recognized as a one-time task. Set an integer from 600 to 604800 seconds. A type error causes a one-week timeout to apply.
3. **Expiration.** The task expires when it times out. Check the output and runtime logs to verify that all files were collected.
4. New tasks read from the beginning of each file. Resuming an unfinished task uses the task's own checkpoint. `TailSizeKB`, `UseAutoFixedTailSize`, and `TailingAllMatchedFiles` do not determine the starting position. By default, changing only the destination does not cause the collector to read completed files again.

### Configuration requirements

1. **Global settings.** Place `ExcutionTimeout` under `global` outside the input plugin.
2. **Location.** Save one-time task configurations in the dedicated directory below.
3. **File integrity.** Leave source files unchanged until collection finishes. Avoid rotation and deletion.
4. **Permissions.** The service account must be able to traverse the directories and read the files.
5. **Resources.** Before importing, check available memory, the open file limit, and throughput at the destination.

### Configuration directory

Choose the path based on the instance's configuration root.

**Default directory**

* Use `conf/onetime_pipeline_config/local/` under the installation directory.
* For example, use `/opt/loongcollector/conf/onetime_pipeline_config/local/`.

**Custom directory**

* Set the configuration root with the `LOONG_CONF_DIR` environment variable.
* Save the configuration in `{LOONG_CONF_DIR}/onetime_pipeline_config/local/`.

**File names**

* The collector supports `.yaml`, `.yml`, and `.json` files.
* Use a descriptive name such as `historical_log_collection.yaml`.

### Limitations

1. **One-time execution.** The reader stops when the task completes. To rerun a task, check the update conditions and `ForceRerunWhenUpdate`.
2. **Configuration isolation.** One-time and continuous configurations use separate directories but share process resources. Avoid reading the same logs with both.
3. **File discovery.** The task scans files only at startup. It skips files added later.
4. **Error handling.** Use runtime logs to diagnose read and delivery errors. Before rerunning the task, check what has already been written to prevent duplicates.

## Comparison with `input_file`

| Feature | input_static_file_onetime | input_file |
| --- | --- | --- |
| Execution mode | One-time | Continuous |
| Use cases | Batch import of historical files | Real-time log monitoring |
| Resource usage | Temporary, released after collection | Ongoing for long-term monitoring |
| File discovery | One scan at startup | Continuous monitoring for changes |
| Processing model | Batch processing for large file sets | Real-time processing for continuous monitoring |
