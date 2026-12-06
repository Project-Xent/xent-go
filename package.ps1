param([string]$Version = "")
$ErrorActionPreference = "Stop"
Push-Location $PSScriptRoot
try {
    $dist = if ($env:XENT_DIST) { $env:XENT_DIST } else { "..\fluxent\build\dist" }
    if (-not $Version) {
        if ($env:XENT_VERSION) {
            $Version = $env:XENT_VERSION
        } else {
            $m = Select-String -Path ..\fluxent\xmake.lua -Pattern 'set_version\(os\.getenv\("XENT_VERSION"\)\s+or\s+"([^"]+)"\)'
            $Version = $m.Matches[0].Groups[1].Value
        }
    }
    $incSrc = "$dist\xent-$Version-x86_64-windows-gnu\include"
    if (-not (Test-Path $incSrc)) { throw "Missing $incSrc" }
    if (Test-Path include) { Remove-Item -Recurse -Force include }
    Copy-Item -Recurse $incSrc include
    foreach ($pair in @(@("windows_amd64", "x86_64"), @("windows_arm64", "arm64"))) {
        $srcLib = "$dist\xent-$Version-$($pair[1])-windows-gnu\lib"
        if (-not (Test-Path "$srcLib\libxent.a")) { throw "Missing $srcLib\libxent.a" }
        $dstLib = "lib\$($pair[0])"
        New-Item -ItemType Directory -Force $dstLib | Out-Null
        Copy-Item "$srcLib\*.a" $dstLib -Force
    }
} finally {
    Pop-Location
}
