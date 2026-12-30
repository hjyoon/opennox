# Code cleanup/refactoring guide

PRs that cleanup or refactor code should contain separate commits with roughly the following order: 
- [Renames](#renaming) of functions or variables.
- Changes of [variable types](#changes-of-the-variable-types) (one variable per commit).
- Changing the code of functions (one function per commit).

## Renaming

When renaming a procedure name, stick to the naming scheme:

```
<module>_<component>_<action>_<original_address>
```

Example: when renaming a procedure named `sub_112233`, it should be named as `nox_network_playerinfo_112233`, 
where `nox` is the module (other possible module names are `mix` and `unimod`), `network` is the component, 
`playerinfo` is the action, and `112233` is the original HEX address of the procedure in the original Nox binary.

In cases where there is not enough information to rename the procedure (eg the action is not clear, but the module and component are known), the action can be skipped, eg `nox_network_112233`.
Doing so helps understanding what kind of data the procedures operates on, and will aid with understanding the callers/callees.
The name can be modified further once the action is understood.

Also, make sure your IDE replaces *all* usages and not only ones under the current `#ifdef`s.

### Go names

Use a semantic Go name with the original hexadecimal address as its suffix, such as
`clientItemTooltip_4BF050`. For data, keep the original address in the name or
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

The Go source audit covers 6,253 application addresses and 13 addresses in
bundled libraries. Every address in those counts has a semantic Go declaration.
The original executable entry scan separately covers 8,118 referenced
addresses with registered names, including Windows and runtime entries.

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

## Changes of the variable types

### Changing the function argument type

Prefer to change the argument types in two steps:

First, change the type of the argument, give it a new name, and immediately assign new name to an variable with an old type and an old name:

```c
void foo(int a1, int a2) {
	// ...
}

// ->

void foo(void* ptr, int a2) {
	int a1 = ptr;
	// ...
}
```

Then rewrite the function assuming a new type.

Doing it in two steps (and two commits) allows to keep the changes to the types (that cannot lead to bugs) separate from
a function body rewrite (that may lead to bugs and may need to be reverted later).

### Changing integer variables to pointers

Changing integer variables to pointers may lead to bugs if the variable is used in the pointer arithmetic.
When doing such refactorings, follow the next steps:

1. Change the type to `void*` and try to compile. If it does, then you can continue to 3, if not...
2. Fix all compilation errors in the pointer arithmetic to include an explicit type cast to `uintptr_t`: `p + 4*a` -> `(uintptr_t)p + 4*a`.
3. Change the type of the pointer to the correct one, e.g. `char*` without changing the accesses to it.
4. Start changing the accesses. Make multiple commits to make it easier to find bugs, in case you make a typo somewhere.

The step 2 may require to make hundrends of replacements, so there are a few tips how you can do it semi-automatically.

- Instead of looking for usages of the variables, start by looking for all string matches. This will help avoid `#ifdef` issues.
- Examine the usages, find patterns. For example, for arrays you may find assignments (`*(uint32_t*)(&p) = a;`), dereferences of different kinds (`*(uint32_t*)(p + 4*a)`), etc.
- Make an automated replacement of specific patterns. Make sure to include at least one token on the right and left to replace only that specific usage pattern. For example, in `*(uint32_t*)(p + 4*a)` you should look for `(p +` and replace it with `((uintptr_t)p +`, NOT a `p` to `(uintptr_t)p`.
