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
	"testing"

	iotdbclient "github.com/apache/iotdb-client-go/v2/client"
	"github.com/stretchr/testify/require"
)

func TestBuildTableSchema(t *testing.T) {
	inputs := append(defaultTestSchema(), schemaColumn{name: "blob", dataType: "BLOB", category: "FIELD"})
	schema, err := buildTableSchema("metrics", inputs, "value", "metric")
	require.NoError(t, err)
	require.Equal(t, "metrics", schema.tableName)
	require.Equal(t, 6, len(schema.columns))
	require.Equal(t, []string{"metric", "host", "value", "Index", "healthy", "status"}, columnNames(schema.columns))
	require.Equal(t, []iotdbclient.ColumnCategory{
		iotdbclient.TAG,
		iotdbclient.TAG,
		iotdbclient.FIELD,
		iotdbclient.FIELD,
		iotdbclient.FIELD,
		iotdbclient.FIELD,
	}, schema.categories)
	require.Len(t, schema.measurements, 6)
	require.Equal(t, []string{"blob"}, schema.ignoredColumns)
	require.Equal(t, 0, schema.metricNameColumn)
	require.Equal(t, 2, schema.valueColumn)
	require.Equal(t, 1, schema.tagIndex["host"])
	require.Equal(t, 3, schema.fieldIndex["index"])

	require.Equal(t, iotdbclient.DOUBLE, schema.measurements[2].DataType)
	require.Equal(t, "value", schema.measurements[2].Measurement)
	require.Equal(t, iotdbclient.BOOLEAN, schema.measurements[4].DataType)
	require.Equal(t, iotdbclient.STRING, schema.measurements[5].DataType)
}

func TestBuildTableSchemaCaseInsensitiveConfig(t *testing.T) {
	schema, err := buildTableSchema("metrics", defaultTestSchema(), "VALUE", "METRIC")
	require.NoError(t, err)
	require.Equal(t, 0, schema.metricNameColumn)
	require.Equal(t, 2, schema.valueColumn)
}

func TestBuildTableSchemaErrors(t *testing.T) {
	withoutValue := []schemaColumn{
		{name: "metric", dataType: "STRING", category: "TAG"},
		{name: "node", dataType: "STRING", category: "TAG"},
	}
	valueAsString := []schemaColumn{
		{name: "metric", dataType: "STRING", category: "TAG"},
		{name: "value", dataType: "STRING", category: "FIELD"},
	}
	tagAsInt := []schemaColumn{
		{name: "metric", dataType: "INT32", category: "TAG"},
		{name: "value", dataType: "DOUBLE", category: "FIELD"},
	}
	valueAsBlob := []schemaColumn{
		{name: "blob", dataType: "BLOB", category: "FIELD"},
	}

	tests := []struct {
		name             string
		tableName        string
		inputs           []schemaColumn
		valueColumn      string
		metricNameColumn string
		wantError        string
	}{
		{
			name:             "invalid table name",
			tableName:        "bad-name",
			inputs:           defaultTestSchema(),
			valueColumn:      "value",
			metricNameColumn: "metric",
			wantError:        "invalid table name",
		},
		{
			name:             "missing value column",
			tableName:        "metrics",
			inputs:           withoutValue,
			valueColumn:      "value",
			metricNameColumn: "metric",
			wantError:        "value column",
		},
		{
			name:             "value column is a tag",
			tableName:        "metrics",
			inputs:           defaultTestSchema(),
			valueColumn:      "host",
			metricNameColumn: "metric",
			wantError:        "must be a FIELD column",
		},
		{
			name:             "value column is not numeric",
			tableName:        "metrics",
			inputs:           valueAsString,
			valueColumn:      "value",
			metricNameColumn: "",
			wantError:        "must be a numeric FIELD column",
		},
		{
			name:             "value column is blob",
			tableName:        "metrics",
			inputs:           valueAsBlob,
			valueColumn:      "blob",
			metricNameColumn: "",
			wantError:        "must be a numeric FIELD column",
		},
		{
			name:             "missing metric name column",
			tableName:        "metrics",
			inputs:           defaultTestSchema(),
			valueColumn:      "value",
			metricNameColumn: "missing",
			wantError:        "metric name column",
		},
		{
			name:             "metric name column is a field",
			tableName:        "metrics",
			inputs:           defaultTestSchema(),
			valueColumn:      "value",
			metricNameColumn: "value",
			wantError:        "must be a TAG column",
		},
		{
			name:             "tag column is not string",
			tableName:        "metrics",
			inputs:           tagAsInt,
			valueColumn:      "value",
			metricNameColumn: "",
			wantError:        "TAG column",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := buildTableSchema(tt.tableName, tt.inputs, tt.valueColumn, tt.metricNameColumn)
			require.ErrorContains(t, err, tt.wantError)
		})
	}
}

func TestSchemaResultColumns(t *testing.T) {
	nameIndex, typeIndex, categoryIndex, err := schemaResultColumns([]string{"ColumnName", "DataType", "Category"})
	require.NoError(t, err)
	require.Equal(t, 0, nameIndex)
	require.Equal(t, 1, typeIndex)
	require.Equal(t, 2, categoryIndex)

	_, _, _, err = schemaResultColumns([]string{"ColumnName", "DataType"})
	require.Error(t, err)
}

func TestDetectTimestampPrecision(t *testing.T) {
	server := newFakeIoTDBServer()
	precision, err := detectTimestampPrecision(&fakeSession{server: server})
	require.NoError(t, err)
	require.Equal(t, precisionMillisecond, precision)

	server.timestamp = "2026-12-28T17:48:55.123456+08:00"
	precision, err = detectTimestampPrecision(&fakeSession{server: server})
	require.NoError(t, err)
	require.Equal(t, precisionMicrosecond, precision)

	server.timestamp = "2026-12-28T17:48:55.123456789+08:00"
	precision, err = detectTimestampPrecision(&fakeSession{server: server})
	require.NoError(t, err)
	require.Equal(t, precisionNanosecond, precision)

	server.timestamp = "2026-12-28T17:48:55+08:00"
	_, err = detectTimestampPrecision(&fakeSession{server: server})
	require.Error(t, err)
}

func TestLoadTableSchema(t *testing.T) {
	server := newFakeIoTDBServer()
	schema, err := loadTableSchema(&fakeSession{server: server}, "metrics", "value", "metric")
	require.NoError(t, err)
	require.Equal(t, 6, len(schema.columns))
	require.Equal(t, []string{`DESC "metrics"`}, server.queries)
}

func TestIsSimpleIdentifier(t *testing.T) {
	tests := []struct {
		identifier string
		valid      bool
	}{
		{identifier: "metrics", valid: true},
		{identifier: "_metrics", valid: true},
		{identifier: "metrics_2026", valid: true},
		{identifier: "1metrics", valid: false},
		{identifier: "metrics-table", valid: false},
		{identifier: "metrics.table", valid: false},
		{identifier: "", valid: false},
	}
	for _, tt := range tests {
		require.Equal(t, tt.valid, isSimpleIdentifier(tt.identifier), tt.identifier)
	}
}

func columnNames(columns []tableColumn) []string {
	names := make([]string, len(columns))
	for index, column := range columns {
		names[index] = column.name
	}
	return names
}
