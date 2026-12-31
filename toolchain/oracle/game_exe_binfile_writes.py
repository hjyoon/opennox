"""Trace original Binfile buffering up to the block and file I/O boundaries."""

import hashlib
import sys
from pathlib import Path

from game_exe_x86 import OriginalX86


def check(vm):
    streams = []

    def block():
        assert vm.arg(1) == 8
        vm.ret()

    def flush():
        assert (vm.arg(1), vm.arg(2)) == (8, 1)
        streams.append(vm.arg(3))
        vm.ret(1)

    vm.callbacks.update({0x4097C0: block, 0x565A02: flush})
    vm.write(0x5D4AB0, 1)
    assert vm.run(0x409A60) == 1
    vm.run(0x4093A0)
    assert vm.run(0x409A60) == 0
    for length, stream, result, cursor in (
        (0, 11, 0, 0), (3, 11, 1, 3), (2, 22, -1, 5),
        (3, 22, 1, 8), (16, 11, 1, 24), (1, 22, 1, 25),
    ):
        assert vm.run(0x409200, vm.data, 1, length, stream) == result & 0xFFFFFFFF
        assert vm.read(0x5D4A98) == [cursor]
    assert streams == [22, 11, 11]
    print("6 writes, shared cursor 25, complete blocks on streams", streams)


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    check(OriginalX86(image, {}))
