# Journal 日志

## 简介

[`service_journal`](https://github.com/alibaba/loongcollector/blob/main/plugins/input/journal/input_journal.go) 从 Linux 的 systemd Journal 读取二进制日志，将每条记录及其字段转换成一个日志事件。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## 版本

[Stable](../../stability-level.md)

### 功能

* 指定首次读取位置，定期保存游标，重启时从检查点恢复。
* 按 systemd 单元、日志标识符或字段筛选记录，支持采集内核日志。
* 将优先级和设施编号解析为易读的名称。
* 从容器读取只读挂载的宿主机 Journal。

### 相关限制

* 仅适用于 Linux。运行环境需要提供 `libsystemd`，采集进程需有权读取目标 Journal。
* Journal 可能包含命令行、用户信息和其他敏感内容。请限制读取范围，按需保留字段，避免将完整记录输出到共享日志。

### 适用场景

将选定的服务日志和内核事件发送到下游存储，供检索、分析或设置告警。告警规则和保留周期需要在相应系统中另行配置。插件不会清理本机日志。

## 版本说明

* 推荐版本：iLogtail v1.0.27 及以上

## 配置参数

| 参数 | 类型，默认值 | 说明 |
| - | - | - |
| Type | string，必填 | 固定为 `service_journal`。 |
| JournalPaths | string 数组，空 | 留空时打开本机 Journal。可指定一个日志目录或一个及以上 Journal 文件。 |
| SeekPosition | string，`tail` | 无检查点时的起始位置。`head` 从现存记录开头读取，`tail` 只读取新记录。 |
| Kernel | bool，`true` | 指定 `Units` 时是否同时添加内核日志匹配条件。 |
| Units | []string，`[]` | 需要采集的 systemd 单元，例如 `sshd.service`。留空时不按单元过滤。 |
| ParseSyslogFacility | bool，`false` | 将数字型 `SYSLOG_FACILITY` 转换为名称，例如 `1` 对应 `user`。 |
| ParsePriority | bool，`false` | 将数字型 `PRIORITY` 转换为等级名称，见下表。 |
| UseJournalEventTime | bool，`false` | 使用 Journal 记录中的事件时间。默认使用采集时间。 |
| CursorFlushPeriodMs | int，5000 | 保存游标的间隔，单位为毫秒。已有游标时优先从检查点恢复。 |
| ResetIntervalSecond | int，3600 | 重新打开 Journal 以释放内存的间隔，单位为秒。建议使用正数。 |
| Identifiers | []string，`[]` | 按 `SYSLOG_IDENTIFIER` 过滤，例如 `["lc-docs"]`。 |
| MatchPatterns | []string，`[]` | 添加 Journal 字段匹配条件，例如 `["_TRANSPORT=kernel"]`。 |

`Units` 中的各个单元、`MatchPatterns` 中的各个条件和 `Identifiers` 中的各个标识符按[逻辑或](https://www.freedesktop.org/software/systemd/man/latest/sd_journal_add_match.html)组合。任一条件匹配就会采集。设置 `Units` 后，默认还采集内核日志。例如，同时配置 `Units: [sshd.service]` 和 `Identifiers: [lc-docs]` 会额外采集其他单元中标识符为 `lc-docs` 的记录。

只想采集某个单元的相关日志时，请指定完整单元名，设置 `Kernel: false` 并省略其他筛选项。[单元筛选](https://github.com/alibaba/loongcollector/blob/main/plugins/input/journal/unit.go)还包括 systemd 等进程发出的相关记录。如果只需要该单元进程写入的记录，可以单独设置 `MatchPatterns: ["_SYSTEMD_UNIT=sshd.service"]`。单元名通配符在打开 Journal 时按已有值展开。如果没有匹配项且没有其他有效条件，可能采集全部可读记录。

没有检查点且从 `tail` 启动时，请先确认筛选条件能匹配至少一条已有记录。可按样例 1 在加载配置前写入一条匹配的准备日志。若没有匹配的历史记录，即使日志中出现 `Seek to [tail] successful`，插件也可能持续读不到新记录。在 Ubuntu 24.04 上使用 v3.4.4 验证时，插件定时重新打开 Journal 后只收到了此后写入的记录，未补采重开前的记录。请写入新的测试日志并核对实际输出。若改用 `head`，请先评估历史数据量和重复采集的影响。

`CursorSeekFallback` 当前不生效。已有检查点时，插件使用保存的游标，即使定位失败，也不会按 `SeekPosition` 自动切换到 Journal 开头或末尾。请检查采集器日志并核对实际收到的记录。

启用 `ParsePriority` 后的映射如下。

| 优先级 | 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 名称 | emergency | alert | critical | error | warning | notice | informational | debug |

## 样例

### 样例 1

在启用了 systemd Journal 的 Linux 测试机上，仅采集标识符为 `lc-docs` 的记录。首次启动时默认从末尾开始。为确保匹配条件下已有一条可定位的记录，先在节点上写入一条准备日志。两个样例应分别使用新的采集配置进行验证。

```bash
logger -t lc-docs -p user.info 'journal-docs-seed'
for attempt in 1 2 3 4 5; do
  if journalctl -t lc-docs -n 1 --no-pager -o cat | grep -Fx 'journal-docs-seed'; then
    break
  fi
  sleep 1
done
```

Journal 异步写入。确认命令返回 `journal-docs-seed` 后，再加载采集配置。若未看到该行，请检查 Journal 的写入状态和当前账号的读取权限。

```yaml
enable: true
inputs:
  - Type: service_journal
    Identifiers: ["lc-docs"]
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

确认日志中出现 `Seek to [tail] successful` 后，写入新的测试日志。

```bash
logger -t lc-docs -p user.info 'journal-docs-check'
for attempt in 1 2 3 4 5; do
  if journalctl -t lc-docs -n 1 --no-pager -o cat | grep -Fx 'journal-docs-check'; then
    break
  fi
  sleep 1
done
```

对照 `journalctl` 和采集器标准输出中的 `MESSAGE`。以下仅展示部分字段。`timestamp` 是纳秒时间戳，默认使用采集时间。`_realtime_timestamp_` 是 Journal 记录的微秒时间戳。若启用输出插件的 `Tags`，组信息会单独输出。

```json
{
  "eventType": "log",
  "timestamp": 1735689600123456000,
  "MESSAGE": "journal-docs-check",
  "PRIORITY": "6",
  "SYSLOG_IDENTIFIER": "lc-docs",
  "_realtime_timestamp_": "1735689600100000"
}
```

### 样例 2

在 Kubernetes 中使用 DaemonSet 读取节点 Journal 时，先确认节点实际使用的目录。持久化日志通常位于 `/var/log/journal`，易失日志通常位于 `/run/log/journal`。[Kubernetes 快速开始](../../../installation/start-with-k8s.md)中的 Pod 日志挂载不能直接用于此示例。

在 DaemonSet 的 `spec.template.spec.volumes` 中为实际目录添加 `hostPath` 卷，并在采集器容器的 `volumeMounts` 中以 `readOnly: true` 挂载到 `/logtail_host/var/log/journal`。确保容器有读取权限，且 `JournalPaths` 指向容器内的挂载点。以下示例只保留测试需要的字段，并使用原始事件时间。

```yaml
enable: true
inputs:
  - Type: service_journal
    JournalPaths:
      - /logtail_host/var/log/journal
    Identifiers: ["lc-docs"]
    ParsePriority: true
    ParseSyslogFacility: true
    UseJournalEventTime: true
processors:
  - Type: processor_pick_key
    Include:
      - MESSAGE
      - PRIORITY
      - SYSLOG_FACILITY
      - SYSLOG_IDENTIFIER
      - _realtime_timestamp_
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

在节点上先执行样例 1 的准备命令，再加载配置，最后写入 `journal-docs-check` 测试日志。检查该节点上采集器容器的标准输出。以下为字段节选，`timestamp` 应等于 `_realtime_timestamp_` 对应的微秒数乘以 1000。

```json
{
  "eventType": "log",
  "timestamp": 1735689600100000000,
  "MESSAGE": "journal-docs-check",
  "PRIORITY": "informational",
  "SYSLOG_FACILITY": "user",
  "SYSLOG_IDENTIFIER": "lc-docs",
  "_realtime_timestamp_": "1735689600100000"
}
```
