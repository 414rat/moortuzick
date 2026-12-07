[CmdletBinding()]
param(
    [string]$GoExecutable = 'go'
)

$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest

if (-not (Get-Command $GoExecutable -CommandType Application -ErrorAction SilentlyContinue)) {
    if ($GoExecutable -eq 'go' -and (Test-Path -LiteralPath 'C:\Program Files\Go\bin\go.exe')) {
        $GoExecutable = 'C:\Program Files\Go\bin\go.exe'
    } else {
        throw 'Go was not found. Add Go to PATH or pass -GoExecutable with its full path.'
    }
}

$projectRoot = [System.IO.Path]::GetFullPath((Join-Path $PSScriptRoot '..'))
$destination = Join-Path $projectRoot 'dist/web'
$environmentNames = @('GOOS', 'GOARCH', 'CGO_ENABLED', 'GOCACHE', 'GOTMPDIR')
$previousEnvironment = @{}
foreach ($name in $environmentNames) {
    $previousEnvironment[$name] = [Environment]::GetEnvironmentVariable($name, 'Process')
}

Push-Location -LiteralPath $projectRoot
try {
    $env:GOOS = 'js'
    $env:GOARCH = 'wasm'
    $env:CGO_ENABLED = '0'
    if (-not $env:GOCACHE) {
        $env:GOCACHE = Join-Path $projectRoot '.cache/go-build'
    }
    if (-not $env:GOTMPDIR) {
        $env:GOTMPDIR = Join-Path $projectRoot '.cache/go-tmp'
    }
    New-Item -ItemType Directory -Force -Path $destination, $env:GOCACHE, $env:GOTMPDIR | Out-Null

    & $GoExecutable build -mod=readonly -trimpath -o (Join-Path $destination 'moortuzick.wasm') .
    if ($LASTEXITCODE -ne 0) {
        throw "WebAssembly compilation failed (exit code $LASTEXITCODE)."
    }

    # Use the runtime from the SDK that actually built the binary, including
    # an SDK selected by Go's automatic toolchain management.
    $goRoot = & $GoExecutable env GOROOT
    if ($LASTEXITCODE -ne 0) {
        throw 'Could not determine the Go toolchain directory.'
    }
    $runtimePath = Join-Path $goRoot 'lib/wasm/wasm_exec.js'
    if (-not (Test-Path -LiteralPath $runtimePath)) {
        $runtimePath = Join-Path $goRoot 'misc/wasm/wasm_exec.js'
    }
    Copy-Item -LiteralPath $runtimePath -Destination (Join-Path $destination 'wasm_exec.js')
    foreach ($name in @('index.html', 'game.html', 'loader.js')) {
        Copy-Item -LiteralPath (Join-Path $projectRoot "web/$name") -Destination (Join-Path $destination $name)
    }

    Write-Host "Web build: $destination"
    Write-Host 'Serve this directory over HTTP(S). Building does not start the game.'
} finally {
    foreach ($name in $environmentNames) {
        [Environment]::SetEnvironmentVariable($name, $previousEnvironment[$name], 'Process')
    }
    Pop-Location
}
