# Basic Auth 认证扩展

## 简介

`ext_basicauth` 实现了 [ClientAuthenticator](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/extensions/authenticator.go) 接口。将它配置为 [`flusher_http`](../flusher/extended/flusher-http.md) 的 `Authenticator` 后，插件会在 HTTP 请求的 `Authorization` 头中添加 Basic 凭证。

## 事件能力

列含义见 [概览 · 事件能力列说明](../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| 请求级 | 请求级 | 请求级 |

## 版本

[Alpha](../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.5.0 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 说明 |
|----------|--------|------|-----|
| Type | string | 是 | 固定为 `ext_basicauth`，使用命名实例时在类型后追加 `/名称`。 |
| Username | string | 是 | 用户名 |
| Password | string | 是 | 密码 |

请直接填写目标服务的 HTTPS 地址，避免跨域或降级到 HTTP 的重定向。扩展会设置 `Authorization` 请求头，请勿在其他位置重复设置。初始化时不会检查用户名和密码是否为空。请通过接收端的认证结果和写入记录确认配置生效。

## 样例

采集 `/home/test-log/` 下的 `*.log` 文件，将日志发送到本机的 HTTP 服务。直接在 `Authenticator.Options` 下设置账号和密码。
本机调试使用虚构的凭证。Basic Auth 仅编码凭证，连接远端时请使用 HTTPS 并校验服务端证书。

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/*.log
flushers:
  - Type: flusher_http
    RemoteURL: "http://localhost:8086/write"
    Convert:
      Protocol: custom_single
      Encoding: json
    Authenticator:
      Type: ext_basicauth
      Options:
        Username: user1
        Password: pwd1
```

## 使用命名扩展

同一条流水线内需要配置多个同类型扩展时，用 `类型/名称` 区分实例，在引用处填写相同的全名。

以下示例定义了 `user1` 和 `user2` 两个实例。`flusher_http` 只使用 `ext_basicauth/user1` 中的凭证。

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/*.log
flushers:
  - Type: flusher_http
    RemoteURL: "http://localhost:8086/write"
    Convert:
      Protocol: custom_single
      Encoding: json
    Authenticator:
      Type: ext_basicauth/user1
extensions:
  - Type: ext_basicauth/user1
    Username: user1
    Password: pwd1
  - Type: ext_basicauth/user2
    Username: user2
    Password: pwd2
```
