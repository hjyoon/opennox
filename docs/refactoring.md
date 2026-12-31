# Refactoring OpenNox

Keep renames, type or layout changes and behavior changes in separate commits.
Follow the [contribution guidelines](../CONTRIBUTING.md) and document the
original behavior before changing it.

## Renaming

### Go names

Use a semantic Go name with the original hexadecimal address as its suffix, such as
[`ClientItemTooltip_4BF050`](../src/legacy/client_item_tooltip_runtime.go). For data, keep the original address in the name or
identify the memory region and offset together. Give structure fields descriptive
names and record their original PE32 byte offsets in comments. Preserve field
types, order, and widths on supported architectures during a rename.

Use parameter and local names that describe their roles, such as `caster` and
`remainingMana`. Check the reference binary and callers where a role is unclear.
Keep existing `//export` and callback table entries bound to their original ABI
symbols and addresses when their Go implementations are renamed.
For an existing `//export sub_...` entry, Go requires the declaration to use
the same name as the C symbol. Apply semantic names to its Go implementation,
parameters, and state, and keep the original symbol on the ABI entry.

Record confirmed behavior differences and their resolution in the
[original Nox behavior record](original-differences.md).

### Verifying original address names

Run the address verifier from the repository root with the original Nox data
directory. It checks the executable ranges and links registered addresses to
semantic Go declarations.

```sh
CGO_ENABLED=0 ./scripts/go.sh -C src run ./internal/noxoracle code-verify \
  -root ../../Nox \
  -manifest ../toolchain/oracle/game-exe-functions.json \
  -oracle-manifest ../toolchain/oracle/nox-2023-1003-01.json \
  -go-source .
```

See the [original address audit](../toolchain/oracle/README.md) for counts,
the entry discovery procedure and the limits of each check.

## Changes of the variable types

Use the [original name tables](enums.md) to check flags, equipment masks and damage types.
Check the original load, arithmetic and store widths, signedness and field
offsets before changing a type. Distinguish a PE32 address, a file offset,
an object ID and a live Go pointer. Keep fixed-width encodings in save files
and packets. Use native-width references for live objects and preserve the
mapping back to the original ABI. Check layout and round trips on the
[porting targets](../README.md#supported-platforms).

## Go regression tests

Use the pinned Go toolchain to run the regression suite without a C toolchain.

```sh
CGO_ENABLED=0 ./scripts/go.sh -C src test -count=1 -short ./...
```

`-count=1` disables the Go test-result cache. This avoids the cache's file-access
log, which reached 5.1 GiB per run in the macOS root package suite.

Tests that call a C fixture or C entry point use the `cgo` build constraint.
Shared Go fixtures and Go regression checks can run in both builds. Use the
prepared runner with `CGO_ENABLED=1` when checking the C entry points against
the original game.

For a scene with text-specific screen references, the headless test requires
a reference whose text digest matches the loaded game data. A mismatch
preserves the captured PNG. Pixel mismatches report the map, simulation frame,
canvas size, language and English font selection for comparing equivalent
captures.

A screen reference can also specify an `environment` with `map`, `width`,
`height`, `language`, and `original-english-font`. Matching environment
references take priority over text-only references. An environment can specify
`sound-effects` as `inactive`, `mock`, or `openal` to distinguish runs whose
sound playback affects the frame. A matching sound-effects reference takes
priority over an otherwise matching environment. `SCREEN CAPTURE` records
these inputs, the simulation frame, and the pixel digest.

## Native fault comparisons on macOS

The ARM64 fault verifier reads both the Mach-O symbol table and the Go function
table from the actual test executable. The prepared runner keeps these symbols
and sets up the standalone worker. Use it for a focused check.

```sh
CGO_ENABLED=1 python3 scripts/run-prepared-go-tests.py --label damage-word-fault -- \
  -count=1 -run '^TestRawDefaultDamageOrderedWordFault4E0B30$' ./legacy
```

Each original damage corpus runs 2,076 supervised children. Run each backend
with its own artifact directory and sufficient time for the full corpus.

```sh
for backend in Go C; do
  CGO_ENABLED=1 python3 scripts/run-prepared-go-tests.py --label "damage-$backend" \
    --test-timeout-seconds 2100 --suite-timeout-seconds 2400 -- \
    -count=1 -timeout=30m -run "^TestRawDefaultDamageNative${backend}Original4E0B30$" ./legacy
done
```
