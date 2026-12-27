# 如何开发原生 Input 插件

## 工作模式

一个原生输入实例负责一份输入配置的解析、启动和停止。需要轮询、监听或多个实例共享线程时，可以把调度工作交给 Runner。输入插件采集数据后，将[事件组](../../data-model-cpp.md)交给处理队列。确保实例停止时不再访问已经释放的配置上下文。

## 接口定义（C++）

[Input](https://github.com/alibaba/loongcollector/blob/main/core/collection_pipeline/plugin/interface/Input.h) 继承 [Plugin](https://github.com/alibaba/loongcollector/blob/main/core/collection_pipeline/plugin/interface/Plugin.h)。以下是一个持续采集插件的类声明示例，具体实现可参考 [InputInternalMetrics](https://github.com/alibaba/loongcollector/blob/main/core/plugin/input/InputInternalMetrics.cpp)。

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

将 `sName` 的定义放在一个 `.cpp` 文件中，避免重复定义。`StaticInputCreator` 通过该成员获取注册名。`GetProcessQueueType` 返回处理队列类型，同一条流水线中的输入必须使用相同的队列类型。需要扩展子输入时，可重写 `ExpandAdditionalInputs`。

## 开发步骤

1. 在 [core/plugin/input](https://github.com/alibaba/loongcollector/tree/main/core/plugin/input) 下创建头文件和实现文件。核对 [input.cmake](https://github.com/alibaba/loongcollector/blob/main/core/plugin/input/input.cmake) 的平台条件。仅支持某个平台时，同步限制源文件、头文件引用和注册代码。
2. 在 `Init` 中解析和校验配置。必填项不合法时返回 `false`，记录参数名与原因，避免输出敏感值。需要补充 Go 侧配置时使用 `optionalGoPipeline`。在 `Start` 中启动服务或向 Runner 注册，在 `Stop` 中注销并停止相关任务。
3. 需要共享 Runner 时，继承 [InputRunner](https://github.com/alibaba/loongcollector/blob/main/core/runner/InputRunner.h)。实现 `Init()`、`Stop()` 和 `HasRegisteredPlugins() const`。基类构造函数向 [CollectionPipelineManager](https://github.com/alibaba/loongcollector/blob/main/core/collection_pipeline/CollectionPipelineManager.cpp) 注册 Runner。配置更新完成后，管理器会停止不再有注册实例的 Runner。确保重复初始化和停止安全。
4. 通过 `mContext->GetProcessQueueKey()` 取得处理队列键，并保留框架为实例设置的 `mIndex`。下例将组提交给 [ProcessorRunner](https://github.com/alibaba/loongcollector/blob/main/core/runner/ProcessorRunner.cpp)，可以放在返回 `bool` 的成员函数中。

   ```c++
   return ProcessorRunner::GetInstance()->PushQueue(
       mContext->GetProcessQueueKey(), mIndex, std::move(group));
   ```

   `PushQueue` 默认尝试一次。成功后事件组已被移走，失败时会把组移回调用方的对象。根据数据源的背压能力处理失败，并记录拒绝或丢弃的事件数。
5. 在 [PluginRegistry.cpp](https://github.com/alibaba/loongcollector/blob/main/core/collection_pipeline/plugin/PluginRegistry.cpp) 引入头文件，在 `LoadStaticPlugins()` 中按采集模式选择注册方法。持续采集示例如下。

   ```c++
   RegisterContinuousInputCreator(new StaticInputCreator<InputExample>());
   ```

   一次性采集使用 `RegisterOnetimeInputCreator`。第二个参数 `isSingleton` 默认是 `false`，只有进程内只允许一个实例时才传 `true`。
6. [编译](../../../installation/sources/build.md)后，验证配置加载、正常产出、队列满、配置更新和移除。编写[单元测试](../../test/unit-test.md)和 [E2E 测试](../../test/e2e-test.md)，检查停止后是否仍有未退出的线程、回调或未提交的进度。
