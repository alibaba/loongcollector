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

package json

import (
	"bytes"
	"fmt"
	"strconv"

	"github.com/buger/jsonparser"

	"github.com/alibaba/ilogtail/pkg/logger"
	"github.com/alibaba/ilogtail/pkg/models"
	"github.com/alibaba/ilogtail/pkg/pipeline"
	"github.com/alibaba/ilogtail/pkg/selfmonitor"
	"github.com/alibaba/ilogtail/pkg/util"
)

type ProcessorJSON struct {
	SourceKey              string
	NoKeyError             bool
	ExpandDepth            int    // 0是不限制，1是当前层
	ExpandConnector        string // 展开时的连接符，可以为空，默认为_
	Prefix                 string // 默认为空，json解析出Key附加的前缀
	KeepSource             bool   // 是否保留源字段
	KeepSourceIfParseError bool
	UseSourceKeyAsPrefix   bool // Should SourceKey be used as prefix for all extracted keys.
	IgnoreFirstConnector   bool // 是否忽略第一个Connector
	ExpandArray            bool // 是否展开数组类型

	context pipeline.Context
}

const pluginType = "processor_json"

// Init called for init some system resources, like socket, mutex...
func (p *ProcessorJSON) Init(context pipeline.Context) error {
	if p.SourceKey == "" {
		return fmt.Errorf("must specify SourceKey for plugin %v", pluginType)
	}
	p.context = context
	return nil
}

func (*ProcessorJSON) Description() string {
	return "json processor for logtail"
}

func (p *ProcessorJSON) shouldKeepSource(err error) bool {
	return p.KeepSource || (p.KeepSourceIfParseError && err != nil)
}

func init() {
	pipeline.Processors[pluginType] = func() pipeline.Processor {
		return &ProcessorJSON{
			SourceKey:              "",
			NoKeyError:             true,
			ExpandDepth:            0,
			ExpandConnector:        "_",
			Prefix:                 "",
			KeepSource:             true,
			KeepSourceIfParseError: true,
			UseSourceKeyAsPrefix:   false,
			ExpandArray:            false,
		}
	}
}

type ExpandParam struct {
	sourceKey              string
	contents               models.LogContents
	preKey                 string
	nowDepth               int
	maxDepth               int
	connector              string
	prefix                 string
	ignoreFirstConnector   bool
	isSourceKeyOverwritten bool
	expandArray            bool

	minReuseLength int
	pendingKey     string
	pendingValue   []byte
	rootKeys       *fieldKeyCache
}

// fieldKeyCache keeps a small set of immutable field names within a group.
type fieldKeyCache [16]string

func (keys *fieldKeyCache) get(key []byte) string {
	if len(key) == 0 || len(key) > 32 {
		return string(key)
	}
	slot := (int(key[0]) + int(key[len(key)-1]) + len(key)) % len(keys)
	if existing := keys[slot]; existing == string(key) {
		return existing
	}
	name := string(key)
	keys[slot] = name
	return name
}

func (p *ExpandParam) getConnector(depth int) string {
	if depth == 1 && p.ignoreFirstConnector {
		return ""
	}
	return p.connector
}

func (p *ExpandParam) ExpandJSONCallBack(key []byte, value []byte, dataType jsonparser.ValueType, _ int) error {
	p.nowDepth++
	var fullKey string
	if p.rootKeys != nil && p.nowDepth == 1 {
		fullKey = p.rootKeys.get(key)
	} else {
		fullKey = p.preKey + p.getConnector(p.nowDepth) + string(key)
	}

	switch dataType {
	case jsonparser.Object:
		p.flattenObject(fullKey, value)
	case jsonparser.Array:
		p.flattenArray(fullKey, value)
	default:
		p.flattenValue(fullKey, value)
	}

	p.nowDepth--
	return nil
}

func (p *ExpandParam) flattenObject(key string, value []byte) {
	if p.nowDepth == p.maxDepth {
		p.appendRawContent(key, value)
		return
	}

	backKey := p.preKey
	p.preKey = key
	_ = jsonparser.ObjectEach(value, p.ExpandJSONCallBack)
	p.preKey = backKey
}

func (p *ExpandParam) flattenArray(key string, value []byte) {
	if !p.expandArray || p.nowDepth == p.maxDepth {
		p.appendRawContent(key, value)
		return
	}

	index := 0
	_, _ = jsonparser.ArrayEach(value, func(val []byte, dataType jsonparser.ValueType, _ int, _ error) {
		indexedKey := key + "[" + strconv.Itoa(index) + "]"
		if dataType == jsonparser.Object {
			p.flattenObject(indexedKey, val)
		} else {
			p.flattenValue(indexedKey, val)
		}
		index++
	})
}

func (p *ExpandParam) flattenValue(key string, value []byte) {
	if bytes.IndexByte(value, '\\') >= 0 {
		if unescaped, err := parseEscapedString(value); err == nil {
			p.appendNewContent(key, unescaped)
			return
		}
	}
	p.appendRawContent(key, value)
}

func parseEscapedString(value []byte) (string, error) {
	const stackSize = 256
	// jsonparser.ParseString already uses stack storage up to 64 bytes.
	if len(value) <= 64 || len(value) > stackSize {
		return jsonparser.ParseString(value)
	}
	var scratch [stackSize]byte
	unescaped, err := jsonparser.Unescape(value, scratch[:])
	if err != nil {
		return "", jsonparser.MalformedValueError
	}
	return string(unescaped), nil
}

func (p *ExpandParam) appendRawContent(key string, value []byte) {
	p.flushPending(false)
	if p.minReuseLength > 0 && len(value) >= p.minReuseLength {
		// Only the final output can borrow its bytes. A later output flushes
		// this field in order before the parser knows whether to keep its source.
		p.pendingKey, p.pendingValue = key, value
		return
	}
	p.addContent(key, string(value))
}

func (p *ExpandParam) flushPending(reuse bool) {
	if value := p.pendingValue; value != nil {
		p.pendingValue = nil
		if reuse {
			p.addContent(p.pendingKey, util.ZeroCopyBytesToString(value))
		} else {
			p.addContent(p.pendingKey, string(value))
		}
		p.pendingKey = ""
	}
}

func (p *ExpandParam) appendNewContent(key string, value string) {
	p.flushPending(false)
	p.addContent(key, value)
}

func (p *ExpandParam) addContent(key string, value string) {
	if len(p.prefix) > 0 {
		key = p.prefix + key
	}
	p.contents.Add(key, value)
	if key == p.sourceKey {
		p.isSourceKeyOverwritten = true
	}
}

func (p *ProcessorJSON) Process(in *models.PipelineGroupEvents, context pipeline.PipelineContext) {
	var cache fieldKeyCache
	var keys *fieldKeyCache
	if len(in.Events) > 1 {
		keys = &cache
	}
	for _, event := range in.Events {
		p.processEventWithKeys(event, keys)
	}
	context.Collector().Collect(in.Group, in.Events...)
}

func (p *ProcessorJSON) processEventWithKeys(event models.PipelineEvent, keys *fieldKeyCache) {
	if event.GetType() != models.EventTypeLogging {
		return
	}
	contents := event.(*models.Log).GetIndices()
	objectVal, found, owned, ordered := models.LookupOrderedLogContentForReplacement(contents, p.SourceKey)
	if !ordered {
		found = contents.Contains(p.SourceKey)
		if found {
			objectVal = contents.Get(p.SourceKey)
		}
	}
	if !found {
		if p.NoKeyError {
			logger.Warningf(p.context.GetRuntimeContext(), selfmonitor.ProcessorJSONFindAlarm, "cannot find key %v", p.SourceKey)
		}
		return
	}
	bytesVal, ok := objectVal.([]byte)
	if !ok {
		var stringVal string
		stringVal, ok = objectVal.(string)
		bytesVal = util.ZeroCopyStringToBytes(stringVal)
	}
	if !ok {
		logger.Warningf(p.context.GetRuntimeContext(), selfmonitor.ProcessorJSONFindAlarm, "key %v is not string", p.SourceKey)
		return
	}
	param := ExpandParam{
		sourceKey:            p.SourceKey,
		contents:             contents,
		nowDepth:             0,
		maxDepth:             p.ExpandDepth,
		connector:            p.ExpandConnector,
		prefix:               p.Prefix,
		ignoreFirstConnector: p.IgnoreFirstConnector,
		expandArray:          p.ExpandArray,
	}
	if p.UseSourceKeyAsPrefix {
		param.preKey = p.SourceKey
	}
	if ordered && param.preKey == "" && param.prefix == "" && param.getConnector(1) == "" {
		param.rootKeys = keys
	}
	if owned && !p.KeepSource {
		// Avoid retaining a large source for an output that only uses a small part.
		param.minReuseLength = len(bytesVal) - len(bytesVal)/4
	}
	err := jsonparser.ObjectEach(bytesVal, param.ExpandJSONCallBack)
	keepSource := p.shouldKeepSource(err)
	// A parse alarm runs before deletion and may expose the original body.
	param.flushPending(!keepSource && err == nil)
	if err != nil {
		logger.Warningf(p.context.GetRuntimeContext(), selfmonitor.ProcessorJSONParserAlarm, "parser json error %v", err)
	}
	if !p.shouldKeepSource(err) && !param.isSourceKeyOverwritten {
		contents.Delete(p.SourceKey)
	}
}
