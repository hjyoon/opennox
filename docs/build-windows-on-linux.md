# Building for Windows on Linux

Use Git and [Go 1.27.5](../toolchain/README.md) on Linux or WSL.
Run these commands from the root of a clean checkout. Leave `GOOS` and `GOARCH`
unset so the builder itself runs on Linux. Its `-os` and `-arch` flags select
`windows/amd64` for the four products.

```sh
CGO_ENABLED=0 ./scripts/go.sh -C src run ./internal/noxbuild \
  -go=../scripts/go.sh -os=windows -arch=amd64 -o=../build/windows-amd64 \
  client client-hd server server-hd
CGO_ENABLED=0 ./scripts/go.sh -C src run ./internal/noxbuild -go=../scripts/go.sh -verify \
  ../build/windows-amd64/opennox.exe ../build/windows-amd64/opennox-hd.exe \
  ../build/windows-amd64/opennox-server.exe ../build/windows-amd64/opennox-server-hd.exe
```

The [metadata check](../toolchain/README.md#빌드-검증) reads the Windows binaries
on the build host. To run them, follow the [Windows runtime and packaging instructions](build-windows.md#running).
