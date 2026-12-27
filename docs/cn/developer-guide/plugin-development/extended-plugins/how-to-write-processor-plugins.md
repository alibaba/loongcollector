# 如何开发 Processor 插件

Go 处理插件按顺序处理事件组，接口定义见 [processor.go](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/processor.go)。

```go
type Processor interface {
    Init(Context) error
    Description() string
    Process(*models.PipelineGroupEvents, PipelineContext)
}
```

`Process` 没有返回值，处理后必须将需要保留的事件提交给下游。事件组可能为空，也可能同时包含日志、指标和链路数据。只取 `Events[0]` 会漏掉其他事件，直接断言为日志还可能引发 panic。

下面是一个可注册的最小插件。它只给日志增加字段，保留原有事件顺序、指标和链路数据。

```go
package mark

import (
    "github.com/alibaba/ilogtail/pkg/models"
    "github.com/alibaba/ilogtail/pkg/pipeline"
)

type Marker struct{}

func (*Marker) Init(pipeline.Context) error { return nil }
func (*Marker) Description() string { return "Mark log events" }

func (*Marker) Process(in *models.PipelineGroupEvents, ctx pipeline.PipelineContext) {
    pipeline.ProcessLogEventsOnly(in, ctx, func(log *models.Log) {
        log.GetIndices().Add("processed", "true")
    })
}

func init() {
    pipeline.AddProcessorCreator("processor_mark", func() pipeline.Processor {
        return &Marker{}
    })
}
```

[pipeline.ProcessLogEventsOnly](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/events.go) 会提交整个事件组，请勿再次提交。如果按事件类型自行遍历并修改原事件组，请在完成后调用 `pipeline.CollectGroupEvents(ctx, in)`。要过滤事件时，先构造需要保留的事件列表。

## Processor 开发流程

1. 定义输入类型、缺失字段和转换失败时的行为。可参考 [processor_add_fields](https://github.com/alibaba/loongcollector/blob/main/plugins/processor/addfields/processor_add_fields.go)。
2. 在 `init` 中调用 [pipeline.AddProcessorCreator](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/plugin.go)，或向 `pipeline.Processors` 注册返回新实例的构造函数。使用 `processor_` 前缀命名插件，采集配置中的 `Type` 应与注册名一致。
3. 验证空组、首条为指标、同组多条日志和混合事件。检查事件数、顺序以及组标签是否符合预期。执行 `python3 scripts/lint_process_events0.py` 检查对首条事件的不安全访问。
4. 将插件包加入[插件引用文件](how-to-custom-builtin-plugins.md)，执行 `make import_plugins` 并检查生成的导入。完成[单元测试](../../test/unit-test.md)、[E2E 测试](../../test/e2e-test.md)和 `make lint` 后，在 PR 中说明适用场景、配置方法和验证结果。

## Processor 准入性能规范

以包含 512 个随机字符的日志为基础用例，完整执行一次处理逻辑。原有准入基准为每秒 40000 条。报告吞吐量时，请同时给出 CPU、并发度、事件组大小、插件参数、测试时长和内存分配情况，便于复现。

## 依赖路径

仓库根模块名为 `github.com/alibaba/ilogtail`。公共事件类型和插件接口分别在 `github.com/alibaba/ilogtail/pkg/models` 和 `github.com/alibaba/ilogtail/pkg/pipeline` 中。
