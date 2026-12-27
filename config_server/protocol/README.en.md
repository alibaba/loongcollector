# Management protocol overview

[Chinese version](README.md)

LoongCollector and ConfigServer synchronize configurations through heartbeats. Use the [usage guide](../../docs/en/config-server/usage-instructions.md) to choose a protocol version, then implement the server against the corresponding Protobuf definitions.

- V1 messages are defined in [agent.proto](v1/agent.proto) and [user.proto](v1/user.proto). The community thread [Help design the server management protocol](https://github.com/alibaba/loongcollector/discussions/404) invites contributions, documents V1, and discusses the upgrade to V2.
- For V2, see [agentV2.proto](v2/agentV2.proto) for field definitions and the [V2 management protocol](v2/README.en.md) for interaction rules. The community discussed V2 in [Redesigning heartbeats and configuration synchronization](https://github.com/alibaba/loongcollector/discussions/1491#discussioncomment-9547735).

Before integrating, check the request paths, message encoding, and configuration deletion behavior against the [communication protocol](../../docs/en/config-server/communication-protocol.md).
