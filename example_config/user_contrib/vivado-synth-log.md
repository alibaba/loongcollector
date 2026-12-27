# Vivado 综合日志

[English version](vivado-synth-log.en.md)

## 提供者

[4lex49](https://github.com/4lex49)

## 描述

**Vivado**® 设计套件是 Xilinx 公司开发的一种用于 HDL（Hardware Description Language，硬件描述语言）设计的软件套件。在 FPGA 开发流程中，HDL 设计完毕后，通过 Vivado 提供的相关工具执行**综合**操作，对 HDL 代码进行进一步分析，可将 RTL 转化为门级电路表示。

综合过程中，Vivado 会生成一系列日志，向硬件开发者输出综合状态，报告警告和错误等。这些日志一般记录在综合目录下的 `runme.log` 文件中。

从 Vivado 的 `runme.log` 中筛选带 `[Synth …]` 编号的综合消息。解析级别、编号、正文和可选的源位置。部分消息不带文件路径，或者路径中含空格。

导出时使用不带 BOM 的 UTF-8。以下规则兼容 LF 和 CRLF 行尾。

## 日志输入样例

在[快速开始](../../docs/cn/installation/quick-start.md)的测试实例中单独加载下方 YAML。预先在安装目录中创建 `samples/`，配置生效后向 `./samples/runme.log` 追加以下 UTF-8 文本，最后一行也要带换行符。

```text
WARNING: [Synth 8-6014] Unused element was removed.  [D:/demo project/rtl/top.v:32]
INFO: [Synth 8-6155] done synthesizing module 'Adder'
INFO: [Common 17-206] Exiting Vivado
```

## 日志输出样例

以下 JSON 仅展示[标准输出](../../docs/cn/plugins/flusher/extended/flusher-stdout.md)中的业务字段。`Common` 消息被过滤。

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

## 采集配置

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

如果使用虚拟机共享目录，请将 `FilePaths` 改为采集器所在系统中实际可读的路径，并验证文件更新和轮转是否能被及时发现。
