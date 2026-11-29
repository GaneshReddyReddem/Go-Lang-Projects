
# 
# powershell -ExecutionPolicy Bypass -File .\scripts\start-all.ps1
# ============================================================
# Library Management System - Start All
# ============================================================
# Starts Consul and all five LMS services.
#
# Startup order:
# 1. Consul
# 2. Book Service
# 3. Member Service
# 4. Borrowing Service
# 5. Auth Service
# 6. API Gateway
#
# Each component is started in a separate PowerShell window.
# The next service starts only after the previous health check
# succeeds.
# ============================================================

# Allow script execution for the current PowerShell process.
Set-ExecutionPolicy -Scope Process -ExecutionPolicy Bypass -Force

# ------------------------------------------------------------
# 1. Project configuration
# ------------------------------------------------------------

$ProjectRoot = "D:\Tenarai\lms"

# Exact Consul installation path.
$ConsulExe = "D:\Tenarai\consul_2.1.0_windows_amd64\consul.exe"

# Health-check timeout in seconds.
$HealthTimeout = 90

# Consul address.
$ConsulUrl = "http://localhost:8500"

# ------------------------------------------------------------
# 2. Check required files and applications
# ------------------------------------------------------------

Write-Host ""
Write-Host "Checking LMS prerequisites..." -ForegroundColor Cyan

if (-not (Test-Path "$ProjectRoot\go.mod")) {
    Write-Host "ERROR: LMS project not found at $ProjectRoot" -ForegroundColor Red
    exit 1
}

if (-not (Test-Path "$ProjectRoot\.env")) {
    Write-Host "ERROR: .env file is missing." -ForegroundColor Red
    Write-Host "Create .env from .env.example before starting." -ForegroundColor Yellow
    exit 1
}

if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    Write-Host "ERROR: Go is not installed or not available in PATH." -ForegroundColor Red
    exit 1
}

if (-not (Test-Path $ConsulExe)) {
    Write-Host "ERROR: Consul executable not found:" -ForegroundColor Red
    Write-Host $ConsulExe -ForegroundColor Yellow
    exit 1
}

Write-Host "Project directory: OK" -ForegroundColor Green
Write-Host "Environment file: OK" -ForegroundColor Green
Write-Host "Go installation: OK" -ForegroundColor Green
Write-Host "Consul executable: OK" -ForegroundColor Green

# ------------------------------------------------------------
# 3. Health-check function
# ------------------------------------------------------------

function Wait-ForHealth {
    param (
        [string]$Name,
        [string]$Url,
        [int]$TimeoutSeconds = 90
    )

    Write-Host ""
    Write-Host "Waiting for $Name..." -ForegroundColor Yellow
    Write-Host "Health URL: $Url" -ForegroundColor Gray

    $StopTime = (Get-Date).AddSeconds($TimeoutSeconds)

    while ((Get-Date) -lt $StopTime) {
        try {
            $Response = Invoke-WebRequest `
                -Uri $Url `
                -Method Get `
                -UseBasicParsing `
                -TimeoutSec 3

            if ($Response.StatusCode -eq 200) {
                Write-Host "$Name is healthy." -ForegroundColor Green
                return $true
            }
        }
        catch {
            # The application may still be starting.
        }

        Start-Sleep -Seconds 2
    }

    Write-Host ""
    Write-Host "ERROR: $Name did not become healthy." -ForegroundColor Red
    Write-Host "Check its PowerShell window and application logs." -ForegroundColor Yellow

    return $false
}

# ------------------------------------------------------------
# 4. Start service function
# ------------------------------------------------------------

function Start-LMSService {
    param (
        [string]$Name,
        [string]$Command,
        [string]$HealthUrl
    )

    Write-Host ""
    Write-Host "Starting $Name..." -ForegroundColor Cyan

    # Start the service in a separate PowerShell window.
    $PowerShellCommand = "Set-Location '$ProjectRoot'; $Command"

    Start-Process `
        -FilePath "powershell.exe" `
        -WorkingDirectory $ProjectRoot `
        -ArgumentList @(
            "-NoExit",
            "-ExecutionPolicy", "Bypass",
            "-Command", $PowerShellCommand
        )

    # Allow the service process to initialize.
    Start-Sleep -Seconds 2

    # Wait until the health endpoint responds successfully.
    return (Wait-ForHealth `
        -Name $Name `
        -Url $HealthUrl `
        -TimeoutSeconds $HealthTimeout)
}

# ------------------------------------------------------------
# 5. Display startup information
# ------------------------------------------------------------

Write-Host ""
Write-Host "================================================" -ForegroundColor Cyan
Write-Host "       LIBRARY MANAGEMENT SYSTEM STARTUP" -ForegroundColor Cyan
Write-Host "================================================" -ForegroundColor Cyan

# ------------------------------------------------------------
# 6. Start Consul FIRST
# ------------------------------------------------------------

Write-Host ""
Write-Host "Starting HashiCorp Consul..." -ForegroundColor Yellow

Start-Process `
    -FilePath "powershell.exe" `
    -WorkingDirectory $ProjectRoot `
    -ArgumentList @(
        "-NoExit",
        "-ExecutionPolicy", "Bypass",
        "-Command", "& '$ConsulExe' agent -dev"
    )

# Wait for Consul to become ready before starting services.
$ConsulReady = Wait-ForHealth `
    -Name "Consul" `
    -Url "$ConsulUrl/v1/status/leader" `
    -TimeoutSeconds 60

if (-not $ConsulReady) {
    Write-Host ""
    Write-Host "Startup stopped. Consul is not ready." -ForegroundColor Red
    exit 1
}

Write-Host "Consul UI: $ConsulUrl" -ForegroundColor Green

# ------------------------------------------------------------
# 7. Start Book Service
# ------------------------------------------------------------

$BookStarted = Start-LMSService `
    -Name "Book Service" `
    -Command "go run .\cmd\book-service" `
    -HealthUrl "http://localhost:8081/health"

if (-not $BookStarted) {
    exit 1
}

# ------------------------------------------------------------
# 8. Start Member Service
# ------------------------------------------------------------

$MemberStarted = Start-LMSService `
    -Name "Member Service" `
    -Command "go run .\cmd\member-service" `
    -HealthUrl "http://localhost:8082/health"

if (-not $MemberStarted) {
    exit 1
}

# ------------------------------------------------------------
# 9. Start Borrowing Service
# ------------------------------------------------------------

$BorrowingStarted = Start-LMSService `
    -Name "Borrowing Service" `
    -Command "go run .\cmd\borrowing-service" `
    -HealthUrl "http://localhost:8083/health"

if (-not $BorrowingStarted) {
    exit 1
}

# ------------------------------------------------------------
# 10. Start Auth Service
# ------------------------------------------------------------

$AuthStarted = Start-LMSService `
    -Name "Auth Service" `
    -Command "go run .\cmd\auth-service" `
    -HealthUrl "http://localhost:8084/health"

if (-not $AuthStarted) {
    exit 1
}

# ------------------------------------------------------------
# 11. Start API Gateway LAST
# ------------------------------------------------------------

$GatewayStarted = Start-LMSService `
    -Name "API Gateway" `
    -Command "go run .\cmd\api-gateway" `
    -HealthUrl "http://localhost:8080/health"

if (-not $GatewayStarted) {
    exit 1
}

# ------------------------------------------------------------
# 12. Final startup summary
# ------------------------------------------------------------

Write-Host ""
Write-Host "================================================" -ForegroundColor Green
Write-Host "       LMS STARTUP COMPLETED SUCCESSFULLY" -ForegroundColor Green
Write-Host "================================================" -ForegroundColor Green

Write-Host ""
Write-Host "Consul UI:       http://localhost:8500" -ForegroundColor Cyan
Write-Host "API Gateway:     http://localhost:8080" -ForegroundColor Cyan
Write-Host "Gateway Swagger: http://localhost:8080/swagger/index.html" -ForegroundColor Cyan
Write-Host "Book Service:    http://localhost:8081" -ForegroundColor Cyan
Write-Host "Member Service:  http://localhost:8082" -ForegroundColor Cyan
Write-Host "Borrowing:       http://localhost:8083" -ForegroundColor Cyan
Write-Host "Auth Service:    http://localhost:8084" -ForegroundColor Cyan

Write-Host ""
Write-Host "All six components passed their HTTP readiness checks." -ForegroundColor Green
Write-Host "Keep the opened PowerShell windows running." -ForegroundColor Yellow
