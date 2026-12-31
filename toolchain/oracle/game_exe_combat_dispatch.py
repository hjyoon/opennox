"""Callback argument and receiver checks for original combat paths."""

from itertools import product

from unicorn.x86_const import (
    UC_X86_REG_EAX, UC_X86_REG_EBP, UC_X86_REG_EBX, UC_X86_REG_ECX, UC_X86_REG_EDI,
    UC_X86_REG_EDX, UC_X86_REG_EFLAGS, UC_X86_REG_EIP, UC_X86_REG_ESI, UC_X86_REG_ESP,
)


DAMAGE_CALLS = (
    0x4E057B, 0x4E0713, 0x4E0D05, 0x4E1609, 0x4E1762, 0x4E27C1, 0x4E8543, 0x4E8838,
    0x4E88A5, 0x4E947E, 0x4E9941, 0x4E9BB9, 0x4E9E2F, 0x4E9FCA, 0x4EA05D, 0x4EA1D4,
    0x4EA298, 0x4EA3B6, 0x4EAE24, 0x4EB150, 0x4EB600, 0x4EB707, 0x4EB844, 0x4EBDB5,
    0x4EBDDF, 0x4FE006, 0x5110D7, 0x513002, 0x51B5BC, 0x52C603, 0x52DF33, 0x52FD47,
    0x5300CB, 0x5317DE, 0x5385F6, 0x53D92F, 0x53DA26, 0x54879B, 0x54934A, 0x5493F5,
    0x549625, 0x549775, 0x549907, 0x5499ED, 0x549AD5, 0x549C2D, 0x549D0D,
)
COLLISION_CALLS = (0x52BD0A, 0x53780B, 0x537841, 0x53BED6, 0x54876A, 0x5487D2)
COLLISION_REGISTER_CALLS = ((0x51C041, 0x51C04F, UC_X86_REG_EAX), (0x53AC25, 0x53AC34, UC_X86_REG_ESI))
DEATH_CALLS = (
    (0x4E99D5, 0x4E99E6, UC_X86_REG_ESI), (0x4E9D49, 0x4E9D54, UC_X86_REG_EBX),
    (0x4EE6AF, 0x4EE6BA, UC_X86_REG_ESI), (0x53B910, 0x53B924, UC_X86_REG_EAX),
)
COMBAT_SITES = (set(DAMAGE_CALLS) | set(COLLISION_CALLS) | {0x52E934, 0x52EB4B, 0x4E1049, 0x4E104F}
                | {site for _, site, _ in (*COLLISION_REGISTER_CALLS, *DEATH_CALLS)})
REGISTER_BY_ENCODING = (UC_X86_REG_EAX, UC_X86_REG_ECX, UC_X86_REG_EDX, UC_X86_REG_EBX,
                        UC_X86_REG_ESP, UC_X86_REG_EBP, UC_X86_REG_ESI, UC_X86_REG_EDI)


def run_fragment(probe, entry, end, stack=None):
    probe.cpu.reg_write(UC_X86_REG_ESP, probe.stack if stack is None else stack)
    probe.cpu.reg_write(UC_X86_REG_EFLAGS, 2)
    probe.cpu.emu_start(entry, end, count=1000)
    assert probe.cpu.reg_read(UC_X86_REG_EIP) == end, hex(entry)


def object_callback_register(probe, site, field):
    push, opcode, mode = probe.cpu.mem_read(site - 1, 3)
    assert opcode == 0xff and 0x90 <= mode < 0x98 and push == 0x50 + mode - 0x90, hex(site)
    assert probe.read(site + 2) == [field], hex(site)
    return REGISTER_BY_ENCODING[push - 0x50]


def verify_combat_dispatch(probe):
    receiver, source, weapon, live, spell, callback, other = (probe.data + i * 0x1000 for i in range(1, 8))
    calls = []

    def watch(count, target=callback):
        def call():
            calls.append((target, tuple(probe.arg(i) for i in range(count))))
            probe.ret(1)
        probe.callbacks[target] = call

    watch(5)
    probe.write(receiver + 0x2CC, callback)
    for site in DAMAGE_CALLS:
        calls.clear()
        register = object_callback_register(probe, site, 0x2CC)
        assert register != UC_X86_REG_ESP
        probe.cpu.reg_write(register, receiver)
        probe.write(probe.stack, source, weapon, -7, 0x11)
        run_fragment(probe, site - 1, site + 6)
        assert probe.cpu.reg_read(UC_X86_REG_EAX) == 1 and probe.cpu.reg_read(UC_X86_REG_ESP) == probe.stack - 4
        assert calls == [(callback, (receiver, source, weapon, 0xfffffff9, 0x11))], hex(site)

    def calculate_damage():
        probe.write(target_slot, target)
        probe.write(source_slot, source)
        probe.write(receiver + 0x2CC, callback)
        probe.ret(37)

    probe.callbacks[0x419A70] = calculate_damage
    probe.cpu.mem_write(0x419D40, b"\xd9\xe8\xc3")  # Supply a controlled floating-point input to the converter.
    watch(5, other)
    for glyph, replace_target in product((False, True), repeat=2):
        calls.clear()
        target_slot, source_slot = (0x833BDC, spell + 0xC) if glyph else (spell + 0x30, spell + 0x10)
        target = live if replace_target else receiver
        probe.write(target_slot, receiver)
        probe.write(source_slot, 0)
        probe.write(receiver + 0x2CC, other)
        probe.write(live + 0x2CC, other)
        probe.cpu.reg_write(UC_X86_REG_ESI, spell)
        probe.cpu.reg_write(UC_X86_REG_EBP, 0)
        probe.cpu.reg_write(UC_X86_REG_EDI, 0)
        entry, end = (0x52E8FE, 0x52E936) if glyph else (0x52EB2B, 0x52EB51)
        run_fragment(probe, entry, end, probe.stack - 16 if glyph else probe.stack)
        assert calls == [(callback, (target, source, 0, 37, 0x11))], (glyph, replace_target, calls)

    watch(2)
    default_sound = 0x532E20
    watch(2, default_sound)
    for installed, has_weapon in product((False, True), repeat=2):
        calls.clear()
        probe.write(receiver + 0x2D0, callback if installed else 0)
        probe.cpu.reg_write(UC_X86_REG_ESI, receiver)
        probe.cpu.reg_write(UC_X86_REG_EDI, source)
        probe.cpu.reg_write(UC_X86_REG_EBX, weapon if has_weapon else 0)
        run_fragment(probe, 0x4E1039, 0x4E1064)
        assert probe.cpu.reg_read(UC_X86_REG_ESP) == probe.stack
        assert calls == [(callback if installed else default_sound, (receiver, weapon if has_weapon else source))]

    watch(3)
    probe.write(receiver + 0x2B8, callback)
    for site in COLLISION_CALLS:
        calls.clear()
        register = object_callback_register(probe, site, 0x2B8)
        probe.cpu.reg_write(register, receiver)
        if site in (0x52BD0A, 0x53BED6):
            run_fragment(probe, site - 5, site + 6)
            assert calls == [(callback, (receiver, 0, 0))], hex(site)
        else:
            probe.write(probe.stack, source, weapon)
            run_fragment(probe, site - 1, site + 6)
            assert calls == [(callback, (receiver, source, weapon))], hex(site)
    for entry, site, register in COLLISION_REGISTER_CALLS:
        calls.clear()
        probe.cpu.reg_write(register, receiver)
        probe.cpu.reg_write(UC_X86_REG_EBP, source if site == 0x51C04F else 0)
        run_fragment(probe, entry, site + 2)
        assert calls == [(callback, (receiver, source if site == 0x51C04F else 0, 0))], hex(site)

    watch(1)
    probe.write(receiver + 0x2D4, callback)
    for entry, site, register in DEATH_CALLS:
        calls.clear()
        probe.cpu.reg_write(register, receiver)
        run_fragment(probe, entry, site + 2)
        assert calls == [(callback, (receiver,))], hex(site)
