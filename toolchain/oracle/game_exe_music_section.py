"""Check the unitless position word using the actual version 11 save routine."""

import hashlib
import struct
import sys
from pathlib import Path

from game_exe_x86 import OriginalX86


def check(vm):
    def transfer():
        addr, size = vm.arg(0), vm.arg(1)
        if reading:
            vm.cpu.mem_write(addr, bytes(wire[:size]))
            del wire[:size]
        else:
            wire.extend(vm.cpu.mem_read(addr, size))
        vm.ret(size)

    def current():
        vm.write(vm.arg(0), *request)
        vm.ret(vm.arg(0))

    def restore():
        result.append(vm.read(vm.arg(0), 4))
        vm.ret()

    vm.callbacks.update({
        0x426AC0: transfer, 0x40A5C0: lambda: vm.ret(0),
        0x43DD10: current, 0x43DB20: lambda: vm.ret(0),
        0x43D9E0: restore, 0x43DB30: lambda: vm.ret(vm.arg(0)),
    })
    for position in (0, 512, 513, 8136, 731136, 753664):
        request = [7, 65, position, 0x12345678]
        wire, result = bytearray(), []
        for reading in (False, True):
            vm.write(0x974E38, int(reading))
            assert vm.run(0x41C780) == 1
            if not reading:
                assert wire == struct.pack("<HB5I", 11, 1, 0x12345678, position, 7, 65, 0)
        assert not wire and result == [request]
    print("GAME.EXE: six version 11 round trips, 23 bytes each, no position unit tag.")


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    check(OriginalX86(image, {}))
