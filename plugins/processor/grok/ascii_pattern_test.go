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

package grok

import (
	"strings"
	"testing"
	"time"

	"github.com/dlclark/regexp2"
	"github.com/stretchr/testify/require"

	"github.com/alibaba/ilogtail/pkg/models"
	"github.com/alibaba/ilogtail/plugins/test/mock"
)

func TestGrokASCIIAnchoredCapturesMatchRegexp2(t *testing.T) {
	p := &ProcessorGrok{
		CustomPatterns: map[string]string{
			"BENCHID":  "\\w+,\\d{12}",
			"SEVERITY": "INFO",
			"PAYLOAD":  "[0-9a-f]{192}",
		},
		Match: []string{"^id=%{BENCHID:user.id} level=%{SEVERITY:severity} msg=%{PAYLOAD:message}$"},
	}
	require.NoError(t, p.Init(mock.NewEmptyContext("p", "l", "c")))
	require.NotNil(t, p.asciiPatterns[0])

	ref := *p
	ref.asciiPatterns = nil
	for _, val := range []string{
		"id=load,000000000000 level=INFO msg=" + strings.Repeat("a", 192),
		"id=host_99,000000000001 level=INFO msg=" + strings.Repeat("0", 192),
		"id=load,000000000000 level=INFO msg=" + strings.Repeat("a", 192) + "\n",
		"id=loäd,000000000000 level=INFO msg=" + strings.Repeat("a", 192),
		"id=load,000000000000 level=INFO msg=" + strings.Repeat("A", 192),
		"id=load,000000000000 level=INFO msg=" + strings.Repeat("a", 191),
	} {
		names, captures, result := p.matchGrok(val)
		wantNames, wantCaptures, wantResult := ref.matchGrok(val)
		require.Equal(t, wantResult, result)
		require.Equal(t, wantNames, names)
		require.Equal(t, wantCaptures, captures)
	}
}

func TestGrokASCIIRejectsAmbiguousAndExtendedPatterns(t *testing.T) {
	for _, pattern := range []string{
		"(?P<a>x)",
		"^(?P<a>x)",
		"(?P<a>x)$",
		"^(?P<a>x)(?P<a>y)$",
		"^(?P<a>)x$",
		"^(?P<a>x)?y$",
		"^(?P<a>(?P<b>x))$",
		"^(?P<a>[a-z]+)(?P<b>[a-z])$",
		"^(?P<a>[a-z])+$",
		"^(?P<a>x)(?<=x)y$",
		"(?m)^(?P<a>x)$",
		"^(?P<a>[é])$",
		"^(?P<a>[[:alpha:]])$",
		"^(?P<a>[a-z-[d]])$",
		"^(?P<a>[^x])$",
		"^(?P<a>x{0})y$",
		"^(?P<a>x{01})$",
		"^(?P<a>x)$y$",
	} {
		t.Run(pattern, func(t *testing.T) {
			original, err := regexp2.Compile(pattern, regexp2.RE2)
			require.NoError(t, err)
			require.Nil(t, compileASCIIGrok(original))
		})
	}
}

func TestGrokASCIIFallbackPreservesPatternOrderAndText(t *testing.T) {
	p := &ProcessorGrok{
		Match: []string{"^(?P<first>x)$", "^(?P<second>y)$", "(?m)^(?P<other>.)$"},
	}
	require.NoError(t, p.Init(mock.NewEmptyContext("p", "l", "c")))
	require.NotNil(t, p.asciiPatterns[0])
	require.NotNil(t, p.asciiPatterns[1])
	require.Nil(t, p.asciiPatterns[2])
	require.False(t, isBoundedGrokASCII("y\n"))
	require.False(t, isBoundedGrokASCII("甲"))
	require.False(t, isBoundedGrokASCII("\xff"))
	require.False(t, isBoundedGrokASCII(strings.Repeat("a", maxGrokASCIIBytes+1)))

	for _, tc := range []struct {
		val, name, capture string
	}{
		{"x", "first", "x"},
		{"y", "second", "y"},
		{"z", "other", "z"},
		{"y\n", "other", "y"},
		{"甲", "other", "甲"},
		{"\xff", "other", "\uFFFD"},
	} {
		names, captures, result := p.matchGrok(tc.val)
		require.Equal(t, matchSuccess, result)
		require.Equal(t, []string{tc.name}, names)
		require.Equal(t, []string{tc.capture}, captures)
	}
}

func TestGrokASCIICaptureIsIndependentFromBody(t *testing.T) {
	for _, tc := range []struct {
		name, key  string
		keepSource bool
	}{
		{"retained body", models.BodyKey, true},
		{"removed field sharing body storage", "source", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := &ProcessorGrok{
				SourceKey:  tc.key,
				KeepSource: tc.keepSource,
				Match:      []string{"^a=(?P<parsed>[a-z]{3})$"},
			}
			require.NoError(t, p.Init(mock.NewEmptyContext("p", "l", "c")))
			require.NotNil(t, p.asciiPatterns[0])

			log := models.NewLogWithOrderedContents(3)
			contents := log.GetIndices()
			source := strings.Clone("a=abc")
			contents.Add(models.BodyKey, source)
			contents.Add(tc.key, source)
			p.processLogEvent(log)
			require.Equal(t, tc.keepSource, contents.Contains(tc.key))
			log.GetBody()[2] = 'z'
			require.Equal(t, "abc", contents.Get("parsed"))
		})
	}
}

func TestGrokASCIICustomAndExpiredTimeout(t *testing.T) {
	p := &ProcessorGrok{
		Match:               []string{"^(?P<label>[a-z]+)$"},
		TimeoutMilliSeconds: 10,
	}
	require.NoError(t, p.Init(mock.NewEmptyContext("p", "l", "c")))
	require.Nil(t, p.asciiPatterns[0])

	p.TimeoutMilliSeconds = defaultRegexTimeoutMs
	require.NoError(t, p.Init(mock.NewEmptyContext("p", "l", "c")))
	require.NotNil(t, p.asciiPatterns[0])
	captures, result := p.asciiPatterns[0].match("abc", time.Now().Add(-time.Second), nil)
	require.Nil(t, captures)
	require.Equal(t, matchTimeOut, result)
}

func TestGrokASCIILargeCaptureListUsesFinalAliases(t *testing.T) {
	p := &ProcessorGrok{
		CustomPatterns: map[string]string{"LETTER": "[a-z]", "DIGITS": "\\d{2}"},
		Match: []string{
			"^x=%{LETTER:first.name}%{DIGITS:second} " +
				"%{LETTER:third}:%{LETTER:fourth}:%{LETTER:fifth}:%{LETTER:sixth}:" +
				"%{LETTER:seventh}:%{LETTER:eighth}:%{LETTER:ninth}$",
			"^y=%{LETTER:first-name}$",
		},
	}
	require.NoError(t, p.Init(mock.NewEmptyContext("p", "l", "c")))
	require.NotNil(t, p.asciiPatterns[0])
	require.NotNil(t, p.asciiPatterns[1])

	input := "x=a01 b:c:d:e:f:g:h"
	ref := *p
	ref.asciiPatterns = nil
	wantNames, wantCaptures, wantResult := ref.matchGrok(input)
	require.Equal(t, matchSuccess, wantResult)
	require.Equal(t, "first-name", wantNames[0])
	require.Len(t, wantCaptures, 9)

	var captureBuffer [8]string
	names, captures, result := p.matchGrokWithCaptures(input, captureBuffer[:0])
	require.Equal(t, wantNames, names)
	require.Equal(t, wantCaptures, captures)
	require.Equal(t, wantResult, result)
}

func FuzzGrokASCIIAnchoredCapturesMatchRegexp2(f *testing.F) {
	f.Add("^(?P<a>\\w+),(?P<b>\\d{2})$", "hello_world,01")
	f.Add("^id=(?P<first>[0-9]{2}) msg=(?P<text>[a-f]+)$", "id=42 msg=abc")
	f.Add("^id=(?P<first>[0-9]{2}) msg=(?P<text>[a-f]+)$", "id=42 msg=abc\n")
	f.Add("\\A(?P<label>[a-z]{2})-\\d{8}\\z", "sh-12345678")
	f.Add("^(?P<a>[a-z]+)(?P<b>[a-z])$", "abc")

	f.Fuzz(func(t *testing.T, pattern, val string) {
		if len(pattern) > 128 || len(val) > 512 || !asciiGrokTokens.MatchString(pattern) {
			t.Skip()
		}
		original, err := regexp2.Compile(pattern, regexp2.RE2)
		if err != nil {
			t.Skip()
		}
		fast := compileASCIIGrok(original)
		if fast == nil {
			t.Skip()
		}
		original.MatchTimeout = defaultRegexTimeoutMs * time.Millisecond
		ref := &ProcessorGrok{
			TimeoutMilliSeconds: defaultRegexTimeoutMs,
			compiledPatterns:    []*regexp2.Regexp{original},
		}
		p := *ref
		p.asciiPatterns = []*asciiGrokPattern{fast}

		names, captures, result := p.matchGrok(val)
		wantNames, wantCaptures, wantResult := ref.matchGrok(val)
		require.Equal(t, wantResult, result)
		require.Equal(t, wantNames, names)
		require.Equal(t, wantCaptures, captures)
	})
}
