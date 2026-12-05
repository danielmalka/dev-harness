@echo off
set "binary=%~dp0windows_amd64\dh.exe"
rem Exit 1 when the binary is missing, as bin/dh (card 374, F2). ASCII-only pt-BR text: cmd prints in the OEM code page.
if not exist "%binary%" (
  >&2 echo dh: sem o programa dh para windows_amd64; reinstale o plugin ou, no checkout do kit, rode go run ./cmd/dh build
  exit /b 1
)
"%binary%" %*
