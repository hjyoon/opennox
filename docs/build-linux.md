# Building for Linux

This is the main build procedure for Linux version.

## Installing Go compiler

Use the Go version pinned in `toolchain/go-version.txt`. The build wrapper can
select a matching installed goenv toolchain.

If you have the supported version in your repository, you can install Go from there (`golang` package).

Otherwise, use Snap version
```bash
sudo snap install --classic go
```
or see [official docs](https://golang.org/doc/install) for manual installation.

## Installing C compiler

```bash
sudo apt install gcc-multilib
```

## Installing other dependencies

```bash
sudo dpkg --add-architecture i386
sudo apt update
sudo apt install libsdl2-dev:i386 libopenal-dev:i386
```

## Building

```bash
cd src
../scripts/go.sh run ./internal/noxbuild -go=../scripts/go.sh
```

This should produce `opennox`, `opennox-hd` and `opennox-server` binaries.

After rebuilding for an XWIS crash, check `../scripts/go.sh version -m ./opennox`
for the `github.com/opennox/xwis` replacement under `third_party/xwis`.
Run `./opennox` to start the executable you just checked. On a clean checkout,
`../scripts/go.sh run ./internal/noxbuild -go=../scripts/go.sh -verify ./opennox`
checks both the source revision and the XWIS replacement.
