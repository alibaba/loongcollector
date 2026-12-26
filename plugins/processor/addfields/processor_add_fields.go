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

package addfields

import (
	"fmt"
	"unsafe"

	"github.com/alibaba/ilogtail/pkg/models"
	"github.com/alibaba/ilogtail/pkg/pipeline"
)

// ProcessorAddFields struct implement the Processor interface.
// The plugin would append the field to the input data.
type ProcessorAddFields struct {
	Fields        map[string]string // the appending fields
	IgnoreIfExist bool              // Whether to ignore when the same key exists

	context         pipeline.Context
	boxedFieldValue any
}

const pluginType = "processor_add_fields"

// Init method would be triggered before working for init some system resources,
// like socket, mutex. In this plugin, it verifies Fields must not be empty.
func (p *ProcessorAddFields) Init(context pipeline.Context) error {
	if len(p.Fields) == 0 {
		return fmt.Errorf("must specify Fields for plugin %v", pluginType)
	}
	p.context = context
	p.boxedFieldValue = nil
	if len(p.Fields) == 1 {
		for _, value := range p.Fields {
			if value != "" {
				p.boxedFieldValue = value
			}
		}
	}
	return nil
}

func (*ProcessorAddFields) Description() string {
	return "add fields processor for ilogtail"
}

// Process implements the Processor interface: it appends Fields to each
// Log event and passes Metric/Span events through unchanged.
func (p *ProcessorAddFields) Process(in *models.PipelineGroupEvents, context pipeline.PipelineContext) {
	pipeline.ProcessLogEventsOnly(in, context, p.processLogEvent)
}

func (p *ProcessorAddFields) processLogEvent(log *models.Log) {
	contents := log.GetIndices()
	boxedValue := p.boxedFieldValue
	cachedValue, hasCachedValue := boxedValue.(string)
	for k, v := range p.Fields {
		if p.IgnoreIfExist && contents.Contains(k) {
			continue
		}
		// Reuse the box only for the same byte range. The current value can
		// have a different backing buffer even when its text is unchanged.
		if hasCachedValue && len(v) == len(cachedValue) &&
			unsafe.StringData(v) == unsafe.StringData(cachedValue) { //nolint:gosec // Compare addresses of live strings without dereferencing them.
			contents.Add(k, boxedValue)
			continue
		}
		contents.Add(k, v)
	}
}

// Register the plugin to the Processors array.
func init() {
	pipeline.Processors[pluginType] = func() pipeline.Processor {
		return &ProcessorAddFields{
			Fields:        nil,
			IgnoreIfExist: false,
		}
	}
}
