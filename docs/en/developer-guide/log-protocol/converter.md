# Protocol conversion

Go flushers can use a [Converter](https://github.com/alibaba/loongcollector/blob/main/pkg/protocol/converter/converter.go) to convert `models.PipelineGroupEvents` to a destination protocol. Specify the protocol, encoding, and optional rename maps for tags and protocol fields. The Go package name is `protocol`. The examples import it as `converter`.

## Create a converter

```go
func NewConverter(protocol, encoding string, tagKeyRenameMap, protocolKeyRenameMap map[string]string) (*Converter, error)

func NewConverterWithSep(protocol, encoding, sep string, ignoreUnExpectedData bool, tagKeyRenameMap, protocolKeyRenameMap map[string]string) (*Converter, error)
```

- `NewConverter` checks the protocol and encoding combination. Both arguments are case-sensitive. Unsupported combinations return an error.
- `tagKeyRenameMap` maps input tag names to output tag names. In single-record JSON, mapping a tag to an empty string removes it.
- `protocolKeyRenameMap` renames JSON protocol fields. For example, rename `time` in `custom_single` to `@timestamp`. The timestamp remains in seconds.
- The `sep` argument to `NewConverterWithSep` applies only to `raw`. How `ignoreUnExpectedData` works depends on the protocol. `raw` still returns an error for unsupported event types.

## Conversion methods

```go
func (c *Converter) ToByteStream(groupEvents *models.PipelineGroupEvents) (stream interface{}, err error)

func (c *Converter) ToByteStreamWithSelectedFields(groupEvents *models.PipelineGroupEvents, targetFields []string) (stream interface{}, values []map[string]string, err error)

func (c *Converter) ToOTLP(group *models.PipelineGroupEvents) (plog.ResourceLogs, pmetric.ResourceMetrics, ptrace.ResourceSpans, error)
```

- `ToByteStream` returns just the encoded result and an error. `jsonline` returns `[]byte`. Other protocols supported by this method return `[][]byte`. An empty group may produce no output.
- `ToByteStreamWithSelectedFields` can also extract fields during encoding. `custom_single` and `custom_single_flatten` support `content.key` and `tag.key`, with results in output record order. A multivalue metric can produce several records. For missing fields, check both key presence and empty values.
- `raw` and `influxdb` support `metadata.key` and `tag.key` from the event group. `jsonline` does not return selected fields.
- `ToOTLP` handles the combination of `otlp_v1` and `none` separately. It creates log, metric, and trace resources for the caller to wrap in OTLP requests. This protocol bypasses the byte stream methods.

## Example

Convert an event group to `custom_single` JSON. If the input includes the `service.name` tag, rename it to `service`. Rename the protocol field `time` to `@timestamp` as well.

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

## Appendix

| Protocol name | Encoding | Description |
| --- | --- | --- |
| `custom_single` | `json` | Encode each record as a separate JSON object. |
| `custom_single_flatten` | `json` | Flatten content fields and tags into one JSON object per record. |
| `jsonline` | `json` | Join flattened JSON records with newlines. |
| `influxdb` | `custom` | Convert metric events to InfluxDB line protocol. |
| `raw` | `custom` | Output raw bytes or the log body. |
| `otlp_v1` | `none` | Convert to OTLP resources using `ToOTLP`. |
