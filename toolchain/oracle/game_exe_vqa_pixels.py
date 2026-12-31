"""Hash the packed RGB555 movie frames produced by the original x86 routines."""

import hashlib
import struct
import sys
from pathlib import Path

from unicorn.x86_const import UC_X86_REG_EAX, UC_X86_REG_EIP, UC_X86_REG_ESP

from game_exe_x86 import map_image


MOVIES = {
    "CONJURER.VQA": "db1f2780e7cd80bc378d7bd5ba7961a7dac7e7d3942ac5f4e7c36de821913fee",
    "NOXLOGO.VQA": "d59eee43edee006e86fd02aba3f98debdfa5d3cd1f268bc309f34c9967bb49c0",
    "WARRIOR.VQA": "e6cc58e5115660ddf70df8a600cd0fd6137c1dbb5ba223b09a7916c1377612a5",
    "WIZARD.VQA": "b4fb4d930b5c604eb20f4a419d42fe9b0f907a6794a376a5976783c39a883461",
    "WWLOGO.VQA": "e99ca6c01b8d50f5ef5cbf179f48ebea5212e67efd761d0acb1bc9e1523e4c6c",
}
STACK, STOP, DECODER = 0x21002000, 0x21004000, 0x21006000
SOURCE, BOOK_END, COMMANDS, OUTPUT = 0x21100000, 0x21280000, 0x21300000, 0x21400000


def invoke(cpu, address, *args):
    cpu.mem_write(STACK, struct.pack(f"<{len(args)+1}I", STOP, *args))
    cpu.reg_write(UC_X86_REG_ESP, STACK)
    cpu.emu_start(address, STOP, timeout=2_000_000)
    if cpu.reg_read(UC_X86_REG_EIP) != STOP or cpu.reg_read(UC_X86_REG_ESP) != STACK + 4:
        raise AssertionError(f"unfinished call to {address:08x}")
    return cpu.reg_read(UC_X86_REG_EAX)


def video_chunks(stream, end):
    while stream.tell() < end:
        tag, size = struct.unpack(">4sI", stream.read(8))
        limit = stream.tell() + size
        if limit > end:
            raise ValueError("truncated VQA chunk")
        if tag in (b"VQFR", b"VQFL"):
            yield from video_chunks(stream, limit)
        elif tag in (b"CBFZ", b"VPRZ", b"VPTR"):
            yield tag, stream.read(size)
        stream.seek(limit + size % 2)


def draw_wizard_exception(cpu, draw, args, size):
    # Q296. Two references exceed the allocation. Render identical inputs with
    # two different guard values, then retain only the affected prior pixels.
    previous = bytes(cpu.mem_read(OUTPUT, size))
    cpu.mem_map(BOOK_END, 0x20000)
    results = []
    for value in (0x11, 0x77):
        cpu.mem_write(BOOK_END, bytes([value]) * 0x20000)
        cpu.mem_write(OUTPUT, previous)
        invoke(cpu, draw, *args)
        results.append(cpu.mem_read(OUTPUT, size))
    cpu.mem_unmap(BOOK_END, 0x20000)
    first, second = results
    affected = [i for i in range(0, size, 2) if first[i:i+2] != second[i:i+2]]
    assert affected == [
        (640 * y + x) * 2
        for y in range(12, 16) for origin in (460, 468) for x in range(origin, origin + 4)
    ]
    for i in affected:
        first[i:i+2] = previous[i:i+2]
    cpu.mem_write(OUTPUT, bytes(first))


def check(image, path):
    cpu = map_image(image)
    cpu.mem_map(0x21000000, BOOK_END - 0x21000000)
    cpu.mem_map(COMMANDS, 0x200000)
    with path.open("rb") as stream:
        if hashlib.file_digest(stream, "sha256").hexdigest() != MOVIES[path.name]:
            raise ValueError(f"unexpected input {path.name}")
        stream.seek(0)
        header = stream.read(62)[20:]
        count, width, height, bx, by = struct.unpack_from("<HHHBB", header, 4)
        assert (width, height, bx, header[32]) == (640, 400, 4, 4)
        blocks, = struct.unpack_from("<H", header, 16)
        capacity = blocks * bx * by * 2 + 8
        book = BOOK_END - capacity
        cpu.mem_write(DECODER + 0xE8, header)
        invoke(cpu, 0x556280, 15)  # GAME.EXE 005554AC
        assert invoke(cpu, 0x5562A0, 7) == 0
        assert invoke(cpu, 0x5562A0, 15) == 1
        invoke(cpu, 0x556050)
        invoke(cpu, 0x55FC50, DECODER)
        columns, rows = struct.unpack("<II", cpu.mem_read(DECODER + 0x6C4, 8))
        draw, = struct.unpack("<I", cpu.mem_read(DECODER + 0x788, 4))
        assert (columns, rows) == (width // bx, height // by)
        assert draw == {2: 0x5654A0, 4: 0x564FB0}[by]
        assert invoke(cpu, 0x5562A0, 11) == 0
        frames = 0
        digest = hashlib.sha256()
        for tag, data in video_chunks(stream, path.stat().st_size):
            if tag == b"VPTR":
                cpu.mem_write(COMMANDS, data)
            else:
                cpu.mem_write(SOURCE, data)
                dest, limit = (book, capacity) if tag == b"CBFZ" else (COMMANDS, 0x100000)
                length = invoke(cpu, 0x562C9B, SOURCE, dest, limit)
                assert 0 < length <= limit
                if tag == b"CBFZ":
                    continue
            # The original decoder retains skipped blocks from the prior frame.
            args = book, COMMANDS, OUTPUT, columns, rows, width
            if path.name == "WIZARD.VQA" and frames + 1 == 1260:
                draw_wizard_exception(cpu, draw, args, 2 * width * height)
            else:
                invoke(cpu, draw, *args)
            digest.update(cpu.mem_read(OUTPUT, 2 * width * height))
            frames += 1
        assert frames == count
        print(path.name, frames, f"{draw:08x}", digest.hexdigest(), flush=True)


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    folder = Path(sys.argv[1]).parent / "MOVIES"
    for name in MOVIES:
        check(image, folder / name)
