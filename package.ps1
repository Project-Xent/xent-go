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
    python tools\mksyso.py --version $Version --dist $dist
    if ($LASTEXITCODE -ne 0) { throw "mksyso.py failed" }
    $env:CGO_ENABLED = "0"
    $env:GOOS = "windows"
    foreach ($arch in @("amd64", "arm64")) {
        $env:GOARCH = $arch
        go vet ./...
        if ($LASTEXITCODE -ne 0) { throw "go vet ($arch) failed" }
    }
} finally {
    Pop-Location
}
