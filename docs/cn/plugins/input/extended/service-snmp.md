# 通过 SNMP 采集设备信息

## 简介

在默认构建中，只有 Linux 版本包含 `service_snmp`。插件支持 SNMPv1、v2c 和 v3。插件启动时向每个目标发起一次 GET 查询，超时可重试。它不会按固定周期轮询。成功返回的每个变量生成一条日志。

采集器必须能访问目标设备的 SNMP 服务。查询远程设备时，本机无需运行 SNMP 代理。按名称查询时，需要在采集器所在环境安装 `snmptranslate` 和相应的 MIB 文件。使用纯数字 OID 且找不到 `snmptranslate` 可执行文件时，插件直接使用数字 OID。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.0.27 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 参数说明 |
| ------------------------ | ----------- | -------- | ---------------------------------------------------------------------------------------------------------------------- |
| Type | string | 是 | 固定为 `service_snmp`。 |
| Targets | []string | 是 | 已获授权的设备 IP 地址列表，至少一个。 |
| Port | string | 否 | SNMP 服务端口，默认 `"161"`。 |
| Community | string | 否 | SNMPv1 和 v2c 的团体名，默认 `public`。使用受限的只读团体名，仅在隔离网络中使用这些版本。 |
| UserName | string | 条件必填 | SNMPv3 的只读用户名。 |
| AuthenticationProtocol | string | 条件必填 | SNMPv3 的认证协议。使用与代理一致的算法，例如 `SHA256`。未设置时为 `NoAuth`，不能满足 `AuthPriv` 的要求。 |
| AuthenticationPassphrase | string | 条件必填 | SNMPv3 的认证口令。 |
| PrivacyProtocol | string | 条件必填 | SNMPv3 的加密协议，例如 `AES`。未设置时为 `NoPriv`，不能满足 `AuthPriv` 的要求。 |
| PrivacyPassphrase | string | 否 | SNMPv3 的加密口令。留空时使用 `AuthenticationPassphrase`，建议单独设置。 |
| Timeout | int | 否 | 单次请求的超时时间，单位为秒，默认 2，必须大于 0。 |
| Retries | int | 否 | 超时后的重试次数，默认 2。 |
| ExponentialTimeout | bool | 否 | 每次重试时将超时时间加倍，默认 `false`。 |
| AuthoritativeEngineID | string | 否 | SNMPv3 安全参数中的权威引擎 ID，默认为空。 |
| Version | int | 否 | `1`、`2`（v2c，默认）或 `3`。 |
| Transport | string | 否 | 传输协议，支持 `udp`（默认）和 `tcp`。 |
| MaxRepetitions | uint32 | 否 | 默认 0。该选项用于 GETBULK，当前 GET 查询不使用它。 |
| MaxTargetsLength | int | 否 | `Targets` 的条目上限，默认 10，至少为 1。 |
| MaxOidsLength | int | 否 | `Oids` 的条目上限，默认 10。 |
| MaxFieldsLength | int | 否 | `Fields` 的条目上限，默认 10。 |
| MaxTablesLength | int | 否 | `Tables` 的条目上限，默认 10。 |
| MaxSearchLength | int | 否 | 将配置项展开后允许查询的条目上限，默认 30，至少为 1。 |
| Oids | []string | 条件必填 | 要查询的 OID 列表。优先使用包含实例后缀的数字 OID，例如 `1.3.6.1.2.1.1.3.0`。 |
| Fields | []string | 条件必填 | 按名称查询的字段列表，需要在本机通过 MIB 转换为数字 OID。 |
| Tables | []string | 条件必填 | 要展开的表列表。插件使用本机 `snmptable` 查询列，需满足下述限制。 |

`Oids`、`Fields` 和 `Tables` 至少配置一项，展开后必须有 1 到 `MaxSearchLength` 个查询项。只有配置了 `Tables` 才会额外运行 `snmptable`。当前实现固定使用 `127.0.0.1` 和团体名 `public` 获取列名，无法使用远端设备的连接参数完成这一步。建议直接列出要查询的 OID，避免为展开表而放宽本机访问控制。

## 配置文件及结果示例

### 插件设置示例一

* 在隔离测试环境中，准备仅监听本机的 SNMPv2c 代理。为采集器进程设置 `SNMP_COMMUNITY`，并限制配置和运行日志的访问权限。

```yaml
enable: true
inputs:
  - Type: service_snmp
    Targets:
      - 127.0.0.1
    Port: "161"
    Community: "${SNMP_COMMUNITY}"
    Timeout: 5
    Version: 2
    Transport: udp
    Oids:
      - "1.3.6.1.2.1.1.3.0"
      - "1.3.6.1.2.1.1.4.0"
      - "1.3.6.1.2.1.1.7.0"
      - "1.3.6.1.2.1.1.1.0"
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

以下分别展示四条日志。字段名称取决于本机已加载的 MIB，内容取决于目标设备。未安装 `snmptranslate` 时，`_field_` 可以是数字 OID。

```json
{
    "_target_": "127.0.0.1",
    "_field_": "DISMAN-EXPRESSION-MIB::sysUpTimeInstance",
    "_oid_": ".1.3.6.1.2.1.1.3.0",
    "_conversion_": "",
    "_type_": "TimeTicks",
    "_content_": "10522102",
    "_targetindex_": "0"
}

{
    "_target_": "127.0.0.1",
    "_field_": "SNMPv2-MIB::sysContact.0",
    "_oid_": ".1.3.6.1.2.1.1.4.0",
    "_conversion_": "",
    "_type_": "OctetString",
    "_content_": "ops@example.org",
    "_targetindex_": "0"
}

{
    "_conversion_": "",
    "_type_": "Integer",
    "_content_": "72",
    "_targetindex_": "0",
    "_target_": "127.0.0.1",
    "_field_": "SNMPv2-MIB::sysServices.0",
    "_oid_": ".1.3.6.1.2.1.1.7.0"
}

{
    "_targetindex_": "0",
    "_target_": "127.0.0.1",
    "_field_": "SNMPv2-MIB::sysDescr.0",
    "_oid_": ".1.3.6.1.2.1.1.1.0",
    "_conversion_": "",
    "_type_": "OctetString",
    "_content_": "Linux docs-host"
}
```

采集字段含义：

| 字段 | 说明 |
| --------------- | -------------------------------------------------------------------------------------------------------------------------- |
| `_target_` | 目标设备的 IP 地址。 |
| `_targetindex_` | 目标在 `Targets` 列表中的下标，从 0 开始。 |
| `_field_` | 通过本地 MIB 翻译得到的字段名或原始 OID。 |
| `_oid_` | 查询的 OID。 |
| `_conversion_` | 类型转换方式，`ipaddr` 表示 IP 地址，`hwaddr` 表示硬件地址。未转换时为空。 |
| `_type_` | 返回变量的类型。 |
| `_content_` | 返回变量的值。 |

### 插件设置示例二

SNMPv3 固定使用 `AuthPriv`。请在测试代理上准备有权读取这四个 OID 的只读账号，确认代理和采集器支持相同的认证及加密协议。以下示例使用 `SHA256` 和 `AES`。启动采集器前通过环境变量分别传入用户名、认证口令和加密口令。

```yaml
enable: true
inputs:
  - Type: service_snmp
    Targets:
      - 127.0.0.1
    Port: "161"
    Timeout: 5
    Version: 3
    UserName: "${SNMP_USER}"
    AuthenticationProtocol: SHA256
    AuthenticationPassphrase: "${SNMP_AUTH_PASSWORD}"
    PrivacyProtocol: AES
    PrivacyPassphrase: "${SNMP_PRIV_PASSWORD}"
    Oids:
      - "1.3.6.1.2.1.1.3.0"
      - "1.3.6.1.2.1.1.1.0"
      - "1.3.6.1.2.1.1.4.0"
      - "1.3.6.1.2.1.1.7.0"
    Transport: udp
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

以下分别展示四条日志。请核对目标地址、OID 和返回值。若查询失败，请检查只读权限、协议和网络连通性。

```json
{
    "_target_": "127.0.0.1",
    "_field_": "DISMAN-EXPRESSION-MIB::sysUpTimeInstance",
    "_oid_": ".1.3.6.1.2.1.1.3.0",
    "_conversion_": "",
    "_type_": "TimeTicks",
    "_content_": "10423593",
    "_targetindex_": "0"
}

{
    "_type_": "OctetString",
    "_content_": "Linux docs-host",
    "_targetindex_": "0",
    "_target_": "127.0.0.1",
    "_field_": "SNMPv2-MIB::sysDescr.0",
    "_oid_": ".1.3.6.1.2.1.1.1.0",
    "_conversion_": ""
}

{
    "_content_": "ops@example.org",
    "_targetindex_": "0",
    "_target_": "127.0.0.1",
    "_field_": "SNMPv2-MIB::sysContact.0",
    "_oid_": ".1.3.6.1.2.1.1.4.0",
    "_conversion_": "",
    "_type_": "OctetString"
}

{
    "_conversion_": "",
    "_type_": "Integer",
    "_content_": "72",
    "_targetindex_": "0",
    "_target_": "127.0.0.1",
    "_field_": "SNMPv2-MIB::sysServices.0",
    "_oid_": ".1.3.6.1.2.1.1.7.0"
}
```
