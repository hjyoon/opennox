@echo off
setlocal
pushd "%~dp0" || exit /b 1
set "launch_log=%TEMP%\OpenNox-launch-%RANDOM%-%RANDOM%.log"
echo Diagnostic sessions are saved under "%CD%\logs\diagnostics".
"%CD%\opennox.exe" -diagnostics -data "." -config "opennox.yml" %* >"%launch_log%" 2>&1
set "launch_exit=%ERRORLEVEL%"
type "%launch_log%"
if "%launch_exit%"=="0" (
    del "%launch_log%"
) else (
    >>"%launch_log%" echo Launcher exit code: %launch_exit%
    echo Launcher log: "%launch_log%"
)
popd
pause
exit /b %launch_exit%
