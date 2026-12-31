<p align="center" style="font-size:32pt;font-style:bold">
    <img src="docs/images/logo.png" width=400>
</p>
<p align="center" style="font-size:12pt;font-style:bold">
    <b>OpenNox</b> is an open-source community collaboration project extending the Nox engine.
</p>
<p align="center">
    <a href="https://github.com/opennox/opennox/actions"><img alt="Upstream OpenNox build status" src="https://github.com/opennox/opennox/actions/workflows/build-and-release.yml/badge.svg"></a>
    <a href="https://www.gnu.org/licenses/gpl-3.0.en.html"><img alt="OpenNox license" src="https://img.shields.io/github/license/opennox/opennox?style=flat"></a>
    <br>
    <a href="https://www.patreon.com/opennox"><img alt="OpenNox on Patreon" src="https://img.shields.io/badge/patreon-Support%20us-blue?logo=patreon&logoColor=white&style=flat"></a>
    <a href="https://discord.gg/HgDUeXhAyW"><img alt="OpenNox on Discord" src="https://img.shields.io/badge/discord-OpenNox-blue?logo=discord&logoColor=white&style=flat"></a>
    <a href="https://matrix.to/#/#opennox:nwca.xyz"><img alt="OpenNox on Matrix" src="https://img.shields.io/badge/matrix-%23opennox-blue?logo=matrix&logoColor=white&style=flat"></a>
</p>

## Features

This branch ports the Nox client and dedicated server to Go. See the
[platform checks](docs/porting-completion.md) and [known differences from Nox](docs/original-differences.md)
for the scope of campaign and multiplayer testing.
If something doesn't work, please [open an issue](https://github.com/opennox/opennox/issues/new/choose).

For a list of new features see [this page](https://opennox.github.io/docs/opennox/features/index.html).

### Game language

With both `lang/en/nox.csf` and `lang/ko/nox.csf` in the Nox data directory, Options offers English and Korean. English is the default. The display language changes when you select it.

To use the Windows Nox default font, copy the `default.fnt` next to the Windows installation's `GAME.EXE` to the OpenNox data directory as `default-nox.fnt`. With English selected, choose **Original** for the four Windows Nox bitmap fonts or **Gulim** for the standard OpenNox font catalog. The setting takes effect immediately and is saved in `game.english_font`.

### Reporting a problem

Portable bundles can include the [diagnostic launchers](scripts/portable) alongside the game executables. Extract the portable bundle and open `OpenNox-Diagnostics.command` on macOS, `OpenNox-Diagnostics.bat` on Windows, or `OpenNox-Diagnostics.sh` on Linux. Reproduce the problem and close the game. The launcher shows the path to `opennox-diagnostics.zip`. Review the report before sharing it with the steps to reproduce the problem. For a hang, the session folder shown by the launcher already contains the logs written so far.

The report includes the build, OS, exit status, selected video and timing settings, and the game and process logs. The launcher prints a separate startup log if the game executable cannot be opened. For an existing installation, place `-diagnostics` before the ordinary arguments to the OpenNox executable.

`input-trace.jsonl` follows mouse button edges from the platform event and input queue through control delivery. It links local host attack and movement results and inventory pickup reports to the first submitted scene after the result. On macOS, AppKit timing is included when the native and SDL event batch can be matched. Joined games record transport submission and changes to the local player animation. Times use a common monotonic clock, in microseconds, and a frame submission measures the application's presentation call.

Cursor motion samples use `motion_id` to connect SDL movement timing, arrival in the input queue, the applied position, cursor drawing and frame submission. `press_id` identifies the latest press received when the movement was queued. Consecutive moves can share an input tick. The trace keeps the latest arrival and the movement applied to the cursor in each tick.

Standard runs write `logs/sessions/run-*/opennox.log` next to the executable. Each session keeps two four-MiB log segments and the five most recent completed sessions are retained. `-logs DIRECTORY` selects an explicit log directory. The diagnostics launcher enables mouse timing and reports frame intervals of 40 ms or longer. To enable the same measurements in a standard run, set this in `opennox.yml`.

```yaml
diagnostics:
  enabled: true
```

Use `-mouse-timing=false` or `-frame-timing=0` to disable the corresponding measurement for a run.

## Download OpenNox

To run the `port/go1.27-multiarch` branch, build this checkout.
Supply your own legally obtained Nox game data.

[Upstream releases](https://github.com/opennox/opennox/releases),
[Snap](https://snapcraft.io/opennox) and the [Arch packages](https://aur.archlinux.org/packages/opennox)
follow their own release schedules. The [changelog](CHANGELOG.md) covers upstream releases.

## Build OpenNox

Use Git and the [pinned Go 1.27.5 toolchain](toolchain/README.md).
Run the commands from the repository root. Use a clean checkout for build verification.
The [product builder](src/internal/noxbuild/main.go) compiles with `CGO_ENABLED=0` by default.
Desktop clients load SDL2 and OpenAL at runtime. Dedicated servers need neither library.

### Supported platforms

| Porting target | GOOS / GOARCH | Build instructions |
| --- | --- | --- |
| Linux x86-64 | `linux/amd64` | [Linux](docs/build-linux.md) |
| Windows x86-64 | `windows/amd64` | [PowerShell](docs/build-windows.md) or [cross-build from Linux](docs/build-windows-on-linux.md) |
| macOS on Apple silicon | `darwin/arm64` | [macOS](#macos) |

These three targets define the [porting status](docs/porting-completion.md).
Additional architectures in the [build workflow](.github/workflows/build-and-release.yml)
and [cgo ABI checks](toolchain/linux-native-ci.md) provide separate compatibility checks.

### Multiplayer build variants

| Builder target | Executable (add `.exe` on Windows) | Compatible peers |
| --- | --- | --- |
| `client` | `opennox` | Standard |
| `client-hd` | `opennox-hd` | HD |
| `server` | `opennox-server` | Standard |
| `server-hd` | `opennox-server-hd` | HD |

The standard pair uses the vanilla protocol. HD uses a separate protocol and requires an HD host.
The commands request all four products explicitly because the HD server is opt-in.
A default Windows build also produces debug clients.

### macOS

Install the desktop libraries with `brew install sdl2 openal-soft`, then build and verify.

```sh
CGO_ENABLED=0 ./scripts/go.sh -C src run ./internal/noxbuild \
  -go=../scripts/go.sh -os=darwin -arch=arm64 -o=../build/darwin-arm64 \
  client client-hd server server-hd
CGO_ENABLED=0 ./scripts/go.sh -C src run ./internal/noxbuild -go=../scripts/go.sh -verify \
  ../build/darwin-arm64/opennox ../build/darwin-arm64/opennox-hd \
  ../build/darwin-arm64/opennox-server ../build/darwin-arm64/opennox-server-hd
```

Start the client with `./build/darwin-arm64/opennox -data /path/to/Nox`.
Replace `/path/to/Nox` with the directory containing the original game data.

### Server discovery

Server discovery retains the exact UDP protocol version through listing, ping refresh and selection. A received version takes precedence over lobby resolution hints, including zero or an unknown version. Entries without a UDP version retain the resolution-based fallback; the lobby's product-version string is separate from this wire value.

### Local GUI regression tests

`scripts/run-headless-gui-e2e.sh` builds the native client and runs a scenario with isolated saves and configuration. Playback defaults to a deterministic headless screen. To exercise the SDL/OpenGL window and presentation on a desktop session, opt in explicitly:

```sh
NOX_E2E_SEAT=sdl scripts/run-headless-gui-e2e.sh \
  /path/to/nox scripts/e2e/host-game-objective-modes.yaml /tmp/opennox-sdl-e2e
```

Set `NOX_E2E_CLIENT_TARGET=client-hd` to test the HD client. Scripted clicks retain the existing 1024×768 reference-screen coordinates and adapt to canvas size, window scaling, letterboxing, and Retina displays; raw recorded events keep their original coordinates. SDL mode requires the platform's native graphics dependencies and access to the desktop window service. The default test driver disables audio; E2E audio-handle tests do not verify hardware sound playback.

For a reproducible scenario, use a separate output directory for each client and run.

```sh
NOX_E2E_SEAT=headless NOX_E2E_AUDIO=mock scripts/run-headless-gui-e2e.sh \
  /path/to/nox scripts/e2e/solo-wizard-quickbar-buff.yaml /tmp/opennox-quickbar-wizard
```

| Scenario | What it checks |
| --- | --- |
| Quickbar for [wizard](scripts/e2e/solo-wizard-quickbar-buff.yaml) and [conjurer](scripts/e2e/solo-conjurer-quickbar-buff.yaml) | Keyboard casting, target selection, mana, buffs and expiry |
| [Spell matrix](scripts/e2e/host-game-spell-unit-matrix.yaml) | Damage and status between players, monsters and NPCs |
| [Traps](scripts/e2e/host-game-trap-projectile-damage.yaml) and [tower](scripts/e2e/solo-wizard-chapter8-tower-damage.yaml) | Projectiles, damage and poison |
| [Switches and minimap](scripts/e2e/host-warrior-switch-visual.yaml) | Spike frames, secret walls and wall reuse |
| [Plasma](scripts/e2e/host-wizard-plasma.yaml) | Pickup, attack, cancellation and charge depletion |
| [Rewards](scripts/e2e/solo-wizard-award-frame-pacing.yaml) | Pause and resume during level, spell and weapon awards |
| [AI slots](scripts/e2e/host-game-ai-script-slot-reuse.yaml) | Move and Wander with reused action slots |

The scenarios set up controlled starting conditions. See the [campaign guide](scripts/e2e/campaign/README.md)
for replay coverage. Use `NOX_E2E_OVERRIDE=true` only with a private copy of the YAML when recording
new screen references. Keep the original references for comparisons.

To verify real OpenAL playback of the original menu effects, chapter music, and speech, enable audio explicitly:

```sh
NOX_E2E_SEAT=sdl NOX_E2E_AUDIO=openal scripts/run-headless-gui-e2e.sh \
  /path/to/nox scripts/e2e/solo-warrior-native-audio.yaml /tmp/opennox-audio-e2e
```

This mode requires access to the default playback device and the complete original game assets. It checks native source allocation and hardware-consumed buffers, excluding discarded buffers and the movie player's separately managed audio. It does not assess audible quality. Movies and playback use real time, so allow several minutes. The default `NOX_E2E_AUDIO=mock` remains deterministic; do not combine `openal` with mock `NOX_E2E_AUDIO_HANDLES=true`.

The opt-in OpenAL integration tests use generated silent PCM/ADPCM on the actual default device and verify pause/resume, short-clip draining, playback accounting, and resource teardown:

```sh
CGO_ENABLED=0 NOX_TEST_OPENAL=true ./scripts/go.sh -C src test ./legacy/client/audio/ail -run '^TestOpenAL' -count=3
```

## Contributing
Read the [contribution guidelines](CONTRIBUTING.md) and the [refactoring guide](docs/refactoring.md).
The [behavior record](docs/original-differences.md) tracks differences and open comparisons
against [the reference `GAME.EXE`](toolchain/oracle/README.md).

## Legal

<a href="https://www.gnu.org/licenses/gpl-3.0.en.html"><img alt="OpenNox license" src="https://img.shields.io/github/license/opennox/opennox?style=flat"></a>

This project (OpenNox) is an unofficial community collaboration project for preservation, modding and compatibility purposes.
This project has no direct affiliation with Electronic Arts Inc. and/or the "Nox" brand. "Nox" is an Electronic Arts Inc. brand. All Rights Reserved.

No assets, texts, artwork or other media from the original game(s) is included in this project.
We do not condone piracy in any way, shape or form and encourage users to legally own the original game.

The video game "Nox" is copyright © 2000 Westwood Studios. All Rights Reserved.
Westwood Studios is a trademark or registered trademark of Electronic Arts in the U.S. and/or other countries. All rights reserved.

If not specified otherwise, the source code provided in this repository is licenced under the [GNU General Public License version 3](<https://www.gnu.org/licenses/gpl-3.0.html>). Please see the accompanying LICENSE file.

OpenNox logo created by [@CCHyper](https://github.com/CCHyper) under [CC0 license](https://creativecommons.org/share-your-work/public-domain/cc0/).

OpenNox project additionally follows [C&C Remastered Modding guideline](https://www.ea.com/games/command-and-conquer/command-and-conquer-remastered/modding-faq). All changes to the project MUST follow these rules.
