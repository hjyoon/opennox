"""Exercise the original lobby's host cursor and local startup failure dialogs.

Only emulated registry calls, COM failures and UI sinks are used. No Windows
installation, network requests or account data are needed.
"""

import hashlib
import sys
from pathlib import Path

from unicorn.x86_const import UC_X86_REG_EBX

from game_exe_x86 import OriginalX86


def imported(vm, slot, callback):
    stub = vm.data + slot - 0x581000
    vm.write(slot, stub)
    vm.callbacks[stub] = callback


def verify_join_error(vm):
    keys = []

    def open_key():
        assert vm.arg(0) == 0x80000002 and vm.arg(3) == 0xF003F
        assert vm.cpu.mem_read(vm.arg(1), 22) == b"SOFTWARE\\Westwood\\Nox\0"
        vm.write(vm.arg(4), 7)
        vm.ret(open_error, pop=5)

    def query_value():
        assert vm.arg(0) == 7 and vm.cpu.mem_read(vm.arg(1), 7) == b"Serial\0"
        assert vm.read(vm.arg(5)) == [23]
        vm.write(vm.arg(3), value_type)
        vm.ret(query_error, pop=6)

    def lookup():
        keys.append(vm.arg(0))
        vm.ret(vm.data)

    imported(vm, 0x58100C, open_key)
    imported(vm, 0x581008, query_value)
    imported(vm, 0x581004, lambda: vm.ret(pop=1))
    vm.callbacks[0x40F1D0] = lookup
    for addr in (0x449E00, 0x449E30, 0x449EA0, 0x43AF90, 0x40D380):
        vm.callbacks[addr] = lambda: vm.ret()
    vm.branches[0x438BBD] = "send"
    for online in (0, 1):
        vm.write(0x59C56C, online)
        for open_error, query_error, value_type in (
            (2, 0, 1), (5, 0, 1), (0, 2, 1), (0, 234, 1), (0, 0, 4)
        ):
            keys.clear()
            vm.run(0x438A90)
            assert keys == [0x59CBC4, 0x59CBF4] and vm.visits[0x438BBD] == 0
    print("10 local ErrRegistry failures before UDP submission")


def verify_online_error(vm):
    keys = []

    def lookup():
        keys.append(vm.arg(0))
        vm.ret(vm.data)

    def create_instance():
        creates.append(vm.arg(0))
        vm.write(vm.arg(4), 0)
        vm.ret(0x80040154, pop=5)

    vm.callbacks[0x40F1D0] = lookup
    for addr in (0x41E370, 0x41E300, 0x449A10):
        vm.callbacks[addr] = lambda: vm.ret()
    imported(vm, 0x581230, lambda: vm.ret(pop=1))
    imported(vm, 0x581448, create_instance)
    for error, count in ((0x80004005, 0), (0, 3)):
        creates = []
        keys.clear()
        imported(vm, 0x581440, lambda: vm.ret(error, pop=1))
        assert vm.run(0x4AA54C) == 0
        assert keys == [0x5B1298, 0x5B12D4] and len(creates) == count
    print("2 COM initialization failures selecting WOLAPIINIT_Failed")


def verify_host_cursor(vm):
    actions = []

    def record(kind, count):
        actions.append((kind, *(vm.arg(i) for i in range(count))))
        vm.ret()

    vm.callbacks[0x40A5C0] = lambda: vm.ret(0)
    vm.callbacks[0x40A4D0] = lambda: vm.ret()
    vm.callbacks[0x470AA0] = lambda: record("tubes", 1)
    vm.callbacks[0x430B10] = lambda: record("warp", 2)
    vm.callbacks[0x4375C0] = lambda: record("region", 1)
    vm.run_fragment(0x43A1CE, 0x43A215)
    assert actions == [("tubes", 0), ("warp", 408, 239), ("region", 0)]
    assert vm.read(0x69B55C) == [1]
    vm.callbacks[0x477610] = lambda: record("cursor", 1)
    def cursor(x, y, expected):
        actions.clear()
        vm.write(vm.data, x, y)
        vm.cpu.reg_write(UC_X86_REG_EBX, vm.data)
        vm.run_fragment(0x438D8A, 0x438DBC)
        assert actions == ([] if expected is None else [("cursor", expected)]), (x, y, actions)

    for region, left, top, right, bottom in ((0, 226, 37, 590, 441), (0xFFFFFFFF, 216, 27, 600, 451)):
        vm.write(0x59C574, region)
        cursor(408, 239, 9)
        for x in (left, left + 1, right - 1, right):
            cursor(x, 239, 9 if left < x < right else 0)
        for y in (top, top + 1, bottom - 1, bottom):
            cursor(408, y, 9 if top < y < bottom else 0)
    vm.write(0x69F0A4, vm.data)
    cursor(0, 0, None)
    cursor(408, 239, 9)
    vm.write(0x69B55C, 0)
    cursor(408, 239, None)
    vm.write(0x69F0A4, 0)
    cursor(408, 239, 0)
    print("host warp and 22 region, modal and selection cursor decisions")


def check(vm):
    verify_join_error(vm)
    verify_online_error(vm)
    verify_host_cursor(vm)


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    check(OriginalX86(image, {}))
