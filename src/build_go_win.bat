@echo off
setlocal
pushd "%~dp0" || exit /b 1
powershell.exe -NoProfile -File "..\scripts\go.ps1" run ./internal/noxbuild -os=windows %*
set "result=%errorlevel%"
popd
exit /b %result%
