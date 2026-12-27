# 使用介绍

## 简介

目前开源版 LoongCollector 默认采用本地采集配置管理模式，当涉及实例数较多时，需要逐个实例进行配置变更，管理比较复杂。

此外，多实例场景下 LoongCollector 的版本信息、运行状态等也缺乏统一的监控。因此，需要提供全局管控服务用于对 LoongCollector 的采集配置、版本信息、运行状态等进行统一的管理。

社区 [ConfigServer](https://github.com/iLogtail/ConfigServer) 就是这样的一款管控工具，目前支持：

* LoongCollector 注册到 ConfigServer
* 以 Agent 组的形式对 LoongCollector 进行统一管理
* 远程批量配置 LoongCollector 的采集配置
* 监控 LoongCollector 的运行状态

采集器通过心跳上报实例信息并获取配置变更。V1 上报的版本号只表示客户端记录的版本。要跟踪配置的应用状态，请使用 V2，并核对实际采集结果。

先核对服务端的协议版本。社区 [ConfigServer 的路由](https://github.com/iLogtail/ConfigServer/blob/fd64f6c98c137ac1e57391788bc423f53c32804a/router/router.go)对应 V1，使用 `/Agent/HeartBeat`。实现 V2 协议的服务端使用 `/Agent/Heartbeat`。两者的请求结构、标签语义和配置文件格式均有区别，详见[通信协议](communication-protocol.md)。

1. 选择与服务端匹配的配置。将以下两种示例中的**一种**合并到[实例配置](../configuration/system-config.md)的顶层，保留已有配置项。示例假设服务端在本机监听 8899 端口。请使用 `主机:端口`，不带协议和路径。

    连接社区 V1 服务端。`ilogtail_tags` 中的值会作为字符串列表上报。

    ```json
    {
      "ilogtail_configserver_address": ["127.0.0.1:8899"],
      "ilogtail_tags": {"environment": "demo"}
    }
    ```

    连接支持 V2 的服务端。当前只读取 `config_server_list` 第一项中的 `endpoint_list`，标签同时保留键和值。

    ```json
    {
      "config_server_list": [
        {"endpoint_list": ["127.0.0.1:8899"]}
      ],
      "ilogtail_tags": {"environment": "demo"}
    }
    ```

2. 在隔离且受信任的网络中启动服务端，重启测试实例。采集器主动发起明文 HTTP 请求，无需向服务端开放采集器的监听端口。跨网络时请使用受保护的通道，并限制服务端的访问范围和配置发布权限。诊断日志可能记录请求正文。请勿在标签、错误信息和测试配置中写入凭证，分享日志前先脱敏。
3. 在服务端核对实例标识、版本和标签，先向测试实例下发一个使用 `flusher_stdout` 的任务。检查 `conf/continuous_pipeline_config/common/` 中的 V1 YAML 文件，或 `conf/continuous_pipeline_config/common_v2/` 中的 V2 JSON 文件，再验证实际输出。远程任务和本地任务应使用不同名称。实现服务端时，错误响应必须清空变更列表，避免误更新或删除配置。详见[API 响应规范](communication-protocol.md#api-响应规范)。
4. 在服务端更新或撤销测试任务，确认对应文件和采集结果发生变化。远程配置由服务端维护，避免直接修改这些文件。V2 的实例配置保存在 `conf/instance_config/common_v2/`。若自定义了配置根目录，请替换以上路径中的 `conf/`。

社区服务端的构建、存储和用户接口见 [ConfigServer 仓库](https://github.com/iLogtail/ConfigServer)。接入其他实现时，请根据服务端提供的功能决定是否使用分组、批量绑定和状态查询。
