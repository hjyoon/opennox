# Building for Linux

This guide targets `linux/amd64`. Install Git and [Go 1.27.5](../toolchain/README.md).
Use the repository root of a clean checkout. The wrapper runs the builder on the host
and the builder selects the target. No C compiler or 32-bit development packages are required.

```sh
CGO_ENABLED=0 ./scripts/go.sh -C src run ./internal/noxbuild \
  -go=../scripts/go.sh -os=linux -arch=amd64 -o=../build/linux-amd64 \
  client client-hd server server-hd
CGO_ENABLED=0 ./scripts/go.sh -C src run ./internal/noxbuild -go=../scripts/go.sh -verify \
  ../build/linux-amd64/opennox ../build/linux-amd64/opennox-hd \
  ../build/linux-amd64/opennox-server ../build/linux-amd64/opennox-server-hd
```

## Running

The [client](../README.md#multiplayer-build-variants) loads `libSDL2-2.0.so.0` and
`libopenal.so.1`. On Debian or Ubuntu, install the runtime packages with
`sudo apt install libsdl2-2.0-0 libopenal1`. A dedicated server can run without them.

```sh
./build/linux-amd64/opennox -data /path/to/Nox
```

Use the path to your original Nox data. See [verification](../toolchain/README.md#빌드-검증)
for build metadata and [native Linux checks](../toolchain/linux-native-ci.md) for optional ABI tests.
