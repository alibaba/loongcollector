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
	"net"
	"os"
	"testing"
	"time"

	iotdbclient "github.com/apache/iotdb-client-go/v2/client"
	"github.com/stretchr/testify/require"

	"github.com/alibaba/ilogtail/pkg/models"
	"github.com/alibaba/ilogtail/plugins/test/mock"
)

func TestFlusherIoTDBIntegration(t *testing.T) {
	address := os.Getenv("IOTDB_TEST_ADDRESS")
	if address == "" {
		t.Skip("set IOTDB_TEST_ADDRESS=host:port to run the IoTDB integration test")
	}
	username := os.Getenv("IOTDB_TEST_USERNAME")
	if username == "" {
		username = "root"
	}
	password := os.Getenv("IOTDB_TEST_PASSWORD")
	if password == "" {
		password = "root"
	}
	host, port, err := net.SplitHostPort(address)
	require.NoError(t, err)

	admin, err := iotdbclient.NewTableSession(&iotdbclient.Config{
		Host:     host,
		Port:     port,
		UserName: username,
		Password: password,
	}, false, 5000)
	require.NoError(t, err)
	database := fmt.Sprintf("loong_iotdb_test_%d", time.Now().UnixNano())
	t.Cleanup(func() {
		_ = admin.ExecuteNonQueryStatement("DROP DATABASE " + database)
		_ = admin.Close()
	})
	require.NoError(t, admin.ExecuteNonQueryStatement("CREATE DATABASE "+database))
	require.NoError(t, admin.ExecuteNonQueryStatement("USE "+database))
	require.NoError(t, admin.ExecuteNonQueryStatement(
		"CREATE TABLE metrics (metric STRING TAG, host STRING TAG, value DOUBLE FIELD, index DOUBLE FIELD, healthy BOOLEAN FIELD, status STRING FIELD)"))

	flusher := NewFlusherIoTDB()
	flusher.Addresses = []string{address}
	flusher.Username = username
	flusher.Password = password
	flusher.Database = database
	flusher.Table = "metrics"
	flusher.MetricNameColumn = "metric"
	flusher.ConnectTimeoutMs = 5000
	flusher.Retry.InitialDelayMs = 10
	flusher.Retry.MaxDelayMs = 10
	require.NoError(t, flusher.Init(mock.NewEmptyContext("project", "logstore", "config")))
	t.Cleanup(func() {
		_ = flusher.Stop()
	})

	const timestamp int64 = 1700000000123456789
	single := models.NewSingleValueMetric(
		"single_metric",
		models.MetricTypeGauge,
		models.NewTagsWithMap(map[string]string{"host": "h1"}),
		timestamp,
		1.5,
	)
	multiValues := models.NewMetricMultiValue()
	multiValues.Add("index", 2.0)
	multiValues.Add("value", 2.5)
	typedValues := models.NewMetricTypedValues()
	typedValues.Add("healthy", &models.TypedValue{Type: models.ValueTypeBoolean, Value: true})
	typedValues.Add("status", &models.TypedValue{Type: models.ValueTypeString, Value: "ok"})
	multi := models.NewMetric(
		"multi_metric",
		models.MetricTypeUntyped,
		models.NewTagsWithMap(map[string]string{"host": "h2"}),
		timestamp+1_000_000,
		multiValues,
		typedValues,
	)
	require.NoError(t, flusher.Export([]*models.PipelineGroupEvents{{
		Group:  models.NewGroup(models.NewMetadata(), models.NewTags()),
		Events: []models.PipelineEvent{single, multi},
	}}, nil))

	querySession, err := iotdbclient.NewTableSession(&iotdbclient.Config{
		Host:     host,
		Port:     port,
		UserName: username,
		Password: password,
		Database: database,
	}, false, 5000)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = querySession.Close()
	})
	timeout := int64(5000)
	result, err := querySession.ExecuteQueryStatement("SELECT * FROM metrics", &timeout)
	require.NoError(t, err)
	defer func() {
		_ = result.Close()
	}()

	rows := make(map[string]map[string]any)
	for {
		hasNext, err := result.Next()
		require.NoError(t, err)
		if !hasNext {
			break
		}
		metricName, err := result.GetString("metric")
		require.NoError(t, err)
		row := make(map[string]any, 5)
		for _, column := range []string{"host", "value", "index", "healthy", "status"} {
			isNull, err := result.IsNull(column)
			require.NoError(t, err)
			if isNull {
				row[column] = nil
				continue
			}
			switch column {
			case "value", "index":
				value, err := result.GetDouble(column)
				require.NoError(t, err)
				row[column] = value
			case "healthy":
				value, err := result.GetBoolean(column)
				require.NoError(t, err)
				row[column] = value
			default:
				value, err := result.GetString(column)
				require.NoError(t, err)
				row[column] = value
			}
		}
		rows[metricName] = row
	}

	require.Len(t, rows, 2)
	require.Equal(t, map[string]any{
		"host":    "h1",
		"value":   1.5,
		"index":   nil,
		"healthy": nil,
		"status":  nil,
	}, rows["single_metric"])
	require.Equal(t, map[string]any{
		"host":    "h2",
		"value":   2.5,
		"index":   2.0,
		"healthy": true,
		"status":  "ok",
	}, rows["multi_metric"])
}
