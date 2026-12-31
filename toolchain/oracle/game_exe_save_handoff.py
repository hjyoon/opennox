"""Measure the sender's size selection independently of file format or storage."""

import hashlib
import sys
from pathlib import Path

from game_exe_x86 import OriginalX86


def check(vm):
    calls = []

    def record(name, index, result=1):
        def callback():
            calls.append((name, vm.arg(index)))
            vm.ret(result)
        return callback

    vm.callbacks.update({
        0x419EE0: lambda: vm.ret(0), 0x41CC50: lambda: vm.ret(size),
        0x408CC0: record("open", 0), 0x408D40: lambda: vm.ret(1),
        0x403560: record("allocate", 0, vm.data + 256),
        0x408E40: record("read", 1), 0x408D90: record("close", 0),
        0x419EB0: record("pending", 0), 0x40BC60: record("send", 4),
        0x40425D: record("free", 0),
    })
    for size in (0, 4, 65535, 65536, 65537, 131072, 131073):
        calls.clear()
        length = size & 0xFFFF
        assert vm.run(0x41CFA0, vm.data, 3) == int(length != 0)
        assert calls == ([
            ("open", vm.data), ("allocate", length), ("read", length),
            ("close", 1), ("pending", 3), ("send", length), ("free", vm.data + 256),
        ] if length else [])
        print(f"GAME.EXE: computed={size} transfer={length}")


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    check(OriginalX86(image, {}))
