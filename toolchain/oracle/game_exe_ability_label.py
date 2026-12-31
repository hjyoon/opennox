"""Run the original display-name lookup, including the original UTF-16 comparison."""

import hashlib
import sys
from pathlib import Path

from game_exe_x86 import OriginalX86


def check(vm):
    first = 0x666A24
    for i, label in enumerate(("Charge", "Charge", "돌진", "Charge", "Tread 😀")):
        address = vm.data + 256 * (i + 1)
        vm.cpu.mem_write(address, (label + "\0").encode("utf-16-le"))
        vm.write(first + 52 * i, address)
        vm.write(first + 52 * i + 24, 0 if i == 0 else 2)
    for label, want in (
        ("Charge", 2), ("charge", 0), ("CHARGE", 0), ("Charge\0suffix", 2),
        ("돌진", 3), ("Tread 😀", 5), ("Tread", 0), ("", 0), ("Unknown", 0),
    ):
        vm.cpu.mem_write(vm.data, (label + "\0").encode("utf-16-le"))
        assert vm.run(0x425290, vm.data) == want, label
    vm.write(first + 24, 1)
    vm.cpu.mem_write(vm.data, "Charge\0".encode("utf-16-le"))
    assert vm.run(0x425290, vm.data) == 1
    print("10 loaded ability name lookups including duplicate and unloaded entries")


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    check(OriginalX86(image, {}))
