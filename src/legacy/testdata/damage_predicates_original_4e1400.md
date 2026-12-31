# Original damage predicates at 004E1400 and 004E1470

The [primary manifest](../../../toolchain/oracle/game-exe-functions.json) records
`defaultDamageAttackQualifies_4E1400` and `defaultDamageFriendlyException_4E1470`.
The [supplement](../../../toolchain/oracle/game-exe-supplement.json) retains
the separate parent body and incoming call instructions. Run the
[manifest checks](../../../toolchain/oracle/README.md#실행-파일과-go-소스-대조)
to verify both files.

## Reference results

The unchanged original GAME.EXE SHA256 is
`0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a`.
The executed roots are `004E1400..004E146F` (112 bytes, SHA256
`0ac2ef45c5c13d020b99663c9fcac15321cdf3b825cabb3b44c746aae5a4fb73`)
and `004E1470..004E1491` (34 bytes, SHA256
`fa632520ae8b970b679dd6c5b8bd947f81f4b41d65295f6d3a26edbcb975b92e`).
All 146 bytes and 49 decoded instructions execute in each retained original
FPU run. Both leaves have zero callees or substituted external services.
Padding after the second leaf is excluded from this execution scope.

The independent chosen input set has 487 cases: 317 attack and 170 friendly.
The input producer computes no predicate return, branch or root-fault outcome.
Its compressed SHA256 is
`1f96b7f8b86e8fd9f37cd9ee8c71993b8f1c9a2093ca0e5ba9afb0586f6fdac6`;
decoded SHA256 is
`a6f5a269759c38d3e850436c5acea2b61b629a17e18fd2eb6d4c27026971be55`.
The producer and independent input were sealed before original execution.

Retained PC53 tozero `0x0e3f` and nearest `0x023f` executions produce identical
complete outputs. Each records 865 ordered heap reads, nine declared after-read
stimuli, 1050 stack reads and 45 intentional memory faults (33 attack and 12
friendly). Successful canonical integer returns are attack 128 false/156 true
and friendly 140 false/18 true. Original body instructions write no memory.
Complete 64KiB initial/final heaps and stacks, read widths/values, stimulus
writes, caller words, actual argument lists, returns, all integer registers,
fault EIP/address/width, full original image hashes and FPU certificates remain
in the canonical output and two independent proof records. Final heaps
reconstruct from declared stimuli. Stacks, caller words and the original
image remain unchanged.

| [Canonical output](damage_predicates_original_4e1400.json.gz) | SHA-256 |
| --- | --- |
| Compressed | `1148775df123f822dcc2d5b8b2d97b311edba63eeaa3fbfecb7bb07d548247b7` |
| Decoded | `81f7a5a71486d1ee3904ca9087f72b8aa4bc40d48bfeb670e592e881c97f74f3` |

The [original producer](original_damage_predicates_4e1400.py) reads the two
function records from the primary file passed with `--manifest`. The
[toward-zero](damage_predicates_original_4e1400_tozero.proof.json) and
[nearest](damage_predicates_original_4e1400_nearest.proof.json) proofs retain
the manifest hash from their original runs. That hash covers the whole file
at the time, including records outside the two tested functions.

## ABI and access order

The historical C declarations were `int sub_4E1400(int source, uint32_t* weapon)` and
`int sub_4E1470(int weapon)`. Attack reads the weapon class first when weapon
is non-null. Its WAND path conditionally reads weapon subclass, then the PE32
UseData pointer and one flags byte. Its WEAPON path conditionally reads
subclass. The fallback uses the already cached class. With no weapon it reads
source class and conditionally a source subclass byte. A null source and null
weapon fault in the raw entry; the ordinary alias's nil-guarded methods differ.
Friendly first checks weapon nil, then class and conditional subclass DWORD.
The nine stimuli retain cached class, subclass-test flags, UseData pointer and
byte-test behavior. Neither root should acquire eager reads or extra nil guards.

Exact original external widths are source class DWORD+8, source subclass
BYTE+12, weapon class DWORD+8, weapon subclass DWORD+12, UseData pointer
DWORD+736 and Wand flags BYTE+96. A DWORD access in place of either BYTE read
can introduce a protected-boundary fault even if its mask gives the same bit.

The [initial memory tests](../damage_predicates_initial_4e1400_test.go) distinguish
1,222 inaccessible field domains among 2,922 probes from the 45 faults reached
during each original execution. The [native comparisons](../damage_predicates_raw_original_4e1400_test.go)
and [Go heap tests](../damage_predicates_raw_goheap_4e1400_test.go) exercise
partial and unaligned inputs and pointer lifetime. The [original preparation
notes](https://github.com/hjyoon/opennox/blob/7336abd69dad43a4292b3bfd7d842805f7347722/src/legacy/testdata/damage_predicates_original_4e1400.md)
describe the earlier layout and fault controls.
