"""Exercise particle, sample-event and music lifetimes with synthetic records."""

import hashlib
import sys
from pathlib import Path

from game_exe_x86 import OriginalX86


def particles(vm):
    slot, emitter, active = vm.data, vm.data + 256, vm.data + 320
    vm.write(0x71473C, active, 3)
    vm.write(slot + 0x14, emitter)
    vm.run(0x4AFB80, slot, 0x4B01A0)
    callback = vm.read(slot + 0x84)[0]
    assert callback == 0x4B01A0
    for index in (-1, 0, 1, 2, 3):
        vm.write(slot + 0x3C, index)
        vm.write(emitter, 123)
        vm.cpu.mem_write(active, b"\x01" * 3)
        vm.run(callback, slot)
        assert list(vm.cpu.mem_read(active, 3)) == [int(i != index) for i in range(3)]
        assert vm.read(emitter) == [0 if 0 <= index < 3 else 123]


def sound_events(vm):
    definition, pool, event = vm.data, vm.data + 0x1000, vm.data + 0x2000
    vm.write(0x6D3950, pool)

    def allocate():
        assert vm.arg(0) == pool
        calls.append("alloc")
        vm.ret(next(slots))

    def reclaim():
        calls.append("reclaim")
        vm.ret()

    vm.callbacks.update({0x4BD2E0: allocate, 0x452230: reclaim,
                         0x425770: lambda: vm.ret(), 0x4864A0: lambda: vm.ret(),
                         0x4258E0: lambda: vm.ret()})
    for service, effects, enabled, available in (
        (0, 1, 1, []), (1, 0, 1, []), (1, 1, 0, []),
        (1, 1, 1, [event]), (1, 1, 1, [0, event]), (1, 1, 1, [0, 0]),
    ):
        vm.write(0x6D394C, service)
        vm.write(0x5A6014, effects, 41)
        vm.cpu.mem_write(definition, bytes(0x800))
        vm.write(definition, enabled)
        slots, calls = iter(available), []
        result = vm.run(0x452300, definition)
        assert result == (available[-1] if available else 0)
        assert calls == [[], ["alloc"], ["alloc", "reclaim", "alloc"]][len(available)]
        assert vm.read(0x5A6018) == [41 + bool(result)]
        if result:
            assert vm.read(event + 0x24) == [definition] and vm.read(event + 0x118) == [41]
    vm.write(pool, event, 41)
    vm.run(0x452E80, pool)
    assert vm.read(pool, 2) == [0, 41]


def music(vm):
    def update():
        nonlocal updates
        updates += 1
        assert updates <= 2
        vm.write(slot, 1)
        vm.write(slot + 16, int(updates == 2))
        vm.ret()

    vm.callbacks[0x4312C0] = update
    for selected in (0, 1):
        slot = 0x69B980 + 20 * selected
        for enabled, ready, track, started, expected in (
            (0, 1, 0, 0, 0), (1, 0, 0, 0, 0), (1, 1, 1, 1, 0),
            (1, 1, 0, 1, 2), (1, 1, 1, 0, 2), (1, 1, 0, 0, 2),
        ):
            updates = 0
            vm.write(0x59DBE4, enabled)
            vm.write(0x69BA68, ready)
            vm.write(0x69BA74, selected)
            vm.write(slot, track, 0, 0, 0, started)
            assert vm.run(0x43DC80) == 1 and updates == expected
    previous = []
    vm.write(0x69BA84, 5)
    vm.callbacks[0x43D990] = lambda: (previous.extend(vm.read(0x69BA84)), vm.ret())
    vm.run(0x43DB10)
    assert previous == [5] and vm.read(0x69BA84) == [0]


def check(vm):
    particles(vm)
    sound_events(vm)
    music(vm)
    print("5 particle slots, 6 effect allocations, 1 handle release, 12 music waits, 1 stop")


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    check(OriginalX86(image, {}))
