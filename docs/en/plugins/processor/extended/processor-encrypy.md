# Encrypt fields

## Overview

`processor_encrypt` encrypts selected log fields using AES-CBC with 128-, 192-, or 256-bit keys. It uses PKCS#7 padding and encodes the result as a hexadecimal string.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | Pass through | Pass through |

> Encrypts selected fields in each log event. Metrics and spans pass through unchanged.

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.0.27 or later.

## Configuration parameters

| Parameter | Type and default | Description |
| - | - | - |
| Type | string, required | Set to `processor_encrypt`. |
| SourceKeys | string[], required, no default | One or more field names to encrypt. |
| EncryptionParameters | EncryptionParameter, required, no default | Encryption settings. |
| KeepSourceValueIfError | bool, `false` | If encryption fails, the plugin replaces the value with `ENCRYPT_ERROR` by default. Setting this option to `true` preserves the original plaintext. |

* EncryptionParameter fields

| Parameter | Type and default | Description |
| - | - | - |
| Key | string, no default | Hexadecimal key. Required when KeyFilePath is absent. AES-128, AES-192, and AES-256 require keys of 16, 24, and 32 bytes respectively. Enter 32, 48, or 64 hexadecimal characters to specify the key directly. |
| IV | string, defaults to 32 `0` characters | The IV is 16 bytes for all three AES key sizes. Specify 32 hexadecimal characters. Omitting this field selects the default. An explicit empty string causes initialization to fail. |
| KeyFilePath | string, optional | Path to a JSON file containing `Key` and optionally `IV`. Values in the file override the corresponding configuration values. Required when `Key` is omitted. Use only test keys for the examples below and review the logging risk. |

## Examples

**Logging risk.** When loading a key from `KeyFilePath`, the current version may include key material in INFO-level runtime logs. Disabling debug logs does not address this risk. Restrict access to configurations, key files, and runtime logs. Remove entire lines containing sensitive information before exporting logs. If you have used real keys, check access and rotate potentially exposed keys according to your organization's key management procedures.

Use the following examples only for interoperability checks in an isolated environment. All three use public test keys, fixed IVs, and synthetic input. Do not use them to protect real data. Add one `processors` block at a time to an existing pipeline. Ensure that the upstream steps produce an `important` field. You can check the output with OpenSSL in Bash.

### Example 1. Specify Key directly and use the default IV

Use an all-zero 256-bit test key and omit `IV` to use the default 16-byte all-zero initialization vector.

* Collection configuration

```yaml
processors:
  - Type: processor_encrypt
    SourceKeys:
      - "important"
    EncryptionParameters:
      Key: "0000000000000000000000000000000000000000000000000000000000000000"
```

* Input

```json
{
  "normal_key": "1",
  "another_normal_key": "2",
  "important": "0123456"
}
```

* Output

```json
{
  "normal_key": "1",
  "another_normal_key": "2",
  "important": "bc3acdbd40c283d91f7dc7010fd7d2b1"
}
```

* Use OpenSSL to verify the plaintext. The expected output is `0123456`.

```bash
printf '%b' '\xbc\x3a\xcd\xbd\x40\xc2\x83\xd9\x1f\x7d\xc7\x01\x0f\xd7\xd2\xb1' |
  openssl enc -d -aes-256-cbc -iv 00000000000000000000000000000000 \
    -K 0000000000000000000000000000000000000000000000000000000000000000
```

### Example 2. Specify Key and IV directly

Use the same 256-bit test key as in Example 1 and set every bit of the IV to 1.

* Input

```json
{
  "normal_key": "1",
  "another_normal_key": "2",
  "important": "0123456"
}
```

* Configuration with both Key and IV in hexadecimal

```yaml
processors:
  - Type: processor_encrypt
    SourceKeys:
      - "important"
    EncryptionParameters:
      Key: "0000000000000000000000000000000000000000000000000000000000000000"
      IV: "FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF"
```

* Output

```json
{
  "normal_key": "1",
  "another_normal_key": "2",
  "important": "af6428af62d698be617b82cffd9e109b"
}
```

* Use OpenSSL to verify the plaintext. The expected output is `0123456`.

```bash
printf '%b' '\xaf\x64\x28\xaf\x62\xd6\x98\xbe\x61\x7b\x82\xcf\xfd\x9e\x10\x9b' |
  openssl enc -d -aes-256-cbc -iv FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF \
    -K 0000000000000000000000000000000000000000000000000000000000000000
```

### Example 3. Supply Key in a file

Use the same all-zero test key and default IV as in Example 1. The output should match Example 1 exactly.

* Prerequisites

Create a private temporary file for the current user on the test host. Start the test process from the same terminal so that it inherits `LC_TEST_KEY_FILE`. Ensure that the service account can read the file.

```bash
export LC_TEST_KEY_FILE="$(mktemp "${TMPDIR:-/tmp}/lc-test-key.XXXXXXXX")"
chmod 600 "$LC_TEST_KEY_FILE"
printf '%s\n' '{"Key":"0000000000000000000000000000000000000000000000000000000000000000"}' > "$LC_TEST_KEY_FILE"
```

* Input

```json
{
  "normal_key": "1",
  "another_normal_key": "2",
  "important": "0123456"
}
```

* Configuration

```yaml
processors:
  - Type: processor_encrypt
    SourceKeys:
      - "important"
    EncryptionParameters:
      KeyFilePath: "${LC_TEST_KEY_FILE}"
```

* Output

```json
{
  "normal_key": "1",
  "another_normal_key": "2",
  "important": "bc3acdbd40c283d91f7dc7010fd7d2b1"
}
```

* Use OpenSSL to verify the plaintext. The expected output is `0123456`.

```bash
printf '%b' '\xbc\x3a\xcd\xbd\x40\xc2\x83\xd9\x1f\x7d\xc7\x01\x0f\xd7\xd2\xb1' |
  openssl enc -d -aes-256-cbc -iv 00000000000000000000000000000000 \
    -K 0000000000000000000000000000000000000000000000000000000000000000
```

Stop the test process, then run the cleanup commands in the terminal where you created the temporary file.

```bash
rm -- "$LC_TEST_KEY_FILE"
unset LC_TEST_KEY_FILE
```
