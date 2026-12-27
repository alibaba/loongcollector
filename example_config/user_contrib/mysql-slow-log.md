# MySQL 慢查询日志

[English version](mysql-slow-log.en.md)

## 描述

MySQL 慢查询日志（slow query log）记录执行时间较长的 SQL 查询语句和相关性能指标。通过分析这些查询，数据库管理员和开发人员可以识别潜在的性能瓶颈，改进查询的执行计划、索引设计和数据库配置，从而提升系统的响应性能和效率。

本例以 `# Time:` 为记录起点，合并多行文本，提取查询耗时、锁等待时间、返回行数和扫描行数等字段。`query_sql` 保留统计行之后的全部文本，包括 `SET timestamp` 和跨行 SQL。

示例匹配下方三行固定格式的头部，允许主机名为空。启用扩展统计或改变日志格式时需要修改匹配规则。慢查询原文可能包含业务数据，应用到实际环境前请按需脱敏。

### 日志输入样例

在[快速开始](../../docs/cn/installation/quick-start.md)的测试实例中单独加载下方 YAML。预先在安装目录中创建 `samples/`，配置生效后向 `./samples/mysql-slow.log` 追加以下 UTF-8 文本，最后一行也要带换行符。末条多行记录可能需要等待刷新。

```text
# Time: 2023-08-02T16:48:16.725524Z
# User@Host: demo[demo] @  [192.0.2.10]  Id: 58839292
# Query_time: 2.598145  Lock_time: 0.000063 Rows_sent: 2  Rows_examined: 1856543
SET timestamp=1690994896;
SELECT id
FROM example_table LIMIT 2;
```

### 日志输出样例

以下 JSON 仅展示[标准输出](../../docs/cn/plugins/flusher/extended/flusher-stdout.md)中的业务字段。

```json
{
  "start_time": "2023-08-02T16:48:16.725524Z",
  "user": "demo",
  "user_ip": "192.0.2.10",
  "thread_id": "58839292",
  "query_time": "2.598145",
  "lock_time": "0.000063",
  "rows_sent": "2",
  "rows_examined": "1856543",
  "query_sql": "SET timestamp=1690994896;\nSELECT id\nFROM example_table LIMIT 2;"
}
```

## 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/mysql-slow.log
    Multiline:
      StartPattern: '^# Time: .*'
    FlushTimeoutSecs: 5
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^# Time: (\S+)\n# User@Host: [^\n\[]*\[([^\]]*)\] @\s*(\S*?)\s*\[([^\]]*)\]\s+Id:\s+(\d+)\n# Query_time:\s+([\d.]+)\s+Lock_time:\s+([\d.]+)\s+Rows_sent:\s+(\d+)\s+Rows_examined:\s+(\d+)\n([\s\S]+)$'
    Keys: [start_time, user, user_host, user_ip, thread_id, query_time, lock_time, rows_sent, rows_examined, query_sql]
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```
