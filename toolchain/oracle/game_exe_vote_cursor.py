"""Replay a valid vote and cursor update together at the local input dispatcher."""

import hashlib
import sys
from pathlib import Path

from game_exe_x86 import OriginalX86


def check(vm):
    player, unit, update, packet = [vm.data + n * 4096 for n in range(4)]
    vm.write(player + 0x808, unit)
    vm.write(unit + 0x2EC, update)
    vm.write(0x84EA04, 42)
    vm.write(0x85B7A0, 0)

    def vote(action):
        assert vm.arg(1) == unit
        events.append((action, vm.arg(0), bool(vm.arg(2))))
        vm.ret(1)

    vm.callbacks.update({
        0x417090: lambda: vm.ret(player), 0x506870: lambda: vote("submit"),
        0x506C90: lambda: vote("cancel"), 0x40A5C0: lambda: vm.ret(quest),
    })
    vm.branches = {0x51CB8E, 0x51BC28, 0x51CE6A}

    def run(wire):
        vm.write(player + 0x8EC, 0, 0)
        vm.write(player + 0xE0C, 7)
        vm.cpu.mem_write(packet, wire)
        vm.visits.clear()
        return (vm.run(0x51BAD0, 2, packet, len(wire)), vm.read(player + 0x8EC, 2), vm.read(player + 0xE0C)[0])

    mouse = bytes((0xAC, 0, 1, 44, 1))
    assert run(mouse) == (1, [256, 300], 42)
    for quest in (0, 1):
        for action in range(6):
            events = []
            wire = bytes((0xEE, action))
            if action < 4:
                wire += "Bob".encode("utf-16-le").ljust(50, b"\0")
            assert run(wire + mouse) == (0, [0, 0], 7)
            kind = (3 if quest else 0, 1, 3 if quest else 0, 1, 2, 2)[action]
            assert events == [("submit" if action in (0, 1, 4) else "cancel", kind, action < 4)]
            assert vm.visits[0x51CB8E] == vm.visits[0x51CE6A] == 1 and not vm.visits[0x51BC28]
    print("Standalone cursor accepted, 12 votes followed by cursor enter trade selection and return 0")


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    check(OriginalX86(image, {}))
