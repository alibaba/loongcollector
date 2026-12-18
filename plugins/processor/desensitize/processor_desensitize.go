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
	"encoding/hex"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/dlclark/regexp2"

	"github.com/alibaba/ilogtail/pkg/logger"
	"github.com/alibaba/ilogtail/pkg/models"
	"github.com/alibaba/ilogtail/pkg/pipeline"
	"github.com/alibaba/ilogtail/pkg/selfmonitor"
	"github.com/alibaba/ilogtail/pkg/util"
)

const (
	defaultRegexTimeoutMs = 100
	maxPooledRegexRunes   = 4 * 1024
)

type ProcessorDesensitize struct {
	SourceKey     string // Target field to desensitize; required
	Method        string // Method of desensitization: "const" (use ReplaceString) or "md5" (hash target); default is "const"
	Match         string // Match mode: "full" (entire value) or "regex" (use RegexBegin/RegexContent); default is "full"
	ReplaceString string // Replacement text when Method is "const"; required if Method=="const"
	RegexBegin    string // When Match=="regex": begin boundary regex; RE2 syntax
	RegexContent  string // When Match=="regex": content regex to replace; must not be zero-width; RE2 syntax

	// Safety controls
	RegexTimeoutMs int // Match timeout in milliseconds for a single log; default is 100

	context            pipeline.Context
	regexBegin         *regexp2.Regexp
	regexContent       *regexp2.Regexp
	literalBegin       string
	replaceRunes       []rune
	replaceRunesSource string
	fixedRegex         *fixedRegex
	regexMD5Mu         sync.Mutex
}

const pluginType = "processor_desensitize"

// Init called for init some system resources, like socket, mutex...
func (p *ProcessorDesensitize) Init(context pipeline.Context) error {
	p.context = context
	p.fixedRegex = nil

	var err error

	// check SourceKey
	if p.SourceKey == "" {
		err = errors.New("parameter SourceKey should not be empty")
		logger.Warning(p.context.GetRuntimeContext(), selfmonitor.ProcessorInitAlarm, "init processor_desensitize error", err)
		return err
	}

	// check Method
	if p.Method != "const" && p.Method != "md5" {
		err = errors.New("parameter Method should be \"const\" or \"md5\"")
		logger.Warning(p.context.GetRuntimeContext(), selfmonitor.ProcessorInitAlarm, "init processor_desensitize error", err)
		return err
	}

	// check Method
	if p.Method == "const" && p.ReplaceString == "" {
		err = errors.New("parameter ReplaceString should not be empty when Method is \"const\"")
		logger.Warning(p.context.GetRuntimeContext(), selfmonitor.ProcessorInitAlarm, "init processor_desensitize error", err)
		return err
	}

	// defaults
	if p.RegexTimeoutMs <= 0 {
		p.RegexTimeoutMs = defaultRegexTimeoutMs
	}

	switch p.Match {
	case "full":
		return nil
	case "regex":
		// check RegexBegin
		if p.RegexBegin == "" {
			err = errors.New("need parameter RegexBegin")
			logger.Warning(p.context.GetRuntimeContext(), selfmonitor.ProcessorInitAlarm, "init processor_desensitize error", err)
			return err
		}
		p.regexBegin, err = regexp2.Compile(p.RegexBegin, regexp2.RE2)
		if err != nil {
			logger.Warning(p.context.GetRuntimeContext(), selfmonitor.ProcessorInitAlarm, "init processor_desensitize error", err)
			return err
		}
		p.regexBegin.MatchTimeout = time.Duration(p.RegexTimeoutMs) * time.Millisecond

		// check RegexContent
		if p.RegexContent == "" {
			err = errors.New("need parameter RegexContent")
			logger.Warning(p.context.GetRuntimeContext(), selfmonitor.ProcessorInitAlarm, "init processor_desensitize error", err)
			return err
		}
		p.regexContent, err = regexp2.Compile(p.RegexContent, regexp2.RE2)
		if err != nil {
			logger.Warning(p.context.GetRuntimeContext(), selfmonitor.ProcessorInitAlarm, "init processor_desensitize error", err)
			return err
		}
		p.regexContent.MatchTimeout = time.Duration(p.RegexTimeoutMs) * time.Millisecond
		p.replaceRunes = nil
		p.replaceRunesSource = ""
		if p.Method == "const" {
			p.replaceRunesSource = p.ReplaceString
			p.replaceRunes = []rune(p.ReplaceString)
		}
		p.literalBegin = ""
		if regexp2.Escape(p.RegexBegin) == p.RegexBegin {
			p.literalBegin = p.RegexBegin
		}
		p.fixedRegex = compileFixedRegex(p)

		// warn about zero-width RegexContent which may cause performance issues
		if ok, _ := p.regexContent.MatchString(""); ok {
			logger.Warning(p.context.GetRuntimeContext(), selfmonitor.ProcessorInitAlarm, "RegexContent is zero-width (matching empty string), may cause performance issues", "pattern", p.RegexContent)
		}

		return nil
	default:
		err = errors.New("parameter Match should be \"full\" or \"regex\"")
		logger.Warning(p.context.GetRuntimeContext(), selfmonitor.ProcessorInitAlarm, "init processor_desensitize error", err)
		return err
	}
}

func (*ProcessorDesensitize) Description() string {
	return "desensitize processor for logtail"
}

// Process implements the Processor interface: it desensitizes the SourceKey
// value of each Log event in place; Metric/Span events pass through unchanged.
func (p *ProcessorDesensitize) Process(in *models.PipelineGroupEvents, context pipeline.PipelineContext) {
	pipeline.ProcessLogEventsOnly(in, context, p.processLogEvent)
}

func (p *ProcessorDesensitize) processLogEvent(log *models.Log) {
	contents := log.GetIndices()
	sourceKey := p.SourceKey
	value, found, owned, ordered := models.LookupOrderedLogContentForReplacement(contents, sourceKey)
	if !ordered {
		if !contents.Contains(sourceKey) {
			return
		}
		sourceKey = p.SourceKey
		value = contents.Get(sourceKey)
	} else if !found {
		return
	}

	if p.Match == "full" && p.Method == "const" {
		switch value.(type) {
		case string, []byte:
			contents.Add(sourceKey, p.ReplaceString)
			return
		}
	}

	var text string
	if body, ok := value.([]byte); ok && owned {
		text = util.ZeroCopyBytesToString(body)
	} else {
		text = pipeline.GetStringValue(value)
	}
	result := p.desensitize(text)
	if _, fromString := value.(string); fromString && p.Match == "regex" && result == text {
		// GetBody can expose a byte view of the source string.
		result = strings.Clone(result)
	}
	contents.Add(sourceKey, result)
}

// The regex matches are consumed before the input buffer is returned to the pool.
var regexRunePool = sync.Pool{New: func() any { return new([]rune) }}

func md5Hex(val string) [md5.Size * 2]byte {
	sum := md5.Sum([]byte(val)) //nolint:gosec
	var encoded [md5.Size * 2]byte
	hex.Encode(encoded[:], sum[:])
	return encoded
}

// Remember the last regex MD5 replacement for callers that inspect ReplaceString
// after processing. Processing MD5 records only uses their own digests.
func (p *ProcessorDesensitize) rememberRegexMD5(sum [md5.Size * 2]byte) {
	p.regexMD5Mu.Lock()
	p.ReplaceString = string(sum[:])
	p.regexMD5Mu.Unlock()
}

func (p *ProcessorDesensitize) desensitize(val string) string {
	if p.Match == "full" {
		if p.Method == "const" {
			return p.ReplaceString
		}
		if p.Method == "md5" {
			sum := md5Hex(val)
			return string(sum[:])
		}
	}

	deadline := time.Now().Add(time.Duration(p.RegexTimeoutMs) * time.Millisecond)
	if fast := p.fixedRegex; fast != nil && fast.accepts(p, val) {
		return p.desensitizeFixedRegex(val, fast, deadline)
	}
	return p.desensitizeRegexp(val, deadline)
}

func (p *ProcessorDesensitize) desensitizeRegexp(val string, deadline time.Time) string {
	if p.literalBegin != "" && !strings.Contains(val, p.literalBegin) && utf8.ValidString(val) {
		return val
	}

	var buffer *[]rune
	var runeVal []rune
	if len(val) <= maxPooledRegexRunes {
		buffer = regexRunePool.Get().(*[]rune)
		runeVal = (*buffer)[:0]
		if cap(runeVal) < len(val) {
			runeVal = make([]rune, 0, len(val))
		}
		for _, r := range val {
			runeVal = append(runeVal, r)
		}
	} else {
		runeVal = []rune(val)
	}

	constRunes := p.replaceRunes
	if p.Method != "md5" && p.ReplaceString != p.replaceRunesSource {
		constRunes = []rune(p.ReplaceString)
	}
	var md5Runes [md5.Size * 2]rune
	pos := 0
	changed, timedOut := false, false
	for {
		beginMatch, _ := p.regexBegin.FindRunesMatchStartingAt(runeVal, pos)
		if beginMatch == nil {
			break
		}
		if time.Now().After(deadline) {
			timedOut = true
			break
		}
		pos = beginMatch.Index + beginMatch.Length
		content, _ := p.regexContent.FindRunesMatchStartingAt(runeVal, pos)
		if content != nil {
			replacement := constRunes
			if p.Method == "md5" {
				sum := md5Hex(content.String())
				p.rememberRegexMD5(sum)
				for i, ch := range sum {
					md5Runes[i] = rune(ch)
				}
				replacement = md5Runes[:]
			}
			// The replacement starts at the end of RegexBegin. The next
			// search uses the content match index and sees the edited text.
			runeVal = slices.Replace(runeVal, pos, pos+content.Length, replacement...)
			pos = content.Index + len(replacement)
			changed = true
		}
		if p.literalBegin != "" && pos == len(runeVal) {
			break
		}
	}

	result := val
	needsRuneOutput := changed || !utf8.ValidString(val)
	if needsRuneOutput {
		result = string(runeVal)
	}
	if buffer != nil && cap(runeVal) <= maxPooledRegexRunes {
		clear(runeVal)
		*buffer = runeVal[:0]
		regexRunePool.Put(buffer)
	}
	if timedOut {
		original := strings.Clone(val)
		if !needsRuneOutput {
			result = original
		}
		p.warnRegexTimeout(original)
	}
	return result
}

func (p *ProcessorDesensitize) warnRegexTimeout(val string) {
	logger.Warning(p.context.GetRuntimeContext(), selfmonitor.ProcessorDesensitizeAlarm, "error", "desensitize total timeout exceeded",
		"source_key", p.SourceKey, "content", val)
}

func init() {
	pipeline.Processors[pluginType] = func() pipeline.Processor {
		return &ProcessorDesensitize{
			SourceKey:     "",
			Method:        "const",
			Match:         "full",
			ReplaceString: "",
			RegexBegin:    "",
			RegexContent:  "",
		}
	}
}
