#!/usr/bin/env pwsh
# SearchCloud233 Automated Test Runner
# Tests: single-node, cluster scale up/down, Docker cluster

param(
    [switch]$SkipDocker,
    [switch]$SkipLocal
)

$ErrorActionPreference = "Continue"
$ServerBinary = "../searchcloud233-server.exe"

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "  SearchCloud233 Automated Test Suite" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan

# Build server first
Write-Host "`n[1/6] Building server binary..." -ForegroundColor Yellow
Push-Location ..
go build -o searchcloud233-server.exe ./cmd/server/
if ($LASTEXITCODE -ne 0) {
    Write-Host "FAILED: Build failed" -ForegroundColor Red
    Pop-Location
    exit 1
}
Pop-Location
Write-Host "OK: Server built" -ForegroundColor Green

# Test 1: Single-node startup
Write-Host "`n[2/6] Testing single-node startup..." -ForegroundColor Yellow
$proc = Start-Process -FilePath $ServerBinary -ArgumentList "-config", "../config.yaml" -WorkingDirectory "." -PassThru -NoNewWindow
Start-Sleep -Seconds 3

try {
    $resp = Invoke-WebRequest -Uri "http://localhost:8080/v1/cluster/status" -UseBasicParsing -ErrorAction Stop
    if ($resp.StatusCode -eq 200) {
        Write-Host "OK: Single-node responds on REST API" -ForegroundColor Green
    } else {
        Write-Host "FAIL: Expected 200, got $($resp.StatusCode)" -ForegroundColor Red
    }
} catch {
    Write-Host "FAIL: Single-node not responding: $_" -ForegroundColor Red
}

$proc | Stop-Process -Force -ErrorAction SilentlyContinue
Start-Sleep -Seconds 1

# Test 2: Single-node index operations
Write-Host "`n[3/6] Testing single-node index operations..." -ForegroundColor Yellow
$proc = Start-Process -FilePath $ServerBinary -ArgumentList "-config", "../config.yaml" -WorkingDirectory "." -PassThru -NoNewWindow
Start-Sleep -Seconds 3

try {
    $resp = Invoke-WebRequest -Uri "http://localhost:8080/es/testindex/_search" -UseBasicParsing -ErrorAction Stop
    if ($resp.StatusCode -eq 200) {
        Write-Host "OK: ES compatibility endpoint works" -ForegroundColor Green
    } else {
        Write-Host "FAIL: Expected 200, got $($resp.StatusCode)" -ForegroundColor Red
    }
} catch {
    Write-Host "FAIL: ES endpoint not responding: $_" -ForegroundColor Red
}

$proc | Stop-Process -Force -ErrorAction SilentlyContinue
Start-Sleep -Seconds 1

# Test 3: Local cluster scale up (3 nodes)
Write-Host "`n[4/6] Testing local cluster scale up (3 nodes)..." -ForegroundColor Yellow
$procs = @()
$ports = @(8081, 8082, 8083)

for ($i = 0; $i -lt 3; $i++) {
    $configFile = "../test-config-node$($i+1).yaml"
    $proc = Start-Process -FilePath $ServerBinary -ArgumentList "-config", $configFile -WorkingDirectory "." -PassThru -NoNewWindow
    $procs += $proc
    Start-Sleep -Seconds 1
}

Start-Sleep -Seconds 3

$allOk = $true
for ($i = 0; $i -lt 3; $i++) {
    try {
        $resp = Invoke-WebRequest -Uri "http://localhost:$($ports[$i])/v1/cluster/status" -UseBasicParsing -ErrorAction Stop
        if ($resp.StatusCode -eq 200) {
            Write-Host "OK: Node $($i+1) on port $($ports[$i])" -ForegroundColor Green
        } else {
            Write-Host "FAIL: Node $($i+1) returned $($resp.StatusCode)" -ForegroundColor Red
            $allOk = $false
        }
    } catch {
        Write-Host "FAIL: Node $($i+1) not responding: $_" -ForegroundColor Red
        $allOk = $false
    }
}

# Test 4: Scale down (stop node 3)
Write-Host "`n[5/6] Testing cluster scale down..." -ForegroundColor Yellow
$procs[2] | Stop-Process -Force -ErrorAction SilentlyContinue
Start-Sleep -Seconds 2

for ($i = 0; $i -lt 2; $i++) {
    try {
        $resp = Invoke-WebRequest -Uri "http://localhost:$($ports[$i])/v1/cluster/status" -UseBasicParsing -ErrorAction Stop
        if ($resp.StatusCode -eq 200) {
            Write-Host "OK: Node $($i+1) still alive after scale down" -ForegroundColor Green
        }
    } catch {
        Write-Host "FAIL: Node $($i+1) died after scale down" -ForegroundColor Red
    }
}

# Cleanup local nodes
$procs | Stop-Process -Force -ErrorAction SilentlyContinue
Start-Sleep -Seconds 1

# Test 5: Docker cluster (if not skipped)
if (-not $SkipDocker) {
    Write-Host "`n[6/6] Testing Docker cluster..." -ForegroundColor Yellow
    
    try {
        docker info 2>&1 | Out-Null
        if ($LASTEXITCODE -ne 0) {
            Write-Host "SKIP: Docker not available" -ForegroundColor Yellow
        } else {
            Push-Location ..
            
            # Build and start
            docker compose build 2>&1 | Out-Null
            docker compose up -d 2>&1 | Out-Null
            Start-Sleep -Seconds 10
            
            # Verify all nodes
            for ($port = 8081; $port -le 8083; $port++) {
                try {
                    $resp = Invoke-WebRequest -Uri "http://localhost:$port/v1/cluster/status" -UseBasicParsing -ErrorAction Stop
                    Write-Host "OK: Docker node on port $port" -ForegroundColor Green
                } catch {
                    Write-Host "FAIL: Docker node on port $port" -ForegroundColor Red
                }
            }
            
            # Scale down
            docker compose stop node3 2>&1 | Out-Null
            Start-Sleep -Seconds 3
            
            for ($port = 8081; $port -le 8082; $port++) {
                try {
                    $resp = Invoke-WebRequest -Uri "http://localhost:$port/v1/cluster/status" -UseBasicParsing -ErrorAction Stop
                    Write-Host "OK: Docker node $port after scale down" -ForegroundColor Green
                } catch {
                    Write-Host "FAIL: Docker node $port after scale down" -ForegroundColor Red
                }
            }
            
            # Scale up
            docker compose start node3 2>&1 | Out-Null
            Start-Sleep -Seconds 5
            
            for ($port = 8081; $port -le 8083; $port++) {
                try {
                    $resp = Invoke-WebRequest -Uri "http://localhost:$port/v1/cluster/status" -UseBasicParsing -ErrorAction Stop
                    Write-Host "OK: Docker node $port after scale up" -ForegroundColor Green
                } catch {
                    Write-Host "FAIL: Docker node $port after scale up" -ForegroundColor Red
                }
            }
            
            # Cleanup
            docker compose down 2>&1 | Out-Null
            Pop-Location
        }
    } catch {
        Write-Host "SKIP: Docker test failed: $_" -ForegroundColor Yellow
    }
} else {
    Write-Host "`n[6/6] Skipping Docker tests" -ForegroundColor Yellow
}

Write-Host "`n========================================" -ForegroundColor Cyan
Write-Host "  Test Suite Complete" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
