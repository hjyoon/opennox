"""Compare the PE32 spawn pools with TestMonsterSpawnRegistry50D780PoolBoundaries.

Pass the original GAME.EXE as argv[1]. Only calloc, diagnostic name formatting
and the system clock are stubbed. The pool allocator and list run in x86.
"""

import hashlib
import sys
from pathlib import Path

from unicorn.x86_const import UC_X86_REG_EDX

from game_exe_x86 import OriginalX86

SHA256 = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"


def verify(image):
    vm = OriginalX86(image, {})
    heap = 0x23000000
    vm.cpu.mem_map(heap, 0x100000)
    blocks = []

    def calloc():
        nonlocal heap
        count, size = vm.arg(0), vm.arg(1)
        blocks.append((count, size))
        base = heap
        heap += count * size
        assert heap <= 0x23020000
        vm.ret(base)

    def clock():
        vm.cpu.reg_write(UC_X86_REG_EDX, 0)
        vm.ret(0)

    vm.callbacks.update({0x4041D0: calloc, 0x565C27: lambda: vm.ret(0), 0x416BB0: clock})
    assert vm.run(0x50D780) == 1
    # Each payload follows a 16-byte allocator header.
    assert blocks == [(1, 152), (96, 28), (1, 152), (96, 164)]
    registry, screen = vm.read(0x81AEBC, 2)
    for pool, size in ((registry, 12), (screen, 148)):
        assert vm.read(pool + 0x58, 2) == [size, 96]
        assert vm.read(pool + 0x78) == [0]

    generator = vm.data
    vm.write(generator + 0x2EC, generator + 0x400)

    def active_count():
        return vm.cpu.mem_read(generator + 0x400 + 0x56, 1)[0]

    units = [0x23020000 + i * 0x1000 for i in range(97)]
    for index, unit in enumerate(units):
        update = unit + 0x400
        vm.write(unit + 0x2EC, update)
        assert vm.run(0x50E030, generator, unit) == int(index < 96)
        assert active_count() == min(index + 1, 96)
        expected = [generator, vm.read(0x81AEB8)[0]] if index < 96 else [0, 0]
        assert vm.read(update + 0x890, 2) == expected

    # A duplicate succeeds even with no free nodes. A new registration
    # succeeds only after a slot is returned by the cleanup routine.
    assert vm.run(0x50E030, generator, units[0]) == 1 and active_count() == 96
    middle = units[40] + 0x400
    node = vm.read(middle + 0x894)[0]
    older, newer = vm.read(node + 4, 2)
    vm.run(0x50E140, units[40])
    assert vm.read(middle + 0x890, 2) == [0, 0] and active_count() == 95
    assert vm.read(older + 8) == [newer] and vm.read(newer + 4) == [older]
    assert vm.run(0x50E030, generator, units[96]) == 1
    assert vm.read(units[96] + 0x400 + 0x894) == [node] and active_count() == 96
    records = [vm.run(0x4142F0, screen) for _ in range(97)]
    assert all(records[:96]) and len(set(records[:96])) == 96 and records[96] == 0


if __name__ == "__main__":
    data = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(data).hexdigest() != SHA256:
        raise ValueError("unexpected GAME.EXE")
    verify(data)
    print("96 registry nodes, 96 screen records, duplicate and released node reuse checked")
