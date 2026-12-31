"""Check VQA cache, audio ring, and completion transitions against GAME.EXE."""

import hashlib
import sys
from pathlib import Path

from game_exe_x86 import OriginalX86


def check_cache(vm):
    movie, index, stream = vm.data, vm.data + 0x1000, vm.data + 0x2000
    seen = []

    def read_frame():
        seen.append(vm.read(movie + 0x40)[0])
        vm.ret(result)

    vm.callbacks[0x55D8C0] = vm.ret
    vm.callbacks[0x55CDB0] = read_frame
    vm.write(movie + 0x10, 3)
    vm.write(movie + 0x40, stream)
    vm.write(movie + 0x84, 0x20)
    vm.write(movie + 0x154, 4)
    vm.write(movie + 0x180, 1)
    vm.write(movie + 0x764, index)
    vm.write(index, 4, 12, 24)
    for size, result, reader in ((32, 0, 0x562A90), (32, -4, 0x562A90), (8, 0, stream)):
        vm.write(movie + 0x6FC, 8, size, 0, 0, 1)
        assert vm.run(0x55CB20, movie, 0) == result & 0xFFFFFFFF
        assert seen.pop() == reader and vm.read(movie + 0x40) == [stream]
        if reader != stream:
            assert vm.read(movie + 0x704) == [16]


def check_ring(vm):
    movie = vm.data
    pcm, ready, repeats, silence, output = [movie + n * 0x1000 for n in range(1, 6)]
    buffers = []

    def submit():
        assert vm.arg(0) == movie and vm.arg(3) == 16
        if vm.arg(1) == 2:
            assert vm.read(vm.arg(2) + 8, 2) == [0x561760, 0x5618B0]
        else:
            assert vm.arg(1) == 5
            buffers.append(vm.arg(2))
        vm.ret()

    vm.callbacks[output] = submit
    vm.write(movie + 0x58, output)
    vm.write(movie + 0x98, 32, 16)
    vm.write(movie + 0x78C, pcm, 0, ready, repeats, 2)
    vm.write(movie + 0x7B8, silence)
    vm.write(ready, 1)
    vm.run(0x561430, movie)
    for address in (pcm, silence):
        assert vm.run(0x561760, movie) == 16
        assert buffers.pop() == address
    assert vm.read(repeats) == [1]
    assert vm.run(0x5618B0, movie, pcm + 16) == 0xFFFFFFED
    for address, occupied in ((pcm, 1), (silence, 0)):
        assert vm.run(0x5618B0, movie, address) == 0xFFFFFFFF
        assert vm.read(repeats) == [0] and vm.read(ready) == [occupied]
    assert vm.run(0x5618B0, movie, silence) == 0xFFFFFFEC


def check_completion(vm):
    trace = []

    def record(step):
        assert vm.read(0x83A1A4)[0] & 0xFF == 1
        assert vm.read(0x714A54) == [0] and vm.read(0x714A4C) == [0]
        trace.append(step)
        vm.ret()

    vm.callbacks[0x440900] = lambda: record("clear")
    vm.callbacks[vm.data] = lambda: record("callback")
    for active, callback in ((0, vm.data), (1, 0), (1, vm.data)):
        trace.clear()
        vm.write(0x83A1A4, 0)
        vm.write(0x714A48, callback, 3, 0, active)
        vm.run(0x4B05D0)
        vm.run(0x4B05D0)
        assert vm.read(0x83A1A4) == [active]
        assert vm.read(0x714A4C) == [0 if active else 3]
        assert trace == (["clear", "callback"] if active and callback else [])


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    for check in (check_cache, check_ring, check_completion):
        check(OriginalX86(image, {}))
        print(check.__name__, "OK")
