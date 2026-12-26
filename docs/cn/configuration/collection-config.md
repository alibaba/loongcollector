# 采集配置（collection pipeline）

一份采集配置定义从数据源到输出端的处理流程。最简单的流程只需要一个输入插件和一个输出插件。需要解析、过滤或攒批时，在同一份配置中加入相应插件。

## 存放位置与类别

| 类别 | 用途 | 默认本地目录（相对安装目录） |
| --- | --- | --- |
| 持续采集配置 | 持续读取新增的数据，支持热加载 | `conf/continuous_pipeline_config/local/` |
| 一次性采集配置 | 执行一次采集任务，完成或过期后停止 | `conf/onetime_pipeline_config/local/` |

`LOONG_CONF_DIR` 可替换路径中的 `conf/`。兼容目录见 [Logtail 模式](../installation/logtail-mode.md)。进程级的资源、凭证和扫描参数写入 `conf/instance_config/local/loongcollector_config.json`，参见[系统参数](system-config.md)。

## 格式

每个文件只写一份配置，支持 `.yaml`、`.yml` 和 `.json`。字段名区分大小写。每个插件都是一个对象，必须包含字符串字段 `Type`。请使用[插件概览](../plugins/overview.md)列出的名称，并核对事件类型是否匹配。省略不需要的可选列表。

| 参数 | 类型 | 是否必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| enable | bool | 否 | true | 是否启用当前配置。 |
| global | object | 否 | 空 | 以下全局参数仅作用于本条采集配置。 |
| global.Priority | uint | 否 | 1 | 处理队列的优先级。0 最高，2 最低，大于 2 时按 2 处理。 |
| global.TopicType | string | 否 | none | 日志主题类型。`custom` 设置固定主题，`machine_group_topic` 使用下发的机器组主题。文件采集还支持 `filepath` 和 `default`。 |
| global.TopicFormat | string | 条件必填 | 空 | `custom` 和 `machine_group_topic` 使用非空字符串作为主题。日志组缺少 `__topic__` 时才补充主题。`filepath` 使用正则表达式从路径提取主题。 |
| global.InputIntervalMs | int | 否 | 1000 | Go 周期输入的默认间隔，单位为毫秒。使用插件 `Init` 返回的间隔。返回 0 时优先使用插件级 `IntervalMs`，其次使用此项。实际间隔必须为正，不能用 0 关闭采集。常驻服务自行控制读取时机。 |
| global.InputMaxFirstCollectDelayMs | int | 否 | 10000 | Go 周期采集插件首次采集前的随机延迟上限，单位为毫秒，不超过实际采集间隔。设为 0 可跳过首次随机等待。 |
| global.AggregatIntervalMs | int | 否 | 3000 | 仅当 Go 聚合器 `Init` 返回 0 时，使用此项作为刷新间隔，单位为毫秒。请使用正数，并保留 `AggregatIntervalMs` 的拼写。 |
| global.FlushIntervalMs | int | 否 | 3000 | 兼容参数，单位为毫秒。当前 Go 发送流程从队列接收聚合结果后触发发送，不按此值启动周期定时器。 |
| global.DefaultLogQueueSize | int | 否 | 1000 | Go 输入队列的默认容量，请勿填负数。原生输入转交给不含独立 Go 输入的处理段时，默认混合模式下该队列容量固定为 10。 |
| global.DefaultLogGroupQueueSize | int | 否 | 4 | Go 输出队列的默认容量，以事件组批次计，请勿填负数。恢复待发批次时，容量可能临时增大。 |
| global.EnableTimestampNanosecond | bool | 否 | false | 在支持纳秒精度的处理或序列化路径中保留纳秒时间戳。 |
| global.PipelineMetaTagKey | map[string]string | 否 | 空 | 用逻辑键指定新的组标签名。空字符串表示删除，`__default__` 表示使用表 1 中的默认名。 |
| global.AgentEnvMetaTagKey | map[string]string | 否 | 未设置 | 从 `LOONG_ENV_TAGS` 指定的环境变量中选择要保留的键，并将其映射为组标签名。省略时保留全部已指定变量，空映射表示全部去除。 |
| global.UsingOldContentTag | bool | 否 | false | Go 容器标准输出的兼容选项，见下文。 |
| global.ExcutionTimeout | uint | 一次性任务必填 | 无 | 原样使用 `ExcutionTimeout` 这一拼写。超时时间以秒计，范围为 600～604800，超界时取最近的边界值。持续采集配置应省略该项。 |
| global.ForceRerunWhenUpdate | bool | 否 | false | 一次性配置更新时是否强制重跑。默认在输入配置和超时时间均未变化时沿用已有状态。重跑可能产生重复数据。 |
| inputs | object[] | 是 | 无 | 至少一个[输入插件](../plugins/input/inputs.md)。 |
| processors | object[] | 否 | 空 | 按顺序执行的[处理插件](../plugins/processor/processors.md)。 |
| aggregators | object[] | 否 | 空 | 仅用于经 Go 投递的流程。省略此项或指定一个[聚合插件](../plugins/aggregator/aggregators.md)，空数组无效。 |
| flushers | object[] | 是 | 无 | 至少一个[输出插件](../plugins/flusher/flushers.md)。 |
| extensions | object[] | 否 | 空 | 仅用于经 Go 投递的流程，按插件要求引用[扩展](../plugins/extension/extensions.md)。 |

组合插件时请遵循以下规则。

1. 同一配置不能混用原生输入和 Go 输入。`input_file`、`input_container_stdio` 和 `input_static_file_onetime` 各自都必须是该配置的唯一输入。`FilePaths` 只允许配置一个路径。全局单例输入还受[进程内实例数限制](../plugins/input/inputs.md#使用说明)。
2. 原生输入可以先接原生处理插件，再接 Go 处理插件。Go 输入只能接 Go 处理插件。使用 `processor_spl` 时必须使用原生输入，且 `processors` 只能包含该插件。
3. 只要输入、处理或输出阶段使用 Go 插件，数据就经 Go 投递。此时可使用多个 Go 输出插件，原生输出只允许一个 `flusher_sls`，不能使用 `Match`。
4. 全原生流程可在各输出插件上配置 [`Match` 路由](../plugins/flusher/native/router.md)。请省略 `aggregators` 和 `extensions`，包括空数组。

解析配置时，字符串中的 `${NAME}` 会替换为进程环境变量的值。使用 `${NAME:default}` 可为未定义的变量提供默认值。变量未定义且没有默认值时替换为空字符串。`$$` 表示字面量 `$`。替换后仍然是字符串，请直接用数值或布尔值配置相应类型的字段。替换后的配置可能写入采集器的运行日志。环境变量替换不能隐藏敏感值，请限制配置和日志文件的访问权限，不要在共享示例、标签或日志片段中暴露凭证。

## 组织形式与热加载

采集器使用去掉最后一个扩展名的文件名标识配置。持续采集、一次性任务和远程下发的采集配置共用名称空间。请为每份配置使用不同的名称，避免同时放入 `app.yaml` 和 `app.json`，也不要使用保留名称 `region_config` 和 `readable_region_config`。

* **更新配置**。先在监听目录外校验文件，再在同一文件系统内原子替换目标文件。采集器根据文件大小或修改时间判断变化。内容长度不变时，请确保修改时间发生变化。
* **停止采集**。将配置移出所有监听目录，或在原文件中保留有效配置并设置布尔值 `enable: false`。不要仅将 `app.yaml` 改名为 `app.bak`，也不要在监听目录内保留同名备份。[配置扫描器](https://github.com/alibaba/loongcollector/blob/main/core/config/watcher/PipelineConfigWatcher.cpp)先登记文件名，再检查扩展名。即使备份文件无法加载，旧流水线也可能继续运行。

LoongCollector 定期扫描配置目录。`config_scan_interval` 默认是 10 秒。实际生效还需要解析配置和初始化插件。请查看[运行日志](logging.md)，确认新配置加载成功，并用一条可识别的新数据验证输出。一次性任务另需遵循[执行与重跑规则](../plugins/input/native/input-static-file-onetime.md)。

## 示例

下面的配置读取 `/home/test-log/reg.log`。追加 `2026-01-02 request completed` 和换行符后，标准输出中的 `time` 字段为 `2026-01-02`，`msg` 字段为 `request completed`。

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/reg.log
processors:
  - Type: processor_parse_regex_native
    SourceKey: content
    Regex: '^(\d{4}-\d{2}-\d{2})\s+(.*)$'
    Keys:
      - time
      - msg
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

更多场景见仓库中的 [example_config](../../../example_config/README.md)。

表 1 列出开源版 `PipelineMetaTagKey` 支持的主机标签。

| 配置项 | 是否默认添加 | 默认标签名 |
| --- | --- | --- |
| HOST_NAME | 是 | `__hostname__` |
| HOST_IP | 是 | `__host_ip__` |

### Go 标准输出标签兼容

`global.UsingOldContentTag` 适用于显式配置 `UsePipelineEventTags: true` 的 `service_docker_stdout` 和 `service_docker_stdout_raw`。此时默认 `false`，容器字段与原生 `input_container_stdio` 一样写入事件组标签。设置为 `true` 时写入日志正文。输入省略 `UsePipelineEventTags` 或设为 `false` 时，始终保留原有正文格式。

### Go 事件 Pipeline

Go 插件管理器使用 `PipelineGroupEvents`，C++ 输入通过 `PipelineEventGroup` protobuf 进入处理链。旧配置中的 `global.StructureType: v2` 仍可读取。请从新配置省略该字段，并从原来显式填写 `v1` 的配置中移除。

未配置 aggregator 时，Go Pipeline 使用默认的上下文聚合器，按来源、元数据和组标签攒批，并在达到容量或刷新周期时输出。显式配置的 aggregator 优先。

发往 SLS 时，C++ 按最终日志组大小检查 `max_send_log_group_size`。超过上限的 Go 批次按原顺序拆分后重试。单个事件连同组标签仍超过上限时，该事件会被丢弃并告警，其他事件继续发送。

采集、处理、聚合和发送统一使用事件接口。SLS protobuf 留在协议编码和解码边界。
