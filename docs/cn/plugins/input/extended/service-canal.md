# Canal

## 简介

`service_canal` 以复制客户端身份读取 MySQL 二进制日志（Binlog），将变更转换为日志事件。请启用行格式（`ROW`），为采集端分配独立的 `ServerID`。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## 版本

[Beta](../../stability-level.md)

## 版本说明

* 推荐版本：LoongCollector v3.0.5 及以上

## 配置参数

| 参数 | 类型及默认值 | 说明 |
| --- | --- | --- |
| Type | string，必填 | 固定为 `service_canal`。 |
| Host | string，`127.0.0.1` | 数据库地址。 |
| Port | int，3306 | 数据库端口。 |
| User | string，`root` | 建议显式指定[专用复制账号](https://dev.mysql.com/doc/refman/8.4/en/replication-howto-repuser.html)，授权读取所需的日志位置和目标表结构。 |
| Password | string，空 | 数据库密码。可使用[环境变量替换](../../../configuration/collection-config.md)。 |
| Flavor | string，`mysql` | 复制协议类型，也会用于解析 GTID 集合。 |
| ServerID | int，125 | 复制客户端标识，需为正数，且与同一复制拓扑中的其他 ID 不重复。 |
| IncludeTables | string 数组，空 | 匹配 `库名.表名` 的正则表达式。留空表示不限制要包含的表。 |
| ExcludeTables | string 数组，空 | 排除匹配的表，在包含规则之后应用。表名中的点要转义。 |
| StartGTID | string，空 | 已执行的 GTID 集合。服务器支持 GTID 且集合有效时，跳过这些事务，优先于文件位置。 |
| StartBinName | string，空 | 起始 Binlog 文件名，配合 `StartBinLogPos` 使用。 |
| StartBinLogPos | uint32，0 | 起始文件中的事件位置，单位为字节。必须指向合法的事件边界。 |
| StartFromBegining | bool，`false` | 既无检查点又无指定起点时，`true` 跳过查询最新位置，尝试从可用日志的开头读取。配置名保留此拼写。 |
| HeartBeatPeriod | int，60 | 心跳周期，单位为秒。大于等于读取超时时间时调整为其一半，向下取整。 |
| ReadTimeout | int，90 | 读取超时，单位为秒。小于 1 时使用 120 秒。 |
| EnableInsert | bool，`true` | 采集插入事件。 |
| EnableUpdate | bool，`true` | 采集更新事件，旧列值带 `_old_` 前缀。 |
| EnableDelete | bool，`true` | 采集删除事件。 |
| EnableDDL | bool，`false` | 采集 DDL 语句。请勿依赖表名规则过滤 DDL。 |
| EnableGTID | bool，`true` | 在事件中附加 `_gtid_`、`_filename_` 和 `_offset_`。实际复制方式取决于服务端和起始位置。 |
| EnableEventMeta | bool，`false` | 行事件额外包含 `_event_time_`、`_event_log_postion_`、`_event_size_` 和 `_event_server_id_`。位置字段为实现中的原始拼写。 |
| Charset | string，`utf8` | 连接字符集。 |
| TextToString | bool，`false` | 对以字节序列返回的 TEXT 列显式进行字符串转换。 |
| SetToString | bool，`true` | 将 SET 类型的值转换为对应的成员名称。 |
| ByteValueToString | bool，`true` | 将其余字节序列直接转换为字符串。 |
| PackValues | bool，`false` | 将当前列和旧列分别编码为 JSON 字符串 `data` 和 `old_data`，没有内容时对应字段为空字符串。 |
| UseDecimal | bool，`false` | 使用十进制类型解析 DECIMAL，减少浮点转换引入的精度损失。 |

启动时，已有检查点优先于 `Start*` 参数。首次启动时若未指定起点，默认从服务器的最新位置开始。插件只读取 Binlog，不对现有表做全量导出。`EnableXID` 是保留字段，当前实现只统计 XID 事件，不输出独立的事务提交日志。

重连时有例外。遇到 `ERROR 1236`，插件会尝试获取服务端最新的 GTID 集合或 Binlog 位置再启动，可能跳过尚未读取的变更。请核对上次检查点、服务端仍保留的日志和目标端的实际记录，必要时单独补录缺口。此分支的日志可能包含连接配置，请限制读取权限并在分享前脱敏。

## 样例

在隔离的测试数据库 `lc_demo` 中创建一张空表。确保启用了 Binlog，行镜像为 `FULL`。用具备建表和写入权限的测试账号执行 SQL。

```sql
CREATE TABLE lc_demo.titles (
  emp_no INT NOT NULL PRIMARY KEY,
  title VARCHAR(50) NOT NULL
) ENGINE=InnoDB;
```

为 LoongCollector 进程设置 `LC_MYSQL_PASSWORD`。本例使用的专用账号需要全局 `REPLICATION SLAVE`、`REPLICATION CLIENT` 权限和 `lc_demo` 库的 `SELECT` 权限。请限制允许连接的来源。确认账号可以连接且 `ServerID` 未被其他复制客户端使用。将以下配置保存到 `conf/continuous_pipeline_config/local/canal.yaml`。

```yaml
enable: true
inputs:
  - Type: service_canal
    Host: 127.0.0.1
    Port: 3306
    User: lc_reader
    Password: '${LC_MYSQL_PASSWORD}'
    ServerID: 123456
    IncludeTables:
      - '^lc_demo\.titles$'
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

由管理员执行 `SHOW PROCESSLIST`，确认复制连接进入 `Binlog Dump` 状态后再依次执行以下操作，以免错过首次启动前的变更。

如果普通登录成功，但注册复制连接报 `too long 'report-password'`，请检查服务端复制注册字段的长度限制。[go-mysql v1.8.0](https://github.com/go-mysql-org/go-mysql/blob/v1.8.0/replication/binlogsyncer.go#L535-L556) 在注册时发送账号密码。[MySQL 8.0.46 的复制注册结构](https://github.com/mysql/mysql-server/blob/mysql-8.0.46/sql/rpl_source.h#L48)中，该字段[上限为 32 字节](https://github.com/mysql/mysql-server/blob/mysql-8.0.46/sql/sql_const.h#L120)。请为专用账号生成符合服务端限制与组织安全要求的随机密码。

```sql
INSERT INTO lc_demo.titles (emp_no, title) VALUES (101, 'Engineer');
UPDATE lc_demo.titles SET title = 'Senior Engineer' WHERE emp_no = 101;
DELETE FROM lc_demo.titles WHERE emp_no = 101;
```

标准输出应包含三条事件。以下仅列出用于核对的字段。

```json
{"_db_":"lc_demo","_table_":"titles","_event_":"row_insert","emp_no":"101","title":"Engineer"}
{"_db_":"lc_demo","_table_":"titles","_event_":"row_update","emp_no":"101","_old_title":"Engineer","title":"Senior Engineer"}
{"_db_":"lc_demo","_table_":"titles","_event_":"row_delete","emp_no":"101","title":"Senior Engineer"}
```
