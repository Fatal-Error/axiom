@echo off
rem Axiom validation kit: started by double click. Everything is in kit.ps1.
if not exist "%~dp0kit.ps1" (
  echo Extract the whole zip into a folder first, then start RUN.cmd from there.
  pause
  exit /b 3
)
powershell.exe -NoProfile -ExecutionPolicy Bypass -File "%~dp0kit.ps1"
set KIT_EXIT=%ERRORLEVEL%
echo.
pause
exit /b %KIT_EXIT%
