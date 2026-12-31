"""Check the original armor, Quest Ankh, drawable and player stat callback boundaries."""

import hashlib
import sys
from pathlib import Path

from unicorn import UcError, UC_ERR_FETCH_UNMAPPED, UC_ERR_READ_UNMAPPED
from unicorn.x86_const import UC_X86_REG_EIP, UC_X86_REG_ESI

from game_exe_x86 import OriginalX86


def armor(vm):
    item = vm.data
    definition, attrs, effect = item + 1024, item + 2048, item + 3072
    vm.write(item + 4, 0xBEEF, 0x2000000)
    vm.write(definition + 0x40, 0x40C00000)  # 6.0
    vm.write(effect + 0x50, 0x3FC00000)  # x1.5

    def lookup():
        assert vm.arg(0) == 0xBEEF
        vm.ret(current)

    vm.callbacks[0x413270] = lookup
    for current, init, first, second, callback, expected in (
        (0, 0, 0, 0, 0, 0),
        (definition, 0, 0, 0, 0, None),
        (definition, attrs, 0, 0, 0, 0x40C00000),
        (definition, attrs, effect, 0, 0, 0x40C00000),
        (definition, attrs, effect, 0, 0x4E0370, 0x41100000),
        (definition, attrs, 0, effect, 0x4E0370, 0x40C00000),
    ):
        vm.write(item + 0x2B4, init)
        vm.write(attrs, first, second)
        vm.write(effect + 0x4C, callback)
        try:
            vm.run(0x415C00, item)
        except UcError as exc:
            assert expected is None and exc.errno == UC_ERR_READ_UNMAPPED
            assert vm.cpu.reg_read(UC_X86_REG_EIP) == 0x415C40
        else:
            # The routine loads the return value directly from this local slot.
            assert expected is not None and vm.read(vm.stack - 4) == [expected]


def pickup(vm):
    owner, item = vm.data + 4096, vm.data + 5120

    def create():
        assert bytes(vm.cpu.mem_read(vm.arg(0), 13)) == b"AnkhTradable\0"
        vm.ret(created)

    def receive():
        received.append(tuple(vm.arg(i) for i in range(4)))
        vm.ret(0)

    vm.callbacks[0x4E3810] = create
    vm.callbacks[0x4F3DD0] = receive
    for created, callback in ((0, 0), (item, 0x4F3DD0), (item, 0)):
        vm.cpu.reg_write(UC_X86_REG_ESI, owner)
        vm.write(item + 0x2C4, callback)
        received = []
        try:
            vm.run_fragment(0x4EC14C, 0x4EC16C)
        except UcError as exc:
            assert created and not callback and exc.errno == UC_ERR_FETCH_UNMAPPED
            assert vm.cpu.reg_read(UC_X86_REG_EIP) == 0
        else:
            assert not created or callback
        assert received == ([(owner, item, 1, 0)] if callback else [])


def drawables(vm):
    viewport, sprite = vm.data + 6144, vm.data + 7168
    func, previous, replacement = 0x4CDF80, 0x4CA650, 0x4CE0C0
    vm.callbacks[0x413A50] = lambda: vm.ret(0)
    vm.callbacks[0x49BD40] = lambda: vm.ret(sprite)
    vm.callbacks[0x49BD50] = lambda: vm.ret(0)

    def invoke(address):
        assert (vm.arg(0), vm.arg(1)) == (viewport, sprite)
        calls.append(address)
        if address == func:
            vm.write(sprite + 0x1CC, replacement)
        vm.ret(result)

    for address in (func, previous, replacement):
        vm.callbacks[address] = lambda address=address: invoke(address)
    for primary, secondary, result, expected in (
        (0, 0, 0, []),
        (0, previous, 0, [previous]),
        (func, previous, 0, [func]),
        (func, previous, 1, [func, replacement]),
        (func, 0, 0xFFFFFFFF, [func, replacement]),
    ):
        vm.write(sprite + 0x1CC, secondary, primary)
        calls = []
        vm.run(0x49BD70, viewport)
        assert calls == expected, calls


def check(vm):
    armor(vm)
    pickup(vm)
    drawables(vm)
    assert vm.run(0x57B350) == 0x83C838
    print("6 armor, 3 Ankh pickup and 5 drawable cases, base stat address 0083C838")


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    check(OriginalX86(image, {}))
