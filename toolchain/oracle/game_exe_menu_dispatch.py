"""Original menu transition and animation callback selectors."""

from itertools import product


AFTER_SLIDE = {
    0x438359: (0x438330, 0x69B554, 0, 0, 0, ("free", "flags", "reset browser")),
    0x447BE7: (0x447BD0, 0x69EDE4, 0, 0, 0, ("free", "leave lobby")),
    0x44AAA8: (0x44AA70, 0x69F0B8, 0x69F0BC, 0, 0, ("free", "close window", "hide")),
    0x4A1DA9: (0x4A1D80, 0x713840, 0x713834, 0, 0x71383C, ("free", "free", "close window")),
    0x4A49BD: (0x4A49A0, 0x7139E8, 0x7139EC, 0, 0, ("free", "close window")),
    0x4A50F1: (0x4A50D0, 0x7139F8, 0x713A08, 0, 0, ("free", "close window")),
    0x4A6D0F: (0x4A6C90, 0x713B50, 0x713B48, 0x713B4C, 0, ("free", "close window", "close window")),
    0x4AA4B9: (0x4AA490, 0x7141A0, 0x7141A8, 0, 0x7141A4, ("free", "free", "close window")),
    0x4AAA59: (0x4AAA10, 0x7141C0, 0x7141AC, 0, 0, ("free", "close window", "release options")),
    0x4AB0DD: (0x4AB0C0, 0x7141C0, 0x7141AC, 0, 0, ("free", "close window")),
    0x4CBBD9: (0x4CBBB0, 0x748144, 0x748140, 0x748148, 0, ("free", "close window", "close window")),
}

BEFORE_SLIDE = {
    0x43C205: (0x43C1E0, 0x43C0A0, 0, True),
    0x43C245: (0x43C220, 0x4AA6B0, 0, False),
    0x43C2A7: (0x43C260, 0x44A560, 0x6A4, True),
    0x43C337: (0x43C2F0, 0x4A1C00, 0x64, True),
}

ON_ARRIVAL = {0x43C442: (3, 0x3C, 0), 0x43C4DE: (2, 0x38, 1)}
MENU_SITES = AFTER_SLIDE.keys() | BEFORE_SLIDE.keys() | ON_ARRIVAL.keys()


def verify_menu_continuations(probe):
    anim, window, continuation, replacement = (probe.data + off for off in (0x200, 0x400, 0xA00, 0xB00))
    trace = []

    def mark(label, value=0):
        trace.append(label)
        probe.ret(value)

    def free():
        record = probe.arg(0)
        assert record in (anim, anim + 0xA0)
        probe.write(record + 0x34, replacement)
        mark("free")

    def unexpected():
        raise AssertionError("menu reloaded the continuation from the released animation")

    for address, label in ((0x40A5C0, "flags"), (0x43A9D0, "reset browser"), (0x448490, "leave lobby"),
                           (0x46C4E0, "close window"), (0x43BE40, "hide"), (0x4A1A40, "release options")):
        probe.callbacks[address] = lambda label=label: mark(label)
    probe.callbacks[0x43C570] = free
    probe.callbacks[continuation] = lambda: mark("continue", 1)
    probe.callbacks[replacement] = unexpected
    for site, (entry, slot, root, second_root, second_anim, expected) in AFTER_SLIDE.items():
        probe.write(slot, anim)
        if root:
            probe.write(root, window)
        if second_root:
            probe.write(second_root, window + 0x100)
        if second_anim:
            probe.write(second_anim, anim + 0xA0)
        probe.write(anim + 0x34, continuation)
        trace.clear()
        assert probe.run(entry) == 1
        assert trace == [*expected, "continue"], (hex(site), trace)

    probe.write(0x7141C0, anim)
    probe.write(0x7141AC, window)
    probe.write(anim + 0x34, continuation)
    probe.write(0x59D68C, 16)
    probe.write(0x59D698, 8)
    probe.write(0x699184, 0)
    trace.clear()
    assert probe.run(0x4AAA10) == 1
    assert trace == ["free", "close window", "release options"]
    assert probe.read(0x59D698) == [16] and probe.read(0x699184) == [1]

    def lookup():
        assert probe.arg(0) == 0x201
        mark("lookup", anim if installed else 0)

    def pop():
        probe.write(0x69B5BC, terminal)
        mark("pop")

    def start():
        assert probe.read(anim + 0x34) == [replacement]
        mark("start")

    probe.callbacks[0x43C520] = lookup
    probe.callbacks[0x43BDC0] = pop
    probe.callbacks[continuation] = start
    for entry, next_screen, terminal, pops in BEFORE_SLIDE.values():
        for installed in (False, True):
            trace.clear()
            probe.write(0x69B5FC, 1)
            probe.write(0x69B5BC, 0x201)
            probe.write(anim + 0x30, continuation, replacement)
            probe.run(entry)
            assert probe.read(anim + 0x34) == [next_screen if installed else replacement]
            expected = ["lookup"] + (["start"] if installed else [])
            if pops and (installed or terminal):
                expected.append("pop")
            assert trace == expected, (hex(entry), trace)

    def get_position():
        assert probe.arg(0) == window
        probe.write(probe.arg(1), 9 if arrived else 2)
        probe.write(probe.arg(2), 14 if arrived else 3)
        probe.ret()

    def set_position():
        assert [probe.arg(i) for i in range(3)] == [window, 10 if arrived else 3, 15 if arrived else 4]
        mark("move")

    def state_changed():
        assert probe.arg(0) == done
        mark("change state")

    def complete():
        assert probe.read(anim + 0x40) == [done]
        mark("complete")

    probe.callbacks[0x46AA20] = get_position
    probe.callbacks[0x46A9B0] = set_position
    probe.callbacks[0x43BE40] = state_changed
    probe.callbacks[0x4A24F0] = lambda: mark("show")
    probe.callbacks[continuation] = complete
    for (state, field, done), (arrived, installed) in product(ON_ARRIVAL.values(), ((False, True), (True, False), (True, True))):
        trace.clear()
        probe.write(0x69B600, anim)
        probe.write(anim + 4, window, 10, 15, 10, 15, 1, 1, 1, 1)
        probe.write(anim + 0x38, 0, 0, state)
        probe.write(anim + field, continuation if installed else 0)
        probe.run(0x43C380)
        expected = ["move"] + (["change state"] if arrived else [])
        if arrived and installed:
            expected.append("complete")
        if arrived and state == 3:
            expected.append("show")
        assert trace == expected, (state, arrived, installed, trace)
