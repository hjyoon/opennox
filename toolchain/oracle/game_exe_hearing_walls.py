"""Run the original hearing and ray code on the observed BluDeath wall cases."""

import hashlib
import struct
import sys
from pathlib import Path

from unicorn.x86_const import UC_X86_REG_FPCW

from game_exe_x86 import OriginalX86


def point_words(point):
    return struct.unpack("<2I", struct.pack("<2f", *point))


def check(vm):
    listener, event, buckets = vm.data, vm.data + 0x100, vm.data + 0x1000
    vm.cpu.reg_write(UC_X86_REG_FPCW, 0xE7F)
    vm.write(listener + 0x38, *point_words((3311, 3380)))
    sound_id = 276  # RunOnDirt in the local sound table.
    vm.write(event, sound_id)
    vm.write(0x753B80 + 28 * sound_id, 600, 0x44)
    vm.write(0x75ABF0, 0)
    vm.write(0x611C2C, buckets)
    tile = 61
    vm.write(0x865C40 + 12332 * tile, 1)
    records = {}
    for i, (x, y, direction) in enumerate(((140, 148, 7), (159, 153, 0))):
        record = vm.data + 0x200 + i * 0x40
        vm.cpu.mem_write(record, bytes((direction, tile, 0, 0, 0, x, y)))
        records[buckets + 4 * (((x << 8) + y) & 0x1FFF)] = record

    cases = [
        ((3439, 3476), 73, 73),
        ((3089.2688, 3471.844), 60, 30),
        ((3699.0293, 3540.727), 30, -1),
    ]
    for source, clear, blocked in cases:
        vm.write(event + 8, *point_words(source))
        for include_walls, want in ((False, clear), (True, blocked)):
            for bucket, record in records.items():
                vm.write(bucket, record if include_walls else 0)
            got = vm.run(0x50D000, listener, event, instruction_limit=50000)
            assert got == (want & 0xFFFFFFFF), (source, got, want)
    print("GAME.EXE: six hearing cases through the original ray and wall lookups matched")


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    check(OriginalX86(image, {}))
