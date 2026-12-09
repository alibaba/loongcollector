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
	"regexp"
	"regexp/syntax"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/dlclark/regexp2"
)

const maxGrokASCIIBytes = 4 * 1024

// Accept only the syntax that both engines interpret identically on ASCII.
// In regexp2.RE2, \d and \w are ASCII. Inline options, negated classes,
// alternation and other escapes are deliberately outside this grammar.
var asciiGrokTokens = regexp.MustCompile(`\A(?:[- A-Za-z0-9_=,/:;@#%]|\\[Adwz]|\(\?P<[A-Za-z_][A-Za-z0-9_]*>|\[(?:[A-Za-z0-9_](?:-[A-Za-z0-9_])?)+\]|\{[1-9][0-9]*\}|[)+^$])+\z`)

type asciiGrokPattern struct {
	source    string
	atoms     []asciiGrokAtom
	sections  []asciiGrokSection
	names     []string
	minLength int
}

type asciiGrokAtom struct {
	literal string
	members *[256]bool
	repeat  int // Zero repeats consume a nonempty variable-width run.
}

type asciiGrokSection struct {
	end     int
	capture bool
}

type asciiGrokCompiler struct {
	asciiGrokPattern
	sectionStart int
	previousPlus *syntax.Regexp
}

func compileASCIIGrok(original *regexp2.Regexp) *asciiGrokPattern {
	pattern := original.String()
	if len(pattern) > maxGrokASCIIBytes || !asciiGrokTokens.MatchString(pattern) {
		return nil
	}
	tree, err := syntax.Parse(pattern, syntax.Perl)
	if err != nil || tree.Op != syntax.OpConcat || len(tree.Sub) < 3 ||
		tree.Sub[0].Op != syntax.OpBeginText || tree.Sub[len(tree.Sub)-1].Op != syntax.OpEndText {
		return nil
	}
	var compiler asciiGrokCompiler
	for _, expr := range tree.Sub[1 : len(tree.Sub)-1] {
		if !compiler.consume(expr, true) {
			return nil
		}
	}
	groupNames := original.GetGroupNames()
	if len(compiler.names) == 0 || len(groupNames) != len(compiler.names)+1 ||
		!slices.Equal(compiler.names, groupNames[1:]) {
		return nil
	}
	compiler.closeSection(false)
	compiler.source = pattern
	compiled := compiler.asciiGrokPattern
	return &compiled
}

func (c *asciiGrokCompiler) consume(expr *syntax.Regexp, allowCapture bool) bool {
	switch expr.Op {
	case syntax.OpCapture:
		if !allowCapture || expr.Name == "" || slices.Contains(c.names, expr.Name) {
			return false
		}
		c.closeSection(false)
		c.names = append(c.names, expr.Name)
		if !c.consume(expr.Sub[0], false) {
			return false
		}
		c.closeSection(true)
		return true
	case syntax.OpConcat:
		for _, child := range expr.Sub {
			if !c.consume(child, allowCapture) {
				return false
			}
		}
		return true
	case syntax.OpPlus:
		return isSingleGrokASCIIAtom(expr.Sub[0]) && c.consumeAtom(expr.Sub[0], 0)
	case syntax.OpRepeat:
		return expr.Min > 0 && expr.Min == expr.Max && isSingleGrokASCIIAtom(expr.Sub[0]) &&
			c.consumeAtom(expr.Sub[0], expr.Min)
	case syntax.OpLiteral, syntax.OpCharClass:
		return c.consumeAtom(expr, 1)
	default:
		return false
	}
}

func (c *asciiGrokCompiler) closeSection(capture bool) {
	if c.sectionStart < len(c.atoms) {
		c.sections = append(c.sections, asciiGrokSection{end: len(c.atoms), capture: capture})
		c.sectionStart = len(c.atoms)
	}
}

func isSingleGrokASCIIAtom(expr *syntax.Regexp) bool {
	return expr.Op == syntax.OpCharClass || (expr.Op == syntax.OpLiteral && len(expr.Rune) == 1)
}

func (c *asciiGrokCompiler) consumeAtom(expr *syntax.Regexp, repeat int) bool {
	if c.previousPlus != nil {
		// A variable-width run must end before the following atom. Disjoint
		// byte sets make that position unique.
		for r := rune(0); r < utf8.RuneSelf; r++ {
			if startsGrokASCIIAtom(c.previousPlus, r) && startsGrokASCIIAtom(expr, r) {
				return false
			}
		}
	}
	c.previousPlus = nil
	if repeat == 0 {
		c.previousPlus = expr
	}

	atom := asciiGrokAtom{repeat: repeat}
	if expr.Op == syntax.OpLiteral && repeat != 0 {
		atom.literal = strings.Repeat(string(expr.Rune), repeat)
		c.minLength += len(atom.literal)
	} else {
		atom.members = new([256]bool)
		for r := rune(0); r < utf8.RuneSelf; r++ {
			atom.members[r] = startsGrokASCIIAtom(expr, r)
		}
		c.minLength += max(1, repeat)
	}
	c.atoms = append(c.atoms, atom)
	return c.minLength <= maxGrokASCIIBytes
}

func startsGrokASCIIAtom(expr *syntax.Regexp, r rune) bool {
	if expr.Op == syntax.OpLiteral {
		return expr.Rune[0] == r
	}
	for i := 0; i < len(expr.Rune); i += 2 {
		if r >= expr.Rune[i] && r <= expr.Rune[i+1] {
			return true
		}
	}
	return false
}

func isBoundedGrokASCII(val string) bool {
	if len(val) > maxGrokASCIIBytes {
		return false
	}
	// Keep line boundary handling in regexp2 for inputs containing LF.
	for i := range len(val) {
		if val[i] >= utf8.RuneSelf || val[i] == '\n' {
			return false
		}
	}
	return true
}

type asciiGrokSpan struct {
	start, end int
}

func (p *asciiGrokPattern) match(val string, deadline time.Time, captures []string) ([]string, MatchResult) {
	if len(val) < p.minLength {
		return nil, matchFail
	}
	var smallSpans [8]asciiGrokSpan
	spans := smallSpans[:0]
	if len(p.names) > cap(spans) {
		spans = make([]asciiGrokSpan, 0, len(p.names))
	}
	pos, first, size := 0, 0, 0
	for _, section := range p.sections {
		start := pos
		for _, atom := range p.atoms[first:section.end] {
			var ok bool
			pos, ok = atom.match(val, pos)
			if !ok {
				return nil, matchFail
			}
		}
		first = section.end
		if section.capture {
			spans = append(spans, asciiGrokSpan{start, pos})
			size += pos - start
		}
	}
	if pos != len(val) {
		return nil, matchFail
	}
	if time.Now().After(deadline) {
		return nil, matchTimeOut
	}

	// A log may expose writable body bytes. Only publish owned captures.
	var captured strings.Builder
	captured.Grow(size)
	if cap(captures) < len(spans) {
		captures = make([]string, 0, len(spans))
	}
	captures = captures[:0]
	for _, span := range spans {
		start := captured.Len()
		captured.WriteString(val[span.start:span.end])
		captures = append(captures, captured.String()[start:])
	}
	return captures, matchSuccess
}

func (a asciiGrokAtom) match(val string, pos int) (int, bool) {
	if a.members == nil {
		return pos + len(a.literal), strings.HasPrefix(val[pos:], a.literal)
	}
	if a.repeat == 0 {
		start := pos
		for pos < len(val) && a.members[val[pos]] {
			pos++
		}
		return pos, pos != start
	}
	end := pos + a.repeat
	if end > len(val) {
		return 0, false
	}
	run := val[pos:end]
	for i := range len(run) {
		if !a.members[run[i]] {
			return 0, false
		}
	}
	return end, true
}
