"""Execute the separate directional search, polygon test and AI name converters."""

import hashlib
import struct
import sys
from pathlib import Path

from unicorn.x86_const import UC_X86_REG_FPCW

from game_exe_x86 import OriginalX86


def bits(x):
    return struct.unpack("<I", struct.pack("<f", x))[0]


def check_search(vm):
    guard, target = vm.data, vm.data + 0x400
    vm.cpu.reg_write(UC_X86_REG_FPCW, 0xE7F)
    vm.write(guard + 0x38, bits(1000), bits(1000))
    vm.write(target + 8, 4)
    for quest in (0, 1):
        def scan():
            assert [vm.arg(i) for i in range(4)] == [
                guard + 0x38, bits(640 if quest else 250), 0x533460, guard]
            vm.ret()
        vm.callbacks[0x40A5C0] = lambda: vm.ret(vm.arg(0) & (quest << 12))
        vm.callbacks[0x517F90] = scan
        assert vm.run(0x5333F0, guard) == 0
        assert vm.read(0x833C40, 2) == [bits(10000000), 0]
        assert vm.read(0x833C4C) == [1]

    vm.callbacks[0x5330C0] = vm.callbacks[0x5370E0] = lambda: vm.ret(1)
    vm.callbacks[0x4FF350] = lambda: vm.ret(0)
    for dx, dy, expected in [(100, 0, True), (-100, 0, False), (0, 100, False),
                             (50, 86.60254, False), (50, 86.6, True)]:
        vm.write(target + 0x38, bits(1000 + dx), bits(1000 + dy))
        vm.write(0x833C40, bits(10000000), 0)
        vm.run(0x533460, target, guard)
        assert vm.read(0x833C44) == [target if expected else 0], (dx, dy)


def check_zones(vm):
    player, update, info, monster, other, a, b = [vm.data + i * 4096 for i in range(1, 8)]
    vm.write(player + 8, 4)
    vm.write(player + 0x2EC, update)
    vm.write(update + 0x114, info)
    vm.write(info + 0xE50, 12)
    vm.write(monster + 8, 2)
    vm.write(monster + 0x38, bits(1.9), bits(-2.8))

    def lookup():
        assert vm.read(vm.arg(0), 2) == [1, 0xFFFFFFFE] and vm.arg(1) == 0
        vm.ret(b)

    vm.callbacks[0x4214A0] = lambda: vm.ret(a if vm.arg(0) == 12 else 0)
    vm.callbacks[0x4217B0] = lookup
    vm.write(a + 0x82, 213)
    for zone in (0, 212, 213):
        vm.write(b + 0x82, zone)
        for x, y in [(player, monster), (monster, player)]:
            assert vm.run(0x533610, x, y) == int(zone == 213)
            assert vm.run(0x533610, x, other) == 1
            assert vm.run(0x533610, other, y) == 1


def check_labels(vm):
    scratch, result = vm.data + 0x8000, vm.data + 0x8100

    def label(address):
        return bytes(vm.cpu.mem_read(address, 24)).split(b"\0")[0]

    # Store the PE32 float return from ST(0) without changing its precision.
    store = vm.data + 0x8200
    vm.cpu.mem_write(store, b"\xd9\x1d" + struct.pack("<I", result))
    for value, name in [(0.83, b"HOSTILE"), (0.5, b"NORMAL"), (0.16, b"PASSIVE"), (0, b"LOBOTOMIZED")]:
        assert label(vm.run(0x534490, bits(value))) == name
        for token, expected in [(name, value), (name.lower(), 0.5)]:
            vm.cpu.mem_write(scratch, token + b"\0junk")
            vm.run(0x5344C0, scratch)
            vm.run_fragment(store, store + 6)
            assert vm.read(result) == [bits(expected)]
    for value in (1, float("nan")):
        assert label(vm.run(0x534490, bits(value))) == b"HOSTILE"
    names = [b"INTERRUPT", b"DEFENSE", b"HARASSMENT", b"OFFENSE", b"RETREAT"]
    for index, name in enumerate(names):
        assert label(vm.run(0x534530, index)) == name
        for token, expected in [(name, index), (name.lower(), 3)]:
            vm.cpu.mem_write(scratch, token + b"\0junk")
            assert vm.run(0x534550, scratch) == expected
    for index in (-1, 5):
        assert label(vm.run(0x534530, index)) == names[0]


def check(vm):
    check_search(vm)
    check_zones(vm)
    check_labels(vm)
    print("GAME.EXE: two radii, five cone candidates, audio polygons and both AI label tables.")


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    check(OriginalX86(image, {}))
