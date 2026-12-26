# Write a Go flusher

Go flushers receive aggregated event groups, encode them in the destination protocol, and deliver the data. See [flusher.go](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/flusher.go) for the interface.

## Flusher interface

```go
type Flusher interface {
    Init(Context) error
    Description() string
    IsReady(projectName string, logstoreName string, logstoreKey int64) bool
    SetUrgent(flag bool)
    Stop() error
    Export([]*models.PipelineGroupEvents, PipelineContext) error
}
```

* `Init` validates the destination and settings and initializes connections, encoders, and authentication extensions. `Description` returns a short description.
* `IsReady` checks whether the flusher can accept the next batch. During normal operation, the [plugin manager](https://github.com/alibaba/loongcollector/blob/main/pluginmanager/plugin_runner_runtime.go) waits for all Go outputs in the pipeline to become ready, then calls `Export` on each in sequence. One unready output can block the others.
* `Export` may receive multiple event groups. Iterate through all events and avoid modifying data that other outputs also read. Returning an error triggers an error log but does not automatically retry the entire batch. If you implement retries, specify timeouts, backoff, retry limits, and how to handle duplicate writes.
* `SetUrgent` signals that the instance is about to stop. For an individual pipeline, `true` indicates removal and `false` may indicate a reload. Stopping all pipelines can also pass `true`, so do not infer process exit from the flag. The framework may still call `IsReady` and `Export` for remaining data. Finish flushing in `Stop` before releasing connections, timers, and background goroutines.

## Develop a flusher

1. Choose a [conversion protocol](../../log-protocol/converter.md), list supported event types, and describe how to handle other types. See [flusher_stdout](https://github.com/alibaba/loongcollector/blob/main/plugins/flusher/stdout/flusher_stdout.go) and [flusher_http](https://github.com/alibaba/loongcollector/blob/main/plugins/flusher/http/flusher_http.go).
2. In `init`, call [pipeline.AddFlusherCreator](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/plugin.go) or register a constructor in `pipeline.Flushers` that returns a fresh instance. Prefix the plugin name with `flusher_` and set `Type` to the registered name.
3. Use a local receiver to check request headers, encoding, batch size, and contents. Test timeouts, partial failures, prolonged unavailability, shutdown, and restart.
4. Add the package to the [plugin manifest](how-to-custom-builtin-plugins.md), run `make import_plugins`, and check the generated imports. Run the [unit tests](../../test/unit-test.md), [end-to-end tests](../../test/e2e-test.md), and `make lint`. In the pull request, describe when to use the plugin, how to configure it, and what you verified.
