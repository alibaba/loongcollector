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

package kvsplitter

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/alibaba/ilogtail/pkg/models"
)

func TestStrictSplitKeyValueOmittedSourceSelectsFirstOrderedField(t *testing.T) {
	s := newBodySplitter(t)
	s.SourceKey, s.KeepSource = "", false

	for range 64 {
		log := models.NewLogWithOrderedContents(3)
		log.Contents.Add("z_source", "first:value")
		log.Contents.Add("a_other", "second:other")
		s.processLogEvent(log)
		require.Equal(t, "value", log.Contents.Get("first"))
		require.False(t, log.Contents.Contains("z_source"))
		require.Equal(t, "second:other", log.Contents.Get("a_other"))
		require.False(t, log.Contents.Contains("second"))
	}
}

type splitKeyValueIteratorContents struct {
	models.LogContents
}

func (contents splitKeyValueIteratorContents) Iterator() map[string]any {
	return map[string]any{"a_custom": "from_iterator:value"}
}

func TestStrictSplitKeyValueOmittedSourceUsesCustomIterator(t *testing.T) {
	s := newBodySplitter(t)
	s.SourceKey, s.KeepSource = "", false

	log := models.NewLogWithOrderedContents(3)
	log.Contents.Add("z_builtin_first", "not_source:wrong")
	log.Contents.Add("a_custom", "from_get:wrong")
	log.SetIndices(splitKeyValueIteratorContents{log.Contents})

	s.processLogEvent(log)
	require.Equal(t, "value", log.Contents.Get("from_iterator"))
	require.Equal(t, "not_source:wrong", log.Contents.Get("z_builtin_first"))
	require.False(t, log.Contents.Contains("a_custom"))
	require.False(t, log.Contents.Contains("from_get"))
}
