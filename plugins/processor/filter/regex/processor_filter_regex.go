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

package regex

import (
	"regexp"

	"github.com/alibaba/ilogtail/pkg/logger"
	"github.com/alibaba/ilogtail/pkg/models"
	"github.com/alibaba/ilogtail/pkg/pipeline"
	"github.com/alibaba/ilogtail/pkg/selfmonitor"
	"github.com/alibaba/ilogtail/plugins/processor/internal/asciiregex"
)

const pluginType = "processor_filter_regex"

// ProcessorRegexFilter is a processor plugin to filter log according to the value of field.
// Include/Exclude are maps from string to string, key is used to search field in log, value
// is a regex to match the value of searched field.
// A log will be reserved only when its fields match all rules in Include and do not match
// any rule in Exclude.
type ProcessorRegexFilter struct {
	Include map[string]string
	Exclude map[string]string

	includeRegex map[string]fieldRegex
	excludeRegex map[string]fieldRegex
	filterMetric selfmonitor.CounterMetric
	context      pipeline.Context
}

// Init called for init some system resources, like socket, mutex...
func (p *ProcessorRegexFilter) Init(context pipeline.Context) error {
	p.context = context
	if p.Include != nil {
		p.includeRegex = make(map[string]fieldRegex)
		for key, val := range p.Include {
			reg, err := regexp.Compile(val)
			if err != nil {
				logger.Warning(p.context.GetRuntimeContext(), selfmonitor.FilterInitAlarm, "init include filter error, key", key, "regex", val, "error", err)
				return err
			}
			p.includeRegex[key] = fieldRegex{reg: reg, ascii: asciiregex.Compile(val)}
		}
	}
	if p.Exclude != nil {
		p.excludeRegex = make(map[string]fieldRegex)
		for key, val := range p.Exclude {
			reg, err := regexp.Compile(val)
			if err != nil {
				logger.Warning(p.context.GetRuntimeContext(), selfmonitor.FilterInitAlarm, "init exclude filter error, key", key, "regex", val, "error", err)
				return err
			}
			p.excludeRegex[key] = fieldRegex{reg: reg, ascii: asciiregex.Compile(val)}
		}
	}
	metricsRecord := p.context.GetMetricRecord()
	p.filterMetric = selfmonitor.NewCounterMetricAndRegister(metricsRecord, selfmonitor.MetricPluginDiscardedEventsTotal)
	return nil
}

func (*ProcessorRegexFilter) Description() string {
	return "regex filter for logtail"
}

func init() {
	pipeline.Processors[pluginType] = func() pipeline.Processor {
		return &ProcessorRegexFilter{}
	}
}

// isLogMatch tests the log field values against the configured patterns.
func (p *ProcessorRegexFilter) isLogMatch(log *models.Log) bool {
	if p.includeRegex == nil && p.excludeRegex == nil {
		return true
	}
	contents := log.GetIndices()
	// The old Iterator path released ownership even if the rules never read
	// the body. It also defines how custom contents expose their fields.
	body, hasBody, _, ordered := models.LookupOrderedLogContentForReplacement(contents, models.BodyKey)
	if !ordered {
		return p.matchWithIterator(contents)
	}
	lookup := func(key string) (any, bool) {
		if key == models.BodyKey {
			return body, hasBody
		}
		value, found, _, _ := models.LookupOrderedLogContentForReplacement(contents, key)
		return value, found
	}

	included := true
	for key, reg := range p.includeRegex {
		value, found := lookup(key)
		if !regularFilterValue(value) {
			return p.matchWithIterator(contents)
		}
		if !found || (included && !reg.match(value)) {
			included = false
		}
	}
	if !included {
		return false
	}

	excluded := false
	for key, reg := range p.excludeRegex {
		value, found := lookup(key)
		if !regularFilterValue(value) {
			return p.matchWithIterator(contents)
		}
		if found && !excluded && reg.match(value) {
			excluded = true
		}
	}
	return !excluded
}

// Other value types can invoke user formatting code. Preserve the original
// iterator order and matching short circuits for those values.
func regularFilterValue(value any) bool {
	switch value.(type) {
	case string, []byte, nil:
		return true
	default:
		return false
	}
}

func (p *ProcessorRegexFilter) matchWithIterator(contents models.LogContents) bool {
	if p.includeRegex != nil {
		includeCount := 0
		for key, value := range contents.Iterator() {
			if reg, ok := p.includeRegex[key]; ok {
				if reg.reg.MatchString(pipeline.GetStringValue(value)) {
					includeCount++
				} else {
					// not match
					return false
				}
			}
		}
		// not match all
		if includeCount < len(p.includeRegex) {
			return false
		}
	}

	if p.excludeRegex != nil {
		for key, value := range contents.Iterator() {
			if reg, ok := p.excludeRegex[key]; ok {
				if reg.reg.MatchString(pipeline.GetStringValue(value)) {
					// if match, return false
					return false
				}
			}
		}
	}

	return true
}

type fieldRegex struct {
	reg   *regexp.Regexp
	ascii asciiregex.Pattern
}

func (r fieldRegex) match(value any) bool {
	if body, ok := value.([]byte); ok {
		if r.ascii != nil {
			return asciiregex.Match(r.ascii, body)
		}
		return r.reg.Match(body)
	}
	text := pipeline.GetStringValue(value)
	if r.ascii != nil {
		return asciiregex.Match(r.ascii, text)
	}
	return r.reg.MatchString(text)
}

// Process filters logs by field value and passes other events through in order.
func (p *ProcessorRegexFilter) Process(in *models.PipelineGroupEvents, context pipeline.PipelineContext) {
	if in == nil {
		return
	}
	survivors := make([]models.PipelineEvent, 0, len(in.Events))
	for _, event := range in.Events {
		if event.GetType() == models.EventTypeLogging {
			if p.isLogMatch(event.(*models.Log)) {
				survivors = append(survivors, event)
			} else {
				p.filterMetric.Add(1)
			}
			continue
		}
		// Metric/Span/other events are never dropped.
		survivors = append(survivors, event)
	}
	context.Collector().Collect(in.Group, survivors...)
}
