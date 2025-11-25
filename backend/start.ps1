# Backend Startup Script for Task Manager
# Run this script to start the backend server

Write-Host "🚀 Starting Task Manager Backend..." -ForegroundColor Cyan
Write-Host ""

# Add Go to PATH
$env:PATH += ";C:\Program Files\Go\bin"

# Check if Go is available
try {
    $goVersion = go version
    Write-Host "✅ Go found: $goVersion" -ForegroundColor Green
} catch {
    Write-Host "❌ Go is not installed or not in PATH" -ForegroundColor Red
    Write-Host "Please install Go from: https://golang.org/dl/" -ForegroundColor Yellow
    exit 1
}

Write-Host ""
Write-Host "📝 Starting backend server..." -ForegroundColor Cyan
Write-Host ""

# Run the backend
go run main.go


