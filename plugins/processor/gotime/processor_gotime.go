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

package gotime

import (
	"fmt"
	"strconv"
	"time"

	"github.com/alibaba/ilogtail/pkg/logger"
	"github.com/alibaba/ilogtail/pkg/models"
	"github.com/alibaba/ilogtail/pkg/pipeline"
	"github.com/alibaba/ilogtail/pkg/selfmonitor"
)

const (
	fixedSecondsTimestampPattern      = "seconds"
	fixedMillisecondsTimestampPattern = "milliseconds"
	fixedMicrosecondsTimestampPattern = "microseconds"
	fixedNanosecondsTimestampPattern  = "nanoseconds"
)

type ProcessorGotime struct {
	SourceKey      string `comment:"the source key prepared to be formatted"`
	SourceFormat   string `comment:"the source key formatted pattern, more details please see [here](https://golang.org/pkg/time/#Time.Format). Furthermore，there are 3 fixed pattern supported to parse timestamp, which are 'seconds','milliseconds' and 'microseconds'."`
	SourceLocation int    `comment:"the source key time zone, such beijing timezone is 8. And the parameter would be ignored when 'SourceFormat' configured with timestamp format pattern."`
	DestKey        string `comment:"the generated key name."`
	DestFormat     string `comment:"the generated key formatted pattern, more details please see [here](https://golang.org/pkg/time/#Time.Format)."`
	DestLocation   int    `comment:"the generated key time zone, such beijing timezone is 8."`
	SetTime        bool   `comment:"Whether to config the unix time of the source key to the log time. "`
	KeepSource     bool   `comment:"Whether to keep the source key in the log content after the processing."`
	NoKeyError     bool   `comment:"Whether to alarm when not found the source key to parse and format."`
	AlarmIfFail    bool   `comment:"Whether to alarm when the source key is failed to parse."`

	sourceLocation     *time.Location
	destLocation       *time.Location
	context            pipeline.Context
	timestampFormat    bool
	timestampParseFunc func(timestamp int64) time.Time
}

const (
	pluginType      = "processor_gotime"
	machineTimeZone = -100
)

// Init called for init some system resources, like socket, mutex...
func (p *ProcessorGotime) Init(context pipeline.Context) error {
	if p.SourceKey == "" {
		return fmt.Errorf("must specify SourceKey for plugin %v", pluginType)
	}
	if p.SourceFormat == "" {
		return fmt.Errorf("must specify SourceFormat for plugin %v", pluginType)
	}
	if p.DestKey == "" {
		return fmt.Errorf("must specify DestKey for plugin %v", pluginType)
	}
	if p.DestFormat == "" {
		return fmt.Errorf("must specify DestFormat for plugin %v", pluginType)
	}
	p.sourceLocation = time.Local
	if p.SourceLocation != machineTimeZone {
		p.sourceLocation = time.FixedZone("SpecifiedTimezone", p.SourceLocation*60*60)
	}
	p.destLocation = time.Local
	if p.DestLocation != machineTimeZone {
		p.destLocation = time.FixedZone("SpecifiedTimezone", p.DestLocation*60*60)
	}

	switch p.SourceFormat {
	case fixedSecondsTimestampPattern:
		p.timestampParseFunc = func(timestamp int64) time.Time {
			return time.Unix(timestamp, 0)
		}
		p.timestampFormat = true
	case fixedMicrosecondsTimestampPattern:
		p.timestampParseFunc = func(timestamp int64) time.Time {
			return time.Unix(timestamp/1e6, (timestamp%1e6)*1e3)
		}
		p.timestampFormat = true
	case fixedMillisecondsTimestampPattern:
		p.timestampParseFunc = func(timestamp int64) time.Time {
			return time.Unix(timestamp/1e3, (timestamp%1e3)*1e6)
		}
		p.timestampFormat = true
	case fixedNanosecondsTimestampPattern:
		p.timestampParseFunc = func(timestamp int64) time.Time {
			return time.Unix(0, timestamp)
		}
		p.timestampFormat = true
	}
	p.context = context
	return nil
}

func (*ProcessorGotime) Description() string {
	return "the time format processor to parse time field with golang format pattern. More details please see [here](https://golang.org/pkg/time/#Time.Format)"
}

func init() {
	pipeline.Processors[pluginType] = func() pipeline.Processor {
		return &ProcessorGotime{
			SourceKey:      "",
			SourceFormat:   "",
			SourceLocation: machineTimeZone,
			DestKey:        "",
			DestFormat:     "",
			DestLocation:   machineTimeZone,
			SetTime:        true,
			KeepSource:     true,
			NoKeyError:     true,
			AlarmIfFail:    true,
		}
	}
}

// Process implements the Processor interface: it parses the SourceKey value
// of each Log event and writes the reformatted value into DestKey (optionally
// setting the log timestamp); Metric/Span events pass through unchanged.
func (p *ProcessorGotime) Process(in *models.PipelineGroupEvents, context pipeline.PipelineContext) {
	var last formattedTime
	pipeline.ProcessLogEventsOnly(in, context, func(log *models.Log) {
		p.processLogEvent(log, &last)
	})
}

// formattedTime remembers the preceding parse and format within one Process
// call. Input and output bytes are kept private to that call.
type formattedTime struct {
	source          [20]byte // A signed 64-bit decimal timestamp fits here.
	sourceLength    int
	parsedTimestamp int64

	timestamp time.Time
	location  *time.Location
	layout    string
	buffer    []byte
	valid     bool
}

func (last *formattedTime) parseTimestamp(value string) (int64, error) {
	if last.sourceLength > 0 && value == string(last.source[:last.sourceLength]) {
		return last.parsedTimestamp, nil
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err == nil && len(value) <= len(last.source) {
		// Input bytes can be exposed and changed by a later processor.
		last.sourceLength = copy(last.source[:], value)
		last.parsedTimestamp = parsed
	}
	return parsed, err
}

func (last *formattedTime) format(timestamp time.Time, location *time.Location, layout string) string {
	if last.timestamp != timestamp {
		last.timestamp = timestamp
		last.valid = false
		return timestamp.In(location).Format(layout)
	}
	if !last.valid || last.location != location || last.layout != layout {
		last.location = location
		last.layout = layout
		if last.buffer == nil {
			last.buffer = make([]byte, 0, 64)
		}
		last.buffer = timestamp.In(location).AppendFormat(last.buffer[:0], layout)
		last.valid = true
	}
	// Log.GetBody can expose a string field as writable bytes after a rename.
	// Allocate a string for every log so it never aliases the cache or another log.
	return string(last.buffer)
}

func (p *ProcessorGotime) processLogEvent(log *models.Log, last *formattedTime) {
	contents := log.GetIndices()
	raw, found, _, ordered := models.LookupOrderedLogContentForReplacement(contents, p.SourceKey)
	if !ordered {
		found = contents.Contains(p.SourceKey)
		if found {
			raw = contents.Get(p.SourceKey)
		}
	}
	if !found {
		if p.NoKeyError {
			logger.Warningf(p.context.GetRuntimeContext(), selfmonitor.GotimeFindAlarm, "cannot find key %v", p.SourceKey)
		}
		return
	}

	value := pipeline.GetStringValue(raw)
	var parsedTime time.Time
	if p.timestampFormat {
		i, err := last.parseTimestamp(value)
		if err != nil && p.AlarmIfFail {
			logger.Warningf(p.context.GetRuntimeContext(), selfmonitor.GotimeParseAlarm, "ParseInt(%v, %v) failed: %v",
				p.SourceFormat, value, err)
			return
		}
		parsedTime = p.timestampParseFunc(i)
	} else {
		parsedStringTime, err := time.ParseInLocation(p.SourceFormat, value, p.sourceLocation)
		if err != nil && p.AlarmIfFail {
			logger.Warningf(p.context.GetRuntimeContext(), selfmonitor.GotimeParseAlarm, "ParseInLocation(%v, %v, %v) failed: %v",
				p.SourceFormat, value, p.sourceLocation, err)
			return
		}
		parsedTime = parsedStringTime
	}
	if p.SetTime {
		// Event timestamps use nanoseconds.
		if p.context.GetPipelineScopeConfig().EnableTimestampNanosecond {
			log.Timestamp = uint64(parsedTime.Unix())*uint64(time.Second) + uint64(parsedTime.Nanosecond())
		} else {
			log.Timestamp = uint64(parsedTime.Unix()) * uint64(time.Second)
		}
	}
	if !p.KeepSource {
		if ordered && p.DestKey != "" {
			formatted := last.format(parsedTime, p.destLocation, p.DestFormat)
			models.ReplaceLogContent(contents, p.SourceKey, p.DestKey, formatted)
			return
		}
		contents.Delete(p.SourceKey)
	}
	if p.DestKey != "" {
		contents.Add(p.DestKey, last.format(parsedTime, p.destLocation, p.DestFormat))
	}
}
