# 脚本输出采集

## 简介

[`input_command`](https://github.com/alibaba/loongcollector/blob/main/plugins/input/command/input_command.go) 将脚本保存到本机文件，定期调用指定解释器，将标准输出采集为日志。默认[插件清单](https://github.com/alibaba/loongcollector/blob/main/plugins.yml)仅在 Linux 构建中包含此插件。

只允许受信任的人员修改配置。脚本会写入磁盘并继承采集器的环境变量，启动日志也可能包含 `ScriptContent`。请使用权限受限的非 root 账号，不要在脚本中嵌入密钥或打印整个进程环境。使用与采集器相同的非 root 账号时，无需切换用户。若使用其他账号，采集器需要切换 UID 和 GID 的权限，目标账号需要有权访问脚本及其上级目录。

插件将脚本写入配置根目录下的 `scripts/`，默认为 `conf/scripts/`。采集器必须能创建目录并写入文件。插件按 `0755` 创建新目录和脚本，实际权限受 `umask` 影响。请限制无关账号对上级目录的访问。配置目录只读时，请为 `scripts/` 单独提供可写挂载。脚本文件名由采集配置名和扩展名决定。`bash` 与 `shell` 共用 `.sh`，`python2` 与 `python3` 共用 `.py`。每个脚本应使用独立的采集配置名，以免同名文件相互覆盖。

请使用只读脚本，避免启动后台进程。超时后插件只向解释器进程发送终止信号。子进程可能继续运行，若继承了输出管道，还可能推迟本次采集结束。若在等待下次执行时停止或重载采集配置，[定时器](../../../developer-guide/plugin-development/extended-plugins/how-to-write-input-plugins.md#metricinput)可能在退出前再执行一次脚本。不要依赖固定的执行次数，也不要在脚本中安装软件或修改业务数据。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## 版本

[Alpha](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.7.1 及以上

## 配置参数

### 基础参数

| 参数 | 类型 | 是否必选 | 说明 |
| --- | --- | --- | --- |
| Type | string | 是 | 固定为 `input_command`。 |
| ScriptType | string | 是 | 支持 `bash`、`shell`、`python2` 和 `python3`。新脚本优先使用受支持的解释器。 |
| User | string | 是 | 执行脚本的本机非 root 用户，必须已存在。 |
| ScriptContent | string | 是 | 非空脚本内容，解码前最多 512 KiB。 |
| ContentEncoding | string | 否 | 默认为 `PlainText`。选择 `Base64` 时使用标准 Base64 编码，任何能读取配置的人都可以解码。 |
| CmdPath | string | 否 | 解释器路径。按上述脚本类型分别默认为 `/usr/bin/bash`、`/usr/bin/sh`、`/usr/bin/python2`、`/usr/bin/python3`。请确认文件存在且可执行。 |
| IntervalMs | int | 否 | 调度间隔，单位为毫秒。显式设置后覆盖全局 `InputIntervalMs`。建议同时指定执行间隔和超时。 |
| TimeoutMilliSeconds | int | 否 | 默认 3000 毫秒。超过插件的 `IntervalMs` 时按后者截断。未显式设置间隔时，插件用 5000 毫秒作为超时上限。 |
| Environments | []string | 否 | 附加环境变量，每项为 `名称=值`。默认继承采集器的环境变量。 |
| LineSplitSep | string | 否 | 先去除标准输出首尾空白，再按指定字符串拆分。默认为空，整段输出作为一条日志。用 `"\n"` 按换行符拆分。 |
| IgnoreError | bool | 否 | 命令失败、超时或去除首尾空白后的标准错误非空时，插件均丢弃本次输出。默认 `false`，返回错误并告警，部分告警会包含标准输出和标准错误。设为 `true` 仅抑制这些错误和告警，不会保留输出。 |

### 生成参数

| 参数 | 类型 | 说明 |
| --- | --- | --- |
| content | 字节串 | 脚本的标准输出，示例将其解析为字符串字段 `message`。 |
| script_md5 | string | 解码后脚本内容的 MD5 摘要，用于识别脚本版本。末尾换行也会影响摘要。 |

在 Linux 上以非 root 账号执行以下命令，任选一份配置保存到测试实例的采集配置目录，再从同一个终端启动采集器。已运行的实例需要带上新的环境变量重启。请先确认解释器已安装且 `conf/scripts/` 可写，测试数据中不要包含凭证。

```bash
export LC_SCRIPT_USER="$(id -un)"
```

* 采集配置 1，执行 Shell 脚本。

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

每次执行产生一条日志，`message` 为 `hello from shell`。

* 采集配置 2，按行采集 Python 3 的输出。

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

每次执行产生两条日志，`message` 分别为 `first line` 和 `second line`。

* 采集配置 3，向脚本传递单个环境变量。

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

每次执行产生一条日志，`message` 为 `preview`。
