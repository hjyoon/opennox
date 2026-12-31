"""Produce private JSON inputs for the four NOX_ORIGINAL_ENTRY_* GUI comparisons."""

import hashlib
import itertools
import json
import sys
from pathlib import Path

from game_exe_x86 import OriginalX86


def string(vm, address):
    text = bytes(vm.cpu.mem_read(address, 512))
    return text.decode("utf-16-le").split("\0")[0]


def seed(vm, language, capacity, committed="", preedit="", pending=0):
    win, data = vm.data, vm.data + 0x800
    vm.write(0x58D5C0, language)
    vm.write(0x6F7B18, vm.data + 0x2000, win)
    vm.write(win + 0x20, data)
    vm.cpu.mem_write(data, bytes(0x420))
    vm.cpu.mem_write(data, committed.encode("utf-16-le"))
    vm.cpu.mem_write(data + 0x200, preedit.encode("utf-16-le"))
    vm.write(data + 0x410, capacity, pending, 0, len(committed) | len(preedit) << 16)
    return win, data


def characters(vm):
    for lang, ch, cap, text, preedit, pending in itertools.product(
        (6, 8), (7, 8, 9, 10, 11, 12, 13, 65, 0xD55C, 0x4E2D),
        (0, 1, 2, 64), ("", "N"), ("", "한"), (0, 1),
    ):
        _, data = seed(vm, lang, cap, text, preedit, pending)
        vm.run(0x488BD0, ch)
        yield dict(Name=f"{lang}-{ch}-{cap}-{text}-{preedit}-{pending}", Language=lang,
                   Char=ch, Capacity=cap, Text=text, Preedit=preedit, Pending=pending,
                   Result=string(vm, data), ResultPreedit=string(vm, data + 0x200),
                   ResultLengths=vm.read(data + 0x41C)[0], ResultPending=vm.read(data + 0x414)[0])


def deletions(vm):
    for lang, key, pressed, text, preedit in itertools.product(
        (0, 6, 8), (14, 211), (False, True), ("", "A", "Nox", "한글"), ("", "하"),
    ):
        win, data = seed(vm, lang, 64, text, preedit)
        result = vm.run(0x487D70, win, 21, key, 2 if pressed else 1)
        yield dict(Name=f"{lang}-{key}-{pressed}-{text}-{preedit}", Language=lang,
                   Key=key, Pressed=pressed, Text=text, Preedit=preedit,
                   Handled=bool(result), Result=string(vm, data))


def filters(vm):
    # Run the original language table initializer and direct keyboard lookup.
    for lang in range(10):
        vm.write(0x58D5C0, lang)
        vm.run(0x47DBD0)
        for mode in ((0, 1, 2) if lang in (1, 2, 3, 5) else (0, 1)):
            vm.write(0x6F7A40, 0, int(mode == 1), int(mode == 2))
            scans = [*range(2, 14), *range(16, 28), *range(30, 42), *range(43, 54), 57, 86]
            for key in scans:
                ch = vm.run(0x47F950, key) & 0xFFFF
                # Non-ANSI codes use the installed Windows locale service.
                # Keep this probe on the classification table inside the PE.
                if ch >= 256:
                    continue
                for digits, alpha in ((1, 0), (0, 1), (1, 1)):
                    win, data = seed(vm, lang, 64)
                    vm.write(data + 0x404, digits, alpha)
                    result = vm.run(0x487D70, win, 21, key, 2)
                    yield dict(Language=lang, Mode=mode, Scan=key, Char=ch, Digits=digits,
                               Alpha=alpha, Handled=bool(result), Result=string(vm, data))


def states(vm):
    win, draw, parent = vm.data, vm.data + 0x400, vm.data + 0x2800
    data = vm.data + 0x1000

    def notify():
        assert (vm.arg(0), vm.arg(1)) == (parent, 0x4003)
        events.append(dict(Focus=vm.arg(2), ID=vm.arg(3), Flags=vm.read(win + 0x24)[0],
                           Length=vm.read(data + 0x41C)[0], Preedit=string(vm, data + 0x200)))
        vm.ret()

    vm.callbacks.update({
        0x46C3E0: lambda: vm.ret(win), 0x46B430: lambda: vm.ret(1),
        0x403560: lambda: vm.ret(data), 0x46B490: notify,
        0x5700F6: lambda: vm.ret(), 0x5700CA: lambda: vm.ret(pop=1),
        0x401FD0: lambda: vm.ret(1),
    })
    for capacity, pending, flags, order in itertools.product(
        (0, 1, 64, 255, 256, 257, 0x7FFF, 0x8000, 0xFFFF),
        (0, 5), (0, 0xABCD0007), ([0, 1], [1, 0, 1]),
    ):
        events = []
        _, opts = seed(vm, 0, capacity, "Prior", "한글", pending)
        vm.write(draw, flags, 0, 0x80, 0, parent)
        assert vm.run(0x488500, parent, 1, 2, 3, 100, 18, draw, opts) == win
        assert vm.run(0x488710, win, 0x401D, 0, 0) == data
        initial = dict(Capacity=vm.read(data + 0x410)[0] & 0xFFFF,
                       Pending=vm.read(data + 0x414)[0], Length=vm.read(data + 0x41C)[0],
                       Value=string(vm, data), Preedit=string(vm, data + 0x200),
                       Flags=vm.read(win + 0x24)[0])
        vm.write(win, 3748)
        vm.cpu.mem_write(data, "Nox\0".encode("utf-16-le"))
        vm.cpu.mem_write(data + 0x200, "한글\0".encode("utf-16-le"))
        vm.write(data + 0x41C, 2 << 16 | 3)
        for focus in order:
            assert vm.run(0x488710, win, 23, focus, 0) == 1
        yield dict(Name=f"{capacity}-{pending}-{flags}-{order[0]}", Capacity=capacity,
                   Pending=pending, Flags=flags, FocusOrder=order, Initial=initial, Notifications=events)


def mouse(vm):
    win, _ = seed(vm, 0, 64)
    parent = vm.data + 0x2800
    vm.write(win + 0x34, parent)
    calls = []

    def notify():
        assert (vm.arg(0), vm.arg(2), vm.arg(3)) == (parent, win, 0)
        calls.append((vm.arg(1), vm.read(win + 0x24)[0]))
        vm.ret()

    def focus():
        assert vm.arg(0) == win
        calls.append(("focus", vm.read(win + 0x24)[0]))
        vm.ret(1)

    vm.callbacks.update({0x46B490: notify, 0x46B500: focus})
    count = 0
    for track, flags, event in itertools.product((False, True), (0, 2, 0xA5), (5, 7, 8, 17, 18)):
        vm.write(win + 0x24, flags)
        vm.write(win + 0x2C, 0x80 | (0x100 if track else 0))
        calls.clear()
        result = vm.run(0x487D70, win, event, 0, 0)
        expected = []
        if event == 7:
            flags |= 2
            expected.append(("focus", flags))
        elif track and event == 17:
            flags |= 2
            expected.extend([(0x4005, flags), ("focus", flags)])
        elif track and event == 18:
            flags &= ~2
            expected.append((0x4006, flags))
        elif track and event == 8:
            expected.append((0x4000, flags))
        assert (result, calls, vm.read(win + 0x24)[0]) == (int(event != 5), expected, flags)
        count += 1
    print("mouse", count)


def check(vm, out):
    # Supply an empty IME preedit after character commit. The CRT copy,
    # class tests, field length updates and focus handlers run in the PE.
    vm.callbacks[0x57011C] = lambda: vm.ret(vm.data + 0x3000)
    vm.callbacks[0x570392] = lambda: vm.ret()
    vm.callbacks[0x5702B4] = lambda: vm.ret()
    vm.callbacks[0x46AC00] = lambda: vm.ret(1)
    for name, make in (("char", characters), ("delete", deletions),
                       ("state", states), ("filter", filters)):
        cases = list(make(vm))
        with (out / f"{name}.json").open("x") as file:
            json.dump(cases, file)
        print(name, len(cases))
    mouse(vm)


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    directory = Path(sys.argv[2])
    directory.mkdir()
    check(OriginalX86(image, {}), directory)
