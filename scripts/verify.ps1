#Requires -Version 5.1
Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

$RepoRoot = Resolve-Path (Join-Path $PSScriptRoot "..")
Push-Location $RepoRoot

function Invoke-Step {
  param(
    [Parameter(Mandatory)] [string]$Name,
    [Parameter(Mandatory)] [scriptblock]$Action
  )
  Write-Host "`n==> $Name" -ForegroundColor Cyan
  & $Action
  if ($LASTEXITCODE -ne 0) {
    throw "Step failed ($LASTEXITCODE): $Name"
  }
}

try {
  Invoke-Step "Go vet (native)" {
    go vet ./cmd/... ./internal/...
  }

  Invoke-Step "Go tests" {
    $hasGcc = $null -ne (Get-Command gcc -ErrorAction SilentlyContinue)
    if ($hasGcc) {
      go test -race -count=1 ./cmd/... ./internal/...
    } else {
      Write-Host "    (note: gcc not on PATH; running without -race locally — Linux CI enforces -race)" -ForegroundColor Yellow
      go test -count=1 ./cmd/... ./internal/...
    }
  }

  Invoke-Step "Go native binary builds (server + arena)" {
    New-Item -ItemType Directory -Force -Path (Join-Path $RepoRoot "bin") | Out-Null
    go build -o (Join-Path $RepoRoot "bin/shicho-server.exe") ./cmd/server
    go build -o (Join-Path $RepoRoot "bin/shicho-arena.exe") ./cmd/arena
  }

  Invoke-Step "Go WASM build + wasm_exec.js sync" {
    $publicDir = Join-Path $RepoRoot "web/public"
    New-Item -ItemType Directory -Force -Path $publicDir | Out-Null

    $prevGOOS = $env:GOOS
    $prevGOARCH = $env:GOARCH
    try {
      $env:GOOS = "js"
      $env:GOARCH = "wasm"
      go build -o (Join-Path $publicDir "shicho.wasm") ./cmd/wasm
      if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    } finally {
      $env:GOOS = $prevGOOS
      $env:GOARCH = $prevGOARCH
    }

    $goroot = (go env GOROOT).Trim()
    $wasmExecCandidates = @(
      (Join-Path $goroot "lib/wasm/wasm_exec.js"),
      (Join-Path $goroot "misc/wasm/wasm_exec.js")
    )
    $wasmExec = $wasmExecCandidates | Where-Object { Test-Path $_ } | Select-Object -First 1
    if (-not $wasmExec) {
      throw "Could not locate wasm_exec.js in GOROOT ($goroot)"
    }
    Copy-Item -Force $wasmExec (Join-Path $publicDir "wasm_exec.js")
  }

  Push-Location (Join-Path $RepoRoot "web")
  try {
    Invoke-Step "Web typecheck (tsc --noEmit)" {
      npm run typecheck
    }
    Invoke-Step "Web lint (eslint)" {
      npm run lint
    }
    Invoke-Step "Web unit & contract tests (vitest)" {
      npm run test
    }
    Invoke-Step "Web production build (vite build)" {
      npm run build
    }
  } finally {
    Pop-Location
  }

  Write-Host "`nALL VERIFICATION GATES PASSED" -ForegroundColor Green
} finally {
  Pop-Location
}
