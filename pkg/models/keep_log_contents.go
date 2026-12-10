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

import "slices"

// KeepLogContentKeys deletes fields outside keep while preserving the order
// of retained fields and any previously returned writable map.
func KeepLogContentKeys(contents LogContents, keep map[string]struct{}) {
	if c, ok := contents.(*orderedLogContents); ok {
		c.releaseBodyOwnership()
		mapped := c.mapped.Load()
		if mapped == nil {
			c.packed = slices.DeleteFunc(c.packed, func(field KeyValue[any]) bool {
				_, retained := keep[field.Key]
				return !retained
			})
			if field := c.extra; field != nil {
				if _, retained := keep[field.Key]; !retained {
					c.extra = nil
				} else if len(c.packed) < cap(c.packed) {
					c.packed = append(c.packed, *field)
					c.extra = nil
				}
			}
			return
		}
		if !mapped.exposed.Load() {
			mapped.keys = slices.DeleteFunc(mapped.keys, func(key string) bool {
				if _, retained := keep[key]; retained {
					return false
				}
				delete(mapped.values, key)
				return true
			})
			return
		}
	}
	for key := range contents.Iterator() {
		if _, retained := keep[key]; !retained {
			contents.Delete(key)
		}
	}
}
