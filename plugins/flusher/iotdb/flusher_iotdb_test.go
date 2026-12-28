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
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	iotdbclient "github.com/apache/iotdb-client-go/v2/client"
	"github.com/stretchr/testify/require"

	"github.com/alibaba/ilogtail/pkg/models"
	"github.com/alibaba/ilogtail/pkg/pipeline"
	"github.com/alibaba/ilogtail/plugins/test/mock"
)

type fakeQueryResult struct {
	columns []string
	rows    [][]string
	index   int
}

func (r *fakeQueryResult) Next() (bool, error) {
	if r.index >= len(r.rows) {
		return false, nil
	}
	r.index++
	return true, nil
}

func (r *fakeQueryResult) GetColumnNames() []string {
	return r.columns
}

func (r *fakeQueryResult) GetString(columnName string) (string, error) {
	if r.index == 0 || r.index > len(r.rows) {
		return "", errors.New("no current row")
	}
	for index, column := range r.columns {
		if !strings.EqualFold(column, columnName) {
			continue
		}
		row := r.rows[r.index-1]
		if index >= len(row) {
			return "", fmt.Errorf("missing value for column %q", columnName)
		}
		return row[index], nil
	}
	return "", fmt.Errorf("unknown column %q", columnName)
}

func (r *fakeQueryResult) Close() error {
	return nil
}

type fakeIoTDBServer struct {
	schema       []schemaColumn
	schemaErr    error
	timestamp    string
	timestampErr error

	queries []string

	inserts        []*iotdbclient.Tablet
	insertErrs     []error
	insertAttempts int

	getSessionErrs []error
	poolCloses     int
}

func newFakeIoTDBServer() *fakeIoTDBServer {
	return &fakeIoTDBServer{
		schema:    defaultTestSchema(),
		timestamp: "2026-12-28T17:48:55.975+08:00",
	}
}

func (s *fakeIoTDBServer) Query(sql string) (queryResult, error) {
	s.queries = append(s.queries, sql)
	upperSQL := strings.ToUpper(strings.TrimSpace(sql))
	switch {
	case strings.HasPrefix(upperSQL, "DESC "):
		if s.schemaErr != nil {
			return nil, s.schemaErr
		}
		rows := make([][]string, 0, len(s.schema))
		for _, column := range s.schema {
			rows = append(rows, []string{column.name, column.dataType, column.category})
		}
		return &fakeQueryResult{
			columns: []string{"ColumnName", "DataType", "Category"},
			rows:    rows,
		}, nil
	case strings.HasPrefix(upperSQL, "SHOW CURRENT_TIMESTAMP"):
		if s.timestampErr != nil {
			return nil, s.timestampErr
		}
		return &fakeQueryResult{
			columns: []string{"CurrentTimestamp"},
			rows:    [][]string{{s.timestamp}},
		}, nil
	default:
		return nil, fmt.Errorf("unexpected query %q", sql)
	}
}

func (s *fakeIoTDBServer) Insert(tablet *iotdbclient.Tablet) error {
	s.insertAttempts++
	if len(s.insertErrs) > 0 {
		err := s.insertErrs[0]
		s.insertErrs = s.insertErrs[1:]
		return err
	}
	s.inserts = append(s.inserts, tablet)
	return nil
}

func (s *fakeIoTDBServer) GetSession() (session, error) {
	if len(s.getSessionErrs) > 0 {
		err := s.getSessionErrs[0]
		s.getSessionErrs = s.getSessionErrs[1:]
		return nil, err
	}
	return &fakeSession{server: s}, nil
}

type fakeSession struct {
	server *fakeIoTDBServer
}

func (s *fakeSession) Insert(tablet *iotdbclient.Tablet) error {
	return s.server.Insert(tablet)
}

func (s *fakeSession) Query(sql string) (queryResult, error) {
	return s.server.Query(sql)
}

func (s *fakeSession) Close() error {
	return nil
}

type fakeSessionPool struct {
	server *fakeIoTDBServer
}

func (p *fakeSessionPool) GetSession() (session, error) {
	return p.server.GetSession()
}

func (p *fakeSessionPool) Close() {
	p.server.poolCloses++
}

func defaultTestSchema() []schemaColumn {
	return []schemaColumn{
		{name: "time", dataType: "TIMESTAMP", category: "TIME"},
		{name: "metric", dataType: "STRING", category: "TAG"},
		{name: "host", dataType: "STRING", category: "TAG"},
		{name: "value", dataType: "DOUBLE", category: "FIELD"},
		{name: "Index", dataType: "DOUBLE", category: "FIELD"},
		{name: "healthy", dataType: "BOOLEAN", category: "FIELD"},
		{name: "status", dataType: "STRING", category: "FIELD"},
	}
}

func newTestFlusher(server *fakeIoTDBServer) *FlusherIoTDB {
	flusher := NewFlusherIoTDB()
	flusher.Addresses = []string{"127.0.0.1:6667"}
	flusher.Username = "root"
	flusher.Password = "root"
	flusher.Database = "metrics"
	flusher.Table = "metrics"
	flusher.MetricNameColumn = "metric"
	flusher.poolFactory = func(_ *iotdbclient.PoolConfig, _, _ int) sessionPool {
		return &fakeSessionPool{server: server}
	}
	return flusher
}

func newFlusherWithServer(t *testing.T, server *fakeIoTDBServer, configure func(*FlusherIoTDB)) *FlusherIoTDB {
	t.Helper()
	flusher := newTestFlusher(server)
	if configure != nil {
		configure(flusher)
	}
	require.NoError(t, flusher.Init(mock.NewEmptyContext("project", "logstore", "config")))
	t.Cleanup(func() {
		_ = flusher.Stop()
	})
	return flusher
}

func tabletTimestamps(t *testing.T, tablet *iotdbclient.Tablet) []int64 {
	t.Helper()
	raw := tablet.GetTimestampBytes()
	require.Len(t, raw, tablet.Len()*8)
	timestamps := make([]int64, tablet.Len())
	for index := range timestamps {
		timestamps[index] = int64(binary.BigEndian.Uint64(raw[index*8 : (index+1)*8]))
	}
	return timestamps
}

func tabletColumnValues(t *testing.T, tablet *iotdbclient.Tablet) map[string][]any {
	t.Helper()
	names := tablet.GetMeasurements()
	values := make(map[string][]any, len(names))
	for columnIndex, name := range names {
		columnValues := make([]any, tablet.Len())
		for rowIndex := range columnValues {
			value, err := tablet.GetValueAt(columnIndex, rowIndex)
			require.NoError(t, err)
			columnValues[rowIndex] = value
		}
		values[name] = columnValues
	}
	return values
}

func TestFlusherIoTDBExport(t *testing.T) {
	const (
		ts1 int64 = 1700000000123456789
		ts2 int64 = 1700000000223456789
		ts3 int64 = 1700000000323456789
		ts4 int64 = 1700000000423456789
		ts5 int64 = 1700000000523456789
	)
	server := newFakeIoTDBServer()
	flusher := newFlusherWithServer(t, server, nil)

	single := models.NewSingleValueMetric(
		"single_metric",
		models.MetricTypeCounter,
		models.NewTagsWithMap(map[string]string{"host": "h1", "unused": "value"}),
		ts1,
		1.5,
	)
	multiValues := models.NewMetricMultiValue()
	multiValues.Add("Index", 2.0)
	multiValues.Add("value", 2.5)
	typedValues := models.NewMetricTypedValues()
	typedValues.Add("healthy", &models.TypedValue{Type: models.ValueTypeBoolean, Value: true})
	typedValues.Add("status", &models.TypedValue{Type: models.ValueTypeString, Value: "ok"})
	multi := models.NewMetric(
		"multi_metric",
		models.MetricTypeUntyped,
		models.NewTagsWithMap(map[string]string{"host": "h2"}),
		ts2,
		multiValues,
		typedValues,
	)
	groupFallback := models.NewSingleValueMetric(
		"single_metric_2",
		models.MetricTypeCounter,
		models.NewTags(),
		ts3,
		3.5,
	)
	observed := models.NewSingleValueMetric(
		"observed_metric",
		models.MetricTypeCounter,
		models.NewTags(),
		0,
		4.5,
	)
	observed.ObservedTimestamp = uint64(ts4)
	noFields := &models.Metric{
		Name:      "no_fields",
		Timestamp: uint64(ts5),
		Tags:      models.NewTags(),
	}

	groups := []*models.PipelineGroupEvents{
		{
			Group:  models.NewGroup(models.NewMetadata(), models.NewTags()),
			Events: []models.PipelineEvent{groupFallback, &models.Log{Timestamp: 1}, single},
		},
		{
			Group:  models.NewGroup(models.NewMetadata(), models.NewTagsWithMap(map[string]string{"host": "group-host"})),
			Events: []models.PipelineEvent{multi, noFields, observed},
		},
	}
	require.NoError(t, flusher.Export(groups, nil))
	require.Len(t, server.inserts, 1)
	require.Equal(t, 4, server.inserts[0].Len())
	require.Equal(t, []string{"metric", "host", "value", "Index", "healthy", "status"}, server.inserts[0].GetMeasurements())
	require.Equal(t, []int64{
		1700000000123,
		1700000000223,
		1700000000323,
		1700000000423,
	}, tabletTimestamps(t, server.inserts[0]))

	values := tabletColumnValues(t, server.inserts[0])
	require.Equal(t, []any{"single_metric", "multi_metric", "single_metric_2", "observed_metric"}, values["metric"])
	require.Equal(t, []any{"h1", "h2", nil, "group-host"}, values["host"])
	require.Equal(t, []any{1.5, 2.5, 3.5, 4.5}, values["value"])
	require.Equal(t, []any{nil, 2.0, nil, nil}, values["Index"])
	require.Equal(t, []any{nil, true, nil, nil}, values["healthy"])
	require.Equal(t, []any{nil, "ok", nil, nil}, values["status"])
	require.Equal(t, 1, server.insertAttempts)
	require.Equal(t, []string{`DESC "metrics"`, "SHOW CURRENT_TIMESTAMP"}, server.queries)
}

func TestFlusherIoTDBBatch(t *testing.T) {
	const (
		ts1 int64 = 1700000000100000000
		ts2 int64 = 1700000000200000000
		ts3 int64 = 1700000000300000000
	)
	server := newFakeIoTDBServer()
	flusher := newFlusherWithServer(t, server, func(f *FlusherIoTDB) {
		f.BatchSize = 2
	})

	metric1 := models.NewSingleValueMetric("m1", models.MetricTypeGauge, models.NewTags(), ts1, 1)
	metric2 := models.NewSingleValueMetric("m2", models.MetricTypeGauge, models.NewTags(), ts2, 2)
	metric3 := models.NewSingleValueMetric("m3", models.MetricTypeGauge, models.NewTags(), ts3, 3)
	groups := []*models.PipelineGroupEvents{{
		Group:  models.NewGroup(models.NewMetadata(), models.NewTags()),
		Events: []models.PipelineEvent{metric2, metric1, metric3},
	}}
	require.NoError(t, flusher.Export(groups, nil))
	require.Len(t, server.inserts, 2)
	require.Equal(t, 2, server.inserts[0].Len())
	require.Equal(t, 1, server.inserts[1].Len())
	require.Equal(t, []int64{1700000000100, 1700000000200}, tabletTimestamps(t, server.inserts[0]))
	require.Equal(t, []int64{1700000000300}, tabletTimestamps(t, server.inserts[1]))
}

func TestFlusherIoTDBExportEmptyAndUnsupported(t *testing.T) {
	server := newFakeIoTDBServer()
	flusher := newFlusherWithServer(t, server, nil)

	require.NoError(t, flusher.Export(nil, nil))
	require.NoError(t, flusher.Export([]*models.PipelineGroupEvents{nil, {}}, nil))
	require.NoError(t, flusher.Export([]*models.PipelineGroupEvents{{
		Group: models.NewGroup(models.NewMetadata(), models.NewTags()),
		Events: []models.PipelineEvent{
			&models.Log{Timestamp: 1},
		},
	}}, nil))
	require.Empty(t, server.inserts)
}

func TestFlusherIoTDBInitValidation(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*FlusherIoTDB)
	}{
		{
			name: "empty addresses",
			mutate: func(f *FlusherIoTDB) {
				f.Addresses = nil
			},
		},
		{
			name: "missing port",
			mutate: func(f *FlusherIoTDB) {
				f.Addresses = []string{"127.0.0.1"}
			},
		},
		{
			name: "invalid port",
			mutate: func(f *FlusherIoTDB) {
				f.Addresses = []string{"127.0.0.1:70000"}
			},
		},
		{
			name: "missing username",
			mutate: func(f *FlusherIoTDB) {
				f.Username = ""
			},
		},
		{
			name: "invalid database",
			mutate: func(f *FlusherIoTDB) {
				f.Database = "invalid-database"
			},
		},
		{
			name: "invalid table",
			mutate: func(f *FlusherIoTDB) {
				f.Table = "invalid.table"
			},
		},
		{
			name: "tls certificate without key",
			mutate: func(f *FlusherIoTDB) {
				f.TLS = TLSConfig{Enabled: true, CertFile: "client.crt"}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newFakeIoTDBServer()
			flusher := newTestFlusher(server)
			tt.mutate(flusher)
			err := flusher.Init(mock.NewEmptyContext("project", "logstore", "config"))
			require.Error(t, err)
			require.False(t, flusher.IsReady("", "", 0))
			require.Empty(t, server.queries)
			require.Zero(t, server.poolCloses)
		})
	}
}

func TestFlusherIoTDBInitSchemaFailure(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*fakeIoTDBServer)
	}{
		{
			name: "schema query error",
			mutate: func(s *fakeIoTDBServer) {
				s.schemaErr = errors.New("table does not exist")
			},
		},
		{
			name: "timestamp query error",
			mutate: func(s *fakeIoTDBServer) {
				s.timestampErr = errors.New("current timestamp query failed")
			},
		},
		{
			name: "unknown timestamp precision",
			mutate: func(s *fakeIoTDBServer) {
				s.timestamp = "2026-12-28T17:48:55+08:00"
			},
		},
		{
			name: "missing value column",
			mutate: func(s *fakeIoTDBServer) {
				s.schema = []schemaColumn{
					{name: "metric", dataType: "STRING", category: "TAG"},
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newFakeIoTDBServer()
			tt.mutate(server)
			flusher := newTestFlusher(server)
			err := flusher.Init(mock.NewEmptyContext("project", "logstore", "config"))
			require.Error(t, err)
			require.False(t, flusher.IsReady("", "", 0))
			require.Equal(t, 1, server.poolCloses)
			require.Nil(t, flusher.pool)
		})
	}
}

func TestFlusherIoTDBStop(t *testing.T) {
	server := newFakeIoTDBServer()
	flusher := newTestFlusher(server)
	require.NoError(t, flusher.Init(mock.NewEmptyContext("project", "logstore", "config")))
	require.True(t, flusher.IsReady("", "", 0))

	require.NoError(t, flusher.Stop())
	require.False(t, flusher.IsReady("", "", 0))
	require.Equal(t, 1, server.poolCloses)

	require.NoError(t, flusher.Stop())
	require.Equal(t, 1, server.poolCloses)
}

func TestFlusherIoTDBExportNotInitialized(t *testing.T) {
	flusher := NewFlusherIoTDB()
	require.Error(t, flusher.Export(nil, nil))
}

func TestFlusherIoTDBRetry(t *testing.T) {
	newMetric := func() *models.Metric {
		return models.NewSingleValueMetric("metric", models.MetricTypeGauge, models.NewTags(), 1700000000000000000, 1)
	}
	groups := []*models.PipelineGroupEvents{{
		Group:  models.NewGroup(models.NewMetadata(), models.NewTags()),
		Events: []models.PipelineEvent{newMetric()},
	}}

	t.Run("retry connection error then succeed", func(t *testing.T) {
		server := newFakeIoTDBServer()
		flusher := newFlusherWithServer(t, server, func(f *FlusherIoTDB) {
			f.Retry.MaxRetryTimes = 1
			f.Retry.InitialDelayMs = 1
			f.Retry.MaxDelayMs = 1
		})
		server.insertErrs = []error{errors.New("connection reset by peer")}
		require.NoError(t, flusher.Export(groups, nil))
		require.Equal(t, 2, server.insertAttempts)
		require.Len(t, server.inserts, 1)
	})

	t.Run("server execution error is not retried", func(t *testing.T) {
		server := newFakeIoTDBServer()
		flusher := newFlusherWithServer(t, server, func(f *FlusherIoTDB) {
			f.Retry.MaxRetryTimes = 3
			f.Retry.InitialDelayMs = 1
			f.Retry.MaxDelayMs = 1
		})
		server.insertErrs = []error{&iotdbclient.ExecutionError{Code: 701, Message: "bad data"}}
		require.ErrorContains(t, flusher.Export(groups, nil), "insert IoTDB tablet")
		require.Equal(t, 1, server.insertAttempts)
		require.Empty(t, server.inserts)
	})

	t.Run("retry exhausted", func(t *testing.T) {
		server := newFakeIoTDBServer()
		flusher := newFlusherWithServer(t, server, func(f *FlusherIoTDB) {
			f.Retry.MaxRetryTimes = 1
			f.Retry.InitialDelayMs = 1
			f.Retry.MaxDelayMs = 1
		})
		server.insertErrs = []error{errors.New("first"), errors.New("second")}
		require.Error(t, flusher.Export(groups, nil))
		require.Equal(t, 2, server.insertAttempts)
		require.Empty(t, server.inserts)
	})

	t.Run("get session error is retried", func(t *testing.T) {
		server := newFakeIoTDBServer()
		flusher := newFlusherWithServer(t, server, func(f *FlusherIoTDB) {
			f.Retry.MaxRetryTimes = 1
			f.Retry.InitialDelayMs = 1
			f.Retry.MaxDelayMs = 1
		})
		server.getSessionErrs = []error{errors.New("pool temporarily unavailable")}
		require.NoError(t, flusher.Export(groups, nil))
		require.Equal(t, 1, server.insertAttempts)
		require.Len(t, server.inserts, 1)
	})

	t.Run("retry disabled", func(t *testing.T) {
		server := newFakeIoTDBServer()
		flusher := newFlusherWithServer(t, server, func(f *FlusherIoTDB) {
			f.Retry.Enable = false
			f.Retry.MaxRetryTimes = 3
			f.Retry.InitialDelayMs = 1
			f.Retry.MaxDelayMs = 1
		})
		server.insertErrs = []error{errors.New("connection reset by peer")}
		require.Error(t, flusher.Export(groups, nil))
		require.Equal(t, 1, server.insertAttempts)
	})
}

func TestFlusherIoTDBConfig(t *testing.T) {
	flusher := NewFlusherIoTDB()
	require.Equal(t, "value", flusher.ValueColumn)
	require.Equal(t, defaultBatchSize, flusher.BatchSize)
	require.Equal(t, defaultConnectTimeoutMs, flusher.ConnectTimeoutMs)
	require.True(t, flusher.Retry.Enable)
	require.Equal(t, defaultRetryMaxTimes, flusher.Retry.MaxRetryTimes)

	flusher.Addresses = []string{" host-a:6667 "}
	flusher.Username = "root"
	flusher.Database = "metrics"
	flusher.Table = "metrics"
	flusher.applyDefaults()
	require.Equal(t, []string{"host-a:6667"}, flusher.Addresses)

	config, err := flusher.buildPoolConfig()
	require.NoError(t, err)
	require.Equal(t, "host-a", config.Host)
	require.Equal(t, "6667", config.Port)
	require.Nil(t, config.NodeUrls)
	require.Nil(t, config.TLSConfig)

	flusher.Addresses = []string{"host-a:6667", "host-b:6668"}
	flusher.TLS = TLSConfig{Enabled: true, CAFile: "ca.pem", CertFile: "client.crt", KeyFile: "client.key"}
	config, err = flusher.buildPoolConfig()
	require.NoError(t, err)
	require.Empty(t, config.Host)
	require.Empty(t, config.Port)
	require.Equal(t, []string{"host-a:6667", "host-b:6668"}, config.NodeUrls)
	require.Equal(t, &iotdbclient.TLSConfig{
		CAFile:   "ca.pem",
		CertFile: "client.crt",
		KeyFile:  "client.key",
	}, config.TLSConfig)
}

func TestFlusherIoTDBConfigDefaults(t *testing.T) {
	flusher := NewFlusherIoTDB()
	config := `{
		"Addresses": ["127.0.0.1:6667"],
		"Username": "root",
		"Database": "metrics",
		"Table": "metrics",
		"Retry": {"MaxRetryTimes": 5}
	}`
	require.NoError(t, json.Unmarshal([]byte(config), flusher))
	require.Equal(t, 5, flusher.Retry.MaxRetryTimes)
	require.True(t, flusher.Retry.Enable)
	require.Equal(t, defaultRetryInitialDelayMs, flusher.Retry.InitialDelayMs)
	require.Equal(t, defaultRetryMaxDelayMs, flusher.Retry.MaxDelayMs)
	require.Equal(t, defaultBatchSize, flusher.BatchSize)
	require.Equal(t, "value", flusher.ValueColumn)
}

func TestFlusherIoTDBRegistration(t *testing.T) {
	creator, exists := pipeline.Flushers["flusher_iotdb"]
	require.True(t, exists)
	_, ok := creator().(*FlusherIoTDB)
	require.True(t, ok)
}
