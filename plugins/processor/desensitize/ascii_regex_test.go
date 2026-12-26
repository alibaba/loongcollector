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
	"strings"
	"testing"
	"time"

	"github.com/dlclark/regexp2"
	"github.com/stretchr/testify/require"

	"github.com/alibaba/ilogtail/pkg/models"
	"github.com/alibaba/ilogtail/plugins/test/mock"
)

func TestASCIIRegexMatchesRegexp2(t *testing.T) {
	for _, tc := range []struct {
		name, begin, content, replace, input, want string
	}{
		{"file body", "msg=", "[0-9a-f]{192}", "***",
			"id=load,000000000000 level=INFO msg=" + strings.Repeat("a", 192), "id=load,000000000000 level=INFO msg=***"},
		{"search ahead", "A", "[0-9]{2}", "*", "Aab12|Acd34", "A*12|A*34"},
		{"unicode prefix suffix and gap", "A", "[0-9]{2}", "遮", "开A🙂甲12|Aé34末", "开A遮12|A遮4末"},
		{"unicode around ASCII match", "A", "[0-9]{2}", "*", "前A12后A34末", "前A*后A*末"},
		{"unicode before literal content", "A", "secret", "*", "A门口secret", "A*et"},
		{"overlapping boundaries", "aa", "[x]{1}", "aaxx", "aaaxaax", "aaaaxxxaaaaxx"},
		{"generated text ignored", "A", "[0-9]{1}", "A9", "A1|A2", "AA9|AA9"},
		{"unicode replacement", "B", "[A-Za-z]{2}", "遮", "Bxy-Bzz", "B遮-B遮"},
		{"substring at record end", "AB", "secret", "*", "ABsecret", "AB*"},
		{"fixed literal searches ahead", "A", "secret", "*", "Axxsecret", "A*et"},
		{"no content", "A", "[0-9]{2}", "*", "AxxA5", "AxxA5"},
		{"Han script at a Chinese prefix", "姓名=", `\p{Han}{3}`, "***", "id=1 姓名=张小明 level=INFO", "id=1 姓名=*** level=INFO"},
		{"Han inside a mixed character class", "A", `[\p{Han}A-Z]{3}`, "*", "前A张Z𠮷后", "前A*后"},
		{"non-ASCII ranges and byte widths", "名=", "[一-龥]{2}", "遮", "名=🙂张三", "名=遮三"},
		{"Chinese literal", "A", "姓名", "*", "前A姓名后", "前A*后"},
		{"empty input", "A", "[0-9]{2}", "*", "", ""},
		{"empty suffix", "A", "[0-9]{1}", "*", "A", "A"},
		{"escaped byte before literal begin", "A", "[ -~]{1}", "*", "\x00Ax", "\x00A*"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := newProcessor()
			p.RegexBegin, p.RegexContent, p.ReplaceString = tc.begin, tc.content, tc.replace
			require.NoError(t, p.Init(mock.NewEmptyContext("p", "l", "c")))
			require.NotNil(t, p.fixedRegex)
			require.True(t, p.fixedRegex.accepts(p, tc.input))
			reference := p.desensitizeRegexp(tc.input, time.Now().Add(time.Second))
			require.Equal(t, tc.want, reference)
			require.Equal(t, reference, p.desensitize(tc.input))
		})
	}
}

func TestASCIIRegexMD5HashesMatchAfterBegin(t *testing.T) {
	p := newProcessor()
	p.Method, p.RegexBegin, p.RegexContent = "md5", "A", "[a-f]{2}"
	require.NoError(t, p.Init(mock.NewEmptyContext("p", "l", "c")))
	const input = "前A门ab后"
	require.NotNil(t, p.fixedRegex)
	require.True(t, p.fixedRegex.accepts(p, input))
	want := p.desensitizeRegexp(input, time.Now().Add(time.Second))
	require.Equal(t, "前A187ef4436122d1cc2f40dc2b92f0eba0b后", want)
	require.Equal(t, want, p.desensitize(input))
}

func TestASCIIRegexFallback(t *testing.T) {
	for _, tc := range []struct {
		name, begin, content, replace, input string
		timeout                              int
		mutate                               func(*ProcessorDesensitize)
	}{
		{"lookbehind", "(?<=x)A", "[a-z]{2}", "*", "xAte", 0, nil},
		{"character class escape", "A", "[\\da-f]{2}", "*", "A09", 0, nil},
		{"negated class", "A", "[^a]{2}", "*", "Abb", 0, nil},
		{"special class", "A", "[[:digit:]]{2}", "*", "A12", 0, nil},
		{"variable repetition", "A", "[a-f]{1,2}", "*", "Abb", 0, nil},
		{"zero width content", "A", "[a-f]{0}", "*", "Axb", 0, nil},
		{"invalid UTF-8 input", "A", "[a-f]{2}", "*", "A\xffbb", 0, nil},
		{"invalid UTF-8 replacement", "A", "[a-f]{2}", "\xff", "Abb", 0, nil},
		{"long input", "A", "[a-f]{2}", "*", "Aab" + strings.Repeat("a", maxFixedRegexBytes), 0, nil},
		{"output expansion", "A", "[a-f]{2}", strings.Repeat("*", maxFixedRegexBytes), "Aab", 0, nil},
		{"custom budget", "A", "[a-f]{2}", "*", "Aab", 50, nil},
		{"mutated begin pattern", "A", "[a-f]{2}", "*", "Aab", 0, func(p *ProcessorDesensitize) { p.RegexBegin = "B" }},
		{"mutated content pattern", "A", "[a-f]{2}", "*", "Aab", 0, func(p *ProcessorDesensitize) { p.RegexContent = "*" }},
		{"mutated replacement", "A", "[a-f]{2}", "*", "Aab", 0, func(p *ProcessorDesensitize) { p.ReplaceString = "!" }},
		{"mutated regexp timeout", "A", "[a-f]{2}", "*", "Aab", 0, func(p *ProcessorDesensitize) { p.regexContent.MatchTimeout = time.Second }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := newProcessor()
			p.RegexBegin, p.RegexContent, p.ReplaceString = tc.begin, tc.content, tc.replace
			p.RegexTimeoutMs = tc.timeout
			require.NoError(t, p.Init(mock.NewEmptyContext("p", "l", "c")))
			if tc.mutate != nil {
				tc.mutate(p)
			}
			require.False(t, p.fixedRegex != nil && p.fixedRegex.accepts(p, tc.input))
			ref := p.desensitizeRegexp(tc.input, time.Now().Add(time.Second))
			require.Equal(t, ref, p.desensitize(tc.input))
		})
	}
}

func TestASCIIRegexExplicitFieldTypes(t *testing.T) {
	p := newProcessor()
	p.RegexBegin, p.RegexContent = "9", "[0-9]{2}"
	require.NoError(t, p.Init(mock.NewEmptyContext("p", "l", "c")))
	for _, tc := range []struct {
		value any
		want  string
	}{
		{"901", "9***"},
		{[]byte("901"), "9***"},
		{901, "9***"},
		{nil, "<nil>"},
	} {
		log := models.NewLogWithOrderedContents(1)
		log.GetIndices().Add(p.SourceKey, tc.value)
		p.processLogEvent(log)
		require.Equal(t, tc.want, log.GetIndices().Get(p.SourceKey))
	}
	log := models.NewLogWithOrderedContents(1)
	p.processLogEvent(log)
	require.False(t, log.GetIndices().Contains(p.SourceKey))
}

func TestASCIIRegexChecksExpiredBudgetBeforeReplacement(t *testing.T) {
	p := newProcessor()
	p.RegexBegin, p.RegexContent = "A", "[a-f]{2}"
	require.NoError(t, p.Init(mock.NewEmptyContext("p", "l", "c")))
	require.NotNil(t, p.fixedRegex)
	const input = "Aab"
	deadline := time.Now().Add(-time.Second)
	require.Equal(t, input, p.desensitizeRegexp(input, deadline))
	require.Equal(t, input, p.desensitizeFixedRegex(input, p.fixedRegex, deadline))
}

func FuzzASCIIRegexMatchesRegexp2(f *testing.F) {
	f.Add("A", "[0-9]{2}", "*", "Aab12|Acd34", false)
	f.Add("msg=", "[0-9a-f]{192}", "***", "msg="+strings.Repeat("a", 192), false)
	f.Add("A", "[0-9]{1}", "A9", "A1|A2", false)
	f.Add("A", "[a-f]{2}", "*", "A\xffab", false)
	f.Add("A", "[a-f]{2}", "遮", "前A🙂甲ab后Aécd", false)
	f.Add("A", "secret", "", "前A混secret后", true)
	f.Add("A", "[a-f]{2}", "遮", "Atab", false)
	f.Add("A", "[a-f]{2}", "", "Atab", true)
	f.Add("aa", "secret", "***", "aaaasecretaasecret", false)
	f.Add("姓名=", `[\p{Han}]{3}`, "***", "user 姓名=张小明; 姓名=李小龙", false)
	f.Add("A", `[\p{Han}A-Z]{3}`, "", "名A🙂张Z𠮷后", true)
	f.Add("A", "[一-龥]{2}", "*", "前A🙂张三后", false)

	f.Fuzz(func(t *testing.T, begin, content, replace, input string, md5 bool) {
		if len(begin) > 32 || len(content) > 32 || len(replace) > 32 || len(input) > 512 {
			t.Skip()
		}
		p := newProcessor()
		p.RegexBegin, p.RegexContent, p.ReplaceString = begin, content, replace
		p.RegexTimeoutMs = defaultRegexTimeoutMs
		if md5 {
			p.Method = "md5"
		} else if replace == "" {
			t.Skip()
		}
		p.literalBegin = begin
		// Filter patterns outside the supported fixed-width grammar before Init.
		if begin == "" || regexp2.Escape(begin) != begin || compileFixedRegex(p) == nil {
			t.Skip()
		}
		require.NoError(t, p.Init(mock.NewEmptyContext("p", "l", "c")))
		require.NotNil(t, p.fixedRegex)
		deadline := time.Now().Add(time.Minute)
		want := p.desensitizeRegexp(input, deadline)
		if p.fixedRegex.accepts(p, input) {
			require.Equal(t, want, p.desensitizeFixedRegex(input, p.fixedRegex, deadline))
		}
	})
}
