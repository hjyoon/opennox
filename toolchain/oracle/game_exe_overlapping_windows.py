"""Check the two root-window creations and full draw-data copies at 0046C610."""

import hashlib
import sys
from pathlib import Path

from game_exe_x86 import OriginalX86


def check(vm):
    def new_window():
        args = [vm.arg(i) for i in range(7)]
        offset = 100 + len(created) * 50
        assert args == [0, 12, offset, offset, 200, 200, 0], args
        pointer = vm.data + 1024 * len(created)
        created.append(pointer)
        vm.ret(pointer)

    vm.callbacks[0x46C3E0] = new_window
    for seed in (0, 0x12345678):
        created = []
        template = [seed] * 83
        vm.write(vm.stack - 332, *template)
        assert vm.run(0x46C610) == 1
        assert len(created) == 2
        for pointer, color in zip(created, (4, 8)):
            expected = template.copy()
            expected[5] = color
            assert vm.read(pointer + 36, 83) == expected
    print("Four 200x200 root windows, only the raw background word changes")


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    check(OriginalX86(image, {}))
