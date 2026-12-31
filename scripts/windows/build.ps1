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

# Executed in the Windows developer image. Keep build trees between invocations.
[CmdletBinding()]
param(
    [Parameter(Mandatory)][string]$Version,
    [Parameter(Mandatory)][int]$Jobs,
    [switch]$WithTests,
    [switch]$Enterprise
)
$ErrorActionPreference = 'Stop'
function Invoke-Checked {
    param([string]$Exe)
    & $Exe @args
    if ($LASTEXITCODE) { throw "$Exe failed ($LASTEXITCODE)" }
}
# go mod tidy scans all packages under the module before the builder regenerates
# the registry. Retire pre-migration overlays even when switching editions.
function Initialize-PluginOverlay([string]$Build) {
    foreach ($legacy in 'core/build/enterprise/overlay','output/enterprise-plugin-overlay') {
        if (Test-Path -LiteralPath $legacy) { Remove-Item -LiteralPath $legacy -Recurse -Force }
    }
    return "$Build/_overlay"
}
# Docker mounts the repository at C:\work. A Windows runner checks it out under _work.
$root = (Resolve-Path -LiteralPath "$PSScriptRoot\..\..").Path
Set-Location -LiteralPath $root
$gitRoot = $root.Replace('\', '/')
$sdk = $env:WINDOWS_SDK
$env:PATH = "C:\vc\bin\Hostx64\x64;C:\kits\bin\$sdk\x64;C:\crt;C:\cm\CMake\bin;C:\cm\Ninja;C:\go\bin;C:\git\cmd;C:\mingw64\bin;$env:PATH"
$env:INCLUDE = "C:\vc\include;C:\kits\Include\$sdk\ucrt;C:\kits\Include\$sdk\shared;C:\kits\Include\$sdk\um;C:\kits\Include\$sdk\winrt"
$env:LIB = "C:\vc\lib\x64;C:\kits\Lib\$sdk\ucrt\x64;C:\kits\Lib\$sdk\um\x64"
$env:LINK = '/ignore:4099'
$env:GOFLAGS = '-buildvcs=false'
$env:GOTOOLCHAIN = 'local'
$env:CGO_ENABLED = '1'
$env:GOARCH = 'amd64'
$env:GOWORK = 'off'
$env:GOMODCACHE = "$root\core\build\_go-mod"
$env:GOCACHE = "$root\core\build\_go-build"
Invoke-Checked git config --global --add safe.directory "$gitRoot"
Invoke-Checked cl.exe
Invoke-Checked cmake --version
Invoke-Checked ninja --version
Invoke-Checked gcc --version
Invoke-Checked C:\deps\bin\protoc.exe --version
Invoke-Checked go version
if ((go env GOVERSION) -ne 'go1.26.12') { throw 'Expected Go 1.26.12' }

$edition = if ($Enterprise) { 'enterprise' } else { 'community' }
$build = "core/build/$edition"
$ut = if ($WithTests) { 'ON' } else { 'OFF' }
$business = if ($Enterprise) { 'ON' } else { 'OFF' }
$options = @('-S','core','-B',$build,'-G','Ninja','-DCMAKE_BUILD_TYPE=Release',
             '-DCMAKE_CXX_COMPILER=cl','-DCMAKE_C_COMPILER=cl','-DCMAKE_POLICY_VERSION_MINIMUM=3.5',
             '-DWITHSPL=OFF','-DENABLE_MSVC_PCH=ON','-DDEPS_ROOT=C:/deps','-Dprotobuf_BIN=C:/deps/bin/protoc.exe',
             "-DLOGTAIL_VERSION=$Version","-DENABLE_ENTERPRISE=$business","-DBUILD_LOGTAIL_UT=$ut")
Invoke-Checked cmake @options
Invoke-Checked cmake --build $build --target GoPluginAdapter --parallel $Jobs

# Use the adapter produced by this build for both cgo linking and the loader check.
$adapter = "$build/go_pipeline/GoPluginAdapter.dll"
Copy-Item $adapter pkg/logtail/ -Force
foreach ($src in 'all.go','all_debug.go','all_windows.go','all_linux.go') {
    if (Test-Path "plugins/all/$src") { Remove-Item "plugins/all/$src" }
}
if ($WithTests) { & "$PSScriptRoot/test-plugin-overlay.ps1" }
$overlay = Initialize-PluginOverlay $build
Invoke-Checked go run -mod=mod ./tools/builder "-root-dir=$gitRoot" '-modfile=go.mod'
$flags = @('-mod=mod','-buildmode=c-shared',"-ldflags=-w -X github.com/alibaba/ilogtail/pkg/config.BaseVersion=$Version")
if ($Enterprise) {
    Invoke-Checked go run -mod=mod ./tools/enterprise_plugin_overlay $overlay
    $flags += @('-tags=enterprise',"-overlay=$overlay/overlay.json")
}
$out = "$build/package"
if (Test-Path $out) { Remove-Item $out -Recurse -Force }
New-Item $out -ItemType Directory | Out-Null
Copy-Item $adapter $out
Invoke-Checked go build @flags -o "$out/GoPluginBase.dll" ./plugin_main
$plugin = go version "$out/GoPluginBase.dll"
Write-Host $plugin
if ($LASTEXITCODE -or $plugin -notmatch ':\s+go1\.26\.12$') { throw 'Unexpected Go DLL toolchain' }
Invoke-Checked go run -mod=readonly ./tools/checkplugin "$out/GoPluginBase.dll"

Invoke-Checked cmake --build $build --parallel $Jobs
if ($WithTests) {
    $headers = @(Get-Content "$build/proto-outputs.txt" | ForEach-Object { "core/protobuf/$_" })
    if (!$headers.Count) { throw 'No generated protobuf files found' }
    $times = @(Get-Item -LiteralPath $headers | ForEach-Object { $_.LastWriteTimeUtc.Ticks })
    Invoke-Checked cmake @options
    $after = @(Get-Item -LiteralPath $headers | ForEach-Object { $_.LastWriteTimeUtc.Ticks })
    if (Compare-Object $times $after -SyncWindow 0) { throw 'Reconfiguration changed identical protobuf files' }
    Invoke-Checked cmake --build $build --parallel $Jobs
    Write-Host "Unchanged timestamps on $($times.Count) protobuf files"
    # ConfigWatcher tests remove "instance_config" relative to the working
    # directory. Never run them in the tree containing subsequent test EXEs.
    $tests = @(Get-ChildItem "$build/unittest" -Recurse -File -Filter '*_unittest.exe')
    if (!$tests.Count) { throw 'No core tests found' }
    $failed = @()
    foreach ($test in $tests) {
        Write-Host "Running $($test.Name)"
        $tempDir = New-Item -ItemType Directory -Path (Join-Path $env:TEMP ([guid]::NewGuid().ToString('N')))
        Push-Location -LiteralPath $tempDir.FullName
        try {
            & $test.FullName
            if ($LASTEXITCODE) { $failed += "$($test.Name) ($LASTEXITCODE)" }
        } catch {
            $failed += "$($test.Name) ($_)"
        } finally {
            Pop-Location
            Remove-Item -LiteralPath $tempDir.FullName -Recurse -Force
        }
    }
    if ($failed.Count) { throw "Failed tests: $($failed -join ', ')" }
    Write-Host "Passed $($tests.Count) Windows test executables"
}

if ($Enterprise) {
    & .\core\windows\tools\package.ps1 -Version $Version -Build $build -Package $out
} else {
    Copy-Item "$build/loongcollector.exe" $out
    Set-Content -Encoding ascii "$out/ilogtail_config.json" '{}'
    New-Item dist -ItemType Directory -Force | Out-Null
    $zip = "dist/loongcollector-$Version.windows-amd64.zip"
    if ($WithTests) { & "$PSScriptRoot/smoke.ps1" -Package $out }
    $files = @("$out/loongcollector.exe","$out/GoPluginBase.dll","$out/GoPluginAdapter.dll","$out/ilogtail_config.json")
    $files += "$out/GoPluginBase.h"
    Compress-Archive -LiteralPath $files -DestinationPath $zip -Force
    Get-FileHash $zip
}
