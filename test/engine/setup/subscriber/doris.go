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

package subscriber

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	// Import mysql driver for database/sql
	_ "github.com/go-sql-driver/mysql"
	"github.com/mitchellh/mapstructure"

	"github.com/alibaba/ilogtail/pkg/doc"
	"github.com/alibaba/ilogtail/pkg/logger"
	"github.com/alibaba/ilogtail/pkg/selfmonitor"
)

const dorisName = "doris"
const dorisQuerySQL = "select time, `__name__`, `__value__`, `__labels__` from `%s`.`%s` where time > ? order by time limit 100"

type DorisSubscriber struct {
	Address     string `mapstructure:"address" comment:"the doris FE address (format: http://host:port)"`
	Username    string `mapstructure:"username" comment:"the doris username"`
	Password    string `mapstructure:"password" comment:"the doris password"`
	Database    string `mapstructure:"database" comment:"the doris database name to query from"`
	Table       string `mapstructure:"table" comment:"the doris table name to query from"`
	CreateTable bool   `mapstructure:"create_table" comment:"if create the table, default is true"`

	client        *sql.DB
	lastTimestamp int64
}

func (d *DorisSubscriber) Name() string {
	return dorisName
}

func (d *DorisSubscriber) Description() string {
	return "this's a doris subscriber, which will query inserted records from doris periodically."
}

func (d *DorisSubscriber) GetData(sqlStr string, startTime int32) ([]*Batch, error) {
	// Set timestamp on first call
	if d.lastTimestamp == 0 {
		d.lastTimestamp = int64(startTime)
	}

	// Connect to Doris only once
	if d.client == nil {
		host, err := TryReplacePhysicalAddress(d.Address)
		if err != nil {
			return nil, err
		}

		host = strings.ReplaceAll(host, "http://", "")

		// Doris uses MySQL protocol on port 9030 for query
		parts := strings.Split(host, ":")
		dorisHost := parts[0]
		queryPort := "9030"

		dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s",
			d.Username, d.Password, dorisHost, queryPort, d.Database)

		db, err := sql.Open("mysql", dsn)
		if err != nil {
			logger.Warningf(context.Background(), selfmonitor.DorisSubscriberAlarm, "failed to open doris connection, host %s, err: %s", host, err)
			return nil, err
		}

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err = db.PingContext(ctx); err != nil {
			logger.Warningf(context.Background(), selfmonitor.DorisSubscriberAlarm, "failed to ping doris, host %s, err: %s", host, err)
			_ = db.Close()
			return nil, err
		}

		d.client = db
		logger.Infof(context.Background(), "doris subscriber connected to: %s", host)
	}

	batch, err := d.queryRecords()
	if err != nil {
		logger.Warning(context.Background(), selfmonitor.DorisSubscriberAlarm, "err", err)
		return nil, err
	}
	return []*Batch{batch}, nil
}

func (d *DorisSubscriber) FlusherConfig() string {
	return ""
}

func (d *DorisSubscriber) Stop() error {
	if d.client != nil {
		return d.client.Close()
	}
	return nil
}

func (d *DorisSubscriber) queryRecords() (batch *Batch, err error) {
	batch = &Batch{
		Records: []*Record{},
	}

	// SQL placeholders cannot represent identifiers. Escape embedded backticks.
	database := strings.ReplaceAll(d.Database, "`", "``")
	table := strings.ReplaceAll(d.Table, "`", "``")
	query := fmt.Sprintf(dorisQuerySQL, database, table) // #nosec G201 -- Only escaped identifiers are interpolated.
	logger.Debugf(context.Background(), "doris subscriber query: %s", query)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	rows, err := d.client.QueryContext(ctx, query, d.lastTimestamp)
	if err != nil {
		logger.Warningf(context.Background(), selfmonitor.DorisSubscriberAlarm, "failed to query doris, query: %s, err: %s", query, err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var (
			timestamp int64
			name      sql.NullString
			value     sql.NullString
			labels    sql.NullString
		)
		if err = rows.Scan(&timestamp, &name, &value, &labels); err != nil {
			logger.Warningf(context.Background(), selfmonitor.DorisSubscriberAlarm, "failed to scan row, err: %s", err)
			return
		}

		log := &Record{
			Timestamp: uint64(timestamp) * uint64(time.Second),
		}

		// v2 Metric events are flushed structurally as canonical metric-log
		// fields (__name__/__labels__/__value__), never a pass-through blob.
		if name.Valid {
			log.Fields = append(log.Fields, Field{
				Key:   "__name__",
				Value: name.String,
			})
		}
		if value.Valid {
			log.Fields = append(log.Fields, Field{
				Key:   "__value__",
				Value: value.String,
			})
		}
		if labels.Valid {
			log.Fields = append(log.Fields, Field{
				Key:   "__labels__",
				Value: labels.String,
			})
		}

		// Update last timestamp
		if timestamp > d.lastTimestamp {
			d.lastTimestamp = timestamp
		}

		batch.Records = append(batch.Records, log)
	}

	if err = rows.Err(); err != nil {
		logger.Warningf(context.Background(), selfmonitor.DorisSubscriberAlarm, "rows iteration error: %s", err)
		return
	}

	logger.Infof(context.Background(), "doris subscriber got %d logs", len(batch.Records))
	return
}

func init() {
	RegisterCreator(dorisName, func(spec map[string]interface{}) (Subscriber, error) {
		i := &DorisSubscriber{
			CreateTable: true,
		}
		if err := mapstructure.Decode(spec, i); err != nil {
			return nil, err
		}

		if i.Address == "" {
			return nil, errors.New("addr must not be empty")
		}
		if i.Database == "" {
			return nil, errors.New("database must not be empty")
		}
		if i.Table == "" {
			return nil, errors.New("table must no be empty")
		}
		return i, nil
	})
	doc.Register("subscriber", dorisName, new(DorisSubscriber))
}
