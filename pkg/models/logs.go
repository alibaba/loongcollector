// Copyright 2023 iLogtail Authors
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

package models

import (
	"fmt"
	"maps"
	"slices"

	"github.com/alibaba/ilogtail/pkg/util"
)

type LogContents KeyValues[interface{}]

type Log struct {
	Name              string
	Level             string
	SpanID            string
	TraceID           string
	Tags              Tags
	Timestamp         uint64
	ObservedTimestamp uint64
	Offset            uint64
	RawSize           uint64
	Contents          LogContents
}

func (m *Log) GetName() string {
	if m != nil {
		return m.Name
	}
	return ""
}

func (m *Log) SetName(name string) {
	if m != nil {
		m.Name = name
	}
}

func (m *Log) GetTags() Tags {
	if m != nil {
		return m.Tags
	}
	return NilStringValues
}

func (m *Log) GetType() EventType {
	return EventTypeLogging
}

func (m *Log) GetTimestamp() uint64 {
	if m != nil {
		return m.Timestamp
	}
	return 0
}

func (m *Log) GetObservedTimestamp() uint64 {
	if m != nil {
		return m.ObservedTimestamp
	}
	return 0
}

func (m *Log) SetObservedTimestamp(observedTimestamp uint64) {
	if m != nil {
		m.ObservedTimestamp = observedTimestamp
	}
}

func (m *Log) GetOffset() uint64 {
	if m != nil {
		return m.Offset
	}
	return 0
}

func (m *Log) SetOffset(offset uint64) {
	if m != nil {
		m.Offset = offset
	}
}

func (m *Log) GetRawSize() uint64 {
	if m != nil {
		return m.RawSize
	}
	return 0
}

func (m *Log) SetRawSize(rawSize uint64) {
	if m != nil {
		m.RawSize = rawSize
	}
}

func (m *Log) GetLevel() string {
	if m != nil {
		return m.Level
	}
	return ""
}

func (m *Log) SetLevel(level string) {
	if m != nil {
		m.Level = level
	}
}

func (m *Log) GetSpanID() string {
	if m != nil {
		return m.SpanID
	}
	return ""
}

func (m *Log) SetSpanID(spanID string) {
	if m != nil {
		m.SpanID = spanID
	}
}

func (m *Log) GetTraceID() string {
	if m != nil {
		return m.TraceID
	}
	return ""
}

func (m *Log) SetTraceID(traceID string) {
	if m != nil {
		m.TraceID = traceID
	}
}

func (m *Log) GetBody() []byte {
	if m != nil && m.Contents != nil {
		v := m.Contents.Get(BodyKey)
		if body, ok := v.([]byte); ok {
			return body
		}
		if body, ok := v.(string); ok {
			return util.ZeroCopyStringToBytes(body)
		}
	}
	return nil
}

func (m *Log) SetBody(body []byte) {
	if m != nil {
		if m.Contents == nil {
			m.Contents = NewLogContents()
		}
		if body != nil {
			m.Contents.Add(BodyKey, body)
		}
	}
}

func (m *Log) SetIndices(indices LogContents) {
	if m != nil {
		m.Contents = indices
	}
}

func (m *Log) GetIndices() LogContents {
	if m != nil && m.Contents != nil {
		return m.Contents
	}
	return NilInterfaceValues
}

// GetSize returns the bytes in the current log fields and event tags.
func (m *Log) GetSize() int64 {
	if m == nil {
		return 0
	}
	size := stringKeyValuesSize(m.Tags)
	switch contents := m.Contents.(type) {
	case nil:
	case *orderedLogContents:
		size += contents.dataSize()
	default:
		for key, value := range contents.Iterator() {
			size += logFieldSize(key, value)
		}
	}
	return size
}

func logFieldSize(key string, value any) int64 {
	switch value := value.(type) {
	case []byte:
		return int64(len(key) + len(value))
	case string:
		return int64(len(key) + len(value))
	default:
		return int64(len(key) + len(fmt.Sprint(value)))
	}
}

func (m *Log) Clone() PipelineEvent {
	if m == nil {
		return nil
	}
	return m.clone(nil)
}

// CloneWithBody clones a log and sets body on the clone. For ordered logs,
// the old body can be skipped instead of being copied and discarded.
func (m *Log) CloneWithBody(body []byte) *Log {
	if m == nil {
		return nil
	}
	return m.clone(body)
}

// TryCloneWithBodyAndEmptyTags clones a body-only ordered log with fresh
// writable tags. Other layouts use CloneWithBody to retain all their fields.
func (m *Log) TryCloneWithBodyAndEmptyTags(body []byte) *Log {
	if m == nil || body == nil {
		return nil
	}
	switch m.Tags.(type) {
	case nil, *lazyLogTags, *lazyCloneLogTags, *keyValuesImpl[string]:
		if fields := m.packedBodyOnly(); fields != nil {
			fields.releaseBodyOwnership()
			return m.cloneWithOneContent(BodyKey, body, true, make(map[string]string))
		}
	}
	return nil
}

func (m *Log) packedBodyOnly() *orderedLogContents {
	if fields, ok := m.Contents.(*orderedLogContents); ok &&
		fields.mapped.Load() == nil && len(fields.packed) == 1 && fields.extra == nil &&
		fields.packed[0].Key == BodyKey {
		return fields
	}
	return nil
}

func (m *Log) clone(body []byte) *Log {
	var tagValues map[string]string
	hasTags := m.Tags != nil
	if hasTags {
		tagValues = cloneLogTags(m.Tags)
	}

	if body != nil {
		if fields := m.packedBodyOnly(); fields != nil {
			fields.releaseBodyOwnership()
			return m.cloneWithOneContent(BodyKey, body, hasTags, tagValues)
		}
	}

	var tags Tags
	if hasTags {
		tags = NewTagsWithMap(tagValues)
	}
	if fields, ok := m.Contents.(*orderedLogContents); ok && body != nil {
		cloned := NewLogWithOrderedContents(max(fields.Len(), 1))
		contents := cloned.Contents
		*cloned = *m
		cloned.Tags = tags
		cloned.Contents = contents
		hasBody := false
		for key, value := range LogContentEntries(fields) {
			if key == BodyKey {
				contents.Add(key, body)
				hasBody = true
			} else {
				contents.Add(key, cloneLogValue(value))
			}
		}
		if !hasBody {
			contents.Add(BodyKey, body)
		}
		return cloned
	}

	cloned := &Log{
		Name:              m.Name,
		Level:             m.Level,
		SpanID:            m.SpanID,
		TraceID:           m.TraceID,
		Tags:              tags,
		Timestamp:         m.Timestamp,
		ObservedTimestamp: m.ObservedTimestamp,
		Contents:          cloneLogContents(m.Contents),
		Offset:            m.Offset,
		RawSize:           m.RawSize,
	}
	if body != nil {
		cloned.SetBody(body)
	}
	return cloned
}

// TryCloneWithOnlyOrderedContent clones built-in log metadata and stores
// just the supplied field. Custom tags or fields need the regular clone.
func (m *Log) TryCloneWithOnlyOrderedContent(key string, value any) *Log {
	fields, ok := m.Contents.(*orderedLogContents)
	if !ok {
		return nil
	}

	var tags map[string]string
	// A custom tag implementation can change the fields when cloned.
	switch original := m.Tags.(type) {
	case nil:
	case *lazyLogTags:
		values := original.values.Load()
		if values == nil {
			return m.cloneWithOneContentAndLazyTags(fields, key, value)
		}
		tags = values.Iterator()
	case *lazyCloneLogTags:
		values := original.values.Load()
		if values == nil {
			return m.cloneWithOneContentAndLazyTags(fields, key, value)
		}
		tags = values.Iterator()
	case *keyValuesImpl[string]:
		tags = original.Iterator()
	default:
		return nil
	}
	if tags != nil && len(tags) == 0 {
		return m.cloneWithOneContentAndLazyTags(fields, key, value)
	}

	fields.releaseBodyOwnership()
	return m.cloneWithOneContent(key, value, m.Tags != nil, maps.Clone(tags))
}

type singleFieldLog struct {
	log     Log
	fields  orderedLogContents
	storage [1]KeyValue[any]
}

func (c *singleFieldLog) init(source *Log, key string, value any, tags Tags) *Log {
	c.log = *source
	c.log.Tags = tags
	c.storage[0] = KeyValue[any]{Key: key, Value: value}
	c.fields.packed = c.storage[:]
	c.log.Contents = &c.fields
	return &c.log
}

func (m *Log) cloneWithOneContent(key string, value any, hasTags bool, tagValues map[string]string) *Log {
	cloned := new(struct {
		row  singleFieldLog
		tags keyValuesImpl[string]
	})
	var tags Tags
	if hasTags {
		cloned.tags.keyValues = tagValues
		tags = &cloned.tags
	}
	return cloned.row.init(m, key, value, tags)
}

func (m *Log) cloneWithOneContentAndLazyTags(fields *orderedLogContents, key string, value any) *Log {
	fields.releaseBodyOwnership()
	cloned := new(struct {
		row  singleFieldLog
		tags lazyCloneLogTags
	})
	return cloned.row.init(m, key, value, &cloned.tags)
}

func cloneLogTags(tags Tags) map[string]string {
	switch source := tags.(type) {
	case *lazyLogTags:
		if source.values.Load() == nil {
			return make(map[string]string)
		}
	case *lazyCloneLogTags:
		if source.values.Load() == nil {
			return make(map[string]string)
		}
	}
	return maps.Clone(tags.Iterator())
}

func cloneLogContents(contents LogContents) LogContents {
	switch fields := contents.(type) {
	case nil:
		return nil
	case *orderedLogContents:
		cloned := NewOrderedLogContents(fields.Len())
		for key, value := range LogContentEntries(fields) {
			cloned.Add(key, cloneLogValue(value))
		}
		return cloned
	default:
		cloned := &keyValuesImpl[interface{}]{keyValues: make(map[string]interface{}, fields.Len())}
		for key, value := range fields.Iterator() {
			cloned.Add(key, cloneLogValue(value))
		}
		return cloned
	}
}

func cloneLogValue(value any) any {
	if bytes, ok := value.([]byte); ok {
		return slices.Clone(bytes)
	}
	return value
}
