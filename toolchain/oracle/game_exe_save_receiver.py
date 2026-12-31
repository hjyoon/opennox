"""Pass Go SAVEDATA messages to the original client through its last file write.

Run TestSavedataWireLengths with NOX_TEST_SAVEDATA_CAPTURE set to an empty
directory. Pass GAME.EXE and that directory to this script. No live sockets or
real saves are used. The operating system, storage and client appendix are stubs.
"""

import hashlib
import struct
import sys
from pathlib import Path

from unicorn.x86_const import UC_X86_REG_EBP, UC_X86_REG_EIP, UC_X86_REG_ESP

from game_exe_x86 import OriginalX86


def check(vm, captures):
    slot, packet = vm.data, vm.data + 1024
    body = 0x22000000
    vm.cpu.mem_map(body, 0x21000)
    vm.write(0x5D53B8, slot, 1, 0)
    vm.write(0x581168, vm.data + 4096)
    vm.run(0x40B1F0, 0)

    def send():
        reply = bytes(vm.cpu.mem_read(vm.arg(1), vm.arg(2)))
        assert reply[0] == 0xC2
        responses.append(reply[1])
        vm.ret(1)

    def allocate():
        assert (vm.arg(0), vm.arg(1)) == (len(expected), 1)
        vm.ret(body)

    def receive():
        assert (vm.arg(0), vm.arg(1)) == (body, len(expected))
        assert vm.cpu.mem_read(body, len(expected)) == expected
        calls.append("receive")

    def write():
        assert vm.arg(0) == body + len(written)
        assert vm.arg(1) == vm.arg(2) == 1
        written.extend(vm.cpu.mem_read(vm.arg(0), 1))
        vm.ret(1)

    def close():
        calls.append("close")
        vm.ret()

    def append():
        calls.append("client")
        vm.ret(1)

    vm.callbacks.update({
        0x43C750: lambda: vm.ret(2), 0x552640: send,
        0x4041D0: allocate, 0x40425D: lambda: vm.ret(),
        0x41C8F0: receive, 0x40A5C0: lambda: vm.ret(0),
        0x409E10: lambda: vm.ret(vm.data + 2048), 0x565C27: lambda: vm.ret(),
        vm.data + 4096: lambda: vm.ret(1, pop=2),
        0x408CC0: lambda: vm.ret(1), 0x408D40: lambda: vm.ret(1),
        0x409200: write, 0x408D90: close, 0x41A230: append,
        0x40F1D0: lambda: vm.ret(vm.data + 2048), 0x450C00: lambda: vm.ret(),
        0x445490: lambda: vm.ret(), 0x446030: lambda: vm.ret(0),
    })
    for size in (65535, 65536, 65537, 131072, 131073):
        capture = (captures / f"savedata-{size}.bin").read_bytes()
        expected = bytes((i & 255) ^ 0xA5 for i in range(size))
        calls, responses, written = [], [], bytearray()
        offset = 0
        while offset < len(capture):
            length, = struct.unpack_from("<H", capture, offset)
            offset += 2
            data = capture[offset:offset + length]
            offset += length
            assert len(data) == length and 8 <= length <= 520
            assert data[:2] in (b"\xc2\x00", b"\xc2\x02")
            vm.cpu.mem_write(packet, data)
            vm.cpu.reg_write(UC_X86_REG_EBP, packet)
            vm.cpu.reg_write(UC_X86_REG_ESP, vm.stack)
            vm.cpu.emu_start(0x492E0D, 0x494290, count=1000000)
            assert vm.cpu.reg_read(UC_X86_REG_EIP) == 0x494290
            assert vm.cpu.reg_read(UC_X86_REG_EBP) == packet + length
            assert vm.cpu.reg_read(UC_X86_REG_ESP) == vm.stack
        assert responses == [1] + [3] * ((size + 511) // 512) + [4]
        assert calls == ["receive", "close", "client"]
        assert written == expected[:size & 0xFFFF]
        assert vm.read(slot + 0x10, 2) == [0, 0]
        print(f"GAME.EXE: reassembled={size}, acknowledged, body writes={len(written)}")


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    check(OriginalX86(image, {}), Path(sys.argv[2]))
