@echo off
rem Double-click to install the bopomofo_mixed schema and redeploy Weasel.
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0install.ps1"
pause
