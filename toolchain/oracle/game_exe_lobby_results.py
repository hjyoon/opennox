"""Test the original game browser's result guards and first valid ping handling."""

import hashlib
import sys
from pathlib import Path

from game_exe_x86 import OriginalX86


def verify_rooms(vm):
    trace = []

    def format_key():
        assert bytes(vm.cpu.mem_read(vm.arg(1), 5)) == b"%s%s\0"
        assert bytes(vm.cpu.mem_read(vm.arg(2), 4)) == b"Bob\0"
        suffix = bytes(vm.cpu.mem_read(vm.arg(3), 8))
        assert suffix == b"'s_game\0"
        vm.cpu.mem_write(vm.arg(0), b"Bob" + suffix)
        vm.ret(10)

    def mark(stage, result=0):
        trace.append(stage)
        vm.ret(result)

    vm.callbacks.update({
        0x565C27: format_key, 0x41F0E0: lambda: mark("first", vm.data),
        0x41F0C0: vm.ret, 0x40A5C0: vm.ret, 0x4255F0: lambda: mark("decode"),
        0x437860: lambda: mark("region", 1), 0x4899C0: lambda: mark("filter"),
        0x44A400: lambda: mark("dismiss"),
    })
    vm.cpu.mem_write(0x656E78, b"Bob\0")
    vm.write(0x69B55C, 0)
    for count, joining, name, region, expected in (
        (1, 0, b"Ix", -1, []), (0, 1, b"Ix", -1, []),
        (0, 0, b"Bob's_game", -1, ["first", "dismiss"]),
        (0, 0, b"bob's_game", -1, ["first", "decode", "filter", "dismiss"]),
        (0, 0, b"Bob's_game2", 1, ["first", "decode", "region", "filter", "dismiss"]),
        (0, 0, b"Ix", 0, ["first", "decode", "region", "dismiss"]),
    ):
        trace.clear()
        vm.write(0x69B584, count)
        vm.write(0x69B558, joining)
        vm.write(0x59C574, region)
        vm.cpu.mem_write(vm.data + 0x34, name + b"\0")
        vm.run(0x43ACC0)
        assert trace == expected, trace


def verify_pings(vm):
    entry, reply = vm.data, vm.data + 512
    events = []

    def record(event):
        events.append(event)
        vm.ret()

    vm.callbacks.update({
        0x4A04F0: lambda: vm.ret(entry), 0x4A0330: vm.ret, 0x4A0560: lambda: vm.ret(sort),
        0x4899C0: lambda: vm.ret(accepted), 0x40202F: vm.ret,
        0x46B490: lambda: record(vm.arg(1)), 0x425920: vm.ret,
        0x4A0030: lambda: vm.ret(entry), 0x43B2A0: lambda: record("insert"),
        0x43B7C0: vm.ret, 0x4A0540: lambda: record("remove"),
        0x43BC80: vm.ret, 0x406780: vm.ret, 0x46B000: lambda: record("tooltip"),
        0x437320: lambda: record("icon"),
    })
    for listing, sort, accepted, expected in (
        (1, 0, 1, [0x4017]), (1, 6, 1, [0x4017, 0x400E, "insert"]),
        (1, 7, 1, [0x4017, 0x400E, "insert"]), (1, 6, 0, [0x400E, "remove"]),
        (0, 0, 1, ["tooltip", "icon"]), (0, 0, 0, ["remove"]),
    ):
        vm.write(0x59C570, listing)
        vm.write(entry + 0x60, 9999)
        events.clear()
        for ping, stored in ((-1, 9999), (27, 27), (63, 27)):
            vm.write(reply + 0x28, ping)
            vm.run(0x43B0E0, reply)
            assert vm.read(entry + 0x60) == [stored]
            assert events == ([] if stored == 9999 else expected), events


if __name__ == "__main__":
    data = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(data).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    probe = OriginalX86(data, {})
    verify_rooms(probe)
    verify_pings(probe)
    print("6 result gates and 18 ping transitions checked")
