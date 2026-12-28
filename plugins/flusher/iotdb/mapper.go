// Copyright 2026 iLogtail Authors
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

package iotdb

import (
	"fmt"
	"math"
	"strings"

	iotdbclient "github.com/apache/iotdb-client-go/v2/client"

	"github.com/alibaba/ilogtail/pkg/models"
)

type timestampPrecision int

const (
	precisionMillisecond timestampPrecision = 3
	precisionMicrosecond timestampPrecision = 6
	precisionNanosecond  timestampPrecision = 9
)

const (
	minInt32AsFloat          = -2147483648.0
	maxInt32AsFloat          = 2147483647.0
	minInt64AsFloat          = -9223372036854775808.0
	maxInt64AsFloatExclusive = 9223372036854775808.0
	maxInt64AsUint64         = uint64(1<<63 - 1)
)

func (p timestampPrecision) name() string {
	switch p {
	case precisionMillisecond:
		return "ms"
	case precisionMicrosecond:
		return "us"
	case precisionNanosecond:
		return "ns"
	default:
		return fmt.Sprintf("unknown(%d)", p)
	}
}

func (p timestampPrecision) fromNanos(nanoseconds uint64) (int64, bool) {
	var value uint64
	switch p {
	case precisionMillisecond:
		value = nanoseconds / 1_000_000
	case precisionMicrosecond:
		value = nanoseconds / 1_000
	case precisionNanosecond:
		value = nanoseconds
	default:
		return 0, false
	}
	if value > maxInt64AsUint64 {
		return 0, false
	}
	return int64(value), true
}

func parseTimestampPrecision(value string) (timestampPrecision, error) {
	value = strings.TrimSpace(value)
	dot := strings.IndexByte(value, '.')
	if dot < 0 {
		return 0, fmt.Errorf("timestamp %q has no fractional seconds", value)
	}
	end := dot + 1
	for end < len(value) && value[end] >= '0' && value[end] <= '9' {
		end++
	}
	switch end - dot - 1 {
	case 3:
		return precisionMillisecond, nil
	case 6:
		return precisionMicrosecond, nil
	case 9:
		return precisionNanosecond, nil
	default:
		return 0, fmt.Errorf("timestamp %q has %d fractional digits, want 3, 6 or 9", value, end-dot-1)
	}
}

type tableRow struct {
	timestamp int64
	values    []any
}

func (s *tableSchema) buildRow(metric *models.Metric, group *models.GroupInfo, precision timestampPrecision) (*tableRow, []string) {
	if metric == nil {
		return nil, nil
	}
	timestamp := metric.GetTimestamp()
	if timestamp == 0 {
		timestamp = metric.GetObservedTimestamp()
	}
	serverTimestamp, ok := precision.fromNanos(timestamp)
	if !ok {
		return nil, []string{fmt.Sprintf("metric %q: timestamp %d is out of range", metric.GetName(), timestamp)}
	}

	values := make([]any, len(s.columns))
	if s.metricNameColumn >= 0 {
		values[s.metricNameColumn] = metric.GetName()
	}
	for _, tag := range metric.GetTags().SortTo(nil) {
		index, exists := s.tagIndex[strings.ToLower(tag.Key)]
		if exists && values[index] == nil {
			values[index] = tag.Value
		}
	}
	if group != nil {
		for _, tag := range group.GetTags().SortTo(nil) {
			index, exists := s.tagIndex[strings.ToLower(tag.Key)]
			if exists && values[index] == nil {
				values[index] = tag.Value
			}
		}
	}

	var skipped []string
	hasField := false
	value := metric.GetValue()
	if s.valueColumn >= 0 && value.IsSingleValue() {
		column := s.columns[s.valueColumn]
		converted, convertedOK := convertNumeric(value.GetSingleValue(), column.dataType)
		if convertedOK {
			values[s.valueColumn] = converted
			hasField = true
		} else {
			skipped = append(skipped, skipValueMessage(metric.GetName(), column, value.GetSingleValue()))
		}
	} else if value.IsMultiValues() {
		for _, field := range value.GetMultiValues().SortTo(nil) {
			index, exists := s.fieldIndex[strings.ToLower(field.Key)]
			if !exists || values[index] != nil {
				continue
			}
			column := s.columns[index]
			converted, convertedOK := convertNumeric(field.Value, column.dataType)
			if convertedOK {
				values[index] = converted
				hasField = true
			} else {
				skipped = append(skipped, skipValueMessage(metric.GetName(), column, field.Value))
			}
		}
	}
	for _, field := range metric.GetTypedValue().SortTo(nil) {
		index, exists := s.fieldIndex[strings.ToLower(field.Key)]
		if !exists || values[index] != nil || field.Value == nil {
			continue
		}
		column := s.columns[index]
		converted, convertedOK := convertTyped(field.Value, column.dataType)
		if convertedOK {
			values[index] = converted
			hasField = true
		} else {
			skipped = append(skipped, skipValueMessage(metric.GetName(), column, field.Value.Value))
		}
	}
	if !hasField {
		return nil, skipped
	}
	return &tableRow{
		timestamp: serverTimestamp,
		values:    values,
	}, skipped
}

func convertTyped(value *models.TypedValue, dataType iotdbclient.TSDataType) (any, bool) {
	if value == nil {
		return nil, false
	}
	switch typed := value.Value.(type) {
	case string:
		return convertString(typed, dataType)
	case bool:
		return convertBoolean(typed, dataType)
	case float64:
		return convertNumeric(typed, dataType)
	default:
		return nil, false
	}
}

func convertNumeric(value float64, dataType iotdbclient.TSDataType) (any, bool) {
	switch dataType {
	case iotdbclient.DOUBLE:
		return value, true
	case iotdbclient.FLOAT:
		if !math.IsNaN(value) && !math.IsInf(value, 0) && math.Abs(value) > math.MaxFloat32 {
			return nil, false
		}
		return float32(value), true
	case iotdbclient.INT32:
		if math.IsNaN(value) || math.IsInf(value, 0) || value != math.Trunc(value) ||
			value < minInt32AsFloat || value > maxInt32AsFloat {
			return nil, false
		}
		return int32(value), true
	case iotdbclient.INT64:
		if math.IsNaN(value) || math.IsInf(value, 0) || value != math.Trunc(value) ||
			value < minInt64AsFloat || value >= maxInt64AsFloatExclusive {
			return nil, false
		}
		return int64(value), true
	default:
		return nil, false
	}
}

func convertString(value string, dataType iotdbclient.TSDataType) (any, bool) {
	switch dataType {
	case iotdbclient.STRING, iotdbclient.TEXT:
		return value, true
	default:
		return nil, false
	}
}

func convertBoolean(value bool, dataType iotdbclient.TSDataType) (any, bool) {
	if dataType == iotdbclient.BOOLEAN {
		return value, true
	}
	return nil, false
}

func skipValueMessage(metricName string, column tableColumn, value any) string {
	return fmt.Sprintf("metric %q: value of type %T cannot be stored in column %q (%s)",
		metricName, value, column.name, dataTypeName(column.dataType))
}

func dataTypeName(dataType iotdbclient.TSDataType) string {
	switch dataType {
	case iotdbclient.BOOLEAN:
		return "BOOLEAN"
	case iotdbclient.INT32:
		return "INT32"
	case iotdbclient.INT64:
		return "INT64"
	case iotdbclient.FLOAT:
		return "FLOAT"
	case iotdbclient.DOUBLE:
		return "DOUBLE"
	case iotdbclient.TEXT:
		return "TEXT"
	case iotdbclient.STRING:
		return "STRING"
	case iotdbclient.TIMESTAMP:
		return "TIMESTAMP"
	case iotdbclient.DATE:
		return "DATE"
	case iotdbclient.BLOB:
		return "BLOB"
	case iotdbclient.OBJECT:
		return "OBJECT"
	default:
		return fmt.Sprintf("UNKNOWN(%d)", dataType)
	}
}
