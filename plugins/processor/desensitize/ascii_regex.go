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
	"crypto/md5" //nolint:gosec
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/dlclark/regexp2"
)

// Bound the amount of work in a match that does not use regexp2's timeout
// checks. Longer records and non-default budgets use regexp2.
const maxFixedRegexBytes = 4 * 1024

type fixedRegex struct {
	begin       string
	pattern     string
	literal     string
	replacement string
	method      string
	width       int
	replaceLen  int
	class       [256]bool
	ranges      []runeRange
	scripts     []*unicode.RangeTable
}

func compileFixedRegex(p *ProcessorDesensitize) *fixedRegex {
	begin := p.literalBegin
	pattern := p.RegexContent
	if begin == "" || !utf8.ValidString(begin) || !utf8.ValidString(pattern) ||
		len(begin) > maxFixedRegexBytes || len(pattern) > maxFixedRegexBytes ||
		p.RegexTimeoutMs != defaultRegexTimeoutMs {
		return nil
	}
	fast := &fixedRegex{
		begin:       begin,
		pattern:     pattern,
		replacement: p.ReplaceString,
		method:      p.Method,
	}
	if p.Method == "md5" {
		fast.replaceLen = md5.Size * 2
	} else {
		if len(p.ReplaceString) > maxFixedRegexBytes || !utf8.ValidString(p.ReplaceString) {
			return nil
		}
		fast.replaceLen = len(p.ReplaceString)
	}

	if pattern != "" && regexp2.Escape(pattern) == pattern {
		fast.literal, fast.width = pattern, utf8.RuneCountInString(pattern)
		return fast
	}
	repeatAt := strings.LastIndexByte(pattern, '{')
	if repeatAt < 0 || !strings.HasSuffix(pattern, "}") {
		return nil
	}
	width, err := strconv.ParseUint(pattern[repeatAt+1:len(pattern)-1], 10, 16)
	if err != nil || width == 0 || width > maxFixedRegexBytes {
		return nil
	}
	fast.width = int(width)
	class := pattern[:repeatAt]
	if strings.HasPrefix(class, "[") && strings.HasSuffix(class, "]") {
		if !fast.compileClass(class[1 : len(class)-1]) {
			return nil
		}
		return fast
	}
	// Outside brackets, only a single Unicode script can precede the repeat.
	table, rest := readScript(class)
	if table == nil || rest != "" {
		return nil
	}
	fast.addScript(table)
	return fast
}

type runeRange struct{ low, high rune }

func readScript(input string) (*unicode.RangeTable, string) {
	name, rest, ok := strings.Cut(strings.TrimPrefix(input, `\p{`), "}")
	if !strings.HasPrefix(input, `\p{`) || !ok {
		return nil, input
	}
	// regexp2 uses the same Unicode script tables.
	return unicode.Scripts[name], rest
}

func (m *fixedRegex) addScript(table *unicode.RangeTable) {
	m.scripts = append(m.scripts, table)
	for r := rune(0); r < utf8.RuneSelf; r++ {
		m.class[r] = m.class[r] || unicode.Is(table, r)
	}
}

func (m *fixedRegex) compileClass(class string) bool {
	if class == "" {
		return false
	}
	for class != "" {
		if script, rest := readScript(class); script != nil {
			m.addScript(script)
			class = rest
			continue
		}
		low, n := utf8.DecodeRuneInString(class)
		if !isLiteralClassRune(low) {
			return false
		}
		class = class[n:]
		high := low
		if strings.HasPrefix(class, "-") {
			high, n = utf8.DecodeRuneInString(class[1:])
			if n == 0 || !isLiteralClassRune(high) || high < low {
				return false
			}
			class = class[1+n:]
		}
		for r := low; r <= high && r < utf8.RuneSelf; r++ {
			m.class[r] = true
		}
		if high >= utf8.RuneSelf {
			m.ranges = append(m.ranges, runeRange{max(low, utf8.RuneSelf), high})
		}
	}
	return true
}

func isLiteralClassRune(r rune) bool {
	switch r {
	case '[', ']', '-', '^', '\\':
		return false
	}
	return r >= ' ' && r != 0x7f
}

func isASCII(s string) bool {
	for i := range len(s) {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

func (m *fixedRegex) accepts(p *ProcessorDesensitize, val string) bool {
	if p.Match != "regex" || p.RegexBegin != m.begin || p.RegexContent != m.pattern ||
		p.Method != m.method || (m.method == "const" && p.ReplaceString != m.replacement) ||
		p.RegexTimeoutMs != defaultRegexTimeoutMs || len(val) > maxFixedRegexBytes ||
		p.regexBegin.MatchTimeout != defaultRegexTimeoutMs*time.Millisecond ||
		p.regexContent.MatchTimeout != defaultRegexTimeoutMs*time.Millisecond {
		return false
	}
	if growth := m.replaceLen - m.width; growth > 0 {
		maxMatches := len(val) / (len(m.begin) + m.width)
		if len(val)+maxMatches*growth > maxFixedRegexBytes {
			return false
		}
	}
	return utf8.ValidString(val)
}

func (m *fixedRegex) findContent(val string) (start, end int) {
	if m.literal != "" {
		start = strings.Index(val, m.literal)
		if start >= 0 {
			return start, start + len(m.literal)
		}
		return -1, -1
	}
	if len(val) < m.width {
		return -1, -1
	}
	consecutive := 0
	if len(m.ranges) == 0 && len(m.scripts) == 0 {
		for i := range len(val) {
			if !m.class[val[i]] {
				consecutive = 0
				continue
			}
			consecutive++
			if consecutive == m.width {
				return i + 1 - m.width, i + 1
			}
		}
		return -1, -1
	}
	for i, r := range val {
		if !m.matchesRune(r) {
			consecutive = 0
			continue
		}
		if consecutive == 0 {
			start = i
		}
		consecutive++
		if consecutive == m.width {
			return start, i + utf8.RuneLen(r)
		}
	}
	return -1, -1
}

func (m *fixedRegex) matchesRune(r rune) bool {
	if r < utf8.RuneSelf {
		return m.class[r]
	}
	for _, interval := range m.ranges {
		if r >= interval.low && r <= interval.high {
			return true
		}
	}
	for _, table := range m.scripts {
		if unicode.Is(table, r) {
			return true
		}
	}
	return false
}

func (p *ProcessorDesensitize) desensitizeFixedRegex(val string, m *fixedRegex, deadline time.Time) string {
	var out strings.Builder
	written, pos := 0, 0
	contentExhausted, timedOut := false, false
	for {
		begin := strings.Index(val[pos:], m.begin)
		if begin < 0 {
			break
		}
		if time.Now().After(deadline) {
			timedOut = true
			break
		}
		pos += begin + len(m.begin)
		if contentExhausted {
			continue
		}
		matchStart, matchEnd := m.findContent(val[pos:])
		if matchStart < 0 {
			contentExhausted = true
			continue
		}
		if written == 0 {
			out.Grow(len(val) - m.width + m.replaceLen)
		}
		out.WriteString(val[written:pos])
		if m.method == "md5" {
			sum := md5Hex(val[pos+matchStart : pos+matchEnd])
			p.rememberRegexMD5(sum)
			out.Write(sum[:])
		} else {
			out.WriteString(m.replacement)
		}
		end := pos + m.width
		if matchStart == 0 {
			end = pos + matchEnd
		} else if !isASCII(val[pos:end]) {
			// The original rule replaces width runes immediately after
			// the prefix, even if the actual content match starts later.
			end = pos
			for i := 0; i < m.width; i++ {
				_, size := utf8.DecodeRuneInString(val[end:])
				end += size
			}
		}
		written = end
		// The next search in the edited rune buffer maps to the end of
		// the actual match in the input.
		pos += matchEnd
	}
	result := val
	if written != 0 {
		out.WriteString(val[written:])
		result = out.String()
	}
	if timedOut {
		original := strings.Clone(val)
		if written == 0 {
			result = original
		}
		p.warnRegexTimeout(original)
	}
	return result
}
