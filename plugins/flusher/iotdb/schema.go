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
	"strings"

	iotdbclient "github.com/apache/iotdb-client-go/v2/client"
)

type schemaColumn struct {
	name     string
	dataType string
	category string
}

type tableColumn struct {
	name     string
	dataType iotdbclient.TSDataType
	category iotdbclient.ColumnCategory
}

type tableSchema struct {
	tableName        string
	columns          []tableColumn
	tagIndex         map[string]int
	fieldIndex       map[string]int
	metricNameColumn int
	valueColumn      int
	measurements     []*iotdbclient.MeasurementSchema
	categories       []iotdbclient.ColumnCategory
	ignoredColumns   []string
}

func buildTableSchema(tableName string, inputs []schemaColumn, valueColumn, metricNameColumn string) (*tableSchema, error) {
	if !isSimpleIdentifier(tableName) {
		return nil, fmt.Errorf("invalid table name %q", tableName)
	}

	valueInput := findSchemaColumn(inputs, valueColumn)
	if valueInput == nil {
		return nil, fmt.Errorf("value column %q not found in table %q", valueColumn, tableName)
	}
	if !strings.EqualFold(valueInput.category, "FIELD") {
		return nil, fmt.Errorf("value column %q must be a FIELD column, got %s", valueColumn, valueInput.category)
	}
	valueDataType, err := parseDataType(valueInput.dataType)
	if err != nil {
		return nil, fmt.Errorf("value column %q: %w", valueColumn, err)
	}
	if !isNumericFieldType(valueDataType) {
		return nil, fmt.Errorf("value column %q must be a numeric FIELD column, got %s", valueColumn, valueInput.dataType)
	}

	if metricNameColumn != "" {
		metricInput := findSchemaColumn(inputs, metricNameColumn)
		if metricInput == nil {
			return nil, fmt.Errorf("metric name column %q not found in table %q", metricNameColumn, tableName)
		}
		if !strings.EqualFold(metricInput.category, "TAG") {
			return nil, fmt.Errorf("metric name column %q must be a TAG column, got %s", metricNameColumn, metricInput.category)
		}
		metricDataType, err := parseDataType(metricInput.dataType)
		if err != nil {
			return nil, fmt.Errorf("metric name column %q: %w", metricNameColumn, err)
		}
		if metricDataType != iotdbclient.STRING {
			return nil, fmt.Errorf("metric name column %q must be STRING, got %s", metricNameColumn, metricInput.dataType)
		}
	}

	table := &tableSchema{
		tableName:        tableName,
		tagIndex:         make(map[string]int),
		fieldIndex:       make(map[string]int),
		metricNameColumn: -1,
		valueColumn:      -1,
	}
	for _, input := range inputs {
		category := strings.ToUpper(strings.TrimSpace(input.category))
		switch category {
		case "TIME", "ATTRIBUTE":
			continue
		case "TAG":
			dataType, err := parseDataType(input.dataType)
			if err != nil {
				return nil, fmt.Errorf("TAG column %q: %w", input.name, err)
			}
			if dataType != iotdbclient.STRING {
				return nil, fmt.Errorf("TAG column %q must be STRING, got %s", input.name, input.dataType)
			}
			table.addColumn(input.name, dataType, iotdbclient.TAG)
		case "FIELD":
			dataType, err := parseDataType(input.dataType)
			if err != nil {
				return nil, fmt.Errorf("FIELD column %q: %w", input.name, err)
			}
			if !isSupportedFieldType(dataType) {
				table.ignoredColumns = append(table.ignoredColumns, input.name)
				continue
			}
			table.addColumn(input.name, dataType, iotdbclient.FIELD)
		default:
			table.ignoredColumns = append(table.ignoredColumns, input.name)
		}
	}

	for index := range table.columns {
		column := &table.columns[index]
		switch column.category {
		case iotdbclient.TAG:
			table.tagIndex[strings.ToLower(column.name)] = index
		case iotdbclient.FIELD:
			table.fieldIndex[strings.ToLower(column.name)] = index
		}
		table.measurements = append(table.measurements, &iotdbclient.MeasurementSchema{
			Measurement: column.name,
			DataType:    column.dataType,
		})
		table.categories = append(table.categories, column.category)
	}

	valueIndex, exists := table.fieldIndex[strings.ToLower(valueColumn)]
	if !exists {
		return nil, fmt.Errorf("value column %q is not writable", valueColumn)
	}
	table.valueColumn = valueIndex
	if metricNameColumn != "" {
		metricIndex, exists := table.tagIndex[strings.ToLower(metricNameColumn)]
		if !exists {
			return nil, fmt.Errorf("metric name column %q is not writable", metricNameColumn)
		}
		table.metricNameColumn = metricIndex
	}
	return table, nil
}

func (s *tableSchema) addColumn(name string, dataType iotdbclient.TSDataType, category iotdbclient.ColumnCategory) {
	s.columns = append(s.columns, tableColumn{
		name:     name,
		dataType: dataType,
		category: category,
	})
}

func (s *tableSchema) newTablet(maxRows int) (*iotdbclient.Tablet, error) {
	return iotdbclient.NewRelationalTablet(s.tableName, s.measurements, s.categories, maxRows)
}

func findSchemaColumn(inputs []schemaColumn, name string) *schemaColumn {
	for index := range inputs {
		if strings.EqualFold(inputs[index].name, name) {
			return &inputs[index]
		}
	}
	return nil
}

func parseDataType(name string) (iotdbclient.TSDataType, error) {
	dataType, err := iotdbclient.GetDataTypeByStr(strings.ToUpper(strings.TrimSpace(name)))
	if err != nil {
		return iotdbclient.UNKNOWN, fmt.Errorf("unsupported data type %q", name)
	}
	return dataType, nil
}

func isSupportedFieldType(dataType iotdbclient.TSDataType) bool {
	switch dataType {
	case iotdbclient.BOOLEAN, iotdbclient.INT32, iotdbclient.INT64, iotdbclient.FLOAT,
		iotdbclient.DOUBLE, iotdbclient.STRING, iotdbclient.TEXT:
		return true
	default:
		return false
	}
}

func isNumericFieldType(dataType iotdbclient.TSDataType) bool {
	switch dataType {
	case iotdbclient.INT32, iotdbclient.INT64, iotdbclient.FLOAT, iotdbclient.DOUBLE:
		return true
	default:
		return false
	}
}

func isSimpleIdentifier(identifier string) bool {
	if identifier == "" {
		return false
	}
	for index, r := range identifier {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r == '_':
		case r >= '0' && r <= '9':
			if index == 0 {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func quoteIdentifier(identifier string) string {
	return `"` + strings.ReplaceAll(identifier, `"`, `""`) + `"`
}

func loadTableSchema(tableSession session, tableName, valueColumn, metricNameColumn string) (*tableSchema, error) {
	columns, rows, err := queryRows(tableSession, "DESC "+quoteIdentifier(tableName))
	if err != nil {
		return nil, fmt.Errorf("query schema of table %q: %w", tableName, err)
	}
	nameIndex, dataTypeIndex, categoryIndex, err := schemaResultColumns(columns)
	if err != nil {
		return nil, err
	}
	inputs := make([]schemaColumn, 0, len(rows))
	for _, row := range rows {
		if len(row) <= nameIndex || len(row) <= dataTypeIndex || len(row) <= categoryIndex {
			return nil, fmt.Errorf("unexpected schema result row for table %q", tableName)
		}
		inputs = append(inputs, schemaColumn{
			name:     row[nameIndex],
			dataType: row[dataTypeIndex],
			category: row[categoryIndex],
		})
	}
	return buildTableSchema(tableName, inputs, valueColumn, metricNameColumn)
}

func schemaResultColumns(columns []string) (nameIndex, dataTypeIndex, categoryIndex int, err error) {
	nameIndex, dataTypeIndex, categoryIndex = -1, -1, -1
	for index, column := range columns {
		switch strings.ToLower(column) {
		case "columnname":
			nameIndex = index
		case "datatype":
			dataTypeIndex = index
		case "category":
			categoryIndex = index
		}
	}
	if nameIndex < 0 || dataTypeIndex < 0 || categoryIndex < 0 {
		return 0, 0, 0, fmt.Errorf("unexpected DESCRIBE TABLE result columns %v", columns)
	}
	return nameIndex, dataTypeIndex, categoryIndex, nil
}

func detectTimestampPrecision(tableSession session) (timestampPrecision, error) {
	columns, rows, err := queryRows(tableSession, "SHOW CURRENT_TIMESTAMP")
	if err != nil {
		return 0, fmt.Errorf("query current timestamp: %w", err)
	}
	if len(columns) == 0 || len(rows) == 0 || len(rows[0]) == 0 {
		return 0, fmt.Errorf("SHOW CURRENT_TIMESTAMP returned no timestamp")
	}
	index := 0
	for columnIndex, column := range columns {
		if strings.EqualFold(column, "CurrentTimestamp") {
			index = columnIndex
			break
		}
	}
	if index >= len(rows[0]) {
		return 0, fmt.Errorf("SHOW CURRENT_TIMESTAMP returned no timestamp column")
	}
	precision, err := parseTimestampPrecision(rows[0][index])
	if err != nil {
		return 0, fmt.Errorf("determine IoTDB timestamp precision: %w", err)
	}
	return precision, nil
}

func queryRows(tableSession session, sql string) ([]string, [][]string, error) {
	result, err := tableSession.Query(sql)
	if err != nil {
		return nil, nil, err
	}
	if result == nil {
		return nil, nil, fmt.Errorf("query %q returned nil result", sql)
	}
	defer func() {
		_ = result.Close()
	}()

	columns := append([]string(nil), result.GetColumnNames()...)
	rows := make([][]string, 0)
	for {
		hasNext, err := result.Next()
		if err != nil {
			return nil, nil, err
		}
		if !hasNext {
			break
		}
		row := make([]string, len(columns))
		for index, column := range columns {
			value, err := result.GetString(column)
			if err != nil {
				return nil, nil, err
			}
			row[index] = value
		}
		rows = append(rows, row)
	}
	return columns, rows, nil
}
