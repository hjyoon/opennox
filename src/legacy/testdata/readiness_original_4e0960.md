# Original Readiness effect at 004E0960

The [primary manifest](../../../toolchain/oracle/game-exe-functions.json)
records the original 68-byte function `004E0960..004E09A3` and the callback
identity at `004E0950`. The [supplement](../../../toolchain/oracle/game-exe-supplement.json)
records the 12 NOP bytes after the function. The function compares the callback
address without invoking it. All 25 instructions ran with no external services.

## Inputs and observations

The independent generator chooses 113 inputs and computes no expected return,
fault, branch or native result. It was generated and checksum-pinned before
the original producer executed. Domains include item/null/bad/last-field,
InitData table and descriptor edge pointers, all relevant class mask bits,
eligible slots 2 and 3 versus ineligible slots 0 and 1, matching/mismatching/null/bad
callback identities, signed DWORD extremes, first-match priority and zero
strength. Independent after-read stimuli distinguish cached InitData/class,
the first slot load, live/cached callback and strength, and the decisive
post-match reload of the same modifier slot. Replacement/null/bad reloaded
descriptors have separate cases. The callback on the replacement descriptor
is deliberately not matching: a raw port must not recheck it after the reload.

Both original PC53 profiles, [toward zero](readiness_original_4e0960_tozero.proof.json)
and [nearest](readiness_original_4e0960_nearest.proof.json), produced the same bytes.
Each profile covered 113 inputs, 611 ordered reads, 29 declared stimulus writes
and 20 memory faults. The checks include initial and final heaps and stacks,
the original image, return registers, fault state and the FPU environment.
The [canonical output](readiness_original_4e0960.json.gz) occupies 2,112,989 bytes.

| Bytes | SHA-256 |
| --- | --- |
| Compressed | `140b4b826179835437332b84fe003fcd7bd2c9c0fd1733a077df847e3de13fcf` |
| Decoded | `b78afdb05c301ba79af06b2c2425adc9ec427a8132a2108c66ccd8bec61ba25b` |

## Reproduction

Use Python 3 with Capstone and Unicorn. From this directory run the
[input generator](generate_independent_readiness_4e0960.py) with `--output`
or use the [frozen inputs](readiness_independent_inputs_4e0960.json.gz).
Run the [original producer](original_readiness_4e0960.py) once per profile
with `--exe` pointing to the [reference GAME.EXE](../../../toolchain/oracle/README.md),
`--inputs` pointing to the input gzip and `--control` set to `0xe3f` or `0x23f`.
Supply new `--output` and `--proof` paths for each run.

The [raw ABI tests](../readiness_raw_original_4e0960_test.go) check the
InitData read before the null and class checks, the successful slot reload,
full callback identity and the signed 32-bit result. The ordinary gameplay
helper has its own entry guards. See the [initial memory](readiness_raw_initial_memory_4e0960.md)
and [consumer](readiness_raw_native_projection_4e0960.md) checkpoints for the native layout.
