# Pulsar

## 简介

`flusher_pulsar` 将事件转换为消息并发送到 Apache Pulsar。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | 日志记录 | 日志记录 |

## 版本

[Alpha](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.6.0 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 说明 |
|---------------------------------------|----------|------|------------------------------------------------------------------------------------------------------------|
| Type | string | 是 | 固定为 `flusher_pulsar`。 |
| URL | string | 是 | Pulsar 服务地址，例如 `pulsar://127.0.0.1:6650`。 |
| Topic | string | 是 | 目标主题，支持动态名称，例如 `docs_%{content.application}`。 |
| Name | string | 否 | 生产者名称。留空时由 Pulsar 分配。 |
| Convert | object | 否 | 数据转换协议和编码配置。 |
| Convert.Protocol | string | 否 | 支持 `custom_single`（默认）和 `custom_single_flatten`。 |
| Convert.Encoding | string | 否 | 数据编码，使用 `json`（默认）。 |
| Convert.TagFieldsRename | map[string]string | 否 | 映射组标签的输出名称，例如 `__hostname__: hostname`。 |
| Convert.ProtocolFieldsRename | map[string]string | 否 | 重命名 `custom_single` 的 `contents`、`tags`、`time` 字段，例如 `time: event_time`。 |
| EnableTLS | bool | 否 | 默认 `false`。此字段实际控制是否允许不受信任的证书，请保持默认值。 |
| TLSTrustCertsFilePath | string | 否 | 受信任的 CA 证书文件路径。在使用私有 CA 时配置。 |
| Authentication | object | 否 | 身份认证配置。按服务端要求选择一种方式。 |
| Authentication.TLS.CertFile | string | 条件必填 | 使用 TLS 客户端证书认证时指定的证书路径。 |
| Authentication.TLS.KeyFile | string | 条件必填 | 与客户端证书配套的私钥路径。 |
| Authentication.Token.Token | string | 条件必填 | 令牌认证使用的令牌。请通过运行环境注入。 |
| Authentication.Athenz.ProviderDomain | string | 否 | Athenz 服务提供方的域名。 |
| Authentication.Athenz.TenantDomain | string | 否 | 租户域名。 |
| Authentication.Athenz.TenantService | string | 否 | 租户服务名。 |
| Authentication.Athenz.PrivateKey | string | 否 | 租户私钥文件路径。 |
| Authentication.Athenz.KeyID | string | 否 | 租户私钥标识。 |
| Authentication.Athenz.PrincipalHeader | string | 否 | Athenz 认证请求中传递主体令牌的 HTTP 请求头名称，对应客户端的 `principalHeader`。 |
| Authentication.Athenz.ZtsURL | string | 否 | Athenz 令牌服务（ZTS）的地址。 |
| Authentication.OAuth2.Enabled | bool | 否 | 设为 `true` 时在初始化阶段检查发行方和凭证路径。禁用 OAuth2 时请移除整个 `OAuth2` 块。 |
| Authentication.OAuth2.IssuerURL | string | 条件必选 | 认证提供商的 URL，启用 `OAuth2.Enabled` 时必填。 |
| Authentication.OAuth2.PrivateKey | string | 条件必选 | JSON 凭证文件的 URL，启用 `OAuth2.Enabled` 时必填。 |
| Authentication.OAuth2.Audience | string | 否 | Pulsar 集群的 OAuth 2.0 资源服务器标识符。 |
| Authentication.OAuth2.Scope | string | 否 | 访问范围。 |
| CompressionType | string | 否 | 压缩算法，可选 `NONE`（默认）、`LZ4`、`ZLIB` 和 `ZSTD`。 |
| DisableBlockIfQueueFull | bool | 否 | 默认 `false`，生产者队列满时等待。设为 `true` 后队列满时返回错误。 |
| SendTimeout | int64 | 否 | 等待发送确认的超时时间。未指定正值时使用客户端默认值 30000000000 纳秒（30 秒）。 |
| OperationTimeout | int64 | 否 | 创建生产者等操作的超时时间，默认 30000000000 纳秒（30 秒）。 |
| ConnectionTimeout | int64 | 否 | 建立 TCP 连接的超时时间，默认 5000000000 纳秒（5 秒）。 |
| MaxConnectionsPerBroker | int | 否 | 每个 Broker 的最大连接数，默认 1。 |
| MaxReconnectToBroker | uint | 否 | Broker 重连次数上限，默认不限制。 |
| HashingScheme | string | 否 | 默认使用 `JavaStringHash`。当前版本中 `Murmur3_32Hash` 的匹配值包含尾随空格，建议保留默认值。 |
| BatchingMaxPublishDelay | int64 | 否 | 批量发送前的最长等待时间。未指定正值时使用客户端默认值 10000000 纳秒（10 毫秒）。 |
| BatchingMaxMessages | uint | 否 | 单个批次的最大消息数，客户端默认 1000。 |
| MaxCacheProducers | int | 否 | 动态主题可缓存的生产者数量上限，默认 8。 |
| PartitionKeys | []string | 否 | 提取消息分区键的字段列表。 |
| ClientID | string | 否 | 保留字段，当前未传给 Pulsar 客户端。如需设置生产者名称，请使用 `Name`。 |

时间参数使用整数纳秒。例如 30 秒写作 `30000000000`。有关批量发送和超时的默认值，见 [Pulsar Go 客户端实现](https://github.com/apache/pulsar-client-go/blob/v0.12.1/pulsar/producer_impl.go)。

## 样例

在本机启动测试用 Pulsar 服务并创建主题 `docs_events`。确认采集进程有写入权限，再加载以下配置。示例从 `/home/test-log/app.log` 每行读取一个 JSON 对象。

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/app.log
processors:
  - Type: processor_parse_json_native
    SourceKey: content
flushers:
  - Type: flusher_pulsar
    URL: pulsar://127.0.0.1:6650
    Topic: docs_events
    SendTimeout: 30000000000
    ConnectionTimeout: 5000000000
    OperationTimeout: 30000000000
    BatchingMaxPublishDelay: 10000000
```

目录存在后，写入一行日志。

```bash
printf '%s\n' '{"application":"orders","level":"INFO","message":"accepted"}' >> /home/test-log/app.log
```

在 `docs_events` 中消费消息，核对 `contents` 字段。输出还包括事件时间和组标签。

```json
{"contents":{"application":"orders","level":"INFO","message":"accepted"}}
```

## 进阶配置

下列片段分别替换或补充上例中 `flusher_pulsar` 的同名字段。请保留原有的连接配置。

### 动态 Topic

```yaml
Topic: "docs_%{content.application}"
```

示例日志的 `application` 值为 `orders`，因此目标主题为 `docs_orders`。使用 `%{content.field}` 引用已解析的日志字段，使用 `%{tag.field}` 引用标签。如果 `application` 字段缺失，格式化器会将占位符替换为字段名本身，目标主题可能变为 `docs_content.application`。发送前请过滤缺失或非法值，并限制可能生成的主题数量。也可以在加载配置时用 `${APP_ENV:dev}` 读取进程环境变量。

### TagFieldsRename

将组标签 `__hostname__` 重命名为 `hostname`。此设置作用于输出标签。

```yaml
Convert:
  TagFieldsRename:
    __hostname__: hostname
```

### ProtocolFieldsRename

在 `custom_single` 协议下，`contents`、`tags` 和 `time` 是最外层的字段。下例将 Unix 时间戳字段名改为 `event_time`，时间单位仍为秒。

```yaml
Convert:
  ProtocolFieldsRename:
    time: event_time
```

### 指定分区分发

使用解析出的应用名生成消息的分区键。请在已分区的主题上检验分区结果。

```yaml
PartitionKeys:
  - content.application
```

若需要稳定的组合键，建议先将若干字段拼成一个字段，然后仅引用该字段。

### 数据平铺

默认的 `custom_single` 将日志内容和标签分别保存在 `contents` 和 `tags` 中。以下配置将两者内的字段与 `time` 放到同一层，适合直接按字段检索。请提前避免字段重名。

```yaml
Convert:
  Protocol: custom_single_flatten
  Encoding: json
```

输出节选如下。

```json
{"application":"orders","level":"INFO","message":"accepted"}
```

## 安全连接配置

使用 `pulsar+ssl://` 地址建立 TLS 连接。当前[插件实现](https://github.com/alibaba/loongcollector/blob/main/plugins/flusher/pulsar/flusher_pulsar.go)将 `EnableTLS` 映射到客户端的 `TLSAllowInsecureConnection`，将它设为 `true` 会放宽证书检查。请保持 `false` 并提供受信任的 CA 证书。插件未单独暴露主机名校验选项，部署前请核对[客户端的 TLS 选项](https://github.com/apache/pulsar-client-go/blob/v0.12.1/pulsar/client.go)。

每次只配置一种身份认证。若出现多个配置块，插件按 `TLS`、`Token`、`OAuth2`、`Athenz` 的顺序选用第一个。使用令牌时在 `Authentication.Token.Token` 中提供服务端签发的令牌。请保护配置、凭证文件和运行日志。

以下均为 `flushers` 片段。请替换示例域名、主题、账号和文件路径，在目标环境核对连接、授权和实际消息。

## OAuth2 认证配置参考

按客户端凭证模式配置授权服务器和凭证文件。`PrivateKey` 指向认证服务提供的 JSON 凭证文件，`Audience` 和 `Scope` 按授权服务器要求填写。

```yaml
flushers:
  - Type: flusher_pulsar
    URL: pulsar+ssl://broker.example.com:6651
    Topic: docs_events
    TLSTrustCertsFilePath: /etc/loongcollector/certs/ca.pem
    Authentication:
      OAuth2:
        Enabled: true
        IssuerURL: https://auth.example.com
        PrivateKey: file:///etc/loongcollector/oauth/credentials.json
        Audience: https://broker.example.com
```

## TLS 配置参考

服务端要求客户端证书时，同时提供证书和私钥。证书需与获授权的客户端身份匹配。

```yaml
flushers:
  - Type: flusher_pulsar
    URL: pulsar+ssl://broker.example.com:6651
    Topic: docs_events
    TLSTrustCertsFilePath: /etc/loongcollector/certs/ca.pem
    Authentication:
      TLS:
        CertFile: /etc/loongcollector/certs/client.pem
        KeyFile: /etc/loongcollector/certs/client.key
```

## Athenz 认证配置参考

使用已注册的租户服务身份和对应私钥。`ZtsURL` 指向可访问的 ZTS 服务，`KeyID` 应与已注册的公钥编号一致。

```yaml
flushers:
  - Type: flusher_pulsar
    URL: pulsar+ssl://broker.example.com:6651
    Topic: docs_events
    TLSTrustCertsFilePath: /etc/loongcollector/certs/ca.pem
    Authentication:
      Athenz:
        ProviderDomain: pulsar
        TenantDomain: demo
        TenantService: lc_writer
        PrivateKey: file:///etc/loongcollector/certs/athenz.pem
        KeyID: "0"
        ZtsURL: https://zts.example.com:4443/zts/v1
```
