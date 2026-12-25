@echo off
chcp 65001 >nul
cd /d "%~dp0.."
python "%~dp0server.py" --verbose
if errorlevel 1 pause
