"""Exercise wall references, tile erasure, debug list removal and type limits."""

import hashlib
import sys
from pathlib import Path

from game_exe_x86 import OriginalX86


def wall_handles(vm):
    ref, saved, live, buckets = (vm.data + x for x in (0, 32, 64, 0x1000))
    vm.write(0x611C2C, buckets)
    vm.write(ref, 0)

    def observe(ptr):
        return tuple(vm.run(addr, ptr) for addr in (0x5272B0, 0x5272F0, 0x527330))

    assert observe(0) == observe(ref) == (0xFFFFFFFF,) * 3
    vm.write(ref, saved)
    vm.cpu.mem_write(saved, bytes([2, 8, 17, 0, 0, 10, 12]))
    assert observe(ref) == (0, 0, 17)
    for x, flags, want in ((10, 0, (251, 6, 17)), (11, 0, (0, 0, 17)),
                           (10, 0x10, (0, 0, 17)), (10, 0x20, (0, 0, 17))):
        vm.write(buckets + 4 * ((x << 8) + 12), live)
        vm.cpu.mem_write(saved + 5, bytes([x]))
        vm.cpu.mem_write(live, bytes([6, 251, 21, 0, flags, x, 12]))
        assert observe(ref) == want
    print("7 wall cases x 3 lookups")


def erase(vm):
    ref, state = vm.data, 0x97CB60
    vm.write(ref, 0, 1, 2)
    assert vm.run(0x51D6A0, 0) == vm.run(0x51D6A0, ref) == 0
    assert vm.read(ref, 3) == [0, 1, 2]
    # Observe the original save, restore and handle writes. Stub the
    # definition scan and the two map edits at their return boundaries.
    events = []

    def select_none():
        assert bytes(vm.cpu.mem_read(vm.arg(0), 5)).upper() == b"NONE\0"
        vm.write(state, 255)
        events.append("select")
        vm.ret(1)

    def paint():
        assert vm.arg(0) == ref + 4 and vm.read(state) == [255]
        vm.write(state + 24, mode)
        events.append("paint")
        vm.ret(painted)

    def rebuild():
        assert vm.arg(0) == ref + 4
        events.append("rebuild")
        vm.ret(rebuilt)

    vm.callbacks.update({0x51D4D0: select_none, 0x51D8F0: paint, 0x527380: rebuild})
    saved = list(range(7, 25))
    for painted, mode, rebuilt in ((0, 1, 0), (1, 1, 0), (1, 1, 1), (1, 0, 0), (1, 2, 0)):
        vm.write(ref, 99, 1, 2)
        vm.write(state, *saved)
        success = painted and (mode != 1 or rebuilt)
        assert vm.run(0x51D6A0, ref) == int(success)
        assert events == ["select", "paint"] + (["rebuild"] if painted and mode == 1 else [])
        events.clear()
        assert vm.read(ref, 3) == ([0, 0, 0] if success else [99, 1, 2])
        expected = saved.copy()
        if not success:
            expected[0], expected[6] = 255, mode
        assert vm.read(state, 18) == expected
    print("7 erase cases, all 18 state words")


def debug_records(vm):
    first, second, last, token = (vm.data + x for x in (0, 0x200, 0x400, 0x600))
    released = []

    def release():
        released.append(vm.arg(1))
        vm.ret()

    vm.callbacks[0x414330] = release
    vm.write(0x83C89C, first)
    for node, key, following, previous in ((first, b"Name", second, 0), (second, b"name", last, first),
                                           (last, b"name", 0, second)):
        vm.cpu.mem_write(node, key + b"\0")
        vm.write(node + 0x150, following, previous)
    for key, expected, head in ((b"NAME", [], first), (b"name", [second], first),
                                (b"Name", [second, first], last), (b"name", [second, first, last], 0)):
        vm.cpu.mem_write(token, key + b"\0")
        vm.run(0x57C5A0, token)
        assert released == expected and vm.read(0x83C89C) == [head]
        if head:
            assert vm.read(head + 0x154) == [0]
        if len(released) == 1:
            assert vm.read(first + 0x150) == [last] and vm.read(last + 0x154) == [first]
    print("4 debug removals, first exact match")


def object_types(vm):
    vm.write(0x5B82A8, 7)
    for value in (-1, 0, 1, 7, 8, 0x7FFFFFFF, 0x80000000):
        vm.write(0x97CB90, 123)
        valid = 0 <= value <= 7
        assert vm.run(0x527980, value) == int(valid)
        assert vm.read(0x97CB90) == [value if valid else 123]
    print("7 object type selections")


def check(vm):
    wall_handles(vm)
    erase(vm)
    debug_records(vm)
    object_types(vm)


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    check(OriginalX86(image, {}))
