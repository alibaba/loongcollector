# Write a Go processor

Go processors run in sequence on event groups. See [processor.go](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/processor.go) for the interface.

```go
type Processor interface {
    Init(Context) error
    Description() string
    Process(*models.PipelineGroupEvents, PipelineContext)
}
```

`Process` has no return value. Submit all events to keep to the next stage. A group may be empty or contain a mix of logs, metrics, and spans. Reading only `Events[0]` skips other events, and an unchecked log type assertion can panic.

This minimal plugin is ready to register. It adds a field to logs and preserves the original event order, metrics, and spans.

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

[pipeline.ProcessLogEventsOnly](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/events.go) submits the entire group. Do not submit it again. If you iterate by event type and modify the original group yourself, call `pipeline.CollectGroupEvents(ctx, in)` when finished. To filter events, first build the list of events to keep.

## Develop a processor

1. Define accepted event types and behavior for missing fields and failed conversions. See [processor_add_fields](https://github.com/alibaba/loongcollector/blob/main/plugins/processor/addfields/processor_add_fields.go).
2. In `init`, call [pipeline.AddProcessorCreator](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/plugin.go) or register a constructor in `pipeline.Processors` that returns a fresh instance. Prefix the plugin name with `processor_` and set `Type` to the registered name.
3. Test empty groups, a metric as the first event, multiple logs in a group, and mixed event types. Verify event counts, order, and group tags. Run `python3 scripts/lint_process_events0.py` to check for unsafe access to the first event.
4. Add the package to the [plugin manifest](how-to-custom-builtin-plugins.md), run `make import_plugins`, and check the generated imports. Run the [unit tests](../../test/unit-test.md), [end-to-end tests](../../test/e2e-test.md), and `make lint`. In the pull request, describe when to use the plugin, how to configure it, and what you verified.

## Processor performance criteria

For the baseline, run the complete processing logic on logs containing 512 random characters each. The original acceptance benchmark was 40,000 records per second. Report CPU, concurrency, event group size, plugin parameters, test duration, and allocations alongside throughput so others can reproduce the measurements.

## Dependency paths

The root module is `github.com/alibaba/ilogtail`. Shared event types live in `github.com/alibaba/ilogtail/pkg/models` and plugin interfaces in `github.com/alibaba/ilogtail/pkg/pipeline`.
