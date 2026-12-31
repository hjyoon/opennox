"""Player hurt choices and heartbeat volume/timing at the sound dispatch boundary."""

import hashlib
import struct
import sys
from pathlib import Path

from unicorn.x86_const import UC_X86_REG_EBX, UC_X86_REG_EDI, UC_X86_REG_ESI

from game_exe_x86 import OriginalX86


def check(vm):
    unit, update, player = vm.data, vm.data + 0x1000, vm.data + 0x2000
    vm.write(update + 0x114, player)
    sounds = []

    def queue():
        assert [vm.arg(i) for i in (1, 2, 3)] == [unit, 0, 0]
        sounds.append(vm.arg(0))
        vm.ret()

    vm.callbacks[0x501960] = queue
    for female in (0, 1):
        vm.write(player + 0x8CC, female)
        for kind in (0, 5):
            vm.write(unit + 0x20C, kind)
            for damage in (-1, 0, 1, 70, 71, 450, 451):
                vm.cpu.reg_write(UC_X86_REG_ESI, update)
                vm.cpu.reg_write(UC_X86_REG_EDI, unit)
                vm.cpu.reg_write(UC_X86_REG_EBX, damage)
                sounds.clear()
                vm.run_fragment(0x4F8281, 0x4F832E)
                base = 317 + 10 * female
                expected = base + (3 if kind == 5 else int(damage > 70) + int(damage > 450))
                assert sounds == ([expected] if damage > 0 else [])
    print("hurt decisions", 28)

    def play():
        assert vm.arg(0) == 896
        sounds.append(vm.arg(1))
        vm.ret()

    vm.callbacks[0x452D80] = play
    vm.write(0x85319C, 2)
    for rate in (30, 60):
        vm.write(0x85B3FC, rate)
        vm.write(0x62EFD8 + 4 * 4, 0)
        sounds.clear()
        events = hashlib.sha256()
        for frame in range(1200):
            health = max(0, 100 - frame // 10)
            vm.write(0x84EA04, frame)
            vm.write(0x6DF344, health, 101)
            before = len(sounds)
            vm.run(0x470DE0)
            if len(sounds) != before:
                assert vm.read(0x62EFD8 + 4 * 4) == [frame]
                events.update(struct.pack("<II", frame, sounds[-1]))
        print("heartbeat", rate, len(sounds), events.hexdigest())


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    check(OriginalX86(image, {}))
