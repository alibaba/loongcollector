# 管控协议说明

[English version](README.en.md)

LoongCollector 与 ConfigServer 通过心跳同步配置。请先按[使用介绍](../../docs/cn/config-server/usage-instructions.md)选择协议版本，再根据对应的 Protobuf 定义实现服务端。

- V1 的消息定义见 [agent.proto](v1/agent.proto) 和 [user.proto](v1/user.proto)。设计背景见[管控协议共建讨论](https://github.com/alibaba/loongcollector/discussions/404)。
- V2 的字段定义见 [agentV2.proto](v2/agentV2.proto)，交互约定见 [V2 管控协议](v2/README.md)。历史方案见[心跳与配置同步流程讨论](https://github.com/alibaba/loongcollector/discussions/1491#discussioncomment-9547735)。

接入前请对照[通信协议](../../docs/cn/config-server/communication-protocol.md)检查请求路径、消息编码和配置删除方式。
