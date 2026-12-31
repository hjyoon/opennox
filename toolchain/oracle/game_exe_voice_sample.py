"""Replay the GAME.EXE voice allocation and audio event completion paths."""

import hashlib
import sys
from pathlib import Path

from unicorn.x86_const import UC_X86_REG_EDX

from game_exe_x86 import OriginalX86


def sample(vm):
    voice, record = vm.data, vm.data + 512
    buffers = [vm.data + 0x1000, vm.data + 0x5000]
    allocate, attach, release, lookup, finish = [vm.data + 0x9000 + i for i in range(5)]
    vm.write(0x5813A0, allocate)
    vm.write(0x58139C, attach)
    vm.write(0x581438, release)
    vm.write(0x5813A8, lookup)
    vm.write(voice + 0x11C, finish)
    vm.write(0x69BAC4, 42)
    trace = []

    def reserve():
        assert vm.arg(0) == [32, 16384, 16384][len(trace)]
        address = [record, *buffers][len(trace)]
        trace.append(address)
        vm.ret(address)

    def acquire():
        assert vm.arg(0) == 42 and vm.read(voice + 0x110) == [record]
        assert vm.read(record, 2) == [42, voice]
        assert vm.read(record + 0x14, 2) == buffers
        trace.append("handle")
        vm.ret(handle, 1)

    def owner():
        assert [vm.arg(i) for i in range(3)] == [handle, 0, record]
        trace.append("owner")
        vm.ret(pop=3)

    def done():
        assert vm.arg(0) == voice and vm.read(record + 0x1C) == [0]
        trace.append("done")
        vm.ret()

    def free(pop=0):
        trace.append(vm.arg(0))
        vm.ret(pop=pop)

    vm.callbacks.update({
        0x403560: reserve, allocate: acquire, attach: owner, release: lambda: free(1),
        lookup: lambda: vm.ret(record, 2), finish: done, 0x40425D: free,
    })
    for handle in (0, 75):
        trace.clear()
        assert vm.run(0x43EC30, voice) == (0 if handle else 0x80040000)
        expected = [record, *buffers, "handle"]
        if handle:
            for _ in range(2):
                vm.write(vm.stack, vm.stop, handle)
                vm.run_fragment(0x43EDB0, vm.stop)
                assert vm.read(record + 0x1C) == [1]
            expected.extend(["owner", "done", handle])
        assert vm.run(0x43ECB0, voice) == 0
        assert trace == expected + buffers + [record], trace
        assert vm.read(voice + 0x110) == [record]


def event(vm):
    voice, owner = vm.data, vm.data + 512
    vm.write(voice + 0x98, owner)

    def clock():
        vm.cpu.reg_write(UC_X86_REG_EDX, 1)
        vm.ret(0xFFFFFFF0)

    vm.callbacks[0x416BB0] = clock
    for state, delay, remaining, pending, result, staged, deadline in (
        (3, 40, 0, 0, 4, 0, 0),
        (4, 40, 1, 0, 4, 40, 0),
        (3, 0, 1, 0, 1, 0, 0),
        (3, 40, 0, 1, 2, 0, 0x200000018),
        (3, 0xFFFFFFFF, 1, 0, 2, 0, 0x2FFFFFFEF),
    ):
        vm.write(owner + 0x18, 7, state, 0)
        vm.write(owner + 0x11C, delay, 0, 0, pending)
        vm.write(owner + 0x238, remaining)
        assert vm.run(0x4526F0, voice) == 0
        assert vm.read(owner + 0x18, 3) == [5, result, int(bool(deadline))]
        assert vm.read(owner + 0x11C, 3) == [staged, deadline & 0xFFFFFFFF, deadline >> 32]
        assert vm.run(0x4526D0, voice) == 0 and vm.read(owner + 0x1C) == [4]


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    for check in (sample, event):
        check(OriginalX86(image, {}))
        print(check.__name__, "OK")
