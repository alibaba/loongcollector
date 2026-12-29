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

# Run from a Windows host with Windows containers and VS C++ Build Tools.
[CmdletBinding()]
param(
    [ValidatePattern('^\d+\.\d+\.\d+(\.\d+)?([+-][0-9A-Za-z.-]+)?$')][string]$Version = '3.4.0',
    [switch]$WithTests,
    [switch]$Enterprise,
    [switch]$Pull,
    [switch]$StartDocker,
    [string]$Image,
    [ValidateSet('process','hyperv')][string]$Isolation = 'process',
    [string]$MinGW,
    [string]$GoProxy = 'https://proxy.golang.org,direct',
    [string]$ModuleProxy,
    [ValidateRange(1,128)][int]$Jobs = [Math]::Min(24,[Environment]::ProcessorCount)
)
$ErrorActionPreference = 'Stop'
# Server Core LTSC 2022, loongcollector-build-windows:2.1.21.
if (!$Image) {
    $Image = if ([Environment]::OSVersion.Version.Build -eq 17763 -and $Isolation -eq 'process') {
        'lc-win:2.1.21-ltsc2019'
    } else {
        $region = if ($env:RUNNER_ENVIRONMENT -eq 'github-hosted') { 'us-east-1' } else { 'cn-shanghai' }
        "sls-opensource-registry.$region.cr.aliyuncs.com/loongcollector-community-edition/loongcollector-build-windows@sha256:fd3d7987b566a3032a54f58b6013df269ad3a7609f015bfcd8827b76432e1941"
    }
}
if ($StartDocker) {
    if ((Get-Service docker).StartType -eq 'Disabled') { Set-Service docker -StartupType Manual }
    Start-Service docker
    docker info --format '{{.OSType}} {{.KernelVersion}} {{.DockerRootDir}}'
    if ($LASTEXITCODE) { throw 'Windows container engine unavailable' }
    Get-PSDrive -PSProvider FileSystem | Format-Table Name,Free
}
$root = (Resolve-Path "$PSScriptRoot/../..").Path
if ($Enterprise -and !(Test-Path "$root/tools/enterprise_plugin_overlay")) { throw 'Missing enterprise sources' }
if ($Enterprise -and !$ModuleProxy -and !$PSBoundParameters.ContainsKey('GoProxy')) {
    # Keep private modules off public proxies. A private proxy can be specified explicitly.
    $cache = if ($env:GOMODCACHE) { $env:GOMODCACHE } elseif ($env:GOPATH) {
        Join-Path ($env:GOPATH -split ';')[0] 'pkg/mod'
    } else { Join-Path $HOME 'go/pkg/mod' }
    $ModuleProxy = Join-Path $cache 'cache/download'
}
if (!$MinGW) {
    $MinGW = if (Test-Path 'C:\mingw64\bin\gcc.exe') { 'C:\mingw64' } else {
        Split-Path (Split-Path (Get-Command gcc.exe).Source)
    }
}
$vswhere = "${env:ProgramFiles(x86)}\Microsoft Visual Studio\Installer\vswhere.exe"
$vs = & $vswhere -latest -products '*' -requires Microsoft.VisualStudio.Component.VC.Tools.x86.x64 -property installationPath
if (!$vs) { throw 'Install the x64 MSVC build tools and CMake components' }
$vcVersion = (Get-Content "$vs\VC\Auxiliary\Build\Microsoft.VCToolsVersion.default.txt" -Raw).Trim()
$vc = "$vs\VC\Tools\MSVC\$vcVersion"
$cmake = "$vs\Common7\IDE\CommonExtensions\Microsoft\CMake"
$kits = "${env:ProgramFiles(x86)}\Windows Kits\10"
$sdk = Get-ChildItem "$kits\Lib" -Directory | Where-Object {
    $_.Name -match '^10\.0\.\d+\.\d+$' -and (Test-Path "$kits\bin\$($_.Name)\x64\rc.exe") -and
    (Test-Path "$($_.FullName)\um\x64\kernel32.lib") -and (Test-Path "$($_.FullName)\ucrt\x64\ucrt.lib")
} | Sort-Object { [version]$_.Name } -Descending | Select-Object -First 1 -ExpandProperty Name
if (!$sdk) { throw 'No complete Windows SDK found' }
$crt = Get-ChildItem "$vs\VC\Redist\MSVC\*\x64\Microsoft.VC*.CRT" -Directory |
    Sort-Object FullName -Descending | Select-Object -First 1 -ExpandProperty FullName
$git = Split-Path (Split-Path (Get-Command git.exe).Source)
foreach ($file in "$vc\bin\Hostx64\x64\cl.exe","$crt\msvcp140.dll","$cmake\CMake\bin\cmake.exe",
                  "$cmake\Ninja\ninja.exe","$MinGW\bin\gcc.exe","$git\cmd\git.exe") {
    if (!(Test-Path -LiteralPath $file)) { throw "Missing $file" }
}

if ($Pull) {
    docker pull $Image
    if ($LASTEXITCODE) { throw "Cannot pull $Image" }
}
$run = @('run','--rm',"--isolation=$Isolation",'-w','C:\work',
         '-v',"${root}:C:\work",'-v',"${vc}:C:\vc:ro",'-v',"${kits}:C:\kits:ro",
         '-v',"${cmake}:C:\cm:ro",'-v',"${crt}:C:\crt:ro",'-v',"${MinGW}:C:\mingw64:ro",
         '-v',"${git}:C:\git:ro",'-e',"WINDOWS_SDK=$sdk")
if ($ModuleProxy) {
    $proxy = (Resolve-Path $ModuleProxy).Path
    $run += @('--network','none','-v',"${proxy}:C:\proxy:ro")
    $GoProxy = 'file:///C:/proxy'
}
$run += @('-e',"GOPROXY=$GoProxy",$Image,'powershell.exe','-NoProfile','-File',
          'scripts\windows\build.ps1','-Version',$Version,'-Jobs',$Jobs)
if ($WithTests) { $run += '-WithTests' }
if ($Enterprise) { $run += '-Enterprise' }
Write-Host "Building $Version with $Image, MSVC $vcVersion, Windows SDK $sdk and $Jobs jobs"
docker @run
if ($LASTEXITCODE) { throw "Windows container build failed ($LASTEXITCODE)" }
