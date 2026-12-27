# SQL Server 查询

## 简介

`service_mssql` 定期执行 SQL Server 查询，将结果的每一行转换为一条日志。列值以字符串输出，SQL NULL 转为字符串 `"null"`。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## 版本

[Beta](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.2.0 及以上

## 配置参数

| 参数 | 类型，默认值 | 说明 |
| --- | --- | --- |
| Type | string，必填 | 固定为 `service_mssql`。 |
| Address | string，`127.0.0.1` | 数据库主机地址，不带端口。 |
| Port | int，1433 | 数据库端口。 |
| User | string，`root` | 数据库账号。请显式指定仅有目标数据读取权限的账号。 |
| Password | string，空 | 数据库密码。示例从进程环境变量读取，请限制配置和运行日志的访问权限。 |
| DataBase | string，空 | 要连接的数据库名称。 |
| DialTimeOutMs | int，5000 | 建立连接的超时时间，单位为毫秒，传给驱动时换算为整秒。 |
| ReadTimeOutMs | int，5000 | 换算为整秒后传给驱动的 `connection timeout`。此项不能限制单条查询的执行时间。 |
| ConnectionRetryTime | int，3 | 初始化时尝试打开连接的次数。预编译 SQL 失败会直接结束尝试。 |
| ConnectionRetryWaitMs | int，5000 | 打开连接失败后的等待时间，单位为毫秒。 |
| StateMent | string，必填 | 单条查询。启用检查点时用 `?` 接收上次保存的列值，例如 `WHERE id > ? ORDER BY id`。 |
| ColumnsHash | map[string]string，空 | 从查询结果列名到输出字段名的映射。 |
| IntervalMs | int，0 | 同步间隔，单位为毫秒。请显式设置为正整数，避免持续发起查询。 |
| Limit | bool，`false` | 是否分页。启用并指定正数 `PageSize` 后，插件追加 [`OFFSET ... ROW FETCH NEXT ... ROW ONLY`](https://learn.microsoft.com/sql/t-sql/queries/select-order-by-clause-transact-sql)。请按唯一键排序，并省略结尾的分号。 |
| PageSize | int，0 | 每页行数。仅在 `Limit: true` 且该值大于 0 时生效。 |
| MaxSyncSize | int，0 | 分页时每轮同步的行数阈值，0 表示不限。读完一页才判断，实际行数可能超过阈值。 |
| CheckPoint | bool，`false` | 是否按检查点增量查询。关闭时每轮重新执行相同的查询。 |
| CheckPointColumn | string，空 | 启用检查点时指定结果中的列名。如果使用 `ColumnsHash`，填写映射后的字段名。 |
| CheckPointColumnType | string，空 | 检查点类型标识，如 `int` 或 `time`。恢复时比对列名和类型，保存的值按字符串传给驱动。 |
| CheckPointStart | string，空 | 未找到匹配的检查点时传入的初始值，必须与查询条件兼容。 |
| CheckPointSavePerPage | bool，`false` | 分页时是否每页保存一次检查点，默认在本轮分页结束后保存。 |

插件使用查询结果**最后一行**的指定列值更新检查点。请选择非空、唯一、严格递增且按提交顺序可见的列，按该列升序查询。排序不稳定、相同时间戳或迟到的行都可能造成漏采。使用 `MaxSyncSize` 截断一轮查询时，请同时配置检查点，否则可能反复读取开头几页。

当前实现无法在正常读文件成功时通过 `PasswordPath` 或 `StateMentPath` 加载值，请使用 `Password` 和 `StateMent`。当前插件的连接串使用 `encrypt=disable`，仅在满足数据保护要求的受控环境中使用。

请同时为第一列和检查点列选择不含敏感信息的标识。未指定检查点列时，插件使用第一列。如果启用了检查点但找不到指定列，插件会记录 `no checkpoint column` 告警并回退到第一列，可能造成漏读或重复读取。请在首次运行后核对列名和检查点值。

`CheckPoint: false` 只关闭按检查点增量查询。查询有结果时，当前实现仍可能保存检查点，并在运行日志中记录最后一行的对应列值。请限制日志和检查点文件的访问权限。

## 样例

在独立的 `collector_demo` 测试库内运行以下建表语句。为 `collector_reader` 账号授予读取该表所需的权限，并在启动采集器前设置 `LOONG_MSSQL_PASSWORD`。请先确认能使用该账号查询表中的三条记录。

* 测试数据

```sql
CREATE TABLE dbo.collector_example (
  id bigint IDENTITY(1, 1) PRIMARY KEY,
  message nvarchar(128) NOT NULL
);
INSERT INTO dbo.collector_example (message) VALUES (N'first'), (N'second'), (N'third');
```

* 采集配置

```yaml
enable: true
inputs:
  - Type: service_mssql
    Address: 127.0.0.1
    Port: 1433
    DataBase: collector_demo
    User: collector_reader
    Password: "${LOONG_MSSQL_PASSWORD}"
    IntervalMs: 5000
    StateMent: "SELECT id, message FROM dbo.collector_example WHERE id > ? ORDER BY id"
    Limit: true
    PageSize: 2
    CheckPoint: true
    CheckPointColumn: id
    CheckPointColumnType: int
    CheckPointStart: "0"
    CheckPointSavePerPage: true
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出

从空检查点开始时，第一轮查询分两页返回三条日志。以下仅展示第一条日志的业务字段。

```json
{
  "id": "1",
  "message": "first"
}
```

向表中再插入一行，下一轮应仅输出新增行。使用相同配置重启时，请保留检查点目录。
