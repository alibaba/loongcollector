// Copyright 2023 iLogtail Authors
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
	"errors"
	"strconv"
	"strings"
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
	PluginName = "processor_string_replace"

	MethodRegex   = "regex"
	MethodConst   = "const"
	MethodUnquote = "unquote"
	// Defaults
	defaultRegexTimeoutMs = 100
)

type ProcessorStringReplace struct {
	SourceKey     string // Target field; required
	Method        string // One of: "regex", "const", "unquote"; required
	Match         string // When Method=="const": substring to replace; when Method=="regex": regex pattern (RE2 syntax)
	ReplaceString string // Replacement string used by "regex" and "const" methods
	DestKey       string // Optional destination field; if empty, replaces in place

	// Safety controls for regex processing
	RegexTimeoutMs int // Match timeout in milliseconds for a single log; default is 100

	re            *regexp2.Regexp
	context       pipeline.Context
	logPairMetric selfmonitor.CounterMetric
}

var errNoMethod = errors.New("no method error")
var errNoMatch = errors.New("no match error")
var errNoSourceKey = errors.New("no source key error")

// Init called for init some system resources, like socket, mutex...
func (p *ProcessorStringReplace) Init(context pipeline.Context) error {
	p.context = context
	if len(p.SourceKey) == 0 {
		return errNoSourceKey
	}
	var err error
	// default safety settings
	if p.RegexTimeoutMs <= 0 {
		p.RegexTimeoutMs = defaultRegexTimeoutMs
	}
	switch p.Method {
	case MethodConst:
		if len(p.Match) == 0 {
			return errNoMatch
		}
	case MethodRegex:
		p.re, err = regexp2.Compile(p.Match, regexp2.RE2)
		if err != nil {
			logger.Warning(p.context.GetRuntimeContext(), selfmonitor.ProcessorInitAlarm, "init regex error", err, "regex", p.Match)
			return err
		}
		p.re.MatchTimeout = time.Duration(p.RegexTimeoutMs) * time.Millisecond
		// warn about zero-width regex which may cause performance issues
		if ok, _ := p.re.MatchString(""); ok {
			logger.Warning(p.context.GetRuntimeContext(), selfmonitor.ProcessorInitAlarm, "regex pattern is zero-width (matching empty string), may cause performance issues", "regex", p.Match)
		}
	case MethodUnquote:
	default:
		return errNoMethod
	}

	metricsRecord := p.context.GetMetricRecord()
	p.logPairMetric = selfmonitor.NewAverageMetricAndRegister(metricsRecord, selfmonitor.PluginPairsPerLogTotal)
	return nil
}

func (*ProcessorStringReplace) Description() string {
	return "regex replace processor for logtail"
}

// replaceValue applies the configured replacement and keeps the original value on error.
func (p *ProcessorStringReplace) replaceValue(val string, usesOwnedBody, fromBytes bool) string {
	var newContVal string
	var err error
	switch p.Method {
	case MethodConst:
		newContVal = strings.ReplaceAll(val, p.Match, p.ReplaceString)
	case MethodRegex:
		// directly replace with unlimited count (guarded by regex MatchTimeout)
		newContVal, err = p.re.Replace(val, p.ReplaceString, -1, -1)
	case MethodUnquote:
		switch {
		case strings.HasPrefix(val, "\"") && strings.HasSuffix(val, "\""):
			newContVal, err = strconv.Unquote(val)
		case strings.IndexByte(val, '\\') >= 0 || strings.IndexByte(val, '"') >= 0 ||
			strings.IndexByte(val, '\n') >= 0 || !utf8.ValidString(val):
			newContVal, err = strconv.Unquote("\"" + strings.ReplaceAll(val, "\"", "\\x22") + "\"")
		default:
			// Conversion of a borrowed one-byte slice can return a shared string.
			if fromBytes && (usesOwnedBody || len(val) != 1) {
				return val
			}
			return strings.Clone(val)
		}
	default:
		newContVal = val
	}
	if err != nil {
		// The logger can retain its arguments while the body field still holds the buffer.
		if usesOwnedBody {
			val = strings.Clone(val)
		}
		logger.Warning(p.context.GetRuntimeContext(), selfmonitor.ProcessorStringReplaceAlarm, "error", err,
			"method", p.Method, "source_key", p.SourceKey, "content", val)
		newContVal = val
	}
	return newContVal
}

// Process implements the Processor interface: it replaces the SourceKey
// value of each Log event (writing to DestKey when set, otherwise in place);
// Metric/Span events pass through unchanged.
func (p *ProcessorStringReplace) Process(in *models.PipelineGroupEvents, context pipeline.PipelineContext) {
	pipeline.ProcessLogEventsOnly(in, context, p.processLogEvent)
}

func (p *ProcessorStringReplace) processLogEvent(log *models.Log) {
	contents := log.GetIndices()
	var value any
	var found, owned, ordered bool
	if p.SourceKey == models.BodyKey && (p.DestKey == "" || p.DestKey == p.SourceKey) {
		value, found, owned, ordered = models.LookupOrderedLogContentForReplacement(contents, p.SourceKey)
	}
	if !ordered {
		if !contents.Contains(p.SourceKey) {
			return
		}
		value = contents.Get(p.SourceKey)
	} else if !found {
		return
	}

	body, isBytes := value.([]byte)
	usesOwnedBody := owned && isBytes && len(body) != 0
	var text string
	if usesOwnedBody {
		text = util.ZeroCopyBytesToString(body)
	} else {
		text = pipeline.GetStringValue(value)
	}
	newContVal := p.replaceValue(text, usesOwnedBody, isBytes)
	if p.DestKey != "" {
		contents.Add(p.DestKey, newContVal)
	} else {
		contents.Add(p.SourceKey, newContVal)
	}
	p.logPairMetric.Add(1)
}

func init() {
	pipeline.Processors[PluginName] = func() pipeline.Processor {
		return &ProcessorStringReplace{}
	}
}
