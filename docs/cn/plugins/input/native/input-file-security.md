# input_file_security 插件

## 简介

`input_file_security` 使用 eBPF 探针记录文件读写、截断和内存映射等事件。

请使用支持 eBPF 的 Linux x86-64 主机。默认环境检查要求内核版本至少为 4.19。请确认 BTF、驱动和运行权限可用，并检查采集器日志。实例开关 `enable_ebpf_file_secure` 默认开启。该输入是全局单例，请单独配置。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## 版本

[Beta](../../stability-level.md)

## 版本说明

* 推荐版本：LoongCollector v3.1.6 及以上

## 配置参数

| **参数** | **类型** | **是否必填** | **默认值** | **说明** |
| --- | --- | --- | --- | --- |
| Type | string | 是 | / | 固定为 `input_file_security`。 |
| ProbeConfig | object | 否 | 空 | 探针过滤设置。省略时不按文件路径过滤。 |
| ProbeConfig.FilePathFilter | string 数组 | 否 | 空 | 路径前缀列表，匹配任一前缀即可。插件会去重，默认最多保留 64 个不同的前缀。 |

过滤器按路径前缀的字节匹配。当前驱动最多使用前 255 字节，超出的部分会被截断。请尽量使用短且能唯一标识目标目录或文件的前缀。要匹配一个目录下的文件，请在目录名后保留 `/`，例如 `/var/log/app/`，避免同时匹配 `/var/log/app-test/`。

配置类型错误可能只产生告警，并导致路径过滤失效。请先在隔离环境核对日志中的告警和实际输出范围。事件可能包含命令行参数，不能依靠此过滤器隔离敏感数据。

## 输出格式

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| call\_name | string | 操作或探针名称，包括 `read`、`write`、`security_file_permission`、`security_path_truncate` 和 `security_mmap_file`。 |
| file.path | string | 文件完整路径 |

其他字段参见 [input_process_security 插件](input-process-security.md)。

## 样例

### 采集文件安全事件

* 输入

加载下方配置后，在测试机上创建临时文件并写入一行。测试仅使用本次创建的文件。

```bash
test_file="$(mktemp /tmp/loongcollector-file-demo.XXXXXXXX)"
printf 'example\n' >> "$test_file"
cat "$test_file"
rm "$test_file"
```

* 采集配置

```yaml
enable: true
inputs:
  - Type: input_file_security
    ProbeConfig:
      FilePathFilter:
        - /tmp/loongcollector-file-demo.
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```

* 输出

在写入事件中核对 `file.path` 和 `call_name`。文件名后缀与本次生成的临时文件一致。以下仅展示部分字段。

```json
{
  "file.path": "/tmp/loongcollector-file-demo.a1b2c3d4",
  "call_name": "write"
}
```
