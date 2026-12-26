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
	"iter"
	"slices"
	"sort"
	"sync/atomic"
)

const smallLogFieldCount = 4

type orderedLogMap struct {
	values  map[string]any
	keys    []string
	exposed atomic.Bool
}

func (m *orderedLogMap) init(capacity int) {
	m.values = make(map[string]any, capacity)
	m.keys = make([]string, 0, capacity)
}

// keysInOrder preserves the order of known fields and appends keys added
// through the writable map in lexical order. A map does not record insertion order.
func (m *orderedLogMap) keysInOrder() []string {
	if !m.exposed.Load() {
		return m.keys
	}
	liveKeys := 0
	for _, key := range m.keys {
		if _, found := m.values[key]; found {
			liveKeys++
		}
	}
	if liveKeys == len(m.keys) && len(m.keys) == len(m.values) {
		return m.keys
	}

	keys := make([]string, 0, len(m.values))
	known := make(map[string]struct{}, liveKeys)
	for _, key := range m.keys {
		if _, found := m.values[key]; found {
			keys = append(keys, key)
			known[key] = struct{}{}
		}
	}
	for key := range m.values {
		if _, found := known[key]; !found {
			keys = append(keys, key)
		}
	}
	slices.Sort(keys[liveKeys:])
	return keys
}

type orderedLogContents struct {
	packed    []KeyValue[any]
	extra     *KeyValue[any] // One more field after the full inline row.
	mapped    atomic.Pointer[orderedLogMap]
	bodyOwned atomic.Bool
}

type smallLogFields struct {
	contents orderedLogContents
	storage  [smallLogFieldCount]KeyValue[any]
}

func (f *smallLogFields) init() *orderedLogContents {
	f.contents.packed = f.storage[:0]
	return &f.contents
}

// NewOrderedLogContents preserves field order for inputs with an ordered row
// or a protobuf list of fields. Small rows keep fields together in one allocation.
func NewOrderedLogContents(capacity int) LogContents {
	if capacity <= smallLogFieldCount {
		return new(smallLogFields).init()
	}
	entry := new(struct {
		fields orderedLogContents
		mapped orderedLogMap
	})
	entry.mapped.init(capacity)
	entry.fields.mapped.Store(&entry.mapped)
	return &entry.fields
}

// NewLogWithOrderedContents builds a writable log. Flat input rows can
// allocate the log, its ordered fields, and its tag container together.
func NewLogWithOrderedContents(fieldCount int) *Log {
	if fieldCount > 0 && fieldCount <= smallLogFieldCount {
		entry := new(struct {
			log    Log
			fields smallLogFields
			tags   lazyLogTags
		})
		entry.log.Tags = &entry.tags
		entry.log.Contents = entry.fields.init()
		return &entry.log
	}
	if fieldCount == 0 {
		return &Log{Tags: NewTags()}
	}
	entry := new(struct {
		log    Log
		fields orderedLogContents
		mapped orderedLogMap
		tags   lazyLogTags
	})
	entry.mapped.init(fieldCount)
	entry.fields.mapped.Store(&entry.mapped)
	entry.log.Tags = &entry.tags
	entry.log.Contents = &entry.fields
	return &entry.log
}

// SetOwnedLogBody stores a freshly allocated body in ordered contents. A
// processor can reuse the buffer as immutable text until an API exposes it.
func SetOwnedLogBody(log *Log, body []byte) {
	log.SetBody(body)
	if ordered, ok := log.Contents.(*orderedLogContents); ok {
		ordered.bodyOwned.Store(true)
	}
}

// TakeOwnedPackedLogBody removes and returns the unread body of a single-field
// packed row. Other rows are left to the caller's regular lookup and delete.
func TakeOwnedPackedLogBody(contents LogContents) ([]byte, bool) {
	c, ok := contents.(*orderedLogContents)
	if !ok || !c.bodyOwned.Load() || c.mapped.Load() != nil || c.extra != nil || len(c.packed) != 1 || c.packed[0].Key != BodyKey {
		return nil, false
	}
	body, ok := c.packed[0].Value.([]byte)
	if !ok || !c.takeBodyOwnership() {
		return nil, false
	}
	c.packed[0] = KeyValue[any]{}
	c.packed = c.packed[:0]
	return body, true
}

// LookupLogContentForReplacement acquires the value and reports whether an
// unread body buffer may be reused as immutable text after replacing it.
// The caller must remove or replace the body before publishing the text.
func LookupLogContentForReplacement(contents LogContents, key string) (value any, found, owned bool) {
	if ordered, ok := contents.(*orderedLogContents); ok {
		value, found = ordered.lookup(key)
		if key == BodyKey {
			owned = ordered.takeBodyOwnership()
		}
		return
	}
	return contents.Get(key), contents.Contains(key), false
}

// LookupOrderedLogContentForReplacement looks up a field in built-in ordered
// contents. Once a writable map has been returned, a body stored in it can be
// read through that map and must be copied before reuse as immutable text.
func LookupOrderedLogContentForReplacement(contents LogContents, key string) (value any, found, owned, ordered bool) {
	c, ok := contents.(*orderedLogContents)
	if !ok {
		return nil, false, false, false
	}
	value, found = c.lookup(key)
	if found && key == BodyKey {
		owned = c.takeBodyOwnership()
	}
	return value, found, owned, true
}

func (c *orderedLogContents) takeBodyOwnership() bool {
	if !c.bodyOwned.Swap(false) {
		return false
	}
	mapped := c.mapped.Load()
	return mapped == nil || !mapped.exposed.Load()
}

// ReserveLogContentKeys reserves fields that a processor is about to add.
// Modest growth can stay compact instead of creating a key slice and a map.
func ReserveLogContentKeys(contents LogContents, count int) {
	const maxReservedPackedFields = 8
	if ordered, ok := contents.(*orderedLogContents); ok {
		if mapped := ordered.mapped.Load(); mapped != nil {
			mapped.keys = slices.Grow(mapped.keys, count)
			return
		}
		length := ordered.packedLen()
		capacity := cap(ordered.packed)
		if capacity == smallLogFieldCount {
			// The next field can keep the original four inline slots.
			capacity++
		}
		if count > capacity-length && count <= maxReservedPackedFields-length {
			fields := make([]KeyValue[any], length, length+count)
			copy(fields, ordered.packed)
			if ordered.extra != nil {
				fields[length-1] = *ordered.extra
			}
			ordered.clearPacked()
			ordered.packed = fields
		}
	}
}

// FirstLogContentKey reports the first remaining field in ordered contents.
func FirstLogContentKey(contents LogContents) (string, bool) {
	if c, ok := contents.(*orderedLogContents); ok {
		if mapped := c.mapped.Load(); mapped != nil {
			if keys := mapped.keysInOrder(); len(keys) > 0 {
				return keys[0], true
			}
		} else if len(c.packed) > 0 {
			return c.packed[0].Key, true
		}
	}
	return "", false
}

// LogContentEntries iterates fields in input order when the log preserves it.
func LogContentEntries(contents LogContents) iter.Seq2[string, any] {
	return func(yield func(string, any) bool) {
		if c, ok := contents.(*orderedLogContents); ok {
			c.entries(yield)
			return
		}
		for key, value := range contents.Iterator() {
			if !yield(key, value) {
				return
			}
		}
	}
}

// dataSize reads the live fields without exposing the body or building an ordered key list.
func (c *orderedLogContents) dataSize() int64 {
	var size int64
	if mapped := c.mapped.Load(); mapped != nil {
		for key, value := range mapped.values {
			size += logFieldSize(key, value)
		}
		return size
	}
	for _, field := range c.packed {
		size += logFieldSize(field.Key, field.Value)
	}
	if field := c.extra; field != nil {
		size += logFieldSize(field.Key, field.Value)
	}
	return size
}

func (c *orderedLogContents) entries(yield func(string, any) bool) {
	c.releaseBodyOwnership()
	if mapped := c.mapped.Load(); mapped != nil {
		for _, key := range mapped.keysInOrder() {
			if !yield(key, mapped.values[key]) {
				return
			}
		}
		return
	}
	for _, field := range c.packed {
		if !yield(field.Key, field.Value) {
			return
		}
	}
	if field := c.extra; field != nil {
		yield(field.Key, field.Value)
	}
}

// ReplaceLogContent removes source and adds destination as a normal field write.
func ReplaceLogContent(contents LogContents, source, destination string, value any) {
	if c, ok := contents.(*orderedLogContents); ok && c.mapped.Load() == nil && c.extra == nil {
		last := len(c.packed) - 1
		if last >= 0 && c.packed[last].Key == source {
			if source == BodyKey || destination == BodyKey {
				c.releaseBodyOwnership()
			}
			for i := range c.packed[:last] {
				if c.packed[i].Key == destination {
					c.packed[i].Value = value
					c.packed[last] = KeyValue[any]{}
					c.packed = c.packed[:last]
					return
				}
			}
			c.packed[last] = KeyValue[any]{Key: destination, Value: value}
			return
		}
	}
	contents.Delete(source)
	contents.Add(destination, value)
}

// RenameLogContent changes a field name while keeping its position in ordered contents.
func RenameLogContent(contents LogContents, source, destination string) {
	if source == destination || !contents.Contains(source) {
		return
	}
	value := contents.Get(source)
	if c, ok := contents.(*orderedLogContents); ok {
		c.Delete(destination)
		if mapped := c.mapped.Load(); mapped != nil {
			mapped.keys = mapped.keysInOrder()
			if index := slices.Index(mapped.keys, source); index >= 0 {
				mapped.keys[index] = destination
				mapped.values[destination] = value
				delete(mapped.values, source)
			}
		} else if index := c.packedIndex(source); index >= 0 {
			c.packedField(index).Key = destination
		}
		return
	}
	contents.Add(destination, value)
	contents.Delete(source)
}

func (c *orderedLogContents) releaseBodyOwnership() {
	if c.bodyOwned.Load() {
		c.bodyOwned.Store(false)
	}
}

func (c *orderedLogContents) packedIndex(key string) int {
	for i := range c.packed {
		if c.packed[i].Key == key {
			return i
		}
	}
	if c.extra != nil && c.extra.Key == key {
		return len(c.packed)
	}
	return -1
}

func (c *orderedLogContents) packedLen() int {
	if c.extra != nil {
		return len(c.packed) + 1
	}
	return len(c.packed)
}

func (c *orderedLogContents) packedField(index int) *KeyValue[any] {
	if index == len(c.packed) {
		return c.extra
	}
	return &c.packed[index]
}

func (c *orderedLogContents) lookup(key string) (any, bool) {
	if mapped := c.mapped.Load(); mapped != nil {
		value, found := mapped.values[key]
		return value, found
	}
	if index := c.packedIndex(key); index >= 0 {
		return c.packedField(index).Value, true
	}
	return nil, false
}

func (c *orderedLogContents) Get(key string) any {
	if key == BodyKey {
		c.releaseBodyOwnership()
	}
	value, _ := c.lookup(key)
	return value
}

func (c *orderedLogContents) Contains(key string) bool {
	_, found := c.lookup(key)
	return found
}

func (c *orderedLogContents) Len() int {
	if mapped := c.mapped.Load(); mapped != nil {
		return len(mapped.values)
	}
	return c.packedLen()
}

func (*orderedLogContents) IsNil() bool { return false }

// materializeMap also serves Iterator, whose callers may retain and modify
// the returned map. Concurrent readers must see the same first map.
func (c *orderedLogContents) materializeMap(capacity int) *orderedLogMap {
	if mapped := c.mapped.Load(); mapped != nil {
		return mapped
	}
	mapped := new(orderedLogMap)
	mapped.init(capacity)
	for _, field := range c.packed {
		mapped.keys = append(mapped.keys, field.Key)
		mapped.values[field.Key] = field.Value
	}
	if field := c.extra; field != nil {
		mapped.keys = append(mapped.keys, field.Key)
		mapped.values[field.Key] = field.Value
	}
	if c.mapped.CompareAndSwap(nil, mapped) {
		return mapped
	}
	return c.mapped.Load()
}

func (c *orderedLogContents) Iterator() map[string]any {
	c.releaseBodyOwnership()
	mapped := c.materializeMap(c.packedLen())
	mapped.exposed.Store(true)
	return mapped.values
}

func (c *orderedLogContents) SortTo(buf []KeyValue[any]) []KeyValue[any] {
	c.releaseBodyOwnership()
	if buf == nil {
		buf = make([]KeyValue[any], 0, c.Len())
	} else {
		buf = buf[:0]
	}
	if mapped := c.mapped.Load(); mapped != nil {
		buf = slices.Grow(buf, len(mapped.values))
		for key, value := range mapped.values {
			buf = append(buf, KeyValue[any]{Key: key, Value: value})
		}
	} else {
		buf = append(buf, c.packed...)
		if c.extra != nil {
			buf = append(buf, *c.extra)
		}
	}
	sort.Sort(KeyValueSlice[any](buf))
	return buf
}

func (c *orderedLogContents) Add(key string, value any) {
	if key == BodyKey {
		c.releaseBodyOwnership()
	}
	mapped := c.mapped.Load()
	if mapped == nil {
		if index := c.packedIndex(key); index >= 0 {
			c.packedField(index).Value = value
			return
		}
		if len(c.packed) < cap(c.packed) {
			c.packed = append(c.packed, KeyValue[any]{Key: key, Value: value})
			return
		}
		if len(c.packed) < smallLogFieldCount {
			previous := c.packed
			c.packed = append(c.packed, KeyValue[any]{Key: key, Value: value})
			clear(previous)
			return
		}
		if len(c.packed) == smallLogFieldCount && c.extra == nil {
			c.extra = &KeyValue[any]{Key: key, Value: value}
			return
		}
		mapped = c.materializeMap(c.packedLen() + 1)
	}
	c.clearPacked()
	if _, found := mapped.values[key]; !found {
		mapped.keys = append(mapped.keysInOrder(), key)
	}
	mapped.values[key] = value
}

func (c *orderedLogContents) clearPacked() {
	// Iterator may have published the map during a read. Clear the old
	// references on the next mutation, when there are no concurrent readers.
	clear(c.packed)
	c.packed = nil
	c.extra = nil
}

func (c *orderedLogContents) AddAll(items map[string]any) {
	keys := make([]string, 0, len(items))
	for key := range items {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		c.Add(key, items[key])
	}
}

func (c *orderedLogContents) Merge(other KeyValues[any]) {
	if ordered, ok := other.(*orderedLogContents); ok {
		ordered.entries(func(key string, value any) bool {
			c.Add(key, value)
			return true
		})
		return
	}
	c.AddAll(other.Iterator())
}

func (c *orderedLogContents) Delete(key string) {
	if key == BodyKey {
		c.releaseBodyOwnership()
	}
	if mapped := c.mapped.Load(); mapped != nil {
		c.clearPacked()
		if index := slices.Index(mapped.keys, key); index >= 0 {
			mapped.keys = slices.Delete(mapped.keys, index, index+1)
		}
		delete(mapped.values, key)
	} else if index := c.packedIndex(key); index >= 0 {
		if index < len(c.packed) {
			c.packed = slices.Delete(c.packed, index, index+1)
			if c.extra != nil {
				c.packed = append(c.packed, *c.extra)
			}
		}
		c.extra = nil
	}
}
