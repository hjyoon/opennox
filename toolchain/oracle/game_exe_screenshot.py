"""Capture the original BMP conversion at the file interface, without writing files."""

import hashlib
import struct
import sys
from pathlib import Path

from unicorn.x86_const import UC_X86_REG_EIP, UC_X86_REG_ESP

from game_exe_x86 import OriginalX86


def check(vm):
    settings, pixels, temp = vm.data, 0x22000000, 0x22020000
    vm.cpu.mem_map(pixels, 0x50000)
    colors = (0x7C00, 0x03E0, 0x001F, 0x7FFF, 0x0000, 0x4210, 0x8000, 0xFFFF)
    vm.cpu.mem_write(settings, b"nox\0")
    vm.cpu.mem_write(pixels, struct.pack("<8H", *colors))
    vm.write(0x6DCBB8, pixels, 4, 2, 0)
    writes, events = [], []

    def string(ptr):
        return bytes(vm.cpu.mem_read(ptr, 32)).split(b"\0")[0]

    def name():
        fmt = string(vm.arg(1))
        args = (string(vm.arg(2)), vm.arg(3)) if b"%d" in fmt else (string(vm.arg(2)),)
        vm.cpu.mem_write(vm.arg(0), fmt % args + b"\0")
        vm.ret()

    def alloc():
        assert vm.arg(0) == len(colors) * 3
        events.append("alloc")
        vm.ret(temp)

    def open_file():
        assert string(vm.arg(1)) == b"wb"
        events.append(string(vm.arg(0)))
        vm.ret(opened)

    def write():
        writes.append(bytes(vm.cpu.mem_read(vm.arg(0), vm.arg(1) * vm.arg(2))))
        vm.ret(vm.arg(2))

    def release(action):
        events.append(action)
        vm.ret()

    vm.callbacks.update({0x565C27: name, 0x403560: alloc, 0x56586C: open_file, 0x565A02: write,
                         0x407533: lambda: release("close"), 0x40425D: lambda: release("free")})
    for sequence, opened, path in ((1, 1, b"nox1.bmp"), (0, 1, b"nox.bmp"), (1, 0, b"nox3.bmp")):
        vm.write(settings + 0x400, sequence, 0)
        vm.run(0x46D950, settings)
        assert events == ["alloc", path] + (["close", "free"] if opened else []), events
        events.clear()
        if opened:
            assert list(map(len, writes)) == [14, 40, 12, 12]
            assert writes[0][:2] == b"BM" and struct.unpack_from("<iiHH", writes[1], 4) == (4, 2, 1, 24)
            assert writes[2] == bytes.fromhex("000000 808080 000000 f8f8f8")
            assert writes[3] == bytes.fromhex("0000f8 00f800 f80000 f8f8f8")
        else:
            assert not writes
        writes.clear()
    print("3 captures, RGB555 maximum 248, bottom-up BGR, no free on failed open")

    # Run the whole converter, including the high bit, for each input word.
    colors = range(65536)
    vm.cpu.mem_write(pixels, struct.pack("<65536H", *colors))
    vm.write(0x6DCBB8, pixels, 256, 256)
    opened = 1
    vm.write(vm.stack, vm.stop, settings)
    vm.cpu.reg_write(UC_X86_REG_ESP, vm.stack)
    vm.cpu.emu_start(0x46D950, vm.stop, count=2000000)
    assert vm.cpu.reg_read(UC_X86_REG_EIP) == vm.stop
    assert events == ["alloc", b"nox4.bmp", "close", "free"]
    assert len(writes) == 258
    expected = bytes(((pixel >> shift) & 31) << 3 for pixel in colors for shift in (0, 5, 10))
    assert b"".join(reversed(writes[2:])) == expected
    print("65536 input words converted by GAME.EXE")


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    check(OriginalX86(image, {}))
