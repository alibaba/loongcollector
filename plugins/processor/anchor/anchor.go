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

package anchor

import (
	"errors"
	"strings"

	"github.com/alibaba/ilogtail/pkg/logger"
	"github.com/alibaba/ilogtail/pkg/models"
	"github.com/alibaba/ilogtail/pkg/pipeline"
	"github.com/alibaba/ilogtail/pkg/selfmonitor"
	"github.com/alibaba/ilogtail/pkg/util"

	"github.com/buger/jsonparser"
)

const (
	StringType    = 1
	JSONType      = 2
	StringtypeStr = "string"
	JsontypeStr   = "json"
)

// Anchor is used to locate a substring with Start and Stop specified.
// The substring will be inserted into log with FieldName and FieldType.
// ExpondJSON indicates if the substring is JSON type, if this flag is
// set, the substring will be expanded to multiple key/value pairs, and
// values of pairs will be inserted into log with key prepended FieldName
// and ExpondConnector, such as fn_key1, fn_key2.
// ExpondJSON is used to specify depth to expand, 0 means no limit.
//
// Note: Expond is a typo, but because this feature has already published,
// keep this typo for compatibility.
type Anchor struct {
	Start           string
	Stop            string
	FieldName       string
	FieldType       string
	ExpondJSON      bool
	IgnoreJSONError bool
	ExpondConnecter string
	MaxExpondDepth  int

	innerType int
}

// ProcessorAnchor is a processor plugin to process field with anchors.
// Field specified by SourceKey will be processed by all Anchors.
type ProcessorAnchor struct {
	Anchors       []Anchor
	NoKeyError    bool
	NoAnchorError bool
	SourceKey     string
	KeepSource    bool

	context       pipeline.Context
	logPairMetric selfmonitor.CounterMetric
}

// Init called for init some system resources, like socket, mutex...
func (p *ProcessorAnchor) Init(context pipeline.Context) error {
	if p.SourceKey == "" {
		return errors.New("parameter SourceKey should not be empty")
	}
	p.context = context
	for i := range p.Anchors {
		switch p.Anchors[i].FieldType {
		case StringtypeStr:
			p.Anchors[i].innerType = StringType
		case JsontypeStr:
			p.Anchors[i].innerType = JSONType
			if len(p.Anchors[i].ExpondConnecter) == 0 {
				p.Anchors[i].ExpondConnecter = "_"
			}
			// if max expond depth is 1, this is no expond
			if p.Anchors[i].MaxExpondDepth == 1 {
				p.Anchors[i].ExpondJSON = false
			} else if p.Anchors[i].MaxExpondDepth == 0 {
				p.Anchors[i].MaxExpondDepth = 100
			}
		default:
			p.Anchors[i].innerType = StringType
		}
	}

	metricsRecord := p.context.GetMetricRecord()
	p.logPairMetric = selfmonitor.NewAverageMetricAndRegister(metricsRecord, selfmonitor.PluginPairsPerLogTotal)
	return nil
}

func (*ProcessorAnchor) Description() string {
	return "anchor processor for logtail"
}

type ExpondParam struct {
	add       func(key, value string)
	preKey    string
	nowDepth  int
	maxDepth  int
	connector string
}

func (p *ExpondParam) ExpondJSONCallBack(key []byte, value []byte, dataType jsonparser.ValueType, offset int) error {
	p.nowDepth++
	if p.nowDepth == p.maxDepth || dataType != jsonparser.Object {
		if dataType == jsonparser.String {
			// unescape string
			if strValue, err := jsonparser.ParseString(value); err == nil {
				p.add(p.preKey+p.connector+(string)(key), strValue)
			} else {
				p.add(p.preKey+p.connector+(string)(key), (string)(value))
			}

		} else {
			p.add(p.preKey+p.connector+(string)(key), (string)(value))
		}
	} else {
		backKey := p.preKey
		p.preKey = p.preKey + p.connector + (string)(key)
		_ = jsonparser.ObjectEach(value, p.ExpondJSONCallBack)
		p.preKey = backKey
	}
	p.nowDepth--
	return nil
}

// applyAnchors extracts fields from anchored content.
func (p *ProcessorAnchor) applyAnchors(val string, ordered bool, add func(key, value string)) {
	for _, anchor := range p.Anchors {
		// Start is "", startIndex is 0
		startIndex := strings.Index(val, anchor.Start)
		if startIndex < 0 {
			if p.NoAnchorError {
				logger.Warning(p.context.GetRuntimeContext(), selfmonitor.AnchorFindAlarm, "anchor no start", anchor.Start, "content", util.CutString(val, 1024))
			}
			continue
		}
		startIndex += len(anchor.Start)
		stopIndex := len(val)
		if anchor.Stop != "" {
			stop := strings.Index(val[startIndex:], anchor.Stop)
			if stop < 0 {
				if p.NoAnchorError {
					logger.Warning(p.context.GetRuntimeContext(), selfmonitor.AnchorFindAlarm, "anchor no stop", anchor.Stop, "content", util.CutString(val, 1024))
				}
				continue
			}
			stopIndex = startIndex + stop
		}

		switch anchor.innerType {
		case StringType:
			add(anchor.FieldName, val[startIndex:stopIndex])
		case JSONType:
			payload := val[startIndex:stopIndex]
			var data []byte
			if ordered {
				data = util.ZeroCopyStringToBytes(payload)
			} else {
				// A custom Add can mutate the source through GetBody.
				data = []byte(payload)
			}
			var err error
			if anchor.ExpondJSON {
				param := ExpondParam{
					add:       add,
					preKey:    anchor.FieldName,
					nowDepth:  0,
					maxDepth:  anchor.MaxExpondDepth,
					connector: anchor.ExpondConnecter,
				}
				err = jsonparser.ObjectEach(data, param.ExpondJSONCallBack)
			} else {
				err = jsonparser.ObjectEach(data, func(key []byte, value []byte, dataType jsonparser.ValueType, offset int) error {
					add(anchor.FieldName+anchor.ExpondConnecter+(string)(key), (string)(value))
					return nil
				})
			}
			if err != nil && !anchor.IgnoreJSONError {
				logger.Warning(p.context.GetRuntimeContext(), selfmonitor.AnchorJSONAlarm, "process json error", err, "content", val[startIndex:stopIndex])
			}
		}
	}
}

func init() {
	pipeline.Processors["processor_anchor"] = func() pipeline.Processor {
		return &ProcessorAnchor{}
	}
}

// Process implements the Processor interface: for each Log event it applies
// every configured anchor to the SourceKey value and writes the extracted
// fields into the log contents; Metric/Span events pass through unchanged.
func (p *ProcessorAnchor) Process(in *models.PipelineGroupEvents, context pipeline.PipelineContext) {
	pipeline.ProcessLogEventsOnly(in, context, p.processLogEvent)
}

func (p *ProcessorAnchor) processLogEvent(log *models.Log) {
	contents := log.GetIndices()
	beginLen := contents.Len()
	raw, found, owned, ordered := models.LookupOrderedLogContentForReplacement(contents, p.SourceKey)
	if !ordered {
		found = contents.Contains(p.SourceKey)
		if found {
			raw = contents.Get(p.SourceKey)
		}
	}
	if found {
		var value string
		if body, ok := raw.([]byte); ok && owned && !p.KeepSource {
			value = util.ZeroCopyBytesToString(body)
		} else {
			value = pipeline.GetStringValue(raw)
		}
		if !p.KeepSource {
			contents.Delete(p.SourceKey)
		}
		models.ReserveLogContentKeys(contents, len(p.Anchors))
		p.applyAnchors(value, ordered, func(key, val string) {
			contents.Add(key, val)
		})
	} else if p.NoKeyError {
		logger.Warning(p.context.GetRuntimeContext(), selfmonitor.AnchorFindAlarm, "anchor cannot find key", p.SourceKey)
	}
	p.logPairMetric.Add(int64(contents.Len() - beginLen + 1))
}
