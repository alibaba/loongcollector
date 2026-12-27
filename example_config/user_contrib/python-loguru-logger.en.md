# Python Loguru logs

[Chinese version](python-loguru-logger.md)

## Contributor

[`cangkui`](https://github.com/cangkui)

## Description

Many Python developers use `loguru.logger` for logging. This example uses a Flask web application deployed with Supervisor.

This example uses a timestamp prefix to group Python exception stack traces and extracts the timestamp, severity, module, function, line number, and message. If you use Supervisor, check the actual path of `stdout_logfile` or `stderr_logfile`. If the process writes directly to a file, avoid collecting the same entries from redirected output.

The Python code below illustrates the log format. Install `loguru` in an isolated test environment and create `samples/` first. If you run this code, run it from the test directory and configure the collector to read the file there. You can also skip this step and use the fixed sample below.

```python
from loguru import logger

logger.remove()
logger.add(
    "samples/loguru.log",
    format="{time:YYYY-MM-DD HH:mm:ss.SSS} | {level: <8} | {name}:{function}:{line} - {message}",
    encoding="utf-8",
    diagnose=False,
)
try:
    raise ValueError("missing id")
except ValueError:
    logger.exception("invalid request")
```

## Sample input

Use an isolated [test installation](../../docs/en/installation/quick-start.md). Create `samples/` in the installation directory and load the YAML below. Once the configuration takes effect, append the following UTF-8 text to `./samples/loguru.log`. End the last line with a newline. Allow time for the collector to flush the last multiline event.

```text
2023-07-05 14:39:22.086 | ERROR    | app.api:handle:16 - invalid request
Traceback (most recent call last):
  File "app.py", line 15, in handle
ValueError: missing id
```

## Sample output

The JSON below shows only the application fields from [standard output](../../docs/en/plugins/flusher/extended/flusher-stdout.md). The timestamp, module name, line number, and stack trace will vary when you run the code.

```json
{
  "time": "2023-07-05 14:39:22.086",
  "severity": "ERROR",
  "module": "app.api",
  "function": "handle",
  "line": "16",
  "message": "invalid request\nTraceback (most recent call last):\n  File \"app.py\", line 15, in handle\nValueError: missing id"
}
```

## Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/loguru.log
    Multiline:
      StartPattern: '^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\.\d{3} \| .*'
    FlushTimeoutSecs: 5
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^(\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\.\d{3}) \| (\S+)\s+\| ([^:\n]+):([^:\n]+):(\d+) - ([\s\S]*)$'
    Keys: [time, severity, module, function, line, message]
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```
