# Logback logs for Java Spring Boot applications

[Chinese version](java-springboot-logback.md)

## Contributor

[`gohonsen`](https://github.com/gohonsen)

## Description

Many Java Spring Boot projects use Logback. Its configuration files let you customize the log location and the fields in each record. Some fields, such as exception details, can span several lines.

This example writes application logs and warnings to separate files. LoongCollector groups exception stack traces in the [file input](../../docs/en/plugins/input/native/input-file.md), extracts fields, and adds the service name. Verify the results on standard output before optionally sending them to Kafka.

## Project configuration

Specify the configuration file in the Spring Boot `application.properties` file. Save the XML below at the specified location and make sure the application can read it.

```properties
logging.config=file:/home/tomcat/conf/logback-spring.xml
```

## Logback configuration

The example uses daily log rotation with Logback 1.5. Set `LOG_DIR` to the absolute path of a dedicated log directory. The default is `samples/` under the application's working directory. The application needs write access and the collector needs read access. `%X{uuid}` reads the request ID from the MDC and produces an empty value if the ID is unset. Measure the cost of looking up the call stack to include method names, class names, and line numbers.

```xml
<?xml version="1.0" encoding="UTF-8"?>
<configuration>
    <property name="DIR" value="${LOG_DIR:-./samples}"/>
    <property name="PATTERN"
              value="%d{yyyy-MM-dd HH:mm:ss.SSS}|%X{uuid}|%level|%M|%C:%L|%thread|%msg%n%ex"/>
    <appender name="APP" class="ch.qos.logback.core.rolling.RollingFileAppender">
        <file>${DIR}/app.log</file>
        <rollingPolicy class="ch.qos.logback.core.rolling.TimeBasedRollingPolicy">
            <fileNamePattern>${DIR}/app.%d{yyyy-MM-dd}.log</fileNamePattern>
            <maxHistory>7</maxHistory>
        </rollingPolicy>
        <encoder>
            <charset>UTF-8</charset>
            <pattern>${PATTERN}</pattern>
        </encoder>
    </appender>
    <appender name="ERR" class="ch.qos.logback.core.rolling.RollingFileAppender">
        <filter class="ch.qos.logback.classic.filter.ThresholdFilter">
            <level>WARN</level>
        </filter>
        <file>${DIR}/err.log</file>
        <rollingPolicy class="ch.qos.logback.core.rolling.TimeBasedRollingPolicy">
            <fileNamePattern>${DIR}/err.%d{yyyy-MM-dd}.log</fileNamePattern>
            <maxHistory>7</maxHistory>
        </rollingPolicy>
        <encoder>
            <charset>UTF-8</charset>
            <pattern>${PATTERN}</pattern>
        </encoder>
    </appender>
    <root level="INFO">
        <appender-ref ref="APP"/>
        <appender-ref ref="ERR"/>
    </root>
</configuration>
```

## Sample output

`app.log` receives messages at INFO and higher levels. `err.log` also receives WARN and ERROR messages. Count warnings from each file separately to avoid double counting. The following samples show one entry from each file.

### Application log

```log
2026-04-03 11:00:00.885||INFO|main|Demo:12|main|started
```

### Error log

```log
2026-04-03 11:00:01.010|demo-1|ERROR|main|Demo:14|main|request failed
java.lang.IllegalStateException: missing item
	at Demo.main(Demo.java:14)
```

## Collection configuration

In the [quick start](../../docs/en/installation/quick-start.md) test installation, create `samples/`. Save the two YAML configurations below in separate files. Once they take effect, append each sample above to its corresponding log file, including the final newline. Allow time for the collector to flush the last multiline event. When collecting from a running application, use the absolute paths of the files it writes.

Each entry starts with a timestamp followed by a vertical bar. Fields before the message must not contain vertical bars. The `message` field retains the message and stack trace. The JSON below shows only the fields to check.

### Collect application logs

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/app.log
    Multiline:
      StartPattern: '^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\.\d{3}\|.*'
    FlushTimeoutSecs: 5
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^(\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\.\d{3})\|([^|]*)\|([^|]+)\|([^|]+)\|([^|]+):([^|]+)\|([^|]+)\|([\s\S]*)$'
    Keys: [log_time, uuid, severity, method, class_name, line, thread, message]
  - Type: processor_add_fields
    Fields:
      service: logback-demo
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

```json
{
  "log_time": "2026-04-03 11:00:00.885",
  "severity": "INFO",
  "class_name": "Demo",
  "line": "12",
  "message": "started",
  "service": "logback-demo"
}
```

### Collect error logs

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/err.log
    Multiline:
      StartPattern: '^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\.\d{3}\|.*'
    FlushTimeoutSecs: 5
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^(\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\.\d{3})\|([^|]*)\|([^|]+)\|([^|]+)\|([^|]+):([^|]+)\|([^|]+)\|([\s\S]*)$'
    Keys: [log_time, uuid, severity, method, class_name, line, thread, message]
  - Type: processor_add_fields
    Fields:
      service: logback-demo
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

```json
{
  "uuid": "demo-1",
  "severity": "ERROR",
  "line": "14",
  "message": "request failed\njava.lang.IllegalStateException: missing item\n\tat Demo.main(Demo.java:14)",
  "service": "logback-demo"
}
```

To send logs to Kafka after verification, replace standard output in each pipeline with [`flusher_kafka_v2`](../../docs/en/plugins/flusher/extended/flusher-kafka-v2.md). Set `Brokers` for your cluster and set `Topic` to `APP_LOG` and `ERR_LOG` respectively. Check the topics, permissions, and authentication settings, then verify both message types with a consumer.
