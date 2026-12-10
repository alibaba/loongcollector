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
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/alibaba/ilogtail/pkg/models"
	"github.com/alibaba/ilogtail/plugins/test/mock"
)

func newBodySplitter(t *testing.T) *KeyValueSplitter {
	t.Helper()
	s := newKeyValueSplitter()
	s.SourceKey = models.BodyKey
	require.NoError(t, s.Init(mock.NewEmptyContext("p", "l", "c")))
	return s
}

func TestSplitBodyOwnership(t *testing.T) {
	tests := []struct {
		name       string
		owned      bool
		exposeBody bool
		keepSource bool
	}{
		{"drop owned body", true, false, false},
		{"drop exposed body", true, true, false},
		{"drop borrowed body", false, false, false},
		{"keep owned body", true, false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newBodySplitter(t)
			s.KeepSource = tt.keepSource
			body := []byte("a:alpha\tb:beta")
			log := models.NewLogWithOrderedContents(3)
			if tt.owned {
				models.SetOwnedLogBody(log, body)
			} else {
				log.SetBody(body)
			}
			if tt.exposeBody {
				body = log.GetBody()
			}

			s.processLogEvent(log)
			if tt.keepSource {
				retained := log.GetBody()
				require.Equal(t, body, retained)
				retained[2] = 'A'
			} else {
				require.False(t, log.GetIndices().Contains(models.BodyKey))
				if !tt.owned || tt.exposeBody {
					body[2] = 'A'
				}
			}
			require.Equal(t, "alpha", log.GetIndices().Get("a"))
			require.Equal(t, "beta", log.GetIndices().Get("b"))
		})
	}
}

func TestSplitEmptySourceKeySelectsFirstEntry(t *testing.T) {
	s := newBodySplitter(t)
	s.SourceKey = ""
	s.KeepSource = false

	log := models.NewLogWithOrderedContents(1)
	contents := log.GetIndices()
	contents.Add("", "a:1")
	s.processLogEvent(log)
	require.False(t, contents.Contains(""))
	require.Equal(t, "1", contents.Get("a"))
}

func TestSplitDropSourceBeforeEmittingSourceKey(t *testing.T) {
	s := newBodySplitter(t)
	s.KeepSource = false

	log := models.NewLogWithOrderedContents(1)
	models.SetOwnedLogBody(log, []byte("content:replacement"))
	s.processLogEvent(log)
	require.Equal(t, "replacement", log.GetIndices().Get(models.BodyKey))
}

func TestSplitOwnedBodyWithQuote(t *testing.T) {
	s := newBodySplitter(t)
	s.Delimiter, s.Separator, s.Quote, s.KeepSource = " ", "=", "\"", false

	log := models.NewLogWithOrderedContents(3)
	models.SetOwnedLogBody(log, []byte("id=42 msg=\"left right\" level=INFO"))
	s.processLogEvent(log)

	contents := log.GetIndices()
	require.False(t, contents.Contains(models.BodyKey))
	require.Equal(t, "42", contents.Get("id"))
	require.Equal(t, "left right", contents.Get("msg"))
	require.Equal(t, "INFO", contents.Get("level"))
}

func TestSplitExplicitSourceKeyDistinguishesMissingAndNil(t *testing.T) {
	s := newBodySplitter(t)
	s.ErrIfSourceKeyNotFound, s.ErrIfSeparatorNotFound = false, false

	log := models.NewLogWithOrderedContents(2)
	contents := log.GetIndices()
	contents.Add("other", "a:1")
	s.processLogEvent(log)
	require.Equal(t, 1, contents.Len())
	require.False(t, contents.Contains("a"))

	contents.Add(models.BodyKey, nil)
	s.processLogEvent(log)
	require.True(t, contents.Contains(models.BodyKey))
	require.Equal(t, "<nil>", contents.Get(defaultNoSeparatorKeyPrefix+"0"))
}

func TestSplitKeepsOutputIndependentFromExposedFieldMap(t *testing.T) {
	s := newBodySplitter(t)
	s.KeepSource = false

	log := models.NewLogWithOrderedContents(8)
	fields := log.GetIndices()
	exposed := fields.Iterator()
	models.SetOwnedLogBody(log, []byte("a:alpha\tb:beta"))
	body := exposed[models.BodyKey].([]byte)
	s.processLogEvent(log)
	body[2] = 'A'

	require.False(t, fields.Contains(models.BodyKey))
	require.Equal(t, "alpha", fields.Get("a"))
	require.Equal(t, "beta", fields.Get("b"))
}

type splitContentsProbe struct {
	models.LogContents
	calls []string
}

func (p *splitContentsProbe) Contains(key string) bool {
	p.calls = append(p.calls, "Contains:"+key)
	return p.LogContents.Contains(key)
}

func (p *splitContentsProbe) Get(key string) any {
	p.calls = append(p.calls, "Get:"+key)
	return p.LogContents.Get(key)
}

func (p *splitContentsProbe) Iterator() map[string]any {
	p.calls = append(p.calls, "Iterator")
	return p.LogContents.Iterator()
}

func TestSplitLegacyLookupOrder(t *testing.T) {
	for _, tc := range []struct {
		name, sourceKey string
		want            []string
	}{
		{"present", models.BodyKey, []string{"Contains:content", "Get:content"}},
		{"missing", "missing", []string{"Contains:missing"}},
		{"empty SourceKey", "", []string{"Iterator"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newBodySplitter(t)
			s.SourceKey, s.ErrIfSourceKeyNotFound = tc.sourceKey, false
			base := models.NewLogContents()
			base.Add(models.BodyKey, "a:1")
			fields := &splitContentsProbe{LogContents: base}
			log := models.NewLogWithOrderedContents(0)
			log.SetIndices(fields)

			s.processLogEvent(log)
			require.Equal(t, tc.want, fields.calls)
		})
	}
}

type splitWarningContext struct {
	*mock.EmptyContext
	onWarning func()
}

func (ctx splitWarningContext) GetRuntimeContext() context.Context {
	ctx.onWarning()
	return ctx.EmptyContext.GetRuntimeContext()
}

func TestSplitWarningSeesOnlyPublishedBody(t *testing.T) {
	for _, tc := range []struct {
		name, input, published string
	}{
		{"before a replacement is published", "invalid\ta:1", ""},
		{"after a replacement is published", "content:replacement\tinvalid\ta:1", "replacement"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			log := models.NewLogWithOrderedContents(3)
			models.SetOwnedLogBody(log, []byte(tc.input))
			callbacks := 0
			ctx := splitWarningContext{
				EmptyContext: mock.NewEmptyContext("p", "l", "c"),
				onWarning: func() {
					callbacks++
					body := log.GetBody()
					if tc.published == "" {
						require.Nil(t, body)
					} else {
						require.Equal(t, tc.published, string(body))
						body[0] = 'R'
					}
				},
			}
			s := newKeyValueSplitter()
			s.SourceKey, s.KeepSource = models.BodyKey, false
			require.NoError(t, s.Init(ctx))
			s.processLogEvent(log)

			fields := log.GetIndices()
			require.Equal(t, 1, callbacks)
			require.Equal(t, "invalid", fields.Get(defaultNoSeparatorKeyPrefix+"0"))
			require.Equal(t, "1", fields.Get("a"))
			if tc.published != "" {
				require.Equal(t, "Replacement", fields.Get(models.BodyKey))
			}
		})
	}
}

func TestSplitOwnedBodyPreservesEscapedQuoteAndTags(t *testing.T) {
	s := newBodySplitter(t)
	s.Delimiter, s.Separator, s.Quote, s.KeepSource = " ", "=", "\"", false

	log := models.NewLogWithOrderedContents(3)
	models.SetOwnedLogBody(log, []byte("id=42 msg=\"left \\\" right\" raw=\xff"))
	log.Tags.Add("id", "tag-id")
	log.Tags.Add(models.BodyKey, "tag-body")
	s.processLogEvent(log)

	fields := log.GetIndices()
	require.False(t, fields.Contains(models.BodyKey))
	require.Equal(t, "42", fields.Get("id"))
	require.Equal(t, "left \\\" right", fields.Get("msg"))
	require.Equal(t, "\xff", fields.Get("raw"))
	require.Equal(t, "tag-id", log.Tags.Get("id"))
	require.Equal(t, "tag-body", log.Tags.Get(models.BodyKey))
}

func BenchmarkSplitKeyValueFileBody(b *testing.B) {
	s := newKeyValueSplitter()
	s.SourceKey, s.Delimiter, s.Separator, s.KeepSource = "content", " ", "=", false
	require.NoError(b, s.Init(mock.NewEmptyContext("p", "l", "c")))

	message := strings.Repeat("0123456789abcdef", 12)
	input := "id=load,000000000000 level=INFO msg=" + message
	log := models.NewLogWithOrderedContents(3)
	models.SetOwnedLogBody(log, []byte(input))
	s.processLogEvent(log)
	require.Equal(b, message, log.GetIndices().Get("msg"))

	b.ReportAllocs()
	b.SetBytes(int64(len(input)))
	for b.Loop() {
		log := models.NewLogWithOrderedContents(3)
		models.SetOwnedLogBody(log, []byte(input))
		s.processLogEvent(log)
	}
}
