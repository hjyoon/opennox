"""Print the reference for src/client/input/testdata/window_focus_original.json.

Run with the verified GAME.EXE as argv[1]. The focus handlers and keyboard
poll run in x86. The platform calls and the mouse reset are stubbed.
"""

import hashlib
import json
import sys
from itertools import product
from pathlib import Path

from unicorn.x86_const import UC_X86_REG_EIP, UC_X86_REG_ESP
from game_exe_x86 import OriginalX86

SHA256 = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"


def record(image):
    vm = OriginalX86(image, {})
    gain, loss, mouse, keys = (vm.data + n * 0x100 for n in range(4))
    events, calls = [], []

    # Give the two DirectInput objects a single implemented method each.
    vm.write(0x6F7A34, mouse, keys)
    vm.write(mouse, mouse + 4)
    vm.write(mouse + 4 + 0x20, 0x401070)
    vm.write(keys, keys + 4)
    vm.write(keys + 4 + 0x28, 0x401090)
    vm.write(0x5812D8, 0x4010A0)
    vm.write(0x68C73C, gain, loss, 1, 2)
    vm.write(gain, 0x47D8A0, 0)
    vm.write(loss, 0x430140, 0)
    vm.write(loss + 20, 0x47D890, 0)
    vm.write(0x69D774, 0)

    def unacquire():
        assert vm.arg(0) == mouse
        calls.append("unacquire")
        vm.ret(0, 1)

    def show_window():
        assert vm.arg(0) == 1234 and vm.arg(1) == 3
        calls.append("maximize")
        vm.ret(1, 2)

    def get_device_data():
        assert vm.arg(0) == keys and vm.arg(1) == 16
        vm.write(vm.arg(3), len(events))
        if events:
            vm.write(vm.arg(2), events.pop(), 0x80, 0, 1)
        vm.ret(0, 5)

    # The keyboard's reset is real. Only the mouse reset at 004302A0
    # is omitted so the test does not require a live mouse device.
    vm.callbacks.update({
        0x401070: unacquire, 0x401090: get_device_data, 0x4010A0: show_window,
        0x401FD0: lambda: vm.ret(1234), 0x4302A0: lambda: vm.ret(),
    })

    def poll(code, tick):
        vm.write(0x699148, tick)
        events.append(code)
        vm.run(0x430710)
        assert not events
        rows = []
        for i in range(256):
            event = list(vm.cpu.mem_read(0x6948B0 + 8 * i, 3))
            if not event[0]:
                break
            rows.append(event)

        def state(scan):
            return vm.read(0x6950B1 + 8 * scan)[0] & 0xFFFF

        return dict(FocusLost=bool(vm.read(0x68C74C)[0]), Events=rows, A=state(0x1E), B=state(0x30))

    for initial in (0, 1):
        for seq in product(range(3), repeat=3):
            vm.write(0x68C74C, initial)
            vm.run(0x430140)
            poll(0x1E, 121)
            steps = []
            for i, activation in enumerate(seq, 1):
                calls.clear()
                was_lost = bool(vm.read(0x68C74C)[0])
                # Stop at the forwarding call to the default window procedure.
                vm.write(vm.stack + 0x1C, activation)
                vm.cpu.reg_write(UC_X86_REG_ESP, vm.stack)
                end = 0x4450E0 if activation else 0x445104
                vm.cpu.emu_start(0x445098, end, count=6000)
                assert vm.cpu.reg_read(UC_X86_REG_EIP) == end
                expected = ["unacquire"] if not activation else ["maximize"]
                assert calls == (expected if was_lost != (activation == 0) else [])
                steps.append(poll(0x30, 121 + 15 * i))
            name = ("unfocused" if initial else "focused") + "-" + "".join(map(str, seq))
            yield dict(Name=name, InitialLost=bool(initial), Activation=seq, Steps=steps)


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != SHA256:
        raise ValueError("unexpected GAME.EXE")
    rows = [json.dumps(case, separators=(",", ":")) for case in record(image)]
    print("[\n" + ",\n".join(rows) + "\n]")
