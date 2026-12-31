"""Trace console log replacement, name truncation and match settings in GAME.EXE."""

import hashlib
import sys
from pathlib import Path

from game_exe_x86 import OriginalX86


def check(vm):
    args, token = vm.data, vm.data + 64
    vm.write(args, 0, 0, token)
    events = []

    def event(*values):
        events.append(values)
        vm.ret()

    def open_file():
        assert vm.arg(0) == 0x611EFC and vm.read(0x611EFC) == [0]
        assert vm.read(0x85B7A0)[0] & 0x800000
        event("open", bytes(vm.cpu.mem_read(vm.arg(2), 4)).split(b"\0")[0])

    vm.callbacks[0x565C27] = vm.ret  # filename formatting
    vm.callbacks[0x413AD0] = lambda: event("close", vm.arg(0))
    vm.callbacks[0x413B20] = open_file  # fail without setting a new stream
    vm.write(0x85B7A0, 0)
    vm.write(0x611EFC, 77)
    assert vm.run(0x441870, 2, 3, args) == 1
    assert vm.read(0x611EFC) == [0] and vm.read(0x85B7A0) == [0x800000]
    assert events == [("close", 77), ("open", b"w+b")]
    print("log: close, then w+b, failed replacement")
    events.clear()

    for name in ("abcdefghijklmno", "abcdefghijklmnoX", "한글 서버", "abcdefghijklm한"):
        raw = name.encode("utf-8")
        vm.cpu.mem_write(token, raw + b"\0")
        vm.run(0x40A440, token)
        saved = bytes(vm.cpu.mem_read(0x5D4AC0, 16)).split(b"\0")[0]
        assert saved == raw[:15], saved
    print("name: 4 byte limits")

    vm.callbacks[0x40F1D0] = vm.ret  # localized format
    vm.callbacks[0x455800] = lambda: event("access")
    vm.callbacks[0x440A20] = lambda: event("center", vm.arg(1))
    vm.write(0x5D531C, 16)
    for parsed, limit, changed in ((30, 30, True), (30, 30, False), (-5, 0, True), (1234, 999, True)):
        vm.callbacks[0x56782E] = lambda: vm.ret(parsed & 0xFFFFFFFF)
        assert vm.run(0x443380, 2, 3, args) == 1
        assert vm.read(0x5D531C) == [limit]
        assert events == ([("access",), ("center", limit)] if changed else [])
        events.clear()
    print("players: change, repeat, lower and upper bounds")

    vm.callbacks[0x450C00] = lambda: event("console", vm.arg(0))
    vm.callbacks[0x4AD840] = lambda: event("options")
    vm.write(0x59E104, 1, 0)
    for mode in (1, 0, 2):
        vm.callbacks[0x5684F0] = lambda: vm.ret(int(vm.arg(1) != mode))
        assert vm.run(0x4424F0, 2, 3, args) == int(mode < 2)
        assert vm.read(0x74E658) == [int(mode == 1)]
        assert events == ([("console", 6), ("options",)] if mode < 2 else [])
        events.clear()
    print("cycle: on, off, unknown")

    vm.callbacks[0x4185B0] = lambda: event("create")
    vm.callbacks[0x4181F0] = lambda: event("assign", vm.arg(0))
    vm.callbacks[0x419030] = lambda: event("remove", vm.arg(0))
    for chat in (0, 0x80):
        vm.write(0x5D53A4, chat)
        for count in range(4):
            vm.write(0x654D5C, count)
            for text in (None, "1", "1extra", "0", "bad", ""):
                vm.cpu.mem_write(token, ((text or "") + "\0").encode("utf-16le"))
                valid = bool(chat) and text is not None
                assert vm.run(0x440CC0, 2, 2 if text is None else 3, args) == int(valid)
                expected = []
                if valid:
                    if not text.startswith("1"):
                        expected = [("remove", 1)]
                    elif count != 2:
                        expected = [("create",), ("assign", 0)]
                assert events == expected, (text, count, events)
                events.clear()
    print("team: 48 command dispatches")

    overlay = 0x69A914
    vm.callbacks[0x452D80] = lambda: event("sound", vm.arg(0), vm.arg(1), vm.read(overlay)[0])
    for before in (0, 1, 0xFFFFFFFF):
        vm.write(overlay, before)
        assert vm.run(0x4414E0, 2, 2, args) == 1
        assert events == [("sound", 921, 100, before)]
        assert vm.read(overlay) == [(1 - before) & 0xFFFFFFFF]
        events.clear()
    print("show info: command sound precedes all three overlay toggles")


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    check(OriginalX86(image, {}))
