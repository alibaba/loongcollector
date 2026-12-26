# 一次性文件采集

## 简介

`input_static_file_onetime` 在启动任务时扫描指定路径，读取匹配的文件后结束任务。适用于导入一批已有文件或对静态数据进行一次性分析。完整导入时，请保留 `ReadDelaySkipThresholdBytes` 的默认值 `0`。若要持续跟踪后续写入，请使用 [input_file](input-file.md)。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## 版本

[Beta](../../stability-level.md)

## 版本说明

* 推荐版本：LoongCollector v3.4.4。下文使用该版本的配置目录和参数。

## 核心特性

### 一次性执行模式

* **一次性执行**：插件启动后扫描指定路径下的所有匹配文件，完成采集后自动停止
* **批量处理**：支持同时处理大量文件，无需持续监控
* **资源优化**：避免长期占用系统资源，适合批处理场景

### 文件发现和筛选

* **通配符支持**：文件路径支持 `*` 和 `**` 通配符
* **递归搜索**：支持深度目录搜索，可配置最大搜索深度
* **排除规则**：可按文件路径、文件名或目录排除不需要采集的文件

## 配置参数

### 全局配置参数

| **参数** | **类型** | **是否必填** | **默认值** | **说明** |
| ---------- | ---------- | -------------- | ------------ | ---------- |
| ExcutionTimeout | uint | 是 | / | 一次性采集任务超时时间，单位为秒。无符号整数会被限制在 600 到 604800 之间，类型错误时记录告警并使用 604800 秒。到期后任务过期，请自行管理本地配置文件。 |
| ForceRerunWhenUpdate | bool | 否 | false | 配置更新后是否强制重新执行。设为 `true` 时，配置哈希值变化就会重新采集。默认仅在 `inputs` 或 `ExcutionTimeout` 变化时重新执行，其他更改沿用原过期时间。 |

### 插件配置参数

| **参数** | **类型** | **是否必填** | **默认值** | **说明** |
| ---------- | ---------- | -------------- | ------------ | ---------- |
| Type | string | 是 | / | 插件类型，固定为 `input_static_file_onetime`。 |
| FilePaths | []string | 是 | 无 | **只允许配置一个路径**，用仅含一个元素的数组表示。可用 `*` 匹配文件名或单层目录，用 `**` 递归匹配目录。`**` 只能出现一次，且必须紧邻文件名所在的路径段，例如 `/var/log/app/**/*.log`。 |
| MaxDirSearchDepth | int | 否 | 0 | 使用 `**` 时向下搜索的最大目录深度，范围为 0～1000。要采集子目录，请设置正值。 |
| PreservedDirDepth | int | 否 | -1 | 持续采集时用于保留目录监控。一次性扫描无需设置此项，请使用 `MaxDirSearchDepth` 限制搜索深度。 |
| AllowingCollectingFilesInRootDir | bool | 否 | false | 允许直接采集根目录下的文件。启用后会打开进程级开关，建议明确指定业务子目录。 |
| ExcludeFilePaths | []string | 否 | 空 | 按绝对路径排除文件，支持 `*` 通配符。 |
| ExcludeFiles | []string | 否 | 空 | 按文件名排除文件，支持 `*` 通配符。 |
| ExcludeDirs | []string | 否 | 空 | 按绝对路径排除目录，支持 `*` 通配符。 |
| FileEncoding | string | 否 | utf8 | 文件编码，支持 `utf8` 和 `gbk`。 |
| ReadDelayAlertThresholdBytes | uint | 否 | 209715200 | 默认阈值为 200 MiB。读取到数据后，若未读字节数持续超过阈值并达到告警等待时间（默认 60 秒），则报告读取延迟。告警可能包含本次读取内容的前 256 字节。 |
| ReadDelaySkipThresholdBytes | uint | 否 | 0 | 0 表示不跳过。设置正值后，若本次读取后剩余的字节数超过阈值，采集器立即跳到文件末尾并清空读取缓冲区，**未处理的数据会丢失**。跳读会立即触发告警，可能包含本次读取内容的前 256 字节。 |
| Multiline | object | 否 | 空 | 多行聚合选项。详见表 1。 |
| FileOffsetKey | string | 否 | 不添加 | 保存日志起始字节偏移量的字段名。填 `__default__` 时使用 `__file_offset__`。如需记录 inode，另设 `Tags.FileInodeTagKey`。 |
| Tags | map[string]string | 否 | 空 | 键为标签配置项，值为输出标签名。值为空字符串时删除标签，为 `__default__` 时使用默认名称。例如 `FilePathTagKey: source` 将文件路径写入 `source` 标签。 |
| EnableContainerDiscovery | bool | 否 | false | 一次性任务暂不支持容器发现，请保持为 `false`。在容器中运行时，请先挂载待采集目录，再填写采集器可见的路径。 |
| ContainerFilters | object | 否 | 空 | 依赖容器发现，一次性任务请勿设置。若需筛选容器，请使用 [input_file](input-file.md#配置参数)。`ExternalEnvTag` 和 `ExternalK8sLabelTag` 与 `ContainerFilters` 同级。 |
| AllowingIncludedByMultiConfigs | bool | 否 | false | 持续采集时用于控制文件能否匹配多个配置。一次性任务独立扫描，请自行避免路径重叠和重复采集。 |

* 表 1：多行聚合选项

| **参数** | **类型** | **是否必填** | **默认值** | **说明** |
| --- | --- | --- | --- | --- |
| Mode | string | 否 | custom | `custom` 按正则表达式合并，`JSON` 识别跨行 JSON，`whole_file` 按整文件读取，较大的文件可能因读取缓冲区限制被拆分。 |
| IgnoringUnmatchWarning | bool | 否 | false | 是否忽略多行匹配失败的警告。此项不改变未匹配内容的处理方式。 |
| StartPattern | string | 条件必填 | 空 | 第一行的正则表达式。`custom` 模式至少设置 `StartPattern` 和 `EndPattern` 之一。 |
| ContinuePattern | string | 否 | 空 | 续行的正则表达式。只能搭配行首或行尾之一。单独设置或同时设置三个表达式时，此项会被忽略。 |
| EndPattern | string | 条件必填 | 空 | 最后一行的正则表达式。可与 `StartPattern` 配合使用。 |
| FileWriteMode | string | 否 | append | 仅 `whole_file` 模式使用。可选 `append` 或 `overwrite`。一次性任务执行期间应保持文件内容不变。 |
| MaxWholeFileBytes | uint | 否 | 10485760 | 仅在 `Mode: whole_file` 且 `FileWriteMode: overwrite` 时限制大小，单位为字节，默认 10 MiB。超过上限时跳过本次读取。`append` 模式不使用此上限。 |
| UnmatchedContentTreatment | string | 否 | single_line | `single_line` 将未匹配的每一行单独作为一条事件，`discard` 丢弃未匹配内容。 |

一次性导入每行一个 JSON 对象的文件（NDJSON）时，读取最后一块数据可能会把多个对象合在一起，导致解析失败。要确保逐行处理，请保持默认的单行读取方式，先用 [正则解析](../../processor/native/processor-parse-regex-native.md) 提取每一行，再用 [JSON 解析](../../processor/native/processor-parse-json-native.md) 处理该行。将下列片段放在采集配置的顶层，仅适用于单行 JSON 对象。

```yaml
processors:
  - Type: processor_parse_regex_native
    SourceKey: content
    Regex: '(.*)'
    Keys: [line]
  - Type: processor_parse_json_native
    SourceKey: line
    KeepingSourceWhenParseFail: true
```

## 使用场景

### 历史文件采集

* **日志归档**：将历史日志文件批量采集到新的存储系统
* 将历史记录导入另一存储，核验结果后再下线源数据。若需还原原始文件，请另行备份。
* **审计**：导入待审计的历史日志，并在目标存储中设置保留策略

### 数据迁移与处理

* **数据迁移**：将数据从旧系统迁移到新系统
* **数据分析**：对数据进行批量分析处理
* **数据清洗**。通过处理插件规范和清洗数据。
* **数据转换**：将数据转换为新的格式

### 临时采集任务

* **一次性采集**。采集某次故障排查所需的一批文件。
* **测试验证**。使用固定的文件集验证采集配置。

## 样例

### 基础历史文件采集

采集 `/var/log/history` 目录下所有 `.log` 文件，并将结果输出至 stdout。

**配置文件位置**：`/opt/loongcollector/conf/onetime_pipeline_config/local/historical_logs.yaml`

```yaml
enable: true
global:
  ExcutionTimeout: 3600  # 1小时超时
inputs:
  - Type: input_static_file_onetime
    FilePaths:
      - /var/log/history/*.log
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```

### 递归目录搜索

采集 `/var/log/archive` 目录及其子目录中的 `.log` 文件，最大搜索深度为 5 层。

```yaml
enable: true
global:
  ExcutionTimeout: 7200  # 2小时超时
inputs:
  - Type: input_static_file_onetime
    FilePaths:
      - /var/log/archive/**/*.log
    MaxDirSearchDepth: 5
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```

### 多行日志处理

采集包含多行日志的历史文件，使用正则表达式进行日志聚合。

```yaml
enable: true
global:
  ExcutionTimeout: 1800  # 30分钟超时
inputs:
  - Type: input_static_file_onetime
    FilePaths:
      - /var/log/history/*.log
    Multiline:
      StartPattern: ^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}
      UnmatchedContentTreatment: single_line
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```

### 文件过滤配置

从 `/var/log` 向下最多搜索 3 层，排除以 `debug` 或 `trace` 开头的日志文件和两个指定目录。

```yaml
enable: true
global:
  ExcutionTimeout: 600  # 10分钟超时
inputs:
  - Type: input_static_file_onetime
    FilePaths:
      - /var/log/**/*.log
    MaxDirSearchDepth: 3
    ExcludeFiles:
      - "debug*.log"
      - "trace*.log"
    ExcludeDirs:
      - "/var/log/temp"
      - "/var/log/backup"
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```

## 性能优化建议

### 文件路径优化

* 使用精确的文件路径匹配，避免过于宽泛的通配符
* 合理设置 `MaxDirSearchDepth`，避免过深的目录搜索
* 用 `ExcludeDirs` 跳过无关目录，用 `ExcludeFiles` 排除临时文件

### 内存管理

* 按文件大小和数量分批导入，先测试最大的一批文件
* 使用多行聚合时核对首尾匹配规则，防止相邻记录合并成大块
* 观察采集进程的内存峰值，尤其是使用 `whole_file` 的任务

### 并发控制

* 按目录分批提交任务，观察 CPU、内存和输出端积压
* 避免同时处理过多大文件
* 根据试运行的读取和发送耗时设置 `ExcutionTimeout`

## 一次性配置限制与注意事项

### 执行时机与超时机制

1. **执行时机**：LoongCollector 加载有效配置后，扫描当时已有的文件。采集前请确认文件已写完并可读。
2. 在 `global` 中使用源码约定的拼写 `ExcutionTimeout`。省略该字段时，配置不会被识别为一次性任务。请显式指定 600 到 604800 之间的整数秒数，避免因类型错误而采用一周的超时。
3. **自动过期**：超时后任务过期。请核对输出和运行日志，确认文件是否已全部采集。
4. 新任务从文件开头读取，恢复未完成的任务时使用一次性任务自己的检查点。`TailSizeKB`、`UseAutoFixedTailSize` 和 `TailingAllMatchedFiles` 不决定起始位置。仅修改输出端时，默认不会重新读取已经完成的文件。

### 配置要求

1. **全局配置**：将 `ExcutionTimeout` 写入 `global`，不要放在输入插件内。
2. **配置文件位置**：将一次性任务放入下方的专用目录。
3. **文件完整性**：采集完成前不要修改、轮转或删除源文件。
4. **权限要求**：运行账号需要有遍历目录和读取文件的权限。
5. **资源消耗**：导入前检查可用内存、文件句柄上限和输出端吞吐量。

### 配置文件存放目录

根据实例使用的配置根目录选择路径。

**默认配置目录**：

* 路径：安装目录下的 `conf/onetime_pipeline_config/local/`
* 例如：`/opt/loongcollector/conf/onetime_pipeline_config/local/`

**自定义配置目录**：

* 可通过环境变量 `LOONG_CONF_DIR` 自定义配置目录
* 实际路径：`{LOONG_CONF_DIR}/onetime_pipeline_config/local/`

**配置文件命名**：

* 支持 `.yaml`、`.yml` 和 `.json` 格式
* 建议使用有意义的文件名，如 `historical_log_collection.yaml`

### 使用限制

1. **一次性执行**：任务完成后停止读取。需要重新执行时，请核对更新条件和 `ForceRerunWhenUpdate`。
2. **配置隔离**：一次性配置和持续采集配置使用不同目录，但共享进程资源。避免让两者读取同一批日志。
3. **文件发现**：仅在启动时扫描文件，之后新增的文件不会被采集。
4. **错误处理**：根据运行日志排查读取和投递错误。重跑前请核对已写入的数据，避免重复。

## 与 `input_file` 的区别

| 特性 | input_static_file_onetime | input_file |
| --- | --- | --- |
| 执行模式 | OneTime（一次性） | Continuous（持续） |
| 适用场景 | 历史文件批量采集 | 实时日志监控 |
| 资源占用 | 临时占用，采集完成后释放 | 持续占用，长期监控 |
| 文件发现 | 启动时一次性发现所有文件 | 持续监控文件变化 |
| 性能特点 | 批量处理，适合大量文件 | 实时处理，适合持续监控 |
