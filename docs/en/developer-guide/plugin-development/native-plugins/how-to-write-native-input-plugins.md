# Write a native input

## Execution model

Each native input instance parses, starts, and stops one input configuration. For polling, listening, or sharing a thread across instances, delegate scheduling to a runner. The input sends [event groups](../../data-model-cpp.md) to a processing queue. Ensure that stopping the instance prevents further access to released configuration context.

## C++ interface

[Input](https://github.com/alibaba/loongcollector/blob/main/core/collection_pipeline/plugin/interface/Input.h) derives from [Plugin](https://github.com/alibaba/loongcollector/blob/main/core/collection_pipeline/plugin/interface/Plugin.h). The following declaration illustrates a continuous input. See [InputInternalMetrics](https://github.com/alibaba/loongcollector/blob/main/core/plugin/input/InputInternalMetrics.cpp) for an implementation.

```c++
#include "collection_pipeline/plugin/interface/Input.h"

namespace logtail {
class InputExample : public Input {
public:
    static const std::string sName;

    const std::string& Name() const override { return sName; }
    bool Init(const Json::Value& config, Json::Value& optionalGoPipeline) override;
    bool Start() override;
    bool Stop(bool isPipelineRemoving) override;
    QueueType GetProcessQueueType() const override { return QueueType::COUNT_BOUNDED; }
};

const std::string InputExample::sName = "input_example";
} // namespace logtail
```

Define `sName` in a single `.cpp` file to avoid duplicate definitions. `StaticInputCreator` reads this member to obtain the registration name. `GetProcessQueueType` returns the processing queue type. All inputs in a pipeline must use the same type. Override `ExpandAdditionalInputs` to add child inputs if needed.

## Development steps

1. Create the header and implementation files in [core/plugin/input](https://github.com/alibaba/loongcollector/tree/main/core/plugin/input). Check the platform conditions in [input.cmake](https://github.com/alibaba/loongcollector/blob/main/core/plugin/input/input.cmake). For a platform-specific input, guard the source files, header includes, and registration code consistently.
2. Parse and validate settings in `Init`. If a required setting is invalid, return `false` and log the parameter name and reason without exposing sensitive values. Use `optionalGoPipeline` for additional Go settings. Start services or register with a runner in `Start`. Unregister and stop related tasks in `Stop`.
3. To share a runner, derive from [InputRunner](https://github.com/alibaba/loongcollector/blob/main/core/runner/InputRunner.h). Implement `Init()`, `Stop()`, and `HasRegisteredPlugins() const`. The base constructor registers the runner with [CollectionPipelineManager](https://github.com/alibaba/loongcollector/blob/main/core/collection_pipeline/CollectionPipelineManager.cpp). After a configuration update, the manager stops runners with no registered instances. Make repeated initialization and shutdown safe.
4. Get the processing queue key through `mContext->GetProcessQueueKey()` and keep the `mIndex` assigned by the framework. The following snippet submits groups to [ProcessorRunner](https://github.com/alibaba/loongcollector/blob/main/core/runner/ProcessorRunner.cpp) from a member function returning `bool`.

   ```c++
   return ProcessorRunner::GetInstance()->PushQueue(
       mContext->GetProcessQueueKey(), mIndex, std::move(group));
   ```

   By default, `PushQueue` makes one attempt. On success it moves the event group out of the caller's object. On failure it moves the group back. Handle failures according to the source's backpressure support and record how many events were rejected or dropped.
5. Include the header in [PluginRegistry.cpp](https://github.com/alibaba/loongcollector/blob/main/core/collection_pipeline/plugin/PluginRegistry.cpp). In `LoadStaticPlugins()`, choose the registration method for the collection mode. This example registers a continuous input.

   ```c++
   RegisterContinuousInputCreator(new StaticInputCreator<InputExample>());
   ```

   For one-time collection, use `RegisterOnetimeInputCreator`. The second argument, `isSingleton`, defaults to `false`. Pass `true` only if the process allows a single instance.
6. After [building](../../../installation/sources/build.md), test configuration loading, normal output, full queues, updates, and removal. Write [unit tests](../../test/unit-test.md) and [end-to-end tests](../../test/e2e-test.md) to check for lingering threads, callbacks, or uncommitted progress after shutdown.
