# Batching

Aggregators batch events to reduce the number of requests. Only pipelines that use the Go delivery path support `aggregators`. Omit it or specify one aggregator. An explicit `aggregators: []` prevents the configuration from loading.

* You can configure an aggregator when using a Go input, processor or flusher. The default is the [context aggregator](aggregator-context.md).
* In an all-native pipeline, the flusher handles batching. Omit `aggregators`. Even an empty array prevents the configuration from loading. See the individual [flusher guides](../flusher/flushers.md) for native batching options.
* A Go pipeline can feed a single native [`flusher_sls`](../flusher/native/flusher-sls.md). Other native flushers cannot follow the Go pipeline.

For example, if `input_file` writes directly to `flusher_sls`, use the SLS batching options. Adding a Go processor such as `processor_regex` between them lets you configure a Go aggregator.
