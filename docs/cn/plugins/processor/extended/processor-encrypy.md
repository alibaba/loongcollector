# 字段加密

## 简介

`processor_encrypt` 对指定的日志字段执行 AES-CBC 加密，支持 128、192 和 256 位密钥。插件使用 PKCS#7 填充，并将结果编码为十六进制字符串。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | 透传 | 透传 |

> 对每条 Log 事件加密指定字段，Metric/Span 事件原样透传。

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.0.27 及以上

## 配置参数

| 参数 | 类型，默认值 | 说明 |
| - | - | - |
| Type | string，必填 | 固定为 `processor_encrypt`。 |
| SourceKeys | string[]，无默认值(必填) | 指定需要加密的字段名，支持指定多个。 |
| EncryptionParameters | EncryptionParameter，无默认值(必填) | 指定加密参数。 |
| KeepSourceValueIfError | bool，`false` | 加密失败时，默认将字段值替换为 `ENCRYPT_ERROR`。设为 `true` 会保留原始明文。 |

* EncryptionParameter 类型说明

| 参数 | 类型，默认值 | 说明 |
| - | - | - |
| Key | string，无默认值 | 指定密钥（十六进制），未配置 KeyFilePath 时必选。AES-128、AES-192、AES-256 分别要求密钥为 16、24、32 字节，所以直接以此参数指定密钥时，需要填入 32、48、64 个十六进制字符。 |
| IV | string，默认 32 个 `0` | 三种 AES 密钥长度对应的 IV 均为 16 字节，填写 32 个十六进制字符。省略时使用默认值，显式传入空字符串会使初始化失败。 |
| KeyFilePath | string，可选 | 包含 `Key` 和可选的 `IV` 的 JSON 文件路径。文件中提供的字段覆盖同名配置。未直接配置 `Key` 时必填。仅使用测试密钥验证下例，详见日志风险说明。 |

## 样例

**日志风险**：当前版本从 `KeyFilePath` 加载密钥时，INFO 级别的运行日志可能包含密钥材料。关闭调试日志无法规避这一风险。请限制配置、密钥文件和日志的访问权限，导出前删除含敏感信息的整行记录。如果使用过真实密钥，请根据组织的密钥管理流程核查访问范围并轮换可能泄露的密钥。

以下内容仅用于隔离环境中的互操作性验证。三个示例都使用公开的测试密钥、固定 IV 和合成输入，请勿用于保护实际数据。每次只将一段 `processors` 配置加入已有流水线，确保上游已生成 `important` 字段。可在 Bash 中使用 OpenSSL 核对相应输出。

### 示例 1：直接指定 Key 且使用默认 IV

使用 256 位全零测试密钥，省略 `IV` 以使用默认的 16 字节全零初始向量。

* 采集配置

```yaml
processors:
  - Type: processor_encrypt
    SourceKeys:
      - "important"
    EncryptionParameters:
      Key: "0000000000000000000000000000000000000000000000000000000000000000"
```

* 输入

```json
{
  "normal_key": "1",
  "another_normal_key": "2",
  "important": "0123456"
}
```

* 输出

```json
{
  "normal_key": "1",
  "another_normal_key": "2",
  "important": "bc3acdbd40c283d91f7dc7010fd7d2b1"
}
```

* 使用 OpenSSL 核对明文，预期输出为 `0123456`。

```bash
printf '%b' '\xbc\x3a\xcd\xbd\x40\xc2\x83\xd9\x1f\x7d\xc7\x01\x0f\xd7\xd2\xb1' |
  openssl enc -d -aes-256-cbc -iv 00000000000000000000000000000000 \
    -K 0000000000000000000000000000000000000000000000000000000000000000
```

### 示例 2：直接指定 Key 和 IV

使用与示例 1 相同的 256 位测试密钥，将 IV 的每一位都设为 1。

* 输入

```json
{
  "normal_key": "1",
  "another_normal_key": "2",
  "important": "0123456"
}
```

* 配置详情（注意 Key/IV 都是十六进制表示）

```yaml
processors:
  - Type: processor_encrypt
    SourceKeys:
      - "important"
    EncryptionParameters:
      Key: "0000000000000000000000000000000000000000000000000000000000000000"
      IV: "FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF"
```

* 输出

```json
{
  "normal_key": "1",
  "another_normal_key": "2",
  "important": "af6428af62d698be617b82cffd9e109b"
}
```

* 使用 OpenSSL 核对明文，预期输出为 `0123456`。

```bash
printf '%b' '\xaf\x64\x28\xaf\x62\xd6\x98\xbe\x61\x7b\x82\xcf\xfd\x9e\x10\x9b' |
  openssl enc -d -aes-256-cbc -iv FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF \
    -K 0000000000000000000000000000000000000000000000000000000000000000
```

### 示例 3：通过文件指定 Key

使用与示例 1 相同的全零测试密钥和默认 IV。期望输出与示例 1 完全相同。

* 前置条件

在运行采集器的测试主机上，为当前用户创建一个独立的临时文件。请从同一终端启动测试进程，使其继承 `LC_TEST_KEY_FILE`，并确保运行用户有读取权限。

```bash
export LC_TEST_KEY_FILE="$(mktemp "${TMPDIR:-/tmp}/lc-test-key.XXXXXXXX")"
chmod 600 "$LC_TEST_KEY_FILE"
printf '%s\n' '{"Key":"0000000000000000000000000000000000000000000000000000000000000000"}' > "$LC_TEST_KEY_FILE"
```

* 输入

```json
{
  "normal_key": "1",
  "another_normal_key": "2",
  "important": "0123456"
}
```

* 配置详情

```yaml
processors:
  - Type: processor_encrypt
    SourceKeys:
      - "important"
    EncryptionParameters:
      KeyFilePath: "${LC_TEST_KEY_FILE}"
```

* 输出

```json
{
  "normal_key": "1",
  "another_normal_key": "2",
  "important": "bc3acdbd40c283d91f7dc7010fd7d2b1"
}
```

* 使用 OpenSSL 核对明文，预期输出为 `0123456`。

```bash
printf '%b' '\xbc\x3a\xcd\xbd\x40\xc2\x83\xd9\x1f\x7d\xc7\x01\x0f\xd7\xd2\xb1' |
  openssl enc -d -aes-256-cbc -iv 00000000000000000000000000000000 \
    -K 0000000000000000000000000000000000000000000000000000000000000000
```

停止测试进程后，在创建临时文件的终端中执行以下清理命令。

```bash
rm -- "$LC_TEST_KEY_FILE"
unset LC_TEST_KEY_FILE
```
