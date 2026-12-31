"""Original modal, item quantity, and window callback boundaries."""

from itertools import product

from unicorn.x86_const import UC_X86_REG_EBP, UC_X86_REG_EBX, UC_X86_REG_EDI, UC_X86_REG_EIP, UC_X86_REG_ESP


def verify_window_dialogs(probe):
    window, control, owner, field, text, callback = (
        probe.data + off for off in (0x1000, 0x2000, 0x2300, 0x2600, 0x3000, 0x4000)
    )
    confirm, cancel, active, modal_owner, flags = 0x69F0A0, 0x69F09C, 0x69F0A4, 0x69F0A8, 0x69F0B4
    events = []

    def watch(address, label, count, result=0, effect=None):
        def run():
            arguments = tuple(probe.arg(i) for i in range(count))
            events.append((label, *arguments))
            if effect is not None:
                effect(*arguments)
            probe.ret(result)
        probe.callbacks[address] = run

    probe.write(active, window)
    probe.write(cancel, callback)
    watch(callback, "previous cancel", 0)
    watch(0x449EA0, "update flags", 1)
    probe.run(0x449A10, owner, 0, 0, 0x31, callback + 4, callback + 8)
    assert events == [("previous cancel",), ("update flags", 0x31)]
    assert probe.read(cancel, 4) == [callback + 8, callback + 4, window, owner]

    for button, initial_close, final_close in ((4001, False, True), (4002, True, False)):
        selected = confirm if button == 4001 else cancel
        probe.write(active, window)
        probe.write(modal_owner, owner)
        probe.write(flags, 0x20 if initial_close else 0)
        probe.write(selected, callback + 8)
        watch(0x46B0A0, "get id", 1, button)
        watch(0x46C6E0, "pop", 1)
        watch(0x46B490, "owner event", 4, effect=lambda *_: probe.write(selected, callback))
        watch(callback, "response", 0, effect=lambda: probe.write(flags, 0x20 if final_close else 0))
        watch(0x44A400, "dismiss", 0)
        events.clear()
        assert probe.run(0x449CA0, window, 0x4007, control, 37) == 0
        expected = [("get id", control)] + ([("pop", window)] if initial_close else [])
        expected += [("owner event", owner, 0x4007, control, 37), ("response",)]
        assert events == expected + ([("dismiss",)] if final_close else []), events

    def position(win, x, y):
        assert win == window
        probe.write(x, 22)
        probe.write(y, 9)

    for accept, (requested, installed) in product((False, True), ((3, True), (12, True), (-1, True), (3, False))):
        completed = []

        def quantity(pos, thing, item, amount, extra):
            assert probe.read(pos, 2) == [62, 5]
            completed.append((thing, item, amount, extra))

        def identify():
            assert probe.arg(0) == control
            events.append(("get id", control))
            probe.ret(probe.read(control)[0])

        probe.write(0x7166F8, 1)
        probe.write(0x7166D0, window, field)
        probe.write(0x716650, callback if installed and not accept else 0)
        probe.write(0x71668C, callback if installed and accept else 0)
        probe.write(0x7166DC, 13, 17, 8, 19)
        probe.write(0x5B3CA0, 40, -4)
        probe.write(control, 3604)
        probe.callbacks[0x46B0A0] = identify
        watch(0x452D80, "click", 2, effect=lambda *_: probe.write(control, 3605))
        watch(0x46AF00, "read text", 1, text)
        watch(0x56782E, "parse amount", 3, requested & 0xffffffff)
        watch(0x46AA20, "position", 3, effect=position)
        watch(callback, "quantity", 5, effect=quantity)
        watch(0x4BFD40, "dismiss", 0)
        events.clear()
        if accept:
            probe.run(0x4C01C0, window, 0x4007, control, 0)
        else:
            assert probe.run(0x4BFE40) == 1
        expected = (["get id", "click"] if accept else []) + ["read text", "parse amount", "position"]
        expected += (["quantity"] if installed else []) + ["dismiss"]
        assert [event[0] for event in events] == expected, events
        assert completed == ([(17, 13, min(requested & 0xffffffff, 8), 19)] if installed else [])

    child = window + 0x800

    def draw(win, data):
        assert data == win + 0x24
        if win == window and border:
            probe.write(win + 4, 0x1000)

    for hidden, border in product((False, True), repeat=2):
        probe.write(window + 4, 0x10 if hidden else 0)
        probe.write(window + 0x17C, callback)
        probe.write(window + 0x190, child)
        probe.write(child + 0x17C, callback)
        watch(callback, "draw", 2, effect=draw)
        watch(0x4AA030, "border", 2)
        events.clear()
        assert probe.run(0x46C370, window) == 0
        expected = [("draw", window, window + 0x24)]
        if border:
            expected.append(("border", window, window + 0x24))
        assert events == ([] if hidden else expected + [("draw", child, child + 0x24)]), events

    calls = (
        (0x46BCF3, 0x46BD09, (window, window + 0x24, 0), {UC_X86_REG_EDI: window}, {window + 0x180: callback}),
        (0x4A14D6, 0x4A14E6, (window, 22, 0x2468, 0), {UC_X86_REG_EBX: window, UC_X86_REG_EDI: 0x2468},
         {window + 0x178: callback}),
        (0x4C00B1, 0x4C00C2, (0x716658, window), {}, {0x7166EC: window, window + 0x12C: callback}),
    )
    for entry, end, args, registers, slots in calls:
        for register, value in registers.items():
            probe.cpu.reg_write(register, value)
        for address, value in slots.items():
            probe.write(address, value)
        events.clear()
        watch(callback, "dispatch", len(args))
        probe.cpu.reg_write(UC_X86_REG_ESP, probe.stack)
        probe.cpu.emu_start(entry, end, count=200)
        assert probe.cpu.reg_read(UC_X86_REG_EIP) == end and events == [("dispatch", *args)], events


def verify_window_property_dispatch(probe):
    archive, cursor = probe.data + 0x6000, probe.data + 0x6800
    table = [probe.read(0x5AFBB8 + 8 * row, 2) for row in range(18)]
    reads = []

    def read_key():
        assert probe.arg(0) == archive
        stack = probe.cpu.reg_read(UC_X86_REG_ESP)
        ret = probe.read(stack)[0]
        if ret == 0x4A0ECA:
            assert probe.arg(2) == cursor
            reads.append("key")
            probe.cpu.mem_write(cursor, name + b"\0")
        else:
            assert ret == 0x4A0F23
            reads.append("separator")
        probe.ret(1)

    def read_value():
        assert tuple(probe.arg(i) for i in range(3)) == (archive, cursor, 256)
        reads.append("value")
        probe.cpu.mem_write(cursor, b"test value\0")
        probe.ret(1)

    def parse():
        assert (probe.arg(0), probe.arg(1)) == (probe.stack + 0x6C, cursor)
        assert probe.cpu.mem_read(cursor, 11) == b"test value\0"
        reads.append("parse")
        probe.ret(1)

    probe.callbacks[0x567D9F] = read_key
    probe.callbacks[0x57BBC0] = read_value
    for address, parser in table:
        name = bytes(probe.cpu.mem_read(address, 32)).split(b"\0", 1)[0]
        reads.clear()
        probe.callbacks[parser] = parse
        probe.cpu.reg_write(UC_X86_REG_ESP, probe.stack)
        probe.cpu.reg_write(UC_X86_REG_EBX, archive)
        probe.cpu.reg_write(UC_X86_REG_EBP, cursor)
        probe.cpu.emu_start(0x4A0EBE, 0x4A0F3B, count=500)
        assert probe.cpu.reg_read(UC_X86_REG_EIP) == 0x4A0F3B and reads == ["key", "separator", "value", "parse"], reads
        del probe.callbacks[parser]
