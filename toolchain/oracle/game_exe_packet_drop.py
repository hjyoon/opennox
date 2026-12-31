"""Measure GAME.EXE's non-host packet loss threshold with a local receive stub."""

import hashlib
import sys
from pathlib import Path

from game_exe_x86 import OriginalX86


def verify(vm):
    vm.write(0x581354, vm.data)
    vm.callbacks[vm.data] = lambda: vm.ret(7, pop=6)
    vm.callbacks[0x551E60] = lambda: vm.ret(0)
    vm.callbacks[0x40A5C0] = lambda: vm.ret(int(host))
    assert vm.cpu.mem_read(0x5870E8, 6).lower() == b"-drop\0"
    results = bytearray()
    for host in (False, True):
        for threshold in (-1, 0, 1, 2, 50, 99, 100):
            vm.run(0x552010, threshold)
            vm.write(0x62EFD4, 0)
            for index in range(4096):
                length = vm.run(0x552020, 0, vm.data + 64, 128, 0, vm.data + 512, vm.data + 544)
                sample = 1 + vm.read(0x590404 + 4 * index)[0] % 99
                assert length == (0 if not host and sample < threshold else 7)
                assert vm.read(0x62EFD4) == [0 if host else (index + 1) % 4096]
                results.append(length)
    print(len(results), "receive decisions and cursor positions checked", hashlib.sha256(results).hexdigest())


if __name__ == "__main__":
    data = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(data).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    verify(OriginalX86(data, {}))
