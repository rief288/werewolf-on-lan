@echo off
chcp 65001 >nul
cd /d "%~dp0"

echo ==========================================
echo   BUILD MA SOI LAN (werewolf-lan.exe)
echo ==========================================

set "GO_CMD=go"
where go >nul 2>nul
if errorlevel 1 (
    if exist "C:\Program Files\Go\bin\go.exe" (
        set "GO_CMD=C:\Program Files\Go\bin\go.exe"
    ) else (
        echo [LOI] Khong tim thay Go trong PATH hoac C:\Program Files\Go\bin\go.exe
        echo Vui long cai Go truoc khi build: winget install GoLang.Go
        pause
        exit /b 1
    )
)

echo.
echo [1/3] Dong bo thu vien (go mod tidy)...
"%GO_CMD%" mod tidy
if errorlevel 1 (
    echo [LOI] go mod tidy that bai!
    pause
    exit /b 1
)

echo.
echo [2/3] Chay unit test game engine...
"%GO_CMD%" test ./internal/game/...
if errorlevel 1 (
    echo [LOI] Unit test that bai!
    pause
    exit /b 1
)

echo.
echo [3/3] Build file werewolf-lan.exe...
"%GO_CMD%" build -o werewolf-lan.exe .
if errorlevel 1 (
    echo [LOI] Build that bai!
    pause
    exit /b 1
)

echo.
echo ==========================================
echo   BUILD THANH CONG!
echo   Da tao: %~dp0werewolf-lan.exe
echo ==========================================
echo.
pause
