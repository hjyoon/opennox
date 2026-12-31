"""Compare regular timer initialization and the standalone event-wide setter."""

import hashlib
import sys
from pathlib import Path

from unicorn.x86_const import UC_X86_REG_EDX
from game_exe_x86 import OriginalX86


def check(vm):
    event = vm.data
    group = event + 0xB8

    def ticks():
        vm.cpu.reg_write(UC_X86_REG_EDX, 0)
        vm.ret(77)

    vm.callbacks[0x416BB0] = ticks
    vm.run(0x4864A0, group)
    initial = [vm.read(group + 32 * i, 8) for i in range(3)]
    assert [row[3] for row in initial] == [1073741, 655, 1073741], initial
    assert all(row[4:] == [1000, 0, 77, 0] for row in initial)
    cases = [(1, 0), (1000, 0), (3, 5), (0x40000001, 1), (0xFFFFFFFF, 0xFFFFFFFF)]
    for lo, hi in cases:
        vm.run(0x453000, event, lo, hi)
        for i, original in enumerate(initial):
            row = vm.read(group + 32 * i, 8)
            assert row == original[:3] + [0x40000000 // lo, lo, hi] + original[6:], row
    print("Regular rates and 15 event timer records, including split limits")


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    check(OriginalX86(image, {}))
