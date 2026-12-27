# Vivado synthesis logs

[Chinese version](vivado-synth-log.md)

## Contributor

[4lex49](https://github.com/4lex49)

## Description

The **Vivado**® Design Suite from Xilinx supports hardware description language (HDL) design. In an FPGA development workflow, engineers use Vivado tools to run **synthesis** after completing the HDL design. Synthesis analyzes the HDL code and can convert register-transfer level (RTL) descriptions into gate-level circuits.

During synthesis, Vivado reports progress, warnings, and errors to hardware developers. It usually writes these messages to `runme.log` in the synthesis directory.

Select synthesis messages with a `[Synth …]` identifier from the Vivado `runme.log` file. Parse the severity, identifier, message, and optional source location. Some messages omit the file path, and some paths contain spaces.

Export the log as UTF-8 without a BOM. The following rules accept LF and CRLF line endings.

## Sample input

Use an isolated [test installation](../../docs/en/installation/quick-start.md). Create `samples/` in the installation directory and load the YAML below. Once the configuration takes effect, append the following UTF-8 text to `./samples/runme.log`. End the last line with a newline.

```text
WARNING: [Synth 8-6014] Unused element was removed.  [D:/demo project/rtl/top.v:32]
INFO: [Synth 8-6155] done synthesizing module 'Adder'
INFO: [Common 17-206] Exiting Vivado
```

## Sample output

The JSON below shows only the application fields from [standard output](../../docs/en/plugins/flusher/extended/flusher-stdout.md). The filter drops `Common` messages.

```json
[
  {
    "log_type": "WARNING",
    "log_id": "Synth 8-6014",
    "message": "Unused element was removed.",
    "source_location": "D:/demo project/rtl/top.v:32"
  },
  {
    "log_type": "INFO",
    "log_id": "Synth 8-6155",
    "message": "done synthesizing module 'Adder'"
  }
]
```

## Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/runme.log
processors:
  - Type: processor_filter_regex
    Include:
      content: '^[A-Z ]+: \[Synth \d+-\d+\] '
  - Type: processor_regex
    SourceKey: content
    Regex: '^([A-Z ]+): \[(Synth \d+-\d+)\] (.*?)(?:\s+\[([^\]]+)\])?\r?$'
    Keys: [log_type, log_id, message, source_location]
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

If you use a shared directory in a virtual machine, set `FilePaths` to a path the collector can read on its own system. Check that the collector detects file updates and rotation promptly.
