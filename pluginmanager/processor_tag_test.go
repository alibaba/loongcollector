// Copyright 2024 iLogtail Authors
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

//go:build !enterprise

package pluginmanager

import (
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/alibaba/ilogtail/pkg/helper"
	"github.com/alibaba/ilogtail/pkg/models"
	"github.com/alibaba/ilogtail/pkg/pipeline"
	"github.com/alibaba/ilogtail/pkg/protocol"
	"github.com/alibaba/ilogtail/pkg/util"
)

func TestTagDefault(t *testing.T) {
	helper.EnvTags = []string{
		"test_env_tag",
		"test_env_tag_value",
	}
	processorTag := NewProcessorTag(make(map[string]string), true, make(map[string]string), "")
	logCtx := &pipeline.LogWithContext{
		Context: map[string]interface{}{
			"tags": make([]*protocol.LogTag, 0),
		},
	}
	processTagSnapshot(processorTag, logCtx)
	tagsArray := logCtx.Context["tags"].([]*protocol.LogTag)
	assert.Equal(t, 3, len(tagsArray))
	sort.Slice(tagsArray, func(i, j int) bool {
		return tagsArray[i].Key < tagsArray[j].Key
	})
	assert.Equal(t, hostIPDefaultTagKey, tagsArray[0].Key)
	assert.Equal(t, util.GetIPAddress(), tagsArray[0].Value)
	assert.Equal(t, hostNameDefaultTagKey, tagsArray[1].Key)
	assert.Equal(t, util.GetHostName(), tagsArray[1].Value)
	assert.Equal(t, "test_env_tag", tagsArray[2].Key)
	assert.Equal(t, "test_env_tag_value", tagsArray[2].Value)

	pipelineMetaTagKeyDefault := make(map[string]string)
	pipelineMetaTagKeyDefault["HOST_NAME"] = defaultConfigTagKeyValue
	pipelineMetaTagKeyDefault["HOST_IP"] = defaultConfigTagKeyValue
	processorTag = NewProcessorTag(pipelineMetaTagKeyDefault, true, make(map[string]string), "")
	logCtx = &pipeline.LogWithContext{
		Context: map[string]interface{}{
			"tags": make([]*protocol.LogTag, 0),
		},
	}
	processTagSnapshot(processorTag, logCtx)
	tagsArray = logCtx.Context["tags"].([]*protocol.LogTag)
	assert.Equal(t, 3, len(tagsArray))
	sort.Slice(tagsArray, func(i, j int) bool {
		return tagsArray[i].Key < tagsArray[j].Key
	})
	assert.Equal(t, hostIPDefaultTagKey, tagsArray[0].Key)
	assert.Equal(t, util.GetIPAddress(), tagsArray[0].Value)
	assert.Equal(t, hostNameDefaultTagKey, tagsArray[1].Key)
	assert.Equal(t, util.GetHostName(), tagsArray[1].Value)
	assert.Equal(t, "test_env_tag", tagsArray[2].Key)
	assert.Equal(t, "test_env_tag_value", tagsArray[2].Value)
}

func TestTagDefaultV2(t *testing.T) {
	helper.EnvTags = []string{
		"test_env_tag",
		"test_env_tag_value",
	}
	processorTag := NewProcessorTag(make(map[string]string), true, make(map[string]string), "")
	in := &models.PipelineGroupEvents{
		Group: &models.GroupInfo{
			Tags: models.NewTags(),
		},
	}
	processorTag.Process(in)
	assert.Equal(t, util.GetHostName(), in.Group.Tags.Get(hostNameDefaultTagKey))
	assert.Equal(t, util.GetIPAddress(), in.Group.Tags.Get(hostIPDefaultTagKey))
	assert.Equal(t, "test_env_tag_value", in.Group.Tags.Get("test_env_tag"))

	pipelineMetaTagKeyDefault := make(map[string]string)
	pipelineMetaTagKeyDefault["HOST_NAME"] = defaultConfigTagKeyValue
	pipelineMetaTagKeyDefault["HOST_IP"] = defaultConfigTagKeyValue
	processorTag = NewProcessorTag(pipelineMetaTagKeyDefault, true, make(map[string]string), "")
	in = &models.PipelineGroupEvents{
		Group: &models.GroupInfo{
			Tags: models.NewTags(),
		},
	}
	processorTag.Process(in)
	assert.Equal(t, util.GetHostName(), in.Group.Tags.Get(hostNameDefaultTagKey))
	assert.Equal(t, util.GetIPAddress(), in.Group.Tags.Get(hostIPDefaultTagKey))
	assert.Equal(t, "test_env_tag_value", in.Group.Tags.Get("test_env_tag"))
}

func TestTagRename(t *testing.T) {
	helper.EnvTags = []string{
		"test_env_tag",
		"test_env_tag_value",
	}
	processorTag := NewProcessorTag(map[string]string{
		"HOST_NAME": "test_host_name",
		"HOST_IP":   "test_host_ip",
	}, false, map[string]string{
		"test_env_tag": "test_env_tag_2",
	}, "")
	logCtx := &pipeline.LogWithContext{
		Context: map[string]interface{}{
			"tags": make([]*protocol.LogTag, 0),
		},
	}
	processTagSnapshot(processorTag, logCtx)
	tagsArray := logCtx.Context["tags"].([]*protocol.LogTag)
	assert.Equal(t, 3, len(tagsArray))
	sort.Slice(tagsArray, func(i, j int) bool {
		return tagsArray[i].Key < tagsArray[j].Key
	})
	assert.Equal(t, "test_env_tag_2", tagsArray[0].Key)
	assert.Equal(t, "test_env_tag_value", tagsArray[0].Value)
	assert.Equal(t, "test_host_ip", tagsArray[1].Key)
	assert.Equal(t, util.GetIPAddress(), tagsArray[1].Value)
	assert.Equal(t, "test_host_name", tagsArray[2].Key)
	assert.Equal(t, util.GetHostName(), tagsArray[2].Value)
}

func TestTagRenameV2(t *testing.T) {
	helper.EnvTags = []string{
		"test_env_tag",
		"test_env_tag_value",
	}
	processorTag := NewProcessorTag(map[string]string{
		"HOST_NAME": "test_host_name",
		"HOST_IP":   "test_host_ip",
	}, false, map[string]string{
		"test_env_tag": "test_env_tag_2",
	}, "")
	in := &models.PipelineGroupEvents{
		Group: &models.GroupInfo{
			Tags: models.NewTags(),
		},
	}
	processorTag.Process(in)
	assert.Equal(t, util.GetHostName(), in.Group.Tags.Get("test_host_name"))
	assert.Equal(t, util.GetIPAddress(), in.Group.Tags.Get("test_host_ip"))
	assert.Equal(t, "test_env_tag_value", in.Group.Tags.Get("test_env_tag_2"))
}

func TestTagDelete(t *testing.T) {
	helper.EnvTags = []string{
		"test_env_tag",
		"test_env_tag_value",
	}
	processorTag := NewProcessorTag(map[string]string{
		"HOST_NAME": "",
		"HOST_IP":   "",
	}, false, make(map[string]string), "")
	logCtx := &pipeline.LogWithContext{
		Context: map[string]interface{}{
			"tags": make([]*protocol.LogTag, 0),
		},
	}
	processTagSnapshot(processorTag, logCtx)
	tagsMap := logCtx.Context["tags"].([]*protocol.LogTag)
	assert.Equal(t, 0, len(tagsMap))
}

func TestTagDeleteV2(t *testing.T) {
	helper.EnvTags = []string{
		"test_env_tag",
		"test_env_tag_value",
	}
	processorTag := NewProcessorTag(map[string]string{
		"HOST_NAME": "",
		"HOST_IP":   "",
	}, false, make(map[string]string), "")
	in := &models.PipelineGroupEvents{
		Group: &models.GroupInfo{
			Tags: models.NewTags(),
		},
	}
	processorTag.Process(in)
	assert.Equal(t, 0, in.Group.Tags.Len())
}

func TestTagNilDefense(t *testing.T) {
	helper.EnvTags = []string{
		"test_env_tag",
		"test_env_tag_value",
	}
	processorTag := NewProcessorTag(make(map[string]string), true, make(map[string]string), "")

	// nil in / nil Group must not panic and must be a no-op.
	assert.NotPanics(t, func() { processorTag.Process(nil) })
	assert.NotPanics(t, func() { processorTag.Process(&models.PipelineGroupEvents{}) })

	// A bare GroupInfo has a nil Tags interface; Process must not panic and
	// must materialize a writable Tags so configured tags actually land.
	in := &models.PipelineGroupEvents{Group: &models.GroupInfo{}}
	assert.NotPanics(t, func() { processorTag.Process(in) })
	assert.NotNil(t, in.Group.Tags)
	assert.Equal(t, util.GetHostName(), in.Group.Tags.Get(hostNameDefaultTagKey))
	assert.Equal(t, "test_env_tag_value", in.Group.Tags.Get("test_env_tag"))

	// The shared Nil sentinel silently drops on Add; it must be replaced too.
	in = &models.PipelineGroupEvents{Group: &models.GroupInfo{Tags: models.NilStringValues}}
	assert.NotPanics(t, func() { processorTag.Process(in) })
	assert.False(t, in.Group.Tags.IsNil())
	assert.Equal(t, util.GetHostName(), in.Group.Tags.Get(hostNameDefaultTagKey))
}

func TestTagDefaultLogTopic(t *testing.T) {
	logEvents := []models.PipelineEvent{models.NewLog("", []byte("message"), "", "", "", models.NewTags(), 1)}
	cases := []struct {
		name          string
		defaultTopic  string
		tags          map[string]string
		events        []models.PipelineEvent
		expectedTopic string
		hasTopic      bool
	}{
		{name: "missing topic", defaultTopic: "fallback", events: logEvents, expectedTopic: "fallback", hasTopic: true},
		{name: "existing topic", defaultTopic: "fallback", tags: map[string]string{reservedTopicTagKey: "from-input"}, events: logEvents, expectedTopic: "from-input", hasTopic: true},
		{name: "explicit empty topic", defaultTopic: "fallback", tags: map[string]string{reservedTopicTagKey: ""}, events: logEvents, hasTopic: true},
		{name: "no default topic", events: logEvents},
		{name: "metric", defaultTopic: "fallback", events: []models.PipelineEvent{&models.Metric{}}},
		{name: "span", defaultTopic: "fallback", events: []models.PipelineEvent{&models.Span{}}},
		{name: "log after non-log events", defaultTopic: "fallback", events: []models.PipelineEvent{&models.Metric{}, &models.Span{}, logEvents[0]}, expectedTopic: "fallback", hasTopic: true},
		{name: "log after nil event", defaultTopic: "fallback", events: []models.PipelineEvent{nil, logEvents[0]}, expectedTopic: "fallback", hasTopic: true},
		{name: "empty group", defaultTopic: "fallback"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			processor := NewProcessorTag(nil, false, nil, tc.defaultTopic)
			tags := models.NewTags()
			for key, value := range tc.tags {
				tags.Add(key, value)
			}
			group := &models.PipelineGroupEvents{
				Group:  models.NewGroup(models.NewMetadata(), tags),
				Events: append([]models.PipelineEvent(nil), tc.events...),
			}
			processor.Process(group)
			assert.Equal(t, tc.events, group.Events)
			assert.Equal(t, tc.hasTopic, group.Group.Tags.Contains(reservedTopicTagKey))
			assert.Equal(t, tc.expectedTopic, group.Group.Tags.Get(reservedTopicTagKey))
		})
	}
}

func TestTagDefaultLogTopicPreservesEnvTag(t *testing.T) {
	previous := helper.EnvTags
	helper.EnvTags = []string{"topic_env", "from-env"}
	t.Cleanup(func() { helper.EnvTags = previous })
	processor := NewProcessorTag(nil, false, map[string]string{"topic_env": reservedTopicTagKey}, "fallback")
	group := &models.PipelineGroupEvents{
		Group:  models.NewGroup(models.NewMetadata(), models.NewTags()),
		Events: []models.PipelineEvent{models.NewLog("", []byte("message"), "", "", "", models.NewTags(), 1)},
	}
	processor.Process(group)
	assert.Equal(t, "from-env", group.Group.Tags.Get(reservedTopicTagKey))
}

// Snapshot typed group tags for the existing configuration-value assertions.
func processTagSnapshot(processor *ProcessorTag, input *pipeline.LogWithContext) {
	tags := models.NewTags()
	if input.Context == nil {
		input.Context = make(map[string]interface{})
	}
	if previous, ok := input.Context["tags"].([]*protocol.LogTag); ok {
		for _, tag := range previous {
			tags.Add(tag.Key, tag.Value)
		}
	}
	group := &models.PipelineGroupEvents{Group: models.NewGroup(models.NewMetadata(), tags)}
	processor.Process(group)
	snapshot := make([]*protocol.LogTag, 0, tags.Len())
	for key, value := range tags.Iterator() {
		snapshot = append(snapshot, &protocol.LogTag{Key: key, Value: value})
	}
	input.Context["tags"] = snapshot
}
