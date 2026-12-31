"""Probe the original drawing flags, Options exit and MMX screen operations."""

import hashlib
import struct
import sys
from pathlib import Path

from game_exe_x86 import OriginalX86


def drawing(vm):
    windows, calls = vm.data, []
    vm.write(0x581230, windows)
    vm.callbacks[windows] = lambda: vm.ret(pop=1)
    vm.callbacks[0x48C870] = lambda: vm.ret(5)
    vm.callbacks[0x444D90] = lambda: vm.ret(1)

    def draw():
        calls.append([vm.arg(i) for i in range(4)])
        vm.ret(1)

    vm.callbacks[0x48A040] = draw
    for width in (640, 641, 671, 672, 800, 1024):
        for flags in (0, 0x10, 0x18, 0x100, 0x318):
            assert vm.run(0x444AC0, 23, width, 480, 16, flags) == 1
            assert vm.read(0x69D778) == [1]
            assert vm.read(0x974840) == [flags | 0x120]
            assert calls.pop() == [23, width & ~31, 480, 16]
    for flags, pitch in ((4, 0), (0x14, 640), (0x15, 1280), (0x16, 1280)):
        assert vm.run(0x444AC0, 23, 671, 480, 16, flags) == int(pitch != 0)
        assert not calls
        if pitch:
            assert vm.read(0x97484C) == [640]
            assert vm.read(0x974864) == [pitch]


def options(vm):
    trace = []
    anim, root, callback = vm.data, vm.data + 256, vm.data + 512
    vm.write(0x7141C0, anim)
    vm.write(0x7141AC, root)
    vm.write(anim + 0x34, callback)

    def event(label, arg=None):
        if arg is not None:
            assert vm.arg(0) == arg
        trace.append(label)
        vm.ret()

    vm.callbacks[0x43C570] = lambda: event("free", anim)
    vm.callbacks[0x46C4E0] = lambda: event("destroy", root)
    vm.callbacks[0x4A1A40] = lambda: event("enable", 1)
    vm.callbacks[callback] = lambda: event("transition")
    for game, menu in ((16, 16), (8, 8), (8, 16), (16, 8)):
        vm.write(0x59D68C, game)
        vm.write(0x59D698, menu)
        vm.write(0x699184, 0)
        trace.clear()
        assert vm.run(0x4AAA10) == 1
        assert vm.read(0x59D698) == [game]
        assert vm.read(0x699184) == [int(game != menu)]
        assert trace == ["free", "destroy", "enable"] + (["transition"] if menu == game else [])


def scanlines(vm):
    rows = vm.data
    vm.write(0x7122D4, 3)
    vm.write(0x7122EC, rows)
    vm.write(rows, rows + 16, 0, rows + 48)
    vm.write(rows + 24, rows + 32)
    vm.callbacks[0x4144D0] = vm.ret
    vm.run(0x49AEE0)
    assert vm.read(0x7122C4, 3) == [1, 3, 2] and vm.read(rows, 3) == [0, 0, 0]
    vm.write(0x7122B8, 7)
    vm.run(0x49B3C0)
    assert vm.read(0x7122C4, 3) == [0, 0, 0] and vm.read(0x7122B8) == [0]
    assert vm.read(0x7122C0) == [3]


def pixel_modes(vm):
    for cpu in (0, 1):
        for disabled in (0, 1, 0xFFFFFFFF):
            vm.write(0x699164, disabled)
            vm.callbacks[0x444D90] = lambda: vm.ret(cpu)
            assert vm.run(0x430D40) == (0 if disabled else cpu)
        for mode in (0, 1, 2):
            vm.write(0x974848, mode)
            vm.write(0x974860, cpu)
            vm.write(0x713204, 0, 0)
            vm.run(0x49CB50)
            dim, subtract = ((0x49D680, 0x49DB20),
                             (0x49D770, 0x49DC70) if cpu else (0x49D6F0, 0x49DBB0),
                             (0, 0))[mode]
            assert vm.read(0x713204, 2) == [dim, subtract]

    vm.write(0x974848, 1)
    vm.run(0x49CB50)
    # RGB555 settings of the 16-bit target. Use the game's own color setter.
    for i, (mask, shift) in enumerate(((0x7C00, 7), (0x03E0, 2), (0x001F, 3))):
        vm.write(0x975280 + i * 8, *([mask * 0x10001] * 2))
        vm.write(0x9752B0 + i * 8, shift, 0)
    vm.write(0x973FA8, 0x974420)
    vm.write(0x973C94, vm.data)
    pixels = vm.data + 64
    vm.write(vm.data, pixels)
    digest = hashlib.sha256()
    for amount in range(256):
        words = [(i * 1103 + amount * 271) & 0xFFFF for i in range(35)]
        vm.cpu.mem_write(pixels, struct.pack("<35H", *words))
        vm.run(0x433F10, amount, amount, amount)
        vm.run(0x49D0F0, 0, 0, 35, 1)
        digest.update(vm.cpu.mem_read(pixels, 70))
    assert digest.hexdigest() == "c8f65cacaa615839bb18cd828dc8c548e7dd9abf0f8e1d9e3eac6aa4d5da8078"
    print("RGB555 subtract 256 x 35", digest.hexdigest())


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    for check in (drawing, options, scanlines, pixel_modes):
        check(OriginalX86(image, {}))
        print(check.__name__, "OK")
