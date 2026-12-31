"""Probe the original Login edit callback and profile slots with synthetic data."""

import hashlib
import sys
from pathlib import Path

from unicorn.x86_const import UC_X86_REG_EIP, UC_X86_REG_ESP

from game_exe_x86 import OriginalX86

SHA256 = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"


def verify_password_edit(image):
    vm = OriginalX86(image, {})
    calls = []
    vm.write(0x595A8C, 0)

    def clear_text():
        assert vm.arg(0) == vm.data and vm.arg(1) == 0x401E
        assert vm.cpu.mem_read(vm.arg(2), 2) == bytes(2)
        calls.append("clear")
        vm.ret(0)

    def edit():
        assert [vm.arg(i) for i in range(4)] == [vm.data, event, key, state]
        calls.append("edit")
        vm.ret(7)

    vm.callbacks.update({0x46B490: clear_text, 0x487D70: edit})
    for event, key, state in ((23, 1, 0), (23, 0, 0), (21, 14, 1), (21, 14, 2), (21, 15, 2)):
        for saved in (0, 1):
            vm.write(0x69F0D0, saved)
            vm.write(0x65626A, 65)
            vm.write(0x656274, 1)
            calls.clear()
            assert vm.run(0x44AAD0, vm.data, event, key, state) == 7
            cleared = event == 21 and saved == 1
            assert calls == (["clear", "edit"] if cleared else ["edit"])
            assert vm.read(0x69F0D0) == [0 if cleared else saved]
            assert vm.read(0x65626A) == [0 if cleared else 65]
            assert vm.read(0x656274) == [0 if cleared else 1]


def verify_profile_slots(image):
    vm = OriginalX86(image, {})
    name, password = vm.data, vm.data + 32
    vm.cpu.mem_write(name, b"Player\0")
    vm.cpu.mem_write(password, b"Fixture\0")
    reads, writes = [], []

    def read_profile():
        slot = vm.arg(0)
        reads.append(slot)
        vm.write(vm.arg(1), name)
        vm.write(vm.arg(2), password)
        vm.ret(int(slot <= count))

    def write_profile():
        writes.append(vm.arg(0))
        vm.ret(success)

    vm.callbacks.update({0x40D980: read_profile, 0x40D9C0: write_profile})
    for count in (0, 1, 127, 128, 129):
        for success in (0, 1):
            reads.clear()
            writes.clear()
            vm.write(vm.stack, vm.stop, name, password)
            vm.cpu.reg_write(UC_X86_REG_ESP, vm.stack)
            # A successful write reloads 129 pairs of strings.
            vm.cpu.emu_start(0x41FCA0, vm.stop, count=30000)
            assert vm.cpu.reg_read(UC_X86_REG_EIP) == vm.stop
            assert vm.cpu.reg_read(UC_X86_REG_ESP) == vm.stack + 4
            assert writes == [min(count, 128) + 1]
            expected = list(range(1, min(count + 1, 128) + 1))
            if success:
                expected.extend(range(1, 130))
            assert reads == expected


if __name__ == "__main__":
    data = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(data).hexdigest() != SHA256:
        raise ValueError("unexpected GAME.EXE")
    verify_password_edit(data)
    verify_profile_slots(data)
    print("10 password events and 10 profile write sequences checked")
