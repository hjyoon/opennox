"""Trace the standalone type, drawable list, extrapolation and cell queries."""

import hashlib
import struct
import sys
from pathlib import Path

from game_exe_x86 import OriginalX86


def check_types(vm):
    base = vm.data
    addresses = [base + 128 * i for i in range(4)]
    for index, (address, kind) in enumerate(zip(addresses, (2, 3, 0x103, 1))):
        vm.write(address + 0x14, kind)
        vm.cpu.mem_write(address + 0x40, struct.pack("<f", 2.5 + index))
        vm.cpu.mem_write(address + 0x4C, struct.pack("<ff", 100, 200))
        vm.write(address + 0x6C, (addresses + [0])[index + 1])
    vm.write(0x69F220, base)
    assert vm.run(0x44D310) == base
    assert [vm.run(0x44D320, ptr) for ptr in addresses + [0]] == addresses[1:] + [0, 0]
    before = vm.cpu.mem_read(base, 512)
    # The type loop loads the radius, never the box dimensions. The corner
    # calculator sees the prior stack words and writes to the scratch area.
    scratch = vm.stack - 0x3C
    vm.cpu.mem_write(scratch + 12, struct.pack("<ff", 10, 4))
    vm.branches = {0x428270}
    vm.run(0x44D2C0)
    assert vm.visits[0x428270] == 2 and before == vm.cpu.mem_read(base, 512)
    assert struct.unpack("<I4f", vm.cpu.mem_read(scratch, 20)) == (3, 4.5, 20.25, 10, 4)
    print("4 type links and 2 scratch boxes, no write to definitions")


def check_drawables(vm):
    pending = 0x02000000
    a, b, c, d = [vm.data + 2048 + i * 1024 for i in range(4)]
    vm.write(0x6D3DC0, a)
    for item, following, cls, flags in (
        (a, b, pending, 0), (b, c, 0, pending), (c, d, pending, 0), (d, 0, pending, pending),
    ):
        vm.write(item + 0x170, following)
        vm.write(item + 0x70, cls, 0, flags)
    assert vm.run(0x45A0C0) == b
    assert vm.run(0x45A0E0, b) == d and vm.run(0x45A0E0, d) == 0
    vm.write(b + 0x78, 0)
    vm.write(d + 0x78, 0)
    assert vm.run(0x45A0C0) == 0
    print("4 list queries: +0x78 flags, independent of +0x70 class")

    table = vm.data + 8192
    vm.write(0x7122AC, table, 4)
    columns = [table + 16 * (i + 1) for i in range(4)]
    vm.write(table, *columns)
    # Rows before columns, full DWORD comparison, then first match in cell.
    code = 0x12348001
    vm.write(columns[2], a)
    vm.write(columns[0] + 4, d)
    vm.write(columns[3] + 12, c)
    vm.write(a + 0x190, b)
    vm.write(b + 0x190, c)
    for item in (a, b, c, d):
        vm.write(item + 0x80, 0x8001 if item == a else code)
    for x, y, key, want in (
        (128, 128, code, b), (128, 128, 0x8001, a), (128, 128, 1, 0),
        (0, 0, code, d), (-127, 0, code, d), (-128, 0, code, d), (-256, 0, code, 0),
        (384, 384, code, c), (512, 512, code, c), (640, 512, code, 0),
    ):
        vm.write(vm.data, x, y)
        assert vm.run(0x49AD20, vm.data, key) == want, (x, y, key)
    print("10 position and network code queries")


def check_positions(vm):
    item = vm.data + 2048
    vm.write(0x6D3DC0, item)
    vm.write(item + 0x170, 0)
    vm.write(0x84EA04, 63)
    vm.callbacks[0x49AA00] = lambda: vm.ret()
    cameras = []

    def camera():
        cameras.append((vm.arg(0), vm.arg(1)))
        vm.ret()

    vm.callbacks[0x435600] = camera
    count = 0
    for cls, local in ((1, True), (0x100000, False), (0x200000, True), (0x300000, True)):
        vm.write(0x852980, item if local else 0)
        vm.write(item + 0x70, cls)
        for dx in (-22, -21, -20, -3, -2, 0, 2, 3, 4, 20, 21, 22, 256):
            for dy in (-21, -20, -3, 0, 3, 20, 22):
                vm.write(item + 12, 256, 300, 11)
                vm.write(item + 32, 256 - dx, 300 - dy, 4)
                vm.write(item + 0x120, 9)
                cameras.clear()
                vm.run(0x45A750)
                x, y = dx // 2, dy // 2
                active = bool(cls & 0x300000)
                seed = active and dx == 256
                move = active and not seed and max(abs(x), abs(y)) <= 10
                pos = [256 + (x if move and abs(x) > 1 else 0), 300 + (y if move and abs(y) > 1 else 0)]
                assert vm.read(item + 12, 3) == pos + [63 if move else 11]
                prev = [256, 300] if seed or move else [256 - dx, 300 - dy]
                assert vm.read(item + 32, 3) == prev + [11 if move else 4]
                assert vm.read(item + 0x120)[0] == (63 if move else 9)
                assert cameras == ([tuple(pos)] if move and local and max(abs(x), abs(y)) > 1 else [])
                count += 1
    print(f"{count} position, frame and camera traces")


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    for check in (check_types, check_drawables, check_positions):
        check(OriginalX86(image, {}))
