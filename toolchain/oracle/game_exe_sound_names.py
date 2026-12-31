"""Exercise the original 1,023-entry sound index, CRT sort and name lookup."""

import hashlib
import struct
import sys
from pathlib import Path

from unicorn.x86_const import UC_X86_REG_EIP, UC_X86_REG_ESP

from game_exe_x86 import OriginalX86


def check_names(vm):
    def allocate():
        assert vm.arg(0) == 1023 * 8
        vm.ret(vm.data)

    vm.callbacks[0x403560] = allocate
    vm.write(vm.stack, vm.stop)
    vm.cpu.reg_write(UC_X86_REG_ESP, vm.stack)
    # The full CRT sort runs beyond the short fragment instruction limit.
    vm.cpu.emu_start(0x40AED0, vm.stop, count=8_000_000)
    assert vm.cpu.reg_read(UC_X86_REG_EIP) == vm.stop

    def lookup(name):
        key = vm.data + 0x3000
        vm.cpu.mem_write(key, name + b"\0")
        return vm.run(0x40AF50, key)

    digest = hashlib.sha256()
    for i, address in enumerate(vm.read(0x588440, 1023)):
        name = bytes(vm.cpu.mem_read(address, 128)).split(b"\0", 1)[0]
        digest.update(name + b"\0")
        for key in (name, name.upper(), name.lower() + b"\0tail"):
            result = lookup(key)
            assert result == i, (i, name, result)
            digest.update(struct.pack("<I", result))
    assert lookup("LocK".encode()) == 0 and lookup(b"LoCK\0tail") == 233
    assert digest.hexdigest() == "e046c78adee8aa6876849a1b81d9b77c3f80ddbc50c9ce41ca51b9e1e6f9a4ec"
    print("3069 stock lookups and two boundary cases", digest.hexdigest())


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    check_names(OriginalX86(image, {}))
