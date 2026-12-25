@echo off
setlocal
set "DRIVE_ROOT=%~dp0"
set "BIN_DIR=%DRIVE_ROOT%.tools\windows-amd64"

if not exist "%BIN_DIR%\kykloi.exe" (
    echo Error: Kykloi binary for windows-amd64 not found in %BIN_DIR%
    exit /b 1
)

if exist "%BIN_DIR%\pandoc.exe" (
    set "KYKLOI_PANDOC=%BIN_DIR%\pandoc.exe"
)

if "%KYKLOI_VAULT%"=="" (
    set "KYKLOI_VAULT=%DRIVE_ROOT%"
)

"%BIN_DIR%\kykloi.exe" %*
