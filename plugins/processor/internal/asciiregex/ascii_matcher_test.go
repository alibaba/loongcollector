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

package asciiregex

import (
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestASCIIRegexMatchesStandardRegexp(t *testing.T) {
	for _, test := range []struct {
		pattern string
		values  []string
	}{
		{
			pattern: `^id=\w+,\d{12} level=INFO msg=[0-9a-f]{192}$`,
			values: []string{
				"id=warmUP_1,000000000001 level=INFO msg=" + strings.Repeat("a5", 96),
				"id=,000000000001 level=INFO msg=" + strings.Repeat("a5", 96),
				"id=user,00000000001 level=INFO msg=" + strings.Repeat("a5", 96),
				"id=user,000000000001 level=INFO msg=" + strings.Repeat("a5", 95),
				"id=user,000000000001 level=INFO msg=" + strings.Repeat("a5", 96) + "\n",
				"id=user,000000000001 level=INFO msg=" + strings.Repeat("a5", 95) + "aG",
			},
		},
		{
			pattern: `\A[a-c]{2,4}:x{2}[0-9]*\z`,
			values:  []string{"ab:xx", "bcca:xx123", "abcaa:xx1", "ac:xxx1", "ac:xx５", "ac:xx\xff"},
		},
		{
			pattern: `^[ab]k?:[0-9][ab]{2}$`,
			values:  []string{"a:5ab", "ak:5ab", "akk:5ab", "ak:5ba", "ab:5ba", ""},
		},
		{
			pattern: `^\x00[\x00-\x7f]{2}$`,
			values:  []string{"\x00A\x7f", "\x00\n\r", "\x00A\xff", "AAa"},
		},
	} {
		t.Run(test.pattern, func(t *testing.T) {
			tokens := Compile(test.pattern)
			require.NotNil(t, tokens)
			re := regexp.MustCompile(test.pattern)
			for _, value := range test.values {
				want := re.MatchString(value)
				require.Equal(t, want, Match(tokens, value), "%q", value)
				require.Equal(t, want, Match(tokens, []byte(value)), "%q", value)
			}
		})
	}
}

func TestASCIIRegexFallsBackForUnsupportedExpressions(t *testing.T) {
	patterns := []string{
		`[a-z]+`, `^x`, `x$`, `(?m)^x$`, `(?i)^x$`, `^你好$`, `^\p{L}+$`, `^[^,]+,$`,
		`^[a-z]+ab$`, `^[a-z]*[0-9]$`, `^x+?$`, `^(ab|bc)$`, `^(ab)+$`, `^.*$`,
	}
	for _, pattern := range patterns {
		t.Run(pattern, func(t *testing.T) {
			require.Nil(t, Compile(pattern))
		})
	}
}
