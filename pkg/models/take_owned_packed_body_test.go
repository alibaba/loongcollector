// Copyright 2023 iLogtail Authors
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

package models

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTakeOwnedPackedLogBody(t *testing.T) {
	for _, test := range []struct {
		name      string
		expose    func(*Log, []byte)
		wantTaken bool
	}{
		{
			name: "single owned body", expose: func(log *Log, body []byte) { SetOwnedLogBody(log, body) },
			wantTaken: true,
		},
		{
			name: "borrowed body", expose: func(log *Log, body []byte) { log.SetBody(body) },
		},
		{
			name: "body read", expose: func(log *Log, body []byte) {
				SetOwnedLogBody(log, body)
				log.GetBody()
			},
		},
		{
			name: "map exposed before owned body", expose: func(log *Log, body []byte) {
				log.Contents.Iterator()
				SetOwnedLogBody(log, body)
			},
		},
		{
			name: "packed row with additional field", expose: func(log *Log, body []byte) {
				SetOwnedLogBody(log, body)
				log.Contents.Add("other", "unchanged")
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			log := NewLogWithOrderedContents(1)
			body := []byte("message")
			test.expose(log, body)
			length := log.Contents.Len()
			takenBody, ok := TakeOwnedPackedLogBody(log.Contents)
			require.Equal(t, test.wantTaken, ok)
			if ok {
				require.False(t, log.Contents.Contains(BodyKey))
				require.Same(t, &body[0], &takenBody[0])
			} else {
				require.Equal(t, length, log.Contents.Len())
				require.Equal(t, body, log.GetBody())
			}
		})
	}
}
