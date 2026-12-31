"""Check the platform-facing calls used by the original lobby and legal screen."""

import hashlib
import sys
from pathlib import Path

from unicorn import UC_ERR_READ_UNMAPPED, UcError

from game_exe_x86 import OriginalX86

SHA256 = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"


def verify_selection(vm):
    for visible in (0, 1):
        vm.write(0x69B564, visible)
        vm.write(0x69B3B4, vm.data)
        for mode in (0, 1, 0x8000, 0xFFFF, 0x10001):
            vm.write(vm.data + 0xA3, mode)
            assert vm.run(0x43B340) == (mode & 0xFFFF if visible else 0)
    vm.write(0x69B3B4, 0)
    try:
        vm.run(0x43B340)
    except UcError as error:
        assert error.errno == UC_ERR_READ_UNMAPPED
    else:
        raise AssertionError("expected a read through the missing record")


def verify_listener(vm):
    for address in (b"127.0.0.1", b"192.0.2.15", b""):
        vm.cpu.mem_write(0x97EBD0, address + b"\0")
        assert vm.run(0x554230) == 0x97EBD0
    for port in (0, 1, 18590, 32767, 32768, 65535):
        vm.write(0x97EBC8, port)
        assert vm.run(0x5545A0) & 0xFFFF == port


def verify_network_utility(vm):
    interface, methods, callback = vm.data, vm.data + 128, vm.data + 256
    vm.write(0x5D7060, interface)
    vm.write(interface, methods)
    vm.write(methods + 0x2C, callback)

    def request():
        assert [vm.arg(i) for i in range(3)] == [interface, 12, 34]
        vm.ret(result, pop=3)

    vm.callbacks[callback] = request
    for result in (0, 1, -1):
        assert vm.run(0x40E050, 12, 34) == int(result >= 0)


def verify_splash(vm):
    def windows_call(slot, routine):
        address = vm.data + 0x1000 + (slot & 0xFFF)
        vm.write(slot, address)
        vm.callbacks[address] = routine

    def post():
        assert [vm.arg(i) for i in range(4)] == [12, 0xBD0, 0x626FB4, 34]
        vm.ret(1, pop=4)

    vm.write(0x58EF44, 34)
    windows_call(0x5812C0, post)
    assert vm.run(0x4147E0, 12) == 1

    def seek():
        assert vm.arg(1) == 0x1C
        vm.ret(0x1C, pop=4)

    def read():
        assert vm.arg(2) == 8
        vm.cpu.mem_write(vm.arg(1), bytes(8))
        vm.write(vm.arg(3), 8)
        vm.ret(1, pop=5)

    windows_call(0x5811FC, lambda: vm.ret(0, pop=3))
    windows_call(0x581154, lambda: vm.ret(handle, pop=7))
    windows_call(0x5810B4, seek)
    windows_call(0x581234, vm.ret)
    windows_call(0x581150, read)
    windows_call(0x5810F8, lambda: vm.ret(1, pop=1))
    for handle in (-1, 42):
        vm.cpu.mem_write(vm.data, b"!" * 13)
        assert vm.run(0x4145F0, vm.data) == int(handle != -1)
        table = vm.read(0x58EF5C)[0]
        expected = bytes(vm.cpu.mem_read(table, 1)) * 12 + b"\0" if handle != -1 else b"!" * 13
        assert vm.cpu.mem_read(vm.data, 13) == expected


if __name__ == "__main__":
    data = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(data).hexdigest() != SHA256:
        raise ValueError("unexpected GAME.EXE")
    probe = OriginalX86(data, {})
    verify_listener(probe)
    verify_network_utility(probe)
    verify_splash(probe)
    verify_selection(probe)
    print("9 listener, 3 NetUtil, 3 splash and 11 selection cases checked")
