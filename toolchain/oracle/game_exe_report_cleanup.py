"""Track exactly which fields the independent sound and stats destructors release."""

import hashlib
import sys
from pathlib import Path

from game_exe_x86 import OriginalX86


def check(vm):
    released = []
    vm.callbacks[0x40425D] = lambda: (released.append(vm.arg(0)), vm.ret())
    a, b = vm.data, vm.data + 128
    vm.write(0x663EEC, a)
    vm.write(a, a + 88)
    vm.write(a + 0x4C, b)
    vm.write(b, b + 88)
    vm.write(b + 0x4C, 0)
    for _ in range(2):
        vm.run(0x4242C0)
        assert released == [a + 88, a, b + 88, b]
        assert vm.read(0x663EEC) == [0]

    columns, names = vm.data + 0x1260, vm.data + 0x1400
    for count in (0, 2):
        for mask in range(32):
            released.clear()
            vm.write(0x689568, count)
            vm.write(names, names + 16, names + 32)
            fields = [names] + [names + i * 64 for i in range(1, 5)]
            present = [v if mask & (1 << i) else 0 for i, v in enumerate(fields)]
            vm.write(columns, *present[:4], 11, 22, 33, present[4])
            expected = (vm.read(names, count) if present[0] else []) + [v for v in present if v]
            for _ in range(2):
                vm.run(0x428910, columns - 0x260)
                assert released == expected
                assert vm.read(columns, 8) == [0, 0, 0, 0, 11, 22, 33, 0]
                if present[0]:
                    assert vm.read(names, count) == [0] * count
    print("GAME.EXE: two sound sets and 64 report layouts, including repeated cleanup.")


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    check(OriginalX86(image, {}))
