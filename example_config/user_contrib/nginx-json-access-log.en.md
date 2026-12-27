# Nginx JSON access logs

[Chinese version](nginx-json-access-log.md)

## Description

You can configure Nginx to produce structured access logs in JSON format. If a nested JSON object is serialized as a string, use the following configuration to expand it.

This example writes a JSON string to the `data` field in each access log entry. The first pass parses the outer object. The second parses `data` and prefixes the nested keys with `data.`.

Place the following directives in the Nginx `http` block. The `map` directive generates a fixed test value, and `escape=json` escapes the double quotes in that value. For live collection, set `FilePaths` in the YAML to the absolute path specified by `access_log`. Make sure the directory exists, Nginx can write the file, and the collector can read it. You can use the sample below without starting Nginx. Avoid logging request headers or bodies that may contain credentials.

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

### Sample input

Use an isolated [test installation](../../docs/en/installation/quick-start.md). Create `samples/` in the installation directory and load the YAML below. Once the configuration takes effect, append the following UTF-8 text to `./samples/nginx-access.log`. End the last line with a newline.

```text
{"@timestamp":"2023-08-24T21:31:52+08:00","method":"GET","status":"200","data":"{\"route\":\"read\"}"}
```

### Sample output

The JSON below shows only the application fields from [standard output](../../docs/en/plugins/flusher/extended/flusher-stdout.md).

```json
{
  "@timestamp": "2023-08-24T21:31:52+08:00",
  "method": "GET",
  "status": "200",
  "data.route": "read",
  "utc_time": "2023-08-24T13:31:52Z"
}
```

## Collection configuration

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
