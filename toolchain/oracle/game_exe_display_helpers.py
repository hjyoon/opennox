"""Trace auxiliary display functions using synthetic buffers and window services."""

import hashlib
import sys
from pathlib import Path

from unicorn.x86_const import UC_X86_REG_ECX

from game_exe_x86 import OriginalX86


def fills(vm):
    base = vm.data
    for entry in (0x49E380, 0x49E3C0):
        vm.write(0x713200, entry)
        for size in range(-1, 34):
            for color in (0, 0x44332211, 0x7FFF7FFF, 0xFFFFFFFF):
                vm.cpu.mem_write(base, b"\xa5" * 40)
                result = vm.run(0x49D1C0, base + 1, color, size)
                pattern = color.to_bytes(4, "little")
                words, tail = divmod(max(size, 0), 4)
                pixels = pattern * words
                if entry == 0x49E3C0:
                    pixels += pattern[:tail & ~1]
                else:
                    pixels += pattern[:1] * tail
                assert vm.cpu.mem_read(base, 40) == b"\xa5" + pixels + b"\xa5" * (39 - len(pixels))
                assert result == (color if size > 0 else size & 0xFFFFFFFF)


def rays(vm):
    for occupied in (0, 95, 96):
        vm.write(0x712B08, *range(1, occupied + 1), *([0] * (96 - occupied)))
        for count in (0, 1, 96):
            vm.write(0x712988, *range(200, 296))
            vm.write(0x712C88, count)
            for candidate in (0, 1, 95, 96, 97, 200, 201, 295, 296):
                hit = (0 < candidate <= occupied or 200 <= candidate < 200 + count
                       or candidate == 0 and occupied < 96)
                assert vm.run(0x49C520, candidate) == int(hit)


def camera_and_queue(vm):
    dst = vm.data
    for x, y in ((0, 0), (0xFFFFFFFF, 2), (0x80000000, 0x7FFFFFFF)):
        vm.write(0x69A6F8, x, y)
        vm.write(dst, 1, 2, 3)
        assert vm.run(0x435690, dst) == dst
        assert vm.read(dst, 3) == [x, y, 3]

    head = 0x6F8AB0
    for count in (0, 1, 5):
        links = [head] + [vm.data + 256 + 16 * i for i in range(count)]
        for i, node in enumerate(links):
            vm.write(node, links[(i + 1) % len(links)], links[i - 1], head if not i else i)
        before = [vm.read(node, 3) for node in links]
        assert vm.run(0x48D7B0) == 0
        assert before == [vm.read(node, 3) for node in links]


def options(vm):
    parent, overlay = vm.data + 1024, vm.data + 2048
    windows, draws = [], []

    def create():
        assert (vm.arg(0), vm.arg(1), vm.arg(6)) == (parent, 0, 0)
        windows.append(tuple(vm.arg(i) for i in range(2, 6)))
        vm.ret(overlay)

    def install():
        assert (vm.arg(0), vm.arg(1)) == (overlay, 0x4ADEF0)
        vm.ret()

    def position():
        assert vm.arg(0) == overlay
        vm.write(vm.arg(1), x + 12)
        vm.write(vm.arg(2), y + 4)
        vm.ret()

    def draw():
        draws.append(tuple(vm.arg(i) for i in range(4)))
        vm.ret()

    vm.callbacks.update({0x46C3E0: create, 0x46B340: install, 0x46AA60: position, 0x49CF10: draw})
    vm.write(0x714214, parent)
    vm.run_fragment(0x4ADE38, 0x4ADE7F)
    assert windows == [(113, 116, 138, 79), (94, 310, 145, 53)]
    for x, y, w, h in windows:
        vm.write(overlay + 8, w, h)
        assert vm.run(0x4ADEF0, overlay, 0) == 1
        assert draws.pop() == (x + 12, y + 4, w, h)


def text_helpers(vm):
    helper = vm.data
    released = []

    def allocate():
        assert vm.arg(0) == 4
        vm.ret(helper)

    def configure():
        assert vm.cpu.reg_read(UC_X86_REG_ECX) == helper and vm.arg(0) == 11
        vm.ret(pop=1)

    def release():
        released.append(vm.arg(0))
        vm.ret()

    vm.callbacks[0x5667CB] = allocate
    vm.callbacks[0x56FFE0] = lambda: vm.ret(vm.cpu.reg_read(UC_X86_REG_ECX))
    vm.callbacks[0x570142] = configure
    vm.callbacks[0x570070] = lambda: vm.ret()
    vm.callbacks[0x565830] = release
    vm.callbacks[0x40425D] = release
    assert vm.run(0x488B60) == 1 and vm.read(0x6F7B18) == [helper]
    for _ in range(2):
        assert vm.run(0x488BA0) == 1 and vm.read(0x6F7B18) == [0]
        assert released == [helper]
    vm.write(0x6F7B24, helper + 32)
    assert vm.run(0x4896E0) == 1 and vm.read(0x6F7B24) == [helper + 32]
    assert released == [helper, helper + 32]


def fixed_sprite_parameters(vm):
    addresses = (0x973F80, 0x973F20, 0x973F3C, 0x973F38, 0x973F7C, 0x973F2C)
    for sample in ((1, 2, 3, 4, 5, 6), (-1, -2, 0, 32767, 32768, 65535),
                   (65536, -65537, 0x7FFFFFFF, -0x80000000, 123, -45)):
        vm.write(0x973F90, 0)
        vm.write(0x973F44, 17)
        vm.run(0x47D420, *sample)
        assert vm.read(0x973F90) == [1] and vm.read(0x973F44) == [17]
        assert [vm.read(a)[0] for a in addresses] == [(x << 16) & 0xFFFFFFFF for x in sample]


def floor_dump(vm):
    # Observe text handed to the CRT, before Windows newline translation.
    def string(p):
        return bytes(vm.cpu.mem_read(p, 64)).split(b"\0")[0]

    def filename():
        name = string(vm.arg(1)) % vm.arg(2)
        vm.cpu.mem_write(vm.arg(0), name + b"\0")
        vm.ret(len(name))

    def open_file():
        assert string(vm.arg(1)) == b"w"
        events.append(string(vm.arg(0)))
        vm.ret(7 if opened else 0)

    def write():
        assert vm.arg(0) == 7
        fmt = string(vm.arg(1))
        args = tuple(vm.arg(i + 2) for i in range(fmt.count(b"%d")))
        data = fmt % args
        output.extend(data)
        vm.ret(len(data))

    def lookup():
        assert vm.arg(1) == 0
        vm.ret(vm.arg(0))

    def message():
        assert string(vm.arg(1)) == events[0]
        events.append(string(vm.arg(0)))
        vm.ret()

    def close():
        assert vm.arg(0) == 7
        events.append(b"close")
        vm.ret()

    vm.callbacks.update({0x565C27: filename, 0x56586C: open_file, 0x566945: write,
                         0x40F1D0: lookup, 0x4517A0: message, 0x407533: close})
    vm.write(0x699188, 9)
    vm.write(0x973C90, vm.data)
    vm.cpu.mem_write(0x9753C0, bytes([1, 2, 3]) + bytes(254 * 3) + bytes([255, 128, 0]))
    for width, height, opened, row_data, want in (
        (1, 1, False, b"\0", b""),
        (1, 2, True, b"\xff\0\xff\0", b"255 128 0 1 2 3 "),
        (61, 1, True, bytes(60) + b"\xff", b"1 2 3 " * 60 + b"\n255 128 0 "),
    ):
        seq = vm.read(0x699188)[0]
        events, output = [], bytearray()
        vm.write(0x97484C, width, height)
        vm.write(0x974864, width + 2)
        vm.cpu.mem_write(vm.data, row_data)
        vm.run(0x430F00)
        assert vm.read(0x699188) == [seq + 1]
        assert events == [b"sshot%03d.ppm" % seq] + ([b"SnapshotWritten", b"close"] if opened else [b"BadOpen"])
        assert output == (b"P3\n#Nox Bitmap dump\n640 480 256\n" + want if opened else b"")


def check(vm):
    fills(vm)
    rays(vm)
    camera_and_queue(vm)
    options(vm)
    text_helpers(vm)
    fixed_sprite_parameters(vm)
    floor_dump(vm)
    print("3 six-word sprite parameter sets, 3 indexed floor dumps")
    print("280 span fills, 81 ray lookups, 3 camera copies, 3 queues, 2 shaded windows, text cleanup")


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    check(OriginalX86(image, {}))
