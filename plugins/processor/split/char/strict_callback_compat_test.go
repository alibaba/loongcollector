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

package char

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/alibaba/ilogtail/pkg/models"
	"github.com/alibaba/ilogtail/plugins/test/mock"
)

type observingSplitCharContents struct {
	models.LogContents
	afterAdd   func(string)
	onIterator func()
	onRead     func(string)
}

func (contents observingSplitCharContents) Add(key string, value any) {
	contents.LogContents.Add(key, value)
	contents.afterAdd(key)
}

func (contents observingSplitCharContents) Iterator() map[string]any {
	contents.onIterator()
	return contents.LogContents.Iterator()
}

func (contents observingSplitCharContents) Contains(key string) bool {
	contents.onRead("contains")
	return contents.LogContents.Contains(key)
}

func (contents observingSplitCharContents) Len() int {
	contents.onRead("len")
	return contents.LogContents.Len()
}

func (contents observingSplitCharContents) Get(key string) any {
	contents.onRead("get")
	return contents.LogContents.Get(key)
}

func TestStrictSplitCharPreservesRemainderAfterCustomWrite(t *testing.T) {
	p := &ProcessorSplitChar{
		SourceKey:      models.BodyKey,
		SplitSep:       ",",
		SplitKeys:      []string{"a"},
		PreserveOthers: true,
	}
	require.NoError(t, p.Init(mock.NewEmptyContext("p", "l", "c")))
	log := models.NewLogWithOrderedContents(3)
	log.Contents.Add(models.BodyKey, "1,2,3")
	log.SetIndices(observingSplitCharContents{
		LogContents: log.Contents,
		afterAdd: func(key string) {
			if key == "a" {
				p.SplitKeys = nil
			}
		},
		onRead: func(string) {},
	})
	p.processLogEvent(log)
	require.Equal(t, "1", log.Contents.Get("a"))
	require.Equal(t, "2,3", log.Contents.Get("_split_preserve_"))
}

func TestStrictSplitCharKeepsAutomaticLookupAfterIteratorCallback(t *testing.T) {
	p := &ProcessorSplitChar{SplitSep: ",", SplitKeys: []string{"a"}}
	require.NoError(t, p.Init(mock.NewEmptyContext("p", "l", "c")))
	log := models.NewLogWithOrderedContents(3)
	log.Contents.Add(models.BodyKey, "1,2")
	var calls []string
	log.SetIndices(observingSplitCharContents{
		LogContents: log.Contents,
		afterAdd:    func(string) {},
		onIterator: func() {
			calls = append(calls, "iterator")
			p.SourceKey = "different"
		},
		onRead: func(operation string) { calls = append(calls, operation) },
	})
	p.processLogEvent(log)
	require.Equal(t, []string{"iterator", "len", "get"}, calls)
	require.Equal(t, "1", log.Contents.Get("a"))
}
