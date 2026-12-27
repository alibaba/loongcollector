# 增加新的日志协议

先确认现有[转换器](converter.md)能否满足目标格式。只有字段名或标签名不同的 JSON 输出，通常可以用重命名映射实现。需要新协议时，可按以下步骤扩展。

1. 确定输入事件、编码、输出批次和错误策略。若协议依赖 Protobuf 等模式定义，明确模式文件、生成工具和版本，并提供可复现的生成命令。仓库已有协议可参考 [pkg/protocol](https://github.com/alibaba/loongcollector/tree/main/pkg/protocol) 和 [protobuf_public](https://github.com/alibaba/loongcollector/tree/main/protobuf_public)。
2. 在 `pkg/protocol/converter` 下增加实现，该目录使用 `package protocol`。接收 `*models.PipelineGroupEvents`，定义编码结果类型以及提取字段与输出记录之间的对应关系。可复用 [convertPipelineLogToMap](https://github.com/alibaba/loongcollector/blob/main/pkg/protocol/converter/converter_events.go) 的日志转换逻辑和 [findTargetValues](https://github.com/alibaba/loongcollector/blob/main/pkg/protocol/converter/converter.go) 的字段提取逻辑。
3. 在 [converter.go](https://github.com/alibaba/loongcollector/blob/main/pkg/protocol/converter/converter.go) 中增加协议常量并在 `supportedEncodingMap` 中登记编码。字节流协议还需在 `ToByteStreamWithSelectedFields` 中分派到新实现。若返回结构化资源，可参考 `ToOTLP` 的独立入口。
4. 修改消费该协议的发送插件，检查其配置校验、字段选择、返回值类型断言、批量发送和错误处理。明确遇到空事件组、混合事件、字段缺失或名称冲突时的行为。
5. 从仓库根目录执行以下测试，再运行相关输出插件的测试。用可独立解码的样例验证时间单位、数据类型、顺序及分隔符。

   ```bash
   (cd pkg && go test ./protocol/converter)
   ```

6. 更新[协议转换](converter.md)、[日志协议](log-protocol.md)、`protocol-spec` 下的格式说明及相关插件文档，提供输入、配置和可核对的输出。
