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

// Command checkplugin verifies the Windows loader can map a packaged Go plugin
// together with its adapter. A valid Go build ID alone does not guarantee this.
package main

import (
	"log"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: checkplugin <path to GoPluginBase.dll>")
	}
	path, err := filepath.Abs(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	// Restrict dependency lookup to the package directory and Windows itself.
	// Exit the process with the library loaded. Go DLLs do not support unloading.
	handle, err := windows.LoadLibraryEx(path, 0, windows.LOAD_LIBRARY_SEARCH_DLL_LOAD_DIR|windows.LOAD_LIBRARY_SEARCH_SYSTEM32)
	if err != nil {
		log.Fatalf("load %s: %v", path, err)
	}
	for _, name := range []string{"InitPluginBaseV2", "LoadPipeline", "UnloadPipeline", "StopAllPipelines"} {
		if _, err := windows.GetProcAddress(handle, name); err != nil {
			log.Fatalf("resolve %s in %s: %v", name, path, err)
		}
	}
}
