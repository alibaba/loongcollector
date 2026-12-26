# Management protocol overview

[Chinese version](README.md)

LoongCollector and ConfigServer synchronize configurations through heartbeats. Use the [usage guide](../../docs/en/config-server/usage-instructions.md) to choose a protocol version, then implement the server against the corresponding Protobuf definitions.

- See [agent.proto](v1/agent.proto) and [user.proto](v1/user.proto) for V1 messages and the [management protocol design discussion](https://github.com/alibaba/loongcollector/discussions/404) for background.
- For V2, see [agentV2.proto](v2/agentV2.proto) for field definitions and the [V2 management protocol](v2/README.en.md) for interaction rules. The [discussion of heartbeat and configuration synchronization](https://github.com/alibaba/loongcollector/discussions/1491#discussioncomment-9547735) describes the earlier design.

Before integrating, check the request paths, message encoding, and configuration deletion behavior against the [communication protocol](../../docs/en/config-server/communication-protocol.md).
