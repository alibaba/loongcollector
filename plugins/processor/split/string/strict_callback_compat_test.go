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

package string

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/alibaba/ilogtail/pkg/models"
	"github.com/alibaba/ilogtail/plugins/test/mock"
)

type observingSplitStringContents struct {
	models.LogContents
	afterAdd func(string)
}

func (contents observingSplitStringContents) Add(key string, value any) {
	contents.LogContents.Add(key, value)
	contents.afterAdd(key)
}

func TestStrictSplitStringFindsSeparatorsBeforeCustomWrites(t *testing.T) {
	p := &ProcessorSplitString{
		SourceKey:      models.BodyKey,
		SplitSep:       ",",
		SplitKeys:      []string{"a", "b"},
		PreserveOthers: true,
	}
	require.NoError(t, p.Init(mock.NewEmptyContext("p", "l", "c")))
	log := models.NewLogWithOrderedContents(3)
	log.Contents.Add(models.BodyKey, "1,2,3")
	log.SetIndices(observingSplitStringContents{log.Contents, func(key string) {
		if key == "a" {
			p.SplitSep = "|"
		}
	}})
	p.processLogEvent(log)
	require.Equal(t, "1", log.Contents.Get("a"))
	require.Equal(t, "2", log.Contents.Get("b"))
	require.Equal(t, "3", log.Contents.Get("_split_preserve_"))
}
