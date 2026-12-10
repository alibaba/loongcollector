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
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/alibaba/ilogtail/pkg/models"
	"github.com/alibaba/ilogtail/plugins/test/mock"
)

type observingAnchorContents struct {
	models.LogContents
	afterAdd func(string)
}

func (contents observingAnchorContents) Add(key string, value any) {
	contents.LogContents.Add(key, value)
	contents.afterAdd(key)
}

func TestStrictAnchorJSONSnapshotsPayloadBeforeCustomWrites(t *testing.T) {
	const text = `prefix:{"x":"first","y":"last"}`
	p := &ProcessorAnchor{
		Anchors:    []Anchor{{Start: "prefix:", FieldName: "out", FieldType: JsontypeStr}},
		SourceKey:  models.BodyKey,
		KeepSource: true,
	}
	require.NoError(t, p.Init(mock.NewEmptyContext("p", "l", "c")))
	log := models.NewLogWithOrderedContents(3)
	log.Contents.Add(models.BodyKey, strings.Clone(text))
	log.SetIndices(observingAnchorContents{log.Contents, func(key string) {
		if key == "out_x" {
			log.GetBody()[strings.LastIndex(text, "last")] = 'L'
		}
	}})
	p.processLogEvent(log)
	require.Equal(t, "last", log.Contents.Get("out_y"))
	require.Contains(t, string(log.GetBody()), "Last")
}
