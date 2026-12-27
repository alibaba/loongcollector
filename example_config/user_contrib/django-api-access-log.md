# Django HTTP 访问日志

[English version](django-api-access-log.en.md)

## 提供者

[mattquminzhi](https://github.com/quminzhi)

## 描述

Django 应用的服务日志包括系统调试日志、开发者自定义调试日志、RESTful 访问日志等。本样例主要展示如何使用 LoongCollector 采集 RESTful 访问日志。

本例先选出带双引号请求行的访问记录，再提取请求时间、方法、请求目标、HTTP 版本、状态码和响应字节数。请求目标可能含查询参数，请先移除敏感值。

## 日志输入样例

在[快速开始](../../docs/cn/installation/quick-start.md)的测试实例中单独加载下方 YAML。预先在安装目录中创建 `samples/`，配置生效后向 `./samples/django-access.log` 追加以下 UTF-8 文本，最后一行也要带换行符。

```text
[11/Jul/2023 21:37:50] [INFO] Starting example application
[11/Jul/2023 21:37:54] "GET /status HTTP/1.1" 200 82
[11/Jul/2023 21:37:55] [ERROR] Missing template
```

## 日志输出样例

以下 JSON 仅展示[标准输出](../../docs/cn/plugins/flusher/extended/flusher-stdout.md)中的业务字段。三条输入中只有一条访问记录。

```json
{
  "time": "11/Jul/2023 21:37:54",
  "method": "GET",
  "target": "/status",
  "http_version": "HTTP/1.1",
  "status_code": "200",
  "bytes": "82"
}
```

## 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/django-access.log
processors:
  - Type: processor_filter_regex
    Include:
      content: '^\[[^\]]+\] "[A-Z]+ '
  - Type: processor_regex
    SourceKey: content
    Regex: '^\[([^\]]+)\] "([A-Z]+) (\S+) (HTTP/[^"]+)" (\d{3}) (\d+|-)$'
    Keys: [time, method, target, http_version, status_code, bytes]
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```
