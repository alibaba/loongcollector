# 如何开发原生 Flusher 插件

## 接口定义

除继承自 `Plugin` 的 `Name()` 外，主要接口如下。基类见 [`core/collection_pipeline/plugin/interface/Flusher.h`](https://github.com/alibaba/loongcollector/blob/main/core/collection_pipeline/plugin/interface/Flusher.h)：

```c++
class Flusher : public Plugin {
public:
    virtual bool Init(const Json::Value& config, Json::Value& optionalGoPipeline) = 0;
    virtual bool Start();
    virtual bool Stop(bool isPipelineRemoving);
    virtual bool Send(PipelineEventGroup&& g) = 0;
    virtual bool Flush(size_t key) = 0;
    virtual bool FlushAll() = 0;
};
```

`Send` 接收事件组，`Flush` 刷新指定队列，`FlushAll` 刷新所有队列。三者均返回 `bool`。没有缓存的插件可以让刷新方法直接返回 `true`，例如 [FlusherBlackHole](https://github.com/alibaba/loongcollector/blob/main/core/plugin/flusher/blackhole/FlusherBlackHole.h)。

基于 HTTP 发送时可派生 [`HttpFlusher`](https://github.com/alibaba/loongcollector/blob/main/core/collection_pipeline/plugin/interface/HttpFlusher.h)：

```c++
class HttpFlusher : public Flusher {
public:
    virtual bool BuildRequest(SenderQueueItem* item, std::unique_ptr<HttpSinkRequest>& req,
                              bool* keepItem, std::string* errMsg) = 0;
    virtual void OnSendDone(const HttpResponse& response, SenderQueueItem* item) = 0;
};
```

## Flusher 级组件

### 聚合

批量发送的插件可使用 [Batcher](https://github.com/alibaba/loongcollector/blob/main/core/collection_pipeline/batch/Batcher.h) 合并事件。直接消费事件的插件可自行实现发送策略。
在输出插件的 `Batch` 对象中配置批处理阈值。

| 名称 | 类型 | 默认值 | 说明 |
| --- | --- | --- | --- |
| MinCnt | uint | 各 Flusher 自定 | 触发刷新的事件数 |
| MinSizeBytes | uint | 各 Flusher 自定 | 触发刷新的累计字节数 |
| TimeoutSecs | uint | 各 Flusher 自定 | 批处理超时时间，单位为秒 |

`Batcher` 的主要接口如下。

```c++
template <typename T = EventBatchStatus>
class Batcher {
public:
    bool Init(const Json::Value& config, Flusher* flusher,
              const DefaultFlushStrategyOptions& strategy, bool enableGroupBatch = false);
    void Add(PipelineEventGroup&& g, std::vector<BatchedEventsList>& res);
    void FlushQueue(size_t key, BatchedEventsList& res);
    void FlushAll(std::vector<BatchedEventsList>& res);
};
```

### 序列化

选择与目标格式匹配的 [Serializer](https://github.com/alibaba/loongcollector/blob/main/core/collection_pipeline/serializer/Serializer.h) 特化类型。`EventSerializer`、`EventGroupSerializer` 和 `EventGroupListSerializer` 分别处理事件、事件组和一批事件组。派生类实现 `Serialize`，调用方通过 `DoSerialize` 记录序列化指标。

```c++
template <typename T>
class Serializer {
    virtual bool Serialize(T&& p, std::string& res, std::string& errorMsg) = 0;
};
```

### 压缩（可选）

[Compressor](https://github.com/alibaba/loongcollector/blob/main/core/common/compression/Compressor.h) 的派生类需要在构造时向基类传入 `CompressType`，并实现 `Compress`。调用方使用 `DoCompress`。定义了 `APSARA_UNIT_TEST_MAIN` 的单元测试构建还要求实现 `UnCompress`，调用前需为输出预留空间。未启用压缩时直接传递原始数据，并确保请求头与实际编码一致。

以下是派生类的声明示例，压缩和解压函数需另行实现。

```c++
class ExampleCompressor final : public Compressor {
public:
    explicit ExampleCompressor(CompressType type) : Compressor(type) {}

#ifdef APSARA_UNIT_TEST_MAIN
    bool UnCompress(const std::string& input, std::string& output, std::string& errorMsg) override;
#endif

private:
    bool Compress(const std::string& input, std::string& output, std::string& errorMsg) override;
};
```

## 开发步骤（以 HttpFlusher 为例）

1. 在 [core/plugin/flusher](https://github.com/alibaba/loongcollector/tree/main/core/plugin/flusher) 下创建类，继承 `HttpFlusher`。定义静态字符串 `sName` 并让 `Name()` 返回它。
2. 在 `Init` 中校验地址、批处理和重试参数，初始化所需的序列化器、压缩器与发送队列。
3. 在 `Send`、`Flush` 和 `FlushAll` 中处理就绪的批次。检查序列化和压缩结果，构造 `SenderQueueItem` 并处理入队失败。
4. 在 `BuildRequest` 中构造请求。通过 `OnSendDone` 处理返回状态和响应体，明确哪些错误可以重试、哪些应记录后丢弃。参见 [FlusherSLS](https://github.com/alibaba/loongcollector/blob/main/core/plugin/flusher/sls/FlusherSLS.cpp)。
5. 在 [PluginRegistry.cpp](https://github.com/alibaba/loongcollector/blob/main/core/collection_pipeline/plugin/PluginRegistry.cpp) 中加入头文件，并在 `LoadStaticPlugins()` 中注册。例如，`FlusherExample` 使用 `RegisterFlusherCreator(new StaticFlusherCreator<FlusherExample>());`。
6. 验证单条和批量发送、超时刷新、请求失败、部分写入、队列背压及停止时的尾批处理。对照发送内容和监控指标检查是否存在重复或丢失。
