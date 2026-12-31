"""Trace the Quest temporary file and NPC dialog pointer events in GAME.EXE."""

import hashlib
import sys
from pathlib import Path

from unicorn.x86_const import UC_X86_REG_EBP

from game_exe_x86 import OriginalX86


def dialog(vm):
    win, parent = vm.data, vm.data + 0x600
    vm.write(win + 8, 40, 60, 5, 8)
    vm.write(win + 0x18C, parent)
    vm.write(parent + 0x10, 10, 20)
    vm.write(parent + 0x18C, 0)
    probes = []
    vm.callbacks[0x46AAB0] = lambda: probes.append((vm.arg(0), vm.arg(1), vm.arg(2)))
    for event in range(22):
        for x, y in ((0, 0), (15, 28), (55, 88), (56, 88), (65535, 65535)):
            probes.clear()
            assert vm.run(0x479BE0, win, event, x | (y << 16), 0) == 1
            assert probes == ([(win, x, y)] if event in (5, 6, 7, 9, 10, 11, 13, 14, 15) else [])
            if probes:
                assert vm.run(0x46AAB0, win, x, y) == int(15 <= x <= 55 and 28 <= y <= 88)
    del vm.callbacks[0x46AAB0]


def temporary_file(vm):
    root, player, unit, info = (vm.data + i for i in (0, 0x1000, 0x2000, 0x3000))
    vm.cpu.mem_write(root, b"C:\\Nox\0")
    vm.write(player + 0x2EC, unit)
    vm.write(unit + 0x114, info)
    vm.write(unit + 0x228, 0)
    vm.write(info + 0x810, 7)
    vm.write(info + 0x12B8, 0)
    delete = vm.stop + 16
    vm.write(0x58120C, delete)

    def string(p):
        return bytes(vm.cpu.mem_read(p, 64)).split(b"\0")[0]

    path = b"C:\\Nox\\Save\\_temp_.dat"

    def format_path():
        assert string(vm.arg(1)) % string(vm.arg(2)) == path
        vm.cpu.mem_write(vm.arg(0), path + b"\0")
        vm.ret(len(path))

    def transfer(name, result):
        assert string(vm.arg(0)) == path and vm.arg(1) == 7
        events.append(name)
        vm.ret(result)

    def remove():
        assert string(vm.arg(0)) == path
        events.append("delete")
        vm.ret(removed, pop=1)

    def status():
        assert vm.arg(0) == 7
        events.append(vm.arg(1))
        vm.ret()

    vm.callbacks.update({0x409E10: lambda: vm.ret(root), 0x565C27: format_path,
                         0x4DA7C0: lambda: vm.ret(player), 0x41A140: lambda: transfer("save", saved),
                         0x419EE0: lambda: vm.ret(pending), 0x4DCF80: status,
                         0x41CFA0: lambda: transfer("send", sent), delete: remove})
    for bits in range(16):
        saved, pending, sent, removed = [(bits >> i) & 1 for i in range(4)]
        events = []
        vm.cpu.reg_write(UC_X86_REG_EBP, 0)
        vm.run_fragment(0x4FC7A1, 0x4FC883)
        expected = ["save"]
        if saved:
            expected += [1, "send"] + ([0] if not sent and not pending else []) + ["delete"]
        assert events == expected, (bits, events)


def check(vm):
    dialog(vm)
    temporary_file(vm)
    print("110 NPC dialog events, 45 point queries, 16 temporary save/transfer/delete paths")


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    check(OriginalX86(image, {}))
