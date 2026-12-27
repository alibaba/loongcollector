# Collect device information over SNMP

## Overview

Default builds include `service_snmp` only on Linux. The plugin supports SNMPv1, v2c and v3. At startup it sends one GET query to each target, with optional retries on timeout. It does not poll periodically. Each variable returned successfully produces one log.

The collector must be able to reach the device's SNMP agent. Remote queries do not require an SNMP agent on the collector host. To use symbolic names, install `snmptranslate` and the relevant MIB files in the collector environment. If all OIDs are numeric and the `snmptranslate` executable is unavailable, the plugin uses the OIDs directly.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.0.27 or later.

## Configuration parameters

| Parameter | Type | Required | Parameter reference |
| ------------------------ | ----------- | -------- | ---------------------------------------------------------------------------------------------------------------------- |
| Type | string | Yes | Set to `service_snmp`. |
| Targets | []string | Yes | List of authorized device IP addresses. Specify at least one. |
| Port | string | No | SNMP service port. Defaults to `"161"`. |
| Community | string | No | Community string for SNMPv1 and v2c. Defaults to `public`. Use a restricted read-only community and run these versions only on isolated networks. |
| UserName | string | Conditional | Read-only SNMPv3 user name. |
| AuthenticationProtocol | string | Conditional | SNMPv3 authentication protocol. Match the agent, for example `SHA256`. The default `NoAuth` does not satisfy `AuthPriv`. |
| AuthenticationPassphrase | string | Conditional | SNMPv3 authentication passphrase. |
| PrivacyProtocol | string | Conditional | SNMPv3 privacy protocol, for example `AES`. The default `NoPriv` does not satisfy `AuthPriv`. |
| PrivacyPassphrase | string | No | SNMPv3 privacy passphrase. Falls back to `AuthenticationPassphrase` if empty. Set a separate passphrase. |
| Timeout | int | No | Per-request timeout in seconds. Defaults to 2. Must be greater than 0. |
| Retries | int | No | Retries after a timeout. Defaults to 2. |
| ExponentialTimeout | bool | No | Double the timeout for each retry. Defaults to `false`. |
| AuthoritativeEngineID | string | No | Authoritative engine ID in SNMPv3 security parameters. Empty by default. |
| Version | int | No | `1`, `2` (v2c, default) or `3`. |
| Transport | string | No | Transport protocol. Supports `udp` (default) and `tcp`. |
| MaxRepetitions | uint32 | No | Defaults to 0. This option applies to GETBULK and is unused for the current GET queries. |
| MaxTargetsLength | int | No | Maximum entries in `Targets`. Defaults to 10. Minimum 1. |
| MaxOidsLength | int | No | Maximum entries in `Oids`. Defaults to 10. |
| MaxFieldsLength | int | No | Maximum entries in `Fields`. Defaults to 10. |
| MaxTablesLength | int | No | Maximum entries in `Tables`. Defaults to 10. |
| MaxSearchLength | int | No | Maximum query entries after expansion. Defaults to 30. Minimum 1. |
| Oids | []string | Conditional | List of OIDs to query. Use numeric OIDs with instance suffixes, for example `1.3.6.1.2.1.1.3.0`. |
| Fields | []string | Conditional | Symbolic field names to resolve to numeric OIDs using local MIB files. |
| Tables | []string | Conditional | Tables to expand. The plugin uses the local `snmptable` utility to look up columns, subject to the restrictions below. |

Configure at least one of `Oids`, `Fields` or `Tables`. After expansion, the query must contain between 1 and `MaxSearchLength` entries. Only `Tables` invokes `snmptable`. The current implementation uses `127.0.0.1` and the `public` community to retrieve column names and cannot use the remote device's connection settings for this step. Specify OIDs directly to avoid relaxing local access controls for table expansion.

## Sample configurations and results

### Configuration example 1

* In an isolated test environment, prepare an SNMPv2c agent that listens only on the loopback interface. Set `SNMP_COMMUNITY` for the collector process. Restrict access to the configuration and runtime logs.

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

The example shows four separate logs. Field names depend on the locally loaded MIBs and values depend on the device. Without `snmptranslate`, `_field_` can be a numeric OID.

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

Collected fields

| Field | Description |
| --------------- | -------------------------------------------------------------------------------------------------------------------------- |
| `_target_` | Device IP address. |
| `_targetindex_` | Zero-based position in `Targets`. |
| `_field_` | Field name resolved through the local MIB or the original OID. |
| `_oid_` | OID queried. |
| `_conversion_` | Conversion type. `ipaddr` indicates an IP address and `hwaddr` indicates a hardware address. Empty if no conversion was applied. |
| `_type_` | Type of the returned variable. |
| `_content_` | Value of the returned variable. |

### Configuration example 2

The plugin always uses `AuthPriv` for SNMPv3. Prepare a read-only account on the test agent with access to these four OIDs. Verify that the agent and collector support the same authentication and privacy protocols. This example uses `SHA256` and `AES`. Supply the user name, authentication passphrase and privacy passphrase through separate environment variables before starting the collector.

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

The following four logs show the results. Verify the device address, OID and returned value. If a query fails, check read permissions, protocol settings and network connectivity.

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
