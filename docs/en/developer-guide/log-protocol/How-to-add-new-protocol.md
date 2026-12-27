# Add a log protocol

First check whether an existing [converter](converter.md) can produce the required format. For JSON with different field or tag names, a rename map is often sufficient. Follow these steps if you need a new protocol.

1. Define the input events, encoding, output batch format, and error policy. For a schema-based protocol such as Protobuf, specify the schema files, generation tools, versions, and reproducible commands. See [pkg/protocol](https://github.com/alibaba/loongcollector/tree/main/pkg/protocol) and [protobuf_public](https://github.com/alibaba/loongcollector/tree/main/protobuf_public) for existing implementations.
2. Add the implementation under `pkg/protocol/converter` using `package protocol`. Accept `*models.PipelineGroupEvents`, define the encoded result type, and specify how extracted fields correspond to output records. Reuse [convertPipelineLogToMap](https://github.com/alibaba/loongcollector/blob/main/pkg/protocol/converter/converter_events.go) for logs and [findTargetValues](https://github.com/alibaba/loongcollector/blob/main/pkg/protocol/converter/converter.go) for field extraction where appropriate.
3. Add a protocol constant in [converter.go](https://github.com/alibaba/loongcollector/blob/main/pkg/protocol/converter/converter.go) and register its encoding in `supportedEncodingMap`. For a byte stream protocol, dispatch to your implementation in `ToByteStreamWithSelectedFields`. If it returns structured resources, consider a dedicated entry point like `ToOTLP`.
4. Update the flusher that consumes the protocol. Check configuration validation, field selection, type assertions on results, batch delivery, and error handling. Specify how it handles empty groups, mixed events, missing fields, and name collisions.
5. Run the following tests from the repository root, followed by tests for the affected outputs. Use samples that you can decode independently to check time units, data types, order, and separators.

   ```bash
   (cd pkg && go test ./protocol/converter)
   ```

6. Update [Protocol conversion](converter.md), [Log protocols](log-protocol.md), the format description under `protocol-spec`, and the relevant plugin documentation. Include input data, configuration, and expected output.
