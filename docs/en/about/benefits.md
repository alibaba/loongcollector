# Product advantages

Fluent Bit, OpenTelemetry Collector, and Vector are all well regarded in the observability community. Fluent Bit is known for its small footprint and speed. As a CNCF project, OpenTelemetry has built a rich ecosystem around the Collector. With Datadog's backing, Vector offers another way to process data by combining Observability Pipelines with the Vector Remap Language (VRL).

LoongCollector started with logs. As we expand its support for metrics and traces, our aim is to collect more kinds of telemetry with a single agent. We focus on performance, stability, flexible configuration, and programmability. Our management tools let teams manage large numbers of collection configurations across a fleet.

> This table preserves the community's comparison at the time of writing. The performance figures reflect the workloads tested then. Features may vary across releases of each project.

| Category | Capability | LoongCollector | Fluent Bit | OpenTelemetry Collector | Vector |
| :--- | :--- | :--- | :--- | :--- | :--- |
| Collection | Logs | Strong. Many input and processing plugins.<br/>Particularly well suited to Kubernetes, with container stdout collection and automatic tagging. | Strong | Moderate | Moderate |
| | Metrics | Good. Native host metrics and Prometheus scraping.<br/>Further eBPF enhancements planned. | Moderate. Early stages. | Good. Broad coverage of sources, though many were in Alpha. | Moderate |
| | Traces | Moderate. Primarily forwarding. | Moderate. Primarily forwarding. | Strong | Moderate |
| Performance and reliability | Throughput and resource use | High performance. 200 MB/s per CPU core in minimal log collection mode.<br/>Low resource use. | High performance.<br/>Low resource use. | Moderate performance.<br/>High resource use. | Moderate performance.<br/>Moderate resource use. |
| | Reliability | Checkpointing<br/>Multilevel queues with high and low watermarks<br/>Tenant isolation<br/>Process-wide resource controls | Optional disk buffering<br/>Checkpointing | Optional disk buffering<br/>Common retry framework for exporters | Buffer model<br/>Event acknowledgments |
| Programmability | Plugin development languages | C++, Go | C++, Go, Lua, WebAssembly | Go | Rust |
| | Advanced data processing | High-performance processing and orchestration with SPL | SQL-based stream processor | OpenTelemetry Transformation Language (OTTL) | VRL |
| | Pipeline composition | Combine plugins written in different languages | Match tags | Connectors | Specify upstream components in the inputs setting |
| Management | Fleet management | Open management protocol<br/>Machine groups and heartbeats<br/>Configuration hot reload<br/>ConfigServer implementation | None | OpAMP server | None |
| | Kubernetes Operator<br/>and CRDs | Supported in the commercial edition. Open source support planned. | Fluent Operator | OpenTelemetry Operator | None |
