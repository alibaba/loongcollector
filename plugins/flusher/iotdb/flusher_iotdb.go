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
	"errors"
	"fmt"
	"net"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	iotdbclient "github.com/apache/iotdb-client-go/v2/client"

	"github.com/alibaba/ilogtail/pkg/logger"
	"github.com/alibaba/ilogtail/pkg/models"
	"github.com/alibaba/ilogtail/pkg/pipeline"
	"github.com/alibaba/ilogtail/pkg/selfmonitor"
)

const (
	defaultBatchSize           = 1024
	defaultConnectTimeoutMs    = 10000
	defaultRetryMaxTimes       = 3
	defaultRetryInitialDelayMs = 1000
	defaultRetryMaxDelayMs     = 30000
)

// TLSConfig configures TLS for the IoTDB native connection.
type TLSConfig struct {
	Enabled  bool
	CAFile   string
	CertFile string
	KeyFile  string
}

// RetryConfig configures retries for IoTDB write requests.
type RetryConfig struct {
	Enable         bool
	MaxRetryTimes  int
	InitialDelayMs int
	MaxDelayMs     int
}

// FlusherIoTDB writes Metric events to an Apache IoTDB table.
type FlusherIoTDB struct {
	Addresses        []string
	Username         string
	Password         string
	Database         string
	Table            string
	MetricNameColumn string
	ValueColumn      string
	BatchSize        int
	ConnectTimeoutMs int
	TLS              TLSConfig
	Retry            RetryConfig

	context     pipeline.Context
	pool        sessionPool
	poolFactory sessionPoolFactory
	schema      *tableSchema
	precision   timestampPrecision
	ready       atomic.Bool
}

// NewFlusherIoTDB creates an IoTDB flusher with default configuration.
func NewFlusherIoTDB() *FlusherIoTDB {
	return &FlusherIoTDB{
		ValueColumn:      "value",
		BatchSize:        defaultBatchSize,
		ConnectTimeoutMs: defaultConnectTimeoutMs,
		Retry: RetryConfig{
			Enable:         true,
			MaxRetryTimes:  defaultRetryMaxTimes,
			InitialDelayMs: defaultRetryInitialDelayMs,
			MaxDelayMs:     defaultRetryMaxDelayMs,
		},
	}
}

func (f *FlusherIoTDB) Init(context pipeline.Context) error {
	f.context = context
	f.ready.Store(false)
	f.applyDefaults()
	if err := f.validate(); err != nil {
		logger.Warning(f.context.GetRuntimeContext(), selfmonitor.FlusherInitAlarm, "init IoTDB flusher fail", "error", err)
		return err
	}

	poolConfig, err := f.buildPoolConfig()
	if err != nil {
		logger.Warning(f.context.GetRuntimeContext(), selfmonitor.FlusherInitAlarm, "init IoTDB flusher fail", "error", err)
		return err
	}
	factory := f.poolFactory
	if factory == nil {
		factory = newSessionPool
	}
	f.pool = factory(poolConfig, f.ConnectTimeoutMs, f.ConnectTimeoutMs)
	if f.pool == nil {
		err = errors.New("failed to create IoTDB session pool")
		logger.Warning(f.context.GetRuntimeContext(), selfmonitor.FlusherInitAlarm, "init IoTDB flusher fail", "error", err)
		return err
	}
	if err = f.initSchema(); err != nil {
		f.pool.Close()
		f.pool = nil
		logger.Warning(f.context.GetRuntimeContext(), selfmonitor.FlusherInitAlarm, "init IoTDB flusher fail", "error", err)
		return err
	}
	f.ready.Store(true)
	logger.Infof(f.context.GetRuntimeContext(), "IoTDB flusher init success, addresses: %v, database: %s, table: %s, timestamp precision: %s",
		f.Addresses, f.Database, f.Table, f.precision.name())
	return nil
}

func (f *FlusherIoTDB) Description() string {
	return "IoTDB flusher for ilogtail"
}

func (f *FlusherIoTDB) IsReady(projectName string, logstoreName string, logstoreKey int64) bool {
	return f.ready.Load()
}

func (f *FlusherIoTDB) SetUrgent(_ bool) {
}

func (f *FlusherIoTDB) Stop() error {
	f.ready.Store(false)
	if f.pool != nil {
		f.pool.Close()
		f.pool = nil
	}
	return nil
}

func (f *FlusherIoTDB) Export(groups []*models.PipelineGroupEvents, _ pipeline.PipelineContext) error {
	if !f.ready.Load() || f.schema == nil || f.pool == nil {
		return errors.New("IoTDB flusher is not initialized")
	}

	pending := make([]tableRow, 0, f.BatchSize)
	skippedValues := 0
	skippedSample := ""
	droppedRows := 0
	for _, groupEvents := range groups {
		if groupEvents == nil {
			continue
		}
		for _, event := range groupEvents.Events {
			if event == nil {
				continue
			}
			metric, ok := event.(*models.Metric)
			if !ok {
				logger.Debugf(f.context.GetRuntimeContext(), "IoTDB flusher skips event type %v (%s)", event.GetType(), event.GetName())
				continue
			}
			row, skipped := f.schema.buildRow(metric, groupEvents.Group, f.precision)
			if len(skipped) > 0 {
				skippedValues += len(skipped)
				if skippedSample == "" {
					skippedSample = skipped[0]
				}
			}
			if row == nil {
				droppedRows++
				continue
			}
			pending = append(pending, *row)
			if len(pending) >= f.BatchSize {
				if err := f.flushRows(pending); err != nil {
					return err
				}
				pending = pending[:0]
			}
		}
	}
	if len(pending) > 0 {
		if err := f.flushRows(pending); err != nil {
			return err
		}
	}
	if skippedValues > 0 {
		logger.Warningf(f.context.GetRuntimeContext(), selfmonitor.FlusherFlushAlarm,
			"IoTDB flusher skipped %d metric field value(s) because their types do not match the table schema; example: %s",
			skippedValues, skippedSample)
	}
	if droppedRows > 0 {
		logger.Debugf(f.context.GetRuntimeContext(), "IoTDB flusher skipped %d metric event(s) without writable field values", droppedRows)
	}
	return nil
}

func (f *FlusherIoTDB) flushRows(rows []tableRow) error {
	sort.SliceStable(rows, func(i, j int) bool {
		return rows[i].timestamp < rows[j].timestamp
	})
	tablet, err := f.schema.newTablet(len(rows))
	if err != nil {
		return fmt.Errorf("create IoTDB tablet: %w", err)
	}
	for rowIndex := range rows {
		if err = tablet.SetTimestampAt(rows[rowIndex].timestamp, rowIndex); err != nil {
			return fmt.Errorf("set IoTDB tablet timestamp: %w", err)
		}
		for columnIndex, value := range rows[rowIndex].values {
			if err = tablet.SetValueAt(value, columnIndex, rowIndex); err != nil {
				return fmt.Errorf("set IoTDB tablet value for column %q: %w", f.schema.columns[columnIndex].name, err)
			}
		}
		tablet.RowSize++
	}
	if err = f.insertTablet(tablet); err != nil {
		return err
	}
	return nil
}

func (f *FlusherIoTDB) insertTablet(tablet *iotdbclient.Tablet) error {
	maxAttempts := 1
	if f.Retry.Enable && f.Retry.MaxRetryTimes > 0 {
		maxAttempts += f.Retry.MaxRetryTimes
	}
	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if attempt > 1 {
			time.Sleep(f.retryDelay(attempt - 1))
		}
		tableSession, err := f.pool.GetSession()
		if err != nil {
			lastErr = fmt.Errorf("get IoTDB session: %w", err)
			if attempt < maxAttempts {
				f.logRetry(attempt, maxAttempts, lastErr)
				continue
			}
			break
		}
		insertErr := tableSession.Insert(tablet)
		closeErr := tableSession.Close()
		if insertErr == nil {
			if closeErr != nil {
				logger.Warning(f.context.GetRuntimeContext(), selfmonitor.FlusherFlushAlarm, "close IoTDB session fail", "error", closeErr)
			}
			return nil
		}
		lastErr = fmt.Errorf("insert IoTDB tablet: %w", insertErr)
		if closeErr != nil {
			logger.Warning(f.context.GetRuntimeContext(), selfmonitor.FlusherFlushAlarm, "close IoTDB session fail", "error", closeErr)
		}
		if !isRetryableError(insertErr) {
			return lastErr
		}
		if attempt < maxAttempts {
			f.logRetry(attempt, maxAttempts, lastErr)
			continue
		}
		break
	}
	return lastErr
}

func (f *FlusherIoTDB) logRetry(attempt, maxAttempts int, err error) {
	logger.Warningf(f.context.GetRuntimeContext(), selfmonitor.FlusherFlushAlarm,
		"IoTDB flusher retrying after attempt %d/%d: %v", attempt, maxAttempts, err)
}

func (f *FlusherIoTDB) retryDelay(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	delayMs := f.Retry.InitialDelayMs
	for i := 1; i < attempt && delayMs < f.Retry.MaxDelayMs; i++ {
		delayMs *= 2
	}
	if delayMs > f.Retry.MaxDelayMs {
		delayMs = f.Retry.MaxDelayMs
	}
	return time.Duration(delayMs) * time.Millisecond
}

func isRetryableError(err error) bool {
	if err == nil {
		return false
	}
	var executionErr *iotdbclient.ExecutionError
	if errors.As(err, &executionErr) {
		return false
	}
	var batchErr *iotdbclient.BatchError
	return !errors.As(err, &batchErr)
}

func (f *FlusherIoTDB) initSchema() error {
	tableSession, err := f.pool.GetSession()
	if err != nil {
		return fmt.Errorf("get IoTDB session: %w", err)
	}
	defer func() {
		_ = tableSession.Close()
	}()

	table, err := loadTableSchema(tableSession, f.Table, f.ValueColumn, f.MetricNameColumn)
	if err != nil {
		return err
	}
	precision, err := detectTimestampPrecision(tableSession)
	if err != nil {
		return err
	}
	f.schema = table
	f.precision = precision
	if len(table.ignoredColumns) > 0 {
		logger.Infof(f.context.GetRuntimeContext(), "IoTDB flusher ignores unsupported table columns, columns: %v", table.ignoredColumns)
	}
	return nil
}

func (f *FlusherIoTDB) applyDefaults() {
	for index := range f.Addresses {
		f.Addresses[index] = strings.TrimSpace(f.Addresses[index])
	}
	f.Database = strings.TrimSpace(f.Database)
	f.Table = strings.TrimSpace(f.Table)
	f.MetricNameColumn = strings.TrimSpace(f.MetricNameColumn)
	f.ValueColumn = strings.TrimSpace(f.ValueColumn)
	if f.ValueColumn == "" {
		f.ValueColumn = "value"
	}
	if f.BatchSize <= 0 {
		f.BatchSize = defaultBatchSize
	}
	if f.ConnectTimeoutMs <= 0 {
		f.ConnectTimeoutMs = defaultConnectTimeoutMs
	}
	if f.Retry.MaxRetryTimes < 0 {
		f.Retry.MaxRetryTimes = 0
	}
	if f.Retry.InitialDelayMs <= 0 {
		f.Retry.InitialDelayMs = defaultRetryInitialDelayMs
	}
	if f.Retry.MaxDelayMs <= 0 {
		f.Retry.MaxDelayMs = defaultRetryMaxDelayMs
	}
	if f.Retry.MaxDelayMs < f.Retry.InitialDelayMs {
		f.Retry.MaxDelayMs = f.Retry.InitialDelayMs
	}
}

func (f *FlusherIoTDB) validate() error {
	if len(f.Addresses) == 0 {
		return errors.New("addresses is required")
	}
	for _, address := range f.Addresses {
		if _, _, err := parseAddress(address); err != nil {
			return err
		}
	}
	if f.Username == "" {
		return errors.New("username is required")
	}
	if !isSimpleIdentifier(f.Database) {
		return fmt.Errorf("invalid database identifier %q", f.Database)
	}
	if !isSimpleIdentifier(f.Table) {
		return fmt.Errorf("invalid table identifier %q", f.Table)
	}
	if f.TLS.Enabled && (f.TLS.CertFile == "") != (f.TLS.KeyFile == "") {
		return errors.New("TLS cert file and key file must be set together")
	}
	return nil
}

func (f *FlusherIoTDB) buildPoolConfig() (*iotdbclient.PoolConfig, error) {
	config := &iotdbclient.PoolConfig{
		UserName: f.Username,
		Password: f.Password,
		Database: f.Database,
	}
	if len(f.Addresses) == 1 {
		host, port, err := parseAddress(f.Addresses[0])
		if err != nil {
			return nil, err
		}
		config.Host = host
		config.Port = port
	} else {
		config.NodeUrls = append([]string(nil), f.Addresses...)
	}
	if f.TLS.Enabled {
		config.TLSConfig = &iotdbclient.TLSConfig{
			CAFile:   f.TLS.CAFile,
			CertFile: f.TLS.CertFile,
			KeyFile:  f.TLS.KeyFile,
		}
	}
	return config, nil
}

func parseAddress(address string) (host, port string, err error) {
	address = strings.TrimSpace(address)
	if address == "" {
		return "", "", errors.New("IoTDB address is empty")
	}
	host, port, err = net.SplitHostPort(address)
	if err != nil {
		return "", "", fmt.Errorf("invalid IoTDB address %q: %w", address, err)
	}
	if host == "" || port == "" {
		return "", "", fmt.Errorf("invalid IoTDB address %q", address)
	}
	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		return "", "", fmt.Errorf("invalid port in IoTDB address %q", address)
	}
	return host, port, nil
}

func init() {
	pipeline.Flushers["flusher_iotdb"] = func() pipeline.Flusher {
		return NewFlusherIoTDB()
	}
}
