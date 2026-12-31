"""Trace control reset and the Windows IME restart with substitute OS calls."""

import hashlib
import sys
from pathlib import Path

from unicorn.x86_const import UC_X86_REG_EBP, UC_X86_REG_ECX

from game_exe_x86 import OriginalX86


def bindings(vm):
    def release():
        freed.append(vm.arg(0))
        vm.write(vm.arg(0) + 0x4C, 0)
        vm.ret()

    vm.callbacks[0x40425D] = release
    for count in (0, 1, 3):
        nodes = [vm.data + i * 128 for i in range(count)]
        freed = []
        for index, node in enumerate(nodes):
            vm.write(node + 0x4C, nodes[index + 1] if index + 1 < count else 0)
        vm.write(0x68C71C, nodes[0] if nodes else 0, 129, 23)
        vm.write(0x68AEDC, 0xABCDEF02)
        vm.write(0x68BB00, 0x76543201)
        vm.write(0x68C708, 11, 7, 3, 2)
        vm.write(0x68AEE4, 71)
        vm.write(0x68AEF0, 2)
        vm.run(0x42CD90)
        assert freed == nodes
        assert vm.read(0x68C71C, 3) == [0, 129, 23]
        assert vm.read(0x68AEDC) == [0xABCDEF00]
        assert vm.read(0x68BB00) == [0x76543200]
        assert vm.read(0x68C708, 4) == [0, 0, 0, 0]
        assert vm.read(0x68AEE4) == [100]
        assert vm.read(0x68AEF0) == [4]


def composition(vm):
    # The PE32 exception prologue links through FS:[0].
    vm.cpu.mem_map(0, 4096)
    vm.write(0, 0x10203040)
    state, window = vm.data + 1024, 0x1234
    vm.write(state + 0x4C, window)

    def clear(offset):
        assert vm.cpu.reg_read(UC_X86_REG_ECX) == state + offset
        events.append(("clear", offset))
        vm.ret(pop=int(offset == 8))

    def api(op, argc, result):
        events.append((op, *(vm.arg(i) for i in range(argc))))
        vm.ret(result, pop=argc)

    vm.callbacks[0x574210] = lambda: clear(0x38)
    vm.callbacks[0x574020] = lambda: clear(8)
    vm.callbacks[0x57F76A] = lambda: api("get", 1, context)
    vm.callbacks[0x57F73A] = lambda: api("open", 1, opened)
    vm.callbacks[0x57F740] = lambda: api("set", 2, 1)
    vm.callbacks[0x57F770] = lambda: api("release", 2, 1)
    for context, opened in ((0, 0), (98, 0), (98, 1)):
        events = []
        vm.cpu.reg_write(UC_X86_REG_ECX, state)
        vm.run(0x5726E0)
        expected = [("clear", 0x38), ("clear", 8), ("get", window)]
        if context:
            expected.append(("open", context))
            if opened:
                expected += [("set", context, 0), ("set", context, 1)]
            expected.append(("release", window, context))
        assert events == expected, events
        assert vm.read(0) == [0x10203040]

    for context in (0, 98):
        events = []
        vm.cpu.reg_write(UC_X86_REG_EBP, state)
        vm.write(state - 0x14, window, context)
        vm.run(0x57FDF4)
        assert events == ([("release", window, context)] if context else [])


def check(vm):
    bindings(vm)
    composition(vm)
    print("3 binding resets, 3 IME restarts, 2 cleanup paths")


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    check(OriginalX86(image, {}))
