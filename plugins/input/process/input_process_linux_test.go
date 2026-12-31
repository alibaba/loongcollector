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

//go:build linux
// +build linux

package process

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alibaba/ilogtail/pkg/helper"
	"github.com/alibaba/ilogtail/pkg/models"

	"github.com/alibaba/ilogtail/pkg/pipeline"
	"github.com/alibaba/ilogtail/plugins/test/mock"
)

func TestInputProcess_Collect(t *testing.T) {
	// Other go test processes can exit between the two samples or before
	// reading /proc/<pid>/net/dev. Keep the sampled process alive throughout.
	exe, err := os.Executable()
	require.NoError(t, err)
	self := "^" + regexp.QuoteMeta(exe) + "$"

	type conditions struct {
		OpenFD bool
		Thread bool
		NetIO  bool
		IO     bool
	}
	tests := []struct {
		name       string
		conditions conditions
		wantNum    int
	}{
		{
			"default_collector",
			conditions{
				false,
				false,
				false,
				false,
			},
			7,
		},

		{
			"open_FD_collector",
			conditions{
				true,
				false,
				false,
				false,
			},
			8,
		},
		{
			"open_thread_collector",
			conditions{
				false,
				true,
				false,
				false,
			},
			8,
		},

		{
			"open_netio_collector",
			conditions{
				false,
				false,
				true,
				false,
			},
			11,
		}, {
			"open_io_collector",
			conditions{
				false,
				false,
				false,
				true,
			},
			11,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cxt := mock.NewEmptyContext("project", "store", "config")
			p := pipeline.MetricInputs["metric_process_v2"]().(*InputProcess)
			p.ProcessNamesRegex = []string{self}
			if _, err := p.Init(cxt); err != nil {
				t.Errorf("cannot init the mock process plugin: %v", err)
				return
			}
			c := helper.NewGroupedPipelineContext()
			p.TopNCPU = 1
			_ = p.Read(c)
			c.Collector().ToArray()
			p.OpenFD = tt.conditions.OpenFD
			p.IO = tt.conditions.IO
			p.NetIO = tt.conditions.NetIO
			p.Thread = tt.conditions.Thread

			if err := p.Read(c); err != nil {
				t.Errorf("cannot collect the process metrics: %v", err)
				return
			}
			groups := c.Collector().ToArray()
			if len(groups) != tt.wantNum {
				bytes, _ := json.Marshal(groups)
				t.Errorf("process v2 plugins want to collect %d metrics, but got %d: %s", tt.wantNum, len(groups), string(bytes))
				return
			}
			for _, group := range groups {
				require.Len(t, group.Events, 1)
				metric, ok := group.Events[0].(*models.Metric)
				require.True(t, ok)
				assert.NotEmpty(t, metric.GetName())
				bytes, _ := json.Marshal(metric)
				fmt.Printf("got metrics: %s\n", string(bytes))
			}
		})
	}
}
