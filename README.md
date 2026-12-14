<p align="center" style="font-size:32pt;font-style:bold">
    <img src="docs/images/logo.png" width=400>
</p>
<p align="center" style="font-size:12pt;font-style:bold">
    <b>OpenNox</b> is an open-source community collaboration project extending the Nox engine. 
</p>
<p align="center">
    <a href="https://github.com/opennox/opennox/actions"><img alt="OpenNox Build Status (dev)" src="https://github.com/opennox/opennox/actions/workflows/build-and-release.yml/badge.svg"></a>
    <a href="https://www.gnu.org/licenses/gpl-3.0.en.html"><img alt="OpenNox license" src="https://img.shields.io/github/license/opennox/opennox?style=flat"></a>
    <br>
    <a href="https://www.patreon.com/opennox"><img alt="OpenNox on Patreon" src="https://img.shields.io/badge/patreon-Support%20us-blue?logo=patreon&logoColor=white&style=flat"></a>
    <a href="https://discord.gg/HgDUeXhAyW"><img alt="OpenNox on Discord" src="https://img.shields.io/badge/discord-OpenNox-blue?logo=discord&logoColor=white&style=flat"></a>
    <a href="https://matrix.to/#/#opennox:nwca.xyz"><img alt="OpenNox on Matrix" src="https://img.shields.io/badge/matrix-%23opennox-blue?logo=matrix&logoColor=white&style=flat"></a>
</p>

## Features

OpenNox supports all vanilla Nox features. You should be able to complete the campaign and play online with OpenNox.
If something doesn't work, please [open an issue](https://github.com/opennox/opennox/issues/new/choose).

For a list of new features see [this page](https://opennox.github.io/docs/opennox/features/index.html).

### Game language

With both `lang/en/nox.csf` and `lang/ko/nox.csf` in the Nox data directory, Options offers English and Korean. English is the default. The display language changes when you select it.

To use the Windows Nox default font, copy the `default.fnt` next to the Windows installation's `GAME.EXE` to the OpenNox data directory as `default-nox.fnt`. With English selected, choose **Original** for the four Windows Nox bitmap fonts or **Gulim** for the standard OpenNox font catalog. The setting takes effect immediately and is saved in `game.english_font`.

### Reporting a problem

Portable bundles can include the [diagnostic launchers](./scripts/portable) alongside the game executables. Extract the portable bundle and open `OpenNox-Diagnostics.command` on macOS, `OpenNox-Diagnostics.bat` on Windows, or `OpenNox-Diagnostics.sh` on Linux. Reproduce the problem and close the game. The launcher shows the path to `opennox-diagnostics.zip`. Review the report before sharing it with the steps to reproduce the problem. For a hang, the session folder shown by the launcher already contains the logs written so far.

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

<a href="https://github.com/opennox/opennox/releases"><img alt="OpenNox releases" src="https://img.shields.io/github/downloads/opennox/opennox/total?style=flat&label=releases"></a>
<a href="https://snapcraft.io/opennox"><img alt="OpenNox Snap package" src="https://img.shields.io/badge/snap-Install-green?logo=snapcraft&logoColor=white&style=flat"></a>

### Release
All release builds are made from the `dev` branch. Recent OpenNox releases can be found [here](<https://github.com/opennox/opennox/releases>).

Linux releases are also available in `stable` channel of our [Snap package](https://snapcraft.io/opennox).

Packages for Arch Linux are available on the AUR: <a href="https://aur.archlinux.org/packages/opennox"><img alt="AUR opennox package" src="https://img.shields.io/aur/version/opennox?style=flat&label=opennox&logo=archlinux"></a> <a href="https://aur.archlinux.org/packages/opennox-bin"><img alt="AUR opennox-bin package" src="https://img.shields.io/aur/version/opennox-bin?style=flat&label=opennox-bin&logo=archlinux"></a>

### Nightly
On each commit, an automated build of the `dev` branch is uploaded.
These builds contain all the latest merged features, but are not yet considered stable for release.
These builds are to help provide an insight to what the next release will contain and should only be used for active playtesting purposes **only**.

Linux nightly builds are also available in `edge` channel of our [Snap package](https://snapcraft.io/opennox).

A package for Arch Linux is available on the AUR: <a href="https://aur.archlinux.org/packages/opennox-git"><img alt="AUR opennox-git package" src="https://img.shields.io/aur/version/opennox-git?style=flat&label=opennox-git&logo=archlinux"></a>

## Build OpenNox
**NOTE: This section is only for people who wish to build the source code locally.**

This porting branch requires exactly Go 1.27.5. Use `./scripts/go.sh` on macOS/Linux or `scripts\\go.ps1` on Windows; see [the toolchain policy](./toolchain/README.md), [the source baseline](./toolchain/BASELINE-linux-386.md), [the private-data oracle policy](./toolchain/oracle/README.md), and [the live portability inventory](./toolchain/PORTING-INVENTORY.md). The POSIX wrapper prefers an already-installed goenv 1.27.5 unless `GO` explicitly selects another executable; it does not change the global goenv version.

For the local reference copy used by this branch, `make oracle-test` first verifies every path, size, and SHA-256 in the private Nox data tree and then runs the implemented semantic comparisons. Original assets remain outside this repository.

### Supported platforms

| OS | Go architecture | Priority | Use |
| --- | --- | --- | --- |
| Windows | `amd64` | Highest | Main Windows gaming PCs |
| macOS | `arm64` | Highest | Apple Silicon |
| Linux | `amd64` | Highest | PCs and servers |
| Linux | `arm64` | High | ARM servers and single-board computers |
| macOS | `amd64` | Standard | Intel Macs |
| Linux | `386` | Standard | Comparison with the original 32-bit engine |
| Windows | `arm64` | Standard | Windows on ARM |

The release workflow builds and starts the client, HD client, dedicated server,
and HD server for each supported target. Linux/386 builds remain available
as CI artifacts and through `make test-linux-386`. The product builder uses
`CGO_ENABLED=0` on each supported platform. The desktop client loads SDL2
and OpenAL at runtime, and Windows release archives bundle their runtime
libraries. The dedicated server does not load the desktop libraries.

For native ABI comparisons, pass `-cgo` to the product builder and verifier.
Pass `-cc` and `-cxx` with `-cgo` when a cross-compiler is needed. The
`-safe` diagnostic build still uses the CGo allocator for C sanitizers.

### Multiplayer build variants

The normal client and dedicated server use the vanilla protocol. The HD client uses a separate high-resolution protocol and requires an HD host; normal and HD peers intentionally reject each other. To build the matching HD dedicated server on Apple Silicon:

```sh
./scripts/go.sh -C src run ./internal/noxbuild \
  -go=../scripts/go.sh -os=darwin -arch=arm64 -o=../build server-hd
```

This adds `build/opennox-server-hd`; run it with the same data/configuration options as `opennox-server`. `server-highres` is an alias. The existing default build still produces the normal client, HD client and normal dedicated server. The HD server is opt-in, and neither protocol's version checks are bypassed.

Server discovery retains the exact UDP protocol version through listing, ping refresh and selection. A received version takes precedence over lobby resolution hints, including zero or an unknown version. Entries without a UDP version retain the resolution-based fallback; the lobby's product-version string is separate from this wire value.

### Local GUI regression tests

`scripts/run-headless-gui-e2e.sh` builds the native client and runs a scenario with isolated saves and configuration. Playback defaults to a deterministic headless screen. To exercise the SDL/OpenGL window and presentation on a desktop session, opt in explicitly:

```sh
NOX_E2E_SEAT=sdl scripts/run-headless-gui-e2e.sh \
  /path/to/nox scripts/e2e/host-game-objective-modes.yaml /tmp/opennox-sdl-e2e
```

Set `NOX_E2E_CLIENT_TARGET=client-hd` to test the HD client. Scripted clicks retain the existing 1024×768 reference-screen coordinates and adapt to canvas size, window scaling, letterboxing, and Retina displays; raw recorded events keep their original coordinates. SDL mode requires the platform's native graphics dependencies and access to the desktop window service. The default test driver disables audio; E2E audio-handle tests do not verify hardware sound playback.

The Solo quickbar scenarios verify the real keyboard-to-incantation path, not just the target-mode indicator:

```sh
NOX_E2E_SEAT=headless NOX_E2E_AUDIO=mock scripts/run-headless-gui-e2e.sh \
  /path/to/nox scripts/e2e/solo-wizard-quickbar-buff.yaml /tmp/opennox-quickbar-wizard
```

Use `solo-conjurer-quickbar-buff.yaml` with a separate output directory for Protection from Poison; the Wizard scenario covers Haste and Protection from Fire. Each uses stock book-award insertion, the default self-target bit, a real nugget click to switch targets, and a real spell shortcut. Observations check incantation progress, one stock mana debit, server/client buffs, HUD mana, an unaffected control NPC, preserved quickbar entries, and natural expiry. The explicit starting fixtures are a book award and two ordinary waiting NPCs; these tests do not inject casts, target pointers, mana, or buff timers. They do not establish all spell damage, movement-speed effects, autonomous combat AI, or hardware audio behavior. See [the verification record](toolchain/PORTING-INVENTORY.md#실제-단축키-입력의-자기타인-시전과-자연-만료-회귀).

`host-game-spell-unit-matrix.yaml` checks nine spell families in all six directions between players, ordinary monsters, and scripted NPCs (54 cases). Run it with the same headless/mock wrapper; use a separate output directory and `NOX_E2E_CLIENT_TARGET=client-hd` for HD. It observes real script casts, projectile hits or duration processing, server/client HP and buffs, selected FX, natural status expiry, and unaffected casters/spectators. Position, durable health, waiting AI and ownership are explicit starting fixtures; damage, hit callbacks and network results are not injected. This is not coverage of every spell, keyboard/mana casting, autonomous AI, every campaign encounter, or hardware audio. See [the verification record](toolchain/PORTING-INVENTORY.md#세-unit-종류-사이의-스펠-피해상태자연-만료-검증).

`host-game-trap-projectile-damage.yaml` checks stock ArrowTrap1/2, Skull1..4 and Polyp against players, monsters and NPCs (21 cases). `solo-wizard-chapter8-tower-damage.yaml` checks all three victims against the untouched Wiz08e Force of Nature timer. Both use the same headless/mock wrapper and observe natural launches/collisions, server/client damage and the cloud's first poison tick. Victim placement, durable HP and waiting AI are fixtures; projectile/cast/damage/network outputs are not injected. See [the verification record](toolchain/PORTING-INVENTORY.md#arrowtrapskullpolyp와-원본-챕터8-force-of-nature-피해) for the precise limits.

`host-warrior-switch-visual.yaml` checks six on/off transitions of an original G_Crypts Spike, both secret-wall diagonals through repeated opening/closing and minimap reopening, and ordinary wall creation/deletion/pool reuse. Normal map-script enable calls and wall APIs supply inputs; the live network frame, stock SlaveDraw and actual C minimap raster supply results. The observer's position, minimap zoom and three temporary empty-grid walls are explicit fixtures; client frames/packets, secret-wall states and expected pixels are not injected. Normal and HD headless/mock runs each passed six Spike checks and 50 minimap pixel checks. This does not establish every map, remote-client topology, Windows pixel equivalence or hardware audio. See [the verification record](toolchain/PORTING-INVENTORY.md#스파이크-onoff-외형과-벽-미니맵-수명주기).

`host-wizard-plasma.yaml` checks the stock OblivionOrb's automatic pickup/equip, actual mouse attacks, damage and charge reports, and the live Plasma ray. As in the original game, releasing the attack button retains the acquired target; actual movement cancels the attack, and a second attack naturally exhausts all 250 charges. Both stops must clear the duration, ray, wand flag and native pointer sidecars. Waiting AI, placement and durable target HP are starting fixtures; casts, damage, charge changes and client packets are not injected. Use a byte-identical private copy of the YAML and `NOX_E2E_OVERRIDE=true` to keep its newly captured Screens outside the repository, with separate normal/HD output directories. Both headless/mock clients passed; this does not establish Linux runtime behavior, Windows pixel equivalence or hardware audio. See [the verification record](toolchain/PORTING-INVENTORY.md#플라즈마-지속-스펠의-native64-크래시와-충전광선-수명주기).

`solo-wizard-award-frame-pacing.yaml` checks real XP level-up, stock Haste book acquisition, and all four SetHalberd/Oblivion upgrades. It removes the E2E driver's artificial delay, enables the actual frame limiter, and measures wall time and rendered frames while simulation time is naturally paused; each reward must then finish and resume gameplay naturally. Pause flags, simulation frames, timers and render results are not injected. Use a byte-identical private YAML copy with `NOX_E2E_OVERRIDE=true`, separate normal/HD output directories, and `NOX_E2E_CLIENT_TARGET=client-hd` for HD. Both headless/mock runs passed; measured headless FPS is not a physical display or Linux runtime certification. See [the verification record](toolchain/PORTING-INVENTORY.md#레벨업새-스펠oblivion-무기-업그레이드의-일시정지-프레임-제한).

`host-game-ai-script-slot-reuse.yaml` checks native-width object and waypoint clears in reused AI slots for stock Trolls and NPCs, with both simple and linked waypoints. Production stack APIs prepare old pointer-bearing slots, public script Move/Wander APIs supply inputs, and each command then receives 64 ordinary game-update ticks. Move must naturally change position; both stages must preserve HP and live client drawables. Ownership, placement and waypoints are explicit fixtures; AI outputs, health, frames and update callbacks are not injected. Use byte-identical private YAML copies with `NOX_E2E_OVERRIDE=true`, separate headless/mock normal/HD output directories, and `NOX_E2E_CLIENT_TARGET=client-hd` for HD. Both clients passed; this does not establish autonomous target choice, every campaign script or Linux runtime behavior. See [the verification record](toolchain/PORTING-INVENTORY.md#ai-이동배회-인자-재사용-중-native64-포인터-크래시).

To verify real OpenAL playback of the original menu effects, chapter music, and speech, enable audio explicitly:

```sh
NOX_E2E_SEAT=sdl NOX_E2E_AUDIO=openal scripts/run-headless-gui-e2e.sh \
  /path/to/nox scripts/e2e/solo-warrior-native-audio.yaml /tmp/opennox-audio-e2e
```

This mode requires access to the default playback device and the complete original game assets. It checks native source allocation and hardware-consumed buffers, excluding discarded buffers and the movie player's separately managed audio. It does not assess audible quality. Movies and playback use real time, so allow several minutes. The default `NOX_E2E_AUDIO=mock` remains deterministic; do not combine `openal` with mock `NOX_E2E_AUDIO_HANDLES=true`.

The opt-in OpenAL integration tests use generated silent PCM/ADPCM on the actual default device and verify pause/resume, short-clip draining, playback accounting, and resource teardown:

```sh
cd src
NOX_TEST_OPENAL=true ../scripts/go.sh test ./legacy/client/audio/ail -run '^TestOpenAL' -count=3
```

### Linux
- [Linux](./docs/build-linux.md)
  
### Windows
- [Windows](./docs/build-windows.md)
- [Windows (on Linux)](./docs/build-windows-on-linux.md)

## Contributing
Read [CONTRIBUTING](CONTRIBUTING.md)!

The [original Nox behavior record](docs/original-differences.md) tracks confirmed differences, fixes, and open comparisons against `GAME.EXE`.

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
