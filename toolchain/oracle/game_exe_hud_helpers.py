"""Check HUD icon flags, deletion order and reported vote mode in GAME.EXE."""

import hashlib
import sys
from pathlib import Path

from game_exe_x86 import OriginalX86


def check(vm):
    icon = vm.data
    assert vm.run(0x48CA90) == 0 and vm.run(0x48CAB0) == 0xFFFFFFFE
    vm.write(0x6F7C84, icon)
    for flags in range(256):
        vm.write(icon + 4, flags)
        assert vm.run(0x48CA90) == int(not flags & 16)
    vm.write(icon + 4, 0x88)

    def unlink():
        assert vm.read(0x6F7C84)[0] == vm.arg(0) == icon
        assert vm.read(icon + 4)[0] & 0x800
        vm.ret()

    vm.callbacks[0x46A960] = unlink
    assert vm.run(0x48CAB0) == 0
    assert vm.read(0x6D8554)[0] == icon and vm.read(0x6F7C84)[0] == 0
    assert vm.run(0x48CA90) == 0 and vm.run(0x48CAB0) == 0xFFFFFFFE
    print("256 observer status flags, deletion, absent and repeated deletion")

    def hide():
        assert vm.arg(0) == int(mode != 1) and vm.read(0x6F8A8C)[0] == mode
        vm.ret()

    vm.callbacks[0x4C3460] = hide
    for mode in (*range(256), 0xFFFFFFFF, 0x80000000, 0x10001):
        vm.run(0x48D4B0, mode)
        assert vm.run(0x48D4E0) == mode
    print("259 vote indicator modes")


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    check(OriginalX86(image, {}))
