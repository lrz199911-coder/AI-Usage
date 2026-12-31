@echo off
setlocal
cd /d "%~dp0"
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0
go build -ldflags="-s -w -H windowsgui" -o AI用量.exe .
if errorlevel 1 (
  echo Build failed.
  exit /b 1
)
echo Built AI用量.exe
endlocal
