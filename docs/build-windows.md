# Building for Windows

This guide targets `windows/amd64`. Install Git and [Go 1.27.5](../toolchain/README.md)
with `go.exe` on `PATH`. Open PowerShell in the root of a clean checkout.
The Pure Go build needs no MinGW compiler. For Linux or WSL, use the
[cross-build instructions](build-windows-on-linux.md).

## Building

```powershell
$env:CGO_ENABLED = '0'
.\scripts\go.ps1 -C src run ./internal/noxbuild -os=windows -arch=amd64 -o=../build/windows-amd64 client client-hd server server-hd
.\scripts\go.ps1 -C src run ./internal/noxbuild -verify ../build/windows-amd64/opennox.exe ../build/windows-amd64/opennox-hd.exe ../build/windows-amd64/opennox-server.exe ../build/windows-amd64/opennox-server-hd.exe
```

## Running

Place the 64-bit SDL2 and OpenAL runtime DLLs and their dependencies beside the
[client executables](../README.md#multiplayer-build-variants). The client looks
for `SDL2.dll` and either `OpenAL32.dll` or `libopenal-1.dll`. The SDL2 compatibility
layer also requires `SDL3.dll`. The dedicated servers run without these desktop libraries.

```powershell
.\build\windows-amd64\opennox.exe -data 'C:\Games\Nox'
```

Replace the example directory with your original Nox data directory.

## Packaging

The [Windows packaging script](../scripts/bundle-windows-runtime.ps1) can copy the
runtime files from an MSYS2 CLANG64 installation. Its `bin` directory must contain
`llvm-objdump.exe`, `SDL2.dll`, `SDL3.dll`, `libopenal-1.dll` and their dependencies.
Adjust the toolchain directory for your installation.

```powershell
.\scripts\bundle-windows-runtime.ps1 -ProductDirectory .\build\windows-amd64 -ToolchainDirectory C:\msys64\clang64 -PureGoProducts
```
