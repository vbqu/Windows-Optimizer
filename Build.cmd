@echo off
setlocal
set "GOOS=windows"
set "GOARCH=amd64"
set "CGO_ENABLED=0"
cd /d "%~dp0" || exit /b 1
go test ./... || exit /b 1
go vet ./... || exit /b 1
go build -buildvcs=false -trimpath -ldflags="-H windowsgui -s -w" -o WindowsOptimizer.exe .
if errorlevel 1 exit /b 1
copy /y WindowsOptimizer.exe Setup.exe >nul
