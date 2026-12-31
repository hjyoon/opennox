"""Replay the standalone save number and ordering helpers with synthetic folders."""

import hashlib
import sys
from pathlib import Path

from unicorn.x86_const import UC_X86_REG_EDI

from game_exe_x86 import OriginalX86


def check(vm):
    def string(ptr):
        return bytes(vm.cpu.mem_read(ptr, 256)).split(b"\0")[0]

    def format_path():
        fmt = string(vm.arg(1))
        if fmt == b"SAVE%04d":
            path = fmt % vm.arg(2)
        elif fmt == b"%s\\SAVE\\":
            path = fmt % string(vm.arg(2))
        else:
            assert fmt == b"%s%s\\Player.plr"
            path = fmt % (string(vm.arg(2)), string(vm.arg(3)))
        vm.cpu.mem_write(vm.arg(0), path + b"\0")
        vm.ret(len(path))

    def directory(first):
        folder = next(entries, None)
        if folder:
            entry = vm.arg(1)
            vm.write(entry, 16)
            vm.cpu.mem_write(entry + 44, folder + b"\0")
            vm.ret(7 if first else 1, pop=2)
        else:
            vm.ret(0xFFFFFFFF if first else 0, pop=2)

    def number():
        digits = string(vm.arg(0))
        vm.ret(int(digits) if digits.isdigit() else 0)

    vm.cpu.mem_write(vm.data, b"C:\\Nox\0")
    vm.callbacks[0x409E10] = lambda: vm.ret(vm.data)
    vm.callbacks[0x565C27] = format_path
    vm.callbacks[0x4023C2] = number
    vm.callbacks[0x56728E] = lambda: vm.ret(0xFFFFFFFF if b"SKIP" in string(vm.arg(0)) else 0)
    for offset, call in enumerate((0x581224, 0x58119C, 0x581240, 0x581180, 0x58117C)):
        target = vm.data + 512 + offset * 4
        vm.write(call, target)
        vm.callbacks[target] = (
            lambda: vm.ret(1, pop=2), lambda: vm.ret(1, pop=1),
            lambda: directory(True), lambda: directory(False), lambda: vm.ret(1, pop=1)
        )[offset]
    for folders, want in (
        ([], b"SAVE0002"), ([b"SAVE0001"], b"SAVE0002"),
        ([b"SAVE0002", b"SAVE0007", b"SKIP0099"], b"SAVE0008"),
        ([b"SAVE9998"], b"SAVE9999"), ([b"SAVE9999"], None),
    ):
        entries = iter(folders)
        ptr = vm.run(0x4DCA00)
        got = string(ptr) if ptr else None
        assert got == want, (folders, got)
    print("5 directory fixtures")

    a, b = vm.data + 1024, vm.data + 2048
    for left, right, order in (
        ("AUTOSAVE", "AUTOSAVE", -1), ("AUTOSAVE", "SAVE0001", -1),
        ("SAVE0001", "AUTOSAVE", 1), ("SAVE0001", "SAVE0001", 0),
        ("SAVE0002", "SAVE0001", 1), ("SAVE0001", "SAVE0002", -1)
    ):
        for record, name in ((a, left), (b, right)):
            vm.cpu.mem_write(record + 4, b"C:\\Nox\\SAVE\\" + name.encode() + b"\\Player.plr\0")
        result = vm.run(0x46CCD0, a, b)
        assert result == order & 0xFFFFFFFF, (left, right, result)
    print("6 comparisons, including AUTOSAVE against itself")

    def campaign_path():
        fmt = string(vm.arg(1))
        root = string(vm.arg(2))
        path = fmt % ((root, vm.arg(3)) if b"%04d" in fmt else (root,))
        vm.cpu.mem_write(vm.arg(0), path + b"\0")
        vm.ret(len(path))

    def exists():
        assert vm.arg(1) == 0
        path = string(vm.arg(0))
        checked.append(path)
        vm.ret(0 if path in found else -1)

    vm.write(0x581168, vm.data + 800)
    vm.callbacks[vm.data + 800] = lambda: vm.ret(1, pop=2)
    vm.callbacks[0x565C27] = campaign_path
    vm.callbacks[0x56728E] = exists
    auto = b"C:\\Nox\\Save\\AUTOSAVE\\Player.plr"
    manual = b"C:\\Nox\\Save\\SAVE%04d\\Player.plr"
    for edi in (0, 1, 7, 13):
        for found in (set(), {auto}, {manual % 7}, {auto, manual % edi}):
            checked = []
            vm.cpu.reg_write(UC_X86_REG_EDI, edi)
            result = vm.run(0x4DC550)
            assert checked == [auto] + [manual % edi] * 13, checked
            assert result == (auto in found) + 13 * (manual % edi in found), result
    print("16 startup scans, 13 repeated numbered paths per scan")


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    check(OriginalX86(image, {}))
