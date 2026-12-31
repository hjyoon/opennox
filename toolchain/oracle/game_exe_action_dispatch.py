"""Original monster-action and classic script callback selectors."""

from itertools import product

from unicorn.x86_const import (
    UC_X86_REG_EBX, UC_X86_REG_ECX, UC_X86_REG_EDI, UC_X86_REG_EFLAGS,
    UC_X86_REG_EIP, UC_X86_REG_ESI, UC_X86_REG_ESP,
)


def verify_monster_actions(probe):
    table, changed = 0x5BFEC8, 0x75AE60
    unit, update = probe.data + 0x1000, probe.data + 0x2000
    head, current, started = update + 0x220, update + 0x228, update + 0x23C
    rows = [probe.read(table + 16 * action, 4) for action in range(38)]
    targets = {target for row in rows for target in row if target}
    assert len(targets) == 60
    assert [sum(bool(row[phase]) for row in rows) for phase in range(4)] == [10, 38, 7, 15]
    trace = []
    replacement = None

    def action_callback(target):
        assert probe.arg(0) == unit
        trace.append(target)
        if replacement is not None and len(trace) == 1:
            probe.write(current, replacement)
            probe.write(started, 0)
            probe.write(changed, 1)
        probe.ret(0xC071)

    for target in targets:
        probe.callbacks[target] = lambda target=target: action_callback(target)

    def run_slice(entry, end, registers):
        trace.clear()
        probe.write(probe.stack, 0, 0, 0, 0, 0, 9)
        probe.cpu.reg_write(UC_X86_REG_EFLAGS, 2)
        probe.cpu.reg_write(UC_X86_REG_ESP, probe.stack)
        for register, value in registers.items():
            probe.cpu.reg_write(register, value)
        probe.cpu.emu_start(entry, end, count=500)
        assert probe.cpu.reg_read(UC_X86_REG_EIP) == end, hex(entry)

    def tick(action, was_started):
        probe.cpu.mem_write(head, b"\0")
        probe.write(current, action)
        probe.write(started, was_started)
        probe.write(changed, 0)
        run_slice(0x50A753, 0x50A7BB, {UC_X86_REG_EBX: 0, UC_X86_REG_ECX: 0,
                                      UC_X86_REG_ESI: unit, UC_X86_REG_EDI: update})
        assert probe.read(started) == [1] and probe.read(changed) == [9]

    for action, (begin, advance, end, cancel) in enumerate(rows):
        for was_started in (0, 1):
            tick(action, was_started)
            expected = ([begin] if begin and not was_started else []) + [advance]
            assert trace == expected, (action, was_started, trace)
        for target, entry, boundary in ((end, 0x50A1D4, 0x50A1E9), (cancel, 0x50A2D6, 0x50A2F4)):
            probe.write(current, action)
            run_slice(entry, boundary, {UC_X86_REG_EBX: unit, UC_X86_REG_EDI: current})
            assert trace == ([target] if target else []), (action, entry, trace)

    replacement = 14
    tick(15, 0)
    assert trace == [rows[15][0], rows[14][0], rows[14][1]], trace


def verify_classic_builtins(probe):
    functions, suffix = probe.data + 0x2400, probe.data + 0x2800
    name_context, map_context = 0x9795E0, 0x9795D8
    label, coordinates = b"%builtin-fixture", (13, -29)
    slots = probe.read(0x5C308C, 211)
    assert len(set(slots)) == len(slots)
    name_targets = set(probe.read(0x5C33DC, probe.read(0x5C3410)[0])) & set(slots)
    map_targets = set(probe.read(0x5C33F4, probe.read(0x5C33F0)[0]))
    assert len(name_targets) == 6 and len(map_targets) == 5
    probe.write(0x75AE28, functions)
    probe.cpu.mem_write(suffix, label + b"\0")
    seen, cases = [], []

    def observe(target, index):
        name = bytes(probe.cpu.mem_read(name_context, len(label) + 1)).split(b"\0", 1)[0]
        offset = tuple(value if value < 0x80000000 else value - 0x100000000
                       for value in probe.read(map_context, 2))
        seen.append((target, name, offset, probe.cpu.reg_read(UC_X86_REG_ECX)))
        probe.ret(0x155E0000 + index)

    for index, target in enumerate(slots):
        probe.callbacks[target] = lambda target=target, index=index: observe(target, index)

    for qualified, (index, target) in product((False, True), enumerate(slots)):
        seen.clear()
        probe.write(functions + 0x24, suffix if qualified else 0, *coordinates)
        assert probe.run(0x508B70, 0, index) == 0x155E0000 + index
        name = label if qualified and target in name_targets else b""
        offset = coordinates if qualified and target in map_targets else (0, 0)
        word = coordinates[0] if target in map_targets else 0x5C3408
        assert seen == [(target, name, offset, word if qualified else 0)], (index, qualified, seen)
        assert probe.cpu.mem_read(name_context, 1) == b"\0" and probe.read(map_context, 2) == [0, 0]
        cases.append(dict(Index=index, Suffix=label.decode() if qualified else "", InputOffset=coordinates,
                          OriginalSuffix=seen[0][1].decode(), OriginalOffset=seen[0][2],
                          OriginalDispatchWord=seen[0][3]))
    return cases
