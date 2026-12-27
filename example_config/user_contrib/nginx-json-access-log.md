# Nginx JSON 访问日志

[English version](nginx-json-access-log.en.md)

## 描述

Nginx 可以将访问日志配置为 JSON 格式以输出结构化日志。如果内层的 JSON 对象被序列化为字符串，可以通过下列配置进行展开。

本例在访问日志中保存一个包含 JSON 字符串的 `data` 字段。第一次解析外层对象，第二次展开 `data`，为子字段添加 `data.` 前缀。

以下指令放在 Nginx 的 `http` 块中。用 `map` 生成固定的测试字段，`escape=json` 负责转义该字段中的双引号。实际接入时，将 YAML 的 `FilePaths` 改为 `access_log` 指定的同一绝对路径，确认目标目录存在、Nginx 可写且采集器可读。下方固定样本可独立使用，无需启动 Nginx。不要直接记录可能含凭证的请求头或请求正文。

```nginx
map $request_method $sample_data {
    default '{"route":"other"}';
    GET     '{"route":"read"}';
}
log_format sample_json escape=json
    '{"@timestamp":"$time_iso8601","method":"$request_method",'
    '"status":"$status","data":"$sample_data"}';
access_log /var/log/nginx/example-access.log sample_json;
```

### 日志输入样例

在[快速开始](../../docs/cn/installation/quick-start.md)的测试实例中单独加载下方 YAML。预先在安装目录中创建 `samples/`，配置生效后向 `./samples/nginx-access.log` 追加以下 UTF-8 文本，最后一行也要带换行符。

```text
{"@timestamp":"2023-08-24T21:31:52+08:00","method":"GET","status":"200","data":"{\"route\":\"read\"}"}
```

### 日志输出样例

以下 JSON 仅展示[标准输出](../../docs/cn/plugins/flusher/extended/flusher-stdout.md)中的业务字段。

```json
{
  "@timestamp": "2023-08-24T21:31:52+08:00",
  "method": "GET",
  "status": "200",
  "data.route": "read",
  "utc_time": "2023-08-24T13:31:52Z"
}
```

## 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/nginx-access.log
processors:
  - Type: processor_json
    SourceKey: content
    KeepSource: false
    ExpandDepth: 1
    ExpandConnector: ""
  - Type: processor_json
    SourceKey: data
    KeepSource: false
    UseSourceKeyAsPrefix: true
    ExpandDepth: 1
    ExpandConnector: "."
  - Type: processor_gotime
    SourceKey: "@timestamp"
    SourceFormat: "2006-01-02T15:04:05Z07:00"
    DestKey: utc_time
    DestFormat: "2006-01-02T15:04:05Z07:00"
    DestLocation: 0
    SetTime: true
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```
