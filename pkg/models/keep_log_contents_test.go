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

func TestKeepLogContentKeysPreservesOrder(t *testing.T) {
	for name, count := range map[string]int{"compact": 4, "mapped": 8} {
		t.Run(name, func(t *testing.T) {
			fields := NewOrderedLogContents(count).(*orderedLogContents)
			for _, key := range []string{"z", "a", "y", "b", "extra"} {
				fields.Add(key, []byte(key))
			}

			KeepLogContentKeys(fields, map[string]struct{}{"y": {}, "extra": {}, "z": {}})

			if count == 4 {
				require.Nil(t, fields.mapped.Load())
			} else {
				require.False(t, fields.mapped.Load().exposed.Load())
			}
			var keys []string
			for key, value := range LogContentEntries(fields) {
				keys = append(keys, key)
				require.Equal(t, []byte(key), value)
			}
			require.Equal(t, []string{"z", "y", "extra"}, keys)
		})
	}
}

func TestKeepLogContentKeysPreservesWritableMap(t *testing.T) {
	for name, fields := range map[string]LogContents{
		"ordered": NewOrderedLogContents(2),
		"map":     NewLogContents(),
	} {
		t.Run(name, func(t *testing.T) {
			fields.Add("z", "data")
			fields.Add("remove", "data")
			live := fields.Iterator()
			live["external"] = "new"
			live["remove_external"] = "data"

			KeepLogContentKeys(fields, map[string]struct{}{"z": {}, "external": {}})

			require.Equal(t, map[string]any{"z": "data", "external": "new"}, live)
			live["external"] = "edited"
			require.Equal(t, "edited", fields.Get("external"))
		})
	}
}

func TestKeepLogContentKeysRetainsExposedMapAndOrder(t *testing.T) {
	fields := NewOrderedLogContents(4)
	for _, key := range []string{"first", "middle", "discard"} {
		fields.Add(key, key)
	}
	live := fields.Iterator()
	delete(live, "first")
	live["external"] = "new"
	live["discardExternal"] = "new"

	KeepLogContentKeys(fields, map[string]struct{}{"middle": {}, "external": {}})
	require.Equal(t, map[string]any{"middle": "middle", "external": "new"}, live)
	live["first"] = "restored"
	live["discard"] = "reinserted"
	live["external"] = "edited"
	require.Equal(t, "edited", fields.Get("external"))

	var keys []string
	for key := range LogContentEntries(fields) {
		keys = append(keys, key)
	}
	// A key removed outside the filter remains a known position. The key
	// dropped by the filter is new when it is reinserted through the live map.
	require.Equal(t, []string{"first", "middle", "discard", "external"}, keys)
}
