// Copyright 2021 iLogtail Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package anchor

import (
	"reflect"
	"strings"
	"testing"

	"github.com/alibaba/ilogtail/plugins/processor/internal/processortest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alibaba/ilogtail/pkg/helper"
	"github.com/alibaba/ilogtail/pkg/logger"
	"github.com/alibaba/ilogtail/pkg/models"
	"github.com/alibaba/ilogtail/pkg/pipeline"
	"github.com/alibaba/ilogtail/plugins/test/mock"
)

func init() {
	logger.InitTestLogger(logger.OptionOpenMemoryReceiver)
}

func newProcessor() (*ProcessorAnchor, error) {
	ctx := mock.NewEmptyContext("p", "l", "c")
	processor := &ProcessorAnchor{
		Anchors: []Anchor{
			{
				Start:      "time:",
				Stop:       "\\t",
				FieldName:  "time",
				FieldType:  "string",
				ExpondJSON: false,
			},
			{
				Start:      "level:",
				Stop:       "\\t",
				FieldName:  "level",
				ExpondJSON: false,
			},
			{
				Start:      "json:",
				Stop:       "\\t",
				FieldName:  "val",
				FieldType:  "json",
				ExpondJSON: true,
			},
			{
				Start:           "json2:",
				Stop:            "",
				FieldName:       "val2",
				FieldType:       "json",
				ExpondJSON:      true,
				ExpondConnecter: "-",
				MaxExpondDepth:  1,
			},
			{
				Start:      "json3:",
				Stop:       "",
				FieldName:  "val3",
				FieldType:  "json",
				ExpondJSON: true,
			},
		},
		SourceKey:  "content",
		NoKeyError: true,
	}
	err := processor.Init(ctx)
	return processor, err
}

func TestSourceKey(t *testing.T) {
	processor, err := newProcessor()
	require.NoError(t, err)
	log := processortest.Log()
	value := "time:2017.09.12 20:55:36" +
		"\\tlevel:info" +
		"\\tjson:{\"key1\" :\"xx\", \"key2\": false, \"key3\":123.456, \"key4\" : { \"inner1\" : 1, \"inner2\" : false}}" +
		"\\tjson2:{\"key\" : { \"inner1\" : 1, \"inner2\" : false}}"
	log.Contents.Add("content", value)
	processortest.Apply(processor, log)

	assert.Equal(t, "2017.09.12 20:55:36", pipeline.GetStringValue(log.Contents.Get("time")))
	assert.Equal(t, "info", pipeline.GetStringValue(log.Contents.Get("level")))
	assert.Equal(t, "xx", pipeline.GetStringValue(log.Contents.Get("val_key1")))
	assert.Equal(t, "false", pipeline.GetStringValue(log.Contents.Get("val_key2")))
	assert.Equal(t, "123.456", pipeline.GetStringValue(log.Contents.Get("val_key3")))
	assert.Equal(t, "1", pipeline.GetStringValue(log.Contents.Get("val_key4_inner1")))
	assert.Equal(t, "false", pipeline.GetStringValue(log.Contents.Get("val_key4_inner2")))
	assert.Equal(t, "{ \"inner1\" : 1, \"inner2\" : false}", pipeline.GetStringValue(log.Contents.Get("val2-key")))
}

func TestDescription(t *testing.T) {
	processor, err := newProcessor()
	require.NoError(t, err)
	assert.Equal(t, processor.Description(), "anchor processor for logtail")
}

func TestNoKeyError(t *testing.T) {
	logger.ClearMemoryLog()
	ctx := mock.NewEmptyContext("p", "l", "c")
	processor := &ProcessorAnchor{
		Anchors: []Anchor{
			{
				Start:     "NoKeyError:",
				Stop:      "",
				FieldName: "NoKeyError",
			},
		},
		SourceKey:  "content",
		NoKeyError: true,
	}
	err := processor.Init(ctx)
	require.NoError(t, err)
	log := processortest.Log()
	log.Contents.Add("test_key", "test_value")
	processortest.Apply(processor, log)
	memoryLog, ok := logger.ReadMemoryLog(1)
	assert.True(t, ok)
	assert.Equal(t, 1, logger.GetMemoryLogCount())
	assert.True(t, strings.Contains(memoryLog, "AlarmType:ANCHOR_FIND_ALARM\tanchor cannot find key:content"))
}

func TestNoAnchorErrorNoStart(t *testing.T) {
	logger.ClearMemoryLog()
	ctx := mock.NewEmptyContext("p", "l", "c")
	processor := &ProcessorAnchor{
		Anchors: []Anchor{
			{
				Start:           "666",
				Stop:            "",
				FieldName:       "test",
				FieldType:       "json",
				ExpondJSON:      true,
				IgnoreJSONError: false,
			},
		},
		SourceKey:     "content",
		NoKeyError:    true,
		NoAnchorError: true,
	}
	err := processor.Init(ctx)
	require.NoError(t, err)
	log := processortest.Log()
	log.Contents.Add("content", "json:{\"key\" : { \"inner1\" : 1, \"inner2\" : false}}")
	processortest.Apply(processor, log)
	memoryLog, ok := logger.ReadMemoryLog(1)
	assert.True(t, ok)
	assert.Equal(t, 1, logger.GetMemoryLogCount())
	assert.True(t, strings.Contains(memoryLog, "AlarmType:ANCHOR_FIND_ALARM\tanchor no start"))
}

func TestNoAnchorErrorNoStop(t *testing.T) {
	logger.ClearMemoryLog()
	ctx := mock.NewEmptyContext("p", "l", "c")
	processor := &ProcessorAnchor{
		Anchors: []Anchor{
			{
				Start:           "json:",
				Stop:            "888",
				FieldName:       "test",
				FieldType:       "json",
				ExpondJSON:      true,
				IgnoreJSONError: false,
			},
		},
		SourceKey:     "content",
		NoKeyError:    true,
		NoAnchorError: true,
	}
	err := processor.Init(ctx)
	require.NoError(t, err)
	log := processortest.Log()
	log.Contents.Add("content", "json:{\"key\" : { \"inner1\" : 1, \"inner2\" : false}}")
	processortest.Apply(processor, log)
	memoryLog, ok := logger.ReadMemoryLog(1)
	assert.True(t, ok)
	assert.Equal(t, 1, logger.GetMemoryLogCount())
	assert.True(t, strings.Contains(memoryLog, "AlarmType:ANCHOR_FIND_ALARM\tanchor no stop"))
}

func TestIgnoreJSONError(t *testing.T) {
	logger.ClearMemoryLog()
	ctx := mock.NewEmptyContext("p", "l", "c")
	processor := &ProcessorAnchor{
		Anchors: []Anchor{
			{
				Start:           "json:",
				Stop:            "",
				FieldName:       "test",
				FieldType:       "json",
				ExpondJSON:      true,
				IgnoreJSONError: false,
			},
		},
		SourceKey:  "content",
		NoKeyError: true,
	}
	err := processor.Init(ctx)
	require.NoError(t, err)
	log := processortest.Log()
	log.Contents.Add("content", "json:{\"key\" : { \"inner1\" : 1, \"inner2\" : false}")
	processortest.Apply(processor, log)
	memoryLog, ok := logger.ReadMemoryLog(1)
	assert.True(t, ok)
	assert.Equal(t, 1, logger.GetMemoryLogCount())
	assert.True(t, strings.Contains(memoryLog, "AlarmType:ANCHOR_JSON_ALARM\tprocess json error"))
}

func TestInit(t *testing.T) {
	p := pipeline.Processors["processor_anchor"]()
	assert.Equal(t, reflect.TypeOf(p).String(), "*anchor.ProcessorAnchor")
	require.ErrorContains(t, p.Init(mock.NewEmptyContext("p", "l", "c")), "SourceKey")
}

func TestProcessorAnchor_ProcessExtracts(t *testing.T) {
	processor, err := newProcessor()
	require.NoError(t, err)

	value := "time:2017.09.12 20:55:36" +
		"\\tlevel:info" +
		"\\tjson:{\"key1\" :\"xx\", \"key2\": false, \"key3\":123.456, \"key4\" : { \"inner1\" : 1, \"inner2\" : false}}" +
		"\\tjson2:{\"key\" : { \"inner1\" : 1, \"inner2\" : false}}"

	log := models.NewLog("", nil, "", "", "", models.NewTags(), 0)
	log.GetIndices().Add("content", value)

	context := helper.NewObservePipelineContext(10)
	processor.Process(&models.PipelineGroupEvents{Events: []models.PipelineEvent{log}}, context)

	contents := log.GetIndices()
	// String anchors.
	assert.Equal(t, "2017.09.12 20:55:36", contents.Get("time"))
	assert.Equal(t, "info", contents.Get("level"))
	// Expanded JSON anchor "json:" -> FieldName "val".
	assert.Equal(t, "xx", contents.Get("val_key1"))
	assert.Equal(t, "false", contents.Get("val_key2"))
	assert.Equal(t, "123.456", contents.Get("val_key3"))
	assert.Equal(t, "1", contents.Get("val_key4_inner1"))
	assert.Equal(t, "false", contents.Get("val_key4_inner2"))
	// json2 anchor uses connector "-" and MaxExpondDepth 1 (no expand).
	assert.Equal(t, "{ \"inner1\" : 1, \"inner2\" : false}", contents.Get("val2-key"))
	// SourceKey is not kept by default.
	assert.False(t, contents.Contains("content"), "source key must be removed when KeepSource is false")
}

func TestProcessorAnchor_ProcessKeepSource(t *testing.T) {
	ctx := mock.NewEmptyContext("p", "l", "c")
	processor := &ProcessorAnchor{
		Anchors: []Anchor{
			{Start: "k:", Stop: "", FieldName: "k", FieldType: "string"},
		},
		SourceKey:  "content",
		KeepSource: true,
	}
	require.NoError(t, processor.Init(ctx))

	log := models.NewLog("", nil, "", "", "", models.NewTags(), 0)
	log.GetIndices().Add("content", "k:v")

	context := helper.NewObservePipelineContext(10)
	processor.Process(&models.PipelineGroupEvents{Events: []models.PipelineEvent{log}}, context)

	contents := log.GetIndices()
	assert.Equal(t, "v", contents.Get("k"))
	assert.True(t, contents.Contains("content"), "source key must be kept when KeepSource is true")
}

func TestProcessorAnchor_ProcessPassesThroughMetric(t *testing.T) {
	processor, err := newProcessor()
	require.NoError(t, err)

	metric := models.NewSingleValueMetric("m", models.MetricTypeGauge, models.NewTags(), 0, 1.0)
	context := helper.NewObservePipelineContext(10)
	processor.Process(&models.PipelineGroupEvents{Events: []models.PipelineEvent{metric}}, context)

	results := context.Collector().ToArray()
	require.Len(t, results, 1)
	require.Len(t, results[0].Events, 1)
	_, ok := results[0].Events[0].(*models.Metric)
	assert.True(t, ok, "metric event must pass through unchanged")
}

func TestAnchorJSONKeepsValidFieldsBeforeParseError(t *testing.T) {
	processor := &ProcessorAnchor{
		SourceKey:  models.BodyKey,
		KeepSource: true,
		Anchors: []Anchor{{
			Start:      "json=",
			FieldName:  "result",
			FieldType:  JsontypeStr,
			ExpondJSON: true,
		}},
	}
	require.NoError(t, processor.Init(mock.NewEmptyContext("p", "l", "c")))

	log := models.NewLogWithOrderedContents(1)
	body := []byte(`json={"leaf":"a","escaped":"x\ny",!`)
	log.SetBody(body)
	processor.processLogEvent(log)

	contents := log.GetIndices()
	require.Equal(t, body, contents.Get(models.BodyKey))
	require.Equal(t, "a", contents.Get("result_leaf"))
	require.Equal(t, "x\ny", contents.Get("result_escaped"))
	// Extracted strings remain independent of the retained byte-backed source.
	body[14] = 'z'
	require.Equal(t, "a", contents.Get("result_leaf"))
}
