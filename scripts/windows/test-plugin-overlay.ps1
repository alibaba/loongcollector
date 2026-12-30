# Copyright 2026 iLogtail Authors
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#      http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

# Called by build.ps1 with the same Go toolchain and overlay setup as the build.
$work = Join-Path $env:TEMP ('plugin-overlay-' + [guid]::NewGuid().ToString('N'))
$proxy = $env:GOPROXY
New-Item -ItemType Directory -Path $work | Out-Null
Push-Location -LiteralPath $work
try {
    $env:GOPROXY = 'off'
    $build = 'core/build/enterprise'
    $overlay = Initialize-PluginOverlay $build
    New-Item -ItemType Directory -Path 'plugins/old','plugins/all',$overlay -Force | Out-Null
    Set-Content go.mod 'module example.invalid/fixture' -Encoding ascii
    Set-Content plugins/old/old.go 'package old' -Encoding ascii
    Set-Content plugins/all/all.go @('package all','import _ "example.invalid/fixture/plugins/old"') -Encoding ascii
    Invoke-Checked go mod tidy
    Copy-Item plugins/all/all.go "$overlay/all.go"
    $replace = @{}
    $replace[(Resolve-Path plugins/all/all.go).Path] = (Resolve-Path "$overlay/all.go").Path
    $json = @{ Replace = $replace } | ConvertTo-Json -Compress
    [IO.File]::WriteAllText((Join-Path $work "$overlay/overlay.json"), $json)
    Invoke-Checked go build "-overlay=$overlay/overlay.json" ./plugins/all

    # Reuse the workspace after removing the plugin. Leave the stale import
    # in the current overlay and both pre-migration output directories.
    Copy-Item $overlay "$build/overlay" -Recurse
    New-Item -ItemType Directory -Path output | Out-Null
    Copy-Item $overlay output/enterprise-plugin-overlay -Recurse
    Remove-Item plugins/old -Recurse -Force
    Set-Content plugins/all/all.go 'package all' -Encoding ascii
    $overlay = Initialize-PluginOverlay $build
    Invoke-Checked go mod tidy
    Copy-Item plugins/all/all.go "$overlay/all.go" -Force
    Invoke-Checked go build "-overlay=$overlay/overlay.json" ./plugins/all
    Write-Host 'Verified offline plugin removal in a reused workspace'
} finally {
    $env:GOPROXY = $proxy
    Pop-Location
    Remove-Item -LiteralPath $work -Recurse -Force
}
