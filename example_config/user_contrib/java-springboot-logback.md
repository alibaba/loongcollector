# Java Spring Boot Logback 日志

[English version](java-springboot-logback.en.md)

## 提供者

[`gohonsen`](https://github.com/gohonsen)

## 描述

Java Spring Boot 项目大多使用 Logback 日志框架写日志。Logback 配置比较灵活，可通过配置文件自定义日志路径和字段内容。有些字段（如异常信息）在日志中会占用多行。

本例将应用日志和告警日志写入两个文件。LoongCollector 在[文件输入](../../docs/cn/plugins/input/native/input-file.md)阶段合并异常堆栈，提取字段并添加服务名。先用标准输出验证，再按需投递到 Kafka。

## 项目配置

在 Spring Boot 的 `application.properties` 中指定配置文件。请先将下方 XML 保存到相应位置，并确保应用可读。

```properties
logging.config=file:/home/tomcat/conf/logback-spring.xml
```

## Logback 配置

示例使用 Logback 1.5 的按天轮转策略。将应用的 `LOG_DIR` 设为专用日志目录的绝对路径，未设置时使用应用工作目录下的 `samples/`。应用需要写权限，采集器需要读权限。`%X{uuid}` 从 MDC 中读取请求标识，未设置时为空。输出方法名、类名和行号需要读取调用栈，请评估运行开销。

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

## 日志输出样例

`app.log` 接收 INFO 及以上级别的日志，`err.log` 同时接收 WARN 和 ERROR。两个文件中的告警会重复，汇总时请分开统计。以下分别展示一条记录。

### App 日志

```log
2026-04-03 11:00:00.885||INFO|main|Demo:12|main|started
```

### Err 日志

```log
2026-04-03 11:00:01.010|demo-1|ERROR|main|Demo:14|main|request failed
java.lang.IllegalStateException: missing item
	at Demo.main(Demo.java:14)
```

## 采集配置

在[快速开始](../../docs/cn/installation/quick-start.md)的测试实例中预先创建 `samples/`。分别保存以下两份 YAML，配置生效后，向两个文件分别追加上方对应的样本并保留行尾换行符。末条多行记录可能需要等待刷新。对接实际应用时请将路径替换为应用写入的绝对路径。

首行以时间和竖线开头。正文之前的字段不能含竖线，`message` 保留正文和堆栈。以下 JSON 只列出需要核对的字段。

### App 日志采集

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

### Err 日志采集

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

验证后如需投递到 Kafka，可分别用 [`flusher_kafka_v2`](../../docs/cn/plugins/flusher/extended/flusher-kafka-v2.md) 替换标准输出，按实际集群设置 `Brokers`，将 `Topic` 分别设为 `APP_LOG` 和 `ERR_LOG`。确认主题、权限和认证配置后，用消费者核对两类消息。
