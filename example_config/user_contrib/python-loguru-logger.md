# Python Loguru 日志

[English version](python-loguru-logger.en.md)

## 提供者

[`cangkui`](https://github.com/cangkui)

## 描述

在许多 Python 应用程序中，开发者使用 `loguru.logger` 记录日志。以下以使用 Supervisor 部署的 Flask Web 应用为例。

本例按时间前缀合并 Python 异常堆栈，并提取时间、级别、模块、函数、行号和消息。使用 Supervisor 时，先确认 `stdout_logfile` 或 `stderr_logfile` 的实际位置。如果进程直接写文件，请避免同时采集重定向输出。

以下 Python 代码展示对应的日志格式。请在独立的测试环境中安装 `loguru`，预先创建 `samples/`。如果直接运行这段代码，请在测试目录执行并让采集器读取该目录下的文件。也可以跳过这一步，直接使用下方固定样本。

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

## 日志输入样例

在[快速开始](../../docs/cn/installation/quick-start.md)的测试实例中单独加载下方 YAML。预先在安装目录中创建 `samples/`，配置生效后向 `./samples/loguru.log` 追加以下 UTF-8 文本，最后一行也要带换行符。末条多行记录可能需要等待刷新。

```text
2023-07-05 14:39:22.086 | ERROR    | app.api:handle:16 - invalid request
Traceback (most recent call last):
  File "app.py", line 15, in handle
ValueError: missing id
```

## 日志输出样例

以下 JSON 仅展示[标准输出](../../docs/cn/plugins/flusher/extended/flusher-stdout.md)中的业务字段。运行代码生成的时间、模块名、行号和堆栈以实际运行结果为准。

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

## 采集配置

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
