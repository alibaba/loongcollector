# Basic Auth extension

## Overview

`ext_basicauth` implements the [ClientAuthenticator](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/extensions/authenticator.go) interface. When you select it as the `Authenticator` for [`flusher_http`](../flusher/extended/flusher-http.md), it adds Basic credentials to the HTTP `Authorization` header.

## Event support

See [Event support](../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| Entire request | Entire request | Entire request |

## Stability

[Alpha](../stability-level.md)

## Recommended version

* Use iLogtail v1.5.0 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
|----------|--------|------|-----|
| Type | string | Yes | Set to `ext_basicauth`. Append `/<name>` for a named instance. |
| Username | string | Yes | Username |
| Password | string | Yes | Password |

Use the service's HTTPS URL directly to avoid redirects to another domain or a downgrade to HTTP. The extension sets the `Authorization` header. Do not set it elsewhere. Initialization does not check for empty usernames or passwords. Check authentication and write results on the receiving service to verify the configuration.

## Examples

Collect `*.log` files under `/home/test-log/` and send the logs to a local HTTP server. Set the username and password directly in `Authenticator.Options`.
Use dummy credentials for local testing. Basic Auth only encodes the credentials. For remote services, use HTTPS and verify the server certificate.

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

## Using named extensions

To use several instances of the same extension in a pipeline, give each one a unique `type/name` and use the full name in references.

This example defines `user1` and `user2`. The `flusher_http` plugin uses only the credentials in `ext_basicauth/user1`.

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
