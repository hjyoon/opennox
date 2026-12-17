"""Execute the shell's PE32 mouse spark block with real cosmetic RNG."""
from pathlib import Path
import hashlib
import json
import struct
import sys

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "server" / "testdata"))

from original_player_damage_numeric_tail_4e17b0 import OriginalPlayerDamage, dword
from unicorn.x86_const import UC_X86_REG_EIP, UC_X86_REG_ESP

FIRST = 0x43E464
AFTER = 0x43E6F8
MOUSE = 0x6990B0
STATE = 0x69BAB4
DISABLED = 0x69BAAC
RNG = 0x62EFD4

class OriginalMouseSparks(OriginalPlayerDamage):
    def words(self, address, count):
        return struct.unpack("<" + "i" * count, self.cpu.mem_read(address, count * 4))

    def observe_effect(self, cpu, address, _size, _):
        if address not in (0x431540, 0x452D80):
            return
        esp = cpu.reg_read(UC_X86_REG_ESP)
        argc = 10 if address == 0x431540 else 2
        return_address, *args = self.words(esp, argc + 1)
        self.events.append([1 if argc == 10 else 2, *args])
        if argc == 10 and self.move_on_particle and len(self.events) == 1:
            x, y, left, origin_x, origin_y = self.move_on_particle
            self.write_word(MOUSE, dword(x))
            self.write_word(MOUSE + 4, dword(y))
            self.write_word(MOUSE + 20, dword(left))
            self.write_word(STATE + 4, dword(origin_x))
            self.write_word(STATE + 8, dword(origin_y))
        if argc == 2 and self.move_on_sound:
            self.cpu.mem_write(MOUSE, struct.pack("<ii", *self.move_on_sound))
        cpu.reg_write(UC_X86_REG_ESP, esp + 4)
        cpu.reg_write(UC_X86_REG_EIP, return_address)

    def capture(self, name, state, mouse, rng, *, disabled=0, move_on_particle=None, move_on_sound=None):
        self.cpu.context_restore(self.initial)
        self.cpu.reg_write(UC_X86_REG_ESP, self.stack)
        self.cpu.mem_write(STATE, struct.pack("<4i", *state))
        self.cpu.mem_write(MOUSE, struct.pack("<6i", mouse[0], mouse[1], 0, 0, 0, mouse[2]))
        self.write_word(DISABLED, disabled)
        self.write_word(RNG, rng)
        self.events = []
        self.move_on_particle = move_on_particle
        self.move_on_sound = move_on_sound
        self.cpu.emu_start(FIRST, AFTER, count=200000)
        assert self.cpu.reg_read(UC_X86_REG_EIP) == AFTER, name
        assert self.cpu.reg_read(UC_X86_REG_ESP) == self.stack, name
        particles = [event[1:] for event in self.events if event[0] == 1]
        sounds = [event[1:] for event in self.events if event[0] == 2]
        track = b"".join(struct.pack("<" + "i" * len(event), *event) for event in self.events)
        return {
            "name": name, "state": state, "mouse": mouse, "rng": rng, "disabled": disabled,
            **({"move_on_particle": move_on_particle} if move_on_particle else {}),
            **({"move_on_sound": move_on_sound} if move_on_sound else {}),
            "final_state": list(self.words(STATE, 4)),
            "final_rng": self.read_word(RNG), "particles": len(particles), "sounds": sounds,
            **({"first_particle": particles[0], "last_particle": particles[-1]} if particles else {}),
            "event_sha256": hashlib.sha256(track).hexdigest(),
        }

def main():
    executable = Path(sys.argv[1])
    reference = OriginalMouseSparks(executable.read_bytes())
    contexts = [
        ("disabled", [1, 72, 63, 1], [220, 348, 1], 4095, {"disabled": 1}),
        ("at arm threshold", [2, 50, 100, 0], [58, 100, 0], 31, {}),
        ("past arm threshold", [0, 50, 100, 0], [58, 101, 0], 31, {}),
        ("below disarm threshold", [0, 50, 100, 1], [53, 100, 0], 31, {}),
        ("at disarm threshold", [0, 50, 100, 2], [53, 101, 0], 31, {}),
        ("one trail particle", [1, 50, 100, 1], [54, 100, 0], 77, {}),
        ("upward-left trail", [0, 535, 484, 1], [496, 467, 0], 4091, {}),
        ("signed negative origin", [0, -15, -5, 1], [-3, -12, 0], 237, {}),
        ("signed overflow", [0, 0, 0, 1], [46341, 0, 0], 91, {}),
        ("inactive signed overflow", [0, 0, 0, 0], [46341, 0, 0], 91, {}),
        ("fresh press", [0, 320, 240, 0], [320, 240, 1], 4050, {}),
        ("held press", [7, 320, 240, 0], [320, 240, 1], 4095, {}),
        ("release", [1, 320, 240, 0], [320, 240, 0], 103, {}),
        ("button word two", [1, 320, 240, 0], [320, 240, 2], 103, {}),
        ("trail then sound and burst", [0, 320, 240, 1], [327, 226, 1], 3920, {}),
        ("move while spawning trail", [0, 320, 240, 1], [334, 253, 1], 4088, {
            "move_on_particle": [161, 177, 0, 390, 230],
        }),
        ("move during click sound", [0, 320, 240, 0], [320, 240, 1], 4095, {
            "move_on_sound": [337, 218],
        }),
    ]
    rows = [reference.capture(name, state, mouse, rng, **options) for name, state, mouse, rng, options in contexts]
    output = {"original_sha256": reference.sha256, "original_startup_fpcw": reference.startup_control_word, "rows": rows}
    with Path(sys.argv[2]).open("w") as file:
        print("{", file=file)
        print(f'  "original_sha256": "{output["original_sha256"]}",', file=file)
        print(f'  "original_startup_fpcw": {output["original_startup_fpcw"]},', file=file)
        print('  "rows": [', file=file)
        for index, row in enumerate(rows):
            comma = "," if index + 1 < len(rows) else ""
            print("    " + json.dumps(row, separators=(",", ":")) + comma, file=file)
        print("  ]", file=file)
        print("}", file=file)
    print(f"FPCW={reference.startup_control_word:#x}; {len(rows)} cases; {sum(row['particles'] for row in rows)} particles")

if __name__ == "__main__":
    main()
