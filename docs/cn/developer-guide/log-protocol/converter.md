# 协议转换

Go 输出插件可用 [Converter](https://github.com/alibaba/loongcollector/blob/main/pkg/protocol/converter/converter.go) 将 `models.PipelineGroupEvents` 转换成目标协议。创建时传入协议、编码方式，以及可选的标签和协议字段重命名表。该目录的 Go 包名是 `protocol`，示例使用别名 `converter`。

## 创建 Converter

```go
func NewConverter(protocol, encoding string, tagKeyRenameMap, protocolKeyRenameMap map[string]string) (*Converter, error)

func NewConverterWithSep(protocol, encoding, sep string, ignoreUnExpectedData bool, tagKeyRenameMap, protocolKeyRenameMap map[string]string) (*Converter, error)
```

- `NewConverter` 会检查协议名和编码组合，参数区分大小写。不支持的组合会返回错误。
- `tagKeyRenameMap` 将输入标签名映射为输出标签名。单条 JSON 协议中，将新键名设为空字符串可删除标签。
- `protocolKeyRenameMap` 用于重命名 JSON 协议的字段，例如将 `custom_single` 的 `time` 改为 `@timestamp`。重命名不会改变秒级时间戳的单位。
- `NewConverterWithSep` 的 `sep` 仅用于 `raw` 协议。`ignoreUnExpectedData` 由具体协议处理。`raw` 遇到不支持的事件仍会返回错误。

## 转换方法

```go
func (c *Converter) ToByteStream(groupEvents *models.PipelineGroupEvents) (stream interface{}, err error)

func (c *Converter) ToByteStreamWithSelectedFields(groupEvents *models.PipelineGroupEvents, targetFields []string) (stream interface{}, values []map[string]string, err error)

func (c *Converter) ToOTLP(group *models.PipelineGroupEvents) (plog.ResourceLogs, pmetric.ResourceMetrics, ptrace.ResourceSpans, error)
```

- `ToByteStream` 只返回编码结果和错误。`jsonline` 返回 `[]byte`，其他支持此方法的协议返回 `[][]byte`。空事件组可能没有输出。
- `ToByteStreamWithSelectedFields` 还可以在编码时提取字段。`custom_single` 和 `custom_single_flatten` 支持 `content.key` 和 `tag.key`，返回值按输出记录排列。多值指标可能生成多条记录。字段缺失时请检查键是否存在及值是否为空。
- `raw` 和 `influxdb` 支持 `metadata.key` 和 `tag.key`，从事件组中取值。`jsonline` 不返回所选字段。
- `ToOTLP` 单独处理 `otlp_v1` 和 `none` 的组合，生成日志、指标和链路资源，由调用方封装到对应的 OTLP 请求中。该协议不走字节流转换方法。

## 示例

将事件组转换成 `custom_single` JSON。若输入含有 `service.name` 标签，将它改名为 `service`，同时将协议字段 `time` 改名为 `@timestamp`。

```go
package example

import (
	"github.com/alibaba/ilogtail/pkg/models"
	converter "github.com/alibaba/ilogtail/pkg/protocol/converter"
)

func encodeGroup(group *models.PipelineGroupEvents) (interface{}, []map[string]string, error) {
	c, err := converter.NewConverter(
		converter.ProtocolCustomSingle,
		converter.EncodingJSON,
		map[string]string{"service.name": "service"},
		map[string]string{"time": "@timestamp"},
	)
	if err != nil {
		return nil, nil, err
	}
	return c.ToByteStreamWithSelectedFields(group, []string{"tag.service"})
}
```

## 附录

| 协议名 | 编码方式 | 说明 |
| --- | --- | --- |
| `custom_single` | `json` | 单条协议，每条记录编码为一个 JSON 对象。 |
| `custom_single_flatten` | `json` | 平铺的单条协议，内容字段和 Tag 放在同一 JSON 对象中。 |
| `jsonline` | `json` | 将平铺 JSON 记录用换行符连接。 |
| `influxdb` | `custom` | 将 Metric 事件转换成 InfluxDB 行协议。 |
| `raw` | `custom` | 输出原始字节或日志正文。 |
| `otlp_v1` | `none` | 通过 `ToOTLP` 转换为 OTLP 资源。 |
