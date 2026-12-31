"""Check two observed BluDeath inventory release destinations in GAME.EXE."""

import hashlib
import math
import struct
import sys
from pathlib import Path

from unicorn.x86_const import UC_X86_REG_FPCW

from game_exe_x86 import OriginalX86


def check(vm):
    owner, item, point = vm.data, vm.data + 0x400, vm.data + 0x600
    wall, buckets = vm.data + 0x800, vm.data + 0x1000
    vm.cpu.reg_write(UC_X86_REG_FPCW, 0xE7F)
    vm.cpu.mem_write(owner + 0x38, struct.pack("<2f", 3311, 3380))
    vm.write(owner + 0x24, 17)

    # The first wall hit in the observed local game at screen (100, 400).
    x, y, tile = 141, 147, 61
    vm.cpu.mem_write(wall, bytes((0, tile, 0, 0, 0, x, y)))
    vm.write(0x865C40 + 12332 * tile, 1)
    vm.write(0x611C2C, buckets)
    slot = buckets + 4 * (((x << 8) + y) & 0x1FFF)

    events = []
    def message():
        assert (vm.arg(0), vm.arg(2)) == (owner, 0)
        key = bytes(vm.cpu.mem_read(vm.arg(1), 32)).split(b"\0", 1)[0]
        events.append(key.decode())
        vm.ret()

    def sound():
        assert [vm.arg(i) for i in range(4)] == [925, owner, 2, 17]
        events.append("reject sound")
        vm.ret()

    def dispatch():
        assert (vm.arg(0), vm.arg(1)) == (owner, item)
        target = struct.unpack("<2f", vm.cpu.mem_read(vm.arg(2), 8))
        assert math.dist((3311, 3380), target) <= 75.001
        events.append("drop")
        vm.ret(1)

    vm.callbacks.update({0x4DA2C0: message, 0x501960: sound, 0x40A5C0: lambda: vm.ret(0), 0x4ED790: dispatch})
    for destination, has_wall, accepted in (
        ((2899, 3396), True, False),
        ((3279, 3413), True, True),
        ((2899, 3396), False, True),
    ):
        events.clear()
        vm.write(slot, wall if has_wall else 0)
        vm.cpu.mem_write(point, struct.pack("<2f", *destination))
        assert vm.run(0x4ED810, owner, item, point, instruction_limit=50000) == int(accepted)
        assert events == (["drop"] if accepted else ["drop.c:DropNotAllowed", "reject sound"]), events
    print("GAME.EXE: BluDeath obstructed and clear inventory drop routes matched")


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    check(OriginalX86(image, {}))
