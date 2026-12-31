"""Check when GAME.EXE paints the poison tube in relation to the meter fill."""

import hashlib
import sys
from pathlib import Path

from game_exe_x86 import OriginalX86


def check(vm):
    window, root, sprite = (vm.data + offset for offset in (0x1000, 0x2000, 0x3000))
    root_pos = (933, 567)
    events = []

    def position():
        assert vm.arg(0) in (root, window)
        x, y = root_pos if vm.arg(0) == root else meter_pos
        vm.write(vm.arg(1), x)
        vm.write(vm.arg(2), y)
        vm.ret()

    def record(label, argc):
        events.append((label, *(vm.arg(i) for i in range(argc))))
        vm.ret()

    vm.write(0x6DE878, root)
    vm.write(0x6DEED0, sprite)
    vm.write(0x973F40, 0)
    vm.write(0x59ABCC, 0)  # bubbles disabled
    vm.write(0x6DFFD4, 0, 0)
    vm.callbacks[0x46AA60] = position
    vm.callbacks[0x47D2C0] = lambda: record("image", 3)
    vm.callbacks[0x49CF10] = lambda: record("empty", 4)
    vm.callbacks[0x49CE30] = lambda: record("fill", 4)
    for addr in (0x434460, 0x434560, 0x49F500, 0x49F570, 0x49E4B0,
                 0x46AE60, 0x472080):
        vm.callbacks[addr] = vm.ret

    for index in (0, 1):
        meter_pos = (967 + 26 * index, 601)
        left, top = meter_pos[0] + 5, meter_pos[1]
        vm.write(window + 0x20, index)
        for poison in (0, 1):
            vm.write(0x6DFFDC, poison)
            for value, maximum in ((0, 0), (37, 75), (75, 75)):
                vm.write(0x6DF340 + 20 * index + 4, value, maximum, 0x1E0)
                assert vm.run(0x471D10, window, 0) == 1
                height = (125 * value // maximum) if maximum else 0
                expected = [("image", sprite, *root_pos)] if index == 0 and poison else []
                expected.append(("empty", left, top, 15, 125 - height))
                if maximum:
                    expected.append(("fill", left, top + 125 - height, 15, height))
                assert events == expected, (index, poison, value, maximum, events, expected)
                events.clear()
    print("GAME.EXE: 12 tube cases, poison image drawn at the HUD root before the 15-pixel health fill.")


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    check(OriginalX86(image, {}))
