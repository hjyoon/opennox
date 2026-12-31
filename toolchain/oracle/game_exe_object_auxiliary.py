"""Replay the unregistered object helpers with controlled service callbacks."""

import hashlib
import sys
from pathlib import Path

from game_exe_x86 import OriginalX86


def check_motion(vm, unit, update):
    calls = []
    vm.write(0x833E60, 25)
    for entry, action in ((0x534870, 33), (0x5348A0, 34)):
        for kind, results in [(8, []), (25, [0, 0]), (25, [1, 0]), (25, [0, 2])]:
            def push():
                assert vm.arg(0) == unit
                calls.append(vm.arg(1))
                vm.ret(results[len(calls) - 1])

            vm.write(unit + 4, kind)
            vm.callbacks[0x50A260] = push
            calls.clear()
            assert vm.run(entry, unit) == (results[-1] if results else 0)
            assert calls == ([61, action] if results else [])

    for volume, level, expected in [(0, 42, 0), (100, 42, 42), (33, 99, 32),
                                    (33, -99, -32), (200, 90, 180), (-1, 250, -2),
                                    (0x40000000, 4, 0), (1, -2147483648, -21474836)]:
        def attenuate():
            assert [vm.arg(i) for i in range(3)] == [7, unit, update]
            vm.write(0x753B88 + 7 * 28, volume)
            vm.ret(level)

        vm.callbacks[0x501AF0] = attenuate
        assert vm.run(0x501BB0, 7, unit, update) == (expected & 0xFFFFFFFF)

    calls.clear()

    def random():
        calls.append((vm.arg(0), vm.arg(1)))
        vm.ret(vm.arg(1))

    vm.callbacks[0x415FA0] = random
    vm.write(unit + 0x2EC, update)
    vm.write(update, 2)
    for step in range(1, 9):
        vm.run(0x53AE00, unit)
        assert vm.read(unit + 0x58, 2) == [0x40800000, 0]
        if step < 8:
            assert vm.read(update) == [(step // 2 << 16) + 2 - step % 2]
    assert vm.read(update) == [0x13C]
    vm.write(unit + 0x58, 0x41100000, 0xC0400000)
    for _ in range(60):
        vm.run(0x53AE00, unit)
    assert vm.read(unit + 0x7C) == [255 << 16] and vm.read(update) == [2]
    assert vm.read(unit + 0x58, 2) == [0x41100000, 0xC0400000]
    vm.write(update, 0x100)
    vm.run(0x53AE00, unit)
    assert vm.read(update) == [0x1FF] and calls == [(5, 60), (0, 255)]


def check_state(vm, unit, update):
    trade, a, b, other, table = [vm.data + i * 1024 for i in range(8, 13)]
    code = 0x8000000A
    vm.write(trade + 0x14, a)
    vm.write(a, unit, 0, b)
    vm.write(b, other, 0, 0)
    vm.write(unit + 0x24, code)
    vm.write(other + 0x24, code)
    assert vm.run(0x5100A0, trade, code) == unit
    assert vm.run(0x5100A0, trade, 10) == 0
    for flags in (1, 0x1000001):
        vm.write(unit + 0x10, flags)
        vm.write(unit + 0x2E8, 1234)
        vm.run(0x53E2B0, unit)
        assert vm.read(unit + 0x10) == [0x41 if flags == 1 else flags]
        assert vm.read(unit + 0x2E8) == [0 if flags == 1 else 1234]

    def audio():
        assert [vm.arg(i) for i in range(4)] == [sound, unit, 0, 0]
        calls.append("audio")
        vm.write(unit + 0x2EC, other)
        vm.ret()

    def script():
        assert [vm.arg(i) for i in range(3)] == [update + 0x4D0, other, unit]
        calls.append("script")
        vm.ret(99)

    vm.callbacks.update({0x501960: audio, 0x502490: script})
    vm.write(unit + 8, 2)
    for sound in (-1, 0, 301):
        calls = []
        vm.write(unit + 0x2EC, update)
        vm.write(update + 0x1E8, table if sound >= 0 else 0)
        vm.write(table + 0x44, sound)
        assert vm.run(0x533030, unit, other) == 99
        assert calls == (["audio", "script"] if sound >= 0 else ["script"])


def check_deaths(vm, unit, spawned):
    vm.write(0x85B3FC, 30)
    position = [0x41300000, 0xC1B00000]
    radius = 0x41F00000

    def record(name, args, result=0):
        def callback():
            assert [vm.arg(i) for i in range(len(args))] == args, name
            calls.append(name)
            vm.ret(result)
        return callback

    def lookup():
        assert bytes(vm.cpu.mem_read(vm.arg(0), 32)).split(b"\0")[0] == kind
        vm.ret(22)

    def create():
        assert vm.arg(0) == 22
        calls.append("new")
        vm.write(unit + 0x38, *position)
        vm.ret(spawned if success else 0)

    vm.callbacks.update({
        0x4E3AA0: lookup, 0x4E3450: create,
        0x4DAA50: record("place", [spawned, 0, *position, 0]),
        0x415FA0: record("random", [45, 75], 50),
        0x511660: record("decay", [spawned, 1500]),
        0x4E25B0: record("damage", [unit + 0x38, radius, radius, 1, 1, unit, 0]),
        0x4E5CC0: record("delete", [unit]),
    })
    for entry, kind, sound in [(0x54DF40, b"BlackPowderBarrelBreaking", 285),
                               (0x54E0D0, b"SmallFlame", 282)]:
        vm.callbacks[0x501960] = record("audio", [sound, unit, 0, 0])
        for success in (False, True):
            calls = []
            vm.write(unit + 0x38, 0, 0)
            vm.run(entry, unit)
            expected = ["new"] + (["place"] if success else [])
            if sound == 282:
                expected += (["random", "decay"] if success else []) + ["damage"]
            assert calls == expected + ["audio", "delete"]


def check(vm):
    unit, update = vm.data, vm.data + 4096
    check_motion(vm, unit, update)
    check_state(vm, unit, update)
    check_deaths(vm, unit, vm.data + 16384)
    print("GAME.EXE: mimic, audibility, drift, trade, enabled flag, enemy report and two death effects.")


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    check(OriginalX86(image, {}))
