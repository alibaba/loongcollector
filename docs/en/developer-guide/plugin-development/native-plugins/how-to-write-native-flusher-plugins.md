# Write a native flusher

## Interface

In addition to `Name()` inherited from `Plugin`, implement the following core methods. See the [`core/collection_pipeline/plugin/interface/Flusher.h`](https://github.com/alibaba/loongcollector/blob/main/core/collection_pipeline/plugin/interface/Flusher.h) base class.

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

`Send` accepts an event group, `Flush` flushes a specific queue, and `FlushAll` flushes all queues. All three return `bool`. Plugins without a buffer can return `true` from the flush methods, as [FlusherBlackHole](https://github.com/alibaba/loongcollector/blob/main/core/plugin/flusher/blackhole/FlusherBlackHole.h) does.

For HTTP delivery, derive from [`HttpFlusher`](https://github.com/alibaba/loongcollector/blob/main/core/collection_pipeline/plugin/interface/HttpFlusher.h).

```c++
class HttpFlusher : public Flusher {
public:
    virtual bool BuildRequest(SenderQueueItem* item, std::unique_ptr<HttpSinkRequest>& req,
                              bool* keepItem, std::string* errMsg) = 0;
    virtual void OnSendDone(const HttpResponse& response, SenderQueueItem* item) = 0;
};
```

## Flusher components

### Batching

Flushers that send batches can combine events with [Batcher](https://github.com/alibaba/loongcollector/blob/main/core/collection_pipeline/batch/Batcher.h). Flushers that consume events directly can implement their own delivery policies.
Set batching thresholds in the flusher's `Batch` object.

| Name | Type | Default | Description |
| --- | --- | --- | --- |
| MinCnt | uint | Flusher-specific | Event count that triggers a flush |
| MinSizeBytes | uint | Flusher-specific | Total byte count that triggers a flush |
| TimeoutSecs | uint | Flusher-specific | Batch timeout in seconds |

The main `Batcher` methods are shown below.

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

### Serialization

Choose a [Serializer](https://github.com/alibaba/loongcollector/blob/main/core/collection_pipeline/serializer/Serializer.h) specialization for the target format. `EventSerializer` handles one event, `EventGroupSerializer` handles one group, and `EventGroupListSerializer` handles a batch of groups. Implement `Serialize` in the derived class. Call `DoSerialize` to record serialization metrics.

```c++
template <typename T>
class Serializer {
    virtual bool Serialize(T&& p, std::string& res, std::string& errorMsg) = 0;
};
```

### Optional compression

A [Compressor](https://github.com/alibaba/loongcollector/blob/main/core/common/compression/Compressor.h) subclass must pass `CompressType` to the base constructor and implement `Compress`. Callers use `DoCompress`. Unit test builds that define `APSARA_UNIT_TEST_MAIN` also require `UnCompress`. Allocate space for its output before calling it. When compression is disabled, pass the original bytes through and ensure that the request headers describe the actual encoding.

Here is an example declaration. Supply your own compression and decompression implementations.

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

## Develop an HTTP flusher

1. Create a class under [core/plugin/flusher](https://github.com/alibaba/loongcollector/tree/main/core/plugin/flusher) that derives from `HttpFlusher`. Define the static string `sName` and return it from `Name()`.
2. In `Init`, validate the address, batching, and retry settings. Initialize the serializers, compressors, and send queues you need.
3. Handle ready batches in `Send`, `Flush`, and `FlushAll`. Check serialization and compression results, construct a `SenderQueueItem`, and handle enqueue failures.
4. Build the request in `BuildRequest`. In `OnSendDone`, handle the response status and body. Specify which errors allow retries and which require logging and dropping the batch. See [FlusherSLS](https://github.com/alibaba/loongcollector/blob/main/core/plugin/flusher/sls/FlusherSLS.cpp).
5. Include the header in [PluginRegistry.cpp](https://github.com/alibaba/loongcollector/blob/main/core/collection_pipeline/plugin/PluginRegistry.cpp) and register the plugin in `LoadStaticPlugins()`. For example, register `FlusherExample` with `RegisterFlusherCreator(new StaticFlusherCreator<FlusherExample>());`.
6. Test single and batch delivery, timed flushes, failed requests, partial writes, queue backpressure, and final batches at shutdown. Compare sent data with monitoring metrics to detect duplicates and losses.
