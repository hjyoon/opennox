"""Trace original console tokenization, text output, shortcuts and server polling."""

import hashlib
import sys
from pathlib import Path

from game_exe_x86 import OriginalX86


def check(vm):
    args, text, scratch = vm.data, vm.data + 128, vm.data + 1024
    events = []

    def wide(ptr):
        raw = bytes(vm.cpu.mem_read(ptr, 256))
        return raw.decode("utf-16le").split("\0", 1)[0]

    def put(ptr, value):
        vm.cpu.mem_write(ptr, (value + "\0").encode("utf-16le"))

    def event(*values):
        events.append(values)
        vm.ret(1)

    def dispatch():
        count = vm.arg(1) & 0xFF
        event(vm.arg(4), [wide(p) for p in vm.read(vm.arg(2), count)])

    vm.callbacks[0x4027FC] = lambda: vm.ret(scratch)  # CRT tokenizer thread state
    vm.callbacks[0x443E40] = vm.ret  # no localized alias
    vm.callbacks[0x443A20] = dispatch
    vm.write(0x69D724, 0)
    for host in (0, 1):
        vm.write(0x5D53A4, host)
        for mode in (0, 1, 4):
            put(text, 'bind F2 "show info"')
            assert vm.run(0x443C80, text, mode) == 1
            assert events.pop() == (mode, ["bind", "F2", "show info"])
            assert vm.read(0x69D718, 2) == [host, 1 - host]
    print("6 quoted commands: host/client flags and execution mode")

    vm.write(args, 0, text, text + 32)
    put(text, "F2")
    put(text + 32, "show info")
    vm.callbacks[0x440AC0] = lambda: vm.ret(2)
    assert vm.run(0x440A50, 1, 3, args) == 1
    assert wide(0x59E134 + 2 * 76) == "show info"
    assert vm.run(0x440A50, 1, 4, args) == 0
    print("bind: one quoted command")

    vm.callbacks[0x40F1D0] = lambda: vm.ret(scratch)
    vm.callbacks[0x450B90] = lambda: event(vm.arg(0), vm.arg(1))
    for ptr in (0, text, text + 32):
        put(text, "")
        vm.run(0x450C30, 6, ptr)
        assert events.pop() == (6, ptr or scratch)
    vm.callbacks[0x450B70] = lambda: event("clear")
    for count in (1, 2, 5):
        assert vm.run(0x4435C0, 1, count, args) == 1
        assert events.pop() == ("clear",)
    print("text: null, empty, present and 3 clear calls")

    vm.callbacks[0x434B00] = lambda: vm.ret(50)
    vm.callbacks[0x434B30] = lambda: event("set", vm.arg(0))
    vm.callbacks[0x434B60] = lambda: event("apply")
    vm.callbacks[0x56782E] = lambda: vm.ret(int(wide(vm.arg(0))) & 0xFFFFFFFF)
    assert vm.run(0x4422D0, 1, 1, args) == 1 and not events
    for value, expected in (("-2", 52), ("+2", 52), ("20", 20)):
        put(text, value)
        assert vm.run(0x4422D0, 1, 2, args) == 1
        assert events == [("set", expected), ("apply",)]
        events.clear()
    print("gamma: current 50, -2 and +2 both set 52")

    vm.callbacks[0x450C00] = vm.ret
    vm.callbacks[0x4438A0] = lambda: event(wide(vm.arg(0)))
    for path in ("practice", "practice.txt", "dir.v1/practice", "name.RUL", "file."):
        put(text, path)
        assert vm.run(0x443810, 1, 2, args) == 1
        assert events.pop() == (path if "." in path else path + ".rul",)
    print("execrul: 5 paths")

    vm.callbacks[0x578FF0] = lambda: event("accept")
    vm.callbacks[0x579190] = lambda: event("sessions")
    for active in (0, 1):
        for count in (0, 1, 0xFFFF):
            for ready in (0, 1):
                vm.write(0x83C7F4, active)
                vm.write(0x83C7EE, count)
                vm.write(0x84EA04, ready)
                vm.run(0x578FC0)
                expected = [("accept",)] if active else []
                if active and count == 1 and ready:
                    expected.append(("sessions",))
                assert events == expected
                events.clear()
    print("telnet: 12 tick states")


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    check(OriginalX86(image, {}))
