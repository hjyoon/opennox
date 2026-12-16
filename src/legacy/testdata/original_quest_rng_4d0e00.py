"""Execute the original Quest startup seeding and replay live map selections.

Pass GAME.EXE and, optionally, a host-quest-twenty-stages-map-oracle log.
The original game instructions and lookup table run in Unicorn. Only the
clock result and the CRT thread-data pointer are supplied by the fixture.
"""

import json
from pathlib import Path
import struct
import sys

from unicorn import UC_HOOK_CODE
from unicorn.x86_const import UC_X86_REG_EAX, UC_X86_REG_EFLAGS, UC_X86_REG_EIP, UC_X86_REG_ESP

sys.path.insert(0, str(Path(__file__).resolve().parents[2] / "server/testdata"))
from original_player_damage_numeric_tail_4e17b0 import OriginalPlayerDamage


def verify(game, log):
    original = OriginalPlayerDamage(game.read_bytes())
    cpu = original.cpu
    thread = original.target + 0x3000
    logic, other = 0x62efd0, 0x62efd4
    history_count, history_clock = 0x74e650, 0x74e654
    last_index, records = 0x5b5d88, 0x748b20
    second = 0

    def runtime_boundary(machine, address, _size, _):
        if address not in (0x566bd3, 0x4027fc):
            return
        stack = machine.reg_read(UC_X86_REG_ESP)
        if address == 0x566bd3:
            assert original.read_word(stack + 4) == 0
        machine.reg_write(UC_X86_REG_EAX, second if address == 0x566bd3 else thread)
        machine.reg_write(UC_X86_REG_ESP, stack + 4)
        machine.reg_write(UC_X86_REG_EIP, original.read_word(stack))

    cpu.hook_add(UC_HOOK_CODE, runtime_boundary)

    def call(address):
        cpu.reg_write(UC_X86_REG_ESP, original.stack)
        cpu.reg_write(UC_X86_REG_EFLAGS, 2)
        original.write_word(original.stack, original.return_address)
        cpu.emu_start(address, original.return_address, count=200000)
        assert cpu.reg_read(UC_X86_REG_EIP) == original.return_address
        return cpu.reg_read(UC_X86_REG_EAX)

    for second in (0, 4095, 4096, 1700000123, 1797434078):
        cpu.context_restore(original.initial)
        original.write_word(logic, 17)
        original.write_word(other, 31)
        original.write_word(thread + 0x14, 0xfacefeed)
        call(0x415f70)
        cursors = (second % 4096,) * 2
        assert (original.read_word(logic), original.read_word(other)) == cursors
        assert original.read_word(thread + 0x14) == 0xfacefeed
        original.write_word(history_count, 5)
        assert call(0x4d0e00) == 0
        assert original.read_word(history_count) == 0
        assert original.read_word(thread + 0x14) == second
        assert (original.read_word(logic), original.read_word(other)) == cursors
        draw = call(0x40200d)
        assert draw == ((214013 * second + 2531011) >> 16) & 0x7fff
        print(f"startup {second}: cursors={cursors}, CRT seed={second}, first CRT draw={draw}")

    if log is None:
        return
    marker = "QUEST SELECTION SNAPSHOT: "
    selections = [json.loads(line.split(marker, 1)[1])
                  for line in log.read_text().splitlines() if marker in line]
    assert selections
    for ordinal, selection in enumerate(selections, 1):
        before, after = selection["Before"], selection["After"]
        cpu.context_restore(original.initial)
        original.write_word(logic, before["LogicIndex"])
        original.write_word(other, before["OtherIndex"])
        original.write_word(history_count, before["Count"])
        original.write_word(history_clock, before["Clock"])
        original.write_word(last_index, before["LastIndex"])
        history = b"".join(struct.pack("<I20sII", row["Group"], bytes(row["Name"]),
                                       row["Uses"], row["LastUsed"]) for row in before["Entries"])
        cpu.mem_write(records, history)
        selected = call(0x4d0f60)
        index = selection["ResultIndex"]
        assert selected == records + 4 + 32 * index
        assert original.read_word(logic) == after["LogicIndex"]
        assert original.read_word(other) == after["OtherIndex"] == before["OtherIndex"]
        assert original.read_word(history_count) == before["Count"]
        assert original.read_word(history_clock) == before["Clock"]
        assert original.read_word(last_index) == before["LastIndex"]
        assert bytes(cpu.mem_read(records, len(history))) == history
        name = bytes(before["Entries"][index]["Name"]).split(b"\0", 1)[0].decode()
        print(f"selection {ordinal}: {name}, Logic {before['LogicIndex']} -> {after['LogicIndex']}")


if __name__ == "__main__":
    verify(Path(sys.argv[1]), Path(sys.argv[2]) if len(sys.argv) == 3 else None)
