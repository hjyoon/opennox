"""Check save selection or read local player saves with the original preview."""

import argparse
import hashlib
import io
import json
import struct
from pathlib import Path

from unicorn.x86_const import UC_X86_REG_EBX, UC_X86_REG_EBP
from game_exe_x86 import OriginalX86


class ArchivePreview:
    """Supply read-only CRT file services to the original save preview."""

    def __init__(self, image, blob):
        self.vm = OriginalX86(image, {})
        self.stream = io.BytesIO(blob)
        self.size = len(blob)
        self.opened = False
        self.handle = self.vm.data + 4096

        # GetLocalTime writes a placeholder SYSTEMTIME. The preview overwrites
        # it with the saved value. LeaveCriticalSection has no work in this VM.
        clock = self.vm.data + 8192
        unlock = clock + 64
        self.vm.write(0x58114C, clock)
        self.vm.write(0x58113C, unlock)
        self.vm.cpu.mem_write(clock, bytes.fromhex(
            "8b442404 c700d0070100 c7400406000100 c7400800000000 c7400c00000000 c20400"
        ))
        self.vm.cpu.mem_write(unlock, b"\xc2\x04\x00")
        self.vm.callbacks.update({
            0x416BB0: lambda: self.vm.ret(0),
            0x56586C: self.fopen,
            0x407533: self.fclose,
            0x56587F: self.ftell,
            0x565B3B: self.fseek,
            0x566138: self.fread,
        })

    def fopen(self):
        assert self.vm.cpu.mem_read(self.vm.arg(0), 12) == b"archive.plr\0"
        assert not self.opened
        self.opened = True
        self.stream.seek(0)
        self.vm.ret(self.handle)

    def fclose(self):
        assert self.opened and self.vm.arg(0) == self.handle
        self.opened = False
        self.vm.ret(0)

    def ftell(self):
        assert self.opened and self.vm.arg(0) == self.handle
        self.vm.ret(self.stream.tell())

    def fseek(self):
        assert self.opened and self.vm.arg(0) == self.handle
        offset = struct.unpack("<i", struct.pack("<I", self.vm.arg(1)))[0]
        try:
            self.stream.seek(offset, self.vm.arg(2))
        except ValueError:
            self.vm.ret(-1)
        else:
            self.vm.ret(0)

    def fread(self):
        target, size, count, handle = (self.vm.arg(i) for i in range(4))
        assert self.opened and handle == self.handle
        data = self.stream.read(min(size * count, self.size))
        if data:
            self.vm.cpu.mem_write(target, data)
        self.vm.ret(len(data) // size if size else 0)

    def read(self, slot):
        name_address, output = self.vm.data, self.vm.data + 128
        self.vm.cpu.mem_write(name_address, b"archive.plr\0")
        assert self.vm.run(0x41A000, name_address, output, instruction_limit=3_000_000) == 1
        assert not self.opened
        record = bytes(self.vm.cpu.mem_read(output, 0x4FE))
        timestamp = struct.unpack_from("<8H", record, 0x4A4)
        name = record[0x4C8:0x4FA].decode("utf-16-le").split("\0", 1)[0]
        return {
            "Slot": slot,
            "Flags": struct.unpack_from("<I", record)[0],
            "Map": record[0x484:0x4A4].split(b"\0", 1)[0].decode("ascii"),
            "PlayerClass": record[0x4FA],
            "PlayerLevel": record[0x4FC],
            "Stage": record[0x4FD],
            "Year": timestamp[0],
            "Month": timestamp[1],
            "Day": timestamp[3],
            "Hour": timestamp[4],
            "Minute": timestamp[5],
            "NameHash": hashlib.sha256(name.encode()).hexdigest(),
        }


def check(vm):
    path, out = vm.data, vm.data + 1024

    def string(ptr):
        return bytes(vm.cpu.mem_read(ptr, 128)).split(b"\0")[0]

    def word(value):
        vm.write(vm.arg(0), value)
        vm.ret(4)

    def transfer():
        events.append("transfer")
        vm.write(0x85DEE0, 4)
        vm.ret(1)

    def event(kind, result=0):
        events.append(kind)
        vm.ret(result)

    vm.cpu.mem_write(path, b"test.plr\0")
    vm.callbacks.update({
        0x426910: lambda: vm.ret(1), 0x4269F0: lambda: event("close"),
        0x426AC0: lambda: word(next(headers)), 0x426C20: lambda: word(49),
        0x426AA0: lambda: event(("skip", vm.arg(0))), 0x41C3B0: transfer,
    })
    row = vm.read(0x594A8C, 3)
    assert row[0] and row[1:] == [1, 0x41C3B0]
    for present in (True, False):
        events = []
        vm.write(0x594A8C, row[0] if present else 0)
        vm.write(0x85DEE0, 2)
        headers = iter([1, 99, 0])
        assert vm.run(0x41A000, path, out) == 1
        assert events == (["transfer"] if present else []) + [("skip", 49), "close"], events
        assert vm.read(out)[0] == (4 if present else 2) and vm.read(0x85DEE0)[0] == 2
        assert string(out + 4) == b"test.plr"
    vm.write(0x594A8C, row[0])
    print("2 preview traces, callback row present and missing")

    def directory(first):
        item = next(entries, None)
        if not item:
            vm.ret(0xFFFFFFFF if first else 0, pop=2)
            return
        vm.write(vm.arg(1), 16 if item == b"folder.plr" else 0)
        vm.cpu.mem_write(vm.arg(1) + 44, item + b"\0")
        vm.ret(7 if first else 1, pop=2)

    def preview():
        name = string(vm.arg(0)).split(b"\\")[-1]
        events.append(name)
        if name in modes:
            vm.write(vm.arg(1), modes[name])
        vm.ret(int(name in modes))

    def cat():
        assert string(vm.arg(1)) == b"%s%s"
        vm.cpu.mem_write(vm.arg(0), string(vm.arg(2)) + string(vm.arg(3)) + b"\0")
        vm.ret()

    vm.cpu.mem_write(path, b"C:\\Nox\0")
    vm.callbacks.update({0x409E10: lambda: vm.ret(path), 0x565C27: cat, 0x41A000: preview})
    for offset, (slot, func) in enumerate((
        (0x581168, lambda: vm.ret(1, pop=2)), (0x58119C, lambda: vm.ret(1, pop=1)),
        (0x581240, lambda: directory(True)), (0x581180, lambda: directory(False)),
        (0x58117C, lambda: vm.ret(1, pop=1)),
    )):
        target = vm.data + 256 + offset * 4
        vm.write(slot, target)
        vm.callbacks[target] = func
    modes = {b"online.PLr": 2, b"quest.plr": 4, b"both.PLR": 6}
    for fn, mask in ((0x4DC630, 2), (0x4DC7D0, 4)):
        for names in ([], list(modes), [b"both.PLR", b"broken.plr"],
                      [b"online.PLr", b"broken.plr", b"quest.plr", b"broken.plr"]):
            entries = iter([b"folder.plr"] + names)
            events = []
            current = count = 0
            for name in names:
                current = modes.get(name, current)
                count += int(bool(current & mask))
            assert vm.run(fn) == count and events == names, events
    print("8 file scans with mixed modes and failed previews")

    def field(flag, value):
        assert [vm.arg(i) for i in range(4)] == [0x800, flag, out + 0x4A4, 0]
        assert vm.arg(5) == 256
        vm.cpu.mem_write(vm.arg(4), value + b"\0")
        events.append(flag)
        vm.ret(len(value) + 1, pop=6)

    def combine():
        assert bytes(vm.cpu.mem_read(vm.arg(1), 16)).decode("utf-16-le") == "%S, %S \0"
        assert string(vm.arg(2)) == b"3/8/26" and string(vm.arg(3)) == clock
        vm.ret()

    vm.write(0x581194, vm.data + 804)
    vm.callbacks[vm.data + 800] = lambda: field(1, b"3/8/26")
    vm.callbacks[vm.data + 804] = lambda: field(14, clock)
    vm.callbacks[0x40202F] = combine
    for hour, minute in ((0, 0), (2, 45), (12, 1), (23, 59)):
        events = []
        clock = f"{hour:02}:{minute:02}".encode()
        vm.cpu.mem_write(out + 0x4A4, struct.pack("<8H", 2026, 3, 0, 8, hour, minute, 53, 729))
        vm.cpu.reg_write(UC_X86_REG_EBP, vm.data + 800)
        vm.cpu.reg_write(UC_X86_REG_EBX, out)
        vm.run_fragment(0x46D413, 0x46D46E)
        assert events == [1, 14]
    print("4 date and time API traces")

    def selection():
        assert vm.arg(0) == 0x6D858C + index * 1278
        vm.cpu.mem_write(vm.arg(1), slot + b"\0")
        event("name")

    def load():
        assert string(vm.arg(0)) == slot
        event("load", success)

    vm.write(0x6DCB84, out)
    vm.write(out + 32, out + 80)
    vm.callbacks.update({
        0x4DC970: selection, 0x4DB790: load, 0x40F1D0: lambda: event(string(vm.arg(0)), 1),
        0x449A10: lambda: event(("dialog", vm.arg(3))), 0x450560: lambda: event("briefing", briefing),
        0x4505B0: lambda: event("fade"), 0x44A400: lambda: event("dismiss"),
        0x46D6F0: lambda: event("hide"),
    })
    for index in range(14):
        vm.write(out + 80 + 48, index)
        slot = b"SAVE%04d" % index if index else b"AUTOSAVE"
        address = 0x6D858C + index * 1278
        vm.cpu.mem_write(address, b"\0")
        events = []
        vm.run(0x46CBD0)
        assert not events
        vm.cpu.mem_write(address, b"Save\\" + slot + b"\\Player.plr\0")
        for success in (0, 1):
            for briefing in (0, 1):
                events = []
                vm.run(0x46CBD0)
                wanted = ["name", "load"]
                if not success:
                    wanted += [b"SaveErrorTitle", b"SaveErrorTitle", ("dialog", 0x21)]
                wanted += ["briefing"] + (["fade"] if briefing else []) + ["dismiss", "hide"]
                assert events == wanted, events
    print("70 confirmed selections across all 14 campaign rows")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("game_exe", type=Path)
    parser.add_argument("--archives", nargs="+", type=Path, help="read local Player.plr files")
    options = parser.parse_args()
    image = options.game_exe.read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    if options.archives is None:
        check(OriginalX86(image, {}))
        return
    for path in options.archives:
        archive = ArchivePreview(image, path.read_bytes())
        print(json.dumps(archive.read(path.parent.name)))


if __name__ == "__main__":
    main()
