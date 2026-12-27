# Collect script output

## Overview

[`input_command`](https://github.com/alibaba/loongcollector/blob/main/plugins/input/command/input_command.go) writes a script to a local file, runs it periodically with the selected interpreter and collects stdout as logs. The default [plugin list](https://github.com/alibaba/loongcollector/blob/main/plugins.yml) includes this plugin only in Linux builds.

Restrict configuration changes to trusted users. Scripts are stored on disk and inherit the collector's environment. Startup logs may also contain `ScriptContent`. Use a non-root account with limited permissions. Never embed secrets in scripts or print the entire process environment. Running the script as the same non-root user as the collector avoids a user switch. To use another account, the collector needs permission to switch UIDs and GIDs, and the target account must have access to the script and its parent directories.

The plugin stores scripts in `scripts/` under the configuration root. The default script directory is `conf/scripts/`. The collector needs permission to create directories and write files. The plugin requests mode `0755` for new directories and scripts, subject to the process `umask`. Restrict access to the parent directories. If the configuration directory is read-only, provide a separate writable mount for `scripts/`. The script filename combines the pipeline name and the file extension. `bash` and `shell` both use `.sh`, and `python2` and `python3` both use `.py`. Give each script its own pipeline name to prevent overwrites.

Use read-only scripts and avoid starting background processes. On timeout, the plugin sends termination signals only to the interpreter process. Child processes can keep running and may delay completion if they inherit the output pipes. If you stop or reload the pipeline between runs, the [timer](../../../developer-guide/plugin-development/extended-plugins/how-to-write-input-plugins.md#metricinput) may run the script once more before exiting. Do not rely on a fixed number of runs. Keep software installation and changes to application data out of these scripts.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## Stability

[Alpha](../../stability-level.md)

## Recommended version

* Use iLogtail v1.7.1 or later.

## Configuration parameters

### Basic parameters

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| Type | string | Yes | Set to `input_command`. |
| ScriptType | string | Yes | Supports `bash`, `shell`, `python2` and `python3`. Choose a maintained interpreter for new scripts. |
| User | string | Yes | Existing local non-root user that runs the script. |
| ScriptContent | string | Yes | Nonempty script content, up to 512 KiB before decoding. |
| ContentEncoding | string | No | Defaults to `PlainText`. The `Base64` option uses standard Base64 encoding. Anyone with read access to the configuration can decode it. |
| CmdPath | string | No | Interpreter path. Defaults to `/usr/bin/bash`, `/usr/bin/sh`, `/usr/bin/python2` and `/usr/bin/python3` respectively for the script types above. Verify that the file exists and is executable. |
| IntervalMs | int | No | Scheduling interval in milliseconds. When specified, overrides the global `InputIntervalMs`. Set both the execution interval and the timeout explicitly. |
| TimeoutMilliSeconds | int | No | Defaults to 3000 milliseconds. The plugin caps it at `IntervalMs` or at 5000 milliseconds if no interval is specified. |
| Environments | []string | No | Additional environment variables, each in `NAME=value` format. By default, scripts inherit the collector's environment. |
| LineSplitSep | string | No | Trims leading and trailing whitespace from stdout, then splits it on the specified string. By default the separator is empty and all output forms one log. Use `"\n"` to split on newlines. |
| IgnoreError | bool | No | The plugin discards the output if the command fails, times out or writes non-whitespace text to stderr. The default `false` returns an error and raises an alarm. Some alarms include stdout and stderr. Setting this to `true` suppresses the errors and alarms, but the output is still discarded. |

### Output fields

| Parameter | Type | Description |
| --- | --- | --- |
| content | Byte string | Script stdout. The example parses it into a string field named `message`. |
| script_md5 | string | MD5 digest of the decoded script content for identifying script versions. A trailing newline affects the digest. |

On Linux, run the following command as a non-root user. Save one of the configurations below in the test instance's pipeline configuration directory, then start the collector from the same terminal. If the collector is already running, restart it with the new environment variable. Check that the interpreter is installed and `conf/scripts/` is writable. Keep credentials out of your test data.

```bash
export LC_SCRIPT_USER="$(id -un)"
```

* Configuration 1 runs a shell script.

```yaml
enable: true
inputs:
  - Type: input_command
    User: '${LC_SCRIPT_USER}'
    ScriptType: shell
    CmdPath: /bin/sh
    IntervalMs: 5000
    ScriptContent: |-
      printf '%s\n' 'hello from shell'
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^(.*)$'
    Keys: [message]
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

Each run produces one log with `message` set to `hello from shell`.

* Configuration 2 collects Python 3 output line by line.

```yaml
enable: true
inputs:
  - Type: input_command
    User: '${LC_SCRIPT_USER}'
    ScriptType: python3
    IntervalMs: 5000
    ScriptContent: |-
      print("first line")
      print("second line")
    LineSplitSep: "\n"
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^(.*)$'
    Keys: [message]
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

Each run produces two logs with `message` values of `first line` and `second line`.

* Configuration 3 passes one environment variable to the script.

```yaml
enable: true
inputs:
  - Type: input_command
    User: '${LC_SCRIPT_USER}'
    ScriptType: python3
    IntervalMs: 5000
    ScriptContent: |-
      import os
      print(os.environ["DEMO_MODE"])
    Environments:
      - "DEMO_MODE=preview"
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^(.*)$'
    Keys: [message]
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

Each run produces one log with `message` set to `preview`.
