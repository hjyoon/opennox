"""Exercise seven legacy Quest reports and the standalone player details sender."""

import hashlib
import sys
from pathlib import Path

from unicorn.x86_const import UC_X86_REG_EBP

from game_exe_x86 import OriginalX86


def check(vm):
    unit, update, player, packet = [vm.data + n for n in (0, 0x400, 0x800, 0x2000)]
    vm.write(unit + 0x2EC, update)
    vm.write(update + 0x114, player)
    vm.write(player + 0x810, 0xABCDEF07)
    vm.write(player + 0x122C, 0xFFFF1234, 0x10002, 0x8000FFFF, 0x13572468,
             0x1234ABCD, 0xFFF08000, 0x1111, 0x2222, 0xDEAD5678, 0x3333)
    queued, reads = [], []
    recipient = 7

    def enqueue():
        assert (vm.arg(0), vm.arg(3), vm.arg(4)) == (recipient, 0, 1)
        queued.append(bytes(vm.cpu.mem_read(vm.arg(1), vm.arg(2))))
        vm.ret(77)

    def connection():
        reads.append(connected)
        vm.ret(connected)

    vm.callbacks[0x4E5420] = enqueue
    vm.callbacks[0x43C700] = connection
    for addr, expected in (
        (0x4D6360, "f0053412"), (0x4D63B0, "f006ffff"),
        (0x4D6400, "f0076824"), (0x4D6450, "f008cdab"),
        (0x4D64A0, "f0090080"), (0x4D64F0, "f00a7856"),
        (0x4D6290, "f00b34120200ffff6824cdab00807856"),
    ):
        assert vm.run(addr, 0) == 0 and not queued
        assert vm.run(addr, unit) == 77
        msg = queued.pop()
        assert msg.hex() == expected
        vm.cpu.mem_write(packet, msg + b"\xf0\x0c")
        for connected in (0, 1):
            vm.cpu.reg_write(UC_X86_REG_EBP, packet)
            vm.run_fragment(0x493B1A, 0x494290)
            assert vm.cpu.reg_read(UC_X86_REG_EBP) == packet + len(msg)
            assert reads == [connected]
            reads.clear()
        print(hex(addr), msg.hex())

    def lookup():
        lookups.append(vm.arg(0))
        vm.ret(target)

    vm.callbacks[0x417040] = lookup
    for recipient, code, details, expected in (
        (7, 0x12347654, 0xABCDEF01, "f01501efcdab5476"),
        (3, 0x8000FFFF, 0, "f01500000000ffff"),
        (0, 0, 0xFFFFFFFF, "f015ffffffff0000"),
    ):
        vm.write(unit + 0x24, code)
        assert vm.run(0x4D9DB0, recipient, unit, details) == 77
        assert queued == [bytes.fromhex(expected)]
        msg = queued.pop()
        vm.cpu.mem_write(packet, msg + b"\xf0\x0c")
        for connected, target in ((0, player), (1, 0), (1, player)):
            lookups = []
            vm.write(player + 0x12D4, 7)
            vm.cpu.reg_write(UC_X86_REG_EBP, packet)
            vm.run_fragment(0x493B1A, 0x494290)
            assert vm.cpu.reg_read(UC_X86_REG_EBP) == packet + 8
            assert reads == [connected]
            reads.clear()
            assert lookups == ([code & 0xFFFF] if connected else [])
            assert vm.read(player + 0x12D4) == [details if connected and target else 7]
        print("0x4d9db0", recipient, msg.hex())


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    check(OriginalX86(image, {}))
