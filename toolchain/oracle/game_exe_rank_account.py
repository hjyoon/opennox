"""Check F9 account measurement and row arguments before the CRT and GUI calls."""

import hashlib
import sys
from pathlib import Path

from unicorn.x86_const import UC_X86_REG_EBP, UC_X86_REG_EBX, UC_X86_REG_EDI, UC_X86_REG_ESI

from game_exe_x86 import OriginalX86


def check(vm):
    def template():
        assert vm.cpu.mem_read(vm.arg(1), 6) == "%S\0".encode("utf-16le")
        assert vm.cpu.mem_read(vm.arg(2), 12) == b"(wwwwwwwww)\0"
        vm.cpu.mem_write(vm.arg(0), "(wwwwwwwww)\0".encode("utf-16le"))
        vm.ret()

    def measure():
        assert vm.cpu.mem_read(vm.arg(1), 24) == "(wwwwwwwww)\0".encode("utf-16le")
        vm.write(vm.arg(2), width)
        vm.ret()

    vm.callbacks[0x40202F] = template
    vm.callbacks[0x43F840] = measure
    vm.write(0x59C56C, 1)
    for width in (0, 17, 18, 19, 77, 109):
        vm.run_fragment(0x46E8A4, 0x46E93C)
        assert vm.read(0x6DD01C) == [max(18, width) + 14]

    def player():
        assert vm.arg(0) == 0x1234
        vm.ret(vm.data)

    def row():
        assert vm.arg(0) == page + 11 and vm.arg(1) == 9
        assert vm.cpu.mem_read(vm.arg(2), 10) == "(%S)\0".encode("utf-16le")
        assert vm.arg(3) == vm.data + 0x830
        accounts.append(bytes(vm.cpu.mem_read(vm.arg(3), 12)).split(b"\0")[0])
        vm.ret()

    vm.write(0x6DE7DC, 5)
    vm.write(0x6DD0B4, 0x1234)
    vm.write(0x6DE7A8, 11, 12)
    vm.callbacks[0x417040] = player
    vm.callbacks[0x46DC30] = row
    for page in (0, 1):
        accounts = []
        for name in (b"probe00ff", b"Alice", b"Bob"):
            vm.cpu.mem_write(vm.data + 0x830, name + b"\0")
            vm.cpu.reg_write(UC_X86_REG_EBX, 5)
            vm.cpu.reg_write(UC_X86_REG_EBP, 9)
            vm.cpu.reg_write(UC_X86_REG_ESI, 0)
            vm.cpu.reg_write(UC_X86_REG_EDI, page)
            vm.run_fragment(0x46F5D2, 0x46F636)
        assert accounts == [b"probe00ff", b"Alice", b"Bob"]
    print("6 account column widths and 6 current player account row requests checked")


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    check(OriginalX86(image, {}))
