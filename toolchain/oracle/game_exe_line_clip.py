"""Generate the endpoint and visibility digests for TestLineClip49F990."""

import hashlib
import struct
import sys
from itertools import product
from pathlib import Path

from game_exe_x86 import OriginalX86

SHA256 = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"


def measure(image, bounds, coordinates):
    vm = OriginalX86(image, {})
    vm.write(0x973FA8, vm.data)
    vm.write(vm.data + 0x14, *bounds)
    args = [vm.data + 64 + 4 * i for i in range(4)]
    accepted, rejected = hashlib.sha256(), hashlib.sha256()
    count = changed = 0
    for points in product(coordinates, repeat=4):
        vm.write(args[0], *points)
        visible = vm.run(0x49F990, *args)
        assert visible in (0, 1)
        output = bytes(vm.cpu.mem_read(args[0], 16))
        initial = struct.pack("<4i", *points)
        count += visible
        changed += not visible and initial != output
        digest = accepted if visible else rejected
        digest.update(initial)
        digest.update(output)
    print(count, changed, accepted.hexdigest(), rejected.hexdigest())


if __name__ == "__main__":
    data = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(data).hexdigest() != SHA256:
        raise ValueError("unexpected GAME.EXE")
    measure(data, (0, 0, 9, 9), (-20, -1, 0, 1, 4, 5, 8, 9, 10, 20))
    measure(data, (-6, -8, 17, 13), (-19, -7, -6, 0, 12, 13, 14, 16, 17, 23))
    measure(data, (0, 0, 639, 479), (-65535, -1, 0, 478, 479, 639, 640, 65535))
