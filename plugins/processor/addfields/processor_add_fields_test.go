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

package addfields

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alibaba/ilogtail/pkg/helper"
	"github.com/alibaba/ilogtail/pkg/models"
	"github.com/alibaba/ilogtail/plugins/test/mock"
)

func TestParameterCheck(t *testing.T) {
	ctx := mock.NewEmptyContext("p", "l", "c")
	processor := &ProcessorAddFields{}
	err := processor.Init(ctx)
	assert.Error(t, err)
}

func TestProcessorAddFields_ProcessAddsFields(t *testing.T) {
	processor := &ProcessorAddFields{Fields: map[string]string{"new_key": "new_value"}}
	require.NoError(t, processor.Init(mock.NewEmptyContext("p", "l", "c")))

	log := models.NewLog("", nil, "", "", "", models.NewTags(), 0)
	log.GetIndices().Add("existing", "v")

	context := helper.NewObservePipelineContext(10)
	processor.Process(&models.PipelineGroupEvents{Events: []models.PipelineEvent{log}}, context)

	assert.True(t, log.GetIndices().Contains("new_key"))
	assert.Equal(t, "new_value", log.GetIndices().Get("new_key"))
	assert.Equal(t, "v", log.GetIndices().Get("existing"))
}

func TestProcessorAddFields_ProcessIgnoreIfExist(t *testing.T) {
	processor := &ProcessorAddFields{Fields: map[string]string{"a": "override"}, IgnoreIfExist: true}
	require.NoError(t, processor.Init(mock.NewEmptyContext("p", "l", "c")))

	log := models.NewLog("", nil, "", "", "", models.NewTags(), 0)
	log.GetIndices().Add("a", "original")

	context := helper.NewObservePipelineContext(10)
	processor.Process(&models.PipelineGroupEvents{Events: []models.PipelineEvent{log}}, context)

	assert.Equal(t, "original", log.GetIndices().Get("a"), "IgnoreIfExist must keep the original value")
}

func TestProcessorAddFieldsUsesCurrentFields(t *testing.T) {
	for _, test := range []struct {
		name        string
		initialized bool
		configure   func(*ProcessorAddFields)
		want        map[string]any
	}{
		{
			name:        "changed value",
			initialized: true,
			configure:   func(p *ProcessorAddFields) { p.Fields["added"] = "updated" },
			want:        map[string]any{"existing": "original", "added": "updated"},
		},
		{
			name:        "deleted field",
			initialized: true,
			configure:   func(p *ProcessorAddFields) { delete(p.Fields, "added") },
			want:        map[string]any{"existing": "original"},
		},
		{
			name:        "replaced map",
			initialized: true,
			configure: func(p *ProcessorAddFields) {
				p.Fields = map[string]string{"replacement": "initial", "other": "new"}
			},
			want: map[string]any{"existing": "original", "replacement": "initial", "other": "new"},
		},
		{
			name: "without Init",
			want: map[string]any{"existing": "original", "added": "initial"},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			processor := &ProcessorAddFields{Fields: map[string]string{"added": "initial"}}
			if test.initialized {
				require.NoError(t, processor.Init(mock.NewEmptyContext("p", "l", "c")))
			}
			if test.configure != nil {
				test.configure(processor)
			}
			log := models.NewLogWithOrderedContents(3)
			log.Contents.Add("existing", "original")

			processor.processLogEvent(log)

			first, found := models.FirstLogContentKey(log.Contents)
			require.True(t, found)
			require.Equal(t, "existing", first)
			require.Equal(t, test.want, log.Contents.Iterator())
		})
	}
}

// TestProcessorAddFields_ProcessPassesThroughMetric verifies Metric events are
// not modified and not dropped by the log-only processor.
func TestProcessorAddFields_ProcessPassesThroughMetric(t *testing.T) {
	processor := &ProcessorAddFields{Fields: map[string]string{"new_key": "new_value"}}
	require.NoError(t, processor.Init(mock.NewEmptyContext("p", "l", "c")))

	metric := models.NewSingleValueMetric("m", models.MetricTypeGauge, models.NewTags(), 0, 1.0)
	group := &models.PipelineGroupEvents{Events: []models.PipelineEvent{metric}}

	context := helper.NewObservePipelineContext(10)
	processor.Process(group, context)

	results := context.Collector().ToArray()
	require.Len(t, results, 1)
	require.Len(t, results[0].Events, 1)
	m, ok := results[0].Events[0].(*models.Metric)
	require.True(t, ok, "metric event must pass through unchanged")
	assert.Equal(t, "m", m.GetName())
	assert.False(t, m.GetTags().Contains("new_key"), "log-only processor must not touch metric tags")
}

func BenchmarkProcessorAddFieldsAppend(b *testing.B) {
	for name, fields := range map[string]map[string]string{
		"single":   {"environment": "staging"},
		"multiple": {"environment": "staging", "host": "example-host"},
	} {
		b.Run(name, func(b *testing.B) {
			processor := &ProcessorAddFields{Fields: fields}
			require.NoError(b, processor.Init(mock.NewEmptyContext("p", "l", "c")))

			b.ReportAllocs()
			for b.Loop() {
				log := models.NewLogWithOrderedContents(3)
				log.Contents.Add("message", "value")
				processor.processLogEvent(log)
			}
		})
	}
}

func TestProcessorAddFieldsUsesCurrentBackingForEqualText(t *testing.T) {
	initial := strings.Clone("value")
	current := strings.Clone("value")
	processor := &ProcessorAddFields{Fields: map[string]string{models.BodyKey: initial}}
	require.NoError(t, processor.Init(mock.NewEmptyContext("p", "l", "c")))
	processor.Fields[models.BodyKey] = current
	log := models.NewLogWithOrderedContents(1)
	log.Tags.Add(models.BodyKey, "tag")

	processor.processLogEvent(log)

	body := log.GetBody()
	require.Equal(t, []byte("value"), body)
	body[0] = 'V'
	require.Equal(t, "Value", processor.Fields[models.BodyKey])
	require.Equal(t, "value", initial)
	require.Equal(t, "tag", log.Tags.Get(models.BodyKey))
}

type addFieldsContainsCallback struct {
	models.LogContents
	callback func()
}

func (c *addFieldsContainsCallback) Contains(key string) bool {
	c.callback()
	return c.LogContents.Contains(key)
}

func TestProcessorAddFieldsKeepsFieldReadBeforeContainsCallback(t *testing.T) {
	context := mock.NewEmptyContext("p", "l", "c")
	processor := &ProcessorAddFields{Fields: map[string]string{"key": "first"}, IgnoreIfExist: true}
	require.NoError(t, processor.Init(context))
	contents := &addFieldsContainsCallback{
		LogContents: models.NewLogContents(),
		callback: func() {
			processor.Fields = map[string]string{"key": "second"}
			require.NoError(t, processor.Init(context))
		},
	}

	processor.processLogEvent(&models.Log{Contents: contents})

	require.Equal(t, "first", contents.Get("key"))
}
