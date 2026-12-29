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
	"bufio"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/dlclark/regexp2"

	"github.com/alibaba/ilogtail/pkg/logger"
	"github.com/alibaba/ilogtail/pkg/models"
	"github.com/alibaba/ilogtail/pkg/pipeline"
	"github.com/alibaba/ilogtail/pkg/selfmonitor"
	"github.com/alibaba/ilogtail/pkg/util"
)

const (
	pluginType = "processor_grok"

	defaultRegexTimeoutMs = 100
)

type ProcessorGrok struct {
	CustomPatternDir    []string          // The paths of the folders where the custom GROK patterns are located. Processor_grok will read all the files in the folder. Doesn't support hot reload
	CustomPatterns      map[string]string // Custom GROK patterns, key is pattern's name and value is grok expression
	SourceKey           string            // Target field, default is "content"
	Match               []string          // Grok expressions to match logs
	TimeoutMilliSeconds int64             // Maximum attempt time in milliseconds to parse grok expressions for a single log, set to 0 to disable timeout, default is 100
	IgnoreParseFailure  bool              // Whether to keep the original field after parsing failure，default is true. Configured to false to discard the log when parsing fails.
	KeepSource          bool              // Whether to keep the original field after parsing success, default is true
	NoKeyError          bool              // Whether to report an error if there is no matching original field, default is false
	NoMatchError        bool              // Whether to report an error if all expressions in Match do not match, default is false
	TimeoutError        bool              // Whether to report an error if the match timeout, default is false

	context           pipeline.Context
	originalPatterns  map[string]string   // The initial form of all imported grok patterns, e.g. {"SYSLOGPROG":`%{PROG:program}(?:\[%{POSINT:pid:int}\])?`},
	processedPatterns map[string]string   // The parsed grok patterns in regular expression, e.g. {"SYSLOGPROG":{`(?P<program>[\x21-\x5a\x5c\x5e-\x7e]+)(?:\[(?P<pid>\b(?:[1-9][0-9]*)\b)\])?`,{"pid":"int"}}
	compiledPatterns  []*regexp2.Regexp   // The compiled regexp object of the patterns in Match
	asciiPatterns     []*asciiGrokPattern // Equivalent anchored patterns indexed by compiledPatterns
	aliases           map[string]string   // Correspondence between alias and original name, e.g. {"pid":"POSINT", "program":"PROG"}
}

// Init called for init some system resources, like socket, mutex...
func (p *ProcessorGrok) Init(context pipeline.Context) error {
	p.context = context
	p.originalPatterns = map[string]string{}

	var err error

	p.addPatternsFromMap(defaultPatterns)

	if len(p.CustomPatternDir) > 0 {
		for _, path := range p.CustomPatternDir {
			err = p.addPatternsFromPath(path)
			if err != nil {
				logger.Warning(p.context.GetRuntimeContext(), selfmonitor.ProcessorInitAlarm, "init grok's custom pattern in dir error", err)
				return err
			}
		}
	}

	if len(p.CustomPatterns) > 0 {
		p.addPatternsFromMap(p.CustomPatterns)
	}

	err = p.buildPatterns()
	if err != nil {
		logger.Warning(p.context.GetRuntimeContext(), selfmonitor.ProcessorInitAlarm, "build grok's pattern error", err)
		return err
	}

	// defaults
	if p.TimeoutMilliSeconds <= 0 {
		p.TimeoutMilliSeconds = defaultRegexTimeoutMs
	}

	err = p.compileMatchs()
	if err != nil {
		logger.Warning(p.context.GetRuntimeContext(), selfmonitor.ProcessorInitAlarm, "compile grok's matches error", err)
		return err
	}

	return nil
}

func (*ProcessorGrok) Description() string {
	return "grok processor for logtail"
}

// matchGrok matches the input against the compiled patterns and returns the named captures.
func (p *ProcessorGrok) matchGrok(val string) ([]string, []string, MatchResult) {
	return p.matchGrokWithCaptures(val, nil)
}

func (p *ProcessorGrok) matchGrokWithCaptures(val string, captureBuffer []string) ([]string, []string, MatchResult) {
	deadline := time.Now().Add(time.Duration(p.TimeoutMilliSeconds) * time.Millisecond)

	asciiChecked, asciiInput := false, false
	for i, gr := range p.compiledPatterns {
		if time.Now().After(deadline) {
			return nil, nil, matchTimeOut
		}
		if (!asciiChecked || asciiInput) && len(val) <= maxGrokASCIIBytes && i < len(p.asciiPatterns) &&
			p.TimeoutMilliSeconds == defaultRegexTimeoutMs && gr.MatchTimeout == defaultRegexTimeoutMs*time.Millisecond {
			if fast := p.asciiPatterns[i]; fast != nil && fast.source == gr.String() {
				captures, result := fast.match(val, deadline, captureBuffer)
				if result == matchSuccess {
					return fast.names, captures, result
				}
				if result == matchTimeOut {
					return nil, nil, result
				}
				// A scanner match has already checked every byte. A failure
				// still needs regexp2 for Unicode and line boundaries.
				if !asciiChecked {
					asciiChecked, asciiInput = true, isBoundedGrokASCII(val)
				}
				if asciiInput {
					continue
				}
			}
		}
		m, err := gr.FindStringMatch(val)
		if err != nil {
			return nil, nil, matchTimeOut
		}

		names := []string{}
		captures := []string{}
		for m != nil {
			if time.Now().After(deadline) {
				return nil, nil, matchTimeOut
			}
			gps := m.Groups()
			for i := range gps {
				group := &gps[i]
				if _, parseErr := strconv.ParseInt(group.Name, 10, 32); parseErr == nil {
					continue
				}
				capture := group.String()
				if capture != "" {
					names = append(names, p.nameToAlias(group.Name))
					captures = append(captures, capture)
				}
			}
			m, err = gr.FindNextMatch(m)
			if err != nil {
				return nil, nil, matchTimeOut
			}
		}

		if len(captures) > 0 {
			return names, captures, matchSuccess
		}
	}
	return nil, nil, matchFail
}

// Add patterns from path to processor_grok
func (p *ProcessorGrok) addPatternsFromPath(path string) error {
	if fi, err := os.Stat(path); err == nil {
		if fi.IsDir() {
			path += "/*"
		}
	} else {
		return errors.New("invalid path :" + path)
	}

	files, _ := filepath.Glob(path)

	var filePatterns = map[string]string{}
	for _, fileName := range files {
		file, err := os.Open(filepath.Clean(fileName))
		if err != nil {
			return errors.New("Cannot open file " + fileName + ", reason:" + err.Error())
		}

		scanner := bufio.NewScanner(bufio.NewReader(file))

		for scanner.Scan() {
			l := scanner.Text()
			if len(l) > 0 && l[0] != '"' {
				names := strings.SplitN(l, " ", 2)
				filePatterns[names[0]] = names[1]
			}
		}

		_ = file.Close()
	}
	p.addPatternsFromMap(filePatterns)
	return nil
}

// Add patterns from map to processor_grok
func (p *ProcessorGrok) addPatternsFromMap(m map[string]string) {
	for name, pattern := range m {
		p.originalPatterns[name] = pattern
	}
}

// trans original patterns to processed patterns
func (p *ProcessorGrok) buildPatterns() error {
	p.processedPatterns = map[string]string{}
	p.aliases = map[string]string{}
	patternGraph := graph{}

	for k, v := range p.originalPatterns {
		keys := []string{}
		for _, key := range normal.FindAllStringSubmatch(v, -1) {
			if !valid.MatchString(key[1]) {
				return errors.New("invalid pattern " + key[1])
			}
			names := strings.Split(key[1], ":")
			syntax := names[0]
			if p.processedPatterns[syntax] == "" {
				if _, ok := p.originalPatterns[syntax]; !ok {
					return errors.New("no pattern found for " + syntax)
				}
			}
			keys = append(keys, syntax)
		}
		patternGraph[k] = keys
	}

	order, cyclic := sortGraph(patternGraph)
	if cyclic != nil {
		cyc := ""
		for _, v := range cyclic {
			cyc += v + " "
		}
		return errors.New("cannot build patterns because cyclic exist" + cyc)
	}

	for _, key := range reverseList(order) {
		dnPattern, err := p.denormalizePattern(p.originalPatterns[key])
		if err != nil {
			return errors.New("cannot add pattern " + key + ": " + err.Error())
		}
		p.processedPatterns[key] = dnPattern
	}
	return nil
}

// trans a pattern to regex expression
func (p *ProcessorGrok) denormalizePattern(pattern string) (string, error) {
	for _, values := range normal.FindAllStringSubmatch(pattern, -1) {
		if !valid.MatchString(values[1]) {
			return "", errors.New("invalid pattern " + values[1])
		}
		names := strings.Split(values[1], ":")

		syntax, alias := names[0], names[0]
		if len(names) > 1 {
			alias = p.aliasizePatternName(names[1])
		}

		storedPattern, ok := p.processedPatterns[syntax]
		if !ok {
			return "", errors.New("no pattern found for " + syntax)
		}

		var buffer bytes.Buffer
		if len(names) > 1 {
			buffer.WriteString("(?P<")
			buffer.WriteString(alias)
			buffer.WriteString(">")
			buffer.WriteString(storedPattern)
			buffer.WriteString(")")
		} else {
			buffer.WriteString("(")
			buffer.WriteString(storedPattern)
			buffer.WriteString(")")
		}

		pattern = strings.ReplaceAll(pattern, values[0], buffer.String())
	}

	return pattern, nil
}

// create alias for pattern's name, because regexg capture group name cannot contain punctuation marks except '_'
func (p *ProcessorGrok) aliasizePatternName(name string) string {
	alias := symbolic.ReplaceAllString(name, "_")
	p.aliases[alias] = name
	return alias
}

// get alias
func (p *ProcessorGrok) nameToAlias(name string) string {
	alias, ok := p.aliases[name]
	if ok {
		return alias
	}
	return name
}

// compile all patterns in match
func (p *ProcessorGrok) compileMatchs() error {
	p.compiledPatterns = []*regexp2.Regexp{}
	p.asciiPatterns = nil
	for _, pattern := range p.Match {
		newPattern, err := p.denormalizePattern(pattern)
		if err != nil {
			return err
		}

		compiledRegex, err := regexp2.Compile(newPattern, regexp2.RE2)
		if err != nil {
			return err
		}

		// warn about zero-width patterns which can cause infinite matches
		if ok, _ := compiledRegex.MatchString(""); ok {
			logger.Warning(p.context.GetRuntimeContext(), selfmonitor.ProcessorInitAlarm, "grok match pattern is zero-width (matching empty string), may cause performance issues", "pattern", newPattern)
		}

		gr := compiledRegex
		gr.MatchTimeout = time.Millisecond * time.Duration(p.TimeoutMilliSeconds)

		p.compiledPatterns = append(p.compiledPatterns, gr)
		var fast *asciiGrokPattern
		if p.TimeoutMilliSeconds == defaultRegexTimeoutMs {
			fast = compileASCIIGrok(gr)
		}
		p.asciiPatterns = append(p.asciiPatterns, fast)
	}
	// Later expressions can update an alias that earlier expressions use.
	for _, fast := range p.asciiPatterns {
		if fast != nil {
			for i, name := range fast.names {
				fast.names[i] = p.nameToAlias(name)
			}
		}
	}
	return nil
}

func init() {
	pipeline.Processors[pluginType] = func() pipeline.Processor {
		return &ProcessorGrok{
			CustomPatternDir:    []string{},
			CustomPatterns:      map[string]string{},
			SourceKey:           "content",
			Match:               []string{},
			TimeoutMilliSeconds: 0,
			IgnoreParseFailure:  true,
			KeepSource:          true,
			NoKeyError:          false,
			NoMatchError:        true,
			TimeoutError:        true,
		}
	}
}

var (
	valid    = regexp.MustCompile(`^\w+([-.]\w+)*(:([-.\w]+)(:(string|float|int))?)?$`)
	normal   = regexp.MustCompile(`%{([\w-.]+(?::[\w-.]+(?::[\w-.]+)?)?)}`)
	symbolic = regexp.MustCompile(`\W`)
)

type MatchResult int64

const (
	matchSuccess MatchResult = iota
	matchFail
	matchTimeOut
)

type graph map[string][]string

func reverseList(s []string) (r []string) {
	for _, i := range s {
		defer func() { r = append(r, i) }() // Go 1.22 开始支持在 for 循环中直接安全捕获循环变量（通过 range 变量隐式拷贝），不需要再拷贝。
	}
	return
}

// topological sorting
func sortGraph(g graph) ([]string, []string) {
	order := make([]string, len(g))
	cyclic := make([]string, len(g))
	temp := map[string]bool{}
	perm := map[string]bool{}
	var cycleFound bool
	var cycleStart string

	var visit func(string)
	index := len(order)
	visit = func(node string) {
		switch {
		case temp[node]:
			cycleFound = true
			cycleStart = node
			return
		case perm[node]:
			return
		}
		temp[node] = true
		for _, m := range g[node] {
			visit(m)
			if cycleFound {
				if cycleStart > "" {
					cyclic = append(cyclic, node)
					if node == cycleStart {
						cycleStart = ""
					}
				}
				return
			}
		}
		delete(temp, node)
		perm[node] = true
		index--
		order[index] = node
	}
	for node := range g {
		if perm[node] {
			continue
		}
		visit(node)
		if cycleFound {
			return nil, cyclic
		}
	}
	return order, nil
}

// Process extracts named Grok captures from logs. Other event types pass through.
func (p *ProcessorGrok) Process(in *models.PipelineGroupEvents, context pipeline.PipelineContext) {
	pipeline.ProcessLogEventsOnly(in, context, p.processLogEvent)
}

func (p *ProcessorGrok) processLogEvent(log *models.Log) {
	contents := log.GetIndices()

	// Parse the field named by SourceKey, or every field when SourceKey is
	// not configured. Snapshot the keys first so we do not mutate the map while
	// iterating it.
	var keys []string
	if len(p.SourceKey) == 0 {
		for key := range contents.Iterator() {
			keys = append(keys, key)
		}
	} else if contents.Contains(p.SourceKey) {
		keys = append(keys, p.SourceKey)
	}

	findKey := false
	for _, key := range keys {
		findKey = true
		raw, _, owned, ordered := models.LookupOrderedLogContentForReplacement(contents, key)
		if !ordered {
			raw = contents.Get(key)
		}
		body, byteBacked := raw.([]byte)
		borrowed := owned && byteBacked
		var val string
		if borrowed {
			// The matcher reads the body synchronously and owns its captures.
			val = util.ZeroCopyBytesToString(body)
		} else {
			val = pipeline.GetStringValue(raw)
		}
		var captureBuffer [8]string
		names, captures, parseResult := p.matchGrokWithCaptures(val, captureBuffer[:0])

		// no match error
		if parseResult == matchFail && p.NoMatchError {
			if borrowed {
				val = string(body)
			}
			logger.Warning(p.context.GetRuntimeContext(), selfmonitor.GrokFindAlarm, "error", "all match fail",
				"source_key", p.SourceKey, "content", val)
		}

		// time out error
		if parseResult == matchTimeOut && p.TimeoutError {
			if borrowed {
				val = string(body)
			}
			logger.Warning(p.context.GetRuntimeContext(), selfmonitor.GrokFindAlarm, "error", "match time out",
				"source_key", p.SourceKey, "content", val)
		}

		sourceOverwritten := false
		if parseResult == matchSuccess {
			for i := 0; i < len(captures); i++ {
				contents.Add(names[i], captures[i])
				if names[i] == key {
					sourceOverwritten = true
				}
			}
		}

		// keep source
		if ((parseResult == matchSuccess && !p.KeepSource) || (parseResult != matchSuccess && !p.IgnoreParseFailure)) && !sourceOverwritten {
			contents.Delete(key)
		}
	}

	// no key err
	if !findKey && p.NoKeyError {
		logger.Warning(p.context.GetRuntimeContext(), selfmonitor.GrokFindAlarm, "error", "anchor cannot find key",
			"source_key", p.SourceKey)
	}
}
