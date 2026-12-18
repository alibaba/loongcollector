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

import "regexp/syntax"

type asciiToken struct {
	literal string
	allowed [256]bool
	min     int
	max     int // -1 permits an unbounded repeat.
}

// Pattern is a text-anchored sequence whose parts match without backtracking.
type Pattern []asciiToken

// Compile accepts only text-anchored sequences whose parts can match
// left to right without backtracking. Other expressions use regexp.
func Compile(expr string) Pattern {
	re, err := syntax.Parse(expr, syntax.Perl)
	if err != nil || re.Op != syntax.OpConcat || len(re.Sub) < 3 ||
		re.Sub[0].Op != syntax.OpBeginText || re.Sub[len(re.Sub)-1].Op != syntax.OpEndText {
		return nil
	}

	parts := re.Sub[1 : len(re.Sub)-1]
	tokens := make(Pattern, len(parts))
	for i, part := range parts {
		if part.Flags&(syntax.FoldCase|syntax.NonGreedy) != 0 {
			return nil
		}
		token := &tokens[i]
		if part.Op == syntax.OpLiteral {
			for _, char := range part.Rune {
				if char > 127 {
					return nil
				}
			}
			token.literal = string(part.Rune)
			continue
		}
		if !compileASCIIRepeat(token, part) {
			return nil
		}
	}

	for i, token := range tokens[:len(tokens)-1] {
		if token.literal == "" && token.min != token.max {
			literal := tokens[i+1].literal
			// If a repeat can consume the next part's first byte, choosing
			// how many bytes it consumes may require backtracking.
			if literal == "" || token.allowed[literal[0]] {
				return nil
			}
		}
	}
	return tokens
}

func compileASCIIRepeat(token *asciiToken, part *syntax.Regexp) bool {
	switch part.Op {
	case syntax.OpCharClass:
		token.min, token.max = 1, 1
	case syntax.OpRepeat:
		token.min, token.max = part.Min, part.Max
		part = part.Sub[0]
	case syntax.OpQuest:
		token.min, token.max = 0, 1
		part = part.Sub[0]
	case syntax.OpStar:
		token.min, token.max = 0, -1
		part = part.Sub[0]
	case syntax.OpPlus:
		token.min, token.max = 1, -1
		part = part.Sub[0]
	default:
		return false
	}

	if part.Flags&(syntax.FoldCase|syntax.NonGreedy) != 0 {
		return false
	}
	if part.Op == syntax.OpLiteral && len(part.Rune) == 1 && part.Rune[0] <= 127 {
		token.allowed[part.Rune[0]] = true
		return true
	}
	if part.Op != syntax.OpCharClass {
		return false
	}
	for i := 0; i < len(part.Rune); i += 2 {
		lo, hi := part.Rune[i], part.Rune[i+1]
		if hi > 127 {
			return false
		}
		for char := lo; char <= hi; char++ {
			token.allowed[char] = true
		}
	}
	return true
}

// Match reports whether the entire text matches a non-nil compiled pattern.
func Match[T string | []byte](tokens Pattern, value T) bool {
	for i := range tokens {
		token := &tokens[i]
		if literal := token.literal; literal != "" {
			if len(value) < len(literal) {
				return false
			}
			for index := range len(literal) {
				if value[index] != literal[index] {
					return false
				}
			}
			value = value[len(literal):]
			continue
		}

		limit := len(value)
		if token.max >= 0 {
			limit = min(limit, token.max)
		}
		count := 0
		for count < limit && token.allowed[value[count]] {
			count++
		}
		if count < token.min {
			return false
		}
		value = value[count:]
	}
	return len(value) == 0
}
