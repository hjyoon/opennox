"""Capture damage, fractional carry and armor wear from GAME.EXE PlayerDamage.

Run with GAME.EXE and an output path. The original startup and damage code
execute directly. Armor wear and DefaultDamage are observed at call entry.
Go integration tests cover the attacker and effects around these call sites.
"""

import hashlib
import itertools
import json
from pathlib import Path
import struct
import sys

from unicorn import UC_ARCH_X86, UC_HOOK_CODE, UC_MODE_32, Uc
from unicorn.x86_const import UC_X86_REG_EAX, UC_X86_REG_EIP, UC_X86_REG_ESP, UC_X86_REG_FPCW


def float_bits(value):
    return struct.unpack("<I", struct.pack("<f", value))[0]


def bits_float(bits):
    return struct.unpack("<f", struct.pack("<I", bits))[0]


def dword(value):
    return value & 0xffffffff


def signed(word):
    return word if word < 0x80000000 else word - 0x100000000


class OriginalPlayerDamage:
    stack = 0x20008000
    target = 0x21000000
    update = 0x21001000
    player_info = 0x21002000
    return_address = 0x30000000

    def __init__(self, game):
        self.sha256 = hashlib.sha256(game).hexdigest()
        assert self.sha256 == "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
        pe = struct.unpack_from("<I", game, 60)[0]
        optional = pe + 24
        base = struct.unpack_from("<I", game, optional + 28)[0]
        size = (struct.unpack_from("<I", game, optional + 56)[0] + 4095) & ~4095
        table = optional + struct.unpack_from("<H", game, pe + 20)[0]
        self.cpu = Uc(UC_ARCH_X86, UC_MODE_32)
        self.cpu.mem_map(base, size)
        for index in range(struct.unpack_from("<H", game, pe + 6)[0]):
            _, address, length, offset = struct.unpack_from("<IIII", game, table + 40 * index + 8)
            if length:
                self.cpu.mem_write(base + address, game[offset:offset + length])
        self.cpu.mem_map(0x20000000, 0x10000)
        self.cpu.mem_map(self.target, 0x4000)
        self.cpu.mem_map(self.return_address, 0x1000)
        self.cpu.reg_write(UC_X86_REG_ESP, self.stack)
        self.cpu.reg_write(UC_X86_REG_FPCW, 0x027f)
        self.cpu.emu_start(0x4014b5, 0x4014c4, count=20000)
        self.startup_control_word = self.cpu.reg_read(UC_X86_REG_FPCW)
        assert self.startup_control_word == 0x0e3f
        self.initial = self.cpu.context_save()
        self.cpu.hook_add(UC_HOOK_CODE, self.observe_effect)

    def write_word(self, address, value):
        self.cpu.mem_write(address, struct.pack("<I", value))

    def read_word(self, address):
        return struct.unpack("<I", self.cpu.mem_read(address, 4))[0]

    def observe_effect(self, cpu, address, _size, _):
        if address not in (0x4e2180, 0x4e0b30):
            return
        stack = cpu.reg_read(UC_X86_REG_ESP)
        args = struct.unpack("<6I", cpu.mem_read(stack, 24))
        assert args[1:4] == (self.target, 0, 0) and args[5] == self.damage_type
        if address == 0x4e2180 and self.enable_quest_during_wear:
            self.write_word(0x5d53a4, 0x1000)
        self.effects.append((address, args[4]))
        cpu.reg_write(UC_X86_REG_EAX, int(address == 0x4e0b30))
        cpu.reg_write(UC_X86_REG_EIP, args[0])
        cpu.reg_write(UC_X86_REG_ESP, stack + 4)

    def capture(self, inputs, enable_quest_during_wear=False):
        typ, player, raw, armor, carry, quest, scale = inputs
        self.cpu.context_restore(self.initial)
        self.cpu.mem_write(self.target, bytes(0x4000))
        self.write_word(self.target + 8, 4 if player else 2)
        self.write_word(self.target + 12, 0x10)
        self.write_word(self.target + 0x2ec, self.update)
        self.write_word(self.update + 0x114, self.player_info)
        self.write_word(self.update + (0xe4 if player else 0x818), armor)
        carry_address = self.update + (0x54 if player else 4)
        self.write_word(carry_address, carry)
        self.write_word(0x5d53a4, 0x1000 if quest and not enable_quest_during_wear else 0)
        self.write_word(0x5b8530, scale)
        self.write_word(0x85b7a0, 0)
        self.cpu.mem_write(self.stack, struct.pack("<6I", self.return_address, self.target, 0, 0, raw, typ))
        self.cpu.reg_write(UC_X86_REG_ESP, self.stack)
        self.effects = []
        self.damage_type = typ
        self.enable_quest_during_wear = enable_quest_during_wear
        self.cpu.emu_start(0x4e17b0, self.return_address, count=10000)
        assert self.cpu.reg_read(UC_X86_REG_EIP) == self.return_address
        assert self.cpu.reg_read(UC_X86_REG_ESP) == self.stack + 4
        assert self.cpu.reg_read(UC_X86_REG_FPCW) == self.startup_control_word
        assert self.cpu.reg_read(UC_X86_REG_EAX) == 1
        assert [address for address, _ in self.effects] in ([0x4e0b30], [0x4e2180, 0x4e0b30])
        wear = dict(self.effects).get(0x4e2180, 0)
        return [*inputs, self.effects[-1][1], self.read_word(carry_address), wear]


def contexts():
    # Keys use the Go tests' original binary32 and signed-DWORD bit patterns.
    cases = set()

    def add(typ, player, raw, armor, carry, quest=False, scale=1):
        cases.add((typ, int(player), dword(raw), float_bits(armor), float_bits(carry),
                   int(quest), float_bits(scale if quest else 1)))

    for typ in (0, 2, 10):  # Blade, Crush, Claw
        for raw in (-5, 0, 5):
            add(typ, True, raw, .25, .125)
            add(typ, True, raw, .5, .125)
            add(typ, True, raw, .25, .5)
        add(typ, True, 1, .5, -.5)
        add(typ, True, 1, .25, -.5)
        add(typ, True, 5, .5, .125, True, .5)
        add(typ, True, 5, .25, .5, True, .5)
        for player, quest in itertools.product((False, True), repeat=2):
            add(typ, player, 9, .5, .4, quest, .5)
    for typ, player, raw, quest in itertools.product((1, 2, 3), (False, True), (-9, 0, 1, 9), (False, True)):
        add(typ, player, raw, .5, .4, quest, .5)
    for raw in (1, 5, 21):
        add(11, True, raw, .25, .5)
    for raw, armor, carry in ((8, 0, 0), (8, .25, .25), (1, .5, 0), (5, .5, 0),
                              (3, .5, 0), (0, .25, .25), (-3, .25, .25), (-5, .5, 0)):
        add(11, True, raw, armor, carry)
    for player in (False, True):
        add(3, player, 9, .5, .75)
        add(0, player, 3, .5, .25)
        for raw, armor in ((-3, .5), (0, 0), (0, .5), (3, .5)):
            add(0, player, raw, armor, 0)
        for carry in (0, .25, .5):
            add(3, player, 3, .25, carry)
        for raw in (-11, -9, -1, 0, 1, 9, 11, 96):
            add(7, player, raw, .5, .25)
        add(7, player, 9, .5, .75)
    raw_quest_cases = itertools.product((5, 6, 13, 14, 15, 16), (False, True),
                                       (-7, -3, 0, 1, 5, 7, 9), (-.5, .5, 0))
    for typ, player, raw, scale in raw_quest_cases:
        add(typ, player, raw, .25, .125, True, scale)
    for raw, quest, scale in ((-3, False, 0), (0, False, 0), (1, False, 0), (9, False, 0),
                              (-3, True, .25), (0, True, .25), (1, True, .25), (9, True, .5)):
        add(5, False, raw, .9, .25, quest, scale)
    return sorted(cases)


def prior_go(row):
    typ, _, raw_bits, armor_bits, carry_bits, quest, scale_bits = row[:7]
    raw, armor, carry = signed(raw_bits), bits_float(armor_bits), bits_float(carry_bits)
    damage, wear = raw, raw if typ == 1 else 0
    if typ in (0, 2, 3, 7, 8, 10, 11):
        absorption = armor / 2 if typ == 2 else armor
        amount = bits_float(float_bits((1 - absorption) * raw))
        total = bits_float(float_bits(amount + carry))
        damage = round(total)
        carry = bits_float(float_bits(total - damage))
        wear = raw - damage
    if raw > 0 and damage == 0:
        damage = 1
    if quest:
        before = damage
        damage = round(bits_float(float_bits(bits_float(scale_bits) * damage)))
        if before > 0 and damage < 1:
            damage = 1
    return [dword(damage), float_bits(carry), dword(wear)]


def main():
    game = OriginalPlayerDamage(Path(sys.argv[1]).read_bytes())
    rows = [game.capture(inputs) for inputs in contexts()]
    late_quest = (2, 0, 9, float_bits(.5), float_bits(.4), 1, float_bits(.5))
    assert game.capture(late_quest, enable_quest_during_wear=True) == game.capture(late_quest)
    different = sum(prior_go(row) != row[7:] for row in rows)
    with Path(sys.argv[2]).open("x") as output:
        output.write("{\n")
        output.write(f'  "original_sha256": "{game.sha256}",\n')
        output.write(f'  "original_startup_control_word": {game.startup_control_word},\n')
        output.write('  "rows": [\n')
        output.write(",\n".join("    " + json.dumps(row) for row in rows))
        output.write("\n  ]\n}\n")
    print(f"GAME.EXE numeric contexts: {len(rows)}. Prior nearest-even arithmetic differed in {different}.")


if __name__ == "__main__":
    main()
