"""Original object initialization and update callback boundaries."""

from itertools import product

from unicorn.x86_const import UC_X86_REG_EAX, UC_X86_REG_EBP, UC_X86_REG_EBX, UC_X86_REG_EDI, UC_X86_REG_ESI


def verify_object_lifecycle(probe):
    obj, slot, callback, definition, record, player, replacement, source, copied = (
        probe.data + 0x1000 * index for index in range(1, 10)
    )
    calls = []

    def allocate():
        assert (probe.arg(0), probe.arg(1)) == (1, size)
        calls.append(size)
        probe.ret(copied)

    payload = b"\x14\x83\xf2\x91\x47"
    probe.callbacks[0x4041D0] = allocate
    probe.cpu.mem_write(source, payload)
    for (start, end, type_field, object_field), size in product(
        ((0x4E358D, 0x4E35DA, 0xAC, 0x2B0), (0x4E3680, 0x4E36CD, 0xBC, 0x2E8)), (0, 5)
    ):
        calls.clear()
        probe.write(definition + type_field, callback, source, size)
        probe.cpu.reg_write(UC_X86_REG_EBP, definition)
        probe.cpu.reg_write(UC_X86_REG_EBX, obj)
        probe.run_fragment(start, end)
        assert probe.read(obj + object_field, 2) == [callback, copied if size else 0]
        assert calls == ([size] if size else [])
        if size:
            assert probe.cpu.mem_read(copied, size) == payload

    def initialize():
        calls.append((probe.arg(0), probe.arg(1)))
        probe.ret(0xffffffef)

    probe.callbacks[callback] = initialize
    for (start, end), installed in product(((0x4DAD2D, 0x4DAD3E), (0x4EF764, 0x4EF776)), (False, True)):
        calls.clear()
        probe.write(obj + 0x2B0, callback if installed else 0)
        probe.cpu.reg_write(UC_X86_REG_ESI, obj)
        probe.cpu.reg_write(UC_X86_REG_EDI, 0)
        probe.run_fragment(start, end)
        assert calls == ([(obj, 0)] if installed else [])

    def join():
        assert probe.read(slot + 0x125C) == [0]
        initialize()

    calls.clear()
    probe.callbacks[callback] = join
    probe.write(slot + 0x125C, 71)
    probe.write(obj + 0x2B0, callback)
    probe.cpu.reg_write(UC_X86_REG_EAX, obj)
    probe.cpu.reg_write(UC_X86_REG_ESI, slot)
    probe.run_fragment(0x4DE003, 0x4DE016)
    assert calls == [(obj, 0)]

    def update():
        assert probe.arg(0) == obj
        probe.write(obj + 0x2EC, replacement)
        calls.append("update")
        probe.ret(0xffffffef)

    def reset_input():
        assert probe.arg(0) == 47
        calls.append("reset input")
        probe.ret()

    probe.callbacks[callback] = update
    probe.callbacks[0x51AC30] = reset_input
    probe.write(record + 0x114, player)
    probe.cpu.mem_write(player + 0x810, bytes((47,)))
    for is_player, installed, blocked in product((False, True), repeat=3):
        calls.clear()
        probe.write(obj + 0x08, 4 if is_player else 2)
        probe.write(obj + 0x10, 2 if blocked else 0)
        probe.write(obj + 0x2E8, callback if installed else 0, record)
        probe.cpu.reg_write(UC_X86_REG_ESI, obj)
        probe.cpu.reg_write(UC_X86_REG_EBP, 0)
        probe.run_fragment(0x51B18E, 0x51B1D4)
        assert calls == (["update"] if installed and not blocked else []) + (["reset input"] if installed and is_player else [])

    for installed, flags in product((False, True), (0, 2, 0x20)):
        calls.clear()
        probe.write(obj + 0x10, flags)
        probe.write(obj + 0x2E8, callback if installed else 0)
        probe.cpu.reg_write(UC_X86_REG_ESI, obj)
        probe.cpu.reg_write(UC_X86_REG_EBP, 0)
        probe.run_fragment(0x51B3D3, 0x51B42B if flags else 0x51B3EA)
        assert calls == (["update"] if installed and not flags else [])
