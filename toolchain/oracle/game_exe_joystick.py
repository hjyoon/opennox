"""Run the GAME.EXE startup joystick probes and standalone reader with WinMM stubs."""

import hashlib
import sys
from itertools import product
from pathlib import Path

from unicorn.x86_const import UC_X86_REG_EAX

from game_exe_x86 import OriginalX86

SHA256 = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
UNPLUGGED = 167


def verify(image):
    vm = OriginalX86(image, {})
    vm.write(0x581318, 0x401070, 0x401090, 0x4010A0)
    calls = []

    def num_devices():
        calls.append("count")
        vm.ret(count)

    def position():
        device, dest = vm.arg(0), vm.arg(1)
        assert vm.read(dest, 2) == [52, flags]
        calls.append(("position", device))
        vm.write(dest + 8, 250, 750)
        vm.write(dest + 32, 1 << device)
        vm.ret(status, 2)

    def capabilities():
        device, dest = vm.arg(0), vm.arg(1)
        assert vm.arg(2) == 404
        calls.append(("caps", device))
        vm.write(dest + 36, 0, 1000, 0, 1000)
        vm.write(dest + 60, 7 + device)
        vm.ret(0, 3)

    vm.callbacks.update({
        0x401070: num_devices,
        0x401090: position,
        0x4010A0: capabilities,
        0x42EBB0: lambda: vm.ret(0),  # focus callback registration
    })
    flags = 0xFF
    for count, status in ((0, 0), (2, UNPLUGGED), (2, 0)):
        calls.clear()
        vm.write(vm.stack + 0x10, 1234)
        vm.run_fragment(0x4301D6, 0x430209)
        assert vm.cpu.reg_read(UC_X86_REG_EAX) == 1
        expected = []
        for device in range(2):
            expected.append("count")
            if count:
                expected.append(("position", device))
                if not status:
                    expected.append(("caps", device))
        assert calls == expected
        # Both calls reuse one local. Its last value is discarded on return.
        assert vm.read(vm.stack + 0x10) == ([8] if count and not status else [1234])

    # Invoke the standalone reader directly. Startup never calls this routine.
    flags = 0x83
    for device, status in product(range(2), (0, UNPLUGGED)):
        calls.clear()
        vm.run(0x47D7A0, vm.data, device)
        assert calls == [("position", device)]
        expected = [0, 0, 0] if status else [(-50) & 0xFFFFFFFF, 50, 1 << device]
        assert vm.read(vm.data, 3) == expected


if __name__ == "__main__":
    data = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(data).hexdigest() != SHA256:
        raise ValueError("unexpected GAME.EXE")
    verify(data)
    print("3 joystick startup paths and 4 standalone reads checked")
