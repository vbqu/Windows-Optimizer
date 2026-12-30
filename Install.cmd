@echo off
setlocal
set "dest=%LOCALAPPDATA%\Programs\vbqu\Windows Optimizer"
set "menu=%APPDATA%\Microsoft\Windows\Start Menu\Programs"
if not exist "%~dp0WindowsOptimizer.exe" goto failed
echo Install Windows Optimizer for your account and add a Start menu launcher?
echo This replaces any previous vbqu Windows Optimizer installation.
choice /C YN
if errorlevel 2 exit /b
if not exist "%dest%" mkdir "%dest%" || goto failed
copy /y "%~dp0WindowsOptimizer.exe" "%dest%\WindowsOptimizer.exe" >nul || goto failed
copy /y "%~dp0LICENSE" "%dest%\LICENSE" >nul || goto failed
copy /y "%~dp0Windows Optimizer.cmd" "%menu%\Windows Optimizer.cmd" >nul || goto failed
start "" "%dest%\WindowsOptimizer.exe"
exit /b
:failed
echo Setup failed. Close the app and extract the entire ZIP before installing.
pause
exit /b 1
