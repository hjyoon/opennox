"""Exercise Westwood chat, directory and ladder callbacks without contacting a service."""

import hashlib
import sys
from pathlib import Path

from unicorn.x86_const import UC_X86_REG_EAX, UC_X86_REG_EIP, UC_X86_REG_ESP

from game_exe_x86 import OriginalX86

SHA256 = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"


def call(vm, entry, *args, pop=0):
    vm.write(vm.stack, vm.stop, *args)
    vm.cpu.reg_write(UC_X86_REG_ESP, vm.stack)
    vm.cpu.emu_start(entry, vm.stop, count=500000)
    assert vm.cpu.reg_read(UC_X86_REG_EIP) == vm.stop, hex(entry)
    assert vm.cpu.reg_read(UC_X86_REG_ESP) == vm.stack + 4 * (1 + pop)
    return vm.cpu.reg_read(UC_X86_REG_EAX)


def verify_chat(vm):
    vm.cpu.mem_write(0x656E78, b"Bob\0")
    for nick in (b"Bob", b"bob", b"BOB", b"Bo", b"Bobby"):
        vm.cpu.mem_write(vm.data + 0x24, nick + b"\0")
        assert vm.run(0x41F9E0, vm.data) == int(nick == b"Bob")
    for page in (b"", b"Hi", b"\x7f\x80\xff", "A한글B".encode()):
        vm.cpu.mem_write(vm.data, page + b"\0")
        vm.run(0x447410, vm.data)
        expected = bytes(x for x in page if x < 128) + b"\0"
        assert vm.cpu.mem_read(vm.data, len(expected)) == expected
    src, framed, out = vm.data, vm.data + 256, vm.data + 512
    for message in ("A", "가", "A한글B", "Brin 로비"):
        wide = message.encode("utf-16-le") + bytes(2)
        vm.cpu.mem_write(src, wide + bytes(8))
        vm.cpu.mem_write(framed, bytes(128))
        vm.cpu.mem_write(out, b"\xff" * 128)
        call(vm, 0x425550, src, framed, 8 * len(wide))
        call(vm, 0x425680, framed, out)
        assert vm.cpu.mem_read(out, len(wide)) == wide


def verify_directory(vm):
    calls = []
    name, password = vm.data, vm.data + 32

    def profile():
        vm.write(vm.arg(0), name)
        vm.write(vm.arg(1), password)
        vm.ret(selected)

    def clear():
        calls.append("clear")
        vm.ret()

    def request():
        calls.append([vm.arg(i) for i in range(5)])
        vm.ret(success)

    vm.write(0x595AA8, 9472)
    assert vm.run(0x4200F0) == 0
    vm.callbacks.update({0x41FBE0: profile, 0x420580: clear, 0x40D280: request})
    for selected in (0, 1):
        for success in (0, 1):
            calls.clear()
            assert vm.run(0x41D530) == selected
            expected = ["clear", [9472, 65540, name, password, 30]] if selected else []
            assert calls == expected, calls


def verify_products(vm):
    # Supply the per-thread CRT record used by the original strtok.
    vm.callbacks[0x4027FC] = lambda: vm.ret(vm.data + 0x2000)
    services = [
        (b"IRC", b"0"), (b"LAD", b"0"), (b"irc", b"1,0"), (b"IRC", b"10,20"),
        (b"IRC", b"00"), (b"IRC", b"X,0"), (b"IRC", b"0,1"), (b"IRC", b"1,0,3"),
    ]
    vm.write(0x656EAC, vm.data)
    for i, (kind, products) in enumerate(services):
        record = vm.data + 256 * i
        vm.write(record + 0x14, record + 256 if i + 1 < len(services) else 0)
        vm.cpu.mem_write(record + 0x18, products + b":Lobby\0")
        vm.cpu.mem_write(record + 0x5F, kind + b"\0")
    for product, indexes in ((0, [0, 2, 4, 6, 7]), (1, [2, 6, 7]), (10, [3]), (5, [])):
        vm.write(0x595AA8, 9472 + product)
        assert vm.run(0x4200F0) == product
        assert vm.run(0x420100) == 37
        record = call(vm, 0x4205B0, product)
        for index in indexes:
            assert record == vm.data + 256 * index, (product, index, hex(record))
            record = call(vm, 0x4206B0, record)
        assert record == 0
        assert call(vm, 0x4207A0, product) == len(indexes)


def verify_ranks(vm):
    # INetUtilEvent serves ping, ladder, game results, registration and WDT.
    assert vm.read(0x582C34, 9) == [
        0x40E890, 0x40E490, 0x40E850, 0x40DD00, 0x40DD10,
        0x40DD60, 0x40DD70, 0x40DE10, 0x40DE90,
    ]
    calls = []

    def rank():
        calls.append((vm.arg(0), vm.arg(1)))
        vm.ret()

    vm.callbacks[0x417C00] = rank
    for i, nick in enumerate((b"Alice", b"", b"BOB")):
        row = vm.data + 128 * i
        vm.write(row + 0x1C, i + 7)
        vm.write(row + 0x3C, row + 128 if i < 2 else 0)
        vm.cpu.mem_write(row + 0x40, nick + b"\0")
    for phase in (7, 8, 9):
        vm.write(0x655408, phase)
        for error in (0, 1):
            calls.clear()
            call(vm, 0x40DD10, 0, error, vm.data, 0, 0, 0, pop=6)
            expected = [(vm.data + 64, 7), (vm.data + 320, 9)]
            assert calls == (expected if phase == 8 and not error else [])


def verify_lobby_waits(vm):
    root = vm.data + 0x2000
    calls = []

    def text():
        vm.ret(vm.arg(0))

    def string_at(address):
        return bytes(vm.cpu.mem_read(address, 64)).split(b"\0")[0].decode("ascii").lower()

    def record(*event):
        calls.append(event)
        vm.ret()

    vm.write(0x69EDBC, root)
    vm.callbacks.update({
        0x40F1D0: text,
        0x449A10: lambda: record("show", vm.arg(0), string_at(vm.arg(1)), string_at(vm.arg(2)), vm.arg(3)),
        0x44A4B0: lambda: record("restore"),
        0x40D2F0: lambda: record("list", vm.arg(0), vm.arg(1)),
        0x446CC0: lambda: record("clear channel", vm.arg(0)),
        0x41F140: lambda: record("join", vm.arg(0)),
        0x44A400: lambda: record("close"),
    })

    for phase, label in ((7, "wolchat.c:loadingchannels"), (8, "noxworld.c:loadinggames")):
        vm.write(0x655408, phase)
        vm.run(0x41F3A0, 17, 29)
        assert calls == [
            ("show", 0, "wolchat.c:pleasewait", label, 0x120),
            ("restore",), ("list", 17, 29),
        ], calls
        calls.clear()

    vm.run(0x446A20, 17)
    assert calls == [
        ("clear channel", 0), ("join", 17), ("close",),
        ("show", root, "pleasewait", "updatingchannels", 0x120), ("restore",),
    ], calls
    print("Lobby waits: ownerless directory dialog, then a separate lobby-owned channel dialog")


if __name__ == "__main__":
    data = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(data).hexdigest() != SHA256:
        raise ValueError("unexpected GAME.EXE")
    probe = OriginalX86(data, {})
    verify_chat(probe)
    verify_directory(probe)
    verify_products(probe)
    verify_ranks(probe)
    print("5 nicknames, 4 pages, 4 wide messages, 4 requests, 4 product lists and 6 ladder replies checked")
    verify_lobby_waits(probe)
