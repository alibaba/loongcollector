// Copyright 2022 iLogtail Authors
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

package desensitize

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/alibaba/ilogtail/pkg/models"
	"github.com/alibaba/ilogtail/pkg/util"
	"github.com/alibaba/ilogtail/plugins/test/mock"
)

func TestRegexConstReadsCurrentReplacement(t *testing.T) {
	p := newProcessor()
	p.RegexBegin, p.RegexContent = "A", "[0-9]{2}"
	require.NoError(t, p.Init(mock.NewEmptyContext("p", "l", "c")))
	require.Equal(t, "A***", p.desensitize("A12"))

	p.ReplaceString = "\xfflast"
	require.Equal(t, "A\uFFFDlast", p.desensitize("A12"))
}

func TestRegexMD5UpdatesReplacementForLaterConst(t *testing.T) {
	p := newProcessor()
	p.Method, p.RegexBegin, p.RegexContent = "md5", "A", "[0-9]{2}"
	require.NoError(t, p.Init(mock.NewEmptyContext("p", "l", "c")))
	require.NotNil(t, p.fixedRegex)

	const asciiDigest = "c20ad4d76fe97759aa27a0c99bff6710"
	require.Equal(t, "A"+asciiDigest, p.desensitize("A12"))
	require.Equal(t, asciiDigest, p.ReplaceString)

	const regexp2Digest = "e369853df766fa44e1ed0ff613f563bd"
	require.Equal(t, "甲A"+regexp2Digest, p.desensitize("甲A34"))
	require.Equal(t, regexp2Digest, p.ReplaceString)
	require.Equal(t, "no match", p.desensitize("no match"))
	require.Equal(t, regexp2Digest, p.ReplaceString)

	p.Method = "const"
	require.Equal(t, "A"+regexp2Digest, p.desensitize("A56"))
}

func TestRegexASCIIMD5Concurrent(t *testing.T) {
	p := newProcessor()
	p.Method, p.RegexBegin, p.RegexContent = "md5", "A", "[0-9]{2}"
	require.NoError(t, p.Init(mock.NewEmptyContext("p", "l", "c")))
	require.NotNil(t, p.fixedRegex)

	t.Run("shared processor", func(t *testing.T) {
		for _, tc := range []struct{ input, digest string }{
			{"A12", "c20ad4d76fe97759aa27a0c99bff6710"},
			{"A34", "e369853df766fa44e1ed0ff613f563bd"},
		} {
			t.Run(tc.input, func(t *testing.T) {
				t.Parallel()
				for range 100 {
					require.Equal(t, "A"+tc.digest, p.desensitize(tc.input))
				}
			})
		}
	})
}

func TestRegexMissKeepsOutputIndependentFromBodyView(t *testing.T) {
	p := newProcessor()
	p.RegexBegin, p.RegexContent = "A", "[0-9]{2}"
	require.NoError(t, p.Init(mock.NewEmptyContext("p", "l", "c")))

	log := models.NewLogWithOrderedContents(1)
	log.GetIndices().Add(models.BodyKey, strings.Clone("unmatched"))
	body := log.GetBody()
	p.processLogEvent(log)
	body[0] = 'U'

	require.Equal(t, "unmatched", log.GetIndices().Get(models.BodyKey))
}

func TestRegexMissKeepsOutputIndependentFromExposedFieldMap(t *testing.T) {
	p := newProcessor()
	p.RegexBegin, p.RegexContent = "A", "[0-9]{2}"
	require.NoError(t, p.Init(mock.NewEmptyContext("p", "l", "c")))

	log := models.NewLogWithOrderedContents(8)
	exposed := log.GetIndices().Iterator()
	models.SetOwnedLogBody(log, []byte("unmatched"))
	body := exposed[models.BodyKey].([]byte)
	p.processLogEvent(log)
	body[0] = 'U'

	require.Equal(t, "unmatched", log.GetIndices().Get(models.BodyKey))
}

type fullConstStringer func()

func (value fullConstStringer) String() string {
	value()
	return "converted"
}

func TestFullConstKeepsStringerSideEffects(t *testing.T) {
	p := newProcessor()
	p.Match = "full"
	require.NoError(t, p.Init(mock.NewEmptyContext("p", "l", "c")))

	log := models.NewLogWithOrderedContents(2)
	contents := log.GetIndices()
	contents.Add(models.BodyKey, fullConstStringer(func() { contents.Add("other", "evaluated") }))
	p.processLogEvent(log)
	require.Equal(t, "***", contents.Get(models.BodyKey))
	require.Equal(t, "evaluated", contents.Get("other"))
}

type legacyDesensitizeContents struct {
	models.LogContents
}

func (c legacyDesensitizeContents) Get(key string) any {
	if !c.LogContents.Contains(key) {
		panic("Get called for a missing key")
	}
	return c.LogContents.Get(key)
}

func TestRegexSkipsGetForMissingLegacyField(t *testing.T) {
	p := newProcessor()
	require.NoError(t, p.Init(mock.NewEmptyContext("p", "l", "c")))
	log := models.NewLogWithOrderedContents(1)
	log.SetIndices(legacyDesensitizeContents{models.NewLogContents()})
	require.NotPanics(t, func() { p.processLogEvent(log) })
}

type bodyMutatingDesensitizeContext struct {
	*mock.EmptyContext
	callback func()
}

func (ctx bodyMutatingDesensitizeContext) GetRuntimeContext() context.Context {
	ctx.callback()
	return ctx.EmptyContext.GetRuntimeContext()
}

func TestRegexTimeoutSnapshotsBodyBeforeContextCallback(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		ascii             bool
	}{
		{"ascii", "A12", "A12", true},
		{"regexp2", "A12", "A12", false},
		{"regexp2 invalid UTF-8", "A12\xff", "A12\uFFFD", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := newProcessor()
			p.RegexBegin, p.RegexContent = "A", "[0-9]{2}"

			log := models.NewLogWithOrderedContents(1)
			models.SetOwnedLogBody(log, []byte(tc.input))
			callbacks := 0
			ctx := bodyMutatingDesensitizeContext{
				EmptyContext: mock.NewEmptyContext("p", "l", "c"),
				callback: func() {
					callbacks++
					log.GetBody()[0] = 'Z'
				},
			}
			require.NoError(t, p.Init(ctx))
			require.NotNil(t, p.fixedRegex)
			value, found, owned, ordered := models.LookupOrderedLogContentForReplacement(log.GetIndices(), models.BodyKey)
			require.True(t, found && owned && ordered)
			text := util.ZeroCopyBytesToString(value.([]byte))
			deadline := time.Now().Add(-time.Second)
			var result string
			if tc.ascii {
				result = p.desensitizeFixedRegex(text, p.fixedRegex, deadline)
			} else {
				result = p.desensitizeRegexp(text, deadline)
			}
			require.Equal(t, 1, callbacks)
			require.Equal(t, "Z"+tc.input[1:], string(log.GetBody()))
			require.Equal(t, tc.want, result)
		})
	}
}
