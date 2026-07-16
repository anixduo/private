@echo off
title ShulkerV2 - Advanced Minecraft Account Checker
echo Starting ShulkerV2...
echo.

REM Change to the script directory
cd /d "%~dp0"

REM Run the ShulkerV2 script
python "main.go"

REM Keep window open if there's an error
if %ERRORLEVEL% NEQ 0 (
    echo.
    echo Please install Go Project before running this program, else the code will fail. and guess what bitches it failed so install it fuckers
    echo Press any key to exit...
    pause >nul
)
