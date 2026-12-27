# Write a subscriber

In end-to-end tests, a subscriber reads the data sent by LoongCollector so assertion steps can verify it. When testing a new output, first check whether an [existing subscriber](https://github.com/alibaba/loongcollector/tree/main/test/engine/setup/subscriber) can read the destination.

## Subscriber interface

The [interface](https://github.com/alibaba/loongcollector/blob/main/test/engine/setup/subscriber/subscriber.go) is defined as follows.

```go
type Subscriber interface {
    doc.Doc
    Name() string
    Stop() error
    GetData(sql string, startTime int32) ([]*Batch, error)
    FlusherConfig() string
}
```

- `doc.Doc` requires `Description() string`. The `Name` method returns the subscriber name.
- `GetData` queries the backend and returns observations. Each [`Batch`](https://github.com/alibaba/loongcollector/blob/main/test/engine/setup/subscriber/observation.go) contains tags and multiple records. Use `[]Field` to preserve field order and duplicate keys. Convert backend timestamps to Unix nanoseconds. The gRPC subscriber also implements `GetEventData` for steps that inspect the event model directly.
- `FlusherConfig` returns the corresponding `flushers` configuration fragment. The endpoint must be reachable from the LoongCollector container.
- `Stop` stops receiving data and releases connections and listening ports. Subscribers that listen for incoming data can start a server in the constructor.

## Develop a subscriber

1. Create a Go file in `test/engine/setup/subscriber/` and implement the interface above. See the [gRPC subscriber](https://github.com/alibaba/loongcollector/blob/main/test/engine/setup/subscriber/grpc.go) for defaults, server startup, and cleanup.
2. Call `RegisterCreator(name, creator)` in `init`. The `Creator` signature is `func(spec map[string]interface{}) (Subscriber, error)`. Parse the supplied YAML, validate required fields, and return a working instance. Use `doc.Register` to register the documentation.
3. Use the registered name in the scenario's `case.feature`. The example uses the built-in gRPC subscriber. The spelling `subcribe` matches the [step registration](https://github.com/alibaba/loongcollector/blob/main/test/engine/steps.go).

    ```gherkin
    Given subcribe data from {grpc} with config
    """
    Address: ":9000"
    """
    ```

4. Add steps for configuration, data generation, and assertions. Follow [End-to-end tests](e2e-test.md) to run the scenario. Verify that the expected fields arrive and the port is released when the test exits.
