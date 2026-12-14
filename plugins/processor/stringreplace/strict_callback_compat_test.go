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

package stringreplace

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/alibaba/ilogtail/pkg/models"
	"github.com/alibaba/ilogtail/plugins/test/mock"
)

func TestStrictUnquoteOneByteBorrowedBodyOwnsOutput(t *testing.T) {
	p := &ProcessorStringReplace{SourceKey: models.BodyKey, Method: MethodUnquote}
	require.NoError(t, p.Init(mock.NewEmptyContext("p", "l", "c")))

	one := models.NewLogWithOrderedContents(1)
	one.SetBody([]byte{'x'})
	p.processLogEvent(one)
	two := models.NewLogWithOrderedContents(1)
	two.SetBody([]byte{'x'})
	p.processLogEvent(two)

	left, right := one.GetBody(), two.GetBody()
	require.Equal(t, []byte{'x'}, left)
	require.Equal(t, []byte{'x'}, right)
	require.False(t, &left[0] == &right[0])
}
