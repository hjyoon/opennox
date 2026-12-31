"""Replay keyboard slide-out and the failed server access window load."""

import hashlib
import sys
from pathlib import Path

from game_exe_x86 import OriginalX86


def keyboard(vm):
    animation, root = vm.data, vm.data + 256
    vm.write(0x7141C0, animation)
    vm.write(0x7141AC, root)
    events = []

    def record(event):
        events.append(event)
        vm.ret()

    vm.callbacks.update({
        0x4AA9C0: lambda: record("slide"),
        0x452D80: lambda: record((vm.arg(0), vm.arg(1))),
        0x43C570: lambda: record(("free", vm.arg(0))),
        0x46C4E0: lambda: record(("destroy", vm.arg(0))),
        0x4CB880: lambda: record("keyboard"),
    })
    vm.run_fragment(0x4AACDC, 0x4AAD8C)
    assert vm.read(animation + 0x34, 2) == [0x4CB880, 0x4AB0C0]
    assert vm.run(0x4AB0C0) == 1
    assert events == ["slide", (921, 100), ("free", animation), ("destroy", root), "keyboard"]
    assert vm.read(0x7141C0) == [animation] and vm.read(0x7141AC) == [root]


def access(vm):
    seen = []

    def loader():
        seen.append(bytes(vm.cpu.mem_read(vm.arg(0), 16)).split(b"\0", 1)[0].lower())
        assert vm.arg(1) == 0x454BA0
        vm.ret(0)

    vm.callbacks[0x43F320] = lambda: vm.ret(height)
    vm.callbacks[0x4A0AD0] = loader
    vm.callbacks[0x416640] = vm.ret
    vm.write(0x58D5C0, 0)
    for height, expected in ((10, b"access.wnd"), (11, b"laccess.wnd")):
        # A null parent at 0046B0C0 starts a search at the global window list.
        vm.write(0x6D854C, vm.data)
        vm.write(vm.data, 10102)
        vm.write(0x6D39A0, 0, 0)
        vm.write(0x69BADC, 17)
        vm.run_fragment(0x4541D0, 0x454251)
        assert seen.pop() == expected
        assert vm.read(0x69BADC) == [100]
        assert vm.read(0x6D39A0, 2) == [0, vm.data]


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    for check in (keyboard, access):
        check(OriginalX86(image, {}))
        print(check.__name__, "OK")
