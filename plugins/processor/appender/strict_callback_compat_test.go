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

package appender

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/alibaba/ilogtail/pkg/models"
	"github.com/alibaba/ilogtail/pkg/pipeline"
	"github.com/alibaba/ilogtail/plugins/test/mock"
)

func TestStrictAppenderUsesExistingConversionForEmptySuffix(t *testing.T) {
	const variable = "STRICT_APPENDER_EMPTY_SUFFIX"
	t.Setenv(variable, "")
	p := &ProcessorAppender{Key: models.BodyKey, Value: "{{$" + variable + "}}"}
	require.NoError(t, p.Init(mock.NewEmptyContext("p", "l", "c")))

	log := models.NewLogWithOrderedContents(1)
	log.SetBody([]byte{'x'})
	p.processLogEvent(log)
	baseline := models.NewLogWithOrderedContents(1)
	baseline.Contents.Add(models.BodyKey, pipeline.GetStringValue([]byte{'x'}))
	actualBody, baselineBody := log.GetBody(), baseline.GetBody()
	require.Equal(t, baselineBody, actualBody)
	require.True(t, &actualBody[0] == &baselineBody[0])
}
