"""Check unused member deletion and standalone prefab failure paths in GAME.EXE."""

import hashlib
import sys
from pathlib import Path

from unicorn.x86_const import UC_X86_REG_EIP, UC_X86_REG_ESP

from game_exe_x86 import OriginalX86


def check_members(vm):
    group, key, first, second = [vm.data + i * 256 for i in range(4)]
    returned = []
    vm.callbacks[0x57C390] = lambda: (returned.append(vm.arg(0)), vm.ret())
    vm.write(0x83C890, 0)
    assert vm.run(0x57C1E0, key, 7) == 0
    vm.write(0x83C890, group)
    vm.write(key, 22, 33)
    for kind in range(4):
        vm.write(group, kind, 7)
        vm.write(group + 0x54, first)
        vm.write(first, 22, 33, second, 0)
        vm.write(second, 44, 55, 0, first)
        returned.clear()
        assert vm.run(0x57C1E0, key, 7) == 1
        assert returned == [first, second]
        assert vm.read(group + 0x54) == [first]
        returned.clear()
        vm.write(first, 22, 99, 0, 0)
        assert vm.run(0x57C1E0, key, 7) == int(kind != 2)
        assert returned == ([] if kind == 2 else [first])

    # Stop before taking the third identical back edge for a nonmatching ID.
    vm.branches[0x57C1F6] = True

    def stop_loop():
        if vm.visits[0x57C1F6] == 3:
            vm.cpu.emu_stop()

    vm.callbacks[0x57C1F6] = stop_loop
    vm.write(vm.stack, vm.stop, key, 8)
    vm.cpu.reg_write(UC_X86_REG_ESP, vm.stack)
    vm.cpu.emu_start(0x57C1E0, vm.stop, count=100)
    assert vm.cpu.reg_read(UC_X86_REG_EIP) == 0x57C1F6
    assert vm.visits[0x57C1F6] == 3


def check_prefab(vm):
    filename, descriptor, obj, transfer = [vm.data + i * 256 for i in range(4, 8)]
    vm.write(obj + 0x2C0, transfer)
    events = []

    def event(name, result=0, argument=False):
        def callback():
            events.append((name, vm.arg(0)) if argument else name)
            vm.ret(result)
        return callback

    def read_word():
        assert [vm.arg(i) for i in range(1, 4)] == [4, 1, descriptor]
        vm.write(vm.arg(0), 42 if mode != "header" else 41)
        vm.ret(1)

    def read_block():
        size = vm.arg(1)
        assert size in (1, 4)
        vm.write(vm.arg(0), next(blocks))
        vm.ret(size)

    vm.callbacks.update({
        0x426910: event("open", 1), 0x426A60: lambda: vm.ret(descriptor),
        0x566138: read_word, 0x426A80: lambda: vm.ret(),
        0x428170: lambda: vm.ret(), 0x426A30: lambda: vm.ret(9),
        0x426A20: event("flags", argument=True), 0x426A50: event("mode", argument=True),
        0x426AC0: read_block, 0x426EA0: lambda: vm.ret(),
        0x4E38A0: event("free", argument=True), 0x4269F0: event("close"),
        0x4DA870: lambda: vm.ret(), 0x579D20: event("renumber"),
        transfer: event("transfer"),
    })
    start = ["open", ("flags", 5), ("mode", 1)]
    end = [("flags", 9), "close"]
    for mode, want in [
        ("header", ["open"]),
        ("create", start + ["create", ("mode", 0)]),
        ("transfer", start + ["create", "transfer", ("flags", 9), ("free", obj), "close"]),
        ("numbers", start + [("mode", 0)] + end + ["renumber"] + end),
    ]:
        vm.callbacks[0x4E3810] = event("create", 0 if mode == "create" else obj)
        blocks = iter([0] if mode == "numbers" else [1, ord("X"), 0])
        events.clear()
        assert vm.run(0x4D0250, filename, 0, 1, 42) == 0
        assert events == want, (mode, events)


def check(vm):
    check_members(vm)
    check_prefab(vm)
    print("GAME.EXE: empty group, four member kinds, repeated ID comparison and four prefab failures.")


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    check(OriginalX86(image, {}))
