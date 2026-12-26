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

package json

import (
	"context"
	"strings"
	"testing"

	"github.com/alibaba/ilogtail/pkg/helper"
	"github.com/alibaba/ilogtail/pkg/logger"
	"github.com/alibaba/ilogtail/pkg/models"
	"github.com/alibaba/ilogtail/pkg/pipeline"
	"github.com/alibaba/ilogtail/pkg/protocol"
	"github.com/alibaba/ilogtail/plugins/test/mock"

	"github.com/buger/jsonparser"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protowire"
)

func init() {
	logger.InitTestLogger(logger.OptionOpenMemoryReceiver)
}

func newProcessor() (*ProcessorJSON, error) {
	ctx := mock.NewEmptyContext("p", "l", "c")
	processor := &ProcessorJSON{
		SourceKey:              "s_key",
		NoKeyError:             true, // 目标Key，为空不生效
		ExpandDepth:            0,
		ExpandConnector:        "-",
		Prefix:                 "j",
		KeepSource:             true, // 是否保留源字段
		KeepSourceIfParseError: true,
		UseSourceKeyAsPrefix:   true,
	}
	err := processor.Init(ctx)
	return processor, err
}

var jsonVal = "{\"k1\":{\"k2\":{\"k3\":{\"k4\":{\"k51\":\"51\",\"k52\":\"52\"},\"k41\":\"41\"}}},\"k6\":[{\"x\":\"a\"},{\"x\":\"b\"}],\"k7\":[]}"

func TestSourceKey(t *testing.T) {
	processor, err := newProcessor()
	require.NoError(t, err)
	log := models.NewLog("", nil, "", "", "", models.NewTags(), 0)
	contents := log.GetIndices()
	contents.Add("s_key", jsonVal)
	processor.processEventWithKeys(log, nil)
	assert.True(t, contents.Contains("js_key-k1-k2-k3-k4-k51"))
	assert.Equal(t, "51", contents.Get("js_key-k1-k2-k3-k4-k51"))
	assert.True(t, contents.Contains("js_key-k1-k2-k3-k4-k52"))
	assert.Equal(t, "52", contents.Get("js_key-k1-k2-k3-k4-k52"))
	assert.True(t, contents.Contains("js_key-k1-k2-k3-k41"))
	assert.Equal(t, "41", contents.Get("js_key-k1-k2-k3-k41"))
	assert.True(t, contents.Contains("js_key-k6"))
	assert.Equal(t, "[{\"x\":\"a\"},{\"x\":\"b\"}]", contents.Get("js_key-k6"))
	assert.True(t, contents.Contains("js_key-k7"))
	assert.Equal(t, "[]", contents.Get("js_key-k7"))
}

func TestIgnoreFirstConnector(t *testing.T) {
	processor, err := newProcessor()
	require.NotNil(t, processor)
	require.NoError(t, err)

	processor.IgnoreFirstConnector = true
	processor.UseSourceKeyAsPrefix = false
	log := models.NewLog("", nil, "", "", "", models.NewTags(), 0)
	contents := log.GetIndices()
	contents.Add("s_key", jsonVal)
	processor.processEventWithKeys(log, nil)
	assert.True(t, contents.Contains("jk1-k2-k3-k4-k51"))
	assert.Equal(t, "51", contents.Get("jk1-k2-k3-k4-k51"))
	assert.True(t, contents.Contains("jk1-k2-k3-k4-k52"))
	assert.Equal(t, "52", contents.Get("jk1-k2-k3-k4-k52"))
	assert.True(t, contents.Contains("jk1-k2-k3-k41"))
	assert.Equal(t, "41", contents.Get("jk1-k2-k3-k41"))
	assert.True(t, contents.Contains("jk6"))
	assert.Equal(t, "[{\"x\":\"a\"},{\"x\":\"b\"}]", contents.Get("jk6"))
	assert.True(t, contents.Contains("jk7"))
	assert.Equal(t, "[]", contents.Get("jk7"))
}

func TestExpandDepth(t *testing.T) {
	processor, err := newProcessor()
	if processor == nil {
		return
	}
	processor.ExpandDepth = 1
	require.NoError(t, err)
	log := models.NewLog("", nil, "", "", "", models.NewTags(), 0)
	contents := log.GetIndices()
	contents.Add("s_key", jsonVal)
	processor.processEventWithKeys(log, nil)
	assert.True(t, contents.Contains("js_key-k1"))
	assert.Equal(t, "{\"k2\":{\"k3\":{\"k4\":{\"k51\":\"51\",\"k52\":\"52\"},\"k41\":\"41\"}}}", contents.Get("js_key-k1"))
	assert.True(t, contents.Contains("js_key-k6"))
	assert.Equal(t, "[{\"x\":\"a\"},{\"x\":\"b\"}]", contents.Get("js_key-k6"))
	assert.True(t, contents.Contains("js_key-k7"))
	assert.Equal(t, "[]", contents.Get("js_key-k7"))
}

func TestKeepSource(t *testing.T) {
	processor, err := newProcessor()
	if processor == nil {
		return
	}
	processor.KeepSource = false
	processor.ExpandDepth = 1
	require.NoError(t, err)
	log := models.NewLog("", nil, "", "", "", models.NewTags(), 0)
	contents := log.GetIndices()
	contents.Add("s_key", jsonVal)
	processor.processEventWithKeys(log, nil)
	assert.True(t, contents.Contains("js_key-k1"))
	assert.Equal(t, "{\"k2\":{\"k3\":{\"k4\":{\"k51\":\"51\",\"k52\":\"52\"},\"k41\":\"41\"}}}", contents.Get("js_key-k1"))
	assert.True(t, contents.Contains("js_key-k6"))
	assert.Equal(t, "[{\"x\":\"a\"},{\"x\":\"b\"}]", contents.Get("js_key-k6"))
	assert.True(t, contents.Contains("js_key-k7"))
	assert.Equal(t, "[]", contents.Get("js_key-k7"))
}

func TestExpandKeySameToSource(t *testing.T) {
	ctx := mock.NewEmptyContext("p", "l", "c")
	processor := &ProcessorJSON{
		SourceKey:              "key",
		NoKeyError:             true, // 目标Key，为空不生效
		ExpandDepth:            0,
		ExpandConnector:        "",
		Prefix:                 "",
		KeepSource:             false, // 是否保留源字段
		KeepSourceIfParseError: false,
		UseSourceKeyAsPrefix:   false,
	}
	assert.Nil(t, processor.Init(ctx))
	var jsonV = "{\"key\":\"value\"}"
	log := models.NewLog("", nil, "", "", "", models.NewTags(), 0)
	contents := log.GetIndices()
	contents.Add("key", jsonV)
	processor.processEventWithKeys(log, nil)
	assert.Equal(t, 1, contents.Len())
	assert.True(t, contents.Contains("key"))
	assert.Equal(t, "value", contents.Get("key"))
}

func TestKeepSourceIfParseError(t *testing.T) {
	processor, err := newProcessor()
	require.NoError(t, err)
	require.NotNil(t, processor)

	processor.KeepSource = false
	processor.ExpandDepth = 1

	// Case 1: Valid log, no source key in output log.
	{
		log := models.NewLog("", nil, "", "", "", models.NewTags(), 0)
		contents := log.GetIndices()
		contents.Add("s_key", jsonVal)
		processor.processEventWithKeys(log, nil)
		assert.Equal(t, 3, contents.Len())
		assert.True(t, contents.Contains("js_key-k1"))
		assert.True(t, contents.Contains("js_key-k6"))
		assert.True(t, contents.Contains("js_key-k7"))
		assert.Equal(t, "{\"k2\":{\"k3\":{\"k4\":{\"k51\":\"51\",\"k52\":\"52\"},\"k41\":\"41\"}}}", contents.Get("js_key-k1"))
		assert.Equal(t, "[{\"x\":\"a\"},{\"x\":\"b\"}]", contents.Get("js_key-k6"))
		assert.Equal(t, "[]", contents.Get("js_key-k7"))
	}

	// Case 2: Invalid log, keep source key in output log.
	{
		const invalidValue = "hello"
		log := models.NewLog("", nil, "", "", "", models.NewTags(), 0)
		contents := log.GetIndices()
		contents.Add("s_key", invalidValue)
		processor.processEventWithKeys(log, nil)
		assert.Equal(t, 1, contents.Len())
		assert.True(t, contents.Contains("s_key"))
		assert.Equal(t, invalidValue, contents.Get("s_key"))
	}
}

func TestNoKeyError(t *testing.T) {
	logger.ClearMemoryLog()
	processor, err := newProcessor()
	if processor == nil {
		return
	}
	processor.KeepSource = false
	processor.ExpandDepth = 1
	require.NoError(t, err)
	log := models.NewLog("", nil, "", "", "", models.NewTags(), 0)
	contents := log.GetIndices()
	contents.Add("d_key", jsonVal)
	processor.processEventWithKeys(log, nil)
	memoryLog, ok := logger.ReadMemoryLog(1)
	assert.True(t, ok)
	assert.True(t, strings.Contains(memoryLog, "PROCESSOR_JSON_FIND_ALARM\tcannot find key s_key"))
}

func TestExpandArray(t *testing.T) {
	processor, err := newProcessor()
	processor.ExpandArray = true
	require.NoError(t, err)
	log := models.NewLog("", nil, "", "", "", models.NewTags(), 0)
	contents := log.GetIndices()
	contents.Add("s_key", jsonVal)
	processor.processEventWithKeys(log, nil)
	assert.True(t, contents.Contains("js_key-k1-k2-k3-k4-k51"))
	assert.Equal(t, "51", contents.Get("js_key-k1-k2-k3-k4-k51"))
	assert.True(t, contents.Contains("js_key-k1-k2-k3-k4-k52"))
	assert.Equal(t, "52", contents.Get("js_key-k1-k2-k3-k4-k52"))
	assert.True(t, contents.Contains("js_key-k1-k2-k3-k41"))
	assert.Equal(t, "41", contents.Get("js_key-k1-k2-k3-k41"))
	assert.True(t, contents.Contains("js_key-k6[0]-x"))
	assert.Equal(t, "a", contents.Get("js_key-k6[0]-x"))
	assert.True(t, contents.Contains("js_key-k6[1]-x"))
	assert.Equal(t, "b", contents.Get("js_key-k6[1]-x"))
	assert.False(t, contents.Contains("js_key-k7"))
}

func TestPartialJSONPreservesSourceAndFieldOrder(t *testing.T) {
	processor := &ProcessorJSON{
		SourceKey:              models.BodyKey,
		ExpandDepth:            1,
		KeepSourceIfParseError: true,
	}
	require.NoError(t, processor.Init(mock.NewEmptyContext("p", "l", "c")))

	log := models.NewLogWithOrderedContents(3)
	contents := log.GetIndices()
	contents.Add("before", "old")
	body := []byte(`{"first":"a","before":"new","escaped":"x\ny","badEscape":"x\qy",!`)
	log.SetBody(body)
	contents.Add("after", "last")
	processor.processEventWithKeys(log, nil)

	var keys []string
	for key := range models.LogContentEntries(contents) {
		keys = append(keys, key)
	}
	require.Equal(t, []string{"before", models.BodyKey, "after", "first", "escaped", "badEscape"}, keys)
	require.Equal(t, body, contents.Get(models.BodyKey))
	require.Equal(t, "new", contents.Get("before"))
	require.Equal(t, "x\ny", contents.Get("escaped"))
	require.Equal(t, `x\qy`, contents.Get("badEscape"))
	body[10] = 'z'
	require.Equal(t, "a", contents.Get("first"))
}

func TestJSONExpandsBodyDecodedFromPipelineWire(t *testing.T) {
	processor := &ProcessorJSON{
		SourceKey:              models.BodyKey,
		ExpandDepth:            1,
		KeepSourceIfParseError: true,
	}
	require.NoError(t, processor.Init(mock.NewEmptyContext("p", "l", "c")))

	message := strings.Repeat("a", 192)
	for _, test := range []struct {
		name     string
		fallback bool
	}{
		{name: "canonical"},
		{name: "generated fallback", fallback: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			group := &protocol.PipelineEventGroup{
				PipelineEvents: &protocol.PipelineEventGroup_Logs{
					Logs: &protocol.PipelineEventGroup_LogEvents{
						Events: []*protocol.LogEvent{
							{Contents: []*protocol.LogEvent_Content{
								{Key: []byte("before"), Value: []byte("old")},
								{Key: []byte(models.BodyKey), Value: []byte(`{"before":"new","msg":"` + message + `"}`)},
							}},
						},
					},
				},
			}
			wire, err := group.Marshal()
			require.NoError(t, err)
			if test.fallback {
				wire = protowire.AppendTag(wire, 6, protowire.VarintType)
				wire = protowire.AppendVarint(wire, 42)
			}
			decoded, err := helper.DecodePipelineGroupEvents(wire)
			require.NoError(t, err)
			require.Len(t, decoded.Events, 1)
			clear(wire)
			log := decoded.Events[0].(*models.Log)
			processor.processEventWithKeys(log, nil)

			contents := log.GetIndices()
			var keys []string
			for key := range models.LogContentEntries(contents) {
				keys = append(keys, key)
			}
			require.Equal(t, []string{"before", "msg"}, keys)
			require.Equal(t, "new", contents.Get("before"))
			require.Equal(t, message, contents.Get("msg"))
		})
	}
}

func TestJSONOwnedBodyCanRemainMutableAfterParseError(t *testing.T) {
	processor := &ProcessorJSON{
		SourceKey:              models.BodyKey,
		ExpandDepth:            1,
		KeepSourceIfParseError: true,
	}
	require.NoError(t, processor.Init(mock.NewEmptyContext("p", "l", "c")))

	log := models.NewLogWithOrderedContents(1)
	message := strings.Repeat("a", 178)
	models.SetOwnedLogBody(log, []byte(`{"msg":"`+message+`",!`))
	processor.processEventWithKeys(log, nil)

	// The source remains in the log, so the output must not borrow its bytes.
	body := log.GetBody()
	require.NotEmpty(t, body)
	body[len(`{"msg":"`)] = 'z'
	require.Equal(t, message, log.GetIndices().Get("msg"))
}

type observingJSONContents struct {
	models.LogContents
	calls []string
}

func (c *observingJSONContents) Contains(key string) bool {
	c.calls = append(c.calls, "Contains "+key)
	return c.LogContents.Contains(key)
}

func (c *observingJSONContents) Get(key string) any {
	c.calls = append(c.calls, "Get "+key)
	return c.LogContents.Get(key)
}

func TestJSONPreservesCustomSourceLookup(t *testing.T) {
	processor := &ProcessorJSON{
		SourceKey:   models.BodyKey,
		ExpandDepth: 1,
	}
	require.NoError(t, processor.Init(mock.NewEmptyContext("p", "l", "c")))
	contents := &observingJSONContents{LogContents: models.NewLogContents()}
	log := &models.Log{Contents: contents}

	processor.processEventWithKeys(log, nil)
	require.Equal(t, []string{"Contains " + models.BodyKey}, contents.calls)

	contents.calls = nil
	contents.Add(models.BodyKey, `{"field":"value"}`)
	processor.processEventWithKeys(log, nil)
	require.Equal(t, []string{"Contains " + models.BodyKey, "Get " + models.BodyKey}, contents.calls)
	require.Equal(t, "value", contents.LogContents.Get("field"))
}

func TestJSONDoesNotBorrowBodyFromAnExposedMap(t *testing.T) {
	processor := &ProcessorJSON{
		SourceKey:              models.BodyKey,
		ExpandDepth:            1,
		KeepSourceIfParseError: true,
	}
	require.NoError(t, processor.Init(mock.NewEmptyContext("p", "l", "c")))

	log := models.NewLogWithOrderedContents(1)
	live := log.GetIndices().Iterator()
	message := strings.Repeat("a", 178)
	models.SetOwnedLogBody(log, []byte(`{"msg":"`+message+`"}`))
	body := live[models.BodyKey].([]byte)
	processor.processEventWithKeys(log, nil)

	body[len(`{"msg":"`)] = 'z'
	require.NotContains(t, live, models.BodyKey)
	require.Equal(t, message, live["msg"])
}

type jsonAlarmContext struct {
	pipeline.Context
	log *models.Log
}

func (c jsonAlarmContext) GetRuntimeContext() context.Context {
	if body := c.log.GetBody(); len(body) > len(`{"msg":"`) {
		body[len(`{"msg":"`)] = 'z'
	}
	return c.Context.GetRuntimeContext()
}

func TestJSONParseAlarmCannotChangePartialOutput(t *testing.T) {
	processor := &ProcessorJSON{
		SourceKey:   models.BodyKey,
		ExpandDepth: 1,
	}
	log := models.NewLogWithOrderedContents(1)
	require.NoError(t, processor.Init(jsonAlarmContext{Context: mock.NewEmptyContext("p", "l", "c"), log: log}))

	message := strings.Repeat("a", 178)
	models.SetOwnedLogBody(log, []byte(`{"msg":"`+message+`",!`))
	processor.processEventWithKeys(log, nil)

	require.Equal(t, message, log.GetIndices().Get("msg"))
	require.False(t, log.GetIndices().Contains(models.BodyKey))
}

type jsonSourceRetentionContext struct {
	pipeline.Context
	processor *ProcessorJSON
}

func (c jsonSourceRetentionContext) GetRuntimeContext() context.Context {
	c.processor.KeepSource = true
	return c.Context.GetRuntimeContext()
}

func TestJSONChecksSourceRetentionAfterParseAlarm(t *testing.T) {
	processor := &ProcessorJSON{SourceKey: models.BodyKey, ExpandDepth: 1}
	require.NoError(t, processor.Init(jsonSourceRetentionContext{
		Context: mock.NewEmptyContext("p", "l", "c"), processor: processor,
	}))
	log := models.NewLogWithOrderedContents(1)
	body := []byte(`{"field":"value",!`)
	models.SetOwnedLogBody(log, body)
	processor.processEventWithKeys(log, nil)

	require.Equal(t, body, log.GetBody())
	require.Equal(t, "value", log.GetIndices().Get("field"))
}

func TestJSONEscapedStringStackBufferMatchesParser(t *testing.T) {
	for _, size := range []int{60, 62, 64, 200, 244, 256, 300} {
		escaped := strings.Repeat("a", size) + `\n中文\tend`
		for _, value := range []string{escaped, escaped + `\q`} {
			input := []byte(value)
			want, wantErr := jsonparser.ParseString(input)
			got, gotErr := parseEscapedString(input)
			clear(input)
			require.Equal(t, want, got)
			require.Equal(t, wantErr, gotErr)
		}
	}
}

func TestJSONBatchKeyCachePreservesNamesAndOwnership(t *testing.T) {
	processor := &ProcessorJSON{
		SourceKey:   models.BodyKey,
		ExpandDepth: 1,
		KeepSource:  true,
	}
	require.NoError(t, processor.Init(mock.NewEmptyContext("p", "l", "c")))
	logs := &models.PipelineGroupEvents{}
	for _, payload := range []string{
		`{"first":"one","level":"a"}`,
		`{"first":"two","frost":"b","first":"last"}`,
		`{"frost":"c","level":"third"}`,
	} {
		log := models.NewLogWithOrderedContents(1)
		models.SetOwnedLogBody(log, []byte(payload))
		logs.Events = append(logs.Events, log)
	}
	processor.Process(logs, helper.NewObservePipelineContext(1))

	first := logs.Events[0].(*models.Log)
	first.GetBody()[2] = 'x'
	require.Equal(t, "one", first.GetIndices().Get("first"))
	require.Equal(t, "a", first.GetIndices().Get("level"))
	second := logs.Events[1].(*models.Log)
	require.Equal(t, "last", second.GetIndices().Get("first"))
	require.Equal(t, "b", second.GetIndices().Get("frost"))
	third := logs.Events[2].(*models.Log)
	require.Equal(t, "c", third.GetIndices().Get("frost"))
	require.Equal(t, "third", third.GetIndices().Get("level"))
}
