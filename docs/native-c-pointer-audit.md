# Native C entry pointer audit

## C and Go boundary inventory, 2026-11-26

Source revision `817e81c75` selects all 54 top-level legacy C files
across the 38 audited operating-system, architecture, and tag profiles.
The standard compilation contains 135 function bodies in 53 files.
The safe compilation contains 142 in 54 files. Together they contain
144 definition sites for 142 symbols. Ten files contain declarations or
storage. The bodies are native adapters, including C variadic handling,
memory access, and reserved no-op callbacks. The audit identified zero
standalone game algorithms in this set of C files.

Compilers observed 490 of 496 top-level legacy headers and 18 inline
helper definitions. The other six headers belong to retained references
or had no observed product include. The macOS and Windows builds shared
4,592 matching generated cgo declarations. Platform `long` remains part
of four CRT-style file-position, file-size, and integer-parsing APIs.

`11912070d` gives the window constructor, briefing initializer, and
inventory initializer one typed callback ABI. The event code remains a
C `int`. The window pointer, event payloads, and result use native
width. The constructor test checks its initialization call and a
full-width pointer round trip. `817e81c75` corrects four diagnostic
declarations or stack-lifetime probes found while checking generated C.

The eight shared object, player, drawable, window, thing, and viewport
layout checks passed on macOS ARM64 and AMD64, native Linux ARM64, and
emulated Linux 386, ARMv7, and AMD64. The Linux 386 and ARM64 callback
tests passed, including the established PIE and high-address allocator
profile on ARM64. Windows 386, AMD64, and ARM64 built the server and
compiled the size assertions. The ARMv7 layout probe reported a linker
attribute warning for two-byte `wchar_t` and passed its comparisons.

Normal and HD completed six briefing and inventory end-to-end runs with
28 exact screen matches. The Skull guard-page oracle passed with
`cgocheck2` and `checkptr=2`. The same oracle observes an earlier
base-address access with `-race`, which a separate protected-page probe
reproduced. Other selected race tests and the forced-GC ownership replay
passed.

The initial window registration inventory recorded 82 call sites. The
follow-up traced the parser, widget, and forwarded registrations to 84
event procedures and two constructor procedures. They retain the original
addresses in the C-visible window fields. Go invokes each implementation
with its declared argument types. Signed C `int` results retain their
low 32 bits, while the pointer-returning edit procedure and constructor
procedures preserve the full word. Control payloads become window
pointers only for events that read them. The rule-list control sentinel
is handled as a scalar.

The supplied `GAME.EXE` has C `int` setter status and stores the two
procedure addresses at PE32 offsets 372 and 376. The shared structure
keeps those slots at 372 and 376 on 32-bit hosts and 464 and 472 on
64-bit hosts. The constructor signature supplies the result width for an
external initializer and an ordinary C event callback uses the signed
event signature.

The draw and tooltip inventory resolves 60 draw procedures and 16
tooltip procedures to Go implementations. Dispatch preserves the
procedure addresses and uses each implementation's typed arguments.
External C procedures take the window and draw-data pointers. The
tooltip's third argument is a 32-bit packed cursor position. The
original Nox setters write their addresses at PE32 offsets 380 and
384. The matching native offsets are 480 and 488 on 64-bit hosts.

### Memory map and MP3 follow-up

Go now exports the 12 memory-map accessors with native-width addresses
and typed C pointer results. Removing `memmap.c` brings the top-level C
file count to 53. Native callers and invalid-access termination passed
on macOS ARM64 and on Linux ARM64 with the safe profile. The Windows 386
test executable cross-compiled. On macOS the safe profile stalled
during AddressSanitizer startup at both the audit baseline and the
ported revision.

The MP3 Layer III decoder now runs in Go. The migration removed the
codec's C translation unit, header, and cgo calls from the AIL package.
The C comparisons matched 46,706 frame-synchronization inputs, 25,000
side-information inputs, 16,000 reservoir transitions, 768 hybrid
transforms and 768 polyphase synthesis inputs per tested profile, and
2,187 spectral decoding inputs with initialized scratch storage.
The 8 kHz mixed-block case preserves the packed spectral buffer geometry
with a zero-initialized Go workspace.

The supplied Nox installation's 2,383 MP3 files matched the
`f257d38b1` C-backed baseline on macOS ARM64 and Linux ARM64. Each run
checked the per-file PCM digest and sample count for 379,593,216
interleaved samples. The Go arithmetic preserves the two tested
compilers' rounding orders.

The window constructor and four callback registration functions now
export their C signatures directly from Go. Removing their forwarding
file brings the top-level legacy C file count to 52.

### Collision, minimap, and scoring exports

The two collision no-ops, the two minimap position iterators, and three
scoring entry points now export their existing signatures from Go. The
Nox executable returns immediately at the two no-op addresses. For
minimap iteration it returns the address of the object's X coordinate
or null. The native implementation takes the address of the same field
in the host layout. The Elimination and King of the Realm entry points
preserve their native object pointers, and Arena score tracking retains
its 32-bit argument.

Removing the five translation units brings the top-level legacy C file
count to 47. The default macOS ARM64 build selects 46 files with 111
function bodies. The safe profile selects all 47 files with 118
function bodies. Ten of the selected files provide data or declarations.

### Read-only C inputs

The 14 public window, image, sprite, file, equipment, countdown,
modifier, localization, and text-measurement entries now export
directly from Go. Named C pointee types retain the original `const`
qualifiers in the generated declarations. The original PE32 text
measurement reads two-byte units. Its native export uses the same
`wchar2_t` input and separate integer outputs.

The C file probe exercised binary and text opens, read-write opens,
copy, and remove, including missing paths. A 64-bit fixture supplied
native file handles above 4 GiB. The selected macOS E2E runs completed
chapter one, manual save and load, and advanced server options.
Removing `readonly_bindings.c` brings the top-level legacy C file count
to 46.

Eight more read-only input declarations now link to Go for equipment
removal, modifier disengagement, audio format data, and effect payloads.
The public dequip entry was exercised with an equipped item and owner
above 4 GiB. The Nox executable passes both pointers and flags 1 and 1
to the weapon routine, and invokes the armor routine after a zero
weapon result. The Go dispatch retains that order and the signed
32-bit result. The audio format and effect payload tests exercise the
public C entries and native layouts. Removing these four C files
leaves 42 top-level legacy C files.

### Transient ray callbacks

The four ray registry entries now export their C signatures from Go.
The registry keeps native drawable pointers and clears the occupied
slots at frame end. The Nox entry at `0x49BDD0` limits the registry
to 96 drawables. The C test fills all 96 slots with native pointers,
checks invalid inputs and full-width lookup, and verifies clearing.
The selected end-to-end cases completed chain lightning, plasma, and
the charm effect. Removing the forwarding file leaves 41 top-level
legacy C files.

### Fixed-argument localized text

The two bounded wide-formatting entries now pass typed numbers or text
directly to the Go formatter. Their C signatures retain `size_t`, a
signed C `int` for the numeric entry, and read-only two-byte input
units. The original Nox string table uses the numeric and string
formats for server limits, player names, and game notices. The C
comparisons exercise 40 combinations of formats and arguments at each
of 33 buffer capacities. They check every output word and the guards.
The floating-point formatting test reloads the original double bits for
the reference, native helper, and Go-backed entry. On 386, x87 can quiet a
signaling NaN and raise `FE_INVALID` before the formatter runs.

Removing `localized_text_abi.c` leaves 40 top-level legacy C files.
Clang counts 82 function bodies in the 39 files selected by the
standard macOS ARM64 build and 89 in the 40 files selected by the safe
profile. Ten files provide declarations or storage. The standard
function bodies include 18 C formatting routines and their helpers,
nine reserved modifier callbacks, two raw float adapters, and four
damage dispatch adapters. The other 49 forward arguments or results
between C and Go.

### Modifier callbacks

The original effect tables point their nine reserved entries at distinct
single-instruction returns. Go exports the nine symbols, the four
multiplier callbacks, and the enchantment tooltip. The C tests call the
reserved entries through distinct addresses and replay 128 multiplier
cases from the original executable with native objects and scalars. The
multiplier entries return the same address supplied by the C caller.
Go-owned attack and defense values use typed Go dispatch. The tooltip
retains the incoming byte and the native UTF-16 result pointer.

Removing `common__object__modifier.c` leaves 39 top-level legacy C files.

### Team member iteration

The two team entry points now return native membership pointers directly
from Go. The original PE32 head and next fields are at offsets 44 and 0.
The Go link tables preserve native pointer width while the C-visible
record sizes and offsets retain their layout. C tests reproduce the
original query order and check the foreign owner guards across link,
unlink, reset, and close. A pinned Go fixture verifies the same C
pointer returns after garbage collection and verifies that detach
clears the links.

### Read-only safe C services

The safe-build memory comparison, string length, and string comparison
entries now export directly from Go. The generated C declarations keep
the read-only inputs and the native `size_t` width. Four write routines
return their destination pointers on the C side.
A Linux ARM64 C caller verified empty inputs, comparison order, and
byte comparisons that extend past a zero byte.

A Go 1.27.3 callback probe wrote through its input pointer and returned
the same address. The runtime rejected the return when the Go caller
used only the cgo call's implicit pin. The same call succeeded with an
explicit `runtime.Pinner`.

The standard macOS ARM64 profile selects 38 top-level C files with 66
function bodies. The safe profile selects 39 files and 70 bodies.

### Damage flag queries

Damage, timers, and settings now use the Go flag predicates directly.
The two C entry points also export from Go with their original 32-bit
mask and result types. The Nox code at `0x40A5C0` and `0x417DA0`
returns one when the mask overlaps the stored flags. A C probe checked
seven masks including zero, multiple bits, and the signed gameplay
mask's high bit. Observer replies keep their complete word.

### Drawable light color

Both C color setters now export from Go and return the input address.
At `0x484BE0` the original code sets the packed light flag to 2 and
stores the three color words at offsets 16, 20, and 24. The native C
tests check signed inputs, a nil drawable, and an unaligned packed
record with guard bytes. Their Go-backed test buffers are pinned for
the C calls. The ColorLight end-to-end case completed its render and
cleanup checks.

Removing `client__drawable__drawdb.c` leaves 38 top-level legacy C files.

### Map generator pointer tokens

The Nox prefab routine at `0x526830` reads its list head and next link
as 32-bit fields at offsets 80 and 156. Registration and release now
take native pointers directly in Go. The C resolver receives an address
word so its pointer result preserves unregistered values. The C
lifecycle test checks a live owner, null, a released token, and the
unregistered word 1.

The prefab fixture supplies separate native buffers from Go's
high-address allocator. On Linux ARM64 the previous libc allocation
could put one or more buffers below the PE32 address range. The
assertions continue to compare original addresses and require high
addresses on 64-bit targets.

The standard macOS ARM64 build now selects 37 top-level C files with
60 function bodies. The safe build selects 38 files and 64 bodies.

### C data linkage

The `byte_*` blobs provide addressable data symbols to native C
fixtures and back the Go memory map. In a macOS ARM64 linker probe
with Go 1.27.3, an array named with `go:linkname` appeared as a local
data symbol in the Go object. Clang could not resolve an external C
array reference to it.

### Trade slots, quest score rows, and map list storage

Go allocates the two trade slot tables, the six quest score rows, and the
map list sentinel once in native memory. The trade accessor returns
distinct contiguous tables with 140-byte slots on 32-bit hosts and
144-byte slots on 64-bit hosts. The original `GAME.EXE` trade lookup at
`0x4C1910` uses 140-byte slots in order 0, 2, 1, 3.

The original win screen at `0x450770` steps through 16-byte score rows.
The native row is 16 bytes on 32-bit hosts and 24 bytes on 64-bit hosts.
The C comparator receives those native row addresses, and sorting
continues to swap whole rows including trailing padding. The standalone
C score-draw oracle defines its own fixture rows.

The map list iterator at `0x4D09B0` passes the permanent sentinel at
`0x748308` to the list service. Native C tests access the Go-owned
sentinel by pointer, use the public iterators, and verify the linked
records and end marker. Removing the two storage translation units
leaves 36 top-level legacy C files.

### Wall collision definitions

The 11 wall definitions are now stored in the Go type consumed by
circle-wall collision. The original routine reads 24-byte records
from `0x5D37B8` at `0x550068`. All 264 bytes in the supplied
`GAME.EXE` match the sealed records. The native test compares every
decoded field and replays both stock collision points for each wall
type through the production geometry.

Removing `game5_wall_data.c` leaves 35 top-level legacy C files.

### Radial damage and object velocity float entries

The public C entries for radial damage and object velocity now call Go
directly on AMD64 and ARM64. Their C declarations retain the native
pointer, float, and integer arguments. The radial damage probe preserves
both signs of signaling NaN as well as quiet NaN payloads, negative zero,
and a subnormal. The original radial damage code compares the radii
and also moves the encoded words through integer registers.

The 32-bit builds keep the C entries that forward the encoded floats as
integer words. This preserves the argument before a 386 cgo wrapper can
quiet a signaling NaN through x87. The Go callers for lifetime effects
and meteor damage call the shared radial damage service directly.

The Meteor tests compare the retired PE32 cache bytes with the separate
native cache through their actual owners. The fixtures read the retired
bytes from the blob so the safe profile's normal runtime checks still
apply to the gameplay calls.

The 64-bit default build selects 32 C files with 58 function bodies.
There are 38 fixed-signature adapters, 18 formatting or variadic
routines, and two indirect damage and sound callback frames. Eight of
the selected files provide storage. The safe tag adds one source file
with four memory write adapters. The 32-bit builds also select the two
float adapters.

### Shop inventory and viewport

Go allocates the 60 inventory cells and the shop viewport in native
memory. The C header keeps its array expression and cell accessor
through a typed storage view. The C tests check column-major addresses,
140-byte and 144-byte cell strides, and viewport identity across
initialization.

The original lookup at `0x4780A0` gates each 32-code search on the
cell's count at PE32 offset 4. The native lookup uses that same
admission field. The tests cover a zero-count cell with a drawable and
a nonempty cell with a matching code in the final slot. Removing
`client_shop_abi.c` leaves 34 top-level legacy C files.

### Variadic integer and string arguments

The Go formatter advances the caller's native argument list for
promoted integers and string pointers on 386, AMD64, ARMv7, and ARM64.
SysV AMD64 uses the general-register offset and overflow area. AAPCS64
uses the signed register-save offset and stack cursor. The Apple ARM64,
Windows, and 32-bit cursor layouts advance by one native word.

C initializes and copies the variadic list, and the floating-point
formatter advances its part of the same list. The mixed C caller
checks integer signs, full-width pointers, ten doubles, termination,
and guard bytes across the register and stack boundaries. Compiler
assertions check the size and alignment of the variadic state.

The 64-bit default profile selects 31 top-level C files with 54
function bodies. The safe profile selects 32 with 58 bodies.
The 32-bit profiles also select the two float adapters.

### Go calls for gold, player levels, and GUI settings

Go trade code and the C gold exports share the same player balance
workers. The original gold routines at `0x4FA590` and `0x4FA5D0`
update a 32-bit balance and return the protection service's result.
The native entry points still pass through that result word.

The level routine at `0x4EF410` passes kind 3, the ability number, and
the ability number minus one to the book service. Go now passes the
kind as a word to the book and calls the protection setters directly
for level updates and player-file loading. This removes six C helpers
from cgo preambles. The Go menu handlers also call the existing MOTD
cleanup, title loaders, and server settings services directly.

### CRT end pointer comparison

The retained wide-integer fixture captures errno directly after
`strtol`. A Linux ARM64 probe observed the ASan interceptor replace
the end cursor for an invalid base. The fixture checks zero consumed
units for an invalid base and compares the CRT cursor for valid bases.

### Legacy memory blob ownership

Go allocates the eight zero-initialized buffers using the native
allocator. The original base addresses, lookup order, and sizes total
4,014,405 bytes. The buffers live for the process lifetime and the
native lookup returns their full-width addresses.

Three C fixtures now use the raw storage accessor to obtain the byte
buffer and its size by the exact original base. They still compare
the storage with the mapped accessors. The supplied `GAME.EXE`
returns `0x5D5310` directly from `0x409B80` and reads buff state at
`0x5971D0` and `0x597244`. Those addresses resolve to the same
base and offset pairs in the native buffers.

Removing the C array definitions brings the top-level legacy C file
count to 33. macOS and Linux ARM64 passed the native access and retained
C comparisons. Linux ARM64 also passed the safe memory-access checks.
The Linux 386 probe passed the storage, native accessor, and
invalid-address diagnostic checks under QEMU.

### Class, color, and options pointer storage

Go holds the three animation references, the class Next button, and
the three clothing modifiers in native-width pointer slots. The
corresponding PE32 addresses in `GAME.EXE` are `0x7139E8`,
`0x713B50`, and `0x7141C0` for animation, `0x7139E4` for the
button, and `0x713B90` through `0x713B98` for the modifiers.

The animation allocator and release path still use the shared native
animation list. Its C and Go structure checks cover size, alignment,
state ID, and the four callback offsets. The native records measure
68 bytes on 32-bit hosts and 136 bytes on 64-bit hosts. The four
callback offsets are 48, 52, 56, and 60 on 32-bit hosts and 96, 104,
112, and 120 on 64-bit hosts.

Class and color teardown save the continuation before releasing the
animation and clear their slots before invoking it. The options apply
transition at `0x4AB0C0` also clears its slots. The ordinary options
close at `0x4AAA10` retains the original values after release.
Lifecycle checks use the active window and animation lists.

The options C entry and native GUI tests passed on macOS ARM64 with
`cgocheck2` and `checkptr=2`. The menu E2E runs passed for options
open, Escape and Back transitions, warrior chapter one, and NPC
equipment colors. Chapter one matched all six reference screenshots.
The selected GUI ABI tests also passed on Linux ARM64 and emulated
Linux 386. Windows 386 and AMD64 compiled the callback offset checks
in their server builds.

There are 32 top-level legacy C files. The audited 64-bit builds
select 29 files with 54 C function bodies by default and 30 files
with 58 bodies under the safe tag. The audited 32-bit builds select
two additional float adapters.

### Network log buffer

The supplied `GAME.EXE` passes the static buffer at `0x611CFC` to
its formatter from `0x413D30`. Go now formats each call into a
zero-initialized 512-byte buffer. The output is limited to 511 bytes
with a byte reserved for its terminator. The C variadic entry
initializes the native argument list and passes it to Go.

The C entry test exercises a message longer than the buffer, a
message that fills the 511-byte payload, and an ordinary log call
afterward. It compares all three strings delivered to the logger.
The tests passed on macOS ARM64 with strict pointer checks, Linux
ARM64, and emulated Linux 386.

### Windows 386 team membership replay

GitHub Actions run `45852354788` recorded 69 passing terminal events
from the retained Windows 386 test executable under `GOGC=10`.
The checker expected 66 because its list omitted the three repetitions
of `TestTeamMembershipNativePinnedGoNodes`.

The checker now includes the pinned-node test and derives the event
count from the expected identities and repetitions. The archived
native output matches all 69 events after verifying the output and
executable hashes against the run's records.

### Input binding panels and quantity dialog

The shell input panel uses the fields at `0x748140` through
`0x74815C` in `GAME.EXE`. Go holds the shell and in-game window
references and the shell animation pointer at native width.
After releasing the animation and windows, the shell transition
clears the panel and selection references before its continuation.
The in-game panel clears its capture selection when its windows
are released. The options lifecycle E2E opens and closes the shell
panel twice.

The quantity modal holds the root, child windows, drawable, eight
images, and both callbacks in Go. Its amounts and prices retain
32-bit arithmetic. The original accept and cancel calls pass a
position pointer followed by the item ID, thing type, amount, and
extra value. Native tests use real pointer addresses, force GC,
and check both callbacks against that argument order. Full modal
teardown clears the active flag with the released window references.

The C entry and retained draw tests passed on macOS ARM64 with
strict pointer checks, Linux ARM64, and emulated Linux 386. The
hosted quantity E2E matched all three reference frames with the
default mock audio setup. Enabling the optional mock audio handle
trace changed the frame hash at both revisions. The shop quantity
E2E confirmed two stock sale sound submissions and queued buffers
through OpenAL.

Removing `game3_1_abi.c` brings the top-level legacy C file count
to 31. The two input-binding C entries retain their pointer-shaped
return values.

### GAME4 map generator storage

Go allocates the map generator's shared state for the process
lifetime. Two 32-bit fields track the loaded index and the placement
status. Seven native pointers track the archive handle, path buffers,
and object, wall, waypoint, and tile lists. The C layout occupies 36
bytes on 32-bit hosts and 64 on 64-bit hosts.

The original executable uses `0x75ADF4` for the archive handle and
reads the four list heads during cleanup from `0x503F40`. The Go
workers and the native fixtures use the same live storage. The
retained C references still exercise archive seek and close, wire
record parsing, and list allocation, traversal, and release.

The decompiler-only charm-all flag had one console writer and zero
live readers. The Go charm worker applies the original spell
restrictions. The console command displays its configured messages.

The map archive and list tests passed on macOS ARM64 with strict
pointer checks, Linux ARM64, and emulated Linux 386. Windows 386
and AMD64 server cross-builds passed. Removing
`game4_native_data.c` brings the top-level legacy C file count to 30.

The audited 64-bit builds select 27 C files by default and 28 with
the safe tag. The 32-bit builds select 29 and 30, respectively.
The default builds compile 54 C function bodies on 64-bit hosts
and 56 on 32-bit hosts.

### Original tile coordinate rounding

The tile allocator at `0x5040A0` scales integer coordinates by 46.
For kind 1 the original x87 code adds 23 to the exact X product
before storing the float. The other branch adds 23 to Y after
storing and reloading the scaled Y coordinate as a float. Stores
truncate toward zero with the game's x87 control word `0x0E3F`,
set through `0x43E2C1` during startup.

GAME.EXE `0x5040A0` leaves the layer contents to the allocator before
the map reader fills them. OpenNox uses its zero-initialized allocation.

The PE32 capture covers 32 cases and 64 allocation or release calls.
Three of the six earlier C ABI coordinate pairs differed under the
game's control word. The C ABI test uses the recaptured coordinates
and checks allocation, zero-filled layers, links, and counts through
forced GC. The Pure Go capture also covers allocation failures, list
updates, and count wraparound.

### Quickbar window registry

The original selection routine at `0x45DA50` loads the row address at
offset 204 and indexes the eight-byte slots within the row. Go allocates
the separate eight-entry window registry in native memory for the
lifetime of the process. Each registry entry is 68 bytes on 32-bit
targets and 136 bytes on 64-bit targets. The registry clears each
entry after destroying its root, buttons, and nugget windows.

The C fixture populates the same registry used by the Go callbacks.
The tests check each native offset, address bits above 4 GiB on
64-bit targets, reuse of cleared slots, and the order of destruction.
The quickbar drag-out handler checks all 245 cases captured from the
original `0x45EF50` routine.

### Book, server options, and briefing storage

Go initializes the book's 12 window and image pointer slots in native
memory for the lifetime of the process. The slots occupy 48 bytes on
32-bit targets and 96 bytes on 64-bit targets. The retained C book
reference and Go use the same native slots. The local player netcode
continues to use a 32-bit unsigned value across the book, team, chat,
save, and HUD paths.

The original `0x459870` returns the address of the server rules list
head at `0x6D3B58`. The Go initializer allocates a stable head in native
memory and sets all three links to its address. The list head occupies
12 or 24 bytes, depending on pointer width. The options loader binds
the server name input as a native window pointer for child 10101.

In the original, `0x44D970` reads a 32-bit value at `0x69F408` and
sets the briefing flag when the value is nonzero. The Go audio driver
keeps the native handle and supplies the 32-bit value through the
existing callback. The dialog fallback starts at 1 and changes on the
first successful dialog read.

Removing `game2_native_data.c` leaves 29 top-level legacy C files. The
standard 64-bit build selects 26 files with 54 C function bodies. The
standard 32-bit build selects 28 files with 56 bodies. The safe tag
adds one C file and four bodies to each profile.

The remaining storage definitions are in `vardefs.c` and
`common__system__team.c`. Clang reports 676 definitions in
`vardefs.c`, including 406 `uint32_t` words, 137 window pointers and
two initialized drawing callback pointers. The team file contains nine
32-bit color cells.

| Remaining boundary | Files |
| --- | --- |
| Native variadic argument lists and host formatting | `cgo_fs.c`, `common__log.c`, `game3_2_abi.c`, `game4_3_abi.c`, `network_line_message_4d9eb0.c`, `noxstring_format_abi.c` |
| Legacy pointer, tag and scalar conversions | `client_chat_bubble_abi.c`, `client_death_feed_abi.c`, `client_render_clip_abi.c`, `common__object__armrlook.c`, `common__object__weaplook.c`, `game1_split_abi.c`, `game2_book_abi.c`, `game2_quickbar_abi.c`, `game2_server_abi.c`, `game3_class_config_options_abi.c`, `game3_map_effect_abi.c`, `game4_gold_consumers_abi.c`, `game4_map_archive_abi.c`, `game4_player_abi.c`, `gui_input_config_abi.c`, `mapgen_area_records_abi.c`, `mapgen_legacy_ptr.c` |
| Raw float argument words on 32-bit targets | `map_radial_damage_4e25b0.c`, `objects_velocity_5118a0.c` |
| Indirect damage and sound callback frames | `raw_default_damage_native_bridge_4e0b30.c` |
| AddressSanitizer memory and string wrappers | `cgo_safe.c` |

### Renderer color cells

The original color initializer at `0x4A94A0` publishes the color
pointers in the table beginning at `0x85B480`. OpenNox publishes
native-width addresses to the same table entries. The nine cells
from `common__system__team.c` now occupy 36 bytes allocated by Go
in native memory. They remain live for the process, and each
published pointer continues to refer to the cell updated through
the renderer's existing setters.

The retained C color lookup and the Go server list read each
cell after a write through its published address and a forced
garbage collection. Removing the team color storage file leaves
28 top-level C files. The standard 64-bit and 32-bit profiles
select 25 and 27 files, respectively.

### Floor render callbacks and buffer release

The original `0x481420` stores the floor tile and edge callbacks at
`0x5ACD3C` and `0x5ACD40`. Go now holds both addresses at native
width. Known callbacks dispatch directly to Go. Other callbacks use
typed C calls with a native position and image or edge pointer.
The tile callback also takes the original 16-bit tile identifier.
The edge test verifies both addresses as the loop traverses two
native nodes and checks the nil and no-edge selections.

The original `0x430EC0` clears the published floor buffer start
address before running the remaining renderer cleanup. OpenNox
clears both ends of the borrowed range when releasing the buffer.
This migration removes four storage definitions from `vardefs.c`,
leaving 672.

### Spellbook notice variants in the wizard scenario

The original CSF entry provides three phrasings for the award
notice. A rerun reached the same quickbar state and differed from
the final reference in the Force Field and Shock notices. The
wizard scenario now selects the stock notice variants visible in
the reference frame while granting those spells through the normal
network path. It restores the entries after each award and checks
the exact reference frame using the pixel digest for the English
or Korean CSF profile.

The conjurer book-default scenario selects the three stock
award notices visible in its final reference frame.

The conjurer quickbar scenario selects its award and cast notices
before entering the real input and spell paths. It checks the
self-target and other-target frames under both CSF profiles and
observes natural buff expiry.

The map download test supplies a scenario path and the default
map profile when it invokes the runner's preparation block.
The six subcases exercise the copied maps and generated ZIPs.

### Inventory window and cell storage

The original inventory constructor at `0x465E00` publishes its
root at `0x6D7BC8`. Go holds the root, the panel and its child
windows, and the font and image references. The shared root
slot, nine equipment-list heads, and 32-bit inventory mode occupy
one native allocation owned by Go.

The original lookup at `0x461EF0` advances by 148 bytes per cell.
The 21-by-4 grid keeps that stride on 32-bit targets and uses a
152-byte stride on 64-bit targets. Go allocates the grid for the
process lifetime so secondary-weapon selection and the shop still
refer to the same cells. The C test fixtures write those live cells
and verify their layouts and pointer identity.

This migration removes 17 definitions from `vardefs.c`, including
11 window pointer slots.

### Multiplayer browser windows and connection state

The browser constructor at `0x4379F0` publishes its root at
`0x69B518`. Go stores the root, server information popup,
map and region panels, and the five game-list columns at their
native pointer width. The filter and nearby-server windows use
the same typed pointers. Browser teardown at `0x43A9D0` keeps
the original order for the filter, nearby popup, detached server
popup, and root. It clears the child references after destruction.

Go keeps the connection deadline and server refresh deadline as
64-bit values and the connection error code as a 32-bit value.
The original connection loop at `0x438770` compares both words
of the deadline at `0x69B500`. The C checks cover the event payload,
window draw and listbox callback signatures. This migration removes
20 definitions from `vardefs.c`.

### Rank window storage

The original rank constructor at `0x46E870` publishes the root at
`0x6DE794`. Go holds the root and looks up the position, timer, and
lesson-limit labels in the existing rank window table. The root's
cleanup clears the table and the root slot before the window pool
can recycle their addresses.

The current and pending modes, refresh flag, and highlighted row
retain their 32-bit values and existing C entry points. Layout
calculations use the same local dimensions. This migration removes
ten definitions from `vardefs.c`.

### Character menus and options windows

The class, color, and options constructors publish their roots at
`0x7139EC`, `0x713B48`, and `0x7141AC` in the supplied executable.
Go holds those roots, the color palette and swatch controls, the
sound checkboxes, and the connection-loss windows. The class and
color screens borrow the original profile bytes through full-width
pointers. The color picker keeps the palette group and index packed
as two 16-bit values and clears its window references on close.

The retained color-matching fixture receives the same native root
as the Go entry. It compares the pointer and scalar return values,
the packed color word, and the affected controls. This migration
removes 27 definitions from `vardefs.c`.

### Room ranking distance precision

At `0x525A26` the original executable loads the two room dimensions
as floats. The products, sum, and square root stay on the x87 stack.
The accumulated distance is added at `0x525A42`, followed by the
32-bit store at `0x525A53`. The Go path uses wide intermediates on
each architecture. The C comparison checks both an empty and a
nonzero accumulator for 4,096 dimension pairs. The emulated x87
sequence matched all 8,192 stored words with 53-bit precision and
round-to-nearest.

### Server configuration windows and lists

The original constructor at `0x457500` publishes the server options
root at `0x6D3D70`. The player tab constructor at `0x456270` publishes
its root at `0x6D3A48`. Go keeps the tab controls and their two image
references and clears the borrowed controls when the options root
closes.

The options, player, filter, and objective HUD slots shared with the C
fixtures occupy 44 bytes on 32-bit targets and 88 bytes on 64-bit
targets. Go allocates those slots and the existing server access state
and player and team list heads in native memory. The fixtures use the
same live addresses as the Go handlers. This removes 26 definitions
from `vardefs.c`.

### Shop, trade, and other gameplay windows

The shop, trade, summon cage, NPC dialog, and quest game-over roots are
published at `0x6E08E4`, `0x716D80`, `0x716DDC`, `0x6E6A58`, and
`0x712930` in the supplied executable. Go stores the roots, the shop
slider, and the summon cage and command controls at native pointer
width. The trade state and summon count retain their 32-bit values.
Summon cage coordinates use signed 32-bit values through the animation.

The window pool cleanup clears borrowed controls and the selected summon
record when their owning windows are released. The quest timer reads the
same root slot as the game-over event handler. This removes 19 definitions
from `vardefs.c`.

### Advanced server and in-game options windows

The original advanced server and rule-list constructors publish their
roots at `0x715CF8` and `0x7482E4`. Go holds the roots, tab selection,
rule controls, performance window, and the in-game options and backdrop
references. The tab selection stays an unsigned 32-bit value. Window
cleanup releases the borrowed rule, object, spell, and audio controls
before the GUI allocator can recycle them. This removes 17 definitions
from `vardefs.c`.

### Quickbar controls and book details

The original quickbar constructor at `0x45E190` stores its left
control at `0x6D4938`. The book constructor at `0x45B9D0` stores its
page arrows, page icon, and reward window at `0x6D3F34` through
`0x6D3F40`. Go holds the quickbar's eight control slots and the book's
six window and animation slots in native memory. The layouts occupy
32 and 24 bytes on 32-bit targets, and 64 and 48 bytes on 64-bit
targets.

The quickbar cleanup clears each control before its address can be
reused, including a spell or trap button carrying an active drag.
The book clears its borrowed controls with the book list and clears
the separate reward window when it is released. The C fixtures use
the same live slots as the Go callbacks. This removes 14 definitions
from `vardefs.c`.

The four window and control migrations leave 522 definitions in
`vardefs.c`, including 389 unsigned 32-bit words and 22 window
pointers. The remaining window slots belong to the briefing and
escape menus, game setup, chat, vote and observer controls, status
icons, meters, and text input.

| Profile | Top-level C files selected | C function bodies |
| --- | ---: | ---: |
| AMD64 and ARM64 | 25 | 54 |
| 386 and ARM | 27 | 56 |
| AMD64 and ARM64 with `safe` | 26 | 58 |
| 386 and ARM with `safe` | 28 | 60 |

The 54 common bodies contain 38 fixed-signature conversions, 14
formatting and variadic adapters, and two indirect damage and sound
callback frames. The 386 and ARM profiles add the two float-word
adapters. The safe profiles add four memory and string adapters.

### Client status windows, meters, and chat

The original chat constructor at `0x46A730` publishes the root, entry
field, and its data at `0x6D852C` through `0x6D8534`. Go retains the two
window references and reads the data from the live entry field. The
chat active word remains 32 bits. The retained C fixture writes the
same word read by the chat callbacks.

The meter constructor at `0x4714E0` publishes the meter root at
`0x6DE878`. Go allocates the seven meter records and three potion
drawables in native memory. A meter record is 20 bytes on 32-bit
targets and 24 bytes on 64-bit targets. The draw comparisons use the
same drawable array. The three potion children are owned by the
meter window and have no independent Go callers.

Go also holds the status icons, vote controls, and PE32 IME focus
reference at native pointer width. The original vote constructor at
`0x48D000` publishes the root and two child controls at `0x6F8A94`
through `0x6F8A9C`. The window references are cleared when their
owners leave the GUI pool. This removes 17 definitions, including
13 standalone window pointers, from `vardefs.c`.

### Setup dialogs, shell windows, and briefing previews

The original help and connection constructors at `0x49C560` and
`0x49C820` store the roots at `0x7131E4` and `0x7131E8`. Their Go
slots remain addressable at native width for the C callback tests.
The shell backdrop, pause menu, message-of-the-day window and list,
and server key window clear their references through GUI pool cleanup.
The server key mode remains a 32-bit word and clears with its root.

The briefing constructor at `0x44E560` publishes the outer window and
panel at `0x69F498` and `0x69F494`. Those two slots and the preview
font occupy 12 bytes on 32-bit targets and 24 bytes on 64-bit
targets. Go holds all twelve preview drawable pointers and preserves
their existing deletion order. The C fixture and Go callbacks share
the live briefing slots.

This removes another 24 definitions from `vardefs.c`. The 481
remaining definitions include no standalone window pointer or
meter-record array.

### Renderer and meter state

The original clip save routine at `0x49F7F0` loads the active draw
data through `0x973FA8` and sets the 32-bit save flag at `0x713228`.
Go holds that flag and the native reference to the active buffer.
Video initialization still publishes both buffers in the same order.
The C clip entry retains its pointer-shaped status. Go receives and
returns the status as an integer.

Go holds the meter font reference, visibility word, animation ticks,
poison flag, colors, and item type IDs. The word and drawable fixture
calls reach the live Go-owned state. This removes 13 definitions
from `vardefs.c`, leaving 468.

### Unreferenced C storage

The C, Go, assembly, and script inventory identified 85 unused
definitions. The list includes 80 32-bit words, two 64-bit words,
and the former spawn, monster-list, and pending-owner allocator
pointers. Removing the definitions and their declarations leaves
383 variables in `vardefs.c`, including 296 `uint32_t` words.

### Numeric state accessed through Go

Go owns 182 numeric cells previously defined in `vardefs.c`.
136 are ordinary Go fields. The other 46 use native allocation so
their addresses stay valid for C calls and legacy buffer readers.
The field types preserve the previous widths and the signed connection
state read. All 22 nonzero initial values carry over, including the
32-bit all-ones sentinel read by Go as `-1`.
The ten nonzero cells with segment offsets in their names also match
the bytes at those offsets in the reference `GAME.EXE`.

There are 201 remaining definitions in `vardefs.c`.

### Spellbook, quickbar, and briefing state

Go owns another 34 cells across the spellbook, quickbar, and briefing.
The spellbook keeps the original 32-bit reward coordinates and a
native-width player reference. Quickbar drag sources and briefing
dialog names retain their native pointer types. The C comparison
fixtures access the same addresses through their storage accessors.
The live dialog service also keeps the address of the briefing
enable word.
The frozen spellbook reference and the standalone C oracles retain
their original bodies.

| Shared structure | 32-bit size | 64-bit size |
| --- | ---: | ---: |
| Spellbook state | 92 bytes | 96 bytes |
| Quickbar controls | 60 bytes | 104 bytes |
| Briefing state | 32 bytes | 48 bytes |

There are 167 remaining definitions in `vardefs.c`.

The legacy directory contains 28 production C translation units and
three comparison units outside `testdata`. The production units
contain 60 function bodies across the supported build configurations.
They implement ABI calls, C varargs and runtime services, including
four `safe` wrappers and two 32-bit adapters that preserve float bits.
The three comparison units contain 115 reference and fixture functions.

### Statistics, map generation, and startup storage

Twenty-five further numeric cells are owned by Go. Seven use native
allocation because their addresses are passed to comparison or
runtime code. The same-width initial values cover the two 64-bit
floating-point bit patterns as well as the existing 32-bit defaults.
Each standalone C comparison keeps its independent storage.

The quest statistics columns use eleven native pointers in a Go-owned
native allocation. The startup focus registration keeps two adjacent
six-byte strings with distinct addresses. Together these changes leave
140 definitions in `vardefs.c`.

### Native pointer slots

Go now allocates 41 further slots in native memory. They cover mixer
and timer references, video rows, inventory and shop references,
server list heads, and allocators for gameplay records. The C and Go
callers that retain slot addresses still share the live slots for the
duration of the process. Inventory drag identity and the WOL list heads
use typed native pointers. The respawn list and allocator keep the
existing native pointer stores used by the scheduler.

There are 99 remaining definitions in `vardefs.c`.

### UI, vote, trade, and floor editing state

Go allocates 24 more cells in native memory for UI modes and gold,
vote thresholds and allocation, trade pools, and floor editing.
The C comparisons use typed storage accessors and the existing
entry points. The frozen vote reference reads the configured
thresholds through its fixture bindings. The PE32 trade head stays
a 32-bit word beside the native pool pointers. Shop insertion uses
the existing Go allocator entry directly.

There are 75 remaining definitions in `vardefs.c`.

### Display, audio, and client item storage

Go allocates 35 slots for the display dimensions and tile geometry,
edge images, health changes, music and dialog state, and trade and
inventory. The image table holds 64 native pointers. The inventory
selection is a native-width word and the related item codes are
32 bits. Audio starts with the same enabled and idle values.
The C comparisons use the live slots through typed accessors.

The music module owns its nesting counter and the audio comparison
owns its private bank. Their two obsolete C definitions were removed,
leaving 38 definitions in `vardefs.c`.

The opening dialogue replay now dismisses the captured chapter briefing
as soon as it becomes ready, then observes the first native voice stream
and both requested replays through natural completion.

### Map generation, world, and focus storage

Go allocates the remaining 37 cells for archive records, map
generation, focus registration, world lists, and player state.
Archive and list owners retain native pointer width. Packed map
indices, tokens, counters, and flags retain their 32-bit widths.
The tile coordinate table uses a compile-time capacity of 128.
C fixtures read the live slots through their storage bindings. The
native word allocation includes space for the settings comparisons'
16-byte neighbour reads.

The storage migration removes `vardefs.c` after its last definitions.

### Remaining top-level C entry points

The 27 top-level C files have 68 function definitions across the
audited macOS ARM64, Linux ARM64 and 386, and Windows AMD64 and 386
profiles. The 64-bit builds select 24 files and 59 definitions.
The 386 builds select 26 files and 61 definitions. The `safe` tag
adds four definitions in one file to the tested macOS and Linux
selections. The file enumeration adapters contribute three Unix
definitions and three Windows definitions to the union.

The union includes 46 pointer and scalar ABI adapters, 14 variadic and
host formatting entries, two native indirect-call frames, two float
bit adapters, and four safe memory and string entries. Their standalone
game algorithm count is zero. The count covers the top-level C files.
The three C comparison sources, Cgo preambles, and inline headers
have separate audit scopes.

### Fixed localized formatting in Cgo preambles

The server options, map list, inventory, quickbar, quest briefing and
game-over screens, overlays, tooltips, shop, trade, and network notices
now format their fixed arguments directly in Go. The 28 retired C helpers
covered 37 calls. The argument list retains native text pointers and
32-bit numeric words. Wide output keeps the original UTF-16 code units,
format capacity, and result length. The map-list narrowing preserves
the low byte of each code unit.

### Floating-point variadic arguments

Go reads the double slots from the SysV and AAPCS64 register
save areas and from the native stack cursors. The 32-bit ARM cursor
aligns each double before consuming its eight bytes. The inventory
damage formatter passes its promoted double directly from Go.
The fixed-signature CRT call receives the raw bits and supplies
the native decimal rounding, nonfinite spelling, and bounded output.

### Console and network notices

Go calls the console, player broadcast, and direct line-message
formatters with their typed arguments. Twelve Cgo helpers were
removed from the console, map generator, and reward paths.
The C variadic entries use the same Go formatters. Console output
keeps its 512-word buffer. Broadcast and direct line messages
retain their 256-word buffers, packet encoding, and recipient order.

The default macOS ARM64 client linked Go callers for 166 Cgo
preamble definitions at `cc5ea78dc`. The three formatting changes
bring that count to 125, with 107 in `legacy` and 18 in
`legacy/common/ccall`. This is a linked-symbol count for one product.
It includes helpers used by in-game regression probes.

### Protected player values

Health, mana, experience, and gold updates share the Go protection
record operations with the C exports. The 14 retired Cgo preambles
forwarded updates and UTF-16 name length requests. The protection
token keeps its signed 32-bit gate, mana deltas keep their signed
16-bit input, and experience uses the original x87 conversion model.
The mana refresh and subtraction results sign-extend to the native
word width. The macOS ARM64 baseline and updated paths pass the same
return-width regression, and the protected player tests pass on macOS
ARM64 with strict Cgo checking and on Linux ARM64 PIE.

### World state and settings services

The team list, settings refresh, access list, sudden-death timer, player
iteration, and wall polygon services share their Go implementations with
the C exports. Twelve Cgo preambles were removed. The access configuration
uses the same checked memory-map entry. Player and polygon pointers keep
native width, wall radius inputs retain their float32 bits, and the live
sudden-death values retain their float64 representation. The C declarations
and compile-time layout checks continue to validate the exported ABI.

### Map generation compass image keys

The progress display resolves its packed 32-bit image keys in the Go
sprite registry. The registry retains its live image owners and looks
up exact native handle values before checking low-word aliases.
The 36 compass slots retain their 32-bit layout. The 32 paired compass
frames and the local and network progress paths passed the headless
raster checks on macOS ARM64 with strict Cgo checking. The integer
key tests passed on Linux 386.

### Object scans and direction calls

Chakram retargeting and collision use the typed Go rectangle iterator.
Retargeting reads the live source position during each visit. Collision
copies the bounds before iteration and retains the registered Pentagram
callback address for filtering. The Go monster-facing call consumes the
integer result directly. The C entry continues to expose its original
pointer-shaped result.

Compared with `64c0032c1`, 30 Go-callable Cgo preamble entry points
disappear from the default macOS ARM64 client link. The comparison
matches preamble definitions to linked symbols in their Go packages.
The remaining adapters include native indirect calls, mixed pointer
and scalar results, unaligned native loads and stores, CRT integration,
and regression probes.

### Cloud and trap services

The Polyp and Troll death paths use the Go object type registry and
balance table for their poison clouds. The shooting trap reads its
damage from the same Go balance table. The five retired Cgo helpers
forwarded type requests and double-valued balance requests. The
callbacks keep their original call order and native object pointers.
The linked-entry reduction reaches 35 with this change. Production C
entry tests passed on macOS ARM64 with strict Cgo checking and on Linux
ARM64 PIE. The four gameplay replays cover Polyp death, the Troll
cloud and its damage ticks, and the shooting trap.

### Headless replay artifacts and peer movement

The headless GUI runner puts observed frames and pixel differences
in the run's `screens` directory. The Warrior and Conjurer Quest
starts have distinct screen names. Both Quest scenarios and the
Warrior chapter-one reference passed in parallel. The expected
fixtures retained the same file names and SHA-256 digests.

The independent peer replay dismisses the stock dialogs and sends
the normal Action input before walking. A loopback replay confirmed
a shared player netcode and over 194 world units of movement on the
server and client with the unit in normal collision state.

The manual-save replay uses the game's case-insensitive filesystem
lookup when writing and reading its expected player state. The Linux
ARM64 seed and fresh-process manual load both passed on a
case-sensitive filesystem.

The replays across this checkpoint passed all 203 stand-alone
scenarios and the six dedicated, peer, and saved-game scenarios.
Four campaign cases passed with verified earned checkpoints.

### Checked tile edge reads

The tile edge reader applies the memory check to its addressed byte.
It derives the blob base from that checked pointer for operand reports.
The reported native pointer and logical PE32 offset stay paired.
The Linux ARM64 `safe` build passed the tile ownership, access list,
collision, and mana layout tests.

The default macOS ARM64 client has 87 Go-callable preamble entries
matched by source definition and linked name. The count includes 18
shared and 13 typed native call adapters, 31 native memory and scalar
adapters, four platform CRT adapters, and 21 regression probes.

### Callback ABI probes

Eight callback ABI probes compute their markers with the C compiler's
`_Generic` expressions and expose the results as C constants. Go
selects the markers using the original signed 32-bit selectors. Four
callback address getters read the linked C function symbols directly.
The native call and field-layout controls still run through their C
entries. The matching tests passed on Linux ARM64 PIE and on macOS
ARM64 with `cgocheck2` and `checkptr=2`.

### Monster death services

Golem, Skeleton, Boulder, and monster explosion callbacks pass the
live origin field directly to the Go point, force, damage, and packet
services. Each service reads the field at its original call site so a
preceding operation can change the next position. Three shared debris
adapters carry a nil object's field address through C as a scalar and
leave the first dereference to the original consumer. The explosion
uses the same point effect adapter. The live paths use the existing
Go random, object, decay, sound, and game flag services.

Seven Cgo helper definitions disappear from these sources. The C flag
query for the monster edible behavior links only in the test binary.
The native entry and layout tests passed on macOS ARM64 with
`cgocheck2` and `checkptr=2`. The Golem, Skeleton, special death, and
object death spawns replays passed with the resulting gameplay paths.

### Unaligned tile and secret wall reads

The native tile-list and secret-wall readers load unaligned integers
in host byte order and copy exactly the native pointer width into a
typed local pointer. The wall iterator reaches the existing Go service
with the same record pointer. The raw wall store and freeing of C-owned
nodes continue through their C entries.

The new test exercises a misaligned pointer and both integer widths.
It passed against the previous C loads and the new Go loads. On macOS
ARM64 with `cgocheck2` and `checkptr=2`, the full native tile corpus
passed 2,098 calls with 4,196 original control-word comparisons. The
secret-wall corpus passed 1,092 calls and comparisons. The secret-wall
gameplay replay also passed.

The default macOS ARM64 client now links 63 Go-callable Cgo preamble
entries, down from 87 at `dacc21866`. The census pairs source
definitions with linked symbols in their Go packages. It finds 18
shared call adapters and 45 legacy package adapters. The latter
include 13 typed indirect calls, 13 pointer and scalar transports,
eight malformed-address adapters, three CRT integrations, and eight
regression probes. The top-level legacy directory has 27 C files.

### Native verification and earned campaign checkpoints

Linux ARM64 PIE passed the 41 packages with tests and the network
release probe. The focused native death tests also passed. Linux 386
and ARMv7 ran the unaligned field and related legacy tests with the
`server,safe` tags under QEMU. The ARMv7 linker emitted the existing
two-byte `wchar_t` diagnostic. Both Windows 386 and AMD64 server builds
completed.

The client passed 17 targeted macOS ARM64 replays and eight Linux
ARM64 replays. They include real death callbacks, raw regeneration,
inversion, secret-wall contact, and the chapter-one screen on macOS.

The Wizard3 MagicMissile replay observes historical HP33 on Load and
native HP immediately before and after Lesser Heal. When the hero
retains HP33 through combat, subsequent observations must retain 33.
An observed injury below maximum must heal to HP32 and persist through
manual Save. The new passive recovery wait provides enough time for
the existing 40 MP minimum after variable combat spending. The
revised replay passed with both the `dacc21866` client and the
client containing the three boundary changes.

The Wizard3 stat audit used a combat-cleared HP33/MP47 Save from the
archived cellar replay. Ordinary gameplay recovered two mana in 182
frames, followed by the game's manual Save. The original Swordsman
retained its DEAD flag and native HP0. Loading the resulting HP33/MP49
Save verified the exact stat words and the original maxima of 32 HP
and 98 MP.

The macOS client at `4bc184f1b` passed 12 of 29 individual campaign
cases. The two Swap stages and the Warrior crypt caster passed with
archives matched to the recorded save manifests. Wizard2 passed
Fireball acquisition and Spike from an earned GoldKey checkpoint.
An archived pit-cleared checkpoint led to Book of Oblivion
acquisition and reload, the video Save/Load smoke, the upper
Urchins, and potion and food recovery.
An ordinary replay of the upper Urchin route saved at HP26/MP2
after 105 frames of recovery at the refuge. The potion and food
replay loaded that exact state and passed with the required pickups.

### Bulk statistics return word

The stock `GAME.EXE` entry at `0x4263C0` checks the online flag
`0x2000` before the Quest flag `0x1000`. Its early returns retain the
flag check's zero or one in EAX. The native Go report uses the same
integer result. The two callable C signatures retain `char*` and
apply their pointer-shaped conversion after the Go call returns.

The C caller test exercises both native symbols with offline, Quest,
and online flags. It checks the two status values, packet envelope,
and the live report's record and pair reset. The original C packet,
lifecycle, and fault-prefix comparisons also passed on macOS ARM64
with `cgocheck2` and `checkptr=2`, and on Linux ARM64 PIE.

An empty statistics field uses a one-byte backing allocation and
carries zero as its encoded length. The report owns that allocation
until it serializes and releases the field. The public C flush
regression includes zero-player and zero-pair reports and passed on
Linux 386 under QEMU with `server,safe`.

### File enumeration handle transport

The Go audio, save, and rule-list paths use the same search API. Its
result and cursor key have native integer width. Closing a search
releases its backing allocation once. The Unix compatibility entry
points convert opaque handles at the C edge. Windows uses its
original ANSI file APIs and converts handles in the same way.

The C-call regression checks the full-width invalid word, an
interleaved C and Go cursor, and both size words of a sparse file
above 4 GiB. It passed on macOS ARM64 with strict Cgo and pointer
checks, Linux ARM64 PIE, and Linux 386 under QEMU with `server,safe`.
Both Windows server architectures built. The client passed five
targeted replays, including a fresh-process manual Save and Load.
Unix uses its host `glob` for wildcard matching. The probed Darwin
and Linux libraries differ on bracket expressions.

The two return-word changes reduce the linked macOS ARM64 preamble
definitions from 63 to 61. The retired call symbols are the two
sentinel getters and the three Go calls to C file enumeration.

### Number conversions and complex object packets

Go player and complex object sends, tile coordinates, map data,
spells, generator updates, equipment, briefing, and save fields
use the existing signed 32-bit conversion. The save binding
performs the original binary32 conversion before truncation.
The complex object sender calls the Go unit-code, animation,
random, direction, frame-range, and packet services in the same
order. The C exports keep their declared argument and result types.

The 17 original bytes at `GAME.EXE` address `0x419A70` executed
under Linux 386 emulation with the original x87 control word
`0x0E3F`. All 65,557 raw inputs produced the same integer results
as the Go conversion, including NaNs, infinities, and signed
range boundaries.

This change retires 19 Cgo call sites in the Go runtime paths.
Across the return-word and conversion changes, the default macOS
ARM64 client links 867 Cgo call symbols in the legacy packages,
down from 877. Clang and GCC observed a 320-byte file search record
with the same field offsets on macOS ARM64, Linux ARM64 and 386,
and Windows 386 and AMD64.

The focused native tests passed on macOS ARM64 with `cgocheck2`
and `checkptr=2`. The client passed 12 targeted macOS replays and
five Linux ARM64 replays, including exact chapter-one captures
and fresh-process manual Save and Load. Four earned campaign
replays also passed again. They covered Warrior3 WarCry, the two
Wizard2 Swap stages, and the Wizard3 HP33/MP49 stat audit.

The Linux ARM64 PIE suite passed in all 41 test packages using the
CI allocator setting `MALLOC_MMAP_THRESHOLD_=0` for test execution.
`OPENNOX_LOCAL_TEST_ARTIFACTS` pointed to an absolute directory for the
retained comparisons. The GitHub release lookup test passed in a
separate network-enabled invocation. The macOS prepared test launcher
passed the three comparisons that require an artifact directory using
its generated path. The Linux 386 `server,safe` ABI checks passed under
QEMU, and both Windows server architectures cross-built.

### Equipment damage callback ownership

Default damage calls the equipped Defend and weapon Pre-Damage helpers
in Go. Drain Mana, Vampirism, Poison, and Sympathy use the same Go
implementations as their C exports. The public C symbols
retain native-width object pointers, a pointer to the signed 32-bit
damage value, and a signed 32-bit result. Defend also takes a signed
32-bit damage type.

The supplied `GAME.EXE` routines at `0x4E1320` and `0x4E13B0` executed
under QEMU 386. The original callbacks saw the same damage address
or reused Defend context as appropriate. The probe changed the next
modifier and inventory link during a callback, checked the resulting
read order, and compared the final stored damage and result words.

Both helpers previously failed the Cgo pointer check when called with
unpinned Go objects containing Go-owned fields. Those cases passed
with macOS ARM64 `cgocheck2` and `checkptr=2`. Separate typed C calls
checked the public symbols with C-owned records. The native tests
also passed on Linux ARM64 PIE and Linux 386 `server,safe`. Six
macOS headless replays covered damage, poison, armor, equipment,
monster attacks, and Wizard chapter one.

### Registered attack effect dispatch

The supplied `modifier.bin` uses six Attack, five AttackPreHit, and
three AttackPreDamage callback names. All 14 resolve to Go callbacks
through the shared attack registry. The three other built-in attack
registrations also use Go. Entries retain their C addresses and
parser functions. The Go call supplies the item, owner, target, and
attack context at native width. The original C call remains available
for external callbacks.

The pre-hit path previously failed Cgo validation when the item,
owner, and attack record were Go-owned. The regression now passes
macOS ARM64 `cgocheck2` and `checkptr=2`. It verifies the target,
owner, target position, and full signed effect power received by the
Stun callback. The original resource, status, and damage effect
comparisons passed in the focused suite. Seven macOS replays passed,
covering ranged and unarmed attacks, equipment, poison, and armor
reports. The default macOS client links 861 legacy Go-to-C
call symbols after the equipment damage changes, down from 867.

### Equipped item updates and equipment effects

The two active stock item updates and six pairs of engage and
disengage effects dispatch to Go with the published C addresses.
The two reserved update registrations have Go no-op callbacks.
Update receives the equipped item and supplies nil context to an
external C callback. Engage and disengage receive modifier, owner,
and item in that order.

The original `GAME.EXE` dispatchers at `0x4FA490`, `0x4F2FF0`, and
`0x4F3030` ran under QEMU 386. The probe checked the cached modifier
array, the live slot and inventory-link reads, and the forwarded nil
owner and context. Native tests keep actual C callers for both update
effects. The Go-owned regeneration and protection tests passed with
`cgocheck2` and `checkptr=2` on macOS ARM64. The protection test covers
removing the last equipped item with a given modifier. Three macOS
replays verified equipment state, colors, and armor pickup and drop.

The native C and Go layouts agreed on a 208-byte modifier record on
macOS ARM64 and Linux ARM64, and a 144-byte record on Linux 386.
The checks covered the modifier array, seven callback field offsets,
and the object initialization pointer. Windows AMD64 and 386 also
compiled the C layout assertions and passed the native server CI.

The registration and lifecycle commits passed 19 targeted macOS
client replays across three builds, including six on `a43fd4a31`.
Linux ARM64 PIE passed all 41 test packages at `e51e19da4` and
`a43fd4a31`.
The final lifecycle changes passed focused Linux ARM64 tests, Linux
386 `server,safe` tests, and the macOS ARM64 strict pointer checks.

### Player damage sound ownership

Both typed damage runtimes call the registered Go player damage
sound with the original receiver and source. Type registration uses
the signed 32-bit C export as its callback identity.
The old round trips in DefaultDamage and PlayerDamage each failed
Cgo validation on an unpinned Go receiver with a Go-owned inventory.
Both regressions pass macOS ARM64 `cgocheck2` and `checkptr=2`.
The sound change removes the linked Go-to-C player damage sound
call symbol. The armor report, unarmed attack, and OpenAL gameplay
audio replays passed on the new client.

### Armor value and durability ownership

PlayerDamage armor value and inventory wear use the Go armor lookup.
The Go wear entry also calls the typed implementation directly. The
C entries at `0x415C00` and `0x4E2180` use the same implementations,
and the ABI fixtures invoke both C symbols with native records.

The original bodies ran under QEMU 386 with both player and NPC
update layouts. The armor lookup caches the initial attributes
pointer, then reads its live first slot after resolving the armor
definition. Under a test that replaces both the object field and
the cached array's slot, the prior Go lookup returned `0.0625` and
the original and updated Go bodies return `0.125`. The original
wear loop consumes the cached denominator and the updated item link.

### Indirect damage and live sound selection

The original DefaultDamage path looks up a native Go handler at
`0x4E0D05`. Skeleton, Stone, MechGolem, Flammable, and BlackPowder
use the raw bodies of their public entries. The dispatcher accepts
signed 32-bit damage and type words and discards the callback result.
The two stock sound callbacks use Go at `0x4E1049` and `0x4E104F`.
Foreign function pointers use the existing typed C call frames.
The previous typed dispatcher reached the original parent zero times
for all five entries in the new regression. The corrected dispatcher
reaches each parent once and preserves the original transformed damage.

The structured DefaultDamage path reloads the sound callback after
the protection and item effects. The registered player sound works
on armor as well as player objects. The original sound tail ran
under QEMU 386 with callback replacement, clearing to the default
sound, weapon and attacker arguments, and self-weapon suppression.
All four live sound regressions pass in the Mac strict server suite.

### Quest stage and scaling services

The quest stage read and write, difficulty update, damage and health
scale, and health setter use Go in the ordinary runtime. The setter
preserves the low 16 bits of the native return word. The old setter
failed Cgo validation with a pinned object and Go-owned health data.

The original stage read and write and three floating-point getters
ran under QEMU 386. The stage retains its signed 32-bit word. The
two tested x87 control words quiet signaling NaNs while preserving
their sign and payload. The Go getters reproduce the observed
binary64 values, including signed zero and infinity.

### Linked Go-to-C calls after the quest changes

The macOS ARM64 client links 850 distinct legacy `_Cfunc_` symbols,
down from 861 in the preceding item-effect build. Of these, 761
match a Go `C.` source call and a Go export present in the same
binary. The symbol count includes the legacy subpackages. The
source matches include OS and tag variants. Window child lookup
accounts for 39 source calls, and special sound and window
destruction account for 21 each. The top-level C file count is 27.
The 89 other linked wrappers include 18 typed indirect-call frames
in `legacy/common/ccall`, three allocation wrappers in
`legacy/common/alloc`, and 68 wrappers in the main legacy package.

### Runtime verification of damage and quest services

The final legacy and server selections passed on macOS ARM64 with
`cgocheck2` and `checkptr=2`, Linux ARM64 with PIE and the
high-address allocator profile, and Linux 386 under QEMU with
`server,safe`. The final macOS ARM64 client passed the armor report,
quest stage transition, FlyingGolem piercing damage, and OpenAL
gameplay audio replays.

The preceding quest build passed eight replays, including the
six-stage quest loop, player death, minion combat, and the
Necromancer summon. Windows 386 and AMD64 server builds for that
revision produced the expected PE architectures.

The preceding Linux ARM64 PIE package run passed 40 packages. Three
C fixture compilations in the legacy package exceeded their 30-second
limits and the package reached its 24-minute limit while starting
`TestStatsPacketEnvelope42A8B0NativeBody`. The same legacy test binary
passed the three map generation tests on replay and all 569 remaining
top-level tests from that point through the end of the package.

### Window access, callbacks, and rendering

The original `0x46B0C0` starts at the live GUI tail when its root
argument is null. The Go entry now does the same, preserving the
root-first, newest-child-first and previous-sibling traversal.
The original getter and setter at `0x46B0A0` and `0x46B080` use
a signed 32-bit ID. The original lookup and geometry bodies ran
under QEMU with duplicate IDs, a negative ID, signed offsets, and
inclusive point containment.

The ordinary Go paths call 39 window functions directly at 368
source sites. Server settings also call the Go window event entry
directly. The C exports retain their declared signatures. Control
events preserve both native-width payloads and the result word.
The baseline missed the global lookup and failed Cgo validation
when the server options lookup received a Go-owned window tree.

The original `0x49F6F0` returns the status from USER32 `CopyRect`.
`0x49F780` forwards that status. The original bodies ran under QEMU
with signed and overflowing coordinates and intercepted standard
Win32 rectangle operations. Both Go entries export the signed
32-bit return word, and briefing rendering calls Go directly.
The two C forwarding bodies were removed with
`client_render_clip_abi.c`.

### Special sound and server settings status

The special sound entry at `0x452D80` receives the signed low
32 bits of the sound ID and volume on the Go and C paths. The
original body ran under QEMU with missing definitions, missing
voice reservations, and volume set before submission.

The server settings entry at `0x459AA0` compares the signed
selection word before requesting a map row, returns that word for
a negative selection, and returns zero after processing a row.
The original body ran under QEMU with `-1`, the minimum signed
word, a selected row, and an empty token. The Go export uses a C
`int`, and the status shim in `game2_server_abi.c` was removed.

The final Linux ARM64 PIE and Linux 386 `server,safe` profiles
passed 76 selected top-level legacy and GUI tests each. The QEMU
386 gate passed the interpreter prefix to child processes so both
the isolated quest replay and the compiled Trap Set fixture ran.
The macOS ARM64 strict gate passed the complete GUI and renderer
packages and the same 76 selected top-level tests. Windows 386
and AMD64 server cross-builds produced the expected PE architectures.

The macOS clients passed nine end-to-end runs with 24 exact screen
matches. The normal and HD builds each matched the Chapter One
briefing before the first click and the inventory clipping
screens. The other runs exercised main-menu options, advanced
server options, OpenAL gameplay audio, HD quest stage transition,
and minimap clipping.

The macOS ARM64 client links 805 distinct legacy `_Cfunc_` wrappers
after the window, renderer, sound, and settings changes. The linked
Go export and source-call matches account for 718 wrappers. The
preceding client linked 850 wrappers with 761 Go export matches.
The two adapter removals leave 25 top-level legacy C files and
remove three definitions from the recorded 68-definition union.

### Chat, death feed, quickbar, and renderer calls

The original chat placement routine at `0x48E6A0` writes the
coordinates in branch order. The second coordinate can read the first
store when the destination aliases a bubble field. The original body
ran under QEMU for all 256 direction values at four font heights and
eight aliased writes. The Go export preserves that order and returns the
same native-width address or signed gap. The prior build read both
coordinates before either store and failed the aliased cases.

The death feed draw tail at `0x495846` tests the live victim field after
drawing. Its original instructions ran with a record address, positive
and negative text coordinates, and a draw callback that clears the
victim. The Go entry at `0x495500` exports the complete return word.
The previous entry consulted the victim before drawing and returned the
record address in the callback case.

The original quickbar book insert at `0x45DBE0` writes the spell before
querying its flags. It rereads the current quickbar and its selected row
after the query. Four QEMU cases verified the zero and nonzero flag
returns with a changed row, the zero spell, and an opaque kind. The Go
export updates the live row's byte and uses a C `uintptr_t` for the kind
and return word. The C entry regression uses native allocations above
4 GiB where the platform supports them. It reproduces the prior
incorrect write to the previous row for both flag results. A missing
initial row still returns the kind before querying spell flags.

Thirty renderer and resource services now take direct Go calls at 139
sites. The native entries retain their declared types. Signed
coordinates and colors retain their 32-bit representation, and window
loading keeps the callback's original address. Literal image and window
names without embedded zeros reach the same loaders as Go strings.

Removing the chat, death feed, and quickbar adapters leaves 22 top-level
legacy C files with 62 definition sites across the audited profiles.
Clang found 53 definitions in 19 files for the default macOS ARM64
build. The additional sites are the three Windows file search wrappers,
the four safe-build memory and string wrappers, and the two 32-bit float
bit transfers.

| Remaining C responsibility | Definition sites |
| --- | ---: |
| Pointer and scalar word adapters | 34 |
| Variadic formatting and C library calls | 14 |
| Platform file search wrappers | 6 |
| Safe-build destination returns | 4 |
| Float bit transfer on 32-bit hosts | 2 |
| Indirect native damage and sound calls | 2 |

The macOS ARM64 client links 775 distinct legacy `_Cfunc_` wrappers.
Of those, 688 match a linked Go export and a Go source call. The
preceding count was 805 wrappers with 718 Go matches.

Source revision `146c5690a` passed 56 selected top-level tests each
on macOS ARM64 and Linux ARM64 PIE with `cgocheck2` and `checkptr=2`.
The QEMU Linux 386 `server,safe` gate passed 54. This includes the
two stock-image tests run separately with the original asset bag on
each Linux profile. The complete macOS renderer and GUI suites also
passed, including validation of 126,687 stock sprite pixel streams.
Windows AMD64 and 386 server builds produced the expected PE
architectures.

The same revision passed eight normal and two HD macOS end-to-end
replays with 33 exact screen matches. Both clients matched the Chapter
One briefing before the first click, the transition into gameplay,
and the five inventory clipping frames. The normal client also passed
host chat with IME submission, hosted player death, Trap Set quickbar
icons, the wizard and conjurer book defaults, and minimap clipping.

### Spellbook, archive, palette, and key binding exports

Five spellbook and reward entries now export directly from Go.
`0x45D200` accepts a native-width kind and returns that word, a
one-past-table address, or the sign-extended page transition status.
`0x45D550` returns the signed position status and writes two 32-bit
coordinates. The original returned zero for a null destination and
`-2` for a missing page icon. The ability disable entry at `0x45D4A0`
returns the signed sorter status after updating the live player.
`0x45D290` and `0x499CF0` use native-width notification and kind words.
The cooperative reward gate reads the input sequence for the interval
check and reloads it when recording an accepted reward.

The map archive opener at `0x502DA0` returns a C `int` with value zero
or one. It keeps the stream in archive state and seeks an existing
stream to the start. The original returned one after that seek even
when the seek callback returned an error. The native C entry fixture
checks the status and the identity of the separately stored file.

The in-game and shell key binding entries at `0x4C3620` and
`0x4CBD30` return the Escape binding parser's signed status. They
read the list row count as a signed 16-bit value and reread it after
each row. A native C caller exercised both entries with a negative
row count and with a parser that shortens the list during the first row.

The palette selector at `0x4A61E0` returns a native word containing a
palette address, a window address, or a signed enable status. On a
matching group-one swatch, it reads the current swatch ID and root
again after enabling the first window. The native fixture compares
the address and packed selection against retained C.

The original instruction bodies ran under QEMU for 51 cases across
these nine entries, including the cooperative sequence wrap, the
two signed input status paths, and live row and window changes.

Removing the four adapters leaves 18 top-level legacy C files and
53 definition sites across the audited build profiles. The default
macOS ARM64 profile includes 44 definitions in 15 files. The
pointer and scalar adapter count falls from 34 to 25.
The macOS client links 769 legacy `_Cfunc_` wrappers, with 682
matching both a linked Go export and a Go source call.

Source revision `bce2d890d` passed eight normal and three HD
macOS replays using the original maps in private runtime directories.
The two hosted book replays picked up, dropped, and reacquired the same
item through the normal input and packet paths. The in-game options
audit passed 201 checks, and the main-menu options lifecycle passed
in both clients. The wizard, conjurer, and warrior briefing and
inventory replays produced 31 exact frame hash matches.

The same revision passed 39 selected top-level tests on each of macOS
ARM64, Linux ARM64 PIE, and QEMU Linux 386. The ARM64 profiles used
`cgocheck2` and `checkptr=2`. The 386 profile used `server,safe`.
Windows AMD64 and 386 server cross-builds produced PE executables for
the requested architectures.

### Map records, MOTD, statistics, and equipment title exports

The area record loader at `0x526950` returns the processed count for
a populated table, the native allocation word for an empty table,
or zero after allocation failure. It preserves the 64-byte record
and the attachment flags at offset 60. The token registry resolves
the four-byte table link to its native allocation. Replacement
forgets and releases the previous owner. The C layout assertions for
the occupied rectangle and decor records now live in their headers.
The reference theme and floor fixtures compile the retained C
registry with its archived declarations. The safe allocator passes
zero-size C requests to the CRT and tracks any returned owner until
the matching release.

The MOTD release at `0x446490` returns the signed index after freeing
an owner and returns zero when there is no owner. Its length-slot
calculation wraps at 32 bits. When the calculated address aliases
the original owner slot, clearing the native owner completes that
write. The insertion at `0x446730` returns the input address for an
empty line. A populated line keeps its UTF-16 buffer live through
the synchronous list callback and returns the callback's native word.

The report entry at `0x4263C0` returns an integer status. The original
flag checks return zero offline and one for online Quest. A regular
online flush clears the packed report buffers, resets the player
tracking slots, and repopulates the host before the other players.
The armor and weapon title loaders return a native word with the
ready value or the address of the terminating key slot. Their
12-byte table rows and live lookup order remain part of the fixture.

Eight instruction bodies extracted from the installed PE32 executable
ran under QEMU with controlled leaf calls. These included the area
lookup and index accessors, both title loaders, both MOTD entries,
the report flush, and the area loader. The probes checked the
allocator result, signed returns, live title keys, and the report's
real game flag checks and player traversal order.

The macOS ARM64 dedicated server generated and loaded the authored
map twice with a stock So_Beach load in between. The test used the
server's map-mode override for that transition. The before and after
builds used the same encrypted theme, AreaMap input and fixed seed.
They produced identical 9,352-byte MAP and 9,712-byte NXZ files,
plus the same live object coordinates, 228 walls, nine waypoints,
and four exits. Both products quit normally. The Go decoder
reconstructed the exact MAP from both candidate NXZ files.
The November 21 authored run produced different geometry under its
earlier source. The start-of-batch build reproduced the current
geometry before these changes.

The 386 random draw uses binary64 arithmetic in the Go runtime's
x87 precision mode. The Go and retained C expressions matched for
all 4,096 test vectors. The installed PE32 executable loads a
distinct binary32 scale at `0x583080`. Full draw equivalence with
that operand remains open.

The verification snapshot and platform overlays match the 38
source paths changed by `ab89f7e42` since `e5456d0d2`.
The macOS ARM64 gate passed 134 top-level tests and the Linux ARM64
PIE gate passed 130. Both used `cgocheck2` and `checkptr=2`.
The macOS run excluded standalone C AddressSanitizer subtests after
even a minimal instrumented program stalled at shadow initialization.
The Linux ARM64 run included those subtests. The QEMU Linux 386
`server,safe` gate passed all 29 cases focused on the changed
interfaces, including empty allocation and signed MOTD release.
Windows AMD64 and 386 dedicated-server builds produced the expected
PE files.

The end-to-end gate passed eight normal and four HD client replays
with 49 exact screen matches. Both profiles matched the three
Chapter One briefings before the click and the inventory clipping
frames. The normal client also passed two equipment scenarios and
the six-stage and twenty-stage Quest replays. The dedicated server
passed its stock startup, three map transitions, and console quit.

The broader 386 run exposed a statistics-start access to the mapped
mode slot and a malformed-archive fixture that stopped in
`C.CString`. Nineteen retained C fault trials had the expected signal
and service events followed by QEMU's diagnostic on stderr. The
combined-output checks reported those trials as failures. These
findings remain open in the broader gate.

A localhost remote client joined the dedicated server and both
processes quit normally. The dedicated server's existing transfer
guard prevents that setup from exercising the MOTD insert event.
The linked C fixture verifies the MOTD text and response word with
a live native window and forced garbage collection.

Seven C entry points now export from Go. Removing their five adapter
files and the duplicate report entry leaves 13 top-level legacy C
files with 45 definition sites across the audited build profiles.
Clang finds 36 sites in 10 files for the default macOS ARM64 client.
The linked macOS client has 769 `_Cfunc_` wrappers across the legacy
packages, and 682 of those match a linked Go export and a Go call.

| Remaining file | Sites | Boundary |
| --- | ---: | --- |
| `cgo_fs.c` | 7 | Variadic file formatting and native search handles. Windows and compatibility builds each use three search functions. |
| `cgo_safe.c` | 4 | Safe-build memory and string writes return the caller's destination. Buffers are borrowed for the call. |
| `common__log.c` | 1 | Variadic network logging with a call-scoped argument list. |
| `game3_2_abi.c` | 4 | Three quest and settings return adapters and one variadic broadcast entry. |
| `game3_map_effect_abi.c` | 3 | Summon and shield results and the equipment materials word. The summon input keeps 16-bit coordinates and an 8-bit direction. |
| `game4_3_abi.c` | 5 | Four monster scheduler results with native unit and target pointers, plus one variadic debug log. |
| `game4_gold_consumers_abi.c` | 5 | Gold return, repricing and shop results with native object and trade session arguments. Item codes are 16-bit and bulk quantities are 8-bit. |
| `game4_player_abi.c` | 2 | Gold protection results. Addition takes a signed 32-bit delta and subtraction takes an unsigned 32-bit quantity. |
| `map_radial_damage_4e25b0.c` | 1 | Preserves the two input float bit patterns before the non-AMD64 and non-ARM64 cgo call. |
| `network_line_message_4d9eb0.c` | 1 | A variadic object-message entry with a native-width signed result. |
| `noxstring_format_abi.c` | 9 | Call-scoped variadic cursors and C library formatting. Five additional argument readers compile on fallback architectures outside the audited profiles. |
| `objects_velocity_5118a0.c` | 1 | Preserves the input float word before the non-AMD64 and non-ARM64 cgo call. |
| `raw_default_damage_native_bridge_4e0b30.c` | 2 | Indirect damage and sound calls with native object pointers and 32-bit damage values. |

The 17 remaining word adapters are in the quest, map effect, monster,
and gold files. The GUI headers assert the native layout separately
for each pointer width. For example, `nox_window` is 404 bytes on 32-bit
hosts and 528 on 64-bit hosts, with separate callback offset checks.
The mapgen record assertions keep the archived offsets while the
token registry owns the mapping to native addresses. The variadic
header also asserts each supported `va_list` representation. Three
standalone C files under `legacy/internal/cfixture` are reference
fixtures outside the production count.

### Packed reports and public return types

Statistics startup at `426060` now calls the same Go implementation
of `426150` as a standalone update. Both write the four-byte GSTY mode
at byte 20 of the packed report header. The 386 archive-reader fixture
uses the project allocator for its temporary C string. The statistics
fault trials still require the expected signal and every service event
byte. The Linux 386 harness accounts for QEMU's terminal diagnostic.

The gold mutators at `4FA590` and `4FA5D0` return signed 32-bit
protection results. The refund and repricing entries carry their
scalar or native address in `uintptr_t`. The rule search and settings
report return signed status. Quest closing carries the original raw
DWORD or the address of the shared settings record. The rule search
prefers the Windows short name when the file system supplies it and
uses the ordinary name on hosts where that alias is unavailable.

The summon entry returns a frame DWORD and writes the same frame
to its live drawable. The child coordinates are read again after
allocation. Shield searches read the owner's position after the
search callback and preserve all network-code bits except the static
selector at bit 15. The material callback rereads each modifier after
the previous setter, carries the final scalar or one-past row address,
and writes the packed channels when the original expansion mode is
set. The normal weapon draw path shares this material selection.

On 32-bit and 64-bit hosts the equipment row strides are 24 and 48
bytes, and their first modifier pointers start at byte 4 and byte 8
respectively. The drawable union grows from 20 to 40 bytes and
carries a native child pointer before the two summon WORDs. The
native trade session is 64 or 104 bytes, with its gold objects
retained by the active session. Their fields use their native layout
throughout a callback.

An isolated PE32 probe executed the original bodies using the local
`GAME.EXE` with SHA-256
`0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a`.
Controlled services supplied player lists, file-search callbacks and
drawable allocation. The probe exercised all five GSTY values and
the precedence and gate cases, signed report and file-close status,
both quest results, signed gold and the four trade result paths,
summon failure and live coordinates, shield duplicate and spawn,
and packed material lane writes and result words.

The four fight schedulers retain typed native unit and target
pointers. Their Go exports carry the original return word in
`uintptr_t` and share the production scheduler implementation.
The stored PE32 oracle compares result words, action stack records,
callback order, and untouched regions with the C entries.

The wider macOS ARM64 regression run passed 148 top-level tests.
The final public ABI run passed 24 on macOS ARM64 and 28 each on
Linux ARM64 and Linux 386 `server,safe` under QEMU. These runs used
`cgocheck2` and `checkptr=2`. The scheduler oracle exercised all
4,138 original contexts. The Linux ARM64 run included standalone C
AddressSanitizer trials. Seven structure-layout tests also passed
on macOS ARM64 and Linux 386. Windows AMD64 and 386 dedicated
server builds produced PE32+ and PE32 executables respectively.

The gameplay builds passed 14 normal and six HD client replays
with 44 exact screen matches. The three Chapter One briefings
matched before the click in both profiles. The dedicated server
passed three stock map transitions and a console quit. These
replays and the Windows AMD64 build used the gameplay snapshot
before the final scheduler exports and integer-only one-past
address calculation. The final linked ABI tests and Windows 386
build include those changes.

Seven replays needed a second run. The retry allowed more time for
the original input sequences and supplied a loopback server list
after the external XWIS decoder stopped one run. The two shop audio
replays used the native OpenAL Soft null driver and passed their
gain checks. Public XWIS discovery remains unaudited here.

Fourteen public entries moved from C wrappers to Go. The remaining
11 top-level legacy C files contain 31 definition sites across the
audited profiles. The default macOS ARM64 client selects eight of
these files with 22 sites.

| Remaining boundary | Sites | Ownership and layout |
| --- | ---: | --- |
| Shop buy, sell and repair return adapters | 3 | Native unit and session pointers are borrowed. The item code is a WORD and the quantity is a BYTE. The original sound and report calls still need exact result checks. |
| Variadic dispatch and C library formatting | 14 | The argument cursor is valid until `va_end`. The header asserts the 24-byte SysV AMD64 layout, 32-byte AAPCS64 layout, or native pointer cursor. |
| Windows and compatibility file searches | 6 | Each profile selects three functions. Windows uses a native HANDLE and a pointer-free find record. The compatibility implementation holds its handle owner until close. |
| Safe-build memory and string writes | 4 | Destinations stay owned by the calling C code and are returned after the Go write. Sizes use `size_t`. |
| Radial damage and velocity float bridges | 2 | Fallback builds copy raw float DWORDs before cgo can quiet a signaling NaN. |
| Default damage and sound callbacks | 2 | C invokes the registered native function pointer with borrowed objects. The bridge checks the typed callback field and 32-bit damage arguments at compile time. |

The five variadic argument readers for other architectures and the
three standalone C reference fixtures remain outside this count.

The original merchant probes also captured the remaining return
differences. A bulk purchase shortfall at `510640` propagates the
packet send result from `5104F0`. The original sends `C9 1B`
followed by the missing amount as a little-endian WORD. A completed
repair at `510AE0` and a completed or rejected sale at `510BE0`
propagate the final call to `501960`. On successful sound insertion
that call returns the previous live queue head. Its early exits
carry scalar results. The Go shop engine reports gameplay status
and purchase counts. The C adapters still need the original
callback results for these branches.

### Shop transaction and file-search results, 2026-11-27

Engine `b41d2d6b1` exports the three shop transaction entries from
Go. Bulk buy returns the requested count after completing it. A
stock miss returns zero, including after a partial purchase. The
insufficient-gold branch returns the signed packet-queue result and
the food limit returns the localized line-queue result. The Ankh and
Force of Nature limits return their sound result.

Sale and repair preserve the original inventory-miss words and the
sound result on the completion paths. Sale rejection also returns
the sound result. A successful sound insertion returns the previous
queue head at native pointer width. The audio pool owns that record
until the next reset. The audio event preserves the DWORD audience
code. The typed game path still schedules audio in its regular
collection phase.

The unchanged PE32 executable ran 21 entry calls under QEMU. The
cases covered sale and repair results, late pricing, live health
replacement, stock shortfalls, purchase limits, and audio allocation
and suppression. macOS ARM64 passed 74 focused top-level tests with
`cgocheck2` and `checkptr=2`. The generated C declarations and entry
symbols compiled for macOS ARM64, Linux 386, and Windows 386 and AMD64.

The `b41d2d6b1` normal client passed 15 targeted replays with 41
exact screen matches. These include the Chapter One briefing before
the click for each of the three classes, shop purchases and sales,
wand repair, and a map transition with the purchased wolf. The
equipped and quantity sale scenarios submitted sound 307 through
OpenAL Soft's null driver with positive gain and queued buffers.
The replays used a loopback server list and checked the recorded
screen references.

Engine `c5994b982` replaces the six file-search adapters. The Unix
compatibility entries export their original symbols from Go and keep
search handles as opaque native-width words. The search table owns
each active handle through close. Windows Go code calls the ANSI
system functions with the path and output record borrowed for the
duration of the call. The 320-byte record's file-size DWORD offsets
are 28 and 32, and its two name offsets are 44 and 304 on 32- and
64-bit builds. The Unix C calls verify independent cursors, the
full-width handle, close, and a file size above 4 GiB. The macOS and
QEMU Linux 386 controls passed. The Windows test programs cross-built
for both x86 architectures.

Engine `2f9621d64` preserves the original words at the sale and repair
quote entries `5109C0` and `5108D0`. The result includes the signed
queue status when the quote is sent and the native audio word when
it is rejected. The two established inventory-miss results remain
the requested DWORD and zero, respectively. All 240 frozen original
cases passed through both C call routes on macOS ARM64 and QEMU
Linux 386 with strict pointer checks. An independent high-address
case covers both C entries.

The `2f9621d64` macOS client combines the shop, file-search, and
quote changes. It passed the stock server shop, Fireball staff
repair, OpenAL quantity sale, and Warrior Chapter One replays
with 13 exact screen matches. The Windows 386 and AMD64 native jobs
for that revision also passed.
[Windows native gate](https://github.com/hjyoon/opennox/actions/runs/45972763019)

Engine `8836b5460` shares the reward notification packet builder
between the server and the C entry at `4FAD50`. The status uses the
original signed DWORD value and the nonplayer branch returns the
borrowed object's complete address. Eight PE32 cases ran under QEMU
and verified the three notification packets and the return words for
nil, nonplayer, and invalid subtype inputs. The macOS ARM64 C-entry
control also checked the complete address above 4 GiB. The strict
macOS run passed 20 reward and spell tests and seven object, trade,
player, and audio layout checks. The normal client at this revision
passed both the stock multiplayer field-guide shop and the Conjurer
chapter-two field-guide shop replays.

The focused `8836b5460` server and C-entry tests passed with
`cgocheck2` and `checkptr=2` on Linux ARM64 and QEMU Linux 386.
Linux ARM64 passed 13 top-level tests and Linux 386 passed three.
The ARM64 retry used one build action at a time and a 1700 MiB Go
memory limit after the earlier compiler process was killed.

The `src/legacy` package's `.CFiles` selection contains 22 definitions
across ten top-level files for the audited profiles. The default
macOS ARM64 client selects 16 definitions in seven files. Five
conditional variadic argument readers bring the source total to 27
and are inactive on those audited architectures.

| Remaining boundary | Active definitions | Source files | Ownership and layout |
| --- | ---: | --- | --- |
| Variadic dispatch and host formatting | 14 | `cgo_fs.c`, `common__log.c`, `game3_2_abi.c`, `game4_3_abi.c`, `network_line_message_4d9eb0.c`, `noxstring_format_abi.c` | The C frame owns its argument cursor through `va_end`. The header asserts the 24-byte SysV AMD64, 32-byte AAPCS64, and pointer-sized cursor layouts. |
| Safe-build memory and string functions | 4 | `cgo_safe.c` | The Go callback writes the caller's destination. The C frame returns that address. |
| Radial damage and velocity float bridges | 2 | `map_radial_damage_4e25b0.c`, `objects_velocity_5118a0.c` | Selected fallback builds preserve the incoming float DWORD before cgo can quiet a signaling NaN. |
| Default damage and sound callbacks | 2 | `raw_default_damage_native_bridge_4e0b30.c` | The C frame calls the registered function with borrowed objects and, for damage, two 32-bit scalars. |

The safe-build audit exercised native buffers, explicitly pinned Go
buffers, and Go buffers borrowed for a synchronous C call. The
current wrappers passed all three cases on Linux ARM64. A direct
Go pointer return passed the first two and failed the borrowed
case at the generated cgo result store with `cgocheck2`. The four
C returns continue to support that caller lifetime.

The Linux 386 float control passed raw words through the velocity and
radial damage C entries. The existing bridges preserved both signaling
NaN words. The direct cgo float exports changed `7f800001` to
`7fc00001` and `ff814567` to `ffc14567` with the tested GCC profile.
The quiet NaN, signed zero, subnormal, and finite controls passed.

### Go entries for C argument cursors, diagnostics, and memory results

Engine `f692ca297` moves `nox_vsnprintf`, `nox_vsnwprintf`,
`nox_vsprintf`, `nox_vswprintf`, and `nox_format_host_narrow` to
Go for 386, AMD64, ARM, and ARM64. The public formatting prototypes
keep their C `va_list` parameters. The four buffer entries copy the
cursor before reading values. The original caller can continue using
its list, and the register-save area and stack slots stay borrowed
through the call. File output uses the host `vsnprintf` with its
native cursor and preserves the existing 2,048-byte buffer.

The C fixture reuses a list after a prefix argument has been consumed.
It compares all cursor bytes, bounded and unbounded results, and
adjacent guards. It also exercises narrow strings after register
spill, wide strings and doubles, dynamic field width and precision,
and an embedded NUL in a file log message. Twelve focused legacy
tests passed on macOS ARM64, Linux ARM64, and QEMU Linux 386 with
`cgocheck2` and `checkptr=2`. The isolated formatter also passed on
QEMU Linux AMD64 and ARMv7 and built with MinGW for Windows 386
and AMD64. The Windows 386 and AMD64 native server gates passed.
[Windows native gate](https://github.com/hjyoon/opennox/actions/runs/45981168975)

Four stock PE32 calls at `5677C0` covered signed integers after a
prefix word, zero padding, mixed wide and narrow strings, and an
exact fixed decimal. The probe loaded the original `GAME.EXE`
sections, supplied the two Win32 interlocked operations, and ran
the original float formatter initialization before the decimal case.
All four calls matched the expected lengths, UTF-16 bytes and
terminators, and destination guards. The game executable came from
the supplied data with SHA-256
`0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a`.

Engine `8ac3ab5f3` emits the unsupported-format diagnostic from Go
through the existing CRT stdout stream and aborts in the CRT. The
actual wide C entry passed subprocess checks for an unsupported
ASCII character, an embedded NUL, and truncation to one byte.
The macOS and Linux ARM64 controls matched the old diagnostic and
exit status for six inputs with buffered and unbuffered stdout.

A macOS ARM64 client at each of those revisions passed Chapter
One for all three classes and stock arena startup with 21 exact
screen matches per build. The stock arena also passed the F1
console and F2 macro, including file logging, and the four host
chat submissions, including Korean IME composition. The arena
run uses the stock map set required when the server leaves the
multiplayer staging map.

A Go-backed fixed-decimal cursor matched the output bytes in a
macOS stress control and raised `FE_INEXACT` where the original
C call left the flags clear. This revision kept the C adapter
active to preserve the original floating-point environment.

Engine `cb8811309` moves the four safe memory and string results
to Go for 386, AMD64, ARM, and ARM64. The public C declarations
return their existing pointer types. The Go callback uses the
native integer result register to return the identical address
that the C caller already owns or borrows. The legacy package
tests exercise native allocations, synchronously borrowed Go
memory, and explicitly pinned Go memory. Each case compares
the returned address, written bytes, terminator, and adjacent
guards. The strict C-entry test passed on Linux ARM64 and QEMU
Linux 386. The isolated entries also passed on macOS ARM64 and
AMD64 and QEMU Linux AMD64 and ARMv7. LLVM-MinGW built both Windows
fixtures and verified that each public symbol shares the address
of its Go entry.

The default macOS ARM64 client at `cb8811309` selects ten remaining
C function bodies in seven files. The audited profiles select 12 bodies
across nine files when the two raw-float entries are included.
Five cursor readers, five formatting entries, and four safe
memory results remain in conditional source for other architectures.

| C responsibility | Active bodies across the audited profiles | Entries |
| --- | ---: | --- |
| Create and close variadic cursors | 7 | `nox_fs_fprintf`, `nox_xxx_networkLog_printf_413D30`, `nox_xxx_printToAll_4D9FD0`, `nox_ai_debug_printf_5341A0`, `nox_xxx_netSendLineMessage_4D9EB0`, `nox_sprintf`, `nox_swprintf` |
| Fixed decimal formatting | 1 | `nox_format_fixed_bits` |
| Preserve incoming float words | 2 | `nox_xxx_mapDamageUnitsAround_4E25B0`, `nox_xxx_updateObjectsVelocity_5118A0` |
| Invoke native callbacks | 2 | `rdd_native_damage_callback_4e0b30`, `rdd_native_sound_callback_4e0b30` |

### Gameplay float arguments on 32-bit hosts

Engine `e39083c8c` connects the public i386 radial damage and velocity
names to the existing word-based Go exports. The cdecl caller passes
each float in a DWORD slot. The two public names occupy the same
addresses as their Go wrapper targets, and the native integer and
pointer parameters keep their existing widths. ARMv7 uses the same
typed float exports as AMD64 and ARM64. The two C adapters are
selected on other architectures.

The C-entry series passed 257 original radial damage rows and 426
original velocity rows on macOS ARM64 and QEMU Linux 386 and ARMv7
with `cgocheck2` and `checkptr=2`. The Go server series also passed
the complete set of 497 radial damage and 426 velocity rows on
macOS ARM64. Both fixtures identify the supplied `GAME.EXE` SHA-256
`0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a`.
The raw argument control checked signaling and quiet NaNs, signed
zero, subnormal values, negative integer arguments, and borrowed
pointer identity. LLVM-MinGW linked the Windows 386 legacy test
binary. A separate symbol check verified identical public and
word-based entry addresses in its 386 ABI probe.

The macOS ARM64 client passed the Fireball, powder barrel,
environmental damage, and Warrior Chapter One replays. All six
Warrior reference screens matched, including the briefing before
the click.

### Variadic and indirect native call frames

Engine `b4c715e53` makes the `safe` build's string and byte conversions
use the Go allocation owner directly. The previous cgo builtin
called the remapped `nox_malloc` and stored the return pointer through
its original Go stack address after that callback. The control build
reproduced the lost return on Linux ARM64 with a small string. The
repaired C-buffer, network-log, and destination-return tests passed
30 iterations each with AddressSanitizer, `cgocheck2`, and `checkptr=2`.
The buffers preserve embedded zero bytes, terminators, and the
existing release path.

Engine `1ef882a76` supplies the seven legacy variadic symbols through
platform ABI entry frames. The frame keeps the named arguments and
creates the native cursor for the existing Go display, logging, packet,
or formatting service. File output continues to use the host CRT.
The C contract passed for all seven entries on macOS ARM64 and AMD64,
native Linux ARM64, and QEMU Linux 386, AMD64, and ARMv7. Each entry
received 12 groups with a signed integer, a double, and a pointer,
followed by a 64-bit integer. The check covered register spill, an
empty list, and the pointer-width network return. The contract
cross-linked on Windows 386, AMD64, and ARM64.

The exact legacy package passed the combined formatting tests on
macOS ARM64 and all four Linux processor profiles. The Windows 386
and AMD64 legacy test executables linked with the pinned UCRT
toolchain. The macOS ARM64 client passed six replays covering the F1
console and file log, Korean IME and multiplayer chat, stock arena
startup, and each Chapter One briefing. It matched 21 reference
screens.

Engine `8c934e498` preserves the two named indirect call frames while
the Go caller retains its existing pointer lifetime barriers. The ABI
adapters forward the three object pointers and two 32-bit damage
arguments, or the two sound arguments. The macOS ARM64 native fault
suite passed all six controls, including an actual caller mutation
followed by a fault. Separate native ARM64 controls on macOS and
Linux recorded the nil fetch, aligned stack, and the `BLR` at LR-4
inside each named function. The positive callback payload checks
passed on both macOS and all four Linux processor profiles.
The Windows 386, AMD64, and ARM64 callback contracts linked with
LLVM-MinGW. The strict Linux ARM64 and QEMU Linux 386 integration
tests passed. The macOS client passed the shield, powder-barrel,
Fireball, and environmental damage replays.

### Fixed-decimal CRT call and remaining C sources

Engine `1c92648b5` gives `nox_format_fixed_bits` a native assembly
entry for 386, AMD64, ARM, and ARM64. Each entry forwards the raw
double, output pointer, capacity, and precision into the host CRT's
variadic `snprintf` frame. The call preserves the caller's rounding
mode and carries the CRT's floating-point flags back to the caller.

The original C adapter and its replacement matched across 6,048
comparisons at each of `-O0` and `-O2` on macOS ARM64 and AMD64,
native Linux ARM64, and QEMU Linux 386, AMD64, and ARMv7. The
comparisons covered exact output and guard bytes, all four rounding
modes, and the final exception flags with seeded flags. The Windows
386, AMD64, and ARM64 contracts linked with LLVM-MinGW. The strict
legacy package suite passed on macOS ARM64, native Linux ARM64, and
QEMU Linux 386. Full Windows 386 and AMD64 legacy test executables
also linked with the pinned UCRT toolchain.

The macOS ARM64 client passed eight focused replays. Three Chapter
One briefings and the stock arena matched 21 reference screens. The
other replays exercised 44 console commands, console file logging
and F2, four host chat submissions with IME, shield, and powder
barrel damage. The console replay passed after clearing a log left
by an earlier run in its scratch scenario directory.

`go list` selects zero top-level `src/legacy` C files on Darwin AMD64
and ARM64, Linux 386, AMD64, ARMv7, and ARM64, and Windows 386, AMD64,
and ARM64. The default and `server,safe` tags both select three
assembly files per architecture for the seven variadic entries, two
indirect callbacks, and fixed-decimal CRT entry. Ten tracked C files
provide conditional support for other architectures. At `1c92648b5`,
the default client compiled C function bodies in cgo preambles, including
the floor draw callbacks in `client_floor_cache_native.go` and the
shared callback dispatch in `common/ccall/ccall.go`.

### Cgo preambles selected by the products

The same 18 platform and tag selections cover 1,414 distinct project
Go files with `import "C"`. Scanning their cgo preambles found 826
explicit C definition sites across 208 files. There are 744 sites in
`legacy`, 80 in `legacy/common/ccall`, and two in `legacy/common/alloc`.
The audio callback fixture's macro also instantiates 32 callback
bodies. The source count includes conditional definitions and
diagnostic fixtures selected at build time.

The macOS ARM64 default client at `da824da0a` retains 63 matching Go
cgo call stubs in its executable symbol table. Of those, 45 target
`legacy` preambles and 18 target shared callback dispatch. The
`legacy` entries include full-width pointer and word transport,
typed indirect floor and object callbacks, original ABI replay
controls, and the host `strtol` dialect and `errno` adapters.
Native calls through C symbols or function pointers need separate
call-site evidence. The symbol count gives the starting set for
that audit on the default macOS ARM64 client.

### Shared typed callback entry frames

Engine `6155c818a` replaces the 80 C callback forwarding bodies in
`legacy/common/ccall` on 386, AMD64, ARM, and ARM64. The generated and
mixed Go calls keep their typed cgo declarations. The assembly entries
forward the register and stack arguments and preserve the callback's
result register. The C definitions remain available on other
architectures. The macOS ARM64 client links 18 of the Go call stubs
that use these entries.

The C control compared the preceding implementation with all 80
entries at `-O0` and `-O2`. It passed on macOS ARM64 and AMD64, Linux
ARM64, and QEMU Linux 386, AMD64, and ARMv7. It checked signed C-int
arguments, full-width words and pointers, all arities from zero to
six, native returns, and the four mixed window callbacks. A Linux
AMD64 control also ran the Windows instruction sequence with
Microsoft ABI callers and callbacks. The Windows 386, AMD64, and
ARM64 contract and Go test executables linked with LLVM-MinGW. Both
64-bit Windows objects contain unwind records for all 80 frames.

The Go tests exercised six arguments, signed and pointer-width
returns, and six pinned pointers across forced GC with `cgocheck2`
and `checkptr=2`. Each of the six runnable profiles passed 10
iterations. The macOS client passed ten GUI replays and matched
21 reference screens. With mock audio handles, the options audits
passed 226 menu checks and 201 in-game checks. The dedicated server
started, switched maps three times, and exited through its quit
command. The isolated data view used the supplied maps and the
retained video bags whose executable and indexes matched the
installation.

Engine `52bdc667e` keeps the live Blow direction threshold at
`0x5BF2CC` in the mapped blob. The `safe` build reproduced the stale
extracted-variable registration panic before the change. The
corrected test checked the stock table against the original bytes
and all 256 indexed directions.

Engine `d3246b648` keeps the retired collision coefficient slots
behind the memory guard. The ownership test snapshots their bytes
and verifies that writes to the two live coefficients leave those
bytes intact. Engine `6f571424c` keeps the material expansion flag
at `0x974860` in the mapped renderer data. The legacy entry passes
its zero and nonzero flag checks, and the renderer still matches
the original color and expansion records. Linux ARM64 passed the
focused `server,safe` checks with PIE, `cgocheck2`, and `checkptr=2`,
including the cache owner and GUI address controls above 4 GiB.

Engine `a06bd7409` seeds the drawable probe's mapped cache slots
and registers the slider fixture's allocation with the checked
allocator before invoking destruction. The drawable callback and
widget lifetime tests passed on macOS ARM64 and on the Linux ARM64
`server,safe` PIE build. The Linux rerun also passed the timer and
two settings comparisons with their artifact root supplied. QEMU
Linux 386 passed the focused callback, material, table, and widget
checks. The prepared macOS ARM64 fault and raw floating-point
controls also passed.

Engine `e0a6019c7` keeps the second live prefab room token at
`0x834A74` in mapped storage. The old `server,safe` build aborted
when the connector stored the token. The revised build passed all
16 public connector and rollback cases.

The client still links 45 Go cgo stubs that call `src/legacy`
preamble definitions. The floor draw, object type parsers, and
radius callbacks are among the typed forwarding functions. An
isolated two-package cgo test used the shared assembly entry from
another package on macOS and Linux ARM64. It preserved typed
pointer arguments, an in-place update, and a signed result.

### Direct callback and death effect calls

Engine `83ad383b2` removes 13 forwarding definitions from the root
`legacy` cgo preambles. Floor draws, object parsers and constructors,
visitors, prefab connections, item amount updates, spell calls, and
world callbacks use the shared ABI frames. The cgo declarations keep
the native pointer, C-int, and narrow integer argument types. Comparing
the old and new calls covered 24 cases at each of `-O0` and `-O2` on
macOS ARM64 and AMD64, Linux ARM64, and QEMU Linux 386, AMD64, and ARMv7.
The portable C fallback passed the same cases. The Windows contract
and two-package cgo probe linked on 386, AMD64, and ARM64.

The focused tests passed on macOS ARM64 and on Linux ARM64 and QEMU
386 with `server,safe`, PIE, `cgocheck2`, and `checkptr=2`. The macOS
client completed 13 GUI scenarios with 24 reference screen matches.
The options audits checked 226 menu and 201 in-game conditions with
mock audio handles. The dedicated server started, changed maps three
times, and quit through its server command.

Engine `9cb3920bb` removes eight forwarding definitions and their C
helper for the nil-object position. Debris, blast damage, push, point
and spark effects, script events, and generator effects call their
existing native entries. Raw addresses travel as `uintptr_t` through
the cgo boundary. The position displacement comes from the native
object layout, and the Go-owned debris output stays pinned during
the call. The comparison matched 48 cases per optimization on the
same six runnable profiles and passed with the portable fallback.
It covered signed results, byte selectors, pointer width, floating-point
words and exception flags. LLVM-MinGW linked the C contract on Windows
386, AMD64, and ARM64 and the Go legacy test package on 386 and AMD64.

The golem, blast, special death, and point effect suites passed on macOS
ARM64 and Linux ARM64 and QEMU 386. The point effect regression checks
the original native address, packet bytes, and signed result through
the new call. Seven macOS GUI scenarios passed on the same engine,
including the special death replay on Fortress. That replay observed
the three C entries, 20 replicated rocks, one generator remnant, and
three actual server sound events. The stock lobby map profile had let
the scenario quit before reaching the host diagnostic.

The default macOS ARM64 client links 25 direct calls to bodies in the
root `legacy` cgo preambles, down from 45 before these changes. The 25
cover eight address conversions, three native stores, two indirect
modifier calls, nine original entry probes or accessors, and three
host `strtol` and `errno` adapters.

### Native pointer storage and modifier callbacks

Engine `a1c684321` removes eight C address conversions and three C
pointer stores. The unaligned damage, skeleton, Material7, and settings
readers reuse the existing Go copy of a native pointer from packed
memory. Aligned Go fields retain typed reads and writes. Foreign
stores copy exactly one pointer representation. Class and collision
callbacks decode their native-width arguments in Go, and Regeneration
uses the address of the exported entry directly.

The pointer regression checks every byte alignment, nil stores, the
unchanged surrounding bytes, and addresses above 4 GiB on 64-bit
hosts. macOS ARM64 and Linux ARM64 and QEMU 386 passed the focused
layout, inventory, window, damage, and pinned-object tests with
`cgocheck2` and `checkptr=2`. The Linux tests also used `server,safe`
and PIE. The macOS ordered-WORD damage controls passed in both Go
and public C modes with the prepared worker. A named test output
retained the Mach-O text symbols, and `-ldflags=-w` omitted DWARF.

Engine `934206473` records the Grip and Inversion callback arguments,
signed results, and scratch values in Go. Both callbacks use the
shared six-argument ABI frame, and the Grip scan calls its exported
symbol directly. macOS ARM64, Linux ARM64, and QEMU 386 passed the
original predicate and inventory comparisons. Existing tests also
confirmed all six native arguments and guarded scratch values during
forced GC on a pinned Go object graph.

Engine `db7b08847` keeps a Go caller's first window event argument
typed through dispatch. Native callbacks preserve the two ABI argument
words. Static text pins a borrowed Go buffer while its foreign record
holds the pointer and releases it when the text changes or the widget
is destroyed. The pointer identity, live UTF-16 contents, and widget
cleanup passed on macOS ARM64, Linux ARM64, and QEMU 386 with strict
pointer checks.

The strict macOS product completed 12 replays of 11 GUI scenarios with
21 reference screen matches. The peer trade replay rendered both
previews and cleared the slots on close. The modifier replay ran ten
cases through the public C entries. The stock secret wall replay
confirmed contact, opening, and the server and client round-trip.
The dedicated server advanced its loop and tick counters at startup
and on all three map transitions, then exited through its quit command.

Engine `5e0271250` uses the Go Windows bindings for high-address
allocation and release. The AMD64 allocator requests top-down
committed memory and rejects mappings at or below 4 GiB. LLVM-MinGW
linked the allocator, GUI, and legacy test executables on Windows
AMD64 and 386. The native Windows gate passed for `a1c684321` and
`934206473`.

At `c09ffa68c`, the default macOS ARM64 client linked 12 direct calls
to root `legacy` preamble bodies. Nine were reference probes or
accessors, and three were host CRT adapters.

### Integer conversion and public diagnostic calls

Engine `ff6215d42` probes the host integer conversion rules in Go.
The probe binds to the host thread's `errno` and restores the caller's
value. Overflow and missing digits retain the host error behavior, and
invalid bases call the native `strtol` entry. The legacy parser keeps
the host `long` width and its UTF-16 end pointer.

The old C probe and the Go probe match with eight concurrent threads
and 256 comparisons per runnable profile. The checks covered macOS
ARM64 and AMD64, Linux ARM64 and QEMU 386, AMD64, and ARMv7, plus musl
and glibc in C23 mode. The C23 profile accepted binary prefixes, and
musl reported an error for missing digits. LLVM-MinGW linked the
probe on Windows 386, AMD64, and ARM64. The retained C integer and
configuration suites passed on macOS ARM64 and Linux ARM64 and 386.
Test commit `6cffb015f` keeps the settings bounds assertion on the
retired blob bytes and also checks their live palette owner.

Engine `03361a502` calls the typed public death, equipment, and
regeneration entries from Go. The skeleton name table uses the engine's
interned C strings. The special death probe reads the C player layouts
through the types generated from the original headers. Fifty-seven
legacy and seven server tests passed per profile on macOS ARM64,
Linux ARM64, and Linux 386 under QEMU with strict pointer checks.
LLVM-MinGW linked the legacy tests on Windows 386 and AMD64.

The default macOS ARM64 client has zero direct links to handwritten
root `legacy` preamble bodies. Disassembly shows the generated
`nox_host_errno` stub calling Darwin's `__error`. The root package
also selects zero standalone C sources across the nine platform pairs
with both default and `server,safe` tags. Conditional fallback
sources, generated ABI stubs, and independent C fixtures still have
their respective build and test roles.

Fourteen GUI replays reached their expected checks, including 18
reference screen matches across the three chapter-one scenarios.
The ImpEgg/Polyp and Skull diagnostics both reached their public
entries when hosted on Fortress, which is now their default map
profile. The dedicated server advanced its tick counters at startup
and after three map transitions, then exited through its quit command.

### OpenAL bindings

Engine `ed58e12e6` calls the typed OpenAL API from Go and removes the
45 AL forwarding functions and four ALC forwarding functions. Go
also selects the optional pause and resume entries. A C call frame
invokes the function pointer returned by OpenAL. The client has zero
standalone C sources in its OpenAL package.

The original single-buffer delete used the source namespace. The
regression allocated buffer and source ID 1, then observed that the
original call removed the source and left the buffer. The Go binding
deletes the buffer through `alDeleteBuffers` and leaves the source
valid. A probe of five scalar getters recorded zero Go allocations
per batch before this change and five afterward.

The strict `TestOpenAL` suite passed on macOS ARM64, Linux ARM64,
and QEMU Linux AMD64 and 386. The macOS checks also exercised the
public C source, default methods, sound packets and ambient playback.
The stock logo passed natural completion, early close, input
cancellation, and renderer retirement. Three client replays
verified the Warrior chapter music and speech, six gameplay sound
phases, and both ambient emitters with range stop and deletion.
OpenAL Soft provided the null output for these playback runs. Both
macOS builds returned an OpenAL device error on the default output
available to this environment.

LLVM-MinGW linked the audio test package on Windows 386 and AMD64
against the OpenAL Soft release import libraries. The ARM64 link
used an import library generated from the same release export list.
Both profiles of the
[Linux AMD64 audio gate](https://github.com/hjyoon/opennox/actions/runs/46248211527)
passed.

### Portable memory and float entries

Engine `4b934164c` derives the drawable union size from the native
door record. Mover pointer reconstruction and the secondary weapon
PE32 store select the original four-byte behavior by pointer width.
The macOS drawable and server tests checked the native layout,
object identity, and sidecar storage.

Engine `3ad59fe33` removes the C fallback implementations for the
four safe memory and string results and the two gameplay float
entries. The public C declarations retain their pointer returns,
and the existing i386 entry passes the float words through its
integer argument slots.

The old C and new Go entries each passed 128 C-call comparisons
per platform on QEMU Linux RISC-V, s390x, and PPC64LE. The checks
covered signaling and quiet NaNs, signed zero, subnormal values,
pointer identity, signed integer fields, four rounding modes, and
the seeded exception flags. The direct C callers also matched all
four safe memory results for native, borrowed, and pinned input
buffers. The new entries passed the direct call comparison on
macOS ARM64 and AMD64. The strict Linux 386 legacy and server
test selection passed the original radial damage and velocity
replays, safe memory results, and native pointer checks.

The macOS ARM64 `server,safe` legacy executable timed out during
startup. A process sample shows the AddressSanitizer initializer
reentering the allocator through the dynamic loader. The isolated
macOS comparisons and the client and server test selections
completed.

The full RISC-V legacy package at `3ad59fe33` reported a missing
monster reference resolver and unsigned `char` arguments. The original
floating-point fixtures report the same 79 failures in the RISC-V
server comparison with both sets of entry points. All 18 supported
platform and tag selections report zero standalone C sources in
`legacy`, `ccall`, and the OpenAL binding. Eight standalone C files
remain in the root `legacy` package for fallback builds. The shared
`ccall` package also retains its conditional C source.

### RISC-V and LoongArch callback and formatting entries

Engine `6ea871cfa` forwards callbacks through the shared register
frames on RISC-V and LoongArch. The two damage callbacks keep their
named stack frames, and the typed C declarations still select the
appropriate Go and assembly symbols. The old C and new entries each
passed 80 general and window callback signatures, eight direct
aliases, two mixed-type callbacks, and both named damage frames on
QEMU Linux at `-O0` and `-O2`. The Go `ccall` tests also passed with
`cgocheck2` and `checkptr=2` on each target.

Engine `32c093e21` saves the variadic register arguments next to the
incoming stack slots, then passes a cursor to the existing Go
formatters. The assembly keeps the native libc calls for decimal
formatting and passes the original double bits. [RISC-V ELF psABI](https://riscv-non-isa.github.io/riscv-elf-psabi-doc/), [LoongArch ELF ABI](https://loongson.github.io/LoongArch-Documentation/LoongArch-ELF-ABI-EN.html)

The existing mixed-argument and cursor-preservation fixtures passed
against the old and new formatters on both Linux targets. Five more
entry checks exercised file output, network and AI logs, broadcast,
and line messages with arguments in registers and on the stack. The
fixed-decimal entry matched the retained C implementation in 15,444
comparisons per optimization level and target, including output
guards, NaN encodings, rounding modes, and exception flags. Clang 19
assembled all four source files for OpenBSD RISC-V and Linux LoongArch.

The Linux RISC-V and LoongArch package lists now select zero standalone
C sources in `legacy` and `ccall` with default or `server,safe` tags.
Engine `b4cff997b` enables the 64-bit monster reference path and uses
signed C `char` in the engine and its fixtures. Both Linux server
executables built with `-tags=server` and printed their help through
QEMU. Nine tests in the full `legacy` package passed on each target,
covering the formatter, AI log, broadcast, and line-message entries.
Gameplay parity on these targets still needs qualification.
Other fallback architectures continue to select the remaining C files.

The default macOS ARM64 client at `e6f42a7d5` selected 150 cgo files
with fixture in the name. Its binary included C functions such as
`g1s_call` and `allocate_shop_fixture`, whose Go callers were
test functions. Engine `7241ed006` moves eight shop fixtures to the
test dependency, leaving 142 files with fixture in the name in
the default client selection. All affected shop tests passed with
`cgocheck2` and `checkptr=2`, and the rebuilt client contained none
of the eight sampled shop fixture symbols. The client still calls
the linked OpenAL extension thunk `callDevicePause` during playback.

### Linux POWER, IBM Z, and MIPS call boundaries

Engine `120563cff`, `0e97e3c47`, `3849b5a30`, `8169ad956`, and
`8d6dfcb18` move the callback frames and variadic arguments for both
Linux POWER byte orders, IBM Z, and the four MIPS combinations of
pointer width and byte order. The frames pass native register and
stack slots to the Go handlers. The formatter uses the IBM Z
register counts and takes narrow integers from the low half of
wide slots on big-endian hosts. [OpenPOWER ELF ABI](https://openpowerfoundation.org/specifications/64bitelfabi/), [IBM Z ABI](https://github.com/IBM/s390x-abi), [MIPS ABI handbook](https://techpubs.jurassic.nl/library/manuals/2000/007-2816-005/pdf/007-2816-005.pdf)

On all seven targets, the retained C and new paths passed 80 callback
signatures, eight direct aliases, two mixed callbacks, and the two
named damage frames at `-O0` and `-O2`. A shared library callback checked
the caller's addressing state after return. The Go callback and
formatting tests passed with `cgocheck2` and `checkptr=2`. They exercised
mixed register and stack arguments, reuse of the caller's `va_list`,
and the five file, log, broadcast, and line message entries.
Fixed decimal output, guard bytes, and exception flags matched in
15,444 comparisons per target and optimization level.

The big-endian POWER Go tests used an ELFv2 musl build. Go's linker
rejected the ELFv1 objects from the first compiler probe. The same
ELFv2 sources also passed the little-endian tests with glibc.

Engine `c8d494765` selects legacy monster reference fixups by pointer
width and makes C `char` signed in the engine and fixtures. On IBM Z,
inlining the extension packet builder triggered an invalid byte-reversed
load in Go 1.27.3. The call boundary restores the server build, and the
packet checks passed with the expected little-endian bytes and object
address coverage. The server binaries on all seven targets built and
printed help through QEMU. Nine tests in the full `legacy` package
passed on each target, covering formatting, AI logs, broadcast, and
line messages. The macOS ARM64 formatter and callback tests also passed
with strict pointer checking, as did the extension packet bounds test.

All 13 Linux architectures listed by Go 1.27.3 select zero standalone
C sources from `legacy` or `ccall` in both the default and
`server,safe` profiles. AIX POWER still selects eight C files in
`legacy` and one in `ccall`. The cgo fixtures and the OpenAL extension
call still contribute C code to the audit. Gameplay on the newly linked
Linux targets still needs qualification.

### OpenAL device callbacks and spell test linkage

Engine `405556814` forwards the OpenAL Soft playback-pause extension
through a native call frame. The Go binding still resolves the procedure
and passes the device pointer through cgo. The POWER ELFv2 frame saves
and restores the caller's TOC, and the Windows/386 leaf carries the
compiler's SafeSEH compatibility flag. AIX retains a typed C fallback.

The preceding C implementation and the native frame preserved the
device pointer and caller state at `-O0` and `-O2` on macOS ARM64 and
AMD64 and on 13 Linux ABIs. The big-endian POWER probe used a
freestanding ELFv2 executable. The other Linux probes called through
a shared library. Windows x86, x64, and ARM64 passed PE linkage.
On Linux ARM64, both implementations passed the OpenAL Soft
playback-focus test under `cgocheck2` and `checkptr=2`. The new frame
also passed that test on macOS ARM64. The test checks that the playback
cursor holds while the device is paused, advances after resume, and
preserves independently paused sources. The native Linux AMD64 audio
workflow passed both profiles at `405556814`.
[Linux AMD64 audio verification](https://github.com/hjyoon/opennox/actions/runs/46257594309)

The macOS ARM64 client passed `solo-warrior-native-audio` and
`host-game-ambient-audio` with OpenAL Soft. The first launches stopped
on the missing `video.bag` in the supplied installation. The completed
replays used the manifest-matched video bags through an isolated asset
view. They checked menu and chapter audio, playback after pause and
resume, and ambient playback and drawable cleanup after a 54-type
catalog check.

Engine `84e9fcd73` moves twelve spell C probes to the test dependency.
The C preambles are byte-identical. The macOS ARM64 default client
selects 130 cgo files with fixture in the name, down from 142. A symbol
comparison confirms that the twelve sampled C probe symbols left the
client and that the native OpenAL entry is linked. All 43 selected
top-level tests pass on macOS ARM64 and Linux ARM64 with `cgocheck2` and
`checkptr=2`, including layout, direct C calls, typed callbacks, and
Go reference comparisons.

The XWIS crash at the original decoder's 12-byte slice boundary was
checked against the repository replacement. The local short-reply
regression and discovery tests passed ten race-checked repetitions,
and the rebuilt client records the `third_party/xwis` replacement.
All four Linux AMD64 products at `5cc7a60b9` passed dependency
verification and the local XWIS fixtures.
[Linux AMD64 verification](https://github.com/hjyoon/opennox/actions/runs/46250581021)

The Windows AMD64 diagnostic reused the three byte-verified test
executables from the failed `b4cff997b` run. All nine ordinary, forced-GC,
and full-suite replays exited zero with no unfinished tests or fatal
signatures. The cause of the original runtime failures remains open.
[Original run](https://github.com/hjyoon/opennox/actions/runs/46252161017)
[Retained executable replay](https://github.com/hjyoon/opennox/actions/runs/46256257185)

### Original function census and cursor calls

The branch merge base `2d691ff42` contains 3,211 distinct C function
definitions in eighteen `src/legacy/GAME*.c` files. A C syntax-tree scan
counts the literal definitions at that revision. The current macOS
ARM64 default client selects zero of those files. Comparing the
historical function names to Go declarations selected by `go list
-deps -json ./cmd/opennox` finds 3,003 matches after normalizing case
and underscores, plus 134 with a matching original six-digit address
suffix. That is 3,137 of 3,211, or 97.7% source correspondence. The 74
other entries need an individual owner or reachability check. The
whole-project maturity estimate uses the existing weighted gameplay,
build, audio, UI, network, campaign, and stability assessments and
gives 79%.
[Weighted estimate](porting-completion.md)

Engine `10b6297ed` routes cursor state, book state, summon lookup, and
tooltip requests directly through Go. Its macOS client drops four
outbound cgo entries and still links the five public C entries.
The tooltip copy uses the original bounded UTF-16 destination.
The C comparison checks short, empty, embedded-zero, invalid UTF-8,
and boundary-surrogate input, including the word beyond the buffer.
Fifteen selected legacy tests pass with `cgocheck2` and `checkptr=2`.
Both isolated warrior hover replays exit successfully and produce
identical hashes for eight screens, text for seven tooltips, and
eight clear events.

Engine `6fa86992a` moves the two C preamble definitions that still
shared names with the baseline, the pointer-returning adapters for
`5125A0` and `516F90`. The native frames preserve the C declarations
while carrying the results as `uintptr` from Go. The original look-at result includes
both an angle word and a live action pointer. The current pending-owner
entry reflects the queued state as zero or one. Both historical caller
sites discarded that result. The test probes cast the results to words
on the C side. The fallback still selects the typed C entries on AIX.

The two frames pass the old/new C comparison on macOS ARM64 and AMD64
and on 13 Linux ABIs at `-O0` and `-O2`. The big-endian POWER
comparison uses a freestanding ELFv2 executable, and the other Linux
probes call through shared libraries. Windows x86, x64, and ARM64 pass
PE linkage. POWER uses ELFv2 TOC setup for the call to the Go export.
[OpenPOWER ELF ABI](https://openpowerfoundation.org/specifications/64bitelfabi/)

The linked macOS client branches from both public symbols to the Go
exports. Seventeen selected tests pass on macOS ARM64 and 28 pass on
each of Linux ARM64 and Linux/386 with `cgocheck2` and `checkptr=2`.
The first Linux/386 run stopped two separately compiled book fixtures
at startup. Passing the emulated loader path to child processes let
both fixtures complete in the final run. An additional Go/386 cgo
probe compared pointer and scalar results 100 times.

The current client dependency selection still contains 621 literal C
definitions in 159 cgo preambles. The syntax scan includes conditional
arms, test probes, and native ABI helpers. It finds zero names shared
with the baseline GAME definitions after the two adapters move.

### Live journal callers and supported native targets

Individual source review locates fourteen previously unmatched definitions
in their current Go owners. Six window, breakable, and secret wall count and
save entries share `writeMapTaggedWalls`. `41B3E0` shares the quest inventory
filter. The seven `GAME5.c` entries `547F10`, `547F20`, `549270`, `5494C0`,
`549800`, `549860`, and `54E850` are covered by the waypoint, melee,
area-strike, and projectile code. Focused tests exercise wall wire order,
inventory loading, live area candidates, path handling, and projectile
subclass and door call order.

The journal broadcasts `427680` and `427770` were also identified. Engine
`a83e9de63` makes them advance through active slots after each mutation and
redraws the local host journal at the removal point. Eight executions of
the sealed x86 bytes compare the service order for empty, single-player,
stable multiplayer, and changing multiplayer lists. The Go test changes
active slots during the first packet send and checks the later recipient,
journal contents, and redraw. The focused journal suites pass on macOS
ARM64 with `cgocheck2` and `checkptr=2`.

Further review traces `484C00`, `484C30`, and `484D70` to the drawable
light setters, `53CC30` to the water-barrel update callback, and
`511CB0`, `511CE0`, `511D20`, and `511DC0` to the script object cache.
The existing strict tests exercise native drawing fields, original
angle and intensity values, live positions, and cache recency.

The four progress-bar helpers `4CAF80`, `4CAFB0`, `4CAFF0`, and
`4CB1A0` use the Go window procedure, callback selection, text and
image drawing. Engine `ce403bc97` restores the 64-pixel measurement
width, separate integer halves for centering, and the smoothing reset
after drawing. The new raster comparison reproduces the offset on
the preceding revision and passes with strict pointer checks on macOS
ARM64 and Linux ARM64. Its test binary also links for both Windows
architectures.

The current Apple Silicon client selection gives 3,003 normalized
name matches and 135 original address matches. With the 26 individual
source reviews, 3,164 of 3,211 baseline definitions have an identified
Go owner (98.5%).

Engine `54999b7d2` restricts product builds to Windows AMD64 and ARM64,
macOS AMD64 and ARM64, and Linux AMD64, ARM64, and 386. It removes the
unused C fallbacks and assembly for the retired architectures. Linux/386
keeps the 32-bit layouts and native comparison path. Windows/386
executions described in earlier sections are historical evidence.
The default and `server,safe` package selections find zero standalone
C sources in `legacy` and `ccall` on all seven targets.
The weighted project estimate remains **79%**.

The Linux AMD64, ARM64, and 386 GitHub jobs built all four client
and server variants, verified their Go metadata, and ran their help
commands. The Linux 386 job also passed native callbacks and the
original comparison tests. It uses Debian multilib after Ubuntu's
32-bit GLib development dependency failed installation.
[Linux products](https://github.com/hjyoon/opennox/actions/runs/46265206898)
[Linux 386 checks](https://github.com/hjyoon/opennox/actions/runs/46265206898/job/141353540849)

Both Windows architectures linked the client, server, and movie player
as matching PE images with LLVM-MinGW. The native CI runners separately
passed server metadata, startup help, and foreign-allocation checks.
Both Windows server suites completed.
[Windows AMD64 server](https://github.com/hjyoon/opennox/actions/runs/46264678115/job/141351885058)
[Windows ARM64 server](https://github.com/hjyoon/opennox/actions/runs/46264678115/job/141351884770)

The Apple Silicon and Intel GitHub jobs each built and started four
product variants.
[macOS ARM64 products](https://github.com/hjyoon/opennox/actions/runs/46264678110/job/141351885004)
[macOS AMD64 products](https://github.com/hjyoon/opennox/actions/runs/46264678110/job/141351885039)

The first Windows release jobs built and verified six products per
architecture. Both reached the final product metadata check and
timed out during the subsequent step. The workflow now logs import
scanning separately, uploads the archive, and bounds each direct
`-h` process by 25 seconds.
[Windows AMD64 release log](https://github.com/hjyoon/opennox/actions/runs/46264678110/job/141351885105)
[Windows ARM64 release log](https://github.com/hjyoon/opennox/actions/runs/46264678110/job/141351885046)

The local chapter-one replay initially reached the menu's primary
installation warning because the isolated data view linked the maps
directory. Both runners now follow explicitly supplied map directory
links before creating their private views in `43cad1911`. Apple Silicon
matched all six chapter-one frames in both normal and HD modes. One overlapping Intel replay had
a different 20-tick frame. Two Intel replays with separate ports matched
all six reference frames under Rosetta. The dedicated server passed
startup, three map transitions, and shutdown using both linked map
layouts.

The Apple Silicon host movement, melee, and inventory replays matched
six more frames. The OpenAL Soft stream and device-focus pause checks
passed with `cgocheck2` and `checkptr=2`. Both Linux AMD64 native audio
profiles also completed. [Linux AMD64 audio](https://github.com/hjyoon/opennox/actions/runs/46264074837)

### Edit fields, session statistics, and the original function inventory

Engine `ec98d1dab` restores the edit-field input routes in `487D70`.
The stock key table sends Escape, Caps Lock, F1–F12, Home, End, Page Up,
and Page Down back to the parent dispatcher. Mouse events 17 and 18
check the tab-stop flag, and event 17 notifies the owner before focusing
the field. The new tests reproduce both differences on the preceding
revision and pass with strict pointer checks on macOS ARM64 and Linux
ARM64. Caps Lock retains the current Go input handler's letter-case
state. The stock host chat replay sends four messages and checks
cancellation and reopening. The main-menu options replay passes 226
checks.

Engine `6a9734830` builds the regular and Quest report fields, serialized
packets, and envelopes in Go memory. The public C field and envelope
entries allocate their return buffers on the C heap. A C caller checks
the padded wire order, source-buffer copies, empty fields, and the
32-bit sequence wrap, then frees the returned packet with the same CRT.
The independent C comparison matches 34 bulk packets. The Quest and
envelope suites pass with strict pointer checks on macOS ARM64, Linux
ARM64, and Linux 386 under QEMU.

The original reporting helpers have the following live Go owners.

| Original entries | Go owner |
| --- | --- |
| `4282F0`, `428540` | Bulk player and pair column builders |
| `4285C0`, `4289D0` | Quest column construction and release |
| `428810`, `428890`, `42ADA0`, `42B810` | Bulk and Quest packet builders and envelope dispatch |
| `42ABF0` | Mask generation in `statsPacketScramble` |
| `42BCE0`, `42BD50`, `42BDC0`, `42BE30`, `42BEA0`, `42C360`, `42C7F0`, `42C820`, `42C8B0`, `42C8E0`, `42C910`, `42C9A0`, `42CA00`, `42CB20`, `42CB80`, `42CBF0` | Typed report field construction and prepend |
| `42C480`, `42CC70`, `42CCE0` | Field serialization and big-endian wire conversion |
| `42C330`, `42C770`, `42CC50` | Report field lifetime |

The other traced entries are the elevator height magnitude at `419A10`,
rank-cell text at `46DC30`, floor raster spans at `4831C0` and `484450`,
edit-field keys at `487D70`, and secondary update-stream records at
`494C30`. The shared quest modifier rule covers `4F2B20`. The intro
buffer reset covers `505060`. Monster action argument clearing, scheduled
action lookup, enemy scanning, and mana target selection cover `509FF0`,
`50A090`, `50CAC0`, and `52E660`. The three default collision registrations
retain their Go no-op callbacks.

Engine `bb6740b1c` restores the XWIS host display from `439CC0`. The
browser takes the account name before the room delimiter and shows it
between the game title and ping. Three executions of the installed
PE32 entry under QEMU agree with the Go parser. The parser also covers
empty and unavailable room IDs. The GUI and discovery protocol checks
pass, and the local XWIS suite passes with the race detector. An
isolated live list request completed on retry after an EOF in the full
external test run. The current macOS ARM64 normal and HD clients each
match all six Warrior chapter-one reference screens.

The macOS ARM64 client selection has 3,003 normalized name matches,
135 address matches, and 71 individually traced Go owners. This
accounts for **3,209 of 3,211 baseline definitions (99.94%)**. The archived
`418840` helper has no source caller and no direct reference or literal
pointer in the installed executable. The original call at `4E5329`
targets a single `RET` at `4E5AB0`. The Go packet queue calls the rate-kick
routine at the same point. These two entries complete the source
classification. The weighted full-project estimate is **79%**.

Engine `5a1b3c8c6` moves eight combat, spell-mask, and report ABI
probes to the test dependency. The syntax scan counts 613 C function
definitions in 154 preambles selected by the default macOS ARM64
client. Its symbol table confirms the removal of all eight probe
calls and the linkage of their ten public C entries. The focused suites
pass 1,423 tests each on macOS ARM64 and Linux ARM64 with strict pointer
checks. Linux 386 under QEMU passes 1,422 tests. They exercise direct
and indirect dispatch, high-address records, packed masks, and the
original report fixtures. The rebuilt host client sends four messages
and cancels and reopens the chat modal. All seven product targets
select zero standalone C files in the legacy and callback packages
with both the default and `server,safe` tags.

### Private-match team setup and the baseline GAME inventory

The Go export for `418840` uses the native private-player records and
team and player owners. It preserves the live team limit, unsuccessful
allocations, raw UTF-16 names, descriptor and membership order, and the
observer fallback on both rendered and headless servers. The team-name
helper writes through UTF-16 unit 20 and preserves unit 21. The archive's
pseudocode gives a return value of 1. The installed PE32 routine returns
4 from its final call to `417D50`.

Four executions of the installed original cover the changing limit,
exhausted slots, a limit of zero, and an empty private roster. The replay
executes the original settings selectors, name and ID stores, membership
check, and gameplay flag routine. The C ABI tests exercise the same
outcomes using the native Go owners with `cgocheck2` and `checkptr=2` on
macOS ARM64, Linux ARM64, and Linux 386 under QEMU. Each ran 362 checks
in the selected team, roster, and record-layout suites.

The last baseline no-op, `nullsub_24` in `GAME5_2.c`, corresponds to the
existing Go export `nox_xxx_noop_4E5AB0`. With the new team setup owner,
all **3,211 of 3,211** definitions in the baseline `GAME*.c` inventory
have a Go counterpart. This census covers that source set. The remaining
Cgo bodies and the runtime qualification of the seven products have
separate evidence.

### Server options application

The `459150` C entry applies settings, publishes team descriptors,
dispatches map switches, and saves rules through the existing Go
services. It composes the map path from the selected name and the
stock `.map` suffix in Go. A focused check verifies the path and the
settings visible to the map switch callback, then checks that editing
returns to the pending settings slot.

The strict macOS ARM64 team, map-rule and settings suites passed. The
host advanced server options replay verified its callbacks at native
addresses. The FlagBall replay joined a team over the network and
observed both carrier hits and ball drops after host configuration.

### Quickbar ABI fixtures

The quickbar layout, owner registration and event probes link from
the test-only Cgo package. The retained C callers still verify the
native pointer slots and real Go exports. Strict tests passed on
macOS ARM64 and Linux 386 under QEMU. The default macOS ARM64 client
now selects 603 literal C definitions across 153 preambles.

### GUI widget ABI fixtures

The C constructor, edit field, list box, and input binding probes now
live in the test dependency. Their public calls still exercise native
window pointers, signed results, and full-width event payloads. The
strict tests pass 30 checks each on macOS ARM64, Linux ARM64, and
Linux 386 under QEMU. The default macOS ARM64 product selects 585
literal C definitions across 152 preambles.

The slider event, pointer slot, and layout probes use the same test
dependency. The C callback signatures and both native layouts are
checked against the public Go entries. The strict suites pass 179
checks each on macOS ARM64, Linux ARM64, and Linux 386 under QEMU.
The Linux ARM64 run used the CI allocator setting to exercise addresses
above 4 GiB. The client selects 574 literal C definitions across 151
preambles after moving these 11 definitions.

### Socket readiness and binary memory files

Engine `22f7e0953` reads UDP readiness through the platform's native
Go syscall binding. It preserves the 32-bit byte count and returns
the original syscall error. The binary memory file has no C call and
now builds without its Cgo import. Both packages select zero direct
Cgo or C source files on all seven supported targets.

UDP readiness tests passed on both macOS architectures and all three
Linux architectures. The native Windows jobs passed the same empty,
queued, and drained socket checks, plus the invalid handle case, with
`CGO_ENABLED=0`.
[Windows AMD64 socket test](https://github.com/hjyoon/opennox/actions/runs/46278908001/job/141396373117)
[Windows ARM64 socket test](https://github.com/hjyoon/opennox/actions/runs/46278908001/job/141396372835)

The macOS ARM64 client passed the advanced server options replay.
The dedicated server built from `cmd/opennox-server` loaded So_Beach,
changed to Estate, Trilevel, and Estate again, then exited through the
console.

### Combat callback fixtures

The Chakram rectangle scan, radial damage, and object damage C probes
move into test dependencies. The C function bodies and Linux 386 raw
float call frame are preserved. The radial damage fixture is shared by
the engine and legacy tests, including mana bomb and monster death
explosion composition. The rebuilt macOS ARM64 client omits the three
previously linked local symbols and retains the public Go entries for
unit scans, radial damage, and object damage dispatch. The selected root
`legacy` preambles contain 565 literal C definitions across 148 files.
The product symbol scan matches 21 other preamble definitions for
caller classification.

The strict macOS ARM64 suites pass 151 engine and legacy tests. The
focused legacy suite passes 148 tests on Linux ARM64 and 137 under
Linux 386 QEMU, which skips 11 tests specific to 64-bit pointers.
The shared fixture passes the three engine composition tests on both
Linux targets.

The macOS ARM64 client matched all three FlagBall charge screens.
The Warrior shuriken replay recorded a projectile launch, 30 damage
to the Troll, and one charge consumed from the equipped item.

### Collision, effects, and bottle slot ABI fixtures

Five C preambles for the collision queue, radial push, toxic cloud,
item use and monster pickup, and bottle slot drawing now build in
the test dependency. The C bodies are preserved. The tests still
exercise direct and indirect entries, callback mutations, and the
actual window, drawable, object, and callback records. All 18
focused tests pass with strict pointer checks on macOS ARM64,
Linux ARM64, and QEMU Linux 386.

The rebuilt macOS ARM64 client retains the five corresponding public
entries. It omits the local probe callbacks and selects 544 literal C
definitions across 143 root legacy preambles. The host replays for
Warrior charge collisions, Push, and Toxic Cloud passed.

### Linux client and dedicated server using release archives

The seven release jobs at `22f7e0953` passed their build and startup
checks. The Linux AMD64, ARM64, and 386 client and server executables
from that run also played the stock scenarios from their release
archives. The three Chapter One starts and the FlagBall charge
replay matched 21 reference screens on each architecture. Each
dedicated server loaded So_Beach, switched to Estate, Trilevel, and
Estate, and exited through the console. The Linux ARM64 container
ran on the ARM64 host. Linux AMD64 ran through Docker's AMD64
emulation, and Linux 386 ran through QEMU. The asset view used video
bags from the owned installation with byte-matching indexes.
[Release build and archives](https://github.com/hjyoon/opennox/actions/runs/46278908001)

At `3e9e279c9`, `go list` selects zero standalone C sources from
`legacy` and `ccall` for all seven supported targets in both the
default and `server,safe` builds. The profile selects four legacy
assembly files and one callback assembly file per target.

### Map ray grid result

The `535250` C entry returns the hit grid as two 32-bit signed words.
The previous cast to `*image.Point` wrote two native Go integers.
On macOS ARM64 the new regression test reproduced a hit at `(10,12)`
as the C grid `(10,0)` followed by overwritten guard words `(12,0)`.
The entry now copies each component into its own C field when the
native ray finds a wall. Clear rays and invalid starts preserve both
caller outputs.

The installed `GAME.EXE` writes the two grid words at offsets 0 and 4.
The PE32 replay ran the entry with a controlled wall-query service
and passed 12 cases covering the four combinations of optional
outputs on a hit, a clear ray, and an invalid start. The matching
Go regression uses a live wall index and guards around the C grid.
Circle collisions, velocity updates, and monster dodge probes now
call the typed Go ray service directly.

The macOS ARM64 client's symbol table retains the public C entry.
The Go-to-C call stub for the ray entry is absent. The client passed
18 Chapter One screen checks and the Warrior charge collision and
secret-wall replays. The wall replay checked the closed wall, opening
sound, and passage after opening. The strict engine, legacy, and
server checks passed 20 tests each on macOS ARM64 and Linux ARM64
and 21 tests under Linux 386 QEMU. The additional x87 check runs
on Linux 386.

### Go 1.27.4 and ordinary native allocations

The release workflow, Docker images, and local build and ABI tools pin
Go 1.27.4. The prepared macOS ARM64 fault test qualified four original
ordered-word cases through the Go and C entries using the actual Go 1.27.4
test binary. The installed PE32 reference passed the code oracle's
3,373 code ranges and 713 data ranges.

The original allocation service at `4041D0` aligns the requested extent
to 16 bytes, rounds a zero extent up to one before alignment, and clears
the allocated bytes. The ordinary Go allocator now owns the same
16-byte-aligned, zeroed storage outside the Go heap. It obtains pages
through `mmap` on macOS/Linux and `VirtualAlloc` on Windows, reuses blocks
within a size class, and releases empty mappings. Resize preserves the
common byte prefix and leaves the old owner valid on allocation failure.
The C sanitizer build still uses CRT allocation for its heap red zones.
Adopted CRT allocations keep their original release path.

Native byte and string comparisons use Go and retain the C comparison's
ordering. An independent libc check passed all 65,536 ordered byte pairs
for each routine and the external CRT adoption, resize, and release.
Allocator tests passed on macOS ARM64 and AMD64 and Linux ARM64, AMD64,
and 386. Windows ARM64 and AMD64 test executables cross-compiled.

The first dedicated-server run caught the console's UTF-16 token cleanup
passing a Go-owned allocation to the CRT free. String cleanup now uses
the registered allocator for those tokens and the CRT for its own
strings. The strict pointer checks and the server package suite passed.
The dedicated server loaded So_Beach, switched to Estate, Trilevel, and
Estate, and exited through the console. The Warrior Chapter One client
replay matched all six reference screens and reached normal cleanup.

### Player bot records and team packets

The normal player-bot constructor at `4FA700` obtains its update record
from the Go allocator. The original executable calls its calloc service
only when the player lacks a bot record, then tests the returned pointer
before initializing it. The team descriptor at `4184D0` now uses a
Go-owned temporary buffer through its existing allocation and release
hooks. The original uses an 18-byte prefix followed by two bytes per
name code unit, sends it through `4E5390`, and releases that allocation.
The strict native fixture comparisons passed for both entries, and the
team packet test checked the registered owner and its release. The
macOS ARM64 FlagBall replay matched all three reference screens and
observed both carrier hits and ball drops.

### GUI animation callbacks

The original animation tick calls its completion addresses at PE32
offsets 56 and 60 after storing the final position and state. The
class selection completion at `4A49A0` caches its continuation from
offset 52, frees the animation, destroys the window, and calls the
cached address. The Go dispatcher keeps that order and resolves
28 installed callbacks by their existing addresses. These callbacks
take no arguments and return a signed 32-bit value.

The GUI package builds and runs its registered window and animation
procedures with cgo disabled. Cgo builds can still invoke foreign
window and animation callbacks through their original call signatures.
The macOS ARM64 GUI suite and the focused macOS AMD64 and Linux ARM64,
AMD64, and 386 callback tests passed without cgo. Both Windows test
binaries cross-compiled. The strict C ABI tests and the menu Options
and Input Settings lifecycle replay also passed.

### Map and save object transfers

The original save routine at `51DF90` calls the transfer pointer in the
PE32 object at offset 704 with the object and a null context, then tests
the full result word for zero. The Go dispatcher now resolves all 28
registered object transfers directly. Handlers with a context parameter
receive the original native pointer. The registry retains the callback
addresses used by the object types and the public C entry points.

Strict tests check the default writer's byte stream through the new
dispatcher, the original C elevator-shaft entry, and the Go elevator-shaft
call with a Go-owned object and context. The latter succeeds with the
minimum signed 32-bit result. An independent map loader fixture still
exercises the external C callback with a full-width bounds pointer.
The Warrior Chapter One replay matched six screens and verified the
Door, Trigger, Hole, Transporter, and Elevator transfer state.

The manual-save replay restored the same stats, inventory, and position
on `900629ba3` and the ported build. Both produced an identical restored
screen with pixel SHA-256 `f485cd24cdb1d5e59b26c9a2fc68d8dbf74c047c79287bf84f8756cd68dae4ad`.
The existing screen expectation remains `ae5a546555b635f2d501ba08632d6f185216d28767717eb5fa2af79036a37497`.
The replay exits at that comparison before starting the fresh process.

### Inventory pickup callbacks

The original inventory placement at `4F36F0` passes the actor, item, and
two 32-bit arguments to the pickup callback. It saves the entire result
and returns it after the placement side effects. The Go registry now
binds all 16 installed pickups, including armor and weapon pickup, to
typed Go calls. The inventory caller keeps the signed result, and
callers that need a boolean test the result for zero.

Strict tests passed with both signed argument limits and the minimum
signed result through the Go path, including objects containing Go
pointers. The public C ABI tests also passed. The armor and weapon
replays used real pickup input and verified LeatherArmor and GreatSword
ownership on the server and client, followed by their return to the world.

### Server object and modifier callback boundary

The server package selects its foreign object and modifier call adapters
only in cgo builds. Registered handlers dispatch through the Go
registries in both builds. The PE32-only damage fallback retains its
pointer-width guard.

The original respawn routine at `4EF750` reads the initializer from PE32
object offset 688 and passes the item with a zero scalar. The registered
thing initializers take one object argument. Respawn now reaches those
same Go initializers directly. The foreign initializer adapter still
passes both entry arguments.

The server package built with cgo disabled on all seven release targets.
Its complete macOS ARM64 test suite passed with cgo disabled and
`checkptr=2`. The focused cgo ABI tests passed with `cgocheck2` and
`checkptr=2`. The dedicated server started on So_Beach, switched to
Estate, Trilevel, and Estate, and exited through the console.

### Drawable callback dispatch

The original render loop calls drawable offset 300 at `475D55`,
`475F58`, and `47601D`, passing the viewport then the drawable.
The first call tests the full 32-bit return value for zero. The 68
stock DRAW callbacks now bind their existing addresses to Go functions.
The registry supplies the draw kind and parser, and the default debug
callback follows the same typed dispatch. C exports and the foreign
callback adapter preserve the pointer arguments and signed result.

Go 1.27.4 builds the client package with cgo disabled on all seven
release targets. The macOS ARM64 client suite passes with `checkptr=2`,
and the focused cgo tests pass with `cgocheck2` and `checkptr=2`.
The default Draw test checks the minimum signed result through the C
entry and then through Go with a Go-owned drawable payload. The Warrior
Chapter One replay matches six screen references. The projectile replay
renders decoded projectile and spell effects and observes expiry.

The host inventory replay stops at its first stored screen comparison.
The pre-port and ported builds produce identical PNG bytes with a pixel
SHA-256 of `3295126c3ce6ef17477111edec7f92eb5982d8d9d60af6807de04cbe1fe80535`.
The stored reference expects `f13a2f33bdbcfc866c9d456213fef15a488602033972ad4f1ea5f1f16c140f91`.

### Inventory and quest preview drawable calls

The original equipped weapon, alternate weapon, inventory tray, and
potion slot call drawable offset 300 at `465D91`, `462676`,
`4645E4`, and `471AE9`. The quest guide at `44F300` calls the same
slot for its icons, beginning at `44F47C`. These callers now use the
typed Go draw dispatch. Each inventory caller retains its nil slot
check, and the quest guide takes the raw slot path. The inventory
viewport export and native callers refresh the same viewport record
from the 13 PE32 words.

The strict pointer tests pass for the quest draw hook, including a
drawable carrying Go-owned data, and for the inventory and quest
fixtures. The Warrior inventory clipping replay matches all five
screen references. The Solo Quest replay dismisses the guide and
advances through the stock exit to the second stage. A differential
host replay captures identical PNGs for opening the inventory,
dragging the item, and dropping it. The replay uses separate temporary
scenario directories for these captures.

### Screen particle draw calls

The original loop at `431759` reads the callback from the particle's
first word. It saves the next particle from PE32 offset 44 before
invoking the callback, which can release the current record. The Go
loop routes that callback identity to `drawScreenParticle_489700`
and keeps the viewport and GUI flag updates in the same order.
The positions use signed 16.16 coordinates. The radius, countdown,
resize mode and interval occupy the original bytes at offsets 40–43.
The public C entry and an external callback take the viewport and
particle pointers. [Original comparison G447](original-differences.md)

The strict ABI test checks the C return and release, then traverses
two live particles that are freed by their Go draw callbacks. The
book and drawable layout suites pass under the same pointer checks.
Warrior Chapter One matches six screens, and the host spellbook
replay picks up and drops the same world item. The Options replay
passes all 226 checks with mock audio handles enabled. The initial
no-audio profile produces the same 11 audio-control failures on
the control and ported builds.

### Client map ObjectData dispatch

The special map reader dispatches the selected callback at `426FCE`
and tests EAX for zero at `426FD5`. The client ObjectData parser at
`4AC610` reads from the active map stream and uses no callback
argument. The Go client now invokes that parser through a typed
function with a signed 32-bit result. The C export also invokes the
same parser through its zero-argument ABI.

The strict map tests pass for both entries on empty sections,
unsupported versions, writable streams, unknown types, and server
objects skipped by record length. The Warrior Chapter One replay
reads ObjectData from War01a and matches six screens. The host color
light replay reads ObjectData from So_Lod and Bludeath, finds 38 map
lights, and verifies the new light's grid and rendered color.

### Floor and edge image reference allocation

The original floor and edge readers allocate PE32 pointer tables at
`485C3A` and `485E56`. The Go readers allocate each table through the
shared native allocator, using host pointer width and the existing
record count. They release partial tables on a truncated image name or
missing edge trailer. The existing tile and edge destructors handle
the attached tables and keep the foreign CRT release path.

The strict pointer tests pass for empty table ownership, truncated
input, region loading, and edge callback dispatch. Warrior Chapter One
matches six screens. Solo Quest advances from `g_lotdd` to `g_swamp`
through the real exit and verifies movement and stock generators on
both maps. Two broader reference probes encountered harness conditions.
The isolated C sanitizer child hit its 10-second limit and the tile
list oracle requires a prepared `INITIAL_ARTIFACTS` directory.

### Audio source and cache allocation

The original audio pool at `4BD280` allocates one linked block and
releases its base at `4BD2D0`. The source, device, context, and cache
owners now use the shared native allocator for zeroed memory. Their
public C layouts and release entries continue to accept native pointers.
The release path also accepts a foreign allocation through the CRT.

Go 1.27.4 passes the strict allocation, C layout, audio context, and
cache lifecycle tests. The stock Warrior replay uses OpenAL Soft to
play menu audio, chapter music and dialog, and playback after leaving
the pause menu. The host ambient replay checks all 54 stock emitter
types, continuous and random-delay playback, distance stop, and
release of both controlled owners on ordinary drawable deletion.

### Server services and clock declarations

The Go server service and script VM interfaces now build independently
of their C exports. Both builds use the same frame, tick-rate, and
platform tick hooks. The cgo-disabled clock test reads the live Go
world at zero, the unsigned limit, and the signed boundary. Strict
tests also pass the four-timer original fixture and its C entries.

The Go 1.27.4 cgo-disabled dedicated build reports 425 unresolved
references across 274 names, down from 581 references across 281
names. The remaining errors include the audio backend and inventory
transfer dependencies. The cgo server starts on So_Beach, switches
to Estate, Trilevel, and Estate, and exits through the console.

### Client service and image reference declarations

The client, renderer, and input interfaces and the image reference
records now build independently of the C video-bag and input exports.
The image reference keeps the 32-byte name, 64-byte alternate name,
and pointer at offset 96. Its size is 104 on 32-bit builds and 112 on
64-bit builds.

The Go declarations build with cgo disabled on all seven release
targets. The macOS ARM64 test passes name truncation, pointer round
trips, and live frame access with `checkptr=2`. The rendered client
passes the strict quest, cursor, and input tests. The Options replay
passes 226 checks, and Solo Quest reaches its second stage through
the stock exit.

### Inventory stream and object type lookup

The original inventory reader at `4F3E30` tests the signed count
before fetching the owner. Its version comparison at `4F3E51` selects
the object type table at version 60. The Go inventory reader, encrypted
stream helpers, and type lookup hook now build with cgo disabled. The
public C export delegates to the same reader with 16-bit version and
signed 32-bit count.

The cgo-disabled check passes zero and both negative count boundaries
before any global service is resolved. The strict transfer tests pass
with the legacy name and type-table cases, recursive transfer,
insertion order, and failure boundaries. The client replay creates an
isolated stock autosave, restarts, selects it, and moves the reloaded
Warrior. At this step the complete cgo-disabled server build reports
390 unresolved references across 270 names.

### Game2 audio bank and voice allocation

The audio bank, contexts, samples, and voices use the shared native
allocator for zeroed memory. Fixture-provided allocation and release
remain paired, and the bank and voice layouts stay at their native
width. The audio backend reaches the same non-logic random stream
directly. The effect filter at `453080` retains the low five bits of
the x86 shift count and selects the same effects or weapon mask.

Go 1.27.4 passes the strict audio, allocator, ambient, and filter ABI
tests. The Options replay passes all 226 checks. Real OpenAL Soft
playback verifies player damage, walking, running, and the 54-type
ambient catalog. The ambient replay starts both continuous and
random-delay emitters, stops them at a distance, and releases both
through ordinary drawable deletion. At this step the cgo-disabled
server reports 353 unresolved references across 249 names.

The ordinary-clock run verifies all six gameplay sound phases through
OpenAL Soft, including pickup, drop, and attack. Earlier attempts
timed out in the equipment interaction. The pre-port control also
timed out waiting for the dropped weapon to reappear.

### Native byte and UTF-16 helpers

Byte buffer copies, bounded byte reads, UTF-16 copies, and raw pointer
decoding compile without the C string adapter. The raw byte pointer
reader uses the shared Go allocator's byte decoder. Typed entry
points keep their buffer lengths and terminator behavior.

Go 1.27.4 passes strict cgo-disabled cases for nil pointers, raw
non-UTF-8 bytes, UTF-16 Hangul and surrogate pairs, and truncation
at the buffer boundary. The host multiplayer replay sends four
messages through the real packet path, including a Hangul IME
commit, and verifies cancellation and empty submission.

### Framebuffer row publication

The original edge draw body at `48109E` loads the framebuffer row
table, whose entries address 16-bit pixels. The renderer publishes
the same native-width row addresses through a typed Go slot. The
edge draw adapter and the mode and backbuffer ownership probes
read that shared slot.

The row publisher builds with cgo disabled on Go 1.27.4. The strict
mode-transition, backbuffer, and wall and floor edge tests pass.
The stock Warrior Chapter One replay matches all six screens and
returns from the gameplay mode to the menu.

### Unit movement and the map-load word

The PE32 unit move at `4E7010` checks the object and its immobile
class bit before loading either coordinate. The Go move adapter
shares that gate between the C export, fall updates, and teleport
point dispatch. Its Go service declarations and save services
compile with cgo disabled. The map-load setter and getter at
`4DCC70` and `4DCC80` access one 32-bit word. The Go core keeps the
signed read, and the public C setter returns the original input.

Go 1.27.4 passes the strict movement, elevator, teleport, saved-game
gate, and signed C/Go flag tests. Solo Quest moves on `g_lotdd`,
activates the exit, and moves again on `g_swamp`. A separate replay
writes an autosave, selects it in a fresh process, and moves the
reloaded Warrior. The cgo-disabled server reports 336 unresolved
references across 243 names.

### Player protection records and checksums

The original allocator at `56F280` clears a 16-byte PE32 node with
token and value words at offsets 0 and 4. The record now uses the Go
native allocator and host-width links. The public `56F2F0` entry
transfers a CRT node to the same ownership table. Removal and the
`56F3B0` clear walk release both origins and preserve the next-pointer
read before release. Mask rotation keeps the original RNG arithmetic,
signed token checks, checksum updates, and word swaps. The original
notification target at `560840` returns immediately.

The strict tests compare the sealed original RNG stream and validate
C lookup and removal of a Go-owned node in a mixed list. A cgo-disabled
probe checks unsigned stat addition, remasking, signed token results,
and cleanup. The Warrior replay applies and receives damage against a
stock spider. The Wizard replay matches five screens, changes spell
sets, and writes a co-op save through the map exit. The cgo-disabled
server reports 327 unresolved references across 240 names.

### Memory blob initialization without cgo

The eight original memory blobs, their native allocation, and the
legacy lookup order now initialize independently of the C accessors.
The C storage export still returns each buffer's live address and
size. C invalid-access checks retain their existing diagnostics.

The Go 1.27.4 cgo-disabled layout test passes on macOS ARM64 and
builds on all seven release targets. It checks the original base
addresses, end pointers, fallthrough order, and overflow bounds. The
strict C fixture also checks that all exported storage pointers alias
the Go buffers. The dedicated server starts on So_Beach, switches
to Estate, Trilevel, and Estate, and exits through the console.

### Server access-list ownership and persistence

The original allowed-user entry at `4168A0` allocates one list
record, appends it, and refreshes the access window. The allowed and
banned lists use the shared Go allocator for new records. Their
release path also accepts CRT allocations. Server lifecycle and
admission code traverse the same records directly, and the public
C entries retain the original layouts and pointer returns.

The strict tests cover the original list operations and file bytes,
C removal of a Go allocation, and Go removal of a CRT allocation.
The cgo-disabled probe reads and writes the stock access-list format
and expires a temporary restriction. The host replay opens Advanced
Server Options and verifies its state and callbacks.

### World words, settings flags, and buff iteration

The world word table uses 15 Go DWORD fields in the C declaration's
order. Both settings cells retain their addresses, widths, and guard
bytes. The original `40E090` clears a single settings DWORD.
The buff iterator at `424CB0` reloads the signed count at `0x597244`
and advances across the table at `0x5971D0` in four-byte steps.
The Go iterator keeps that layout and calls the native buff test.

The cgo-disabled layout test passes. Strict tests pass the original
settings scalar and flags comparisons, live aliases, and buff
iteration and save order. The host replay passes Advanced Server
Options. The Wizard uses Haste and Protection From Fire on self and
NPC targets and observes natural expiry in both client and server.
The cgo-disabled server reports 307 unresolved references across
228 names.

### Unit health and enchantment bindings

The original health setter at `4E4560` reads the health owner before
updating sync state and held-item checksums. The enchantment removal
at `4FF5B0` masks the active bit, then clears the timer word and
power byte at their original widths. Health and enchantment service
bindings compile as Go, and their C entries preserve pointer-width
health results and signed enchantment arguments.

Strict tests pass for live health owners, buffs, sync fields, and the
public C entries. The host Warrior replay observes the real stun
effect and its natural expiry. A second replay applies real unarmed
damage and kills the stock spider. The cgo-disabled server reports
293 unresolved references across 223 names.

### Typed legacy formatter

The byte and UTF-16 formatting core now compiles independently of
the C variadic entry points. The entries use the original `va_list`
layouts and pass Go the live register-save and stack cursors. The
C ABI uses the host CRT for fixed decimals and carries its rounding
mode and floating-point flags. The cgo-disabled formatter performs
the bounded fixed-decimal conversion in Go.

Go 1.27.4 builds the typed formatter test on all seven release
targets, and it passes on macOS ARM64 with cgo disabled and
`checkptr=2`. The strict C tests cover mixed register and stack
arguments, fixed decimals, buffer boundaries, and the format abort
diagnostic. The host chat replay passes four sends, Hangul IME,
cancellation, and empty submission. The cgo-disabled server reports 289
unresolved references across 222 names.
The host console replay also passes all 44 commands.

### Map polygon allocation

The PE32 remap constructor at `420C40` allocates two DWORDs followed
by the previous head pointer. The Go remap list uses the same two
words and a native-width link. The polygon editor and map reader use
the shared allocator for vertex arrays and editor data. Polygon
teardown releases native and CRT owners through the existing flag.

The cgo-disabled allocation test and strict polygon checks pass.
The arena replay loads So_Lod and Bludeath and verifies the rendered
light after the map switch. The Wizard matches five Chapter One
screens and writes the map and player save through the active exit.

### Generated waypoint ownership

The original `579E70` clears a 516-byte PE32 waypoint and sets mask
`0x1000000` at offset 480. The Go allocator clears the native-width
record and sets that mask. The temporary list owns its container.
The waypoint owner transfers to the published list when a prefab is
placed. Both paths release the original allocation through the
shared allocator, including CRT waypoints accepted by the C ABI.

The waypoint constructor builds with cgo disabled. Strict tests
exercise the public allocator, temporary teardown, publication and
teardown, and linked CRT control records above 4 GiB. The Game4
waypoint and map transfer tests pass with those pointer checks.

### Gold operations and inventory restore

The original `4FA590` adds a signed DWORD to the player's balance.
The subtraction at `4FA5D0` checks the unsigned amount, floors the
balance at zero, and passes the negated DWORD to protection. Go
inventory restore, shop, and object operations share these bindings.
The C entries keep their signed addition and unsigned subtraction
arguments and return the protection result.

The cgo-disabled and strict C tests pass the signed and unsigned
boundaries, native pointers, inventory restore, and shop operations.
The real gold pickup changes both client and server from 100 to 137.
Purchase, sale, and repair produce balances of 60, 100, and 50 in
both exact builds. The pre-port and ported shop runs produce seven
byte-identical PNGs. Their first frame has pixel SHA-256
`101d9bb14ce3f36687f589f89abc8fc4e2ce161ed3e59dea98879014bc6cf07c`.
The stored reference expects
`ce20c9b5e77d6e322d2ebecbeb9098a8a873cb123c8d2230157d6c81b0494e7e`.
The cgo-disabled server reports 282 unresolved references across 219
names.

### Damage and timer game flags

The original `40A5C0` masks the game word from `0x5D53A4` and
returns a canonical zero or one. Damage and timer services now read
the same Go flags directly. The C entries preserve their existing
word and boolean results. The wall damage and player-state hooks
also compile independently of their C entries.

The strict tests pass the original four timers, native damage flag
adapters, and pinned object controls. Both stock powder barrel
variants reproduce radial player, monster, and NPC damage with
audio and ordinary cleanup. The environmental replay passes 24
cases. The cgo-disabled server reports 270 unresolved references
across 214 names.

### World pointer owners and local player

The original trade entry reads the local player pointer from
`0x853BB0` at `42E859`. The Go owner table keeps six native-width
slots and two signed focus counts in the C layout. The local player
uses a typed reference and publishes the same address in the ABI
word. The quickbar, tile-head, and drawable accessors compile with
cgo disabled.

The layout test builds on all seven release targets and passes on
macOS ARM64. Strict tests pass local-player, trade, talk, collision,
floor, and quickbar checks. The Wizard replay matches five screens,
opens and closes the quickbar, and writes a co-op save through the
map exit. The cgo-disabled server reports 261 unresolved references
across 210 names.

### Client interface words

The original shop and dialog accessors at `478030` and `47A260`
load one DWORD into EAX. The Go owners keep the 11-word C layout.
Go interaction reads preserve signed scalar results and unsigned
player gold. The exported C accessors use the same storage.

The cgo-disabled layout and signed-width test builds on all seven
release targets and runs on macOS ARM64. Strict UI, trade, talk,
and network tests pass. The host gold replay updates both sides
to 137. The quest item sale is rejected, the client and server
retain a balance of 100, and the shop closes through the server
acknowledgement. The cgo-disabled server reports 259 unresolved
references across 208 names.

### Game4 and map generation allocation

The original map generator at `504290` checks the list record
allocation before linking it and calls calloc with count 1 and size 36
for the payload. OpenNox Game4, map generation, and world tile backing
now use the shared Go-owned zeroed allocator. The nullable C interface
still returns nil on overflow and provides a freeable zero-size
allocation. C-owned controls retain their matching release path.

The default allocation test passes with cgo disabled in both ordinary
and safe builds. Strict pointer tests pass the Game4 temporary lists,
map objects, waypoints, and world tile records. The dedicated server
loads So_Beach, Estate, Trilevel, and Estate again before exiting with
status 0. The cgo-disabled server reports 256 unresolved references
across 206 names.

### Server player list and drawable allocations

The original server player window at `457140` allocates its list
record, initializes the links, and publishes the record before copying
the player name and network code. The current native list record and
the static and animated drawable loaders now use the shared Go
allocator. Both release paths also accept foreign CRT memory. The
drawable fixture can still request high addresses explicitly.

The allocation providers build with cgo disabled. Strict tests pass
server list, drawable, inventory, and floor native controls. The
Warrior replay matches six reference frames. The hosted Advanced
Server Options replay verifies both checkboxes, the selected radio
button, and editable text.

### Focus callback records

The original `42EBCA` sizes the array as the new count times 20
on PE32. Native records keep their platform's C size. The Go
allocator now grows and releases both focus arrays. The C callback
signature and the live reload of the array and count after each
callback are preserved.

The strict C entry test reenters registration from a callback and
observes calls in the order 4, 1, 2, 3. It also verifies release of
the replaced allocation and shutdown cleanup. The Warrior replay
opens and closes the Escape menu with both builds and produces
byte-identical PNGs. The original stored reference expects pixel
SHA-256 `bae8ac36db905adc8e6ca291a7da5a8295fbd581db9d119a53ac40a485e65c08`.
Both builds produce
`e94064916548df20da0e6f45bc411b92be165ba7e488fa34c3c6791db6898d1f`.

### Escape menu ownership and visibility

The original `446360` returns zero for a null window and otherwise
returns the inverse of flag bit 4. The typed Go window retains the
same address for C menu calls. Destroying the current window clears
the reference. Destroying an earlier window leaves the current one
available.

The visibility and lifecycle test passes with cgo disabled and under
strict pointer checks. The before and after Warrior replays open and
close the menu and produce the same PNG as the focus allocation
comparison. The cgo-disabled server reports 254 unresolved
references across 205 names.

### Player values, abilities, and mana recharge

The original `4FD030` checks class bit 2 before forwarding the
full signed recharge amount. The Go service preserves that gate and
the C entry's result width. Player value refresh and ability grant
now read the same quest state, UTF-16 length, and protection mask
directly from Go.

Strict tests pass the original Wizard level matrix, signed player
levels, ability gating, and the signed recharge limits. In the
Wizard replay, Haste and Protection from Fire both cast on the
player and another unit. All four screens and both natural expiry
checks pass. The cgo-disabled server reports 249 unresolved
references across 203 names.

### Inversion and Grip modifier dispatch

The original `4E03D0` writes a canonical DWORD from the signed
modifier strength comparison. At `4E042D` the Grip scan compares
the attached modifier callback to the original Grip identity before
calling it. Known stock callbacks now dispatch to Go using the live
item, argument, strength, and ownership fields. The C entries and
their registered identities remain callable. Foreign callbacks use
the existing C transport when it is available.

The cgo-disabled stock test covers signed strength boundaries and
native inventory records. Strict tests pass the Inversion inventory,
public predicates, and monster entry comparisons. The hosted
modifier replay verifies 10 scenarios and 40 real C entry calls.
Six AI replays verify natural casts from Wizards and Urchin Shamans,
returned missile damage, and missile cleanup. The cgo-disabled
server reports 234 unresolved references across 192 names.

### Secret wall list allocation and release

The original clear routine at `41073A` reads the next link before
freeing the current node and clears the head after the last record.
The Go list now shares one allocator with map wall loading. The
same native head, next link, full-width addresses, and C entry
results are preserved. Foreign CRT controls release through the
existing matching allocator.

Strict tests pass the live C list, pinned Go list, observer
reentry, and versioned map wire layout. The map test also verifies
ownership of temporary records and cleanup of published records.
Two stock secret walls open upon contact, allow crossing in both
directions, and play one sound each. The cgo-disabled server
reports 229 unresolved references across 189 names.

### Floor definition table and tile capacity

The original `410F60` allocates 128 row pointers and 128 tile cells
per row, with 44 bytes per PE32 cell. The Go owner keeps the existing
native row capacity and uses typed tile definitions. The C view and
Go loaders share the count and all 176 definitions. Compile-time
checks compare the C and Go aggregate size and the definition offset.

The cgo-disabled layout test builds on all seven release targets
and runs on macOS ARM64. Strict tests pass terrain parsing, image
release, viewport reads, edge callbacks, map codec and brush
operations. The secret-wall and 20-stage Quest replays exercise
terrain loading and rendering. The cgo-disabled server reports 226
unresolved references across 187 names.

### Shared addressable game words

At original `52CA80` and `52CA99`, Mark loads and conditionally
stores the same glyph type DWORD. The Go word table retains the 50
addressable fields, their order, and their initial values. Glyph and
meteor casts use the same live cache cells. Collision scalars keep
their original IEEE-754 bits for 40 and 100. The reliable packet
mirrors keep their native pointer-width guard.

The cgo-disabled word test builds on all seven release targets and
runs on macOS ARM64. Strict original comparisons pass the shared
glyph and meteor fields, rigid collision coefficients, and the
native reliable queue controls.

### Quest map selection

The original `4D105E` consumes the logic RNG before reloading
history count at `4D1063` and last index at `4D1078`. The Go
selector uses the same RNG, signed 32-bit fields, and native
pointer to the selected name within its 32-byte record. Quest
startup, exit collision, and reset votes call the Go selector
directly. The C entry returns the same pointer.

Strict tests pass signed counters, random-boundary reloading,
observer order, and null and high native names. The hosted Quest
replay completes 20 stages with the map oracle and terminal
stage-20 score and gameplay captures. The cgo-disabled server
reports 214 unresolved references across 180 names.

### Client audio timer and state ownership

Original Game2 audio init at `451885` publishes the context and
bank before its null test. The same init and shutdown can now read
the effects timer and write the initialization word without
cgo. The shared client audio owner preserves the C layout with
two native pointers followed by ten DWORDs. Music and dialog
services bind directly to those same words.

The cgo-disabled layout and timer identity test builds on all
seven release targets and runs on macOS ARM64. Strict Game2
and source audio tests pass. The ordinary-clock Warrior
OpenAL replay plays the intro, chapter music, and voiced
dialog, then closes the client. The cgo-disabled server reports
209 unresolved references across 177 names.

### Game settings providers and equipment masks

The original `4161EA`, `4161F4`, and `4161FC` call the spell,
weapon, and equipment masks before reading player count and limit.
The Go providers preserve that ordering, the mask sizes, the
signed game data word, and the settings layout. The C adapter
retains host plain-char signedness. The cgo-disabled release build
uses the verified ABI default for its target.

Strict original and live layout tests pass settings, equipment
masks, network table fields, and UI deltas. The hosted Advanced
Server Options replay changes both checkboxes and the selected
radio option and verifies the text field. The cgo-disabled server
reports 200 unresolved references across 170 names.

### Binfile handles and map script reads

The original map script reader at `5027A9` reads one four-byte
length, then reads that many bytes through the same binfile handle.
The Go handle registry and read operations are shared by map
scripts, settings, and the C file entries. The reader preserves the
existing EOF latch and encrypted cursor semantics.

Strict tests pass original script metadata, high handles,
encrypted theme data, and plain and encrypted settings. The
standalone theme reference fixture's sanitizer child reached
its timeout in the before and after builds. Its optimized case
passes. An autosave restores the Warrior and he moves normally.
The cgo-disabled server reports 193 unresolved references
across 164 names.

### Quest stage, difficulty, and scale

The original `4E3CA0` widens a binary32 value through x87.
The stage at `4E3CC0` reads a signed DWORD, and `4E3CD4`
stores the exact bits. The Go providers use those same words,
preserve the float and NaN behavior, and read the current Quest
player count through the Go server.

Strict scalar, difficulty, scale, and player count tests pass.
The host Quest replay traverses the exit, loads g_swamp, and
continues in stage two. The cgo-disabled server reports 191
unresolved references across 163 names.

### Map restore ownership and migration

The original `516FCF` and `516FDA` look up both script IDs
before assigning an owner and then follow the next record.
The Go pending owner store resolves newest entries first and
preserves both signed IDs. Map restoration and transfer checks
use the Go mode hooks, cleanup DWORD, and the existing offline
monster and co-op pixie predicates.

Strict tests pass ownership result width, missing IDs, restore
branch order and notifications, and both migration predicates.
The stock Warrior autosave replay selects the isolated save,
restores the player, and verifies movement. The cgo-disabled
server reports 179 unresolved references across 154 names.

### Pending collision and object enable state

At `537616` and `537620` the original checks the update and
collision callbacks before testing flags and special object types.
Go now owns the queue services and both state words. The C entries
keep the original callback identities and native signatures. The
exception for Fist and Undead Killer requires an actual callback
identity. The object on and off paths use the same queue and
elevator audio through typed Go services.

The cgo-disabled special-handler gate test passes. Strict original
queue, radial, object state, and elevator tests pass. The real
Warrior elevator completes its player round trip. The cgo-disabled
server reports 173 unresolved references across 151 names.

### Projectile, trap, and spell effect services

The original spark and projectile trail entries at `53ADC0`
and `53AEC0` preserve their distinct return and lifetime
rules. Their Go runtime uses the same direction words, logic
RNG, spark factory, and collision wake service. Scorch,
arachnaphobia, trap door, and Undead Killer update providers
also compile with cgo disabled, while their C entries keep
their existing argument and result types.

Strict original and live pointer tests pass spark, trail,
radial push, state changes, and Scorch. The hosted projectile
replay decodes SentryRay and GreenZap, verifies five ricochets,
and observes renderer expiry and queue cleanup. The cgo-disabled
server reports 165 unresolved references across 147 names.

### Sound set encrypted binfile services

Original `424181` opens the path in mode 0, `42419D` sets
key 5, and `4241BA` reads the first token. The Go sound set
parser now uses the same handle, open, key, token, and close
services directly. C entry result widths and the existing
parser observer order are preserved.

Strict tests pass the original sound set matrix, encrypted
file parser, and retained names. The ordinary-clock OpenAL
replay verifies 54 ambient types, continuous and random-delay
playback, and range and drawable cleanup. The cgo-disabled
server reports 157 unresolved references across 140 names.

### Settings text and rate services

The original settings reader at `409494` requests one byte and
checks the error latch at `40949A`. The Go reader uses the same
token and comparison rules. Bounded case-insensitive comparison
keeps the C host locale fold where the C entry is available.
The standalone Go build folds ASCII. The rate update notifies
through the existing reliable Go server transport.

The cgo-disabled comparison test covers NUL termination,
zero length, and bounded ordering. Strict named bitmask and
settings tests pass plain and encrypted files, original byte
spans, flag masks, and rate observer order. The hosted Advanced
Server Options replay verifies the checkboxes, radio group,
and editable setting. The cgo-disabled server reports 151
unresolved references across 136 names.

### Radial force call services

The original `52E040` retains the origin pointer and copies
the optional callback and its argument before candidate
traversal. The Go force entry uses that same point, callback
words, radius calculations, and queue wake. The C ABI keeps
its transport for native foreign callback addresses. Stock
Go effects use the Go path with no foreign callback.

Strict original root and candidate controls pass full-width
points and callback arguments. Pull and Push spell tests pass
the real binding. Both stock powder barrels damage the
intended player, monster, and NPC while leaving the outside
target unchanged. The cgo-disabled server reports 149
unresolved references across 135 names.

### Native object and casting lookups

Original `424300` returns nil for an absent or non-monster
object and otherwise reads the sound set pointer from the
monster update record. The same Go service now feeds the
cast and damage paths directly. Coordinate reads keep both
float words and the existing movable gate. Go providers also
expose the trace-ready word, crown type cache, and object
type and cast callbacks.

Strict tests pass original trace and direction records,
cast arguments, crown and team controls, and the apply-force
fault order. Six live AI replays verify natural casts,
reflected damage, and missile cleanup. The cgo-disabled
server reports 138 unresolved references across 127 names.

### Player reset and default equipment services

The original cooperative level path at `4EF16C` stores byte
10, protects that byte, and refreshes player values in order.
The Go reset path uses the native protected stat, spell and
ability hooks, modifier assignment, inventory placement, and
custom waypoint cleanup. C callers keep the modifier result
and the same native record addresses.

Strict level, respawn item, equipment, player initialization,
and reset tests pass. The hosted Quest replay restores full
health through all three death and respawn cycles, including
the game-over restart. The cgo-disabled server reports 120
unresolved references across 116 names.

### Item respawn state and decay

Original `4EC5B5` clears the respawn head before releasing
the allocator's records and enables additions at `4EC5C8`.
The Go owner keeps the same native pointer cells and DWORD
gate. The item decay entry preserves conversion to an unsigned
frame count.

Strict allocator, removal, and scheduler tests pass, including
native respawn records, a due item, and restoration of a moved
wand. The hosted treasure replay picks up and drops the same
potion through player input and verifies the server and client
state. The cgo-disabled server reports 116 unresolved
references across 113 names.

### Quest client key state

- The three final player DWORDs hold Quest rank, details, and key state. The
  C ABI layout checks bind the native field offsets and widths to the header.
  Byte updates preserve the other three bytes in the corresponding DWORD.
- GAME.EXE `004D9DF0` and `004D9E30` emit five-byte `F0 16` and `F0 17`
  packets for the two key markers. The stored markers count as present only
  when their byte equals one. The Go-only marker test checks all 65,536
  combinations and confirms that reads leave the player data intact.
- The stock Quest host loop verified 16 report checkpoints across acquisition,
  manual drop attempts, and transition to the next stage. The client inventory,
  server cache, and decoded key markers agreed at each checkpoint.

### Server settings eligibility services

- The native eligibility routine at GAME.EXE `0040AA70` now resolves the
  signed team lookup argument and traverses native player records directly.
  The original team-count byte truncation, signed player comparison, and
  nil traversal terminators remain at their original decision points.
- The default and pinned Go-pointer service tests exercise the linked paths.
  A stock hosted game opened Advanced Server Options, edited the value to
  `123`, and received the native checkbox and radio callbacks.

### Client map sprite services

- The Go sprite stream loads the existing type, modifier and object TOC
  services directly. The retained GAME3 entries at `004ABDA0`, `004AC020`,
  `004AC610`, and `004AC6E0` keep their byte counts, short inputs, and native
  drawable addresses. Client sprite and briefing classification share the
  same DWORD masks `0x400000`, `0x18`, and `0x20400000`.
- The retained C fixtures and Go tests cover signed sprite fields, full
  modifier/child pointers, light state, and the briefing class dispatch.
  A stock hosted map loaded 38 lights and rendered the ColorLight update
  through the client lighting grid with 51 affected cells.

### Wall attachment and polygon navigation

- The wall attachment at GAME.EXE `00410390` now uses native lookup, creation,
  polygon containment, and nearest-edge services. The wall and polygon entry
  points preserve their native-width pointers, PE32 coordinate words, and
  the carried background polygon index.
- The segment and point query buffers have fixed four- and two-DWORD shapes.
  The stable vertex table and x87-compatible projection keep their C-facing
  addresses and rounding. Linked, observer, pinned Go-pointer, polygon
  remapping, and stock monster polygon tests exercise the affected paths.
- Two stock secret walls opened on contact, allowed two-way movement in the
  server and client simulations, and played exactly one opening sound each.

### Creature acquisition and monitoring packets

- GAME.EXE `004D91A0` sends a five-byte `6C` record, sets the type WORD's high
  bit under game flag `0x08000000`, and then calls the total-health reporter.
  The Go and C entry points share the same encoder. The second packet rereads
  live health, and its result is returned even when the first send failed.
- The native tests cover the complete recipient argument, health replacement
  during the first send, no-health behavior, and monitor/unmonitor opcodes.
  Ordinary Quest summons, Charm, and Pixie Swarm survived through the active
  stage and were removed from world, owner, and draw lists on stage transition.

### Native spell service bindings

- Lesser Heal at GAME.EXE `0052DD50` calls the mana-cost, signed x87 conversion,
  and spell-audio entries at `004249A0`, `00419A70`, and `00424800`.
  The Go spell runtime calls those implementations directly. The original C
  entry points still exercise the same fixed-width argument conversions.
- Telekinesis applies its buff directly with the same DWORD, short and byte
  fields. Cleansing Flame keeps the registered update identity in C builds
  and uses a distinct Go identity in Go-only builds. Fumble inventory drops,
  inversion owner changes, directional classification, and glyph detonation
  use the engine's existing typed services.
- Native ABI, original C, and runtime composition tests passed with strict Go
  pointer checking. Stock Telekinesis moved the hand at levels one through
  five and on NPC casts, then removed its object and buff. Cleansing Flame
  created 48 flames in each of seven stock cases and verified final cleanup.

### Session clock and sudden-death services

- The settings routines `0040A740` and `0040A770` traverse teams, players,
  and player units through native records. The unit-class gate and nil
  results keep their original placement.
- Sudden death reads the same two balance keys as GAME.EXE `0040A970`,
  preserves the binary64 values used by the timing logic, and clears
  status and game flags through the existing Go services.
- The reliable timer status packet retains the original 13-byte `D3`
  layout at `004D8F50`: status, remaining time, and frame. Default, pinned
  and observer tests passed under strict pointer checks. The stock
  dedicated server completed startup, three map transitions, and quit.

### Localized title and case-fold services

- The weapon and armor title lookups use the native UTF-16 comparator.
  GAME.EXE `00415960` compares the displayed title then returns the DWORD
  from its 12-byte row. The C entry keeps the host C locale's fold, and
  Go-only builds fold ASCII using the default C locale rules.
- The string manager call keeps the original source path and returns the
  same interned UTF-16 pointer for identical strings. Title and string ABI
  fixtures passed at native addresses. Stock equipment rendering verified
  one weapon layer and three armor layers with their modifier colors.

### World, player and armor service bindings

- World player services traverse native players, create and attach door
  walls, publish minimap markers, and send the original lesson words
  directly through the Go server. The C entry points retain their
  fixed-width fields and continue to share the encoder and storage.
- The armor value routine at GAME.EXE `00415C00` uses the live armor
  definition and first defend effect. Stock scalar and predicate identities
  dispatch to Go. The C fixture verifies the separately retained foreign
  callback receives the full modifier and item addresses.
- Strict world, armor, and player status tests passed. Two stock equip
  and dequip cycles produced matching server, cached and client armor
  values at every checkpoint.

### Map scripts, object transfer and journal state

- The read-only script initializer at GAME.EXE `004F5540` passes the
  active cryptfile handle to the same map script scanner. The Go handle,
  read admission, script flag check, and callback store preserve their
  order. The C entry resolves the same file owner.
- Generator type lookup keeps the initialization before the nil unit gate
  at `0051A509`. Monster references resolve directly against native
  object and waypoint owners. Script handler and object transfer fixtures
  exercised native pointers, field order, and exact wire bytes.
- The host journal recomputes its height from the Go journal list and
  renderer. C entry points still call the same implementation. Player
  journal add, mutation, and network tests passed with strict checking.

### Experience messages and spellbook pause state

- The native line-message producer keeps the `004D9EB0` load order:
  it caches update data before formatting and resolves the player index
  afterward. The packet keeps the wrapped length byte, zero terminator,
  and the original narrow and UTF-16 encoding choices.
- Experience award and solo kill feedback use the same Go number formatter.
  Pause effects read the spellbook's Go-owned numeric record. The retained
  C record view has compile-time size and reward-field offset checks.
- Strict line-message, spellbook, pause, and experience tests passed.
  A stock Conjurer opened the book and verified four spell defaults
  through the actual client input sequence.

### Startup and pause focus dispatch

- The two startup callbacks keep the identities published by GAME.EXE
  `00413920`, their fixed-width arguments, and their `Pause` labels.
  Registered stock callbacks dispatch in Go. C fixtures can also invoke
  the retained ABI addresses directly.
- Focus records keep the C layout and reload the live array after a
  callback can append a record. The startup fixture uses the production
  release entry for Go-owned records and restores the saved focus state.
- Startup, pause, focus reentry, and GUI input capture tests passed
  under strict pointer checking. The stock Conjurer book and Warrior
  campaign startup scenarios completed using the resulting binary.

### Monster death ABI diagnostics

- The Golem, Polyp, Skeleton, Skull, special-death and Troll controls
  invoke the real C entry only when that ABI is compiled in. Go-only
  builds report unavailable C transport explicitly. The regular death
  handlers still use the existing native world services.
- The Go player-word observer reads the generator credit, quest
  status, extra lives, and frame through native fields. The C build
  keeps the independent ABI observer for the same four fields.
- The six actual C production diagnostic tests passed with strict
  pointer checks.

### Inventory reports and objective drop services

- Pickup reports use typed objects, inventory modifiers, and health.
  The modifiable pickup packet keeps four byte indices and the
  `0xff` missing-slot marker. The health record is read after
  the pickup send. C callers retain the original signed sender result
  and native-width return for skipped health reports.
- Crown membership, trap tile admission, scavenger limits, reward
  construction, and flag buff removal call their native services.
  The original C entry points still share those implementations.
- Strict ABI and inventory tests passed. Stock objective modes and the
  armor pickup/drop scenario completed using the actual host and client.

### Important packet queue and mana updates

- The Go queue owns its packet records, heads, allocator and capacity.
  The C entries for creation, replacement, acknowledgement, flush, and
  rate adjustment retain the original signatures and packed state.
- The packet payload begins at byte 251 and the size at 401. The three
  pointer words begin at 404 on PE32 and at 416 on 64-bit targets. The
  Go layouts were checked for seven supported OS and architecture pairs.
- Original queue contract tests covered player masks, retry counters,
  sequence wrap, buffer capacity and replacement order. After the
  transition to the Go queue, stock Quest key reporting passed 16
  checkpoints and resource restoration passed 30 scenarios.

### Player respawn and owned creature cleanup

- The Go respawn path uses native player settings, the original
  direction octant and corpse part offsets, and typed wall and crown
  services. The C return stays a signed 16-bit value.
- Player death keeps the specialized Wizard glyph and Conjurer pet
  cleanup, caching the next owner link before deleting the current
  unit. The native contract and ABI tests passed. The stock Quest
  death scenario completed its respawn and game-over paths.

### Unit damage and monster death services

- Damage clearing dispatches the harpoon break, solo reward, and
  monster death paths directly in Go. Shadow removal retains the live
  object links and clears the same object flags and fields.
- The existing monster-death and damage-clear contracts passed for
  the harpoon, zero-health, deletion, observer, and quest reward
  cases. Both public C entries still call the same implementations.

### Elemental protection and shield services

- All six modifier engage/disengage pairs use Go implementations.
  The C ABI keeps the stock callback identities, and Go-only builds
  register distinct identities for the same effects. The refcount-like
  inventory check keeps an effect active while equipment still supplies
  it. The fire nil-item and regeneration non-player gates remain.
- Speed reports keep their binary32 rounding and non-sequenced reliable
  packet before the sound. Fire, electricity, poison, and shield damage
  use the existing typed protection and damage paths.
- Strict modifier, elemental, poison and shield tests passed. Stock
  poison was applied and then cleared through an antidote, the spell,
  and the mushroom, with the expected item consumption and confusion.

### Competitive score and player statistics

The score, Elimination death, and King of the Realm death entries use the
typed player, inventory, and crown services. The linked C entry points keep the
original signatures. Player tracking and bulk statistics share the Go record
builder and envelope encoder. The WOL endpoint retains the fixed-width IPv4
word, original byte order, and configured service search semantics.

Go 1.27.4 tests with `cgocheck2` and `checkptr=2` passed the linked score and
Elimination/KOTR death entries, foreign tracking records, native bulk report,
WOL address and list readers, packet RLE, and clock-driven scramble. The stock
KOTR map accepted the original crown through collision, preserved it on a
rejected inventory drop, then cleared its owner and restored the minimap marker
when the player entered observer mode through the escape-menu button.

### Stock damage callback identities and raw predicates

The raw damage selectors now load object words and native-width pointers in
Go. Default, PoisonProtect, FlameProtect, ElectricityProtect, and
CompositeProtect retain their independent registry identities. Skeleton
fallback sound services and Zombie type lookup use the same original selector
results. Linked C entries retain their signatures and registered addresses.

Go 1.27.4 tests with `cgocheck2` and `checkptr=2` passed native layout, pinned
graphs, frozen/original certificates, the default Skeleton fallback, and the
registered raw damage callbacks. The stock Shield scenario verified health
150 to 148 and Shield durability 20 to 18. The stock Harpoon scenario attached
to two NPC fixtures, reduced each target from 2000 to 1999 health, rejected a
repeat during cooldown, and reported readiness after cooldown.

### Equipment damage modifiers

The gameplay equipment modifier passes use typed Go registries for DrainMana,
Vampirism, Poison, Panic, and Sympathy. Resource and point-effect services
use the native game data and packet writer. The linked C entry points retain
their callback identities and the original 32-bit foreign callback adapter.

Go 1.27.4 tests with `cgocheck2` and `checkptr=2` passed the linked pre-damage
and late-defend entries, resource ordering, and original raw effect traces.
The stock poison scenario applied poison damage, then cleared its status and
HUD through an antidote, a spell, and a mushroom. Equipping and removing a
FireProtect1 sword changed the live protection mask from 0 to 1 and back to 0.

### Equipment network reports

Equipment appearance, charge, equip, and dequip reports now build their wire
records directly in Go. The record builders retain opcode selection, holder
and item code width, modifier index bytes, and the reliable sequence behavior.
The C exports preserve the original arguments and result widths.

Go 1.27.4 strict pointer tests passed. The stock armor scenario verified eight
equip, dequip, and stable reports across two cycles, including exact agreement
between server armor bits, cached bits, and the client value. The equipped
appearance scenario verified one sword layer and three armor layers using
their original modifier materials and actual rendered pixels.

### Equipment selection and inventory detach

Player and NPC equip/dequip, automatic quiver and shield changes, and
inventory detachment now call typed Go services. The linked C entries retain
their arguments and return values. Equip masks, native item owners, callback
ordering, and inventory packets keep the original widths and order. The
original double at GAME.EXE 00583978 is `000000000000f03f`, the 1.0 armor cap.

Go 1.27.4 with `cgocheck2` and `checkptr=2` passed the linked NPC weapon and
armor entries, the original armor recalculation, inventory put/detach traces,
and player equip/dequip dispatch. The stock hosted armor and weapon scenarios
verified pickup and mouse-driven drop in server and client inventories. The
FireProtect1 sword scenario verified equip and removal through live input.

### Equipment durability damage

Weapon and armor durability use the same Go damage, scalar-modifier, and
health-report services. The five stock defend slots resolve through their
registered identities. The C entry points keep their original argument
types, and only the existing 32-bit C path accepts foreign callback pointers.

Go 1.27.4 with `cgocheck2` and `checkptr=2` passed the linked durability
entry, original startup precision fixtures, x87 rounding, carry accumulation,
and health-band refresh decisions. The stock spider/shield and Fireball
scenarios passed through the live server and client damage paths.

### Team descriptor packets

The team roster and broadcast entries use the same Go header encoder and
copy the original UTF-16 code units from the team owner. The 18-byte prefix
retains the full team word, signed lessons bits, status, and mode bytes.
The mode callback still runs after those reads and before the name scan.

Go 1.27.4 with `cgocheck2` and `checkptr=2` passed the linked roster entry
and the eight retained native-C packet cases, including callback mutations,
packet allocation, and release. The stock FlagBall scenario created both
teams and joined the host through the normal network request.

### Invalid list insertion without cgo

The intrusive list insertion still terminates the process on a nil head or
item. The linked export keeps the CRT abort and its ABI. The Go-only Unix
build delivers SIGABRT to its own process. The Go-only Windows build exits
with status 3, the default Windows CRT abort exit code.

Go 1.27.4 ran the Go-only abort child on macOS and cross-compiled the child
test for Windows amd64. The existing linked CRT control and invalid-list
cases also passed with `cgocheck2` and `checkptr=2`.

### Centered message storage and formatting

Centered messages now write the same three-slot UTF-16 ring from Go, with
the original modulo, expiry tick, suppression byte, and bounded formatting.
The linked C export and C item-state access expose the same native owner.
The native build checks the item record size and centered-index offset.

Go 1.27.4 strict pointer tests passed the original clear and draw cases and
the actual client score and match-winner packet dispatchers. The hosted
FlagBall player join ran through the centered-text path. The standalone
Quest title declaration fixture passed at O0 and O2. Its sanitizer subprocesses
hit the existing 10-second limits on both the prior branch and this port.

### Team membership and FlagBall services

Team creation, removal, change, and automatic assignment now use Go team
and object pointers, player indexing, UI handlers, and the important-packet
queue. Team-change entries preserve their integer and UTF-16 wire fields,
mask invalidation order, and linked C signatures. FlagBall collision and
player damage use the same team services.

Go 1.27.4 strict pointer tests passed membership owner and packet fixtures,
assignment and create-at ordering, the eight team descriptor cases, and the
FlagBall collision and damage contracts. The stock hosted scenario joined
the host to a team and verified two Charge hits with health 2000 to 1850 and
ball ownership cleared. The hosted chat scenario verified four input paths,
including Unicode composition. The legacy package compiles with
`CGO_ENABLED=0` and the dedicated server tag.

### Fixed-width engine scalar access

Go consumers use shared engine and client scalar accessors. Signed and
unsigned DWORDs and QWORDs keep their widths, and the cgo type aliases keep
the existing linked callers attached to the same storage. Addressable
configuration entries still return their original typed pointers.

Go 1.27.4 strict pointer tests passed the linked settings-scalar fixtures,
client UI signed values, addressable-word layout, and display palette.
The hosted FlagBall and chat scenarios also ran with these scalar services.

### Audio records and file handles

The AIL sample, source, device, and context records and the audio-bank
services are available to Go builds. Linked file operations and Go callers
use the same opaque native handle registry. Sound-set files still load
through the original Go reader with their encrypted key and packed DWORDs.

Go 1.27.4 strict pointer tests passed the audio layouts, bank file/index
lookup, and original sound-set parsers. The stock audio scenario opened
Audio.idx and Audio.bag and matched 1,780 bank records and 1,004 definitions.

### Native file search

The ANSI find-data structure uses the original fixed-width file times,
attributes, file size halves, and filename fields. Go enumerates the
Unix asset patterns in sorted order, excludes implicit dot entries per path
component, and retains each independent native-width search cursor. Windows
uses the original platform FindFirstFileA and FindNextFileA calls.

Go 1.27.4 strict tests passed the linked Unix entries, separate cursors,
64-bit file length, legacy player save counts, filename ordering, pattern
negation, and explicit dot components. The pattern test also ran with
`CGO_ENABLED=0`. The dedicated legacy package cross-compiled these layouts
on seven OS and architecture combinations.

### Audio source and context lifecycle

Native audio voice, AIL sample, device, and context operations now execute
their existing buffering, refill, restart, mix, and retirement logic in Go.
The four stock internal callback identities dispatch directly, and the
linked exports keep their original addresses and argument conversion.
The Go audio pointer owner backs the same relocated global references.

Go 1.27.4 strict tests passed the linked source producers, context lifecycle,
callback layouts, and original CPU reference. The stock hosted scenarios
verified event buffers for attacks, hits, walking, running, and ambient
sound. The dedicated scenario passed startup, three map transitions,
and normal exit.

### Server and gameplay callback declarations

The outer engine installs the same 121 server and gameplay callbacks in
either Go build mode. Their types and initialization assignments are shared
with the linked exports.

The dedicated legacy package builds with `CGO_ENABLED=0`. Go 1.27.4 with
`cgocheck2` and `checkptr=2` passed the selected gameplay, startup, and audio
entries. The stock dedicated process started, changed maps three times,
and exited normally.

### Client callback declarations

The outer engine installs its 107 client, input, draw, and video callbacks
through Go-visible declarations. The linked C entry points use the same
function variables and retain their signatures.

Go 1.27.4 strict pointer tests passed the selected startup and audio entries.
The stock hosted client passed gameplay audio, ambient audio, and the
ColorLight scenario with the moved engine bindings.

### Audio controls and focus registration

Audio enable flags, configuration ownership, music and dialog construction,
and input/audio focus handlers are shared by the Go build modes. The original
briefing storage layout and linked focus callback identities are preserved.
The Go-only path installs the same focus handlers through the native registry.

Go 1.27.4 strict tests passed the linked audio methods, briefing and audio
configuration entries, focus reentry, and startup/pause callbacks. The
dedicated legacy package cross-compiled with cgo disabled on seven targets.

### OpenAL platform calls without cgo

The local OpenAL module binds the OpenAL 1.1 API with Go function signatures
and loads the platform driver at runtime. ALC handles stay native-width.
Float queries use their vector counterparts so they read results from memory
on Windows x86 as well as the other targets. Device pause and resume still use
the supported ALC_SOFT_pause_device functions. The engine uses purego v0.11.3
for this platform ABI boundary.

Go 1.27.4 with cgo disabled cross-compiled the binding and smoke test for
Darwin amd64/arm64, Linux 386/amd64/arm64, and Windows 386/amd64. On macOS the
driver smoke passed with or without cgo and with `checkptr=2`. The Go-only
AIL suite passed real OpenAL buffer, pause, seek, and release checks. The
stock bank test played all 1,780 samples with OpenAL Soft's null output.
All 44,663 submitted buffers were processed. The stock WWLOGO.VQA lifecycle
and drain tests also passed with cgo disabled.

### OpenGL platform calls without cgo

The seat renderer loads its OpenGL 3.3 entry points in Go for the current
platform context. Texture upload, packed pixel conversion, shader compilation,
viewport, and buffer lifetimes use the original OpenGL types and values.
The port retains Linux GLX, macOS OpenGL, and Windows WGL symbol lookup.

Go 1.27.4 with `checkptr=2` passed all 36 packed-image upload and pixel-store
cases in a real macOS OpenGL context. The renderer also presented a frame
through an SDL2 OpenGL window in a Go-only binary. The desktop smoke
program cross-compiled with cgo disabled on seven OS/architecture targets.

### SDL2 window and event calls without cgo

The desktop seat calls the platform SDL2 library from Go. The event queue
uses the original 56-byte aligned union and fixed-width layouts for window,
keyboard, mouse, text, and controller events. SDL and OpenGL remain on the
process main thread, matching the earlier binding. The window owner sets
the macOS core and forward-compatible profile before creating the context.

Go 1.27.4 strict tests passed the original linked SDL keyboard and resize
fixtures and the context ownership tests. The Go-only desktop smoke test
created a 320 by 240 logical window with a 640 by 480 drawable, presented an
RGB5551 frame, pumped events, and closed. The Go-only Nox movie player also
played the stock WWLOGO.VQA twice and exited normally. Desktop smoke programs
compiled with cgo disabled for all seven targets checked.

### Go entry points for server settings

Server boot, the game loop, configuration, map selection, and player updates now call the common 409470 settings owner directly. The 18 entry points preserve signed scalar widths, the title and password's UTF-16 storage, dirty tracking, setter return values, and network-mode reset ordering. The C ABI continues to expose the same live fields.

Go 1.27.4 verification covered the linked C reference for 21 settings operations, neighboring bytes, callback reentry, and plain and encrypted settings. The dedicated stock-data run started on `so_beach`, changed to `estate`, `trilevel`, and `estate`, advanced game ticks at every step, and quit with status 0.

### Go map list and cycle services

The map list, its sentinel, and the map-cycle loader now use the shared Go owner. The C wrappers retain the linked-list ABI and original data-load return behavior. The Go reader preserves the unvalidated first map, subsequent per-mode validation, signed map flags, and the ordering of duplicate names and cycle aliases.

The strict ABI and map-cycle tests covered sentinel and node pointers, bounded map names, the unvalidated first line, and mode-specific rejections. The dedicated stock-data run confirmed three transitions with exactly one load per transition and quit status 0.

### Go startup services and remote console grants

Startup and shutdown call the existing Go owners directly for equipment title tables, world tile allocation, x87 trigonometry, startup pause, focus and dialog state, and audio cleanup. Remote console authorization uses a shared typed grant list and an allocated four-byte token. Its exported C revoke function returns the same released allocation address as a status token. Clearing, duplicate grants, and reused player slots retain their original behavior.

The Go 1.27.4 strict tests exercised linked startup and title fixtures, title observers, remote grant lifetimes, and remote command authorization. The stock dedicated server advanced game ticks through startup and three map transitions before quitting with status 0.

### Literal localized team messages

The two localized team status messages use the console printer's literal text method. Go 1.27.4 vet checks the variadic formatting method after the vendored client library toolchain update. The selected legacy and server tests ran with vet enabled.

### Go object-use handlers and wand parsers

Fourteen stock use handlers now register their typed Go callbacks in both build modes. The C ABI retains the existing function addresses and signed return values. Go-only builds use distinct handler identities to dispatch through the same registry. Reading signs and warp gates, spell and ability rewards, and field guides use the same server services as their C entries.

WandUse and WandCastUse share the parser for byte charges, projectile and spell names, and original x87 cooldowns. The C wrappers still terminate tokens in the caller's buffer. Both paths commit fields in the same order when later tokens are absent. Strict native tests covered these partial writes, exact stock InfinitePainWand timing, callback addresses, and native-width objects. The stock gameplay runs completed antidote, spell, and mushroom cures and repaired a stock LesserFireballWand through the merchant interface, comparing server and client charges and gold.

### Go inventory pickup dispatch

The 16 stock pickup handlers share a Go registry in both build modes. C callers retain their original handler addresses, two signed scalar arguments, and 32-bit result. The armor and weapon pickup paths use typed class checks, owner fields, balance values, setting masks, and charge reports. They preserve the original x87 Force of Nature Staff limit and the armor type cache.

Strict linked tests covered the exported pickup functions, inventory placement and equipment callbacks. A `CGO_ENABLED=0` probe called the default pickup and verified all 16 distinct registry entries. The stock-data client scenarios acquired the Great Sword and Leather Armor by mouse input and verified server and client inventory counts and ownership.

### Go status icons and options animation storage

Chat and observer icons use typed windows, a Go-owned display record, and registered Go draw routines. The C records retain their size, image slot offset, and callback addresses. Icon loading, visibility return values, cleanup, localized tooltips, and signed drawing coordinates retain the existing behavior. Options callers use the same typed animation reference at startup and teardown.

Strict options display and client chat tests and the stock main-menu options lifecycle run passed. The stock run completed two open and close cycles and verified the current window and animation. The existing isolated options dialog busy-counter test reproduced the same 0 versus 2 failure on the preceding overlay, before the status icon changes.

### Go world object entry points

Thirty-two gameplay entry points now reach the shared Go implementations for object lookup and lifetime, damage and health, player setup and action gates, pickup strength, poison, and timed buffs. This preserves the existing signatures and ABI adapters while making the Go entries available with cgo disabled.

Strict linked tests compared object activation, drop dispatch, player respawn items, and unit damage clearing. The stock scenarios reached melee equipment pickup, armor pickup, and the three levels of player fireball damage against real map units.

### Go immediate spell entry points

Eighteen immediate spell entries are available without cgo. They use the established server implementations with their original argument ordering and return types. The C ABI continues to call the same implementations.

The strict server spell tests passed. The stock fireball scenario drove projectile casts from NPC and player units and observed the tagged hit and health changes, including a level-three Titan Fireball that changed NPC health from 2,000 to 1,873.

### Go monster definitions and callback identities

The monster.bin reader, definition store, direct loader and lookup, and 26 strike and death identities are available in Go-only builds. The parser preserves the rule for NUL padding, solo and arena sections, and definitions' native-width pointers. The three callback tables keep the same names, nil entries, and original C addresses. Dying, dead, and zombie dependencies use the same typed Go services.

Strict native tests covered monster.bin reference records, strike and death classification, original die callbacks, and linked production death effects. The stock client exercised all four Skeleton death entries, produced 52 visible bones, and verified the expected sound events.

### Go audio device callback dispatch

Thirteen audio class and channel callbacks now dispatch directly to Go through the same identity table used at startup. The existing C entry addresses remain available for ABI consumers. Device and context construction preserve their signed result, and teardown preserves the callback order and voice cleanup. The reserved resume entry keeps its existing abort behavior.

Go 1.27.4 strict native audio context, source, producer, and effects tests passed. The stock ambient sound scenario used OpenAL and exercised playback, stop, and cleanup.

### Go class and shell configuration entries

Twelve configuration callbacks use the Go string, enum, and numeric readers in both build modes. The entries keep the original byte delimiters, in-place token changes, signed decimal wrap, 128-byte gated copy, and the native-width enum table with adjacent DWORD values. The ABI continues to expose the original callback addresses and results.

The linked configuration tests compared output bytes and canaries with the retained C reference, including the native pointer sidecars and the unknown-value path.

### Go server options filter callbacks

The server options GUI stores its 11 window pointers in a typed Go record with the existing native layout. Object and spell filter updates keep the selection indices, checkbox visibility, signed equipment masks, and live spell names. Both C callbacks and Go startup use the same handler identities.

Strict native-layout, filter, and mask tests passed. On stock data, the advanced server options window advanced the frame counter and verified checkbox, radio, and numeric-entry callbacks.

### Go drawable update callback identities

The 28 drawable update procedures use build-specific addresses for the same typed Go client dispatch. The legacy C ABI keeps the public function addresses. Go-only builds preserve distinct identities for the primary and secondary effects, including all five fireball powers and both cloud thresholds.

The strict linked tests covered drawable update arguments, native pointer widths, and the stock client update and draw dispatch. The stock Skeleton scenario rendered 52 spawned bones through the client after the new tables were installed.

### Go player metadata and music save sections

The player save metadata and music sections now call Go services directly. The metadata retains its time record, local map name, signed level byte, Quest flags, and versioned lengths. The music section preserves field order, online-mode gates, frame bounds, and the current-track restore sequence. The C ABI continues to use the same save record and return values.

Strict save wire and native entry tests passed. The stock manual-save scenario wrote, refused overwrite, overwrote, and reloaded the save slot. A fresh process restored the exact stats and inventory and accepted movement. The existing golden-image check produced the same differing pixel checksum on the preceding build and this build. The state run preserved captures and all gameplay assertions while omitting the golden hashes in a temporary scenario copy.

### Go quickbar save sections and window storage

Quickbar save records share their implementation across the Go and C entries. The typed quickbar storage keeps the original native offsets, five main rows, three trap rows, partial read behavior, spell and ability names, and selection callbacks. The Go save path updates the same window registry, sound, and unit-order state.

Strict quickbar, native ABI, and saved-player tests passed. The stock manual-save flow completed live and fresh-process reloads, preserved the character and four equipped items, and accepted movement after loading.

### Go data relocation and startup

The common initializer installs the shared modifier, audio, configuration, object, and platform callback identities. All six pointer-cell owner links are preserved. Music, dialog, and audio global initialization follow the original order.

An executable Go-only probe resolved all 94 callback relocations and the three audio and module owners. The strict native fixtures and stock-data client passed the audio, monster, server-options, and save-state checks described above. The standalone legacy package builds with cgo disabled using Go 1.27.4.

### Go object creation and initialization registration

Eight object creation handlers and sixteen initialization entries register in both build modes. Monster and Shopkeeper initialization share the same identity and preserve their distinct data sizes. Gold and the rest of the C entries retain their addresses, pointer arguments, and return contracts. Monster generator initialization reads the live Quest group directly.

Strict ABI tests covered armor, weapons, monster and player initialization, and the original native record sizes. The stock gameplay runs created and used native chests, crates, barrels, polyps, boulders, and monster generators.

### Go Quest warp gate and inventory loss

The Quest countdown, warp gates, player reset, and death penalties call the established Go services directly. Their original flags, signed timer type, cached item IDs, and loss ordering remain visible through the C ABI. Gem, armor, and weapon loss preserve the original object references and gold callbacks.

The strict linked tests compared the penalty and loss routines with the native inputs and state sequence. The stock Quest gameplay run exercised two player deaths through a real monster, consumed extra lives, and verified the resulting player state.

### Go item names and equipment destruction

Equipment destruction uses typed item names, modifier descriptions, original UTF-16 formatting, line messages, positional sound, and delayed deletion. Item-name storage preserves the shared buffer and original forward copying and concatenation. The armor plural logic and generic sound argument keep their existing ABI and byte behavior.

The strict tests covered item-name composition and failure boundaries, the equipment destruction message and deletion order, and the linked variadic line-message ABI.

### Go object death dispatch

Fourteen object death handlers and the create and spawn data parser use their typed Go services in both build modes. The C entry addresses and native-width handler data are preserved. The existing trade-session adapter continues to handle the foreign 32-bit pool while Go-owned sessions use the server allocator.

Strict linked tests covered stock-style object death, player packets, Quest loss, and the native trade ownership check. Stock gameplay reproduced chest and barrel releases, polyp cloud, marker and boulder effects, and the monster-generator death. Player death passed in both the hosted match and Quest scenarios.

### Go object update registration and runtimes

The stock object update table registers 53 names and 54 distinct callback
identities including the alternate MonsterIdle entry. The cgo ABI uses the
original addresses. The Go-only table assigns one stable address to each
distinct entry and dispatches to the same typed runtime. The port also moves
the door queue, elevator and trigger services, parser bindings, NPC armor
setup, and projectile and generator update adapters into Go-only files.

The original Nox door and projectile paths retain x87 rounding, signed
decimal parsing, the host C long width, and the distinction between consumed
input and successful numeric conversion. Go 1.27.4 strict pointer tests in
legacy and server passed, including native object records and decimal prefix
and overflow cases. Stock headless play verified the switch and secret-wall
lifecycle, and the Polyp projectile's natural launch, collision, client and
server HP, poison ticks, and client drawable.

### Go collision record parsers

Six typed parsers now load collision records in both builds. The C
entry points keep their original signatures, signed storage widths, and
in-place token splitting. Go object loading keeps the same partial stores
and error results, including the invalid SparkExplosion record's
address-derived byte. Native records and boundary inputs passed under Go
1.27.4 with cgo pointer checking and checkptr enabled.

### Go collision registry and gameplay services

The Go dispatcher registers 53 stock collision names with 52 identities.
Elevator uses the default callback identity. The cgo build retains the
original addresses, while the Go-only build dispatches the same typed
services for objects, walls, projectiles, teams, entrances, and pickups.
The transferred quest and team services preserve the packet sizes and
original callback arguments.

Go 1.27.4 passed the strict native collision and server tests and built
legacy with cgo disabled in both modes. Original data scenarios passed 21
trap/projectile and target combinations, two harpoon NPC damage checks,
and repeated FlagBall charge damage, drop, cooldown, and screen assertions.

### Go object damage and guard dispatch

The object loader now registers 11 damage routines and two damage sound
identities in both builds. The native ABI uses the original entry addresses.
Both builds use typed object arguments and signed damage and type words.
The player guard keeps its 32-bit fallback, shield selection, armor
coefficient reads, and item wear order. The generator continues to use the
active server and its script callback.

The strict Go 1.27.4 damage, armor, and defend tests passed in legacy and
server. The original-entry initial-memory comparison covered 1,038 cases
and 158,814 reads on each side through the C worker and Go adapter.
Stock play verified shield and player HP loss, armor report cache and
client values through two equip/dequip cycles, and the two powder barrel
explosions against player, monster, and NPC targets.

### Go object transfer registration

The 28 stock map and save transfer names resolve to shared Go entries.
The cgo table retains the native entry addresses and the optional context
argument. The Go registry invokes the live entry hooks, including the
elevator shaft, mover, and glyph context paths. Monster and NPC transfer
preserves the serialized versions, action frame widths, buffs, and the
order of inventory, equipment, and deferred reference restoration.

Go 1.27.4 passed the native transfer and monster action suites with strict
pointer checking. Stock play completed an elevator round trip and restored
a saved campaign character's exact stats, equipment and modifiers in the
same process and in a fresh process. The save scenario used the established
state checks and captures with the previously diagnosed frame hashes omitted.

### Go map metadata, group, ambient, and object table records

The map loader now reaches these record codecs in Go-only builds. MapInfo
keeps its version-specific defaults, GroupData retains the active versus
staged group routes, AmbientData keeps the three DWORDs and client lighting
update, and ObjectTOC retains host/client type resolution. The shared region
utilities keep the signed coordinate bounds and native wall offsets.

The Go 1.27.4 metadata, group, and transfer suites passed with strict
pointer checks. Stock campaign loads, a save and fresh-process restore,
and a Quest stage transition exercised the codecs through normal map loading.

### Go map staging lists and waypoint transfer

The archive staging owner now uses typed object, wall, and waypoint links.
The C bridge checks the native sizes and pointer slot offsets on each cgo
target. Object staging updates both the temporary and object link sets.
Waypoint staging keeps the original coordinate spill order, native-width
links, versioned connections, and payload cleanup order.

Go 1.27.4 strict map list, object placement, and waypoint fixtures passed.
Stock Quest moved into the next stage through the loaded exit, and the
campaign elevator reached its upper and lower stops with the player aboard.

### Go map polygon codec and lookup

Polygon loading and writing now use typed vertex and script sidecars in
both builds. The port keeps the fixed record offsets, vertex remaps, angle
iteration, audio zone, legacy rounding, and Quest polygon count. Native
C callers continue to receive the same record addresses and signed results.

Go 1.27.4 strict tests passed for polygon allocation, nearest-angle lookup,
and original monster polygon entry and exit. Stock maps loaded Polygons
through the client and server on both sides of a Quest stage transition.

### Go wall map and tagged wall codecs

Dense and sparse wall codecs now use the live Go wall grid and MapGen
staging list. The version gates retain separate byte transfers for original
CRC ordering. Window, destructible, and secret walls retain signed region
offsets, node attachment order, and audio-zone lookup.

Go 1.27.4 passed the strict version 1, 2, 5, 6, and 7 wall tests, including
region transforms and tagged wall order. Original Quest data loaded
WallMap and its tagged sections during initial connection and transition.

### Go floor map and staged floor records

The dense V3 and sparse V4 readers and writers use the shared floor grid
and native-width subtile links. The port keeps the stream field widths,
signed variation, adjacent flag bytes, and mode-specific pool allocation.
The C bridge checks tile and list sizes and the pointer field offsets.

Go 1.27.4 strict tests passed for native map floor records, sparse wire
output, region transforms, allocation, and staged record cleanup. The
stock Quest transition loaded FloorMap on both sides. The unrelated
FloorBrushFillPointsOriginalR305 sanitized child received SIGKILL in
both the previous and current overlays. Its optimized variant passed.

### Go thing.bin section parsers

The loader now reaches the ten shared section parsers through a typed
MemFile. Native entry adapters keep the buffer and return ABI. The cursor
keeps alignment, signed counts, completed stores on short input, and the
live cursor used by the audio record parser. The AVNT paths retain the
audio mutex and the original entry results.

Go 1.27.4 strict tests passed preserved C records, RGB policy, malformed
and truncated input, pinned memory, and parser bounds. A stock FlagBall
session loaded the original data and passed both charge, damage, ball drop,
and screen assertions.

### Go client floor and edge resources

Floor and edge image loading now uses native-width Go image handles in
both builds. Allocation and cleanup retain the empty-array owner, short
named-image behavior, section marker checks, and tile and edge counters.
The native tile and draw entry points use the same resource storage and
display stride calculation.

Go 1.27.4 strict floor image, cache, and draw memory tests passed. Stock
FlagBall loaded the original floor and edge resources and matched the two
ball-drop screens and the ready screen.

### Go client map display setup

Client map loading now reaches the typed lightning, sentry, effect and book
palettes, quit window colors, player color refresh, quickbar backup, and
meter visibility. The cgo entry points use the same Go functions and
native-width window slots. The shared palette retains the original byte
RGB conversion and memory addresses.

Go 1.27.4 strict palette, ray, quickbar, and window tests passed. Original
Quest data exercised map display initialization, a normal exit transition,
and drawing and player movement in the second stage.

### Go map archive state owner

The script-object transfer now writes the object count into a shared Go
archive owner. The cgo bridge keeps the original record pointer and DWORD
addresses, with compile-time checks on the aggregate and field offsets.
Archive record storage and token fields preserve their widths.

Go 1.27.4 strict archive ownership, indexing, geometry, and extraction tests
passed. Stock Quest script-object loading completed on both stages.

### Go client thing attributes and default draw

The light direction and penumbra, update name, and preview image parsers
now accept typed client objects in both builds. They keep angle bounds,
delimiters, in-place token termination, cursor advancement, and the
original preview image word. The update parser uses the 25 stock names
with the same identities as the drawable update registry. The default draw
dispatches through its Go hook and retains the original cgo entry address.

Go 1.27.4 strict native loader and drawable tests passed. A stock Fireball
scenario exercised visible projectile creation, natural NPC contact,
server and client HP reports, and removal on impact.

### Go static and animated draw records

Six DRAW parsers now load fixed, random, animated, conditional, slave,
and door records through the Go memory file. The native wrappers retain
record size and offset checks, native image pointer slots and allocation
owners. Short image IDs leave the cursor in place and short named images
still terminate at the declared name length. The memory file rejects a
cursor below its backing range before exposing bytes.

Go 1.27.4 passed the cursor regression, native door and animation tests,
and stock map loading in the FlagBall and Harpoon sessions.

### Go sprite drawing and clip restoration

The object draw pipeline handles sprite placement, lighting, player
status, ghost visibility and image callbacks in Go. It preserves signed
clip edges, the renderer's raw clip word, native object and image
addresses, and the legacy floating-point conversion.

Go 1.27.4 strict tests covered clip entry and restoration, minimap
pixels, and the original player status draw. Stock FlagBall matched the
rendered ball drop.

### Go base drawable callbacks

Static, random, animated, conditional, slave and door callbacks now use
the shared Go image and object renderers. The animated callbacks keep
frame timing and signed frame arithmetic. Quest doors retain their
direction, lock palette and image caching.

Go 1.27.4 built the legacy package with cgo disabled in both build modes.
The strict native door test and stock client sessions passed.

### Go drawable callback registry

The DRAW registry now dispatches 35 existing callback identities through
Go in both build modes. The cgo build retains the native entry addresses.
The callbacks read their hook at draw time, preserving the optional
particle, boulder, and undead fallback.

Go 1.27.4 built the legacy package in both cgo modes. Strict drawable
dispatch and default draw tests and stock client rendering passed.

### Go generator, trigger, maiden and drain-mana draws

The conditional generator draw retains its cached image record and live
overlays. Trigger drawing keeps the x87 coordinate rounding, color and
edge order. Maiden materials use the NPC palette or the first server
extent match and retain the selected update record during all six writes.
The drain-mana callback keeps its return value.

Go 1.27.4 strict tests compared the original Maiden palette and exercised
the native generator ABI, signed frames, fault prefixes and live state.

### Go equipment and objective sprites

Six equipment DRAW registrations use Go for material setup, conditional
sprites, team flags and chat text. The native wrappers preserve the
original addresses, modifier slots, signed sprite offsets and return
values.

Go 1.27.4 strict tests covered native team pointer slots, and stock
FlagBall matched the original ball-drop screens with live team state.

### Go glyph and harpoon sprites

Glyph drawing preserves its visibility check and alpha sequence. Harpoon
drawing reads the original network codes and signed altitudes, projects
each endpoint and preserves the rope colors and draw order. The native
entry addresses continue to dispatch the same Go callbacks.

Go 1.27.4 passed the stock NPC Harpoon scenario with two actual contacts
and the matching cooldown and HUD transitions.

### Go spark drawing and point effects

The eight moving-spark callbacks and BlueRainSparkDraw share the Go effect
runtime. GAME.EXE 004B69BB and 004B69C5 shift both fixed-point coordinates
as signed values before relocating the drawable. The runtime applies
the height and velocity update after relocation and reads the current
palette before each draw. The BlueRainSparkDraw replacement uses the
signed speed threshold and samples the lifetime before reading its
expiry frame. [Original comparison G445](original-differences.md)

### Go lightning and plasma drawing

Lightning, chain lightning, energy bolts, green bolts and plasma use Go
for their draw registration, endpoint decoding and rendering. The port
retains signed packed points, unsigned endpoint words, recursion and
random order, fractional spline updates and transient spark lifetimes.
Native line and spline entries continue to use the 32-bit coordinate
layout and preserve the spline callback ABI.

Go 1.27.4 verified the original forward-difference table and native ray
payloads. The stock Chain Lightning and Plasma sessions exercised spell
effects and client rendering.

### Go console settings and information commands

Sixteen console registrations dispatch directly to Go. The shared
handlers preserve argument positions, UTF-16 token termination, host
long parsing, settings widths, equipment masks and message formatting.
The same handlers serve the native command entry points.

Go 1.27.4 strict console, settings and numeric parsing tests passed.
The stock host exercised the console through F1, text entry and Enter,
including the equipment rule switches and player-limit update.

### Go server lifecycle, settings and collision queue

Server startup and shutdown now call the shared Go settings, timer,
important packet, pending-owner, player record, script cache and collision
queue routines. The native entry points retain the signed scalar results,
full object and allocator pointers, and collision read and dispatch order.

Go 1.27.4 strict settings, pending owner, script cache and collision queue
tests passed. The dedicated server started with stock data, advanced its
ticks through three map transitions, and exited with status zero.

### Go console map cycle, connection and player commands

The cycle, five connection presets, ability and level cheats, ban, and
kick commands now share Go implementations with the native entry points.
The general options refresh retains the control IDs, live labels and
response words. The Go level path preserves protection updates and
quickbar slot, tooltip, sound and flag ordering.

Go 1.27.4 strict console, access-list, level and quickbar tests passed.
The stock console verified both cycle changes and the LAN preset.

### Go match and world tick entry points

Match limit processing and victory reports now use the typed server
runtime. The winner ABI retains the native pointer return for a
non-player and the mode-specific packet codes. Quest health scaling,
hazard type initialization and secret wall updates keep their original
frame gates, live cells, update order and collision wake behavior.

Go 1.27.4 strict match, quest scaling, secret wall and client packet tests
passed. The stock dedicated server advanced ticks in chat and arena
mode through three map changes.

### Go map validation, rule parsing and teardown

Map CRC validation and rule parsing now run through Go file services,
preserving mode tokens, byte widening, user-rule precedence and command
order. Map teardown clears live waypoint, polygon, secret-wall, object
and floor state. Floor layers release their native subtile links in the
original column-first order.

Go 1.27.4 strict rule, map validation and named allocation tests passed.
The dedicated server loaded three stock maps, revisited one and quit
normally.

### Go respawn scheduler and server message of the day

The host respawn scheduler, team balancing, reconnect reset and startup
MOTD use Go entry points. The MOTD owner retains byte length including
the final NUL, native allocation and the signed release result. The
scheduler retains the captured respawn record and its native modifier
pointers.

Go 1.27.4 strict native MOTD, respawn and team entry tests passed.

### Go vote records and server dispatch

Voting uses a typed allocator, full-width player, team and list links,
the original vote counts and masks, and the named arena and Quest
dispatch paths. Native exports retain their signatures and assert the
record size and link offsets against the C layout.

Go 1.27.4 strict tests compared vote packets, masks, and allocator and
list lifetime with the retained native reference.

### Go collision geometry dispatch and velocity step

Velocity integration reaches the Go collision preparation, geometry and
wake routines. The dispatch retains class and callback identity checks,
door and elevator branch order, secret-wall transitions and the native
collision normal pointer. The native velocity entry retains the raw
single-precision input bits.

Go 1.27.4 strict collision and velocity tests passed against the original
references. The stock player completed the linked elevator round trip and
the FlagBall charges retained damage, drops and the expected screens.

### Go team assignment and quest observer recovery

The map team entry points now choose and initialize teams in Go, assign
and toggle flags, and recover Quest observers. Raw UTF-16 team names,
existing team slots, and the first nearest or least populated choices
retain their legacy behavior. The dedicated team command uses the same
creation path as the native entry.

Go 1.27.4 strict flag, team and observer tests passed. The stock FlagBall
scenario matched all three screens and Quest advanced to the second map.

### Go reconnect state and WOL record lookup

The retry counter and reconnect decisions now use shared Go state. The
official WOL record reads the same mode flags and writes the original
native-width pointer fields. Strict Go 1.27.4 tests cover reconnect frame
rollover, the WOL record, and the global record layout and bounded reads.

### Go CTF and FlagBall HUD

The objective summaries use the Go window, image, text, and team APIs.
Native draw entries keep their addresses and bind to the same callbacks.
The archived no-render and existing-window cases pass, and the stock
FlagBall scenario completed with all three expected images and both
charges removing 150 HP from the target.

### Go player bot creation and update

The player, observer, and bot update identities resolve to their Go
implementations. Player bot creation and update retain native update
data, spawn ownership, and the unsigned frame arithmetic for respawn.
The paired archived native and Go creation and update fixtures pass
under Go 1.27.4 strict pointer checks.

### Go map generation archive reader and initialization

The archive lifecycle uses the shared filesystem and crypt streams. Index
records retain their 76-byte layout, native-width handle and pointer
slots, and original index ordering and validation. Native clients can
still release the lazily allocated slots with libc free. The archive
reader, allocation, record-limit, extraction, and rename tests pass
under Go 1.27.4 strict pointer checks.

### Go generated map output

The generator shares the Go map writer and crypt stream with the normal
map path. It retains the signed compression flag, wall minima, section
call order, checksum placement and failure cleanup. A strict Go 1.27.4
test writes and decrypts the map and verifies that its NXZ expands to
identical bytes. The standalone original save fixture passes 48 cases
each at O0 and O2. Its ASan child reaches the 10-second test timeout on
both the parent and the port.

### Go map generation workspace

The shared generator owns the scratch buffer and grid rows. The original
global cells retain 32-bit registered tokens while the row table stores
native pointers. Room geometry keeps signed cell coordinates and the
archived floating-point conversion order. Strict buffer, coordinate
grid, recursive hall, and room pointer lifecycle tests pass.

### Go map generation tokens, directives, and CRT random stream

The shared reader consumes the encrypted binfile handle and keeps the
original scratch buffer, line counter, condition nesting, and partial
failure behavior. Map generation shares the original uint32 CRT stream
and preserves integer arithmetic and draw order. Encrypted integration,
conditional branches, and the original integer random vectors pass with
Go 1.27.4 strict pointer checks.

### Go algorithm, spell, and exit theme sections

The theme readers share the Go token stream and operate on the original
theme fields. They retain bounded names, exit direction and count
fields, spell enumeration, and the merge-rate and x87-compatible float
inputs. The encrypted integration and condition tests passed. Optimized
and unoptimized archived theme and spell-name cases also passed.

### Go map generation theme and allocation graph

Go loads the encrypted theme and owns its decor, choice, prefab, and
item-set records. Layouts, token links, copied entry ownership, weights,
and partially published item sets match the archived contracts. Strict
Go 1.27.4 tests pass for the encrypted parser, native decor graph,
prefab ordering, and item modifiers.

### Go map generation room graph and progress display

The generator can allocate, rank, link, and release rooms and occupied
rectangles through the Go runtime. The original pointer and token
records and rank tie order are preserved. Map progress uses the existing
Go back buffer, localized font, sound and no-render rules. The strict
room graph, rect, and callback tests pass. The unchanged standalone
progress fixture passes at O0 and O2. Its sanitizer process times out.

### Go map generation entry lifecycle and area records

The shared entry manages retry limits, generated object lists, map Info,
and the original scratch-file policy. Area object attachment records
keep their 64-byte layout, native-width owner and four-byte indices.
The strict retry, scratch-file, area-record and native pointer tests
pass with Go 1.27.4.

### Go recursive map generation rooms and halls

The starting rooms, ring skeleton, recursive hall expansion, and hall
attachment coordinates use the shared Go runtime. They retain the
original random draws, signed and unsigned widths, directed links,
collision checks and x87 conversion order. Strict native ring, neighbor,
merge-rate, coordinate and CRT draw tests passed.

### Go WOL server selection and endpoints

The packed discovery record, installed host information, selected-server
pointer, join state, and address copy use shared Go storage and accessors.
IPv4 parsing retains numbers, historical dotted forms, and the native
integer bytes. Strict WOL list, nearby record, address grammar, and
reconnect tests pass.

### Go room decor selection and generation step state

The step owns theme loading, seed, generation modes, scratch records, and
cleanup through shared Go procedures. Room and backdrop decor preserve
the original weighted selection, occurrence limits, and required-room
ordering. Strict encrypted theme and decor graphs passed.

### Go generated navigation paths

The generator builds and links room and hall waypoints through the Go
server. The shared code preserves the original coordinate transform,
point capacity, duplicate-point tolerance and directed connections.
Strict native room connection, waypoint ownership, and coordinate
tests passed.

### Go generated walls and junctions

The wall brush uses the server's Go grid and secret-wall lists. It
preserves staggered grid parity, x87 coordinate conversion, merge modes,
tile variation, and all sixteen junction masks. Strict wall placement,
strip, and junction tests passed.

### Shared Go monster and script actions

The Go action bodies for script lookup and movement, monster targeting,
attacks, polygon entry and sounds are available to both build modes.
The archived polygon conversion and native monster composition, facing,
and idle-sound tests pass under Go 1.27.4 strict pointer checks.

### Go generated object placement and orientation

Object selection and placement use the server's Go type registry and
object lifetime methods. Door recognition keeps the registered XFER
identity, and position, extent, and orientation keep the original
width and rounding. Strict transform, object placement, and orientation
tests passed against the native entries.

### Go generated wall boundaries and doorways

Room boundaries, wall reservations, doors and adjacent portals use the
Go wall, room and object routines. The generator keeps ordered neighbor
edges, signed grid cells, placement offsets and paired waypoint links.
Strict adjacent reservation, wall junction, room connection, and native
orientation tests passed.

### Go floor and edge tile selection

The generator now reads the shared tile and edge definitions and keeps
the original selection, variation, and NONE sentinel slots. Strict
native tile scratch and floor brush tests passed.

### Go floor brush, flood fill, and subtile records

The brush writes the Go tile grid and its native-width subtile lists.
The flood fill retains its 500-entry worklist, overflow marker, layer
rules and original variation table. Strict brush ABI, repeatability,
room floor and scratch tests passed.

### Go tile emission and wall rebuilding

Room paint now uses the Go brush and edge flood fill. Rectangle,
beveled and irregular floor patterns keep their coordinate updates and
random draws. Tile-triggered wall rebuild retains the original masks
and protected flags. Strict floor pattern, room interior and wall
tests passed.

### Go AreaMap loading and archive record selection

The loader reads the archive stream, section lengths, corner words and
object records through the shared Go file handles. It preserves the
selected record, section position, rollback and native object lifecycle.
Strict loader and archive tests passed including malformed records,
unknown object transfers and overread detection.

### Go starting prefab rooms and marker analysis

The generator scans staged objects and their native-width links, copies
the original marker geometry, and applies the original prefab ordering
and starting positions. Placement keeps signed displacement and marker
coordinates. Strict marker analysis, initial placement, and live position
tests passed.

### Go prefab hall connections

The generator replaces prefab room outlines and builds straight and
elbow connectors from the original candidate order. Signed widths,
registered room pointers and ordered link publication are preserved.
The native nearest-room, callback and actual-connector fixtures passed.

### Map generation staged placement

The staged room tiles, walls, waypoints and objects share Go services with map loading. The staging lists preserve native link widths, and the map tile and wall records retain their original wire widths. Tests cover the original callback and insertion order, wall transfer and waypoint iteration.

### Prefab script bytecode merge

The script merge accepts Go binary files and preserves the original bytecode operand widths, global ordering, and reference relocation. Existing script fixtures exercise the file entry point and its C-callable adapter.

### Prefab script and callback names

Prefab script names are qualified in Go before the temporary blob is installed. Object and waypoint callback names use the same qualifier and preserve the original order of live successor reads, integer widths and name bounds.

### AreaMap prefab placement

The Go placement pipeline reads the selected archive entry, computes its offset in the original order, transfers staged sections, resolves object links and merges prefab script bytecode. Placement fixtures compare the original callback sequence and failure prefixes.

### Generated room inventory

Generated-room creatures, spellbooks and enchanted items use Go object creation, inventory transfer and modifier selection. The copied legacy records preserve scalar offsets and full modifier references. The native fixture compares selected modifiers and rejects unsupported items.

### Generated decor and markers

Room decor, theme item groups and prefab placement markers use the Go selection and object services. The conversion preserves sorted room order, weighted selection and prefab marker lifetime.

### Generated map entry and room pipeline

The map generation entry and room builder execute the Go stages from the encrypted theme through save and reload. On Go 1.27.4, two dedicated runs with the same encrypted test theme and stock Nox data produced byte-identical map and NXZ files before and after the port, read all generated sections, and exited cleanly. The map SHA-256 was `b559e57b05d0c86f040a908f85a1ed66bea4f10dfd97946acd40d4c9cada36fa`.

### Shared Go GUI controls

The GUI constructors, draw dispatch, inventory scroll state and quickbar controls can be called from Go with cgo disabled. Existing tests cover the original quickbar packet and input sequencing, widget redraw and row layout, and the full-width drawable and weapon references.

### Connection animation callbacks

The connection selector registers stable Go callback identities for the three animation transitions when cgo is disabled. The native exports use the same invocation and nil handling, preserving the signed result expected by older callers. The native selector tests cover animation order, branches, and stale callback handling.

### Quest stage and theme services

Quest map history, stage state, notifications and theme spawning share Go entry points. The port preserves the signed state words, group history updates, minion state, original packet bytes and per-packet queue flags. C entry points adapt native arguments at the boundary.

### Quest journal and chapter transitions

Script journal nodes are Go-defined records with native-width links and fixed-width fields. The C adapter asserts their size and field offsets. The journal keeps the original insertion return, existing entry kind, ASCII name behavior, and versioned format. Chapter completion and player chat use Go packet services with the original flags and UTF-16 input.

### Client save headers and transfer owners

The save preview, header reader and writer, save-slot scan and quickbar reset share Go implementations. The file info uses the original 1,278-byte record and the C adapter asserts its exact size. Transfer slots retain native addresses and the same index truncation.

### Player save sections and restore

The player sections and server restore path use typed Go records and preserve the original section identifiers, alignment, numeric widths and load order. The inventory grid has an asserted C layout and shares its live primary codes and selection with the save path. ABI tests passed with strict pointer checking. The stock Warrior campaign restored player statistics and inventory through the real Save and Load windows, with the same post-restore image as the pre-port build.

### Unit script and AI control services

Production callers now use the existing typed Go unit, AI and player services for script orders, movement, visibility, freeze and pet control. C-facing boundaries keep their native object pointers, signed order values and gameplay callback routes. Runtime tests cover branch and fault ordering, action-stack contents, live object identity and the real C-to-Go callbacks.

### Scripted monster hunt callback

The script hunt path uses the typed monster object and update data in a shared Go entry. The compatibility adapter preserves the original stack layout, null gate, and action ordering. Real C wrapper, script trigger and native layout tests passed with pointer checking enabled.

### Client services for scripts

Status builtins, the wide-string pointer table and the music stack use shared Go implementations. Tests cover native pointer width, publication and reset of wide strings, status callback faults and the music-stack C ABI.

### Direct spell effects and field guide

Direct confuse, stun and shock dispatch, summon and charm lifecycle, and field guide loading use shared Go state and real typed services. Strict native tests check signed arguments, binary32 boundaries, live object and update-data links, and native record layout.

### Duration spell callback dispatch

The Go dispatch recognizes the 53 built-in callback identities, including summon, wall and the original empty operation. The non-cgo build assigns distinct stable identities. Existing native callbacks preserve their addresses, including the platform boundary for foreign callbacks. Duration allocator, list, and root spell dispatch tests passed with strict pointer checking.

### Round transition and settings services

Round player reset, map bookkeeping, settings packets, and frame-derived time use shared Go services. Game settings retain the protocol widths and existing version-specific constants. Native packet and ABI tests passed. A live dedicated server started on so_beach, changed maps to estate, trilevel and estate, and exited cleanly.

### Book animation and object death dispatch

Book page callbacks retain their mode and identity through shared Go dispatch. The object death request runs the normal server death registry. Native book layout, callback ownership, and pinned lifetime tests passed with strict pointer checking.

### Renderer palette and display state

Renderer palette slots, view dimensions, briefing modes, minimap and quickbar state use shared Go accessors with the existing fixed-width storage. Tests check palette expansion, exact native storage, briefing pointer slots and cleanup.

### Combat and inventory runtime bindings

Combat callers use typed Go object, update, spell queue and report services. Shared bindings preserve object pointers, status fields, pickup and death routing, and ball-release callback order. Native scheduled spell, ball release, vital report and status tests passed with pointer checks.

### Menu navigation and animation runtime

Menu, connection, options and game selection bindings use shared Go code and preserve native callback identity and event results. Native construction, window lifecycle, click gates, fault ordering and signed callback tests passed.

### Friend list ownership and teardown

The friend list uses native-width Go records and a shared allocation and teardown path. The original C-facing head and tail continue to refer to the live records. Native list topology and record access passed strict pointer checks.

### Client effect ownership

Health change and reflective shield allocation and cleanup use shared Go storage. Native layout, list linking, signed shield offsets, and rendering and expiry of health change messages passed strict checks.

### Reliable gameplay notifications

Status, health, death, fade, friend and save request senders use typed Go queues. The Go packet path preserves recipient masks, fixed-width encoding, sequence acknowledgements and native record links. Strict packet ABI tests and the reliable-queue GAME.EXE contract tests passed.

### Object update packet bindings

Typed Go object, player and sprite update senders use the live object data and animation frame services. Strict tests passed for ordinary object bindings, fixed sprite formats, elevator frame and shaft links and the outgoing draw frame.

### Ordered client packet queue

The Go queue owns insertion, duplicate suppression, sequence wrap, timed draining and reset. The native queue boundary delegates to the same runtime. Strict tests passed for wrap, deduplication and timeout.

### Chat bubble records and lifetime

Chat text and list ownership use native-width Go records with the fixed UTF-16 capacity and preserved reserve slots. Native list lifecycle and selection-word tests passed with pointer checks. Existing geometry, drawing and callback consumers read the same live list.

### Round controls and state notifications

Shared Go services own match controls, frame snapshots, quest warp state, player lessons and outgoing settings messages. Strict native tests passed for round reset and packet recipient modes, settings layouts and signed values, quest flags, and the two frame reads in monster sight.

### Message-of-the-day window and command

The stock MOTD window uses the typed Go GUI, its original controls and modal gates, and native-width window ownership. The runtime reads the existing transfer slot, widens bytes to UTF-16 and keeps line order and callback results. Strict native MOTD tests passed for the buffer and formatter contracts, native pointer results and window event routing.

### Drawable selection and trail bindings

The shared runtime owns live typed hover and highlight pointers, local and global trail links, and the positional audio boundary. Strict tests cover the trail alpha steps and coordinates, friend lookup, and native pointer retention.

### Monster polygon transitions

The shared monster movement service uses the existing fixed-width polygon records and retains x87 unordered comparisons and callback order. Native initial, transition, and exit tests passed alongside the frozen GAME.EXE control.

### Transient ray registry and orb payloads

Transient ray creation, capacity, teardown and orb payload writes use shared Go drawable services. Strict native tests preserve the 96-entry capacity, full addresses above 4 GiB and endpoint and orb offsets inside the native drawable union.

### Floor pixel and static sprite renderer

Typed Go tile, drawable and image handles drive solid fills, textured row copies and edge command decoding. Strict native tests passed for circular pixel spans, native image storage, floor definition layout and high-width callbacks. A real campaign restore matched the verified baseline capture.

### Floor cache and viewport updates

The Go cache reads the existing native floor grid and renders the same tile layers, dirty flags and horizontal and vertical strips. Stock draw identities map to typed Go operations. The native bridge preserves custom edge callback arguments. Strict tests passed for visible-cell bounds, native callback order and map tile records. A live campaign reload and subsequent movement passed with a matching restored frame.

### Character class selection

The Go class selection uses the existing window, animations, localized descriptions, profile and starting quickbar tables. The native callbacks retain their addresses and return types. Strict class and quickbar tests passed. A live Conjurer selected its class, entered the game and cast Charm through visible ray and orb creation and cleanup.

### Render clipping and RGB565 conversion

The Go drawing path saves and restores the native clip state, applies the signed 32-bit bounds, and packs or unpacks RGB565 through the existing callback ABI. Strict tests passed for the clip rectangle, minimap pixels, signed restoration, and native video callback addresses and consumers.

### Server game mode labels

Shared Go loads the original localized game mode keys and selects the same masked flag, default and UTF-16 value. The C window and query boundaries use that shared table. Strict server options tests and the real multiplayer setup in the Charm scenario passed.

### Client ally health and spark types

The Go runtime reads and resets the fixed-width ally table and initializes its stock effect IDs. Native dispatch, free-slot, 32-entry insertion, lookup and reset tests passed with strict pointer checks.

### Client audio frame service

The client updates the existing locked Go audio scheduler directly. The native entry forwards into the same lock and frame service. Strict tests passed for native audio layout, scheduling, ranking, callbacks, and gain.

### Character color selection and profile creation

Go owns the color picker windows, native packed swatches, preview layers, character profile and initial save. The original palette lookup, mixed pointer return and name trimming passed strict fixture checks. A live Warrior accepted class and color, entered the stock campaign, saved and restored the game, matched the baseline frame and moved after restoration.

### Escape menu visibility and layout

Shared Go controls the real pause menu, save eligibility, modal focus and capture, and the original solo and multiplayer control layout. Native quit-menu pointer and visibility checks passed, along with the root in-game options close path that reopens the escape menu.

### Options audio preview and native defaults

The dialog preview uses the original localization table, busy gate, live counter update and audio handler. GAME.EXE stores 1 at 0x005A4FE0. Initialize that value explicitly because the native allocator returns cleared memory. The isolated busy-dialog and signed counter fixture passed after restoring the stock default.

### In-game options

The stock Go options window keeps the backdrop, sliders, video selections, extension callbacks, key binding handoff and focus behavior. Settings and audio updates use the live Go services. Strict root close and native extension dispatch tests passed.

### Quickbar controls and teardown

Shared Go handles selected rows and spells, expansion, trap state, visibility and native-width window destruction in the original order. Strict checks passed for packed rows, sidecar identity, cleanup and visibility. A live stock Trap Set drag test verified slot pixels, row changes and HUD visibility.

### Server options labels and rule list head

The existing GUI and native rule-list boundaries read shared Go settings, labels and the same pointer-width list head. Strict options and owner tests passed for signed event values, native name inputs and rule storage.

### Death feed packet and renderer

Go owns the fixed death feed ring, bow and crossbow remapping, console formatting, icon lookup and render ordering. The retained renderer fixture and native mixed pointer and signed coordinate returns passed with strict pointer checking.

### Client chat window and message wire format

Shared Go owns the chat window, modal state, party flag and outgoing text packet. The native bridge retains the active-word slot and widget callback signatures. Strict wire tests passed for narrow and wide text, coordinates, and the fixed-length packet fields.

### Lobby message and game list ownership

Typed Go ownership clears owned channel messages and game rows, retains the native free fallback and enqueues the same fixed-width transition words. Native tests passed for pointer-width ownership, queue bounds and live endpoint data.

### Player join and objective reports

Shared Go uses the live player, object and team services to reset aliases, send existing players, initialize the joining unit and report map objectives. Strict tests passed for pre-init positions, camping markers, team roster packet order, alias state and native-width simple object sends.

### Rules and private player record bindings

Rule flag and title lookup and native-width private player registration use the existing Go owners directly. Strict setting flags, title table and private record tests passed, including the retained C ABI and original reference controls.

### Lobby window state and timeout messages

The Go window owner retains native-width WOL window aliases. Timeout and kick messages use the stock localized strings and modal route. Strict WOL window, filter, record and list tests passed.

### Disconnect window and indicator

The live disconnect GUI uses typed Go window state, registered callbacks, legacy-coordinate drawing and normal session cleanup. Native Game3 entry checks and WOL cleanup tests passed with pointer checking.

### Input binding panels

The in-game and shell input panels retain their separate native callbacks, signed row counts, fixed UTF-16 buffers, keyboard capture and focus restoration. Strict native tests passed for parser status, raw event payloads, callbacks and queued capture input. The installed-game lifecycle opened and closed the shell keyboard panel twice.

### Main menu options navigation

Shared Go owns the original options constructor, animation callbacks, video and audio dispatch, and keyboard setup handoff. The retained callback traces and window tests passed with strict pointer checking. Real mouse and Escape navigation returned to the expected shell states and cleared the native root and animation after exit.

### Window pointer conversion

Both build modes use the same typed conversion from native-width window records. The retained native widget, input, and options tests passed with cgocheck2 and checkptr, including focus restoration through the shared windows.

### Quickbar keys and spell packets

Shared Go owns spell and ability wire encoding, target clicks, row selection, timing gates and trap construction. Native book packet fixtures and 245 stock quickbar input cases passed. The installed-game Trap Set scenario matched all 886 reference pixels in the visible icon and verified row wrap, reserved entries and F11 visibility.

### Minimap and input view controls

GAME.EXE uses signed zoom bounds of 500 and 4000, and preserves the raw dword inputs for mouse and viewport state. The Go bindings retain the same state, target code and C ABI. The 2,926-case original global corpus passed at three placements and through three call routes. Two live stock campaign minimap frames and all nine marker checks matched the pre-port binary with the installed asset set. The checked-in full-frame reference differs from that asset-set baseline.

### Server discovery and latency reporting

The stock 554040 entry reads settings before the eligibility gates and echoes the request token. Shared Go retains the field widths, reply header, map-name overlap and original latency filtering and sampling. Strict latency and discovery tests passed. Baseline and ported local hosts each answered with the same complete 73-byte replies for bludeath and so_lod.

### Client rank window and live player rows

Shared Go creates and draws the original multi-column view, sorts player and team rows, and displays quest rank, health, keys, objective carriers and timer labels. The C procedures retain native widget identities and argument widths. Strict tests passed for scoreboard row order, score restoration and objective returns. A real hosted match opened F9 with a root above 4 GiB, displayed the live Jack row, changed 490 framebuffer pixels and closed cleanly.

### Window text and font reads

GAME.EXE selects 0x4002 for static text before 0x401d for entry fields, returns nil for other styles, and reads the native font slot. Both runtimes share the event dispatch and preserve the native pointer result. Strict native field and static text tests passed.

### Lobby filter record storage

GAME.EXE 00489FF0 stores the mode and copies 11 dwords into the indexed record, returning 11 times the signed index. The native callback and Go configuration caller use the same storage. Strict WOL filter unsigned-ping and quest criteria tests passed.

### HUD bars, chat and ability state

The Go HUD updates use the same current/maximum values, poison colors, icon timer and player-stat bytes. The player lookup still reads the ABI-visible owner slot. The 1,616-case stock GUI bar corpus plus native layout, raw input, and chat state tests passed under strict pointer checking.

### Inventory state, viewport and observations

Typed Go owners share the same equipment heads, active windows, drag pointer and 13 viewport fields with the native entry points. The original grid and pointer-layout tests passed. Three live inventory frames were byte-identical to the pre-port installed-game run while opening, dragging and dropping.

### Item quantity dialog

The typed dialog preserves the viewport, images, controls, numeric bounds and native callback argument order. Strict native tests passed for the stock drawer, payload and high-address pointers. The installed-game comparison matched all three frames through increment, cancel and confirm. Cancel kept three potions and confirm left one on both client and server. The checked-in hosted frame references differ from the pre-port installed-asset baseline.

### Trade release and quest cache

The shared runtime preserves the stock release order, active allocator checks, quest cache clearing and the PE32 compatibility pools. The original release-order and native session, ownership and cache tests passed.

### Player disconnect cleanup

The shared teardown preserves script notification, privilege revocation, trade and protection cleanup, reliable quit packets, peer slots and quest exit decisions. The dedicated client-DWORD gate follows the product build tag. Strict peer isolation, quest warp and native trade lifetime tests passed.

### Screen particle records and callbacks

Typed Go owns the native-width list, allocation, fixed-point movement and drawing. The native entry retains the stock callback address and preserves traversal when a draw frees its particle. Strict layout, callback and quickbar book reset tests passed.

### Lobby reconnect and queue state

The shared routines keep the original start and retry ticks, word queue clearing and selected map lookup. Strict native frame rollover, pointer and queue bounds tests passed.

### Summon records and orders

The original 32-byte records and four native-width cells keep size-based placement and pointer identity. Go performs duplicate detection, record removal, visibility and the stock 0x78 order packet. The grid test passed for the high-bit net code, occupied cells, packing order and removal.

### Vote command and player removal routes

The Go packet path submits, withdraws and clears votes through the same typed records as the native ABI. Strict native tests passed for allocator ownership, team pointers, player slot validation, threshold bytes, packets and unlinking.

### GUI refresh and rate readback

The public Go routes reuse the live lobby mode, ranking refresh, shell key apply and rate words. Tests passed for signed input rows and parser status, rank state, and original reliable-rate aliasing and offsets.

### Equipment cheat and pickup eligibility

The same atomic cheat value and drawable eligibility logic are available in both builds. Strict player strength tests passed for live equipment state, the cheat boundary, and high-address owners.

### Server cursor selection

The native entry and typed caller share the cursor owner, candidate filtering, height ordering and result. The native projection and C-entry test passed with real object pointers.

### Monster sight, animation and main AI

The main AI uses the actual Go RNG, audio, collision, object selection and script services. Native exports preserve the old callback widths. Strict stock branch fixtures passed for sight, NPC animation, mimic morph, shield probing, dodge, retreat, spell admission and action-stack transitions.

### Ally health packet handlers

Go applies ally registration, deletion and health updates to the live fixed-size record table. The 0x495060, 0x4950C0 and 0x495180 entry points retain their native result and slot behavior. Strict tests passed for every slot, lifecycle and the actual inbound packet dispatcher.

### Player phoneme selection and packets

The signed phoneme input, male and female sound selection, and live report path use the same Go handler. The native corpus passed for all signed inputs, selection conditions and broadcast order with strict pointer checks.

### Player rate change packet

The existing client readiness gates, player index, two-byte 0xEC payload and reliable sequencing are shared by Go and the native entry. The original-compatible important rate controls, active packet reads and thresholds passed with strict pointer checks.

### Remote console privileges and command dispatch

The existing privileges, protected command branches and replay gates use typed Go. The C entry retains localized UTF-16 feedback, console color, client camera and script dispatch. Native test cases exercised the authorization, mode gates and message wire.

### Inventory action packet encoding

The original queue, three-byte item packets, cursor and pause gates and quick item lookup now share the typed inventory grid. Strict checks passed for item ordering, drawables, inventory state and native packet related tests.

### Inventory capacity queries

The legacy carry callback and 0x467B00 use the same typed row and stack scans. Tests preserve the incoming signed count, three stock stack limits and native drawable pointers, including addresses above 4 GiB.

### Inventory tray opening and observer state

Go owns inventory open gates, animation and scroll restoration, HUD visibility, and observer state. The live observer active-word comparison and inventory mode passed native layout and original-operation tests with strict pointer checking.

### Spellbook transitions and sort state

The book uses typed owners for list windows, page state and the local player. The sort layout, stock name lookup, cursor capture, animation and sound retain the existing sequence. Native book tests passed for callback order, packet encoding, state and layout. The installed game opened an acquired field guide on its sorted page and closed it before opening the shop.

### Inventory stack placement and secondary selection

Native inventory ABI entries retain their result values, row and stack bounds, drawable cloning, modifier words, equipment markers and reliable secondary report. Strict inventory search and secondary selection tests passed. Real inventory cancel and quantity tests matched the before-port screenshot bytes.

### Inventory acquisition and quick potion counts

The stock special-item exclusions, stack merge order, new drawable fields, projectile-class eligibility, quick counts and cursor item position now use typed Go. The C position out parameter and full-width modifier addresses are preserved. The real spellbook accepted pickup, drop and reacquisition with matching server/client counts. Potion cancellation and confirmation kept their stock stack counts.

### Inventory close and drag cancellation

The inventory toggle, identify close and active capture handling use shared Go. The drag preserves original-item reinsertion, cursor clearing and player-doll state. All three before and after screenshots matched byte for byte across opening, active drag and reopening after cancel. Both returned to drag state false at offset zero.

### Inventory weapon switching

The original local sprite, cursor, charge, ammo and equipped masks drive the same equip and dequip packets from Go. Weapon transition identity uses the live drawable pointer and the ability table retains its fixed record stride. Strict ability, secondary-grid and inventory fixtures passed. The installed warrior campaign selected a Sword by drag and confirmed the same native server and client net code. The V key swap matched all four before-port screenshots byte for byte.

### Inventory reset and image references

Go clears the live tray and equipped lists, resets UI and scroll state, and loads the original inventory images in ABI order. The stock exit follows the same widget callbacks and packet sequence. Strict pointer and inventory tests passed and three real inventory scenarios exited normally.

### Client world item pickup request

The typed client pickup entry retains the Gold and Quest Gold type cache, capacity gate, original MSG_TRY_GET packet and the localized rejection. Existing strict inventory tests passed and the installed game retained real pickup and shop interactions.

### Window hit and character dispatch

The typed hit path uses the original inclusive edges and hidden-child filter. Japanese and Korean character input keeps the same focused entry dispatch. The native GUI suites and installed mouse interactions passed with the shared window pointers.

### Client hover and glyph access

The game cursor retains its original sprite class and body geometry gates, depth comparisons, Polyp and Glyph cache, and selection order. The tooltip buffer still truncates UTF-16 data at 255 units and stops at NUL. Strict pointer and GUI tests passed.

### Item tooltip runtime dependencies

The original tooltip scratch buffers, raw UTF-16 copies, formatted names, modifier and field guide lookup use typed dependencies. Native tests passed for full-width pointers, malformed UTF-16 at the buffer boundary and exact transport.

### GameEx player lookup

Both query entries retain the low-byte comparison of the approved player name, the sentinel gate, first active match and exact two-byte response with optional native team pointer. GameEx lookup and packet boundary suites passed under strict pointer checks.

### Client status animation and music lifecycle

The stock status animation records, return identity, clearing order and six-slot script music state use direct Go. Native status cache, music stack and startup state checks passed with strict pointer validation.

### Shell and flag-start state

The shell transitions retain DWORD slots 816408 and 1308168 and the flag-start field retains its full address. Existing original scalar traces passed with the native wrappers.

### Typed window tooltip dispatch

Typed callbacks follow the existing cursor event and native callback contract while the ABI-visible field remains in place. Strict GUI callbacks, field offsets, click and tooltip tests passed.

### NPC dialog constructor, actions and rendering

The dialog window preserves the stock resource, scroll links, action codes, default position and Done highlight. Native test procedures passed for full-width file and window identity, repeat, pause, and answer ordering. Both installed runs played the stock voice and two natural repeats, rejected busy duplicates, and closed with their original text and choice intact.

### Client frame duration ring

The original DWORD clock widening, 60-sample index, unsigned delta math and startup 33 fallback now share the same Go state as the native entry. Strict original scalar traces exercised rollover and averaging.

### Shell backdrop lifecycle

The typed backdrop retains the resource owner, stock flags, color word, draw size and destruction ordering. The native fixture injected >4 GiB windows, checked exact color offset with canaries, and exercised allocation failure and repeated teardown.

### Chat map selection and transition

The existing engine flag and input-boundary calls, replay skip, map extension bytes, packed game-mode bits and early exit use typed Go. The installed host reached the original chat map and then entered the game with working field guide and shop transitions.

### Server weapon and gold pickup callbacks

The original WeaponPickup gate and numbered GoldPickup text now invoke their typed runtime directly. The actual GreatSword was acquired and dropped through its native handlers. The live gold pickup took the server and client from 100 to 137.

### Round crown assignment

Stock 0x4D2160 retains the player count, RNG and selection order, team membership gates, live flag reload and both pickup flags. Original selection, reload and fault cases and the actual C ABI entry passed. The installed CTF, FlagBall and KOTR transitions completed with the expected crown ownership and observer release.

### Player waypoint selection and movement

Custom waypoint set and follow use the same native record and callback order on both builds. The original directional force uses the x87 precision model and reloads the live read cursor after deletion. Native high-pointer and precision cases passed.

### Monster sight target removal

Go walks the original live update list, filters destroyed monsters, removes the recorded target, runs the lost-sight callback and reselects the enemy. Native sight and enemy fixtures passed.

### Player melee target and trace geometry

The shared trace follows the original map scan and target order, force, wall damage and FX byte. It reaches the same circle-box geometry and random direction directly. Indexed C-frame precision tests and live combat passed.

### Projectile readiness, recoil and speed modifiers

The shared registrations retain the native C callback identities and give the Go-only build stable identities for the same effects. Modifier and readiness tests passed for slots, typed directions, force and scalar behavior.

### Player bow, NPC projectiles and thrown weapons

Native exports retain fixed-width fields and pointer arguments while Go runs projectile selection, charge timing, quiver reload, shuriken re-equip and event reporting. Original bow and projectile, later frame and modifier fixtures passed.

### Player and NPC attack lifecycle

The original melee, Warcry, Berserk, unarmed, staff, hammer and NPC state use shared Go. Strict runtime tests passed for callbacks, attack order, native pointers and precision. Active NPC play completed three full cycles each for the longsword, staff and hammer and received all six incoming attack types.

### Performance window close and focus restoration

The typed live owner keeps the same native window identity, stack removal, destruction and focus clearing. The strict server window suite passed and the original performance dialog fixture checked the same values and signals before and after.

### Server options teardown and native owner records

A shared typed close path preserves teardown order, roster release, access record reset, focus and optional rules release. Native size and field location checks and real server options lifecycle passed.

### Server options readback and wire delta

Shared Go keeps the raw UTF-16 mode match and name bytes, absent fields, signed map selection, numeric bounds and unchanged settings suppression. The strict settings and pointer suite passed, and the installed performance page retained its stock checkbox, radio, and rate values.

### Map rule parser and note layout

The rule parser uses typed notes with native layout checks and preserves the original localized lookup, spell bit, weapon and armor matching. The native rule suite and installed maps for CTF, FlagBall and KOTR passed.

### Map rule sources and default flags

The shared implementation applies map, user and internet rule files in the existing order. It preserves the signed mode branches and FlagBall wall spell change. The native rule tests and all three installed objective modes passed.

### Map rule serialization and note ownership

The writer retains the native line format, settings masks, note tokens and path rules. The strict map rule suite passed and the installed host applied server options and started its map.

### Server map rows and mode filtering

The shared list uses the native rules color and case-insensitive map comparison, preserves the original selected mode and updates pointer-sized row owners. The native option tests and installed host map selection passed.

### Server option window controls

Server mode, lesson and timer fields, quest panel state and dropdown geometry use typed window and settings operations. The strict settings and pointer suite passed, and the installed host opened options and entered its selected map.

### Performance dialog widgets and callbacks

The Go implementation retains the native callback identities and slider and list widget layout. The strict server window suite passed. The installed game verified the high native window address, checkboxes true and false, radio 2108, rate text 123 and callback mode 2.

### Window deletion ownership parity

The shared destroy path preserves the registry check and rejection of windows owned outside the active client GUI. The strict native GUI fixtures and installed server option window teardown passed.

### Server option edit events and rule reset

The typed handlers preserve the raw selections, short mode mask, native widget notifications and rule file reset order. The strict option fixtures and installed server option and objective mode scenarios passed.

### Server option apply and team confirmation

The Go path preserves the signed mode check, team default indices, rule reloads and map application. The strict suite passed, including the native selected-map apply test. The installed host also applied the actual options and entered its match.

### Client cleanup entry points

Message of the day, quickbar drag and in-game options cleanup use the existing Go implementations. The server options getter returns the same native-width live window owner. The strict native window fixtures and installed game teardown passed.

### Equipped weapon material layers

The Go render path and native entry share the original equipment scan and modifier color order. The strict material tests and installed gameplay rendering and cleanup passed.

### Drawable record ownership and release order

The release path uses the same typed records with compile-time native layout checks. It preserves the drawable kind and frame traversal order. The strict native suite and installed game loading and cleanup passed.

### Client effect spawn scalar widths and lists

The shared entry points retain signed coordinate and lifetime widths, raw byte payloads and sight, decay and update list order. Native allocation and list tests passed with full-width drawables.

### Server option frame and tab ordering

The Go callback preserves signed inclusive dropdown bounds, Escape press handling, and sibling tab order. The strict native suite and installed server option and objective mode scenarios passed.

### General server controls and connection dropdown

The shared UI preserves native callback identities, connection list bounds, rate selection, and settings writes. Strict pointer tests passed. The installed host opened the general and advanced controls and verified the rate and mode.

### Field guide observation from native width state

The observer reads the same typed live player and guide window state. The strict guide suite passed, and the installed game awarded Urchin at level 1, opened guide page 16 and closed the book.

### Shop cell layout and reset

The shop grid retains native stride and offsets, row-first lookup, stable cell addresses, and stock and dialog reset order. Strict shop tests passed, and the installed game opened the real shop after closing the field guide.

### Center message storage and UTF-16 reset

The shared queue reset preserves original UTF-16 copying, all byte and word offsets and the native returned pointer. The retained original and public ABI matched across 405 strict clear cases.

### Escape menu and objective HUD lifecycle entry points

The existing Go implementations preserve visibility, sound and registry checks while supplying shared client entry points. Strict HUD, quit menu and native window tests passed.

### Native trade slots and window lifetime

Go owns the live trade window and all fixed-width slot records. Native stride, count, item IDs and totals retain their existing layout. The installed P2P preview verified separate high native items, stacked offer removal and complete slot reset.

### Server access player lookup and lifecycle

The shared path retains full-width window owners, UTF-16 lookup and updates, and the host player exclusion. Native tests passed and the installed access tab matched the preceding build pixel for pixel.

### Server roster player entry layout

The typed list keeps the original native name offset, code, allocation and removal order. Strict native roster layout and ownership cases passed. The installed Players, Access, General and Game screens matched the preceding build byte for byte.

### Server roster teams and player colors

The typed refresh preserves team indices, name matching, flag suffixes, roster palette slots and host filtering. Native team, roster and palette fixtures passed. The installed game displayed the same roster and tab images.

### Roster drawing and scrollbar owners

The shared drawing and controls preserve native image handles, scrollbar pointer slots, row selection and signed bounds. Strict GUI fixtures and all four installed option screen comparisons passed.

### Team joins and native packet fields

The shared path keeps client request operations, existing team membership checks, native network code widths and host spawn handling. Strict team and roster fixtures passed.

### Team rename rows and wire text

The rename retains the selected row, team ID, native UTF-16 name and mode, and fixed 46-byte team packet. Strict native team and roster tests passed.

### Destructive UTF-16 token extraction

The tokenizer preserves the original delimiter skip, write termination, and continuation pointer with the C export forwarding to the same implementation. The strict wide-string pointer and code-unit tests passed.

### Server roster window and control callbacks

The shared constructor retains native callback identities, parent and list order, row-token handling, host assignment and rename actions. The strict roster suite passed and the four installed tab screenshots matched the preceding build.

### Server access controls and packed settings

The Go path preserves list classes, original bounds, raw UTF-16 settings, password and player limit writes, and little-endian latency fields. The strict settings suite and installed tab screenshots passed.

### Inventory mode sign extension

The public Go call sign-extends the native 32-bit inventory mode before widening to int. The existing retained original test covered high-bit words on every route and passed under strict pointer checks.

### Access controls and player actions

The runtime preserves owner checks, selection order, numeric masks, allow and block lists, and the original host exclusion. Strict access tests and actual host startup passed.

### Server access window construction

The typed constructor retains the language-selected resource, list owners and scrollbar sizing, tab initialization, and native callback addresses. Strict window tests passed.

### Server option tab lifetime and stacking

The shared tab callbacks retain active child teardown, native image handles, local host branches and sibling ordering. The strict server options and native owner tests passed.

### Weapon and armor filtering widgets

The Go lists preserve native item titles, visibility, control geometry, signed weapon masks and armor masks. The installed Weapons and Armor panels matched the baseline images byte for byte.

### Spell filter rows and masks

The shared filter preserves class and title rows, callback ordering, FlagBall and internet restrictions, and native spell bit operations. Strict spell mask cases passed and the installed Spells panel was byte-identical.

### Rule list filenames and save events

The Go panel retains filename searches and exclusions, narrow title bytes, and save, load and removal actions. Native rule tests passed. Replacing the same seeded rule in the installed game produced identical output bytes and screen captures.

### Advanced server window and filter lifetime

The typed advanced flow preserves focus, modal order, native callback identities, filter masks and selection pages. All five installed rules and filter screen comparisons passed.

### Server option event dispatch and settings refresh

The shared dispatcher handles the original events and signed settings, team toggles and modal controls. Strict option tests and installed options, performance and rule screens passed.

### Server options window resource and lifecycle

The typed constructor preserves translated resource lookup, positioning, setup order and native callback identities. The installed game opened its options and verified both checkboxes, radio 2108, value 123 and callback mode 2.

### Console server options entry

The management console calls Go directly and retains the hosting guard. Both installed-game MENU OPTIONS transitions matched the baseline PNGs byte for byte. Console E2E and strict native Go 1.27.4 tests passed.

### Game help and modal ownership

The localized title, role-dependent help text, translated keys and closing callback retain their original ownership and ordering. The installed multiplayer host dismissed the modal and passed its full chat scenario.

### Server readiness and initial player state

The original native entry test passed with cgocheck2 and checkptr. The installed host entered live multiplayer, applied server options and exchanged chat.

### Vote overlay graphics and lifetime

The typed window keeps draw offsets, icon coordinates, static layout and callback identities. Strict vote-window and allocator tests passed.

### Client control packet storage and dispatch

The runtime retains frame and timer updates, latency low-word behavior, important acknowledgements, chat clear and WOL notification paths. Strict packet tests passed and the installed host completed English, Unicode, keypad and IME chat with the expected records.

### Chat bubble placement and native rectangle bounds

The Go layout retains signed arithmetic, overlap ordering, viewport clipping and the original native aggregate output. The strict candidate and list-lifecycle tests passed.

### Chat bubble rendering and color selection

The toolchain was Go 1.27.4 with cgocheck2 and checkptr. Four actual host chat captures were byte-identical to the baseline, with the same four sends, one cancellation and one empty submission.

### Briefing teardown and quest preview ownership

The typed source retains outer and panel destruction, the original drawable removal order, the final callback result and the native state layout. The strict ABI tests passed. Six installed warrior campaign captures from briefing through play matched the existing references.

### Harpoon, Pixie and default transfer identities

The C build retains the native pointers already used by its registries. The Go build obtains identities from the same descriptor registries. Strict native transfer, Harpoon and Pixie cases passed.

### Pixel span pool and buffer cleanup

Free the pool and buffer through their respective allocators before clearing the owner slots. The installed game passed campaign play, mode changes and shutdown.

### WOL list controls and original map geometry

The runtime preserves signed region comparisons, row event range and polygon cleanup result. Strict world region tests and real UDP selection, join and movement against a separate local dedicated server passed.

### WOL rules and version checks

The Go filter retains unsigned latency and unknown ping behavior, the signed quest byte, status and version checks, and stock rule comparisons. All strict filter subcases and native server discovery passed.

### Object packet sizes and receiver ownership

The Go entry retains the exact simple, complex and player sizes and consumed result. Strict packed packet cases and a real remote client receiving the map and player drawable before movement passed.

### Client gesture frames, phonemes and native callback identity

Go owns resource lookup, frame expiry, signed phoneme lookup and sound progression. The original draws through the same callback address on native builds. The native signed phoneme boundary and installed client initialization passed.

### Ladder lookup and report guards

The typed path preserves the endpoint mutation contract, signed port and original batch traversal. WOL lookup and original abort behavior passed the focused strict suite.

### WOL list allocation, sorting, lookup and teardown

Go and C agree on record, row and node offsets at compile time. The native-row fixture preserves all 169 payload bytes and equal-name insertion order. The installed client discovered and joined the separate local server and moved.

### Wall depth, drawable predicate, MOTD, health changes and network rate

The native wrappers share the Go implementation and preserve signed results. Strict wall sort, health changes, MOTD and network rate tests passed in Go 1.27.4.

### Compass image and angle table initialization

The strict headless handle comparison passed with 36 actual image loads and 32 paired renderer frames.

### Server advertisement and packed data

The Go path preserves the discovery record size, port, participant adjustments, rule bytes and current version. The checked native binary hosted discovery and the strict server discovery tests passed.

### Connection modal order and localization

Pop the server info window before creating the localized attempt dialog and retain the native nil return. The installed client connected with a real UDP link and bound matching player and drawable netcodes.

### Quest results GUI and countdown dispatch

The typed window and timer retain the original GUI event routing, participant check and text buffers. Strict original vectors, C entry, high pointers and live-root timer tests passed.

### Minimap polygon audio zone lookup

The Go path retains the local camera coordinates, signed drawable positions, cached polygon index and default audio zone. The native minimap and geometry tests passed.

### Video descriptor storage and ABI identity

The typed implementation preserves the four DWORD keys and the native callback address. The native callback and registered-address comparisons passed.

### Quest statistics column owners and packet values

The Go column owner retains the 11 native-width slots, original player scores, classes, network addresses and session times. The strict Quest report fields and packet tests passed.

### Session statistics startup and report finalization

Start, completion, and mode-specific statistics retain signed ports and packed fields. The strict original stats start, end and bulk packet cases passed.

### Game settings packet handling

The runtime retains all mode transitions, signed values, spell mask behavior and roster updates. Strict settings tests and live UDP join passed.

### Mundane and modifiable equipment reports

The Go dispatcher preserves 7 and 11-byte consumption, in-place netcode normalization and real modifier lookup. Strict player, NPC and existing equipment tests passed.

### Session notifications, flags, ball and respawn packets

The Go route preserves the fixed packet bounds, connection gates, friend and objective state, light update, sysop message and respawn. Native packet tests and real remote play passed.

### Inventory title and quest level

The name sign uses the original localized format, signed quest level and title buffer. The installed inventory and item description frames matched the existing image references.

### Informational status, player, sign and team messages

The shared route keeps the fixed bounds, variable sign strings, native localization and statuses. Client native packet tests, real opponent discovery and gameplay passed.

### Clipped tray renderer and weapon drawing

The installed inventory verified real item silhouettes, 21 occupied cells, two scroll positions, zero pixels outside the clip and restored clipping. All five inventory screenshot checks matched their references.

### Server key indicator lifetime and callback

The typed dialog retains the resource, mode and paired native callback. The native Quest and client packet checks passed.

### Connection state clock, modal and draw transitions

The Go state machine keeps native DWORD tick arithmetic and passes the native join and reconnect check. The installed client joined a local dedicated host over UDP and moved with matching player and drawable netcodes.

### Server filter widget states and native decimal parsing

The typed window keeps the mode, selected controls and native signed long conversion. All strict WOL filter cases and actual server discovery passed.

### Nearby browser record and window ownership

The typed nearby records keep the native wire identity. Cleanup retains window result and zeroes all original slots. The installed client discovery and the native nearby list checks passed.

### Server browser cleanup and connection handoff

The typed path clears the original capture, windows, list records, socket and update hook in the original order. An installed client left the browser through actual join and later disconnected cleanly.

### Raw regeneration, registered modifier and C ABI compatibility

The stock UI-equipped sword, leather armor and NPC robe passed all 12 live native cases, with three health increases, nine unchanged and original states restored. The strict original and pinned pointer tests passed. Go-only dispatch uses the actual raw body and a separate registered identity.

### Spell book visibility and reward lifecycle

The Go paths keep the dialog guard, signed results, shortcut refresh and original pause handling. Strict book and quickbar checks passed.

### Book reward particles and quickbar insertion

The Go completion preserves the stock x87 coordinate narrowing, particle order and random services, then updates the original quickbar slot. Strict book cases passed.

### Meter root owner and visibility

The typed window retains the original absent-window return, visibility and native state layout. Strict health and meter checks passed.

### Vote window, selection and native packet formats

The Go owner preserves modal order, old to new name selection changes, and reset or kick dispatch. The native test observed three 52-byte packets containing the original UTF-16 player names.

### Trade offer cells and item removal

The typed offer state preserves item modifiers, network codes, prices, per-cell quantity and the original capacity. Strict trade tests passed. The installed peer session showed distinct local and remote previews and removed one item from a stacked offer.

### Trade session inputs and packets

The client uses Go callbacks for start, reset, confirmation, dragging, and cancellation while retaining the native callback addresses and packet layouts. Strict trade tests passed. The installed client replayed peer offer packets and verified slot reset on close.

### Trade window and drag preview lifetime

The constructor and draw callbacks retain the original window geometry, item preview positions, tooltip paths, and clipping. The installed peer run rendered distinct local and remote previews, restored both offer grids on close and shut down cleanly.

### Escape menu controls and confirmation

The typed button handlers preserve the original save and autosave checks, modal handlers, event results and native callback addresses. Strict escape tests passed. The installed campaign opened and closed the menu in both builds, with byte-identical captures under the same assets and settings.

### Shop stock ownership and lookup

The typed cells keep their addresses, row-first lookup order and all 32 stored net codes. Strict native pointer and full-stack insertion tests passed. Installed shopping preserved stock counts, item type, current price and merchant portrait.

### Shop amount controls and transactions

The dialog callbacks retain the original sizes, amount bounds, stock and gold checks, and wire units. Installed purchases, field guide rewards, three charge and durability repair cases, and quantity and equipped item sales all passed. OpenAL confirmed original sale effect 307.

### Shop window modes and clipping

The client builds the original Shop.wnd, draws the stock and portrait in Go, preserves viewport and slider geometry, and releases input on exit. The seven shop window crops matched between the installed pre-port and post-port builds. Animated map pixels differed between repeated baseline runs as well.

### Trade packet sizes and routing

The shared decoder retains the original subtype sizes, signed prices, title bytes and modifier payloads. Strict shop and trade tests passed. Actual vendor traffic completed purchase, sale and repair, and the peer trade packet replay through the installed client verified offer rendering, stacked removal and teardown.

### Client team messages and roster updates

The typed decoder retains variable packet lengths, team IDs, roster order, legacy name words, membership changes and outgoing lessons bytes. Strict membership and packet tests passed. Installed play verified CTF flags, FlagBall team joins and scoring, and King of the Realm state.

### Score packets, match result text and winner state

The typed handlers preserve score and death fields, treasure timestamps, signed frame comparisons, host and remote team membership, and localized result styles. Original and production decoder tests, winner state tests, and installed FlagBall scoring passed.

### Gameplay Escape dispatch order

The shared dispatcher preserves drag, chat, modal, shop, book and console handling order and retains each return and short-circuit rule. Strict Escape and options tests passed. The installed King of the Realm run opened Escape, entered observer mode and replicated the dropped crown.

### Quest briefing renderers and score records

The preview, stage, and score drawing paths share typed window and font access. The six pinned score rows preserve native size, unsigned sort and text offsets. Strict original, native ABI and render callback tests passed, and the installed Quest flow rendered its briefings and reached stage two.

### Briefing resources, dialogs and chapter flow

Typed window ownership preserves modal focus, input, clip restoration, dialog and fade order, and the shared chapter-loss and peer frame area. Strict tests passed. Six stock campaign screen hashes matched through briefing, opening dialog and movement, and the installed Quest flow completed a map exit to stage two.

### Quest message labels and key sprites

The typed packet handlers preserve the original little-endian fields, key masks, localized spell, guide and ability titles, and UTF-16 formatting. Selected strict regression tests and installed Quest gameplay passed. The archived sanitizer child for R306 was excluded from this run after its independent ten-second timeout.

### Quest effect packets and green spark allocation

The typed handlers preserve signed and unsigned wire coordinates, the packed direction, sprite flags, random bounds and lifetimes from the archived C routines. The native build and selected strict regression suite passed.

### Inventory stack migration and active selections

The shared compaction routine preserves row-first moves, the count and unit-code arrays, alternate and selected pointers, and native inventory cell layout. Strict inventory regression tests and installed repair and equipment counts passed.

### Pickup, drop, equipment and charge mutations

The typed paths retain class masks, success and rejection results, charge values, and alternate selection updates. Strict inventory tests and three installed shop repair transactions passed.

### Client inventory reports and player meter state

The shared packet handlers retain the per-opcode record sizes, high-bit net codes, sprite lifetime and meter updates. The strict selected suite passed, including the inventory adapter and packet checks. Installed repair and poison cure flows passed.

### Meter geometry and native bottle callback ABI

The typed tube and bottle draws retain packed colors, interpolation, quick potion slots and floating bars. Native fixture records use the live Go array stride for slot indexing and still compare the per-record ABI. Strict native comparisons passed and the installed poison test confirmed the green, red and blue HUD states.

### Meter and gameplay window construction

The typed constructor preserves side effects, controls, callbacks and initial meter state. The selected strict suite passed. Installed gameplay passed the antidote, Cure Poison and mushroom paths, and the three repair scenarios.

### Multiplayer browser row formatting and event routing

The typed rows preserve the original columns, packed server data, hit geometry, child focus and native callback behavior. Strict native comparisons passed. Installed client joined a separate dedicated server through the browser and moved over real UDP.

### Packed multiplayer details and map markers

The Go detail panel preserves packed masks, stock positioning, image handles and localized game rules. Strict comparisons passed and the installed browser rendered and selected a live server.

### Nearby browser rows and popup ownership

The shared popup preserves stock hit order, child slots, formatting and native callbacks. The nearby native C reference tests and installed LAN browser path passed.

### Quest briefing and score wire records

The Go handlers preserve the three original record lengths, fixed fields and localized service calls. Strict adapter tests passed. Installed Quest displayed and dismissed the post-exit stage score before continuing on the destination map.

### Summon window lifecycle and creature control

The shared cage preserves the native callback identities, slot order, draw colors, control events, and popup ownership. The strict four-package selection passed. Installed Quest cast Summon Wolf, Summon Urchin, Charm and Pixie Swarm, advanced through a stock stage exit and verified pet cleanup after moving on the destination map.

### Gold, identify and automap slot initialization

The typed constructor clears the original grid, preserves the cached thing IDs and initializes the original reserved slots. The strict inventory tests passed. Installed campaign inventory matched the stock utility and storage screen captures.

### Inventory navigation and animation state

The common handlers retain the stock control IDs, scroll bounds, journal offsets and opening and closing frame progression. The selected strict checks passed. Real inventory, stats and journal mouse input produced identical captures to the pre-port build.

### Paper doll body and equipment layer order

The Go renderer retains the original color, layer selection, equipment images and callback return values. Strict equipment checks and the installed five-frame inventory comparison passed.

### Journal entry layout and clipping

The shared draw path preserves localized lines, timestamp order and clip decisions. Selected journal and inventory checks passed and the installed Journal tab was byte-identical to the pre-port capture.

### Player statistic bars, values and weight

The typed stats path retains signed calculations, bar dimensions, localized values and the per-stack weight and capacity results. Strict inventory weight and equipment checks passed and the installed Stats tab was byte-identical to the pre-port capture.

### Item identification and modifier callback ABI

The typed panel preserves raw modifier identities, damage and durability rounding, ammo selection, localization and packed window data. Strict native checks passed. Both installed identification and scrolled-description screens matched their stored references.

### Inventory clipping and status rendering

The shared callback preserves draw order, clip restoration, animated Quest indicators and native image handles. The selected strict four-package run passed, and all five installed campaign inventory captures matched their stored references.

### Inventory pointer capture and drop packets

The typed handlers preserve slot order, capture and release rules, alternate selection, packet payloads and stack split behavior. Installed mouse input synchronized the alternate weapon. Quantity selection, cancel and drop acceptance passed with three byte-identical pre-port screen comparisons and matching counts on both peers of the local session.

### Hover labels and status icon tooltips

The gameplay callbacks preserve the UTF-16 item identity and details, 31 spell flags, six modifier flags and the original Help and Quest targets. Strict tooltip and enchantment adapter checks passed, and installed inventory captures matched.

### Slider widget creation, input and drawing

The typed widget retains native value fields, thumb dimensions, bounds, packed input coordinates, pointer notifications and cleanup. Native widget regressions passed and the installed inventory scrollbar matched its visible-row and clipping references.

### Current weapon HUD and charge rows

The typed meter preserves figure selection, charge animation sequence, alpha, native tooltip addresses and durability thresholds. The strict meter and equipment suite passed and the current and alternate weapon icons matched the campaign reference.

### Inventory window tree and production entry

The Go constructor preserves the identify resource, panel buttons, reserved cells, slider thumb and current weapon HUD. Strict native checks passed. All five installed campaign captures matched, and the stock amount dialog split and cancel sequence passed with exact baseline screen pixels.

### Direct drawing and health feedback

The typed calls preserve legacy drawable identities, transient ray and spark dispatch, polygon colors, and the low-health timer. Native wrappers still supply the ABI checks. The installed Wizard and Quest sessions exercised the shared rendering path.

### Quickbar draw state and command labels

The shared draw functions preserve spell and ability image selection, signed tint channels, key bindings, localized names, and dynamic window lookup. The installed trap tray matched 886 reference pixels in each set and the Wizard book scenario passed its screen references.

### Quickbar slot input and drag ownership

The typed callbacks retain press and release behavior, modal guards, drag ownership, hit targets, ability readiness and talk bindings. The installed game accepted mouse drops into all three trap sets and kept the main row and reserved slots intact.

### Quickbar selector, book and trap controls

The control dispatch preserves native field 92, mouse event counters, tooltip and button resources, and trap unlock feedback. Installed gameplay verified set wrapping, reversed arrows and hiding and restoring the trap tray.

### Quickbar and trap window construction

The typed constructors retain window resources, callback and owner identities, visibility and reserved slot geometry. The installed Wizard and trap tray scenarios exercised the initialized controls through real mouse input.

### Spell book page drawing and reward sprites

The shared drawing paths preserve list and detail geometry, category labels, spell and creature contents, and the legacy particle positions. The installed Wizard briefing, gameplay and book-default screens matched all four stock references.

### Book page input and targeting

The typed callbacks preserve page and list release, tab focus, pointer capture, and ability and spell targeting. The installed game exercised the book defaults and manual preference sequence with real mouse input.

### Book resource and window lifecycle

The Go constructor retains the title font, catalog and page resources, player binding, child ordering and native callbacks. The stock Wizard path opened the book and verified its default and manual preferences.

### Reward state and animation setup

The shared award paths preserve ability state, guide and spell masks, quickbar slot ownership, proximity, and the native spark coordinate and float widths. Stock Wizard and Quest sessions exercised the runtime through acquisition, casting and a stage transition.

### Client packet dispatch and progress payloads

The shared dispatcher retains packet widths, signed controls, payload copies, disconnect guards and native return values. The installed client verified Wizard preferences and trap interactions, then received synchronized summons and pixies and removed them after a real Quest stage change.

### Modifier data loading and effect identities

Both builds register the stock modifier names and typed implementations, including the stock empty effects and the distinct callback identities. On Go 1.27.4 the dedicated executable built with CGO_ENABLED=0 loaded the installed modifier table and estate, accepted a separate client, and served normal play and movement.

### Menu states and multiplayer character setup

The Go state registry preserves IDs, state names, dispatch and the native server-list fallback. The installed CGO_ENABLED=0 client and dedicated server joined over UDP, matched player and drawable netcodes, processed normal movement and disconnected successfully.

### Sentry ray queue and compositing

The typed viewport and ray code preserves queue order, the two compositing passes and the legacy endpoint projection. Six installed-game damage cases exercised the Go-only client. Each rendered 32 beam pixels, synchronized 500 points of damage and cleared its queue and pixels when disabled.

### Center message line order and text

The shared renderer retains expiration checks, ring traversal, UTF-16 text, shadow offsets, color ordering and native fixture callbacks. The message in the installed Warrior minimap capture matched the previous native build pixel for pixel.

### Minimap geometry, layer and marker clipping

The shared renderer keeps the native wall, door, team and marker ordering and viewport clipping. The installed game exercised nine marker positions, produced 381 changed pixels inside the minimap and zero outside, and restored the previous state. The captured frame was byte-identical to the prior native build.

### Client overlay state, dialog and map labels

The typed overlay path preserves pause and menu guards, multiplayer HUD rules, line wrapping and the original font and display coordinates. The installed Go-only client exercised solo briefing and dialogue, dedicated multiplayer and all six sentry cases. Both Warrior minimap captures matched the previous native product.

### Wall clipping, gradients and viewport visibility

The shared renderer preserves signed clip spans, native sprite identities, lighting gradients, floor bounds, and viewport projection. Go-only installed gameplay passed both previous native Warrior captures byte for byte, including walls, floor edges and the minimap boundaries.

### Stock object drop identities and dispatch

The shared registry binds eleven stock drop names to the same Go handlers and keeps the original C addresses for ABI tests. The Go-only client and host loaded the stock handlers and picked up, dragged out, and replicated the same GreatSword world record.

### Monster action lifecycle and dispatch

The shared registry activates all 27 actions and retains native ABI callbacks and the typed fallback order. The Go-only game passed eight stock NPC and monster retreat and periodic food cases. The Wizard chapter transition and gameplay captures matched their original references.

### Pure Go release products

The product builder selects CGO_ENABLED=0 under Go 1.27.4 for the standard and HD clients and dedicated servers. Product verification checks the recorded CGo mode, platform and clean source revision. Native ABI diagnostics retain their CGo product and allocator options. The Go-only desktop loader resolves the documented SDL2 and OpenAL runtime libraries, and Windows archives include the dynamically loaded binaries. The builder tests passed, all four Apple Silicon products ran their help entry points, and Linux and Windows cross-builds produced their platform executables.

### Team roster and objective HUD dispatch

The shared team path preserves roster insertion and membership color updates, the local team highlight, and the absent HUD guard. The Go-only installed game loaded Capture the Flag with both objectives and team markers, completed a FlagBall goal, and verified the King of the Realm crown passed through pickup, rejected inventory drop, and observer-mode release.

### Book window ABI preflight

The native book callbacks check the busy state and input event before reading the window record. The list callback also handles summary events without converting the window to a complete Go record. The retained busy-input C ABI comparison passed with Go 1.27.4, cgocheck2 and checkptr=2.

### Quickbar player argument at the native callback

The quickbar's native entry uses the player pointer at the original ABI boundary. Go window events pass the typed client player to the same handler. All 245 frozen GAME.EXE quickbar cases passed with Go 1.27.4, cgocheck2 and checkptr=2, including the spell cursor order for same-slot releases. The Go-only game also verified real trap slot drag and drop, the three row icons, and HUD restoration.

### Signed visibility edge offsets

The live soft shadow at `498B50` uses a signed one-pixel step on the
minor axis. The previous Go conversion extended the negative Y step
to 4,294,967,295 on 64-bit builds. Three shallow leftward directions
lost nine of the ten gradient lines. The signed step preserves the
original axis choice and the ten alpha values.

Sixteen directions execute in the installed PE32 routine and issue
160 original line draws. The matching pixel regression passes on
macOS ARM64 and Linux 386 under QEMU. The macOS client and renderer
suites also pass the strict pointer checks.

On both stock text editions, chapter one and FlagBall captures show
the same 13 changed frames out of 21. Their changed color channels
darken and their alpha values are identical. The affected screen
references use the verified pixel digests. The two editions pass ten
standard replays for the three chapter one starts, the Conjurer book
defaults, and FlagBall, with 47 explicit screen matches.

### Windows archive startup diagnostics

The Windows AMD64 and ARM64 release jobs at `a1a7dc958` each verified
six executables and uploaded an archive. Both timed out after 25 seconds
in the first debug client's help process. Inspecting both archives
confirmed the matching PE architecture and all three runtime libraries
required by their non-system imports. Local Wine startup stopped at a
Rosetta GDT fault for the AMD64 server and a command-shell timeout on
ARM64. The other five platform jobs completed their build and help checks.
[Windows AMD64 job](https://github.com/hjyoon/opennox/actions/runs/46269035353/job/141365514614)
[Windows ARM64 job](https://github.com/hjyoon/opennox/actions/runs/46269035353/job/141365514542)

Engine `90bf62b81` runs the help checks from a fresh extraction of the
release ZIP and captures output in files. A failing product reports its
loader status or timeout and the end of its initialization log. The
other bundled products each get their own bounded check. The launcher
sets the inherited Windows error mode before it starts any children.
The local archive simulation passes six successful launches and
records separate error and timeout cases while reaching the four
remaining launches.
[Windows process error mode](https://learn.microsoft.com/en-us/windows/win32/api/errhandlingapi/nf-errhandlingapi-seterrormode)
[Native replay](https://github.com/hjyoon/opennox/actions/runs/46271888343)

Both native Windows archive jobs in that replay built and bundled all
six products. The two dedicated servers on each architecture completed
the help command. All four client variants on each architecture reached
the 25-second timeout with empty captured output, including the
initialization trace.
[Windows AMD64 job](https://github.com/hjyoon/opennox/actions/runs/46271888343/job/141374419158)
[Windows ARM64 job](https://github.com/hjyoon/opennox/actions/runs/46271888343/job/141374419103)

Both retained packages contained `sdl2-compat` as `SDL2.dll`. It loads
`SDL3.dll` at runtime, so the PE import scan missed that dependency.
The packaging change at `5fb05968d` explicitly selects the compatibility
library and includes SDL3 and its import closure. Native repackaging of
the retained executables added `SDL3.dll` and `libiconv-2.dll`. All six
products on each architecture completed the help command from an
extracted ZIP without relinking the executables.
[SDL2 compatibility layer](https://github.com/libsdl-org/sdl2-compat)
[Windows AMD64 replay](https://github.com/hjyoon/opennox/actions/runs/46278000047/job/141393538681)
[Windows ARM64 replay](https://github.com/hjyoon/opennox/actions/runs/46278000047/job/141393538674)

The Windows AMD64 and ARM64 jobs also completed fresh builds,
packaging, and startup checks for all six products per architecture
at `5fb05968d`.
[Windows AMD64 fresh build](https://github.com/hjyoon/opennox/actions/runs/46278000046/job/141393534739)
[Windows ARM64 fresh build](https://github.com/hjyoon/opennox/actions/runs/46278000046/job/141393534759)

### Earned campaign replay of the item effect changes

The `a43fd4a31` macOS client passed all 29 individual campaign cases
using earned saves from the original scenarios. Each successful run
preserved the input save tree, data files, and prebuilt client. The
replays included the three previously unverified checkpoints for
Warrior3 Cemetery, Wizard2 Gold Key, and the Necromancer pit.

The Swap replay pauses promptly after observing the reciprocal
exchange. The recovery replay moves into range before using the
earned Chain Lightning and Lesser Heal. Both landing saves passed
the original health, poison, and spider death checks. The two-stage
sequence transferred the newly earned save through the actual menu
and passed on the same client. The two-stage upper cave sequence
also passed the Urchin and mana recovery checks.

The north bookcase replay heals after the original chamber spider
and uses Chain Lightning from the bookcase plate before crossing.
The changed stage passed three independent replays and handed off
a healthy save to the next stage. It checks the original enemy
deaths, bookcase movement, and exact final player resources.

The FlyingGolem replay captures another frame after the final
Chain Lightning input. The golem's native DEAD flag and zero HP
are visible before the game removes it. The four-stage eastern
sequence passed, and the eight-stage north-to-book sequence passed
through the Necromancer pit, book pickup, and mana recovery.

The WarCry replay waits for a living player on the paired elevator
landing in both the server and client. It observes the original
caster before and during WarCry, then moves to the far side of the
landing to observe natural expiry and save. The archived crypt save
and the freshly earned Cemetery save passed on the updated client.
All five campaign sequences passed, covering 18 stage executions
across the five manifests.

The local macOS full suite passed 40 packages. The legacy package
hit a timeout in AddressSanitizer children. A minimal C executable
reproduced the AddressSanitizer startup hang with both installed
Apple Clang toolchains. A separate prepared original-comparison
run reached its 15-minute limit while processing the Go damage
rows. The focused strict native-pointer runs completed.

## GAME4 native ownership and validation boundary, 2026-11-10

The complete 140,091-byte `GAME4.c` baseline remains byte-exact inside one
outer false branch, with its nested guards and between-definition text.
The source map records 140 literal definitions: 120 same-name Go exports,
six thin C ABI adapters, four private Go helpers and ten renamed integrations,
including earlier Go-backed entries. Frozen map SHA-256:
`01aff0e7f2e17a8bfb0a9a624daf5c6910894033b904e007ee9b9525352ba014`.
The separate C data translation unit has ten owners and no algorithms;
typed C storage, services, ABI transport and private references remain.

The 70 support definitions (15 temporary-list, 12 map-object-list and 43 vote;
57 public / 13 private) use a separate denominator. Their 35-name overlap
with the GAME4 inventory is counted once, rather than presented as extra
semantic migration or original-CPU proof.

Native Object, PlayerUpdateData, Player, TradeSession, list/tile and FILE
links retain full-width owners. Packet scalars, 76-byte wire records, float
bits and protection tokens remain fixed-width. Mixed gold/CRC return words
cross C as `uintptr_t` before Go sees them; Go never manufactures a pointer
from a low token. The eight adjacent native gold consumers close 21 old C
gold calls, while the C trade packet branch forwards the actual native formal
owner to the existing 13-subtype Go decoder. Other direct PE32 helper chains
and unobserved mixed shop return values remain outside the claim.

Vote creation caches the target before allocation/reentry and keeps ordered
type/frame/team stores. Bounded 48-byte reward names and zero-initialized
52-byte packet padding are explicit native policies; added invalid-owner or
malformed-input guards do not prove original fault behavior. A declaration-only
Cgo correction aligns the tile-head slot with `nox_tile_coord_entry_t*`,
preserving public Go accessor signatures and algorithm bytes (proof
`35143b5d60030e43bf9cf0bb81ac74a660b0f2e24c14026527d9681ec1bc0a01`).
The fixture allocator constraint correction leaves inputs and assertions
unchanged. Private reference-head accesses now use typed C getters/setters
in the same translation unit; all 70 reference definitions and the complete
header remain exact. The first three failed normal outcomes, including the
third attempt's reference-head link failure, remain in full canonical form.
Across these attempts, 1,115,947,883 verified duplicate bytes were removed;
this is a logical count, not measured physical reclamation.

Normal macOS ARM64 / Go 1.27.3 root qualification passes 1,168 selected
IDs / 253 roots, zero failures or skips, three actual mains and unchanged
source: `8aebba36c2d2807f8d4862ac6214b6c47041595e02fc0b02f63c0f05cfafd272`.
Normal lease (9,063 files):
`b02427194acba9359b1d686272f7e98eb999fe5a973006ae1718b9b882d122ac`.
Strict/highres cgocheck2/checkptr2 also passes the same 1,168 IDs / 253 roots,
with zero failures or skips and three actual mains:
`842d80fdf67b52adf0961d171fcd37b114009a9ec143609ee249c5b640009f9b`. Both profiles use that same full source lease.
The independent selected-tests reader verifies the same IDs, six actual
before-EXEC-preserved mains and canonical records:
`ff11fa89fa9493c45de0f8d00e73397dc1dbcb50695e8f0cb5f0480a60e6c6e4`.
Both clean normal/HD products build and run help with Go 1.27.3 and
`vcs.modified=false`, from implementation commit `c92ed1ede8981adaa824995024aaff31a8cf2eb5`.
Their full clean source lease is
`b397a196f0febb707e730af43e641a5891a8b816f7d6b6565daba9e176be03d1`; independent product Q is
`54c710f07796adcc328e30bf33268f492859623ad61579088a7761de4521611c`.

All eight local product GUI/E2E invocations pass: the four unchanged source
cases in both normal and HD, with natural whole-parent exit 0 in 318.760 s.
Independent GUI Q:
`139d2f732f5328b57836ebf9e6b914f326c3837652a886eaf80b87257cb9c584`. Root actually viewed all
six declared current options PNGs; visual ledger:
`8271573761b2ed6cad56ffab305aaadc1b2984da28e521351f84664cc1db69b4`. Cases without PNGs
receive their controller assertion scope only.

Exactly eight owned raw runtime case directories were removed after full
canonical SHA/CRC verification and actual frame review. A fresh canonical-only
reader passes all eight cases after cleanup:
`64a7445b2180eea8729995e947b013ea8b24e89693b83a3e68c89dbfcb3f96e7`. Original assets
(4,439 files), protected Save files (126), products, goldens and failure
archives remain preserved. This does not establish original pixel equivalence
or post-cleanup inode identity.

CI is unused. These source connections do not supply all-entry original-CPU,
all-gameplay, physical-audio, final campaign or whole-project 100% credit.

## GAME3 native pointer ownership and local validation, 2026-11-10

The exact `GAME3.c` payload is preserved byte-for-byte: 143,656 original
bytes, all 119 definitions and intervening text, including nested guards,
inside one outer false branch. Connections partition into 100 direct Go
exports, 12 thin C ABI adapters and seven private connections using six
distinct Go helpers, including earlier Go-backed entries. The separate seven
C data owners have no functions.
Typed C storage, ABI forwarding and private references remain; cgo remains.

Native window/data, text, selection and callback fields retain full pointer
width and declared owners. The two listbox draw and five radio signatures
are widened together with their native consumers. Scalar clock DWORDs,
opaque image handles and fixed wire fields are not widened as pointers.
Selection shifting uses exactly Count owned uint32 entries; the omitted original
extra read produced a value immediately overwritten by the last sentinel.
This is a native allocation-bound policy, with pinned-owner and actual
guard-boundary controls, not equivalence for an out-of-owner fault.

Source corrections cover radio cached-parent/live-XOR reentry, low-BYTE door
status, pressure-plate activation before width/height RW, signed spark Y, and lazy bounce
frame access after the Z write. Two old declarations now match their actual
zero-argument ABI. Nine older cgo scalar declarations now use the exact
`uint32_t` type of their shared C owner. The macro/function boundary preserves the full callback
and native registry. Undefined old map locals receive explicit zero values;
invalid-input and valid-owner registry limits remain separate policies.

C-owned output and explicit Pin/GC controls exercise the C-to-Go pointer
return boundary. Deferred cleanup releases C data owned by the migrated slider
constructor before its window returns to the pool, with explicit-event and reentrant-disposal
controls. Cleanup state lives in Go side storage; the C-facing window and
GUI layouts remain unchanged.

Both profiles passed with zero failures or skips, local macOS ARM64 / Go 1.27.3 only, with CI unused.
Normal: `866` IDs / `121` roots,
Q `88d1b4f37118919524f367b93faefc7c6c589146920e1f749479a0fa260926bc`. Strict/highres with cgocheck2/checkptr2:
`866` / `121`,
Q `a5d50c4da842d5b6524ae8f3205aa9f643ccee3e6da9afc7aecfd520f7491718`. Both used the exact source lease
`48aac0ba271f1defcfe9017c0fa1c0c7fe42d9802aaaa48a1aa1f10cb8a2c402` and natural terminal records.
The independent selected-tests reader Q is
`75fb624cdee4176b699b01d7f9d57100e61c85fc7513f54c2128539ff41c7036`.
Clean product code commit is
`03568afb8d3a2ffe75a985e9b93649d1b60c290d`; only these two evidence
documents change afterward. Both normal/HD products build and run help with
`vcs.modified=false`; source lease
`5ccb19f29c48bda1032c309dba3a17ec27524dc5f4936597e59e484d07eef605`,
independent product Q
`0f441718cc8fa8947152d8e7345318d9e570e695e00fe5bca49db67ff7fdb274`.

All eight current product GUI/E2E invocations pass (the four unchanged source
cases in normal and HD), with independent GUI Q
`a36f4e773d49c5c590379a7571badfc4d73bb00dd744254dd76fd545065ec3a9`.
Root viewed the six declared current options PNGs; ledger
`0948dc89cd5ca375aad2a911dbd52a83e623f9e164fce273009b5fac125cafaf`.
No visual credit is assigned to cases without PNGs. Exactly eight owned raw
runtime directories were removed after full canonical verification; a fresh
archive-only reader passes all eight,
Q `6cc1bbf9c0cca9652d7b6d60534f33b168f169f46e6115089030355fa75e9c6e`.
All 4,439 original assets and 126 protected Save files remain exact; products,
archives and original goldens are preserved. This does not claim original
pixel equivalence or post-cleanup inode identity.
No all-119 original-CPU, all-gameplay, physical-audio, final campaign or
whole-project 100% credit follows from this source inventory.

## GAME2 native ownership and evidence boundary, 2026-11-10

The source-only v3 audit verifies the complete original 264-definition
`GAME2.c` payload, every body, source order and all between-definition text
inside one outer false branch. Its 262 previously active names have unique
connections: 244 direct Go exports, 13 thin C ABI-to-Go adapters and five
private Go helpers. Two previously disabled definitions are recorded
separately. There are no active algorithm definitions left in `GAME2.c`, and
the new `game2_native_data.c` has no functions. This is a source partition,
not independent behavioral/original-CPU proof for every entry or every path.

The retained native data owners store C-allocated links, windows, strings,
contexts, events and voices at full pointer width. The server-options window
getter reads its actual `nox_window*` owner rather than a low DWORD. Book,
briefing and quickbar class decisions use the existing native player-class
accessor instead of treating the packed player-info member as a cgo field.
Fixed wire IDs/masks and the 200-byte scalar sound record remain fixed-width;
pointer-bearing event/voice structures and their native sidecars are distinct.
Thin adapters handle const or mixed return ABIs without making a Go pointer
from a serialized DWORD. Public pointer signatures were widened where needed;
this batch does not claim an unchanged `GAME2.h` or removal of cgo.

The bounded changed-ABI query checks 37 names. Its four active retained C
consumer calls use typed drawable pointers; no int/LODWORD argument or return
sink was found in that bounded set. Former packed object-message cases 47,
48 and 0xC3 are preserved inactive, while their active C-to-Go bridge checks
one complete 9/11/12-byte message, opcode, callback registration and success
before advancing. High-pointer/canary framing controls are distinct from
selected main receiver/visual-state assertions and from broader dispatcher
or peer/gameplay qualification. External C algorithms outside this query are
not declared ported or pointer-safe by this finding.

Ordinary `nativeAudioFX` remains the production FX owner. The explicit legacy
service registers a real AIL context/bank and owns separate native resources;
ordinary initialization does not automatically duplicate them. Parser taps
run only when the explicit service is initialized, and shared reset/shutdown
preserve the ordinary owner until its own lifecycle closes. New native event
tokens do not enter the old packed voice/device callback path. C-owned
storage stays alive for retained links; controls exposing Go owners pin them
for the C retention interval. Freed-slot return values remain opaque tokens.

Two failures were corrected in production without changing fixed assertions:
zero sample-list lengths now break before touching caller scratch, while
initial empty sound names still write NUL and AUD dot-NUL/tail bytes remain
intact. A stopped owner is now an invalid handle even if generation zero
matches Stop's serial zero. Raw uint32 serial allocation and valid live zero
handles remain unchanged. This stopped-owner boundary, including setting a
handle after Stop, is a native lifetime policy rather than old-C equivalence
for that stopped/invalid domain.

The completed independent normal review checks legacy 773 IDs/40 roots and
main-normal 86 IDs/16 roots, zero failures/skips, against the same 8,997-file
lease. Its canonical ZIP checks stream full member SHA/CRC and preserve
regular bytes and symlink-target bytes without extracting or following ZIP
links. Main PREEXEC/running/terminal events retain the same actual PID and
main bytes. The final all-five reader also independently checks normal versus
highres/cgocheck2/checkptr2 embedded Go 1.27.3 settings. A vanished transient
main path is optional when
the actual retained and output copies are present. The original main-normal
metadata rejection remains exit 1/false; the independent review qualifies
the same execution without a rerun or an invented original driver pass.

All selected test parents have now closed naturally: legacy normal and
strict each 773 IDs/40 roots, main normal 86/16, real-null-OpenAL main 7/7,
and strict/highres main 93/23. There are no failures/skips. The 1,732 passing
profile events include repeated IDs; legacy normal/strict IDs are identical,
and all five source leases are the same 8,997 files. The final independent
all-five review qualifies these actual runs and source/main/strict-metadata
bindings. Canonical archives retain executed mains, available compiler outputs
and profile evidence before exact-owned duplicate cleanup. Byte/SHA/CRC and
symlink-target preservation do not establish inode identity or physical disk
reclamation. Each real-audio profile also preserves the new bridge child's
own PID/main bytes; historical six-child individual PREEXEC credit is still
excluded.
Clean normal/HD products now bind code commit
`35a68f9dbac3f5d37d06bc82d21d708e621a4123`, Go 1.27.3 and
`vcs.modified=false`; both build/help processes close naturally with zero. Independent
product review SHA-256 is
`757fb4849a1ce40142f8518e2a314160bba74628924193965d9a9e113deffdc2`.
Ten unchanged product GUI scenarios (five per product, including advanced
server options) pass. Their independent GUI Q has SHA-256
`2ff2db769a0d1e1cc1fefd42354279241faba4bdb3e3871fda57c28202125f11`.
All34 recorded PNGs were actually viewed by root; advanced-options has no
recorded PNG, and the book images do not prove a complete book-page display.
Ten exact owned runtime directories are removed only after canonical SHA/CRC,
independent controller review and visual review. Post-cleanup canonical-only
verification passes, SHA-256
`7d3f1db0c7805966b31ae949590ea668fa152ad19db11d776daf0943067493ec`.
Mutable files and PNGs remain complete in canonical case archives; immutable
stock map bytes are bound to protected original-map seal references. Original
4,439 assets and 126 protected recovered Save files remain exact. Total removed
logical duplicates across tests/builds/GUI are 4,484,509,207 bytes; no physical
reclamation claim is made. The final documentation commit changes only these
two evidence documents from the code/product commit.

Source facts are in `independent-function-coverage-audit-v1/` (v3 detailed
mapping SHA-256
`d7d41820eb161495f4d8c817597cb1ccda6206adc7307ca31f2301b839057cc2`,
changed-ABI audit
`809f8723fdfb6844ae41eeb687e0f43e5aca4e439d04a67e9f2ed11e15904ad6`).
The completed subset review is
`independent-completed-normal-review-v1/independent-runtime-qualified-v1.json`,
SHA-256 `2312e859c32a8231bfd2cf8cd3474a04af1721a6537872aaf326c2c2f0f546e6`.
Root terminal strict qualification `focus-strict-v1/tests-qualified.json`
has SHA-256 `cec6fe7c357ad136cfb0aadd630e17fe8b9c600b0618f315db0f5d172dd02615`;
`main-focused-v3/main-focused-qualified.json` has SHA-256
`cbbe67065268f9fa08ad6e60f26d64aa122ab0722cbe0fd117b2ddf74f7f73ac`.
Final `independent-all-five-runtime-review-v1/independent-runtime-qualified-v1.json`
is 190,820 bytes, SHA-256
`88e172a53afa26902f5a97412aa96c7f2848cae7916c59cd760309dfffe9a566`.
These findings do not supply all-entry numeric/CPU equivalence, historical
six-audio-child individual PREEXEC credit, physical audibility, broader product
gameplay, final campaign audits or overall project 100%.


## GAME1 support implementations in Go, 2026-11-10

The five remaining access-list support implementations now run in Go: lazy
initialization of both sentinels, native head selection, and the three borrowed
name/serial field accessors. Public C function signatures and nil behavior remain
unchanged; any nonzero banned selector still selects the banned list. Go
`sync.Once` initializes both existing native C data objects before publishing
either head. Their storage, full pointer width and process lifetime remain in C;
no Go heap head or PE32 pointer cell is exposed to retained C links.

The four arithmetic operations already had Go implementations. Their old C
support bodies are now reference-only alongside the preserved algorithms.
All 155 literal C definitions retain their exact definition/body hashes and
source order, and `GAME1.h` remains byte-exact. Only six existing ABI forwarders
remain active in `GAME1.c`; their algorithm implementations are in Go. Typed C
data and ABI forwarding remain, so this does not claim removal of cgo or all C.
This supersedes the nine retained C support implementations described below.

Local Go 1.27.3 validation passes **444 selected IDs across 15 roots in each
profile**, normal and highres with `cgocheck2` plus `checkptr=2`, with zero
failures or skips. Both profiles execute identical IDs against the same 8,946
source files. The new tests exercise actual C exports, nil and high native
addresses, independent C field offsets and canaries, UTF16/serial aliasing,
nonzero selectors, repeated lookup and GC, populated-head preservation, and
existing Go/C list traversal, removal, string consumers and free order.
Existing access-list controls and frozen chat/trig references also pass.
The historical 21,720-ID suites and ten product games below remain historical;
they are not relabeled as fresh full-suite or gameplay runs for this change.

Evidence is under `artifacts/opennox-port-20261110/GAME1-support-native-port-v1`.
`tests-qualified.json` has SHA-256
`aed0fc29dbb475b2361fb06d76e948cb6b28eb786302fafe8ee1e8c04a171afd`;
`support-port-literal-inventory-audit-v1.json` has SHA-256
`6e44c77ab3f48c03aad61c77cb3ea6b778295c12c0bd9a9b552d6a436349cbe6`.
The nine-operation Go mapping is recorded separately. Full regular-file bytes,
executed test mains, standalone compiler-produced executables and available
WORK are retained in SHA/CRC-verified canonical mode archives. Exact owned
runtime/build duplicates were removed after verification. These cleanup records
make no inode, symlink preservation or physical disk reclamation claim.
Original 4,439 assets and 126 Save files match their protected input seals.

Independent focused evidence review is
`independent-tests-evidence-review-v3.json`, SHA-256
`406f6a7fa4ed3ac4ab247be26c3eeb7da5ab0b8e73035bab628731052e95123b`.
It verifies both profiles, main PREEXEC event chains, strict embedded settings,
compiler-produced executable copies, full regular-file archives and the source
checkpoint before the two documentation-only edits. Its first metadata reader
attempt incorrectly required a vanished Go temporary main path; that rejection
is preserved. The corrected reader verifies the actual retained main copies
and event chain. No suite, input, expected value or implementation was changed
or rerun for this metadata correction.

Clean code commit `a0b29529dcb0047077ff68eae2b962650cabc788` supplies the current
normal and HD macOS ARM64 products. Both embed Go 1.27.3 and that revision with
`vcs.modified=false`, and their build and help processes exit naturally with
zero. Product qualification `products-qualified.json` has SHA-256
`2026f7c888171a3bfe5b20b0944bd241a7770078cf225fcc6f9c51fae3d57f1a`.
Independent product evidence review
`independent-products-evidence-review-v1.json`, SHA-256
`038634b3dfc32b47b1726f39a877b8a5482e2232dd978ffcdcbd1a2fc13ed0fc`,
confirms complete product bytes, PREEXEC archives, independently read embedded
build settings, natural build/help termination and canonical regular-file
preservation. The later final documentation commit changes only these two
evidence documents relative to the code/product commit.

| Product | Bytes | SHA-256 |
| --- | ---: | --- |
| Normal | 68,356,594 | `dd543831240a5e2bfe15db4ef1443bb141a67eb7cf1597882ebddd4cb1727898` |
| HD/highres | 68,472,226 | `d6267a7c537e7cead7b91f1e4d1de6f0e8815e786368f05152bf4df6597d1da3` |

All four test/build modes are canonicalized and their 12 exact owned duplicate
subtrees are removed, totaling 1,082,741,210 logical bytes. Current products and
full PREEXEC product copies remain available. A final fresh check after both
products and cleanup again verifies all original 4,439 assets and 126 Save
files against the protected seals. Build/help checks add no new gameplay or E2E
coverage, and physical disk reclamation remains unmeasured.

Whole-project pointer/call-graph coverage and the existing campaign, UI and
physical-audio completion gates remain open. This closes the selected GAME1
support implementation work, without an overall project 100% claim.

## Remaining GAME1 non-sub native ownership, 2026-11-09

The additional GAME1 port comprises head/settings21, world/player23,
thing-parser10 and diagnostics2. All 155 literal C definition/body hashes and
source order remain exact, with the 56 replaced bodies retained under `#if 0`;
the public header remains unchanged. The retained15 audit classifies six existing
Go ABI forwarders, five real typed access-owner/field helpers and four numerical
support helpers. No pointer-to-DWORD reconstruction was found within those
15 definitions. This finding covers the selected definitions and consumers,
rather than every call graph or macro configuration.

The complete literal inventory partitions into **146 Go entry connections**
(137 direct public Go exports and nine C ABI forwarders) and nine C support
helpers. The earlier three map-mode Go exports and four named ABI forwarders
are counted once alongside the 83 sub_ and 56 additional entries.

Native pointer ownership and serialized scalar storage remain separate:

| Boundary | Native representation | Fixed scalar/record representation |
| --- | --- | --- |
| Players, objects, teams and modifiers | Existing typed owners and full links | Masks, IDs, coordinates and counters keep declared widths |
| Secret-wall and access lists | Actual C/native head owners, native Next, typed fields | Named scalar fields remain DWORDs; no PE token becomes a host pointer |
| Tile allocation and lookup | Full row pointers, actual immutable capacity owner; checked C/Go cell layout | Cell scalar fields remain fixed-width; missing-map transition policy stays explicit |
| Tile/edge definitions | Checked native TileDef and edge-image pointer sidecar | Variable on-disk BYTE/WORD/DWORD parsing is distinct from EDGE's packed legacy memory-record stride60 and its native image pointer sidecar |
| Settings and status | Actual C dirty/flag symbols and native memory owners | 58-byte settings records and seven-byte status packet stay fixed |
| Memory diagnostics | Native pointer side slot, two pointer roles and named node fields | Three node DWORDs; 1,024 output rows of80-byte name plus DWORD count |

Typed C callback bridges preserve full function and argument addresses. Go
allocations exposed to C are pinned individually while retained; saved C heads
are restored before unpinning. C Free applies to C-owned controls. High-address,
layout, whole-region canary, callback-order and GC assertions are source-bound
checks; actual execution and strict-mode qualification are recorded below.

The parser cursor uses native data/current/end pointers and signed32 sizes.
Zero-sized reads do not manufacture pointers. Short or inconsistent streams,
invalid fixed names and negative signed block skips fail through declared
native policies, preserving completed effects. Audio validates a whole serialized
record before entering the unchanged external C audio helper. RGB policy supplies
three actual serialized bytes to the existing color endpoint; old uninitialized
stack bytes are outside comparison scope. Unsized caller-buffer ABIs retain their
caller-capacity requirement. Map-basename bounding/nil protection is also an
explicit native policy rather than evidence for executing old C undefined behavior.

The native debug head is a memmap pointer side slot, not a DWORD reinterpretation.
The source audit found no active producer; valid native controls supply actual
linked allocations. Cycle/overcapacity/unterminated-name handling bounds output,
with DWORD count wrap retained and the actual C qsort/raw SUB32 comparator kept.
Trig owns table writes/control/conversions in Go while retaining C sin/acos.
The 49,152-byte reference tables and flag cases are finite tests, not all floating
point environments or arbitrary input equivalence.

The before-port diagnostic baseline covers20 selected IDs. Private exact-body
current-C references cover54 definitions, comprising21 settings,23 world and10
parser entries, on their defined input domains. They supply separate reference
and ownership checks, not all56 original PE CPU equivalence or fabricated
pointer-truncation crashes for bodies already using native C pointers.

Go 1.27.3 local macOS normal and strict/highres each pass **21,720 selected
IDs**, with zero failures or skips: all prior 19,555 IDs plus 2,165 additional
IDs, including the two existing trig roots. Strict compiles highres,
`cgocheck2` and `checkptr=2`. All 8,944 source files remain exact across both
profiles, and all six actual mains retain their full bytes before execution.
Compiler-produced executable bytes are also preserved before wrapper return;
these records do not establish actual C test-child PIDs or invocation counts.

Independent source-bound qualification is
`actual-nonsub56-source-bound-qualified-v2.json`, SHA-256
`e9d69f9d376cecd9408b809565b58536482e32531a742d282d873099e6e5a7e7`.
The canonical MODE-archive reread also qualifies:
`actual-nonsub56-canonical-source-bound-qualified-v2.json`, SHA-256
`3e166e0c547cb7024f1566e39a4f9e6a70495c29d6f80be19d2b810b2db988f0`.
Its scope is transport and source-bound assertions; all56 original CPU
equivalence, independent recomputation of every numeric array and
recertification of all historical raw corpora remain unclaimed. Archive
qualification alone supplies no duplicate-deletion completion claim.

Clean code commit `803a3ba5e07dbc69b8ce91199e8c0f89d659044e` supplies both
normal and HD macOS ARM64 products with Go 1.27.3. Each embeds that exact
revision and `vcs.modified=false`, and each build/help process exits naturally
with zero. Product SHA-256 values are:

| Product | Bytes | SHA-256 |
| --- | ---: | --- |
| Normal | 68,338,850 | `ac308f53a66e1dde994ff8720f08375182630f4dc33ef3e892a8e3822f81e20c` |
| HD/highres | 68,470,994 | `670f7aeb7a1ac4c139e3735c070fe788a93981e7cb8e6f1ce6f2bb25ab735706` |

The independent two-product qualification is
`actual-nonsub56-clean-two-products-independently-qualified-v1.json`, SHA-256
`3a8b86a1fdda57c6768be7037a5351c3dc6254984a5ea176ab621bb139ffdf4f`.
It verifies both complete PREEXEC product archives, embedded build settings,
actual build/help records and the clean source binding to the tested native
epoch. The 4,439 original assets and 126 original Save files are verified
unchanged. This code/product commit is separate from the later final evidence
documentation commit; build/help qualification adds no gameplay coverage.

The normal/strict qualification verifies source-bound assertions and evidence
transport; legacy all-entry raw comparison qualification remains false.

All ten local repair/rejection/quantity/equipped/hearing games have same-PID
product PREEXEC preservation and natural zero exits. Independent qualification
`actual-nonsub56-products-and-ten-games-independently-qualified-v2.json` has
SHA-256 `1b82981d4e932e3cc9a192e619fb8ab96aa60c550729653c915f79f7ecbb0cab`. It
verifies eight sale sound-307 events, twenty prepared hearing conditions, eight
native turns and twelve negative controls; default-NPC and physical-speaker
credit remain open.

All 56 current capture paths close over 34 distinct encoded PNG streams: 16
current original-resolution actual views, 39 prior exact-byte aliases and one
current exact-byte alias. Visual ledger `root-current56-visual-ledger-v1.json`
has SHA-256 `298de3f52f5bad9cd8084a4ed58dcf17b41c0760e5a33a0cecdd4699261a44e3`.
The known MISSING shopkeeper heading and right clipping remain open.

Complete native MODE/available-WORK data, executed mains, compiler outputs,
failure records, baseline evidence and both products remain preserved in
verified canonical archives. Only exact owned duplicates were removed: 12
focused paths (777,505,233 logical bytes), 12 full-native paths (2,154,842,238
bytes), four baseline paths (430,714,859 bytes), two owned product-build WORK
directories, ten E2E runtime trees and 56 temporary PNGs (1,466,323,082 bytes).
Full inode/stat/SHA lists are compressed inside ZIP manifests. Removal receipt
`actual-root-nonsub56-owned-cleanup-receipt-v1.json` has SHA-256
`7564802e8c8ec9933e26af7dce28d62c457792a64b31c2d141c12d6050f409a3`. Original
4,439 assets, 126 Save files, products and canonical archives remain exact after
removal. Physical disk reclamation is not measured.

The selected GAME1 textual inventory is completely classified: 146 Go entry
connections and nine C support helpers. Whole-project100 remains unestablished. The retained15
audit separately queues the complete active GAME3_2 `4D8D40` ABI/object-update-
player/team chain for a later whole-entry audit; no isolated two-cast patch or
current runtime traversal is inferred. Campaign, default NPC hearing, physical
speaker fidelity, arbitrary corrupt-pointer safety and old raw-corpus
recertification remain outside this source-bound closure.

## All remaining GAME1 sub_ algorithms, 2026-11-09

The final 33 algorithms in the retained `GAME1.c` `sub_` inventory now use Go:
four title lookups, twelve settings entries, eleven access-list entries and six
team entries. The same denominator is **83 Go connections, zero remaining C
algorithms**. Seventy-eight use direct public Go exports; five keep C adapters
with only typed/const ABI forwarding. All 83 old definition/body hashes, their
source order and the complete public header remain exact. This selected set
excludes other C entry names, files, preambles and macro configurations.

The four title lookups now read localized UTF-16 at +0 and preserve the char key
at +4, DWORD mask at +8 and 12-byte row stride. Native pointer side slots retain
full addresses. Both real C loaders (`4158C0`/`415D50`) delegate to the same Go
loader as startup, removing their pointer-to-DWORD writes. The old native-C
loader diagnostic deliberately transports a key pointer across an unused mask
slot; it is preserved as a controlled bug observation, not a valid production
packed-row equivalence or a fabricated crash for already-native entry pointers.

Settings use the original 58-byte raw records, actual C global owners, signed
char promotion and full DWORD masks. Access nodes use the C sentinel owners,
native-width links, exact name/serial fields and the existing truncated-32-bit
clock boundary before uint64 expiry arithmetic. Team traversal uses typed
native object/player/update/team links. C object size is the shared prefix;
two Go-only handles follow it. Nearest-team math retains precision53/chop,
unordered comparisons and ties; team packets preserve all 18 prefix bytes,
UTF-16 bytes and low-BYTE length behavior.

Before-port C references and the frozen nearest-team original corpus remain
preserved. The separate title seal executes 64 original calls over two controls:
six roots/406 bytes plus the actual C-locale helper/223 bytes, 60 returns and
four nil-read faults. All 160 root instruction starts complete in both controls.
Nil-query zero and the current `416690` no-op remain separately declared native
policies. No full helper-branch or all33 original CPU equivalence is inferred.

Normal and strict/highres Go 1.27.3 each pass **19,555 IDs** with no failures or
skips: all preceding 18,938 plus 617 new IDs. Strict compiles `cgocheck2` and
`checkptr=2`. All 8,912 source files remain unchanged across the combined parent,
and all six mains have full bytes preserved before execution. Independent
qualification SHA-256 is
`7a85968a24532c05ce5c6f27a5386a231ee314a1be6634e1559ea65cdfb7e5a4`.
It verifies source-bound assertions and transport, not all per-call raw numeric
arrays, private native state or old corpus recertification. The compile/layout
test-only failures remain preserved alongside the passing focused attempt.

Clean code `b1ade25b23ec` supplies the normal/HD macOS ARM64 products with
Go 1.27.3, embedded `vcs.modified=false` and natural zero build/help exits.
Independent two-product qualification SHA-256 is
`dd37b75d48c7f2e78b48583cde37d5ca4194d33239518f410abef4945101c84a`.
The later documentation update does not replace this code/product source binding.
All ten actual shop/hearing games have same-PID product PREEXEC preservation
and natural zero exits. Independent product/game qualification SHA-256 is
`183eb09c00714c083cec271235bc12fbf70a92a0b90ec85a1f5e94b4786c3bb5`.
It verifies eight sale sound-307 events, twenty prepared hearing conditions,
eight native turns and twelve negative controls. All 56 capture paths have
actual-view or exact encoded-byte alias closure over 32 distinct PNG streams:
thirteen current actual-view paths, forty prior-view aliases and three current
aliases. Known MISSING shopkeeper heading and clipping limits remain open.

Validation stays local to macOS; no GitHub CI is queried, awaited or downloaded.
Complete native MODE/available-WORK evidence, executed mains, current products
and canonical failure/success archives remain preserved. Only byte-verified,
owned duplicates were removed: nine focused paths, ten full-native paths,
ten game runtimes and 56 temporary PNGs. Both large metadata JSON files retain
their whole bytes in a verified ZIP; the redundant raw files alone were removed.
Original 4,439 assets, 126 Save files, products and all canonical archives remain
exact. These diagnostics add no all33 original CPU equivalence, all-entry raw
array recertification, entry-specific gameplay, default NPC hearing, physical
speaker or nine-cell campaign credit. Other pointer graphs and campaign final
audits remain open; overall 100% is not established. The older 50/33 counts
below describe the preceding checkpoint.

## GAME1 startup, pause and comparator entries, 2026-11-09

`sub_4134D0`, `sub_4137E0`, `sub_413890`, `sub_4138E0`,
`sub_413900`, `sub_413920`, `sub_4139B0` and `sub_413F60`
now use Go algorithms with unchanged public C signatures. The retained old eight
C bodies already used native pointers; this migration supplies no fabricated
pointer-truncation negative control. Their original bodies and public header
remain exact, with only eight literal `#if 0` wrappers added to GAME1.c.

The C DWORD globals 251708/712/716/720/744 use actual symbol addresses, not
same-offset memmap shadows. Scratch 251740 and buffer 251636 retain their real
memmap owners. Scalar accesses stay BYTE1 or DWORD4. Focus callbacks remain
typed `void (*)(int)` addresses in the existing native C registration arrays;
no original PE callback DWORD is manufactured into a Go pointer. The const C
qsort adapter passes both full pointers to the private Go export. Its 84-byte
record still has a DWORD at byte 80: pointer width does not expand this scalar
layout. The two ordered reads return raw SUB32 wrap, without sign normalization.

Before R installation, 535 frozen inputs produce 1,070 independently checked
original rows over both controls, covering all 302 bytes and 87 starts. Both pure
helpers execute actual guest instructions. Music's external tail host return is
separate from a real original RET. Forty-six native old-C positive controls pass.
Current four-global startup and disabled two-BYTE/nil CD policies are explicitly
separate from the original fifth clear/helper and drive suffix behavior.

Normal and strict/highres Go 1.27.3 each pass **18,938 IDs**, preserving the old
17,854 regression IDs and all 8,883 source files. All six actual mains are saved
before execution. Independent new-family checks verify each profile's 1,070
calls: 162 compatibility-policy calls plus 908 core calls against both controls,
1,816 original comparisons, 690 core returns and 218 read faults. Four full data
pages, independently initialized BEFORE bytes, complete native operand metadata,
ordered reads/writes/service effects, packet consumption and full callback/string
role words are checked. Defaults, pinned Go owners, GC, observer reentry and
larger-page canaries have passing source-bound assertions; separate raw default
or GC-event logs are not retained. Per-call PID/main-SHA/child-Wait receipts,
physical fault-PC/nil-EA/private register/stack equivalence and window-focus
dispatch are not claimed. The old memdump/qsort parent pointer graph remains open.

Qualification: `actual-next-eight18938-independently-qualified-v1.json`, SHA-256
`830928063b3615df579c8e46f8c254b2a570b357e27fb5c54a1f752118a66632`.
The retained source inventory is **50 Go connections and 33 C algorithms out of
83 definitions**; all old body hashes remain exact. Older regression PASS is
separate from recertifying all older raw numeric corpora. Test-only import and
JSON decoder failures and the explicitly interrupted failed strict attempt are
preserved.

Clean code `62036a0a9` also qualifies both Go 1.27.3 macOS ARM64 products and
all ten normal/HD shop/hearing games, with actual product PREEXEC bytes and
natural zero parent exits. Independent product/game qualification SHA-256 is
`6956a141743cb841979712095fd464d6b31c7bfbc6a57a110e2e34f51f73bd6d`.
Twenty prepared hearing conditions include eight native turns and twelve
negative controls; eight sale sound-307 events use the OpenAL null sink.
All 56 captures have actual-view or exact encoded-byte alias closure. These
diagnostics do not prove default NPC settings, physical audio, execution of all
eight raw entries during gameplay or campaign completion. Known shopkeeper
heading/clipping limitations remain. Original assets/Save, references, products,
executed mains and failure/success records stay preserved in canonical storage;
only verified owned duplicates are removed. This final evidence update changes
the two documents only; 33 C algorithms and overall 100% remain open.

## GAME1 tile-list entries, 2026-11-09

`sub_411350`, `sub_4113A0` and `sub_411490` now use native Go algorithms
through their unchanged typed C signatures. Four node scalars remain int32;
Next stays a full native pointer at offset 16 (ARM64 node size 24). XY is
exactly two DWORDs. Variation is read before Edge, the actual 490 and 3A0
bodies execute in order, Value is lazy, and Next is read last. Aligned Go
pointer slots use typed loads; unaligned foreign slots use native-width
`memcpy`. No DWORD is reconstructed as a Go pointer. EDGE uses its actual
60-byte BYTE-table owner, distinct from the native TileDef array.

Before implementation, 1,049 frozen inputs yield 2,098 independently qualified
original rows across two FPU controls, covering all 412 bytes and 180 instruction
starts in both controls. All three original bodies, their internal CALLs and
the 48-byte switch table are sealed; no host branch/return model substitutes
for these helper bodies. Nine actual old-C positive controls pass separately.
The former C already had typed native pointers, so no new truncation crash is
claimed for this algorithm migration.

Go 1.27.3 normal and strict/highres each pass **17,854 selected IDs** with no
skips or failures, retaining all preceding 15,728 IDs. The complete 8,872-file
source lease remains exact throughout both profiles, and all six actual mains
are retained before execution. Independent raw comparison checks each
profile's 2,098 Go/C calls against both original controls, including independent
input/original BEFORE reconstruction, full native pointer identities, every
bank canary, ordered reads/real helper returns, input consumption and AFTER.
There are 1,602 primary returns and 496 primary read faults per profile.

Ten native-width controls include eight actual unfinished PTR8 reads across
20–23-byte node guards; they earn no complete-original prefix equivalence.
Eight default, four pinned-Go and four reentry calls bring each profile to
2,124 calls and 4,232 original-control comparisons. Sixteen individually pinned
owner operations and 124 forced GCs are source-bound controls, not separate
raw GC-event logs. The initial independent reader's empty-trace rejection is
retained; its format-check correction changes no engine, input or reference.

Qualification: `actual-tile-list-three17854-independently-qualified-v2.json`,
SHA-256 `2000cdc42a7a38c3a9decc1ad8a75f3e19d9e1d22f929af4df9374d98523cec7`.
All 83 former C definition/body hashes and the public header remain exact.
The static inventory has **42 Go connections / 41 remaining C algorithms**.
Next entries begin `4134D0`, `4137E0`, `413890`; removed installation-drive
fallback/state policy and native focus dispatch require separate review.
The exact clean implementation `954abbf97` subsequently builds normal/HD
Go 1.27.3 products and passes all ten existing shop/hearing product E2Es.
Independent product, raw/canonical log and 56-frame checks qualify; current
products and every executed main remain preserved. Eight native test/WORK
trees, ten E2E trees and 56 temporary PNGs are removed only after complete
canonical-byte and fresh-identity checks. Original 4,439 assets and 126 Save
files remain exact. Details and hashes are in the completion document.
Physical fault-PC/nil-EA/private stack/GPR/FPU equivalence, partial pointer
writes, full caller/gameplay, physical speakers, the prepared shopkeeper
heading/clipping and nine chapter 1–3 final audits remain separate gates.
Overall porting remains incomplete.

## GAME1 SecretWall list entries, 2026-11-08

`sub_410550`, `sub_410730` and `sub_4107A0` now execute native Go
algorithms through their existing C signatures. Next, Wall, the actual C head
and returned references retain full pointer width; wall ID remains an unsigned
WORD and the other record scalars remain DWORDs. Lookup retains the second
Wall read on success. Clear caches Next before Free and clears the head at
the end. Remove caches the live-head reload before Next and unlinks before
Free. The former C bodies already used native pointers: this is an algorithm
migration, without a new pointer-truncation defect claim.

Before implementation, 273 independently frozen inputs produced 546 actual
original records in two FPU controls: 408 returns and 138 protected read
faults. All 189 function bytes and 75 instruction starts are covered in both
controls. Eight CALL sites remain declared First/Next/Free boundaries; the
three helper bodies receive no original execution credit. Nine actual
standalone old-C positive controls pass separately.

Go 1.27.3 normal and strict/highres each pass all **15,728 selected IDs**
across three packages, with no skips. Whole-source leases contain 8,861 files
and remain exact before and after both profiles. A separate reader compares
1,092 actual Go/C corpus calls per profile with the matching original control:
816 returns and 276 read faults. It independently reconstructs native BEFORE
fields and canaries, checks ordered operands and full service pointers,
actual base/offset/effective addresses, consumed and unused inputs, and all
six native AFTER banks. Eighteen extra calls cover actual production-head
defaults, pinned Go owners and observer reentry; ten individually pinned
owners and eighteen forced GCs are exercised per profile.

For 148 returned remove calls per profile, original post-Free EAX remains
raw diagnostic data. The current typed-C cached removed-pointer return is
checked separately against the observed Free argument. A Free DWORD is never
converted into a native pointer; all ordered effects and final fields remain
compared. Individual injected service/stimulus writes are source-bound and
corroborated by consumption, following reads and AFTER, rather than separate
write events.

Independent qualification is
`actual-secret-wall-three15728-independently-qualified-v2.json`, SHA-256
`a8f494da86413d59632581cd8178947e07b84c43b032fb47eff21b8bdc082a3d`.
The earlier reader's missing historical negative-record reference remains a
retained rejection; its explicit historical-reference correction changes no
game code, native comparison or original fixture.

The exact 300-, 346- and 554-byte former C definitions remain under three
`#if 0` guards; the public header and all 83 retained definition hashes are
unchanged. GAME1 now has **39 Go connections and 44 remaining C algorithms
out of 83 definitions**. Next source-order entries are `411350`, `4113A0`
and `411490`. Native fault-PC/physical nil-EA/private stack/FPU equivalence,
partial pointer writes and shifted/cross-kind aliases remain unqualified.
The parent WORD discrepancy, `4E2220`, the separate `418AE0` high-bit key,
shopkeeper heading and nine chapter 1-3 final audits remain open. Overall
porting is incomplete.

## GAME1 wall attachment and NPC damage, 2026-11-08

`sub_410390` now executes in native Go through its existing C entry. It
keeps the drawable and wall references at full pointer width, while the
original coordinate pair remains exactly two signed DWORDs in eight bytes.
The drawable pointer store, cached flag byte, live coordinate queries,
polygon byte and final wall byte retain their original order. The complete
567-byte former C definition stays under `#if 0`; the public header and all
existing original fixtures remain unchanged.

Before implementation, 375 independently frozen inputs produced 750 original
records across two FPU controls, covering all 145 bytes and 57 instruction
starts: 626 returns and 124 protected read faults. Each normal/strict profile
compares 1,500 actual Go/C calls with the matching original control: 1,252
returns and 248 read faults, including ordered scalar/full-pointer accesses,
current eight-byte query coordinates and complete mapped AFTER/canary banks.
Fourteen extra default-service, observer and pinned-Go calls exercise 36
forced GCs per profile. External helper bodies, physical fault addresses/PCs,
private stack/FPU state and shifted/partial-pointer alias domains receive no
new equivalence credit.

The map-transition `IndexObject` nil dereference at the former line 308 is
reproduced with an outside-grid collider before the fix. Collider bounds are
now intersected with the finite AI grid without turning an empty intersection
into a border obstacle. Invalid point markers and waypoints are skipped;
valid overlaps and iteration behavior remain. All 1,045 selected AI-path IDs
pass in both modes, including the unchanged existing original corpus.

The reported NPC1343/Pixie672 IMPACT shape has a pure missile as both source
and weapon, with no unit update. It now enters the existing NPC case-11 tail
instead of reporting an unsupported shape. That shared NPC case-3/11 tail
also follows the original toward-zero amount/carry/Quest conversions; the
global rounding helper is unchanged. The old nearest-rounding carry assertions
now look up unique rows from the unchanged SHA-pinned 6,622-row original
numeric fixture. Twenty-two new Pixie IDs and 87 related existing IDs pass
in both modes, including actual collision-to-HP/attribution integration.
Original whole nonnil caller execution is not inferred from numeric fixtures.

Go 1.27.3 normal and strict/highres each pass all 14,625 selected IDs across
three packages with no skips. The source lease is byte-exact before and
after both modes; a separate data reader verifies actual retained executions
and raw comparisons. Earlier compile and functional failures remain retained
as failed epochs. GAME1 has **36 Go connections and 47 remaining C algorithms
out of 83 definitions**, with every retained definition hash unchanged.
Next source-order entries are `410550`, `410730` and `4107A0`.

The parent WORD fault discrepancy, `4E2220`, the separate `418AE0` high-bit
key issue, shopkeeper heading and all nine chapter 1-3 final audits remain
open. These scoped checks establish neither full gameplay completion nor
100% porting.

## GAME1 eligibility entry, 2026-11-08

`sub_40AA70` now executes in native Go through the existing
`int(nox_playerInfo*)` C ABI. Cached info/player identities retain full pointer
width. Info BYTE52 is distinct from the other settings getter; player status,
team key and iterator state retain DWORD reads at named native offsets 4976,
2072 and 2144. The lazy global read, cached key, two independent Check96 calls,
two unsigned low-AL results and signed count/limit comparisons preserve the
original order. The iterator now uses `int32(raw) > 0`, correcting the former
C unsigned comparison for high-bit state words. The former C entry already
used native pointers; this is an algorithm migration and a signed-comparison
fix, without a new entry-pointer truncation claim.

Before implementation, 662 independent inputs produced 1,324 qualified
original records in two FPU controls: 1,286 returns and 38 read faults. All
346 bytes and 127 instruction starts are covered in both controls. Eighteen
call sites remain external boundaries; their eleven helper bodies receive
no original execution credit. Expected original rows never enter native
workers.

Go 1.27.3 normal and strict/highres each pass 11,955 selected test IDs and
three packages. An independent reader verifies 2,648 actual Go/C corpus calls
per profile against the corresponding original control-word record: 2,572
returns and 76 read faults. Full int32 return bits, ordered BYTE/DWORD loads,
service words/arguments/full pointers, input consumption and every mapped
native AFTER/canary byte agree. Ten additional linked-default/pinned-Go calls
pass, including three individually pinned Players and eighteen forced GCs
per profile. Default controls use the actual production global, C AL bridge
and separate C limit symbol; these extra results are source-bound assertions,
not invented raw default-service traces. Whole-source snapshots before and
after both profiles match exactly.

The exact 1,351-byte former C definition remains under `#if 0`, with the public
header unchanged. Current GAME1 accounting is **35 Go connections and 48
remaining C algorithms out of 83 definitions**; all 83 retained definition
hashes remain exact. Next source-order entries are `410390`, `410550`,
`410730` and `4107A0`. The clean `34916ce3a` normal/HD products build and pass
help checks; they precede this entry and provide no new-entry gameplay credit.
Native physical fault-PC/nil-EA/register/stack/FPU equivalence, original
external helper bodies, the separate high-bit key issue in `418AE0`, `4E2220`,
the parent WORD discrepancy, the missing shopkeeper heading and all nine
chapter 1-3 final audits remain open. Overall porting is incomplete.

## GAME1 sudden-death entry, 2026-11-08

`sub_40A970` now executes in native Go through its existing `void(void)` C
ABI. Cached player identities retain full pointer width; the status read is
a DWORD with mask `0x100`, using native offset 4976. Four production C state
cells and the Go frame counter retain the original store and service order,
including the final game-flag clear. Default FPU control is `0x0E3F`, with
`0x023F` also checked. The exact former C definition remains under `#if 0`;
the public header is unchanged. Its former typed pointers were already
native-width, so this migration does not establish a new truncation bug.

Before implementation, 403 independent inputs produced 806 qualified original
records in both FPU controls: 784 returns and 22 read faults. The seal includes
the 140-byte caller and actual 17-byte `419A70` conversion body, 47 instruction
starts in total. Each normal/strict profile executes 1,612 Go/C corpus calls
against the corresponding original control-word records. Ordered reads,
service words, converted integers, complete mapped AFTER banks and canaries
agree. Eight additional default-path/pinned-Go calls pass, with 36 forced GCs
and 32 witnesses of actual production C cell pointers per profile.

Go 1.27.3 normal and strict/highres each pass 9,294 test IDs and three packages.
Independent readers bind actual executable bytes, bounded child Wait records
and raw observations. Expected original rows are never sent to native workers.
Of 3,224 intermediate float-store pairs per profile, 3,172 match bit for bit;
the other 52 differ only in private NaN sign/payload. Every non-NaN store and
every public converted integer matches. Private NaN payload, physical x87
register/stack/status, native fault-PC and nil effective-address equivalence
remain unqualified. No reference bytes or assertions were changed.

The first build failed on an unused import in the new test. Its full failure
record remains preserved, with zero legacy/native entry execution credit.
The successful retry removes only that unused test import.

At that checkpoint, GAME1 accounting was **34 Go connections and 49 remaining C algorithms
out of 83 definitions**; all 83 retained C definition hashes remain exact.
Next is `40AA70`: the original signed `field_2140 > 0` predicate differs from
the current unsigned C comparison and is awaiting original boundary-input
verification. The clean `552cf07ce` products already pass ten local shop/hearing
scenarios; those products precede this new entry and give it no gameplay
credit. Original external helper bodies, `4E2220`, the parent WORD discrepancy,
the missing shopkeeper heading and all nine chapter 1-3 final audits remain
open. Overall porting is incomplete.

## GAME1 info and active-player entries, 2026-11-08

`sub_40A740` and `sub_40A770` now execute in native Go through their existing
C ABI. Info, player, unit, update and opaque team identities retain full
pointer width. The original cached-info-before-flag order, BYTE status/index
loads, lazy engine-flag DWORD read and fresh global unit scan for each team
are preserved. No team-membership filter is added. The previous C definitions
already used native pointers; these are two algorithm migrations, rather than
two newly discovered pointer truncations. Their exact bodies remain under
`#if 0` and public headers are unchanged.

Before implementation, 394 independent inputs produced 788 qualified original
records in two FPU modes: 652 returns and 136 read faults. The complete caller
bodies cover 230 bytes and 85 instruction starts. Each normal/strict profile
makes 788 actual Go/C corpus calls and 1,576 comparisons with those records.
Ordered reads, raw service words, full relocated pointers, aliases, guarded
prefixes and whole mapped native AFTER/canary banks agree. Thirty-four separate
default-path and pinned-Go calls also pass, including actual player/unit/team
iterators and 64 forced GCs per profile. The total is 822 new entry calls per
profile. Go 1.27.3 normal and strict/highres each pass 7,671 test IDs and three
packages. An independent reader verifies actual main bytes and bounded child
execution records; original expected rows are never sent to native workers.

At that checkpoint, GAME1 accounting was **33 Go connections and 50 remaining C algorithms
out of 83 definitions**. All 83 retained C definition hashes remain exact.
Next source-order work is `40A970`, with its distinct DWORD status bit and
actual x87 store/conversion boundary, followed by `40AA70`. Physical fault-PC,
nil effective-address and native register/stack/FPU equivalence remain
unqualified. External service bodies, the retained `4E2220` traversal, the
parent WORD discrepancy and the nine chapter 1-3 final audits remain open.
The clean `2c0e65c2a` products pass ten shop/hearing scenarios; those products
precede these two new ports and supply no new-entry gameplay credit.

## GAME1 timer and setting entry follow-up, 2026-11-08

Ten additional algorithms now execute in Go: timer entries `40A1F0`,
`40A230`, `40A250`, `40A310`, and scalar entries `40AA00`, `40AA20`,
`40AA30`, `40AA40`, `40AA60`, `40E090`. Native scalar cell pointers exceed
4 GiB. The timer clock retains all 64 bits; deadline stores remain separate
low then high DWORD writes, and the live selected limit remains a BYTE read
after the clock. Public C widths are checked at compile time. These scalar
migrations do not imply ten pre-existing truncated pointer arguments.

The 172-byte/60-instruction original timer callers have 2,246 qualified
recordings from 1,123 inputs and two FPU controls. Per normal/strict profile,
2,246 Go/C corpus calls match both original records 4,492 times, including
ordered scalar/service observations and all 140 state bytes. Eight separate
default/reentry calls also pass. The six settings callers have 75-byte/
22-instruction static seals and 224 actual Go/C comparisons with the exact
preserved compiled C6, plus fourteen order/alias calls. All 104 state bytes
and the actual independent C-global neighbour canary agree. E090 clears its
separate C global, and its void return is excluded from return comparisons.

Both Go 1.27.3 profiles pass 6,853 test IDs and three packages; independent
raw-result/main-byte verification also passes. The initial unused-import
compile failure remains preserved, with no native legacy execution claim.
Only that new-test import changed for the successful retry. Exact prior C
bodies, source fixtures and actual executables remain retained.

At that checkpoint, GAME1 accounting was **31 Go connections / 52 remaining C algorithms
among 83 definitions**. Original helper bodies, protected/invalid-index timer
faults, native physical register/stack/FPU equivalence, the retained `4E2220`
PE32 traversal, the parent WORD discrepancy and campaign final audits remain
open. Source-order work continues with `40A740/770/970`.

## GAME1 Material7 and armor coefficient pointers, 2026-11-08

`sub_4133D0` no longer narrows its typed object argument, InitData or cached
descriptor to a DWORD. Object fields and material slot one use named native
offsets, and the descriptor cache is a server-owned typed pointer with reload
and free invalidation. The original cache-read/eager-InitData/resolver/class/
slot order and raw identity comparison are retained. Warm opaque descriptors
are compared as pointers without adding struct-alignment admission.

`sub_415BD0` now takes `nox_object_t*` and loads the definition's float at its
native offset 76. Its exact old C body remains under `#if 0`; a preserved-C
high-address crash and a separate argument-widened positive control are retained.
The old raw `4E2220` loop remains a PE32 carrier path with an explicit call-site
compatibility cast; it is not included in the native-pointer claim.

Normal/strict Go 1.27.3 each pass 4,477 tests and three packages. Checks cover
28 actual Material7 Go/C calls, pinned graphs and eight in-call GCs, opaque
identities, server cache isolation and invalidation, and 5,134 armor coefficient
Go/C calls with 2,560 typed C conversion comparisons. Original nonfinite/x87
physical return behavior and nil/partial-fault address equivalence remain open.
Two initial failures from new-test C-heap initialization were corrected in a
separate retry without changing production code, assertions or IEEE expectations;
all failed evidence and actual mains are preserved.

Six additional scalar entries also migrate to Go: `40A180`, `40A220`,
`40A3C0`, `40A6A0`, `40A6B0` and `40A710`. Each profile compares 1,180,680
actual calls with preserved old C, native live cells and state canaries.
Their prior pointers already had native width. At that earlier checkpoint,
GAME1 accounting was 21 Go connections and 62 remaining C algorithms among 83 definitions.
The parent WORD discrepancy and campaign/product completion gates remain open.

## GAME1 setting-flag entries, 2026-11-08

Five public C entries, `409E40`, `409E70`, `409EC0`, `409EF0` and `409F40`,
now call native Go bodies. Each retains its actual `int(int)` ABI and its
exact old C definition under `#if 0`. Subflags and the dirty flag remain
separate actual C globals with compile-time/runtime DWORD width checks;
no PE-address alias, adjacent struct or Go shadow replaces either cell.
Full signed return words, the second E70 read, EC0's cached result and
dirty-before-flags stores, and EF0's conditional live reload are preserved.

The complete original 256-byte/77-instruction caller set has 2,522 qualified
two-FPU recordings. Normal/strict Go 1.27.3 each pass 3,915 tests and two
packages, including 2,522 actual Go/C calls and 5,044 original comparisons.
Actual global addresses exceed 4 GiB; VM-bounded neighbouring bytes, raw
returns, ordered operands and independent service mutations agree. Declared
external helpers receive no body-execution credit. The prior five scalar
bodies did not truncate pointers; these are algorithm migrations.

Current GAME1 accounting is 13 Go connections and 70 remaining C algorithms
out of 83 definitions. Clean pre-flags `532dc25ae` products also pass the ten
unchanged shop/hearing scenarios in normal/HD with retained original assets
and Save data. The native parent WORD discrepancy and campaign gates remain
open; this accounting is not an overall completion percentage.

## Raw Skeleton pointer entry, 2026-11-08

`sub_4E23C0` now transports three native object pointers and two signed
32-bit values through its existing public C entry. Its exact 1,027-byte C
transcription, including its final newline, is preserved under `#if 0`.
The Go caller uses named native field offsets and preserves the original
DWORD X-before-Y copies, signed direction WORD, low-bit Direction test,
UpdateData pointer cached before Action, byte480-before-byte481 reads and
full signed parent result. The ordinary registered bool route is unchanged.

The complete 237-byte/91-instruction original has 502 independently checked
recordings from 251 chosen inputs and two FPU controls. Each local Go 1.27.3
normal/strict profile passes 1,391 test IDs and two packages. Its 502 actual
Go/C child calls each compare both original controls: 446 return naturally
and 56 retain actual captured native read faults. All selected ordered reads,
service arguments, scalar/pointer values, input mutations, returns and full
foreign-bank canaries agree with the original field projection. Children get
only independently selected inputs; original observations stay in the parent.

Compiled C/Go object offsets are 60/76/80/128/872. Compiled Monster animation
offsets are 552/553: Waypoints alignment contributes four extra bytes beyond
pointer widening. Go/C tests also pass with explicitly pinned Go heap graphs
and GC during Action after the update pointer has been cached. Actual nil-target
Buff/DefaultDamage fallbacks pass without diagnostic observers.

Native fault-PC classification and physical nil effective-address equivalence
remain outside this evidence. Go's actual nil trap and the numeric field address
are recorded separately. Declared helper boundaries supply no helper-body or
gameplay execution credit; the earlier parent WORD difference remains open.
Fresh product/E2E and the nine campaign audits remain separate completion gates.

## GAME1 source-order port, 2026-11-07

`sub_409A70` now implements its six-DWORD live settings lookup in Go behind
the unchanged `int(short)` C entry. The exact original C definition remains
under `#if 0`. The prior C implementation already kept its internal table
pointer native-width; this is an algorithm migration, not a newly fixed
pointer truncation. Existing `sub_409B50` and `sub_409B80` ports are retained.

Go 1.27.3 local macOS ARM64 normal and highres/strict profiles each pass
11 test IDs and two packages. The new original-table comparisons exercise
three variants and two input signs through Go and the real C entry (3,072
calls per profile); the existing stock consumer covers all 65,536 input
words. Separate preserved-C comparisons retain four address placements and
canaries. The final profiles preserve their actual compiled C executable,
source, input, pre-execution hashes and all three child results. Earlier
successful profiles lacked that ephemeral C executable and remain recorded
with this limitation. No new original execution is claimed for this leaf.

The source-order inventory contains 83 `GAME1.c` `sub_*` definitions. This
change moves one of the 76 remaining C algorithms to Go: eight entries now
have Go connections and 75 remain to migrate. These are inventory states,
not an overall completion percentage. Raw Skeleton and campaign gates remain
open as described below.

## Raw damage checkpoint, 2026-11-07 (WIP)

Raw DefaultDamage `4E0B30` and the four scalar callers `4E24B0`, `4E24E0`,
`4E2520` and `4E2560` now retain three native object pointers at their existing
public C entries. Signed 32-bit damage/type/result transport, full DWORD type
comparisons, wrapping MechGolem doubling and conditional parent calls are
preserved. Their old C bodies remain exact under `#if 0`; ordinary bool
registrations keep their existing behavior.

The scalar callers have complete original 196-byte/75-instruction evidence and
430 independently verified original boundary executions. Normal/strict Go 1.27.3
each pass 871 tests and two packages, including actual high-address C consumers.
Full parent normal/strict profiles each execute 2,076 Go and 2,076 C rows:
2,074 pass and two cross-page WORD rows fail per backend. All 8,348 test IDs run;
8,342 pass and six fail, counting the four failed leaves and two parent tests.
The original `02` versus actual native `AA` post-fault byte remains unqualified.
Independent ordered observations retain full pointer identities and caller
scratch; this difference is not evidence of a truncated pointer.

Fresh normal/HD products pass ten unchanged shop/hearing scenarios from the
same dirty source epoch. Canonical products, executed mains, failures, original
assets/Save and 56 frame paths remain preserved after byte-verified duplicate
cleanup. Physical audio and direct raw-entry gameplay coverage retain their
separate limits. Earlier inventory counts below describe their recorded source
epochs; this checkpoint establishes no new global count or campaign completion.

## Earlier checkpoints

`sub_409B50` now uses full native pointers and a Go implementation behind its
unchanged public const-source C signature. Its unsigned count remains 32-bit;
it is a value, not a pointer. The complete 41-byte original scan and ordered
DWORD/BYTE copies qualify fifty original calls across two FPU controls, with
forty returns and ten original-only fault observations. Local macOS ARM64 Go
1.27.3 normal/strict integration checks each retain all thirty-one
setter/getter/static IDs within forty-one passing tests and two package
passes. Forty Go/C comparisons and eight exact Go allocation-end NUL checks
preserve overlap order, high pointer bits and the shared getter alias. The
original C transcription and all executed mains remain preserved. The prior
setter already accepted a native pointer, so no integer candidate is removed;
native fault, DF=1, four-GiB scan and whole GUI/campaign results are not claimed.

`sub_409B80` in `GAME1.c` now exports its original `char*` entry from Go and
returns the same C-owned shared map-name buffer at full native width. Its
old C return already preserved pointers; no integer candidate is removed.
The complete six-byte original body is sealed separately and sixteen actual
original calls qualify across two FPU controls. Local Go 1.27.3 normal and
strict macOS ARM64 checks each pass nine tests and two packages, including
six actual C-consumer/string cases above 4 GiB. Setter visibility, stable
aliases, first-NUL/non-UTF-8 copies and earlier Go-copy independence pass.
The old C statement, actual test mains and raw evidence remain preserved;
buffer capacity, whole GUI routes and campaign completion are not inferred.

Raw DefaultDamage now has an independently verified original reference before
its pointer ABI changes. The 1,034-case primary set and four separately frozen
Shield inputs execute 2,076 parent entries under two FPU modes. Their union
completes all 592 parent instructions; 1,902 returns and 174 faults are retained
as observations. Full memory, original bytes, argument transport, caller scratch,
register/FPU records, fault extents and protection conditions pass the separate
streaming verifier. Actual predicate112/34 and converter17 bodies execute when
reached; the other 25 direct targets/three indirect sites remain declared
external services. The main 3,373/713 manifest is unchanged; the additive 14/3
manifest passes the actual local Go 1.27.3 byte verifier.

Failed recorder/wrapper/metadata checks remain alongside corrected tools.
The original cross-page WORD-store observation contains two partial-fragment
records. An isolated native ARM64 STRH control instead leaves the mapped byte
unchanged on SIGBUS. Both observations remain exact; physical fault-state
equivalence, Go-engine behavior and actual Windows/x86 atomicity are unqualified.
The raw parent still takes integer object arguments, its C call edges remain,
and ordinary Go aliases are unchanged. No integer candidate is removed: counts
stay 266 integer/41 typed candidates with ten overlaps. Whole consumers, the
parent port and nine final campaign audits remain open.

Pre-ABI controls additionally pass normal/strict local Go 1.27.3: four tests
per profile, no skips/failures/warnings and four preserved PREEXEC mains. Healthy
high C memory, sixteen C/Go layout facts, real Buff queries and nil-target return
precede the actual old-C fault. Its earliest observed access is the typed Buffs
callee using the truncated target plus344, before the parent class read. Source
and weapon losses have transport-echo evidence only. No native parent engine
is credited by those separate pre-ABI controls.

The subsequent complete 1,038-case initial-memory fixture now qualifies in
local normal and strict highres/cgocheck2/checkptr2 Go 1.27.3 runs. Each has
1,044 raw test passes, zero skips/failures/warnings and two package passes
counted separately. Per mode, 158,814 Go and 158,814 standalone C reads include
1,342 protected accesses; 157,472 readable C loads and 2,076 actual five-word
echoes also pass. Independent reconstruction checks exact test identities,
four PREEXEC mains across both modes, actual ARM64 load opcodes/fault PCs,
full-width pointer relocation, complete Go AFTER pages and PE region guards.
C whole-page memcmp certificates are retained, with no independent healthy
C AFTER snapshots. Twenty-three offsets have actual C named-field or explicit
fixture-view evidence; four Monster offsets remain Go-derived adapters.

The prepared bounded runner additionally passes a fresh focused normal run:
1,044 tests, two byte-identical qualified Go mains and a distinct automatically
built worker with actual header bytes preserved. Independent reconstruction
of that worker's actual records also passes. Make and strict-shell preparation
are now connected and independently qualify focused local runs of 1,045 and
1,089 tests, respectively: three PREEXEC mains each, zero skips/failures/warnings,
and exact initial-field/fault reconstruction. The strict route retains both
distinct `noxmovie.test` mains by package identity; no package scope is pruned.
The normal route exercises the original Make environment defaults. Neither
focused result claims a complete default Make or `./...` run. The fixture Go
sources select only Darwin ARM64. The failed
relative-seal-path invocation and corrected absolute-path run remain, with
all original inputs/expected values unchanged. No parent algorithm executes
in this fixture, and no integer candidate leaves the inventory. Whole
consumers, the raw parent port, physical post-fault equivalence and the nine
final campaign audits remain open. No GitHub CI is awaited or downloaded.

Damage predicates now qualify the complete recorded local five-profile scope
at clean `4303b7607`: normal/highres 809,810 passes each, server variants
803,591 each and strict highres 673,611, with no failures/warnings and 26
actual PREEXEC mains. All 93 inputs and 11,086 original-family leaves remain.
All five actual bfa baseline primary comparisons retain every shared raw ID/
action/multiplicity, adding exactly 4,416 IDs; address rows remain explicit
and unnormalized. Normal/HD products also pass ten fresh original shop/hearing
scenarios. Targeted image evidence covers 56 paths with recorded merchant-name
and actor-visibility limits. Full failure records, canonical products/test
mains, 4,439 assets and 126 Save files remain after byte-verified duplicate
cleanup. The global-marker wrapper and tuple/JSON aggregate errors are
preserved with their separate corrected v2 evidence; gameplay code and
original YAML/assertions did not change for these corrections.

Static counts stay 266 integer/41 typed candidates with ten overlaps; the
broader checks remove no additional entry. Raw `4E0B30` still narrows object
arguments. Its next reference plan distinguishes the existing 1,792-byte
seal from the 1,783-byte body/nine trailing NOPs, and 50 direct call sites
to 28 unique targets from three indirect sites. This is static preparation:
no new parent input freeze, original execution or native implementation is
credited. Nine campaign final audits and overall completion remain open.

Raw damage predicates also pass actual pinned Go-heap integration after
`884557bf4`: local normal/strict HD Go 1.27.3 each pass 4,417 events, no
skips/failures/warnings and four PREEXEC mains. The previous 4,394 events
and all 92 committed inputs remain exact. Four allocations are individually
pinned per graph; five default public-C cases keep observers nil, and sixteen
Go/C cases force 44 GCs with sixteen declared stimuli. Whole allocation
bytes, cached values, full arguments and thirteen C return traces agree.
Original 1,948 engine leaves and C-owned fault domains remain. Static counts
stay 266 integer/41 typed candidates; products, broader profiles, the raw
integer parent and nine final campaign audits remain open.

Raw `4E1400`/`4E1470` now use typed object-pointer C exports after consumer
freeze `c03b34f56`. Local macOS ARM64 Go 1.27.3 normal/strict HD each pass
4,394 events with zero skips/failures/warnings and four PREEXEC mains.
The 1,948 actual Go/public-C original comparisons preserve lazy BYTE/DWORD
reads, full UseData pointers, cached values and 180 fault outcomes. Old C
bodies511/231 remain exact under `#if 0`; ordinary guarded aliases remain.
The raw DefaultDamage parent still takes integer pointers: three call-site
casts retain existing DWORD bits and do not restore lost native bits.

The new phase protects 89 immutable inputs and admits only reviewed shared
C/header changes plus the native Go file, totaling 92 inputs. Readiness449/
nativeGo1216/typed declaration/four ABI32 fallback anchors stay exact. The
host scan now reports 191 C files, 477 headers, 3,457 definitions, 266 integer
candidates, 41 typed candidates, ten overlaps and no warnings. Only these
two entries leave the previous integer set. Actual Go-heap/GC, current
products, broader profiles, the raw parent and nine final audits remain open.

Raw damage predicates now also pass whole consumers after `2ed97ebe7`:
local normal/strict HD Go 1.27.3 each pass 2,449 events, zero skips/failures/
warnings and four actual PREEXEC mains. All 91 phase inputs remain exact.
The added 1,954 events cover 487 actual C argument transports, 487 typed
runtime cases and 974 complete reference-guided transports, retaining the
preceding 495 IDs and six actual old-C fault children. Both raw integer
ABIs/bodies remain and native engine leaves are zero. No additional integer
candidate, product or campaign audit is credited.

Raw damage predicates `4E1400`/`4E1470` now pass independent initial-memory
checks before implementation: local macOS ARM64 Go 1.27.3 normal/strict HD
each pass 495 events with zero skips/failures/warnings and four PREEXEC
mains. All 487 heaps, 2,922 typed probes, 1,222 unreadable domains, 15 layout
facts and 89 frozen phase inputs qualify. Three actual old-C fault children
per mode follow healthy controls, covering source, weapon UseData and friendly
weapon pointer loss. A metadata-only GOENV query failure is retained; it
started no build or test main. The raw integer ABI/body still remain and no
native engine or complete consumer is present. No static candidate, product
or campaign audit is credited. See the latest completion checkpoint.

Readiness now qualifies the complete recorded local five-profile scope at
clean `bfa2fea41`: normal/highres 805,394 passes each, server variants 799,175
each and strict highres 669,195, all with zero failures/warnings and 26 actual
PREEXEC mains. Each retains 9,138 original Go/C leaves and all 76 phase inputs.
All five actual e92/bfa primary comparisons preserve every shared old test
ID/action/multiplicity and add exactly 1,038 raw Readiness IDs; address-only
differences remain explicit and unnormalized. Normal/HD products also pass
ten original shop/hearing scenarios. Targeted images and byte-preserving
cleanup are complete, with generic merchant-name and hearing actor-visibility
limitations recorded. Static counts remain 268 integer/41 typed candidates;
no additional entry is removed by these broader checks. Nine final chapter
audits and overall completion remain open. See the latest completion evidence.

Raw Readiness also passes actual pinned Go-heap integration after `7b8e947f3`.
Normal/strict highres each pass 1,040 events, preserving the preceding 1,029
and adding eleven. Six Go objects per graph are individually pinned; three
default public-C cases use nil observers, and six Go/C cases force 36 GCs
during reads with eight declared stimuli per mode. Full object bytes and
actual C argument/signed-return traces agree. Both modes enable cgo checks;
all four PREEXEC mains exit unforced 0, without skips, failures or warnings.
All 75 preceding inputs remain exact. Products and broader local profiles
remain pending; this test addition removes no further pointer candidate.

Raw Readiness is now a native object-pointer Go export after consumer freeze
`93f175870`. Local Go 1.27.3 normal/strict highres each pass 1,029 events,
including 452 actual Go/public-C original comparisons. All 70 frozen inputs
and the original 449-byte C transcription remain exact. The implementation
retains the entry table read, full callback identity and matching-slot reload;
the ordinary guarded alias remains unchanged. Four ABI32 fallback calls now
pass their original 32-bit address bits explicitly to the pointer signature.
The canonical host scan reports 191 C files, 476 headers, 3,459 definitions,
268 integer candidates, 41 typed candidates, ten overlaps and zero warnings.
Only Readiness leaves the preceding integer-candidate set. Actual Go-heap GC,
current products and broader local profiles remain separate pending gates.

Raw Readiness whole consumers now pass local macOS Go 1.27.3 normal and
strict highres: 577 events each, no skips, failures or build warnings, and
four preserved actual mains. All 71 sealed inputs remain exact. The checks
include 113 C argument transports, 113 typed-runtime cases, 226 complete
reference-guided transports and the existing native callback collision and
old-C fault controls. The raw integer ABI/body and absent engine remain;
no integer candidate is removed. See the Readiness projection document in
`src/legacy/testdata` and the latest completion checkpoint.

Independent Readiness initial memory now passes local normal/strict HD
Go1.27.3:119events each,113whole heaps,1808typed probes,52unreadable domains,
15C/Go facts and actual old-C high-pointer fault controls after healthy data
checks. Four PREEXEC mains/parents exit0. Three original NONMATCH callback
rows additionally prove equal low32/different full native pointers, including
a deliberate bad uint32 comparison. Original input/result/initial gzip and
prior56/reference8 remain exact; v1 actual success is retained separately.
The raw integer ABI and body still remain; whole consumers/engine/products
are pending. No new integer candidate or chapter is credited.

All five current local macOS Go1.27.3 profiles at clean `e92c637c0` now pass:
normal/highres804356PASS46skip each, server/server-highres798137PASS7skip
each, strict-highres668157PASS10skip. Failures/build warnings0;26actual
PREEXEC mains/full logs archived and verified before owned duplicate cleanup.
Each profile retains8686fixed original-family leaf IDs(3838Go/4848C), including
792raw Regeneration leaves, plus ten default C calls/twelve in-call GCs.
All56frozen/fullsource inputs remain exact. The earlier unexecuted plan's
1010phantom Go leaves are corrected against the two C-only test roots;
test command scope and all earlier C assertions stay unchanged.

Readiness reference `e92c637c0` separately freezes68original bytes/113inputs/
twoFPU proofs. Actual CLI validates the existing3373code/713data manifest
and new dedicated3code/0data manifest without changing the old56. Its raw C
integer ABI, independent native initial/consumer/engine/product gates remain
open. No additional pointer candidate is removed. Current normal/HD raw test
names differ only in three actual-address names per run; shared actions/counts
agree, with the six raw names retained. No historical deleted-primary replay
or new CI credit is claimed. Nine chapter final audits and overall100 remain
open. See the latest `porting-completion.md` checkpoints for exact scopes.

Clean `07e7913a3` normal/highres-tag Go1.27.3 ARM64 products now pass24actual
raw Regeneration public C calls,6positive/18negative, unforced native exits0.
Actual stock Sword/LeatherArmor use the human Warrior and WizardRobe an owned
NPC with ordinary class admission; descriptors/clocks/default services stay
unchanged and observers nil. Both complete health guards and restoration,
native allocations above4GiB and real Sword mouse equipment are checked.
Shared-boundary robe positives do not add differential-period proof beyond
the focused actual-default tests. Both actual frames are viewed and archived;
only verified owned duplicates are removed. Existing56frozen inputs,4439asset
hashes and126Save files remain exact. Other entries, full current local
profiles and nine chapter final audits remain open; overall100 remains false.

At clean `3cb7514e9`, the next product setup reaches the original armor
class gate: Warrior cannot pick up WizardRobe. Its complete failure is kept.
The diagnostic now uses the human Warrior for Sword/LeatherArmor and an
actual stock owned NPC for WizardRobe, with ordinary inventory admission,
the real per-holder HP maximum/interval and both complete health guards.
No class/flag/descriptor/clock or production engine changes are made. Focused
normal/strict HD each pass1641events with eight PREEXEC mains, zero warnings
and all56frozen inputs exact. A human Wizard robe, rebuilt products and full
current local profiles remain open.

Both clean `8a7d74829` normal/HD Go1.27.3 products build and start. The first
normal product E2E equips a stock Regeneration1 Sword, then stops before its
first raw call because the new diagnostic budget1200 is below the unchanged
stock1440-frame interval. Its failure/product/runtime are retained. Only the
diagnostic wait budget increases to3600; production behavior and frozen56
inputs stay exact. Actual two-product E2E and full current local profiles
remain pending; no pointer candidate or chapter is newly credited.

Actual default Regeneration services now pass eight prepared public-C
conditions and two pinned Go graph calls with twelve in-HP-read GCs per local
profile. Normal/strict HD Go1.27.3 each pass 1,641 events, including all792
original leaves and the existing registered schedule regression. Eight actual
PREEXEC mains are retained; all56 frozen inputs remain exact. The compiled
product diagnostic remains unexecuted. Full local profiles/products and the
nine chapter final audits remain open; no additional candidate is removed.

Raw Regeneration is now a native two-pointer void Go export, after consumer
freeze `88625f307`. Exact old C bytes remain under `#if 0` and all 56 frozen
inputs stay exact. Local normal/strict HD Go 1.27.3 each pass 1,631 events,
including 792 actual Go/C complete original leaves and six PREEXEC mains
across both modes. Actual default services, GC and product gates remain.

The remeasured canonical host-normal inventory is **191 C/475 headers,
3,460 active definitions, 269 integer candidates, 41 typed candidates and ten
overlaps, zero warnings**. Prior source reproduces 3,461/270/41/10 over
191 C/474 headers. The sole removed integer identity is raw Regeneration;
all other integer/typed identities and all 474 old headers stay exact. One
dedicated Regeneration header is added. Cgo preambles and other target macros
remain outside this view. Counts do not supply a completion percentage.
See the latest local checkpoint in `porting-completion.md` for evidence.

Complete Regeneration consumers subsequently pass local Go1.27.3 normal/strict
HD,839 events each:396 whole original transports,198 frozen-runtime cases,
actual existing HP helpers and complete read/call/memory/DIV fault prefixes.
Six PREEXEC mains are retained. The raw engine remains absent and its original
consumer has zero engine leaves; no candidate is removed. The latest user
instruction continues local macOS tests without waiting for GitHub CI.
See `src/legacy/testdata/regeneration_raw_native_projection_4e01d0.md`.

Current preparation, 2026-11-06: raw Regeneration `4E01D0` retains its active
two-integer C ABI. Original reference `ccceee5ba` covers 257 complete bytes
and 198 independent inputs. Native initial controls pass Go 1.27.3 normal and
strict HD, 205 events each: 198 whole heaps, 36 read-fault domains, 11 C/Go layout
facts and actual unchanged-C high-pointer faults after positive controls.
Four PREEXEC mains and all preparation/cache failures are preserved.
Complete consumers and raw implementation remain pending; no integer candidate
is removed. See `testdata/regeneration_raw_initial_memory_4e01d0.md` under
`src/legacy`. The active branch is `port/go1.27-multiarch`; recovery gaps and
current evidence are recorded in the latest `porting-completion.md` checkpoint.

This inventory prioritizes remaining public C ABIs after the native point,
occupancy, retreat and ROAM lifecycle ports. It does not supply a porting
denominator or count confirmed runtime crashes.

Latest direct-product checkpoint, 2026-11-06: clean source `d009345015`
passes20conditions and80actual public-C calls in normal/HD Go 1.27.3 ARM64
products. Actual stock item/inventory construction, mouse equipment messages
and default owner-chain services use live addresses above4GiB. Original
`MagicReflection1`/`Grip1` descriptors are disabled placeholders: two negative
conditions per product preserve that state; eight others configure only
private complete copies with real C callbacks and diagnostic strengths/slots.
No natural stock active-effect or earned campaign credit is claimed. Health,
original descriptors and all38frozen inputs remain unchanged. Focused normal/
strict HD each pass5,381events, including1,010complete actual-C original
leaves and all prior identities/actions/multiplicities. Eight PREEXEC mains,
both earlier diagnostic failures and all products are retained; verified raw
duplicates are removed. The previous full5/CI6/hearing runs retain their
`5eee32f9b` execution scope;8,151of8,152old source inputs are exact, with only
the existing E2E parser gaining the diagnostic action. See
`ART/four-modifier-native-direct-product-go1273-v3/current-code-four-raw-entry-direct-product-final-qualified-v1.json`.
Other raw pointer entries and all nine chapter final audits remain open.

Latest full validation checkpoint, 2026-11-06: clean source `5eee32f9b`
passes all five recorded macOS Go 1.27.3 profiles and all six current native
Windows/Linux CI profiles. Each profile executes1,010actual-public-C whole
original comparisons and20in-callback forced GCs. All prior primary test
identities/actions/multiplicities remain; each unrestricted profile adds
3,469passing four-entry events. All26local PREEXEC mains, six CI products
and161CI manifest mains are retained and compiler/hash/architecture checked
(Windows6PREEXEC, Linux155existing POSTEXEC). Whole CI ZIPs match API digests.
Actual clean normal/HD products also pass20NPC/Troll hearing cases, including
eight physical sound-directed turns and12negative controls. This verifies
prepared hearing conditions, with no hearing production defect found there;
it does not exercise the four raw modifier entries directly in a live product.
The later checkpoint above adds direct four-entry product/default-gameobject
diagnostics. Other raw pointer entries and nine chapter final audits remain
open. No overall100 credit.
See `porting-completion.md` and
`ART/four-modifier-native-ci-go1273/six-native-four-modifier-Go1273-current-code-final-qualified-v1.json`.

Four-entry engine checkpoint, 2026-11-06: after consumer freeze
`8b6368bdb`, Inversion `4E03D0`, Grip `4E0480`, Grip traversal `4E03F0`
and inventory checker `4FA4F0` now expose native-pointer C signatures and
actual Go exports. The exact four old C bodies remain under `#if 0`.
All 38 sealed reference/initial/getter/consumer/helper inputs stay exact.
Go 1.27.3 normal/strict HD each pass **3,492 events**, zero failures/skips/
warnings: **1,010 actual-public-C complete original comparisons** per mode
(596 predicate/traversal and414checker), including62original fault leaves,
whole native/PE32 heaps, ordered accesses, real parent/callback arguments,
returns and scratch. Five pinned Go-object graphs additionally exercise all
four C entries with20in-callback forced GCs per mode and guarded scratch.
All six actual mains are retained before execution; parents/drivers exit
unforced zero. The predicates and the existing ordinary late-defend path
now use the original signed strength comparison; two earlier incorrect
unsigned-high expectations are corrected against sealed original setge/setl.
Full current-source local profiles, products/E2Es and six native CI profiles
remain pending. This checkpoint supplies no overall completion percentage.
Evidence: `ART/modifier-inversion-inventory-4fa4f0-native-entry-port/four-entry-native-normal-and-strict-qualified-v1.json`.

The first full normal gate then has802,752PASS/46skip and one failure: the
older real `4E1320` C-entry integration test still expects unsigned behavior
for `MinInt32`. Its two expected values are corrected to original Inversion0/
Grip1; production engines and all38frozen inputs stay exact. All six actual
mains and complete parent/child failure output are retained before failed
WORK cleanup. The five full profiles must rerun on this corrected test source.

Preparation notes below describe the earlier source states at their freezes.

An additive pre-engine `4FA4F0` reference now executes the complete original
checker159, parent38 and Inversion22 on 207 inputs per FPU profile, with no
helper substitution. All219 bytes, 2,269 external accesses,267parent/263effect
calls and thirteen faults are observed per profile. Complete heap/stack/
caller/register/write/return/fault outputs reproduce byte-exactly. The raw
two-integer C ABI remains active. Independent native initial/default-parent/
fault controls and complete consumers must precede this coupled four-entry
engine. Earlier freezes and all3373code/713data seals remain unchanged; no
integer candidate is removed. See `inversion_inventory_original_4fa4f0.md`.

Independent native checker memory then passes 427 normal/strict HD Go 1.27.3
events each: 207 whole initial heaps,242selected nil/protected read domains,
eighteen C/Go layout comparisons and267actual default C parent calls with
four original-matching helper faults. Each profile also proves the actual
old raw checker fails above4GiB after valid native/parent/whole-heap controls.
Six PREEXEC parent mains and all expected child-fault logs are retained.
Old C bodies/prototypes and the helper/earlier freezes remain exact; complete
checker consumers and all four raw engines remain pending.

The complete checker consumer preparation subsequently passes **2,464 events**
in each Go 1.27.3 normal/strict HD profile, with zero skips/failures/warnings.
All 414 full native transports and 2,269 original accesses per FPU profile
agree, including complete native/PE32 final heaps and fault prefixes. The
actual parent helper's field reads are now optionally observed, with its
traversal algorithm unchanged; all 267 calls/four faults and complete read
sequences pass again. Whole stack/write/caller/return certificates and the
actual C call transport consumer are compiled before any of the four raw
engines. Six PREEXEC mains per preparation version are retained. All original
and earlier freezes remain exact; C bodies/prototypes remain old. See
`inversion_inventory_native_projection_4fa4f0.md`. This is preparation,
without native-engine or product/CI credit.

The actual raw Marker `54E460`, Boulder `54E4B0` and MonsterGenerator
`54E630` entries now have native object arguments, following native initial
memory `4a66bcefa` and whole-consumer `31e0dfea7` freezes. Exact old bodies
remain under `#if 0`; original references/getters/consumers stay unchanged.
Go 1.27.3 normal/strict HD selections each pass 8,071 events, including
800 complete original Go/C leaves, nine actual default-C conditions and two
forced-GC callback cases; eight actual mains are retained before execution.
The initial integration failure is a malformed unowned-Marker expectation:
real owner lookup returns terminal self and its nil update faults originally.
Only the new test is corrected; engine/headers/frozen consumers stay exact.
At exact clean source `239638703`, normal/HD product E2Es, all five recorded
local profiles and all six native CI profiles now pass. The 26 local mains
are retained before execution; every prior test identity/action/multiplicity
is retained in each profile, with 1,426 new passing events. Full archives and
compiler metadata qualify all six CI products and 161 manifest mains
(Windows six PREEXEC, Linux existing 155 POSTEXEC). Exact scope, event counts,
prepared diagnostic limits and artifact references are in the latest
`porting-completion.md` checkpoint. Remaining raw entries and nine chapter
final audits remain open.

The next reference-only freeze `26086de87` covers Inversion `4E03D0`, Grip
traversal `4E03F0` and Grip `4E0480`: 183 original bytes, 298 inputs per FPU
profile and 18 intentional original memory faults each. All original
instruction bytes execute, including actual nested Grip calls, with complete
byte-identical output reproduction. The predicates use signed comparisons;
their decompiled C still uses unsigned fields and integer effect pointers.
The original C bodies remain active pending independent native initial
memory, actual unchanged-C fault controls and a full consumer freeze. No
integer candidate is removed by this preparation. The seal inventory is
3,373 code / 713 data ranges; the previous code/data entries stay exact.
Earlier preparation notes below describe the source states at their freezes.

Independent initial memory then passes normal/strict HD Go 1.27.3, 306 events
each: all 298 full initial heaps, thirteen C/Go layout facts, 136 selected
nil/protected read-fault domains and three actual old-C high-pointer faults
per profile. The old C bodies and integer prototypes remain active; only the
previously missing four-integer traversal prototype is declared. Four parent
mains are retained before execution, with complete expected child-fault logs.
Original goldens/producers/inputs stay exact. Full consumers must freeze next;
no native implementation or candidate-removal credit is added.

The full consumer preparation subsequently passes 1,205 events in each normal/
strict HD Go 1.27.3 profile. Each replays 596 complete native-memory transports,
including all 1,411 original access observations per FPU profile, ordered
read/write/fault prefixes and full final heaps. Frozen typed getters/stores,
actual six-address C callback transport and compiled consumer machine code
precede the raw engines; native-engine leaves remain zero. The old integer
C bodies and all original/initial references stay exact. Read-only dependency
analysis adds the still-active raw two-integer `4FA4F0` checker to this coupled
family; its ordinary Go collision path does not close the public C entry.
Its separate original/initial/full-consumer freeze is the next prerequisite.

The repeated 191-source/474-header host-normal scan finds **3,465 active
definitions / 274 integer candidates / 41 typed narrowing candidates / ten
overlaps / zero warnings**. Only the three entries leave that inventory.
Eight other integer arguments receive semantic notes without closing whole
functions/returns or lowering the candidate count. Cgo preambles and other
target macros remain outside this triage view. See `porting-completion.md`
and `ART/marker-boulder-generator-native-entry-port/three-entry-native-Go1273-normal-and-strict-final-qualified-v1.json`.

Complete three-entry original-output consumers are subsequently frozen with
all three C ABIs still integers and no raw native method in the repository.
Normal/strict HD Go 1.27.3 selections each pass 2,246 events and 400 initial
transport leaves, with six pre-execution mains retained. Independent original
execution adds 3,743 memory observations per FPU profile while reproducing
both old complete output bytes exactly. Whole heap/write-prefix/world/fault
checks and the explicitly compositional image projection are documented in
the new native projection reference. Absent-engine branches receive no native
leaf credit; the actual three ports remain the next gate.

The three remaining raw Marker/Boulder/MonsterGenerator entries now have
an independent 200-input native initial-memory fixture, frozen before
implementation. Go 1.27.3 normal/strict HD selections each pass 1,835 events
and 184 actual protected/null read-fault domains, with six actual mains
retained before execution. Whole 64-KiB native guards and PE32 projection
stay exact; observed C/Go fields agree. Unobserved update-data bytes are
guarded, without an arbitrary cross-structure alias claim. Their C ABIs
remain integers and complete consumers/engines remain pending. Evidence and
scope are recorded in `porting-completion.md`; no native-port credit is added.

Current clean macOS normal/HD Go 1.27.3 products at `c41351758` also pass
20 actual NPC/Troll hearing cases, including eight native turns toward
sound and twelve negative controls. Both processes exit zero unforced;
inputs remain exact and all products/runtime/frames are compactly retained.
These prepared diagnostics change no production hearing/C signatures and
supply no direct raw-death-entry or earned campaign credit. The previous
declared properties and mock-client-output limits remain; see
`porting-completion.md` for the source-bound current product evidence.

Clean `0894002e4` passes five local Go 1.27.3 configurations in the recorded
six-client/five-server-package scope, with 26 actual mains retained before
execution. Windows `42058922871` and Linux `42058956843` then pass all six
native configurations. Every profile preserves all 1,144 credit Go/C leaves,
five actual credit C conditions and the earlier Skull/Polyp/Skeleton/Golem
contracts. Whole ZIPs/products/API digests/raw jobs are retained. All six
products and 161 retained manifest executables identify Go 1.27.3; Windows
retention is pre-execution, Linux's existing 155-manifest collector is
post-execution. Counts, exact scopes and qualifiers are in
`porting-completion.md`. These are source-bound passing gates, not an
overall porting percentage or completion of the remaining raw entries.

Reference-only `4cd52e87d` freezes the other three entries' 200-case complete
initial PE32 heap digests and read/fault domains. A separate actual original
emulator setup check verifies every case without executing a raw body.
Native memory relocation/guards and complete frozen consumers remain
required before implementing those entries. Existing Go/C/header code is
unchanged by this data/producer/documentation addition.

Go 1.27.3 checkpoint `74813f67c` passes both Windows architectures, with
complete products and six pre-execution mains retained and compiler-verified.
All four Linux variants fail only the six particle compressed-PNG hashes
and their parent. Test-only `53f9fef33`, following the independent original
hash/pixel freeze at `4f1481e9e`, preserves every original MD5 label and
compares all original pixels instead of version-dependent compression bytes.
Full stock-asset renderer normal/strict selections each pass 438 events,
including 276 goldens and a native pixel-change rejection control. Production
renderer and C signatures are unchanged; these related passes do not supply
fresh full-suite/native-CI or overall completion credit.

At `dd1632f88`, raw credit `4D61B0` now accepts `nox_object_t*`; its old C
body remains exact under `#if 0`. Go 1.27.3 normal/strict HD selections each
pass 1,633 events, including 1,144 complete original Go/C leaves and five
actual C-constructor conditions, with complete native memory guards. It
preserves the byte flag gate, cached update and player reload after counter
increment. The first failed alias comparison and an independent no-engine
strict reproduction identify a missing fifth initial flags byte in the
fixture. Fixture-only `3d4546be8` corrects that transport; original outputs,
the frozen consumer and engine stay unchanged. The no-engine green gate
passes 299 events before the native comparisons pass. See the full scope
and retained failure/correction evidence in `porting-completion.md`.

The fresh host-normal CPP scan at that engine covers 191 C sources and 474
headers: **3,468 active definitions / 277 integer candidates / 41 typed-pointer
narrowing candidates / ten overlaps / zero warnings**. Cgo preambles and
other target macros remain outside this triage view. Marker, Boulder and
MonsterGenerator raw entries still need their native fixtures/consumers and
ports; their reference gates below do not close those ABIs.

The active toolchain is **Go 1.27.3** at `9b7a7fa2d`. Original-only
`18bb167e4` freezes all 679 body bytes for Marker `54E460`, Boulder `54E4B0`,
MonsterGenerator `54E630` and credit `4D61B0`, before native implementation.
`90d9e324b` verifies independent complete layouts, eight actual C constructors,
whole-record guards and real typed owner/audio controls, then records all
four unchanged old C entries faulting above 4 GiB. Credit's independent
286-case initial memory and complete consumers are frozen at `9bdcf473c`
and `b2e8af7fd`; Go 1.27.3 normal/strict gates pass 304/299 events, with
zero native implementation/comparison credit at that gate. The first three entries
still require native memory fixtures and complete consumers before engine
changes. Those preparation gates alone close none of the four raw ABIs.

Go 1.27.3 normal/HD products at `e1113a42b` verify 20 actual NPC/Troll hearing
cases, including eight native turns toward real server sound events before
visual acquisition and twelve negative controls. Related normal/strict
selections each pass 16,845 events. Production hearing code and C signatures
are unchanged. Declared diagnostic properties, mock client output and
retained failures/products/mains are detailed in `porting-completion.md`.
The latest complete six native CI results at `772da88ee` still use Go 1.26.9;
fresh full Go 1.27.3 qualification remains open.

At `6f12e2168`, the native shop sale binding restores original sound307
instead of791. Normal/strict related selections each pass192 events, and
normal/HD grouped/single and equipped-sale UI replays verify real OpenAL
source/buffer submission. This Go binding correction changes no C pointer
signatures. `1439d7502` independently fixes mutable access-list isolation in
the E2E harness. Exact products at `836d9c7c2` also pass both five-entry Skull
stock-map diagnostics. See the current evidence and retention correction in
`porting-completion.md`; historical ROOT retention claims predate user cleanup.

The host-normal CPP view after the five Skull entries verifies 191 C sources
and 474 headers: **3,469 active definitions / 278 integer candidates / 41
typed-pointer narrowing candidates / ten overlaps / zero warnings**. It is
bound to `4ecdd9ed8` C/header bytes, unchanged by the shop fix. The fresh
full-five local gates and all six retained Windows/Linux artifact ZIPs pass.
Scope, actual-main preservation differences and remaining historical evidence
gaps are stated in `porting-completion.md`. These counts remain triage views,
not a percentage or a confirmed-defect denominator. Evidence is under
`/Users/ghost/codex-sandbox/artifacts/opennox-port-20261105/skull-update-native-entry-port`.

Shop sale rejections at `766134ea8` resolve the original `Trade.c` strings
and reuse the typed native `004D9EB0` line-message service. English/Korean
tests decode real queued packets, and both clean-product shop UI replays
verify the displayed quest rejection and unchanged item/gold. This Go adapter
correction leaves original C bodies and the C pointer inventory unchanged.

Fireball Staff shop repair is restored at `487729563` in the existing native
`005108D0`/`00510AE0` transaction. Wand charge fields use `WandUseData`, recharge
uses the already ported `0053C520` service, and the typed charge report binding
updates the actual client inventory. The original C bodies and the host C
inventory are unchanged. Normal/strict selections and both clean-product
shop UI replays pass; see the Fireball Staff finding in `porting-completion.md`.

MechGolem `549E90` and Golem `549FA0` now have typed native object C
arguments at `5aaefaaa5`, with both original C bodies exact under `#if 0`.
Original seals `ba9f9ddff` and `41b5f6083` precede the engine: all **691**
instruction bytes, **164** inputs and both FPU profiles execute, including
22 reentrant calls and ten memory/two divide errors per profile. Both old
actual C entries SIGSEGV above 4 GiB after seven real C constructors,
independent complete layouts and whole-record controls pass. Normal/strict
selections each pass **11,409** events, including **656** complete original
Go/C leaves and six actual default-C conditions. Forced stack/GC regressions
pass **450** events under GOGC10/cgocheck2/checkptr2/count50.

The raw core preserves the live packed name tables, unsigned mass bytes,
shared extracted C cache, mode/FPS reloads, signed modulo, allocation/fault
order, FPU spills and reentry. It reuses a GC-safe native source reference;
ordinary dispatcher admission and index normalization remain separate.
Fixture-only `1b5a6afb9` corrects mapped/unmapped address transport after an
independent no-engine strict control proves that a relocated invalid mass
or slot address can land in another native mapping. All prior assertions,
expected data and producers stay unchanged; the other nine original files
remain exact. Controlled out-of-table projections supply no general native
named-field alias certificate. Full local/native CI/product evidence and
all failed/preparation files are retained in `porting-completion.md` and
`ROOT/golem-death-native-entry-port`.

Read-only follow-up identifies raw ImpEgg `54CAE0`, Polyp `54CB10` and
Potion `54CBB0` bodies totaling **214 original bytes**. Polyp already has
one complete 150-byte precision seal; it is not counted as a new execution
or new raw/native qualification. Their ordinary native callbacks do not
close these raw C ABIs. Byte/call provenance is retained in
`ROOT/next-object-death-original-PE-byte-and-call-audit-20261104-v1.json`.

Reference commit `fd15e447c` independently executes all 214 body bytes and
the existing 17-byte FISTP helper for 149 inputs in each PC53 to-zero/nearest
profile. Each profile includes 31 original reentrant calls, 110 actual FISTP
calls and 15 memory faults, with full heap/image/caller guards. Seventy-three
complete outputs differ by profile. Only ImpEgg's 33 and Potion's 31 bytes
lacked prior seals; the Polyp/converter bytes receive no new body credit.
Inputs, producers, outputs and proofs reproduce before native engine changes.
All three unchanged actual C entries fault above 4 GiB after independent
complete C/Go layouts, a real ToxicCloud C constructor/native update record,
whole-record checks and all three real typed C audio controls pass. Two
preparation failures remain preserved: a missing declaration header, then
missing audio initialization in the minimal fixture. No old-C fault credit
is assigned to those failed preparations.
Evidence:
`ROOT/simple-polyp-death-native-entry-port/complete-original-reference-reproduced-before-native-v1.json`.
The separate before-engine gate is retained in
`ROOT/simple-polyp-death-native-entry-port/actual-old-C-causality-before-native-qualified-v1.json`.

At `7b71b8889`, the three public entries accept native `nox_object_t*` arguments, with
the exact old C bodies retained under `#if 0`. Polyp keeps the live numeric
type cache, Y-before-X fault order, entry-cached update pointer, signed FPS,
PC53 multiplication/binary32 spill/FISTP, and audio-before-delete order.
Ordinary Go dispatcher admission remains unchanged. Normal and strict HD
`cgocheck2`/`checkptr=2` selections pass **3,334 / 3,335** test events,
including **596** complete original Go/C leaves and seven actual default-C
server conditions. All executed mains and preparation failures are retained.

The first strict run fails in the reference fixture's partial-flags object
alignment. Replaying its exact retained main without the death engine
reproduces that failure. Fixture-only `7329b1c27` aligns the native object and
projects the mapped flags to the unchanged PE32 heap location. An independent
strict memory control then passes eight events. Engine files, original
inputs, producers, goldens and assertions stay unchanged; both complete
selections pass after that correction. This declared fixture correspondence
does not certify arbitrary native named-field aliasing.

Clean normal/HD products at observer-only `db9cdda44` pass the stock-map
direct-C diagnostic for all three entries. Prepared stock RedPotion records
exercise the class-unrestricted raw contract, preserving living host HP150
and poison0. The unowned ToxicCloud has native source/update pointers above
4 GiB and initial original-stock lifetime450; it replicates to the client
and the final frames show its green particles. Real queued audio supplies
three entry events plus one independent server-service control. The first
product attempt's incorrect immediate-audio assertion stays failed and
preserved. The observer correction changes none of the seven engine/test
files or six frozen original files. Both products exit normally, release
ports and retain private runtime data. No earned kill/campaign or physical
audible-fidelity credit is assigned.

Windows runs `41969128461` at engine `7b71b8889` and `41970766870` at product
source `db9cdda44` both pass: amd64 **786,234 / 11 skips**, 386 **766,504 /
94**. Each job preserves all 596 original Go/C leaves and seven actual
default-C conditions. Every full archive, API digest, raw job log, six
pre-execution PE mains and two clean server products per run are retained
and hash/header/source verified. Both exact primary 386 PEs retain the
existing Skeleton/Golem GOGC10 replay without rebuilding. This does not
recover the three missing mains or prove the old cancelled run's cause.

The current host-normal CPP view verifies **191 C sources / 474 headers**:
**3,474 active definitions / 283 integer-cast candidates / 41 typed-pointer
narrowing candidates / ten overlaps / zero warnings**. Three definitions and
only two explicit integer-cast candidates disappear: Potion's former pointer
conversion was implicit. The WIP capture remains labelled with its original
source; all 665 current C/header inputs and commit blobs are hash-bound to
clean `7b71b8889`, along with all 191 retained CPP outputs/logs. Cgo preambles
and other target macros remain outside
the scan; these counts are triage, not remaining-defect or completion totals.

Read-only next-target analysis identifies five remaining raw Skull/ArrowTrap
entries `54F9A0` through `54FC50`, totaling **751** original body bytes.
Reachable CFG boundaries exclude separate RET stubs at `54FCB0`/`54FCC0`;
the first 773-byte boundary overcount and its correction are retained.
The independent 753-input producer subsequently executes all 751 body bytes
and the existing 17-byte converter in both FPU profiles, with 53 original
reentries, 402 original enumeration callback calls, 276 actual FISTP calls
and 26 memory faults per profile. All heap/image/caller/nonvolatile/FPU
guards pass, and 303 complete outputs differ between profiles. Independent
reproduction matches encoded/decoded outputs and proof bytes. The original
reference adds five complete function seals and ten file-backed data records
(104 bytes), preserving every prior record and its order. The unchanged CLI
verifies all **3,367 code / 707 data ranges**. It rejects an unmarked new
executable-data record and a falsely file-backed virtual-zero tail. The
existing 4.0 constant and 2048-byte direction table receive no new data
credit. Virtual-zero and malformed-index fixture scope is explicit in
`src/server/testdata/skull_raw_native_original_54f9a0.md`.
The original reference alone assigns no actual unchanged-C fault credit.
A separate before-engine gate subsequently proves all five actual unchanged C entries SIGSEGV above
4 GiB after 19 independent native layout checks, three real C constructors,
52-byte update/eight-byte collide records, typed C direction/audio and whole
allocation/data guards pass. The two-package selection passes 39 events;
both actual pre-execution mains are retained. The first preparation wrongly
compared the complete C prefix912 to Go's allocation928. Fixture-only size
accounting now asserts the shared prefix and the two native-word Go suffix
independently, retaining every whole-allocation guard. That failed source,
logs and both executed mains remain preserved, with no old-C crash credit.
Before-engine evidence:
`ROOT/skull-update-native-entry-port/actual-old-C-causality-before-native-qualified-v2.json`.
Before native implementation, the independent whole-heap correspondence
passes all 753 inputs with highres/cgocheck2/checkptr=2 (757 test events).
The full immutable-output consumer compiles with the same independent
controls (758 test events), explicitly assigning no native comparison credit
while the five methods are absent. Original-only regeneration reproduces
both transport fixtures exactly. Both executed mains are retained before
startup. Proofs: `ROOT/skull-update-native-entry-port/independent-strict-memory-before-native-qualified-v1.json`
and `ROOT/skull-update-native-entry-port/frozen-complete-consumer-before-native-qualified-v1.json`.
The five public C entries now accept native `nox_object_t*` arguments.
All five exact old C bodies and intermediate helpers remain under `#if 0`.
The raw core retains all six live numeric dwords, cached update/collide
pointers, signed direction indexing, PC53 arithmetic/spills/FISTP, exact
fault and callback order, and shared-marker reentry. Ordinary Go dispatcher
admission and direction normalization are unchanged. Normal and strict HD
`cgocheck2`/`checkptr=2` selections each pass **7,147** test events in four
packages, including **3,012** complete immutable original Go/C leaves and
**12** actual default-C server conditions. All earlier selected terminal
identities/actions/multiplicities remain; normal and strict terminals match.
All eight actual selected mains were retained before execution, and all
13 frozen original/getter/consumer/transport files stay exact. The first
normal wrapper fails only in its post-test collector (expected three mains,
retained four); its successful tests/four mains and failed metadata remain
preserved. A fresh four-main normal gate passes completely. Subsequent full
local, product, CPP and native-CI results are recorded in the current retained
verification section of `porting-completion.md`. Selected proofs:
`ROOT/skull-update-native-entry-port/normal-related-original-and-default-C-qualified-v2.json`
and `ROOT/skull-update-native-entry-port/strict-HD-related-original-and-default-C-qualified-v1.json`.
Full original reproduction evidence:
`ROOT/skull-update-native-entry-port/complete-original-reference-reproduced-before-native-v1.json`.
Evidence: `ROOT/skull-update-native-entry-port/original-PE-byte-and-call-audit-v2.json`.

Before this three-entry port, the Golem host-normal CPP view verifies
**191 C sources / 474 headers**:
**3,477 active definitions / 285 integer-cast candidates / 41 typed-pointer
narrowing candidates / ten overlaps / zero warnings**. Only these two
integer candidates disappear relative to the Skeleton view. The original
working-tree capture at `41b5f6083` is not relabelled; its exact C/header
inputs are rebound to clean `5aaefaaa5`. Cgo preambles and other target
macros remain outside this scan. These are triage views, not a completion
percentage or remaining-defect denominator.

The Skeleton family now ports raw public entries `54A310`, `54A390`,
`54A4C0` and `54A750` to native object pointers. Engine `12af92f96`, completed
by `7c00b5765` and `aa26dfa24`, preserves all four old C bodies under
`#if 0`; ordinary Go dispatch/admission remains separate. Frozen original
execution covers all 1,189 bytes, 169 inputs and both FPU profiles, including
memory/divide faults.
Actual old C entries each fault above 4 GiB after complete native-layout and
real constructor/service positive controls. Selected normal/strict gates
each pass **10,720** events, including **676** complete original Go/C leaves
and all six default C conditions. The exact 386 PE GC10 replay exposes a live nil+offset
Go pointer during callback allocation/stack growth at `a24399707`. `aa26dfa24`
retains a native source reference across callbacks and projects malformed
nil-source addresses only in C. Valid origins stay typed pointers. Three
internal service argument types and fixture transport are corrected without
changing ported public C signatures, method behavior or golden/expected data;
the other eight reference files remain exact. Three forced-stack regressions pass **150** events
under GOGC10/cgocheck2/checkptr2/count50. Full local/product/native CI evidence
and all preserved failures are recorded in `porting-completion.md`.

The preserved host scan, captured at the original WIP and rebound by hashes
to clean `8882981b0`, verifies all **191 C sources and 474 headers**. Those
C/header inputs also remain exact at `aa26dfa24`; its new cgo preamble
helpers are outside this scan. It finds
**3,479 active definitions / 287 integer-cast candidates / 41 typed-pointer
narrowing candidates / ten overlaps / zero preprocessor warnings**. Four old
C definitions disappear, but only two cast candidates disappear: the other
two were forwarding entries. This covers host macOS ARM64 normal C
preprocessing, excluding cgo preambles and other target configurations;
these views are triage, not a remaining-defect denominator. Full original
preprocessed outputs and provenance remain under
`ROOT/skeleton-death-drop-native-entry-port`.

At `616b61d`, host macOS ARM64 normal preprocessing of all **191** top-level
`src/legacy/*.c` files finds **3,502** active function definitions. Real clang
preprocessing excludes the preserved `#if 0` original bodies; all 191
preprocessor logs have zero warnings. Full preprocessed outputs, input
hashes, function/caller inventories and scripts are retained under
`ROOT/monster-retreat-predicates-native-entry-port`.

The heuristic finds **303** definitions casting an integer parameter to a
pointer. **289** have a fixed 32-bit `int`/`int32_t`/`uint32_t` operand, while
**14** use native-width or other integer types. Of the 289, **26** have direct
non-test Go `C.symbol` references and **171** have direct active C callers.
References may store or compare callback addresses rather than invoke them.
Forwarding entries without their own cast, cgo preambles, aliases, pointer
returns, globals and integer fields need separate analysis. Other target
preprocessor configurations also remain outside this host inventory.

Semantic inspection is required before changing a candidate:

| Example | Classification |
| --- | --- |
| `548630` collision target and `548830` door data | Already use `uintptr_t`; these are not fixed 32-bit argument truncations. |
| `4597E0` server-options hide argument | Integer control flag, also returned through a legacy pointer-shaped result; a cast alone does not establish a pointer input. |
| `56F9E0` protected-mana argument | Integer protection handle resolved by `56F590`, with sentinel results; changing it to an object pointer would change its meaning. |
| `549D80` and related death symbols | Some Go references classify callback addresses and select existing native implementations. Raw C ABI and actual dispatcher behavior must be checked separately. |
| `545520`, `545580`, `5455B0` | Actual legacy-int public entries each SIGSEGV above 4 GiB after independent native-layout, typed sound/action/buff and whole-allocation positive controls pass. Frozen original comparison precedes the native port. |

The three retreat predicates now use typed `nox_object_t*` public arguments
and shared native Go cores. Their result remains the original canonical
integer. Raw entries retain original faults and short circuits; ordinary
callers keep their earlier admission checks. Original C bodies remain exact
under `#if 0`, and the frozen original getters/consumers are unchanged.

At ported source `43ae3d9`, the repeated host scan finds **3,499 active C
definitions / 301 integer-cast candidates / 287 fixed-32-bit candidates**.
Only the resume and cast predicates disappear from the cast inventory; the
third, forwarding retreat predicate had no cast of its own. All three typed
public ABIs are independently typechecked and compared with the original.
The fourteen native-width/other candidates remain separated. This scan
introduces no new fixed-32-bit candidate or preprocessor warning.

At that preceding `43ae3d9` source, raw `5456D0` still has an integer object
argument. No direct production call is found outside its definition/header;
the ordinary dispatcher already uses a native Go update. That classification
does not close indirect reachability. The subsequent actual C reproduction
SIGSEGV above 4 GiB after independent layouts, real native owner/Push
composition and typed sound/action/buff/predicate controls pass.

Runtime `8212e8c` ports raw `5456D0` to a typed `nox_object_t*` entry and shares
its update core with the ordinary dispatcher. The raw entry retains original
faults, pointer-load order, cached MUD/live owner behavior, unspilled distance
arithmetic and ordered action writes. Ordinary admission, including guarded
missing health, remains intact. Five original references are frozen before
engine changes, including a corrected C-prefix-versus-Go-EXT layout check;
the initial preparation failure and actual old C crash remain preserved.

The repeated `8212e8c` host scan finds **3,498 active C definitions / 300
integer-cast candidates / 286 fixed-32-bit candidates**. Only `5456D0` leaves
the fixed-width inventory. Fourteen native-width/other candidates remain
separate; no new candidate or preprocessor warning is introduced. Integer
object entries `5455E0`, `545790` and `5457C0` remain follow-up targets at that
source.
Their ordinary native dispatcher implementations do not port those raw C ABIs.

Runtime `7d404efc` subsequently ports ROAM start `545790` and cancel `5457C0`
to native object arguments and pointer returns, sharing their stores with the
ordinary dispatcher while retaining its admission rules. Clean `f6a41c78e`
has identical engine inputs and a corrected opaque-bit fixture preparation.
Both old actual C entries SIGSEGV above 4 GiB after native positive controls.
The independent original executes 75 instruction bytes and 1,321 contexts
per FPU profile, including six faults. The first frozen fixture's unaligned
typed-pointer construction fails strict preparation; a raw-byte replacement
is proved identical across complete 64 KiB allocations at untouched pre-engine
source, retaining original goldens/expected values/guards and all failed files.
The original four other references remain exact. Corrected normal/strict
selections each pass 21,126 events, with matching identities and no new skips.

The repeated host scan finds **3,496 active C definitions / 298 integer-cast
candidates / 284 fixed-32-bit candidates**. Only the two ROAM entries leave
the fixed-width inventory; no new candidate or preprocessor warning is added.
Raw cancel keeps signed unchecked native array arithmetic. Diagnostic
out-of-array projections do not establish named-field alias equivalence after
pointer expansion or certify malformed states; valid slots and ordinary
empty/invalid-head behavior have separate checks.

An additional scan reuses all **191 hash-verified preprocessed C inputs** at
`f6a41c78e`. It finds **45 definitions** explicitly casting a standalone pointer
parameter value to a fixed 32-bit integer; eleven overlap the earlier
all-integer candidate inventory. Scalar field/index/call operands are excluded;
the preliminary broader 100-match inventory remains preserved. Twelve of the
45 have direct non-test Go C.symbol references, which may store callback
addresses rather than invoke them. These views must not be added into a
remaining-defect total. They are semantic triage, with local aliases,
pointer-shaped returns,
callbacks, globals/fields and other narrowing expressions still outside the
expression scan. The full inventory and provenance are retained in
`ROOT/monster-roam-lifecycle-native-entry-port/active-C-typed-pointer-parameter-narrowing-inventory-v2.json`.

For example, `544A00` accepts `nox_object_t*` but explicitly casts it to `int`
before computing the position address. It also returns an integer-shaped
object pointer and stores the selected pointer in uint32 scratch. Its callback
`544A40` still takes two integer object arguments; outer edible-check `5455E0`
is another legacy-int public entry. This family requires its own original
execution, actual C reproductions, native scratch/return and ordinary-caller
analysis before porting. No crash or completion credit is inferred from these
new static findings alone.

Runtime `c351c49c0` subsequently ports all three edible-family entries.
`5455E0` returns a native action-slot pointer, `544A00` uses native search
input/result/shared scratch, and `544A40` accepts native candidate/owner
pointers. Raw live globals, nested search and fault order remain distinct
from ordinary admission and local scratch. All three actual old C entries
fault above 4 GiB after native positive controls. Eight original references
are frozen before the engine change; each FPU profile executes 3,406
contexts, including thirteen faults, across 439 instruction bytes. Normal
and strict selections each pass 14,761 events, including fifty fresh actual-C
production children, without changing those frozen references.

The new hash-bound host scan finds **3,493 active definitions / 297 integer-
cast candidates**. Only `544A40` leaves that cast view: forwarding `5455E0`
was missed because it had no cast of its own, while `544A00` belonged to the
typed-parameter view. The latter now contains **44 definitions**, eleven
overlapping the integer-candidate view. Preprocessor warnings remain zero.
Source/header hashes are independently rebound to clean `c351c49c0`;
earlier working-tree snapshots are not relabelled as clean-source captures.
Both inventories and their provenance remain under
`ROOT/monster-retreat-edibles-native-entry-port`.

The remaining direct Go references need semantic classification: several
parser casts reduce successful non-null results to a boolean, some references
identify callbacks that already dispatch to native Go implementations, and
others call raw C entries. In particular secret-wall packet entries `4DF120`
and `4DF180` accept pointers but narrow them internally, and truncate player-
unit traversal pointers. Their existing ordinary Go implementation does not
close those public C paths. Original execution and actual C reproduction
must precede a port; a static match supplies no crash or completion credit.

Runtime `f6672bd1c` ports both secret-wall packet entries to the existing
native wall record type and full native unit/update/player pointers. Raw
live traversal, cached wall WORD, unchanged packet identity, zero return and
original faults remain separate from the ordinary guarded player snapshot.
Seven original references are frozen before engine changes; both original
FPU profiles execute 172 instruction bytes and 1,188 contexts, including
26 faults, with byte-identical outputs. Both actual old C entries SIGSEGV
above 4 GiB after independent native controls. Normal/strict comparisons and
fourteen fresh default-C pipeline children pass in each profile.

The repeated host scan now finds **3,491 active definitions / 297 integer-
parameter cast candidates**. The separate typed-pointer view contains **42
definitions**, retaining eleven overlaps with the integer view. Only
`4DF120` and `4DF180` leave the typed view; all prior integer-candidate
identities remain. All 191 C inputs and headers match clean `f6672bd1c`, with
zero preprocessor warnings. The original working-tree captures retain their
actual provenance under `ROOT/secret-wall-state-native-entry-port`.

At the preceding `f6672bd1c` source, raw wall-destroyed entry `4DF0A0` remains
an integer-pointer candidate.
Its existing ordinary Go counterpart does not port its public C ABI. The
complete 118-byte original body has distinct direct-Send return and recipient-
32 broadcast paths. Both original FPU profiles execute 1,974 contexts,
including 43 faults, with byte-identical complete outputs. This is original
execution evidence only: its native getter/consumer, actual C reproduction
and port are subsequent gates under `ROOT/wall-destroyed-native-entry-port`.

Runtime `c335ee23d` subsequently ports that public entry to a native wall
argument, retaining the signed C-int recipient/result and direct-Send versus
recipient-32 broadcast behavior. The raw player traversal core is shared
with both preceding secret-wall entries. Six references are frozen before
engine changes; the actual old C entry faults above 4 GiB in two routing
modes after native controls. Normal/strict selections each pass 6,363 events,
including thirteen new and fourteen preceding actual default-C children,
without changing the 4,312 prior inputs or six frozen references.

The new hash-bound host scan finds **3,490 active definitions / 296 integer-
parameter cast candidates**. Only `4DF0A0` leaves that view. The typed-pointer
view retains **42 definitions / eleven integer-view overlaps**, with zero
preprocessor warnings. All 191 C source/header hashes match clean
`c335ee23d`; no working-tree capture is retrospectively relabelled.

Engine `b65798bc5` then ports raw Chakram driver `4EB250` and callback
`4EB340`, including native object/point/result pointers and shared pointer
scratch. Original integer class bits replace the old numeric float cast.
Ten references are frozen first; the actual old driver crashes above 4 GiB
after native controls, while the callback reproduces a valid-target class
failure. Complete original execution covers 376 bytes and 272 contexts per
FPU profile, including nine faults. Ordinary native startup rounding also
fails 75 of 99 original comparisons before correction; those failures remain
preserved. Normal/strict selections subsequently each pass 7,618 events,
including fourteen actual default-C production children per profile.

The hash-bound host scan now finds **3,488 definitions / 294 integer-cast
candidates**. Only these two entries leave that view. The typed-pointer view
has **41 candidates / ten overlaps**, with only `4EB340` removed. All other
candidate identities remain and all 191 preprocessing logs have zero
warnings. The manifest's existing 4,043 records remain unchanged. Working-
tree snapshots keep their original source labels and are rebound by exact
C source/header hashes to the committed engine. A clean ARM64 product and
six host E2Es subsequently qualify. Linux's four native CI gates and a
fresh full Windows amd64/386 run pass. The earlier Windows 386 original
Trigger nil-fault process termination and its exact binaries remain
preserved; corrected exact-PE replays complete but do not identify its
cause. Both macOS 26/15 CI runs fail to acquire runners. Five native local
ARM64 test profiles pass instead. Across those five local and six remote
profiles, every earlier terminal identity/action/multiplicity remains,
with 5,176 additional passes per ordinary profile and 5,181 in strict,
zero new skips and zero emitted warnings. This supplies no passing macOS
remote-CI credit.

The next review covers raw death entries `549D80`, `549E00`, `549E70` and
`54A250`, whose public object arguments are still fixed-width integers.
Existing Go references select ordinary native callbacks and do not close
those raw ABIs. Pre-engine original execution covers all 282 instruction
bytes and 305 inputs per FPU profile, with byte-identical complete outputs.
Eight faults occur in explicitly declared world position reads; none occur
in these original instructions. Reentrant calls execute original bodies,
and complete image/64 KiB heap/caller/register/FPU checks pass. A push-world
mutation demonstrates that later damage/spark calls read the live point.
Six original input/producer/golden/provenance files are subsequently frozen
before the engine change. Both published producers replay byte for byte.
Four nonoverlapping manifest seals add these 282 bytes, retaining every
previous record, its order and metadata: **3,354 code / 693 data / 4,047
total records**; all 21 verifier unit checks pass. The full Go CLI still
rejects the earlier `5471F4` jump-table data in an executable section; the
unchanged preceding manifest reproduces the identical rejection. All 4,047
range hashes and raw PE bounds pass an independent byte check, with both
CLI failures retained and no passing full-CLI credit. The initial publication
preflight rejects a global sort before any source mutation because it would
change the prior record order; the failed preparation is retained and the
new records are appended instead. Getter/consumer freezing, actual
above-4-GiB C reproductions and the port remain pending under
`ROOT/monster-death-explosion-native-entry-port`; no crash or new native-port
credit is inferred from this preparation.

After the ten-reference freeze at `995a01e0f`, the four entries are ported to
native object arguments and the ordinary callback shares their live-point
core. All four actual old C calls previously faulted above 4 GiB after
native layout/full-record and real typed C packet/push controls. Eleven of
289 ordinary original comparisons exposed copied-point mismatches before
the correction. Normal/strict selections now each pass 9,455 events, retain
all 7,618 preceding wall/Chakram events and nineteen earlier death controls,
and add 1,818 family events. Eight fresh default-C root-server children per
profile qualify real map/ray/C-target/packet/audio/deletion composition;
the target damage endpoint is explicitly captured, not an HP-gameplay claim.
All frozen references stay unchanged. The repeated hash-bound host scan
finds **3,484 definitions / 290 integer-cast candidates**: only these four
leave that inventory. Typed-pointer candidates remain **41**, with ten
overlaps and zero preprocessing warnings.

Engine `46f8d9027` subsequently qualifies all seven controlled native-product
E2E lanes and all eleven local/remote test profiles. Each profile preserves
the complete preceding terminal test identities/actions/multiplicities and
adds only 1,818 passes, with no new skips or build warnings. The exact-source
products, available full test executables, ZIPs and complete logs are retained
under `ROOT/monster-death-explosion-native-entry-port` and its product E2E
directory. Full profile counts and scope are recorded in the completion
document; static triage counts still earn no completion percentage.

Next, raw `nox_xxx_monsterDeadTroll_54A270(int)` narrows the source object,
narrows the constructor result again for `createAt`, and reads the created
object's update pointer through PE32 `uint32_t[187]`. Independent native C
controls establish prefix size 912, position offsets 60/64, update offset
872 and an eight-byte update pointer. Its already sealed original body is
154 bytes, plus the 17-byte original converter. Two FPU profiles each execute
all 171 bytes across 136 inputs, retain eleven original faults and differ in
49 complete outputs; both producer and input replays are byte-exact. These
preparations live in `ROOT/troll-death-native-entry-port`. No old-C runtime
crash or native-port credit is inferred before the pending frozen consumers,
positive-control fault reproduction and engine change. The user's remaining
five historical product copies are nonessential; further copy search and
recovery gates are stopped, retaining their hash/missing-state records.

Build, strict-pointer, product and CI results belong in
[porting-completion.md](porting-completion.md), with their exact source
revision. Static inventory changes alone earn no campaign, audio, runtime
stability or overall 100% completion credit.

The Troll references are subsequently frozen in `f77fdc7f6` and `d1dd3eb02`
before changing the public entry. The actual old C call faults above 4 GiB
after the full native layout and real C constructor/update/whole-record
controls pass. The native entry uses a typed source, typed constructor result
and entry-cached native update pointer; its exact old C body remains under
`#if 0`. All 136 inputs in both FPU profiles compare through Go and the real
C symbol without changing any frozen reference. Four default-C root children
also exercise real create/ownership/AUD/balance/FPS, including a live update
replacement and allocation failure before a nil source is read.

The repeated host scan has **3,483 active definitions / 289 integer-cast
candidates**; only this one old C definition and its public declaration change
in the tracked C/header sources. The independent typed-pointer pass retains
**41 candidates / ten overlaps**. The unchanged ordinary callback keeps its
existing admission guards. Product and full native CI qualification remain
separate gates.
