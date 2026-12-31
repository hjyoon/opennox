"""Verify the ground Crown branch with the original team and player records."""

import hashlib
import sys
from pathlib import Path

from unicorn.x86_const import UC_X86_REG_EFLAGS, UC_X86_REG_EIP, UC_X86_REG_ESI, UC_X86_REG_ESP

from game_exe_x86 import OriginalX86


def check(vm):
    crown_type = 242
    draw, skip = 0x475D4C, 0x475C77
    team_active = 0x654DA8
    player_head = 0x6D3DDC
    vm.write(0x6E0094, crown_type)
    vm.callbacks[skip] = vm.cpu.emu_stop
    cases = [
        (False, (), True, True),
        (False, (False,), True, True),
        (False, (True,), True, False),
        (False, (False, True), True, False),
        (False, (True,), False, True),
        (True, (), True, True),
        (True, (False,), True, True),
        (True, (True,), True, True),
    ]
    for teams, carriers, crown, want in cases:
        for team in range(1, 17):
            vm.write(team_active + 80 * team, int(teams and team in (1, 2)))
        vm.write(vm.data + 0x6C, crown_type if crown else crown_type + 1)
        vm.write(vm.data + 0x70, 0)  # An ordinary item, not a player or monster.
        head = 0
        for i, carries_crown in enumerate(reversed(carriers), 1):
            player = vm.data + 0x200 * i
            vm.write(player + 0x7C, (1 << 30) if carries_crown else 0)
            vm.write(player + 0x1A0, head)
            head = player
        vm.write(player_head, head)
        vm.cpu.reg_write(UC_X86_REG_ESI, vm.data)
        vm.cpu.reg_write(UC_X86_REG_ESP, vm.stack)
        vm.cpu.reg_write(UC_X86_REG_EFLAGS, 2)
        vm.cpu.emu_start(0x475CC9, draw, count=600)
        target = vm.cpu.reg_read(UC_X86_REG_EIP)
        assert target == (draw if want else skip), (teams, carriers, crown, hex(target))
        assert vm.cpu.reg_read(UC_X86_REG_ESP) == vm.stack
    print(f"GAME.EXE: {len(cases)} ground Crown and ordinary item draw branches matched")


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    check(OriginalX86(image, {}))
