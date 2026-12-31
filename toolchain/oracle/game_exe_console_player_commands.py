"""Replay local player console actions, including actual gold and spell field writes."""

import hashlib
import sys
import struct
from pathlib import Path

from unicorn.x86_const import UC_X86_REG_EIP

from game_exe_x86 import OriginalX86


def check(vm):
    args, token, point = vm.data, vm.data + 64, vm.data + 128
    players = [0x62F1D8 + i * 0x12DC for i in range(3)]
    units = [vm.data + 0x1000, 0, vm.data + 0x2000]
    for index, (player, unit) in enumerate(zip(players, units)):
        vm.write(player + 0x808, unit, 101 + index, index)
        vm.write(player + 0x82C, 1)
        if unit:
            vm.write(unit + 0x2EC, unit + 0x400)
            vm.write(unit + 0x400 + 0x114, player)
    vm.write(0x85319C, 103)
    vm.write(args, 0, 0, token, token + 16)
    vm.write(0x5D53A4, 0)
    events = []

    def record(kind, *params):
        events.append((kind, vm.arg(0), *params))
        vm.ret()

    vm.callbacks[0x4EE6F0] = lambda: record("health")
    vm.callbacks[0x4EEB80] = lambda: record("mana", vm.arg(1))
    vm.callbacks[0x565C27] = vm.ret  # string formatting
    vm.callbacks[0x579E30] = lambda: vm.ret(point)
    vm.callbacks[0x4E7010] = lambda: record("move", *struct.unpack("<ff", vm.cpu.mem_read(vm.arg(1), 8)))
    for entry, action in ((0x441EB0, "health"), (0x441F00, "mana")):
        assert vm.run(entry, 2, 2, args) == 1
        extra = (2000,) if action == "mana" else ()
        assert events == [(action, unit, *extra) for unit in units if unit], events
        events.clear()

    vm.cpu.mem_write(point + 8, struct.pack("<ff", 10.5, 20.25))
    assert vm.run(0x441D80, 2, 3, args) == 1
    assert events == [("move", unit, 10.5, 20.25) for unit in units if unit], events
    events.clear()
    # Supply two CRT double return values via FLD m64fp / RET.
    values = iter((15.625, -11.75))

    def coordinate():
        vm.cpu.mem_write(point, struct.pack("<d", next(values)))
        vm.cpu.reg_write(UC_X86_REG_EIP, point + 32)

    vm.cpu.mem_write(point + 32, b"\xdd\x05" + struct.pack("<I", point) + b"\xc3")
    vm.callbacks[0x5668EE] = coordinate
    assert vm.run(0x441D80, 2, 4, args) == 1
    assert events == [("move", units[2], 15.625, -11.75)], events
    events.clear()
    vm.write(0x85319C, 102)
    assert vm.run(0x441D80, 2, 4, args) == 0 and not events
    print("health, mana, waypoint, local fractional coordinates and absent unit OK")

    vm.callbacks[0x56F920] = vm.ret  # observe the balance before bookkeeping
    for amount, expected in ((9, 109), (0, 100), (-9, 0)):
        for player in players:
            vm.write(player + 0x874, 100)
        vm.callbacks[0x56782E] = lambda: vm.ret(amount & 0xFFFFFFFF)
        assert vm.run(0x442070, 2, 3, args) == 1
        assert [vm.read(p + 0x874)[0] for p in players] == [expected, 100, expected]
        print("balance 100, input", amount, "result", expected)

    # Limit the roster to one player for the instruction budget per run.
    for p in players[1:]:
        vm.write(p + 0x82C, 0)
    start = players[0] + 0xE70
    vm.callbacks[0x56FCE0] = lambda: record("spell", vm.arg(1), vm.arg(2))
    for level in (-2, 0, 3, 5, 9):
        vm.callbacks[0x56782E] = lambda: vm.ret(level & 0xFFFFFFFF)
        vm.write(start - 4, *([0xCCCCCCCC] * 139))
        assert vm.run(0x441FC0, 2, 3, args) == 1
        want = min(5, max(1, level))
        assert vm.read(start - 4, 139) == [0xCCCCCCCC] + [want] * 137 + [0xCCCCCCCC]
        assert [(i, v) for _, _, i, v in events] == [(i, want) for i in range(137) for _ in range(2)]
        events.clear()
    print("spell levels: 5 x 137 slots, two updates per slot")

    vm.write(0x5D53A4, 0x2000)
    for addr in (0x441EB0, 0x441F00, 0x441D80, 0x442070, 0x441FC0):
        assert vm.run(addr, 2, 3, args) == 1
    assert not events and vm.read(players[0] + 0x874) == [0]
    print("online: no player updates")


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    check(OriginalX86(image, {}))
