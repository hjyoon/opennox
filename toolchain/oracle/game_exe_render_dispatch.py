"""Original drawable rendering and particle callback boundaries."""

from unicorn.x86_const import (
    UC_X86_REG_EAX, UC_X86_REG_EBP, UC_X86_REG_EBX, UC_X86_REG_ECX,
    UC_X86_REG_EDI, UC_X86_REG_EDX, UC_X86_REG_ESI, UC_X86_REG_ESP,
)

DRAW_CALLS = (
    (0x462670, 0x462676, UC_X86_REG_EAX, 0x6D4A18),
    (0x4645D5, 0x4645E4, UC_X86_REG_ESI, 0x6D4A18),
    (0x465D7B, 0x465D91, UC_X86_REG_EAX, 0x6D4A18),
    (0x471AE3, 0x471AE9, UC_X86_REG_EAX, 0x6DEED8),
    (0x475D53, 0x475D55, UC_X86_REG_ESI, 0),
    (0x475F4C, 0x475F58, UC_X86_REG_ESI, 0),
    (0x476011, 0x47601D, UC_X86_REG_ESI, 0),
    (0x4778B1, 0x4778B3, UC_X86_REG_EAX, 0),
    (0x478D4D, 0x478D53, UC_X86_REG_EAX, 0x6E0890),
    (0x495C8C, 0x495C91, UC_X86_REG_ESI, 0),
    (0x49986A, 0x49986C, UC_X86_REG_EAX, 0),
    (0x4AFF43, 0x4AFF45, UC_X86_REG_EAX, 0),
    (0x4B7EC2, 0x4B7EC4, UC_X86_REG_ESI, 0),
    (0x4B841A, 0x4B841C, UC_X86_REG_EAX, 0),
    (0x4B8841, 0x4B8843, UC_X86_REG_EAX, 0),
    (0x4B88EE, 0x4B88F0, UC_X86_REG_EAX, 0),
    (0x4B935F, 0x4B936C, UC_X86_REG_EAX, 0x69A5D0),
    (0x4B93DB, 0x4B93E8, UC_X86_REG_EAX, 0x69A5D0),
    (0x4C0F2E, 0x4C0F34, UC_X86_REG_EAX, 0x716A90),
    (0x4C1049, 0x4C104F, UC_X86_REG_EAX, 0x716A90),
)
PARTICLE_CALLS = (
    (0x43174A, 0x431759, UC_X86_REG_EAX, 0x00, True),
    (0x4AF0C8, 0x4AF0C9, UC_X86_REG_EAX, 0x84, False),
    (0x4AF273, 0x4AF274, UC_X86_REG_EAX, 0x84, False),
    (0x4AFD86, 0x4AFD8E, UC_X86_REG_EDI, 0x7C, False),
    (0x4AFD93, 0x4AFD9E, UC_X86_REG_EDI, 0x80, False),
    (0x4AFDF1, 0x4AFDF2, UC_X86_REG_EDI, 0x00, False),
    (0x4AFE9C, 0x4AFEA4, UC_X86_REG_EAX, 0x7C, False),
    (0x4B015C, 0x4B015D, UC_X86_REG_ESI, 0x84, False),
)
RENDER_SITES = {row[1] for row in (*DRAW_CALLS, *PARTICLE_CALLS)} | {0x49BDA3, 0x49BDB8}


def verify_drawable_dispatch(probe):
    item, viewport, draw, secondary, replacement = (
        probe.data + offset for offset in (0x400, 0x800, 0x1000, 0x1100, 0x1200)
    )
    observed = []

    def expect_callback(entry, register, args, ecx=0):
        def reached():
            observed.append(tuple(probe.arg(i) for i in range(len(args))))
            probe.cpu.emu_stop()

        observed.clear()
        for reg in (UC_X86_REG_EAX, UC_X86_REG_EBP, UC_X86_REG_EBX, UC_X86_REG_ECX,
                    UC_X86_REG_EDI, UC_X86_REG_EDX, UC_X86_REG_ESI):
            probe.cpu.reg_write(reg, viewport)
        probe.cpu.reg_write(register, item)
        probe.cpu.reg_write(UC_X86_REG_ECX, ecx)
        if entry == 0x495C8C:
            probe.write(viewport, 36, 42)
            probe.cpu.reg_write(UC_X86_REG_EDX, 42)
        probe.write(probe.stack, probe.stop)
        probe.cpu.reg_write(UC_X86_REG_ESP, probe.stack)
        probe.callbacks[draw] = reached
        probe.cpu.emu_start(entry, probe.stop, count=200)
        assert observed == [args], (hex(entry), observed)

    probe.write(item + 0x12C, draw)
    for entry, _, register, static_viewport in DRAW_CALLS:
        expect_callback(entry, register, (static_viewport or viewport, item), viewport)

    for entry, _, register, field, has_viewport in PARTICLE_CALLS:
        probe.write(item + field, draw)
        expect_callback(entry, register, (viewport, item) if has_viewport else (item,))

    trace = []

    def update(label, result):
        assert (probe.arg(0), probe.arg(1)) == (viewport, item)
        trace.append(label)
        if label == "primary":
            probe.write(item + 0x1CC, replacement)
        probe.ret(result)

    probe.callbacks[secondary] = lambda: update("secondary", 1)
    probe.callbacks[replacement] = lambda: update("replacement", 1)
    for primary, primary_result, expected in ((False, 0, ["secondary"]), (True, 0, ["primary"]),
                                               (True, 1, ["primary", "replacement"])):
        trace.clear()
        probe.callbacks[draw] = lambda: update("primary", primary_result)
        probe.write(item + 0x1CC, secondary, draw if primary else 0)
        probe.cpu.reg_write(UC_X86_REG_ESI, item)
        probe.cpu.reg_write(UC_X86_REG_EBX, viewport)
        probe.cpu.reg_write(UC_X86_REG_ESP, probe.stack)
        probe.cpu.emu_start(0x49BD94, 0x49BDBD, count=200)
        assert trace == expected, (primary, primary_result, trace)
