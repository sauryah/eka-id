@echo off
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0setup.ps1"
if %ERRORLEVEL% NEQ 0 (
    echo Setup failed with error %ERRORLEVEL%.
    pause
    exit /b %ERRORLEVEL%
)
pause
