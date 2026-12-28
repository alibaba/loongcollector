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

import iotdbclient "github.com/apache/iotdb-client-go/v2/client"

const queryTimeoutMs int64 = 10000

type queryResult interface {
	Next() (bool, error)
	GetColumnNames() []string
	GetString(columnName string) (string, error)
	Close() error
}

type session interface {
	Insert(tablet *iotdbclient.Tablet) error
	Query(sql string) (queryResult, error)
	Close() error
}

type sessionPool interface {
	GetSession() (session, error)
	Close()
}

type sessionPoolFactory func(config *iotdbclient.PoolConfig, connectionTimeoutMs, waitTimeoutMs int) sessionPool

type clientSession struct {
	session iotdbclient.ITableSession
}

func (s *clientSession) Insert(tablet *iotdbclient.Tablet) error {
	return s.session.Insert(tablet)
}

func (s *clientSession) Query(sql string) (queryResult, error) {
	timeout := queryTimeoutMs
	result, err := s.session.ExecuteQueryStatement(sql, &timeout)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *clientSession) Close() error {
	return s.session.Close()
}

type clientSessionPool struct {
	pool *iotdbclient.TableSessionPool
}

func newSessionPool(config *iotdbclient.PoolConfig, connectionTimeoutMs, waitTimeoutMs int) sessionPool {
	pool := iotdbclient.NewTableSessionPool(config, 1, connectionTimeoutMs, waitTimeoutMs, false)
	return &clientSessionPool{pool: &pool}
}

func (p *clientSessionPool) GetSession() (session, error) {
	tableSession, err := p.pool.GetSession()
	if err != nil {
		return nil, err
	}
	return &clientSession{session: tableSession}, nil
}

func (p *clientSessionPool) Close() {
	p.pool.Close()
}
