"""Exercise the signed Gamma setting and direct surface path without a GPU."""

import hashlib
import struct
import sys
from pathlib import Path

from game_exe_x86 import OriginalX86


def check(vm):
    for level in (-0x80000000, -1, *range(12), 0x7FFFFFFF):
        vm.write(0x59B9B0, level)
        vm.run_fragment(0x434B60, 0x434B93)
        assert vm.read(0x59B9B0) == [min(10, max(1, level))]

    interface, table, setter = vm.data, vm.data + 64, vm.data + 128
    vm.write(0x973FDC, 1)
    vm.write(0x59B9B0, 1)
    vm.write(0x699C04, 0)
    assert vm.run(0x434B60) == 0
    vm.write(0x699C04, interface)
    vm.write(interface, table)
    vm.write(table + 16, setter)
    ramps = []

    def set_gamma():
        assert (vm.arg(0), vm.arg(1)) == (interface, 0)
        ramps.append(bytes(vm.cpu.mem_read(vm.arg(2), 1536)))
        vm.ret(status, pop=3)

    vm.callbacks[setter] = set_gamma
    for status in (0, -1):
        assert vm.run(0x434B60) == int(status == 0)
    expected = struct.pack("<256H", *(i << 8 for i in range(256))) * 3
    assert ramps == [expected, expected]
    print("GAME.EXE: 15 gamma settings and level 1 RGB ramp, missing, successful and failed setter.")


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    check(OriginalX86(image, {}))
