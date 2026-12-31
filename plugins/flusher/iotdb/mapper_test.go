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
	"math"
	"testing"

	iotdbclient "github.com/apache/iotdb-client-go/v2/client"
	"github.com/stretchr/testify/require"

	"github.com/alibaba/ilogtail/pkg/models"
)

func TestParseTimestampPrecision(t *testing.T) {
	tests := []struct {
		value     string
		expected  timestampPrecision
		shouldErr bool
	}{
		{value: "2026-12-28T17:48:55.975+08:00", expected: precisionMillisecond},
		{value: "2026-12-28T17:48:55.123456+08:00", expected: precisionMicrosecond},
		{value: "2026-12-28T17:48:55.123456789+08:00", expected: precisionNanosecond},
		{value: "2026-12-28T17:48:55+08:00", shouldErr: true},
		{value: "2026-12-28T17:48:55.12+08:00", shouldErr: true},
	}
	for _, tt := range tests {
		precision, err := parseTimestampPrecision(tt.value)
		if tt.shouldErr {
			require.Error(t, err, tt.value)
			continue
		}
		require.NoError(t, err, tt.value)
		require.Equal(t, tt.expected, precision, tt.value)
	}
}

func TestTimestampPrecisionFromNanos(t *testing.T) {
	const nanoseconds uint64 = 1700000000123456789
	tests := []struct {
		precision timestampPrecision
		expected  int64
		valid     bool
	}{
		{precision: precisionMillisecond, expected: 1700000000123, valid: true},
		{precision: precisionMicrosecond, expected: 1700000000123456, valid: true},
		{precision: precisionNanosecond, expected: 1700000000123456789, valid: true},
		{precision: 0, valid: false},
	}
	for _, tt := range tests {
		value, ok := tt.precision.fromNanos(nanoseconds)
		require.Equal(t, tt.valid, ok)
		if tt.valid {
			require.Equal(t, tt.expected, value)
		}
	}

	_, ok := precisionNanosecond.fromNanos(math.MaxUint64)
	require.False(t, ok)
}

func TestConvertNumeric(t *testing.T) {
	tests := []struct {
		name     string
		value    float64
		dataType iotdbclient.TSDataType
		expected any
		ok       bool
	}{
		{name: "double", value: 1.5, dataType: iotdbclient.DOUBLE, expected: 1.5, ok: true},
		{name: "float", value: 1.5, dataType: iotdbclient.FLOAT, expected: float32(1.5), ok: true},
		{name: "int32", value: 2, dataType: iotdbclient.INT32, expected: int32(2), ok: true},
		{name: "int64", value: 2, dataType: iotdbclient.INT64, expected: int64(2), ok: true},
		{name: "int32 fractional", value: 2.5, dataType: iotdbclient.INT32, ok: false},
		{name: "int64 fractional", value: 2.5, dataType: iotdbclient.INT64, ok: false},
		{name: "int32 overflow", value: 2147483648, dataType: iotdbclient.INT32, ok: false},
		{name: "int64 overflow", value: 9223372036854775808.0, dataType: iotdbclient.INT64, ok: false},
		{name: "float overflow", value: 1e100, dataType: iotdbclient.FLOAT, ok: false},
		{name: "not numeric field", value: 1, dataType: iotdbclient.STRING, ok: false},
		{name: "nan to int", value: math.NaN(), dataType: iotdbclient.INT64, ok: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value, ok := convertNumeric(tt.value, tt.dataType)
			require.Equal(t, tt.ok, ok)
			if tt.ok {
				require.Equal(t, tt.expected, value)
			}
		})
	}
}

func TestConvertTyped(t *testing.T) {
	tests := []struct {
		name     string
		value    *models.TypedValue
		dataType iotdbclient.TSDataType
		expected any
		ok       bool
	}{
		{
			name:     "string",
			value:    &models.TypedValue{Type: models.ValueTypeString, Value: "ok"},
			dataType: iotdbclient.STRING,
			expected: "ok",
			ok:       true,
		},
		{
			name:     "boolean",
			value:    &models.TypedValue{Type: models.ValueTypeBoolean, Value: true},
			dataType: iotdbclient.BOOLEAN,
			expected: true,
			ok:       true,
		},
		{
			name:     "numeric",
			value:    &models.TypedValue{Type: models.ValueTypeString, Value: 1.5},
			dataType: iotdbclient.DOUBLE,
			expected: 1.5,
			ok:       true,
		},
		{
			name:     "string to double",
			value:    &models.TypedValue{Type: models.ValueTypeString, Value: "1.5"},
			dataType: iotdbclient.DOUBLE,
			ok:       false,
		},
		{
			name:     "array",
			value:    &models.TypedValue{Type: models.ValueTypeArray, Value: []any{1}},
			dataType: iotdbclient.STRING,
			ok:       false,
		},
		{
			name:     "nil",
			value:    nil,
			dataType: iotdbclient.STRING,
			ok:       false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value, ok := convertTyped(tt.value, tt.dataType)
			require.Equal(t, tt.ok, ok)
			if tt.ok {
				require.Equal(t, tt.expected, value)
			}
		})
	}
}

func TestBuildRow(t *testing.T) {
	schema, err := buildTableSchema("metrics", defaultTestSchema(), "value", "metric")
	require.NoError(t, err)

	t.Run("single value with tags and typed fields", func(t *testing.T) {
		typedValues := models.NewMetricTypedValues()
		typedValues.Add("healthy", &models.TypedValue{Type: models.ValueTypeBoolean, Value: true})
		typedValues.Add("status", &models.TypedValue{Type: models.ValueTypeString, Value: "ok"})
		metric := models.NewSingleValueMetric(
			"single_metric",
			models.MetricTypeCounter,
			models.NewTagsWithMap(map[string]string{"HOST": "h1", "ignored": "value"}),
			1700000000123456789,
			1.5,
		)
		metric.TypedValue = typedValues
		row, skipped := schema.buildRow(metric, nil, precisionMillisecond)
		require.Empty(t, skipped)
		require.NotNil(t, row)
		require.Equal(t, int64(1700000000123), row.timestamp)
		require.Equal(t, []any{"single_metric", "h1", 1.5, nil, true, "ok"}, row.values)
	})

	t.Run("multi values and group tag fallback", func(t *testing.T) {
		multiValues := models.NewMetricMultiValue()
		multiValues.Add("index", 2.0)
		multiValues.Add("value", 2.5)
		metric := models.NewMetric(
			"multi_metric",
			models.MetricTypeUntyped,
			models.NewTags(),
			1700000000223456789,
			multiValues,
			nil,
		)
		group := models.NewGroup(models.NewMetadata(), models.NewTagsWithMap(map[string]string{"host": "group-host", "ignored": "x"}))
		row, skipped := schema.buildRow(metric, group, precisionMillisecond)
		require.Empty(t, skipped)
		require.NotNil(t, row)
		require.Equal(t, []any{"multi_metric", "group-host", 2.5, 2.0, nil, nil}, row.values)
	})

	t.Run("metric tags take precedence over group tags", func(t *testing.T) {
		metric := models.NewSingleValueMetric(
			"metric",
			models.MetricTypeGauge,
			models.NewTagsWithMap(map[string]string{"host": "metric-host"}),
			1700000000000000000,
			1.0,
		)
		group := models.NewGroup(models.NewMetadata(), models.NewTagsWithMap(map[string]string{"host": "group-host"}))
		row, skipped := schema.buildRow(metric, group, precisionMillisecond)
		require.Empty(t, skipped)
		require.NotNil(t, row)
		require.Equal(t, "metric-host", row.values[1])
	})

	t.Run("observed timestamp fallback", func(t *testing.T) {
		metric := models.NewSingleValueMetric("metric", models.MetricTypeGauge, models.NewTags(), 0, 1.0)
		metric.ObservedTimestamp = 1700000000423456789
		row, skipped := schema.buildRow(metric, nil, precisionMillisecond)
		require.Empty(t, skipped)
		require.NotNil(t, row)
		require.Equal(t, int64(1700000000423), row.timestamp)
	})

	t.Run("no fields", func(t *testing.T) {
		metric := &models.Metric{Name: "empty", Timestamp: 1700000000000000000, Tags: models.NewTags()}
		row, skipped := schema.buildRow(metric, nil, precisionMillisecond)
		require.Nil(t, row)
		require.Empty(t, skipped)
	})

	t.Run("incompatible typed value", func(t *testing.T) {
		typedValues := models.NewMetricTypedValues()
		typedValues.Add("healthy", &models.TypedValue{Type: models.ValueTypeString, Value: "yes"})
		metric := models.NewSingleValueMetric("metric", models.MetricTypeGauge, models.NewTags(), 1700000000000000000, 1.0)
		metric.TypedValue = typedValues
		row, skipped := schema.buildRow(metric, nil, precisionMillisecond)
		require.NotNil(t, row)
		require.Len(t, skipped, 1)
		require.Contains(t, skipped[0], "healthy")
		require.Equal(t, []any{"metric", nil, 1.0, nil, nil, nil}, row.values)
	})

	t.Run("unsupported typed value", func(t *testing.T) {
		typedValues := models.NewMetricTypedValues()
		typedValues.Add("status", &models.TypedValue{Type: models.ValueTypeArray, Value: []any{"x"}})
		metric := models.NewMetric("metric", models.MetricTypeUntyped, models.NewTags(), 1700000000000000000, nil, typedValues)
		row, skipped := schema.buildRow(metric, nil, precisionMillisecond)
		require.Nil(t, row)
		require.Len(t, skipped, 1)
		require.Contains(t, skipped[0], "status")
	})

	t.Run("timestamp out of range", func(t *testing.T) {
		metric := models.NewSingleValueMetric("metric", models.MetricTypeGauge, models.NewTags(), 0, 1.0)
		metric.Timestamp = ^uint64(0)
		row, skipped := schema.buildRow(metric, nil, precisionNanosecond)
		require.Nil(t, row)
		require.Len(t, skipped, 1)
		require.Contains(t, skipped[0], "out of range")
	})
}

func TestBuildRowWithIntegerField(t *testing.T) {
	inputs := append(defaultTestSchema(), schemaColumn{name: "count", dataType: "INT64", category: "FIELD"})
	schema, err := buildTableSchema("metrics", inputs, "value", "metric")
	require.NoError(t, err)

	multiValues := models.NewMetricMultiValue()
	multiValues.Add("count", 3.0)
	metric := models.NewMetric("metric", models.MetricTypeUntyped, models.NewTags(), 1700000000000000000, multiValues, nil)
	row, skipped := schema.buildRow(metric, nil, precisionMillisecond)
	require.Empty(t, skipped)
	require.NotNil(t, row)
	require.Equal(t, int64(3), row.values[schema.fieldIndex["count"]])
}
