#!/usr/bin/env python3
"""Execute selected indirect dispatch paths of the verified original GAME.EXE."""

import argparse
from collections import Counter, defaultdict
from hashlib import sha256
from itertools import product
import json
from pathlib import Path
import struct

from unicorn import Uc, UC_ARCH_X86, UC_HOOK_CODE, UC_MODE_32
from unicorn.x86_const import (
    UC_X86_REG_EAX, UC_X86_REG_EBP, UC_X86_REG_EBX, UC_X86_REG_ECX,
    UC_X86_REG_EDX, UC_X86_REG_EFLAGS, UC_X86_REG_EIP, UC_X86_REG_ESP, UC_X86_REG_FPCW,
    UC_X86_REG_FPSW, UC_X86_REG_FPTAG,
)

from game_exe_action_dispatch import verify_classic_builtins, verify_monster_actions
from game_exe_combat_dispatch import COMBAT_SITES, verify_combat_dispatch
from game_exe_dialog_dispatch import verify_window_dialogs, verify_window_property_dispatch
from game_exe_menu_dispatch import MENU_SITES, verify_menu_continuations
from game_exe_object_dispatch import verify_object_lifecycle
from game_exe_render_dispatch import RENDER_SITES, verify_drawable_dispatch


class OriginalX86:
    def __init__(self, image, branches):
        # The caller has verified the executable against the catalog hash.
        header, = struct.unpack_from("<I", image, 0x3C)
        optional = header + 24
        base, = struct.unpack_from("<I", image, optional + 28)
        image_size, = struct.unpack_from("<I", image, optional + 56)
        count, = struct.unpack_from("<H", image, header + 6)
        optional_size, = struct.unpack_from("<H", image, header + 20)
        self.cpu = Uc(UC_ARCH_X86, UC_MODE_32)
        self.cpu.mem_map(base, (image_size + 4095) & ~4095)
        for index in range(count):
            section = optional + optional_size + 40 * index
            _, virtual, size, source = struct.unpack_from("<IIII", image, section + 8)
            if size:
                self.cpu.mem_write(base + virtual, image[source:source + size])
        self.cpu.mem_map(0x21000000, 0x20000)
        self.stack, self.stop, self.data = 0x21003000, 0x21004000, 0x21010000
        self.cpu.mem_write(self.stop, b"\x90")
        self.callbacks = {}
        self.branches = branches
        self.visits = Counter()
        self.cpu.hook_add(UC_HOOK_CODE, self.on_instruction)

    def on_instruction(self, cpu, address, size, data):
        if address in self.branches:
            self.visits[address] += 1
        callback = self.callbacks.get(address)
        if callback is not None:
            callback()

    def write(self, address, *words):
        data = struct.pack("<" + "I" * len(words), *(word & 0xffffffff for word in words))
        self.cpu.mem_write(address, data)

    def read(self, address, count=1):
        return list(struct.unpack("<" + "I" * count, self.cpu.mem_read(address, 4 * count)))

    def arg(self, index):
        stack = self.cpu.reg_read(UC_X86_REG_ESP)
        return self.read(stack + 4 * (index + 1))[0]

    def ret(self, result=0, pop=0):
        stack = self.cpu.reg_read(UC_X86_REG_ESP)
        resume = self.read(stack)[0]
        self.cpu.reg_write(UC_X86_REG_ESP, stack + 4 + pop * 4)
        self.cpu.reg_write(UC_X86_REG_EAX, result)
        self.cpu.reg_write(UC_X86_REG_EIP, resume)

    def run(self, entry, *args):
        self.write(self.stack, self.stop, *args)
        self.cpu.reg_write(UC_X86_REG_ESP, self.stack)
        self.cpu.emu_start(entry, self.stop, count=4000)
        assert self.cpu.reg_read(UC_X86_REG_EIP) == self.stop, hex(entry)
        assert self.cpu.reg_read(UC_X86_REG_ESP) == self.stack + 4, hex(entry)
        return self.cpu.reg_read(UC_X86_REG_EAX)

    def run_fragment(self, entry, end, *, stack=None):
        self.cpu.reg_write(UC_X86_REG_ESP, self.stack if stack is None else stack)
        self.cpu.reg_write(UC_X86_REG_EFLAGS, 2)
        self.cpu.emu_start(entry, end, count=1000)
        assert self.cpu.reg_read(UC_X86_REG_EIP) == end, hex(entry)


def clock_result(probe):
    return probe.cpu.reg_read(UC_X86_REG_EAX) | probe.cpu.reg_read(UC_X86_REG_EDX) << 32


def sample_clock(probe):
    probe.run(0x416bb0)
    return clock_result(probe)


def verify_clock(probe):
    aux = probe.data
    clock, frequency, enabled = [0], [1_000_000], [True]
    tick_32 = [0]
    probe.callbacks[0x401000] = lambda: probe.ret(0)

    def query_frequency():
        if enabled[0]:
            probe.write(probe.arg(0), frequency[0], frequency[0] >> 32)
        probe.ret(int(enabled[0]), 1)

    def query_counter():
        probe.write(probe.arg(0), clock[0], clock[0] >> 32)
        probe.ret(1, 1)

    probe.callbacks[aux] = query_frequency
    probe.callbacks[aux + 4] = query_counter
    probe.callbacks[aux + 8] = lambda: probe.ret(tick_32[0])
    probe.write(0x581160, aux, aux + 4)
    probe.write(0x581324, aux + 8)
    # WinMM's two indirections address the same low and high words returned below.
    probe.write(0x583084, 0x594490, 0x594494)
    probe.write(0x594490, 0, 0)
    probe.write(0x62F1C0, 0)

    probe.write(0x85B7A0, 0)
    probe.run(0x416B20)
    assert probe.read(0x62F198) == [0x416BF0]

    probe.write(0x85B7A0, 0x40040000)
    enabled[0] = False
    probe.run(0x416B20)
    assert probe.read(0x62F198) == [0x416BF0]
    for low, expected in [(120, 120), (0xfffffff0, 0xfffffff0), (7, 0x100000007), (21, 0x100000015)]:
        tick_32[0] = low
        assert sample_clock(probe) == expected
    enabled[0] = True
    for hz in (1_000_000, 3_579_545):
        frequency[0] = hz
        probe.run(0x416B20)
        assert probe.read(0x62F198) == [0x416BC0]
        for counter in (0, hz - 1, (1 << 32) + 1234567):
            clock[0] = counter
            assert sample_clock(probe) == counter // (hz // 1000)
    print('00416BB0: two selected clocks, 4 initialization and 10 clock samples including a WinMM wrap')


def verify_renderer(probe):
    targets = (0x4AD180, 0x4AD1E0, 0x4AD2A0)
    trace = []
    for address in targets:
        def copy_selected_buffer(address=address):
            trace.append(address)
            probe.ret()
        probe.callbacks[address] = copy_selected_buffer
    for software_only, flags in product((False, True), (0, 0x20, 0x40, 0x60)):
        probe.write(0x974840, flags)
        probe.write(0x973C10, 19)
        probe.run(0x4AD150 if software_only else 0x4AD100)
        expected = 0x4AD180 if flags & 0x40 and not software_only else (0x4AD2A0 if flags & 0x20 else 0x4AD1E0)
        assert probe.read(0x714204) == [expected]
        assert probe.read(0x973C10) == [19 if software_only else 0]
        probe.run(0x4AD170)
        assert trace[-1] == expected
    assert len(trace) == 8
    print('004AD170: 8 selector cases reach the installed back-buffer copy')


def verify_movie(probe):
    trace = []
    replacement = [None]
    def clear():
        assert probe.read(0x714A4C, 3)[::2] == [0, 0]
        trace.append('clear')
        if replacement[0] is not None:
            probe.write(0x714A48, replacement[0])
        probe.ret()
    def stop_decode():
        assert probe.arg(0) == 1
        assert probe.read(0x714A54) == [1]
        trace.append('stop')
        probe.ret()
    probe.callbacks[0x555500] = stop_decode
    probe.callbacks[0x440900] = clear
    targets = (0x43C0A0, 0x4AB0F0, 0x4AB170, 0x4CC4E0, 0x578C60)
    for target in targets:
        def complete(target=target):
            assert probe.read(0x714A4C, 3)[::2] == [0, 0]
            trace.append(target)
            probe.ret()
        probe.callbacks[target] = complete
    for active, target in product((0, 1), (0,) + targets):
        trace.clear()
        probe.run(0x4B0640, target)
        probe.write(0x714A4C, 3, 0, active)
        probe.run(0x4B05D0)
        expected = ['stop'] if active else []
        if active and target:
            expected.extend(('clear', target))
        assert trace == expected, (active, target, trace)
        assert probe.read(0x714A4C, 3)[::2] == [0 if active else 3, 0]
        probe.run(0x4B05D0)
        assert trace == expected
    trace.clear()
    probe.run(0x4B0640, targets[0])
    replacement[0] = targets[-1]
    probe.write(0x714A4C, 3, 0, 1)
    probe.run(0x4B05D0)
    assert trace == ['stop', 'clear', targets[-1]]
    print('004B0605: 13 playback states, including inactive repeats and reloading the handler after clearing')


def verify_advanced_tabs(probe):
    filter_settings = probe.data + 0x3000
    trace = []
    probe.write(filter_settings + 0x18, 1, 2, 3, 4, 5, 0x10987654, 0x21f0fedc)
    for address in (0x453F70, 0x4535E0, 0x4535F0):
        def apply(address=address):
            trace.append((address, probe.arg(0)))
            probe.ret()
        probe.callbacks[address] = apply
    for address in (0x454120, 0x453750):
        def refresh(address=address):
            trace.append((address, None))
            probe.ret(address)
        probe.callbacks[address] = refresh
    filters = [(0x453F70, filter_settings + 0x18), (0x4535E0, filter_settings + 0x2c), (0x4535F0, 0x21f0fedc)]
    for opened, tab in product((0, 1), range(4)):
        trace.clear()
        probe.write(0x715CF8, opened)
        probe.write(0x715CF4, tab)
        target = (0, 0x454120, 0x453750, 0x453750)[tab] if opened else 0
        assert probe.run(0x4BDF70, filter_settings) == target
        assert trace == (filters if opened else []) + ([(target, None)] if target else [])
    print('004BDFC4: 8 open/closed tab refresh cases preserve filter and refresh order')


def verify_exception_tails(probe):
    aux, stack, stop = probe.data, probe.stack, probe.stop
    filter_settings = probe.data + 0x3000
    catch = aux + 0x100
    exception_object = filter_settings + 128
    restored_frame = filter_settings + 256
    restored_stack = stack - 512
    frame = stack + 2048
    returns = []
    def continuation():
        actual = tuple(probe.cpu.reg_read(reg) for reg in (UC_X86_REG_EBP, UC_X86_REG_ESP, UC_X86_REG_ECX))
        returns.append(actual)
        probe.ret(0x123456)
    probe.callbacks[catch] = continuation
    for address in (0x5664DD, 0x5664E4):
        probe.cpu.reg_write(UC_X86_REG_EBP, frame)
        probe.cpu.reg_write(UC_X86_REG_ESP, stack)
        probe.write(stack, stop, exception_object, catch)
        probe.cpu.emu_start(address, stop, count=100)
        assert probe.cpu.reg_read(UC_X86_REG_EIP) == stop
        assert returns[-1] == (frame, stack+8, exception_object)
        assert probe.cpu.reg_read(UC_X86_REG_ESP) == stack + 12
    probe.write(frame - 4, restored_frame)
    probe.write(exception_object - 4, restored_stack)
    probe.write(restored_stack, stop)
    probe.cpu.reg_write(UC_X86_REG_EAX, catch)
    probe.cpu.reg_write(UC_X86_REG_EBX, exception_object)
    probe.cpu.reg_write(UC_X86_REG_EBP, frame)
    probe.cpu.reg_write(UC_X86_REG_ESP, stack)
    probe.cpu.reg_write(UC_X86_REG_ECX, 0)
    probe.cpu.emu_start(0x5664CE, stop, count=100)
    assert probe.cpu.reg_read(UC_X86_REG_EIP) == stop
    assert returns[-1] == (restored_frame, restored_stack, 0)
    print('005664D4, 005664E2 and 005664E9: continuation frame, destructor and constructor this pointer and return address')


def verify_x87(probe):
    aux, stack = probe.data, probe.stack
    sample, operation = aux + 0x1000, aux + 0x4000
    # The original table maps normal, zero, NaN and infinity to offsets 0, 4, 8 and 12.
    values = [(1.5, 0), (-1.5, 0), (0.0, 4), (-0.0, 4), (float('nan'), 8), (float('-nan'), 8), (float('inf'), 12), (float('-inf'), 12)]
    handlers = [aux + 0x200 + 4*i for i in range(16)]
    for i, address in enumerate(handlers):
        probe.callbacks[address] = lambda i=i: probe.ret(i)
    probe.write(operation+16, *handlers)
    frame = stack + 2048
    probe.write(frame - 0xa4, 0x027f)
    thunk = aux + 0x800
    for argc, entry in ((1, 0x569E50), (2, 0x569EB7)):
        start = thunk + 64*argc
        data = b'\xdd\x05' + struct.pack('<I', sample)
        if argc == 2:
            data += b'\xdd\x05' + struct.pack('<I', sample+8)
        data += b'\xe9' + struct.pack('<i', entry-(start+len(data)+5))
        probe.cpu.mem_write(start, data)
        for operands in product(values, repeat=argc):
            for i, operand in enumerate(operands):
                probe.cpu.mem_write(sample+8*i, struct.pack('<d', operand[0]))
            probe.cpu.reg_write(UC_X86_REG_FPCW, 0x37f)
            probe.cpu.reg_write(UC_X86_REG_FPSW, 0)
            probe.cpu.reg_write(UC_X86_REG_FPTAG, 0xffff)
            probe.cpu.reg_write(UC_X86_REG_EBP, frame)
            probe.cpu.reg_write(UC_X86_REG_EDX, operation)
            expected = operands[0][1]//4 if argc == 1 else operands[0][1] + operands[1][1]//4
            actual = probe.run(start)
            assert actual == expected, (argc, operands, actual, expected)
    print('00569EB5 and 00569F41: 72 signed zero, finite, NaN and infinity operand cases exercise all 20 table slots')



def verify_game_loop(probe):
    setters = (0x43DDF0, 0x43DE20, 0x43DE40)
    slots = (0x69BA98, 0x69BAA0, 0x69BA9C)
    targets = tuple(probe.data + 4 * i for i in range(4))
    key_buffer = probe.data + 0x1000
    trace = []
    result = [1, 1, 1, 1]
    replacement = None
    def tick():
        trace.append('tick')
        if replacement is not None:
            probe.write(slots[1], replacement)
        probe.ret(result[0])
    def draw():
        trace.append('draw')
        probe.ret(result[1])
    def service():
        trace.append('service')
        probe.ret(result[2])
    def new_draw():
        trace.append('replacement')
        probe.ret(result[3])
    for address, cb in zip(targets, (tick, draw, service, new_draw)):
        probe.callbacks[address] = cb
    for addr in (0x435780, 0x435740, 0x430880, 0x4308A0, 0x46B740):
        probe.callbacks[addr] = probe.ret
    probe.callbacks[0x430940] = lambda: probe.ret(key_buffer)

    def key():
        trace.append(f'key:{probe.arg(0) - key_buffer}')
        probe.ret()

    def continued():
        trace.append('continue')
        probe.ret(1)

    def stopped():
        trace.append('stop')
        probe.ret(0)

    probe.callbacks[0x46B6B0] = key
    probe.callbacks[0x43E389] = continued
    probe.callbacks[0x43E898] = stopped

    cases = (
        ('defaults', [None, None, None], (1, 1, 1, 1), False, False, ['continue']),
        ('default draw after custom tick', [0, None, 2], (1, 1, 1, 1), True, False, ['tick', 'key:0', 'key:8', 'service', 'continue']),
        ('tick stops before keys', [0, 1, 2], (0, 1, 1, 1), True, False, ['tick', 'stop']),
        ('draw stops before service', [0, 1, 2], (1, 0, 1, 1), True, False, ['tick', 'key:0', 'key:8', 'draw', 'stop']),
        ('service stops', [0, 1, 2], (1, 1, 0, 1), False, False, ['tick', 'draw', 'service', 'stop']),
        ('all active', [0, 1, 2], (1, 1, 1, 1), True, False, ['tick', 'key:0', 'key:8', 'draw', 'service', 'continue']),
        ('tick replaces draw', [0, 1, 2], (1, 0, 1, 1), False, True, ['tick', 'replacement', 'service', 'continue']),
        ('replacement stops', [0, 1, 2], (1, 1, 1, 0), False, True, ['tick', 'replacement', 'stop']),
    )
    for name, choice, returns, with_keys, replace, expected in cases:
        trace.clear()
        result[:] = returns
        replacement = targets[3] if replace else None
        probe.write(key_buffer, 1 if with_keys else 0, 0, 2, 0, 0, 0)
        for setter, slot, handler in zip(setters, slots, choice):
            address = 0 if handler is None else targets[handler]
            assert probe.run(setter, address) == 1
            assert probe.read(slot) == [address or 0x43DE10]
        assert probe.run(0x43E30C) == int(expected[-1] == 'continue'), name
        assert trace == expected, (name, trace, expected)
    print('0043E30C, 0043E363 and 0043E37B: 8 frame cases check success, early return and replacement')


def verify_window_procedures(probe):
    window = probe.data + 0x2000
    primary, replacement = probe.data, probe.data + 4
    trace = []
    expected_args = None
    offset = 0

    def first():
        assert tuple(probe.arg(i) for i in range(4)) == expected_args
        trace.append('first')
        probe.write(window + offset, replacement)
        probe.ret(0xfffffff9)

    def second():
        assert tuple(probe.arg(i) for i in range(4)) == expected_args
        trace.append('replacement')
        probe.ret(81)

    probe.callbacks[primary] = first
    probe.callbacks[replacement] = second
    for wrapper, setter, offset, default, event in (
        (0x46B490, 0x46B2C0, 0x178, 0x46B2F0, (0x4004, 800, 600)),
        (0x46B4C0, 0x46B300, 0x174, 0x46B330, (21, 0x1c, 2)),
    ):
        trace.clear()
        expected_args = (window, *event)
        assert probe.run(wrapper, 0, *event) == 0
        assert probe.run(setter, window, 0) == 0
        assert probe.read(window + offset) == [default]
        assert probe.run(wrapper, *expected_args) == 0
        assert probe.run(setter, window, primary) == 0
        assert probe.run(wrapper, *expected_args) == 0xfffffff9
        assert probe.run(wrapper, *expected_args) == 81
        assert trace == ['first', 'replacement']
    print('0046B4A9 and 0046B4D9: 8 dispatch cases check null window, default, argument words and replacement')



def verify_options_audio(probe):
    menu, ingame = 0x4AABE0, 0x4ADF30
    window_slots = ((0x7141B4, 0x7141B8, 0x7141BC), (0x714218, 0x714220, 0x71421C))
    timer_slots = (0x5A601C, 0x5A4FE4, 0x59DBEC)
    enable_slots = (0x5A6014, 0x5A4FE0, 0x59DBE4)
    slider, box, thumb, other, parent = (probe.data + i*0x300 for i in range(5))
    timers = [probe.data + 0x2000 + i*0x80 for i in range(3)]
    mock_checkbox = probe.data + 0x1300
    events = []

    def sound():
        events.append(f"sound:{probe.arg(0)}:{probe.arg(1)}")
        probe.ret()

    def preview():
        events.append("preview")
        probe.ret()

    def observe_checkbox():
        assert tuple(probe.arg(i) for i in range(4)) == (box, 21, 28, 2)

    def checkbox():
        observe_checkbox()
        events.append(f"check:{probe.read(box)[0]}:21:28:2")
        probe.ret()

    def observe_parent():
        if (probe.arg(0), probe.arg(1), probe.arg(2)) == (parent, 0x4007, box):
            events.append(f"activate:{probe.read(box)[0]}:{probe.arg(1)}:{probe.arg(3)}")

    probe.callbacks.update({
        0x452D80: sound,
        0x4AA650: preview,
        mock_checkbox: checkbox,
        0x4A8C00: observe_checkbox,
        0x46B490: observe_parent,
    })

    def run_case(screen, channel, event, enabled, value, capture, has_proc, driver, stock_checkbox=False):
        events.clear()
        entry = (menu, ingame)[screen]
        for slot in window_slots[screen]:
            probe.write(slot, box)
        probe.write(box, 361 + channel, 0x80)
        probe.write(box + 0x24, 4 if enabled == 1 else 0)
        probe.write(box + 0x34, parent)
        probe.write(parent + 0x178, entry)
        if stock_checkbox:
            probe.run(0x4A8E60, box)
            assert probe.read(box + 0x174) == [0x4A8C00]
        else:
            probe.write(box + 0x174, mock_checkbox if has_proc else 0)
        probe.write(slider, (361 if event == 0x4007 else 351) + channel)
        probe.write(0x6D8568, thumb if capture else 0)
        probe.write(thumb + 0x18C, slider if capture == 1 else other)
        for index, record in enumerate(timers):
            probe.write(timer_slots[index], record)
            probe.write(record, 0xAA, 0x2F011234, 0x27560000)
            probe.write(enable_slots[index], enabled if index == channel else 2)
        probe.write(0x69BA8C, int(driver))
        probe.write(0x69F408, int(driver))
        result = probe.run(entry, parent, event, slider, value)
        flags, _, target = probe.read(timers[channel], 3)
        return dict(screen=screen, channel=channel, event=event, enabled=enabled, driver=driver,
                    has_proc=has_proc, value=value, capture=capture, result=result, flags=flags, target=target,
                    next=probe.read(enable_slots[channel])[0], events=events[:], stock_checkbox=stock_checkbox,
                    selected=bool(probe.read(box + 0x24)[0] & 4))

    fixture = []
    for screen, channel, event, enabled in product(range(2), range(3), (0x4005, 0x4007, 0x4009, 0x400C), range(3)):
        values = ((0, 0, False),)
        if event in (0x4009, 0x400C):
            values = product((0, 1234, 0x80000000, 0x100000000), range(3), (False, True))
        for value, capture, has_proc in values:
            fixture.append(run_case(screen, channel, event, enabled, value, capture, has_proc, channel != 0 and enabled == 2))
    for screen, channel, event, enabled, value, capture, driver in product(
        range(2), range(3), (0x4009, 0x400C), range(3), (0, 1234), (0, 1), (False, True)
    ):
        fixture.append(run_case(screen, channel, event, enabled, value, capture, True, driver, stock_checkbox=True))
    return fixture



def replay_important_flush(probe, cases):
    pool, head, tail = 0x7528D8, 0x7528DC, 0x7528E0
    scratch, rates = 0x7526B8, 0x752758
    player, related, allocation = (probe.data + offset for offset in (0, 0x1000, 0x2000))
    scratch_before = bytes((0x70 + i*13) & 0xff for i in range(154))
    targets = defaultdict(set)
    outputs = []
    writes = probe.cpu.mem_write
    reads = probe.cpu.mem_read

    def capture_send(target):
        assert (probe.arg(0), probe.arg(1)) == (index, case["kind"])
        assert target == (0x40EBC0 if index == 31 else 0x40ECA0)
        continuation = probe.read(probe.cpu.reg_read(UC_X86_REG_ESP))[0]
        targets[continuation - 4].add(target)
        sends.append(bytes(reads(probe.arg(2), probe.arg(3))))
        probe.ret(int(len(sends) not in case.get("reject", [])))

    def adjust():
        adjustments.append(probe.arg(0))
        probe.ret()

    def free():
        assert probe.arg(0) == allocation
        freed.add(records.index(probe.arg(1)))
        probe.ret(1)

    probe.callbacks.update({
        0x40EBC0: lambda: capture_send(0x40EBC0),
        0x40ECA0: lambda: capture_send(0x40ECA0),
        0x417090: lambda: probe.ret(player if case.get("has_player") else 0),
        0x4E5670: adjust,
        0x414330: free,
    })
    for case in cases:
        index = case["player"]
        specs = case["packets"]
        records = [probe.data + 0x3000 + i*0x200 for i in range(len(specs))]
        sends, adjustments, freed = [], [], set()
        probe.write(pool, allocation, records[0] if records else 0, records[-1] if records else 0)
        probe.write(0x85B404, case["active"])
        probe.write(0x5D53A4, int(case.get("host", False)))
        probe.write(0x85B7A0, 0x400000 if case.get("replay") else 0)
        probe.write(0x84EA04, case["frame"])
        probe.write(0x85B3FC, case["fps"])
        probe.write(0x588278, case["rate"])
        probe.write(player+0xE60, 0x10 if case.get("map_ready") else 0)
        writes(rates + index*12, bytes((case["cap"], case["interval"])))
        writes(scratch-1, b'\x37' + scratch_before + b'\x48')
        for i, (spec, address) in enumerate(zip(specs, records)):
            writes(address, bytes(0x1a0))
            body = bytes.fromhex(spec["data"])
            writes(address + 0xFA, bytes((spec["recipient"],)) + body)
            writes(address + 0x191, bytes((len(body),)))
            writes(address + 0xA4, bytes((spec.get("resends", 0),)))
            writes(address + 0x84 + index, bytes((spec.get("delay", 0),)))
            probe.write(address + 0xA8, spec.get("ack", 0), spec.get("sent", 0), case["active"], int(spec.get("remove", False)))
            if "sequence" in spec:
                writes(address + 0xB8, b'\x01')
                writes(address + 0xBA + 2*index, struct.pack("<H", spec["sequence"]))
            object_address = 0
            if "object_flags" in spec:
                object_address = related
                probe.write(related + 0x10, spec["object_flags"])
                probe.write(related + 0x94, spec.get("known", 0))
            previous = records[i-1] if i else 0
            following = records[i+1] if i+1 < len(records) else 0
            probe.write(address + 0x194, object_address, following, previous)

        probe.run(0x4E5770, index, case["kind"])
        remaining = []
        address = probe.read(head)[0]
        while address:
            position = records.index(address)
            assert position not in remaining and position not in freed, case["name"]
            remaining.append(position)
            address = probe.read(address+0x198)[0]
        assert probe.read(tail) == [records[remaining[-1]] if remaining else 0]
        assert sorted(remaining + list(freed)) == list(range(len(records)))
        assert reads(scratch-1, 1) == b'\x37' and reads(scratch+154, 1) == b'\x48'
        scratch_used = max((len(packet) for packet in sends if packet[0] == 0xCC), default=0)
        assert bytes(reads(scratch + scratch_used, 154 - scratch_used)) == scratch_before[scratch_used:]
        results = []
        for i in remaining:
            address = records[i]
            results.append(dict(
                index=i, sent=probe.read(address+0xAC)[0], delay=reads(address+0x84+index, 1)[0],
                resends=reads(address+0xA4, 1)[0], last_send=probe.read(address+4+index*4)[0],
                ack=probe.read(address+0xA8)[0], related=bool(probe.read(address+0x194)[0]),
            ))
        outputs.append(dict(sent=[data.hex() for data in sends], adjustments=adjustments,
                            scratch=reads(scratch, scratch_used).hex(), remaining=results))
    return outputs, targets


FLOOR_COPY_SITES = (0x476CCE, 0x476CDD, 0x476CF1)


def verify_floor_dispatch(probe):
    viewport, queue, drawable = (probe.data + offset for offset in (0x100, 0x300, 0x800))
    chosen = []
    visible = False

    def record_stamp(target):
        assert (probe.arg(0), probe.arg(1)) == (viewport, drawable)
        assert probe.read(drawable + 0x1E4) == [1]
        chosen.append(target)
        probe.ret()

    for target in (0x476850, 0x476AE0):
        probe.callbacks[target] = lambda target=target: record_stamp(target)
    for address in (0x4746C0, 0x474E60, 0x495BB0):
        probe.callbacks[address] = probe.ret
    probe.callbacks[0x4984B0] = lambda: probe.ret(int(visible))
    for mode, visible in product(range(3), (False, True)):
        chosen.clear()
        probe.write(0x6E00B4, queue, 1)
        probe.write(queue, drawable)
        probe.write(0x973FDC, mode)
        probe.run(0x4745F0, viewport)
        assert chosen == ([0x476850 if mode == 0 else 0x476AE0] if visible else [])
        assert probe.read(0x6E00B8) == [0]


def verify_floor_stamps(probe):
    viewport, drawable, draw_data, frames, sprite, ring, resolve_image = (
        probe.data + offset for offset in (0x100, 0x800, 0xC00, 0xD00, 0x1000, 0x2000, 0x5000)
    )
    selected, requests, cases = [], [], []

    def image():
        requests.append(probe.arg(0))
        probe.ret(sprite)

    def copy(target):
        stack = probe.cpu.reg_read(UC_X86_REG_ESP)
        selected.append((probe.read(stack)[0] - 4, target))

    probe.callbacks[resolve_image] = image
    for target in (0x476D70, 0x476DA0):
        probe.callbacks[target] = lambda target=target: copy(target)
    probe.write(0x973F58, resolve_image)

    def stamp(mode, textured, wrap, passes, *, clipped=False, disabled=False, animated=False):
        size = 1 if mode == 0 else 2
        stride, length = 16 * size, 160 * size
        world_x, world_y = (111 if clipped else 106), 206
        current, previous = passes
        values = (3, 0x34, 0x74, 0x90, 0) if mode == 0 else (0xFC00, 0x07E0, 0x003F, 0xC621, 0)
        pixels = [value.to_bytes(size, "little") for value in values]
        payload = (struct.pack("<IIiiB", 4, 2, -1, 2, 0) + b"\x01\x01\x02\x03" + b"".join(pixels[:3])
                   + b"\x02\x02" + b"".join(pixels[3:]) + b"\x01\x02")
        probe.write(0x973FDC, mode)
        probe.write(0x5ACD4C, int(textured))
        probe.write(0x5ACD44, current)
        probe.write(0x973CA0, ring, 12, stride, 10)
        probe.write(0x973CB8, 100, 200)
        probe.write(0x973CC8, *wrap, ring + length)
        probe.write(drawable, 2 | 3 << 8)
        probe.write(drawable + 0xC, world_x, world_y)
        probe.write(drawable + 0x68, 0x10001)
        probe.write(drawable + 0x70, 0x40000 if disabled else 0)
        probe.write(drawable + 0x78, 0)
        probe.write(drawable + 0x12C, 0x4BBD60 if animated else 0x4BCC20, draw_data, 1)
        probe.write(draw_data + 4, frames if animated else 47)
        probe.write(frames, 12, 47)
        probe.write(drawable + 0x158, previous)
        probe.cpu.mem_write(sprite, payload)
        probe.cpu.mem_write(ring - 1, b"\x71" + b"\x41" * length + b"\x72")

        requests.clear()
        before = len(selected)
        probe.run(0x476850 if mode == 0 else 0x476AE0, viewport, drawable)
        assert requests == ([] if disabled else [47])
        conversion = mode == 2 and textured
        target = 0x476DA0 if conversion else 0x476D70
        assert all(site in FLOOR_COPY_SITES and entry == target for site, entry in selected[before:])

        expected = bytearray(b"\x41" * length)
        if disabled:
            final = previous
        elif clipped:
            final = 0
        elif current > 0 and current - previous <= 1:
            final = current
        else:
            final = previous if current > 0 else 0
            x, y = world_x - 103, world_y - 203
            for (dx, dy), value in zip(((1, 0), (2, 0), (3, 0), (0, 1), (1, 1)), values, strict=True):
                if conversion:
                    value = (value & 0x1F) | ((value & 0xFFC0) >> 1)
                start = ((y + dy + wrap[1]) * stride + (x + dx + wrap[0]) * size) % length
                expected[start:start + size] = value.to_bytes(size, "little")
        assert probe.read(drawable + 0x158) == [final], (mode, textured, wrap, passes)
        pixels = bytes(probe.cpu.mem_read(ring - 1, length + 2))
        assert pixels == b"\x71" + expected + b"\x72", (mode, textured, wrap, passes)
        if mode == 1 and not textured:
            cases.append(dict(Bytes=pixels[1:-1].hex(), Sprite=payload.hex(), World=[world_x, world_y],
                              Wrap=list(wrap), Current=current, Previous=previous, Final=final,
                              Disabled=disabled, Animated=animated))

    for mode, textured in ((0, False), (1, False), (1, True), (2, False), (2, True)):
        wraps = ((0, 0), (2, 9)) if mode == 0 else ((0, 0), (11, 6), (2, 9))
        for wrap, passes in product(wraps, ((0, 88), (3, 0), (3, 2))):
            stamp(mode, textured, wrap, passes)
        stamp(mode, textured, (0, 0), (3, 0), animated=True)
        stamp(mode, textured, (0, 0), (3, 5), clipped=True)
        stamp(mode, textured, (0, 0), (3, 5), disabled=True)
    assert set(selected) == set(product(FLOOR_COPY_SITES, (0x476D70, 0x476DA0))), selected
    assert Counter(site for site, _ in selected) == probe.visits, selected
    return cases


def verify_gradient_wall_dispatch(probe):
    sprite, encoded, rows, raster, colors = (probe.data + 0x1000 * i for i in range(1, 6))
    calls = []

    def image():
        assert probe.arg(0) == sprite
        probe.ret(encoded)

    def point():
        source, dest = probe.arg(0), probe.arg(1)
        probe.write(dest, *probe.read(source, 2))
        probe.ret(dest)

    def span(target):
        stack = probe.cpu.reg_read(UC_X86_REG_ESP)
        dest, source, size = (probe.arg(i) for i in range(3))
        assert raster <= dest < raster + 256 and encoded + 17 <= source < encoded + 64
        assert 0 < size <= 8
        calls.append((probe.read(stack)[0] - 4, target, size))
        probe.cpu.mem_write(dest, bytes(probe.cpu.mem_read(source, 2 * size)))
        probe.ret()

    probe.callbacks[0x42FB30] = image
    probe.callbacks[0x473970] = point
    for target in (0x480700, 0x480860):
        probe.callbacks[target] = lambda target=target: span(target)
    probe.cpu.mem_write(sprite + 10, b"\x03")
    for address, value in ((0x975D38, 0), (0x975D34, 0), (0x975D20, 16), (0x975D44, 8),
                           (0x59ABB4, 1), (0x974864, 32), (0x973C94, rows)):
        probe.write(address, value)
    probe.write(rows, *(raster + 32 * y for y in range(8)))
    probe.write(colors, 200, 225, 240, 170, 181, 193)
    row = b"\x02\x04" + struct.pack("<4H", 0x5628, 0x6CF4, 0x53FA, 0x7C1F)
    row += b"\x02\x04" + struct.pack("<4H", 0x2BE5, 0x7FFF, 0x3DEF, 0x63DB)
    probe.cpu.mem_write(encoded, struct.pack("<IIIIB", 8, 2, 0, 0, 0) + row * 2)
    for mmx, left in product((False, True), (2, 3)):
        probe.write(0x974860, int(mmx))
        probe.cpu.mem_write(raster, b"\xcd" * 256)
        calls.clear()
        probe.run(0x480EF0, sprite, 2, 2, colors, colors + 12, 8, left, 10, 0, 0)
        target = 0x480700 if mmx else 0x480860
        first = (0x481356, target, 4) if left == 2 else (0x481297, target, 3)
        assert calls == [first, (0x481356, target, 4)] * 2, (mmx, left, calls)


def main():
    args = argparse.ArgumentParser(description=__doc__)
    args.add_argument("--exe", type=Path, required=True, help="private original GAME.EXE")
    args.add_argument("--manifest", type=Path, default=Path(__file__).with_name("game-exe-functions.json"))
    args.add_argument("--options-audio-json", type=Path, help="write the original audio cases for the Go regression")
    args.add_argument("--floor-stamp-json", type=Path, help="write the original RGB555 stamp cases for the Go regression")
    args.add_argument("--builtin-json", type=Path, help="write the original classic script builtin contexts")
    args.add_argument("--sites-json", type=Path, help="write the visited original branch addresses and counts")
    options = args.parse_args()
    if not __debug__:
        args.error("the dispatch checks require Python assertions")
    image = options.exe.read_bytes()
    catalog = json.loads(options.manifest.read_bytes())
    if sha256(image).hexdigest() != catalog["file_sha256"]:
        args.error("the executable hash does not match the catalog")

    visit_counts = []

    def instrument(sites):
        probe = OriginalX86(image, sites)
        visit_counts.append(probe.visits)
        return probe

    expected = {
        0x416BB0: 10, 0x4AD170: 8, 0x4B0605: 6, 0x4BDFC4: 3,
        0x5664D4: 1, 0x5664E2: 1, 0x5664E9: 1, 0x569EB5: 8, 0x569F41: 64,
    }
    probe = instrument(expected)
    verify_clock(probe)
    verify_renderer(probe)
    verify_movie(probe)
    verify_advanced_tabs(probe)
    verify_exception_tails(probe)
    verify_x87(probe)
    assert probe.visits == expected, probe.visits
    print(f"Executed {sum(probe.visits.values())} transfers at {len(expected)} original indirect jump sites.")

    expected_calls = {0x43E30C: 8, 0x43E363: 7, 0x43E37B: 5, 0x46B4A9: 3, 0x46B4D9: 3}
    probe = instrument(expected_calls)
    verify_game_loop(probe)
    verify_window_procedures(probe)
    assert probe.visits == expected_calls, probe.visits
    print(f"Executed {sum(probe.visits.values())} transfers at {len(expected_calls)} original indirect call sites.")

    sites = {
        0x4AAE19, 0x4AAE4C, 0x4AAE98, 0x4AAEC3, 0x4AAF24, 0x4AAFB1, 0x4AB01B, 0x4AB046,
        0x4AE0D6, 0x4AE109, 0x4AE154, 0x4AE17F, 0x4AE1E0, 0x4AE26C, 0x4AE2D6, 0x4AE301,
    }
    probe = instrument(sites)
    cases = verify_options_audio(probe)
    assert len(cases) == 1188 and set(probe.visits) == sites, probe.visits
    print(f"Options audio: {len(cases)} cases and {sum(probe.visits.values())} transfers at {len(sites)} indirect call sites.")
    if options.options_audio_json is not None:
        with options.options_audio_json.open("x") as out:
            json.dump(cases, out)
            out.write("\n")

    root = Path(__file__).resolve().parents[2]
    fixture = json.loads((root / "src/legacy/testdata/important_flush_original_4e5770.json").read_bytes())
    assert fixture["sha256"] == catalog["file_sha256"]
    sites = {0x4E58EB, 0x4E5922, 0x4E59A9, 0x4E59C8}
    probe = instrument(sites)
    outputs, targets = replay_important_flush(probe, fixture["cases"])
    for case, result in zip(fixture["cases"], outputs, strict=True):
        assert all(case[key] == value for key, value in result.items()), (case["name"], result)
    assert set(probe.visits) == sites and targets[0x4E58EB] == {0x40ECA0}
    assert all(targets[site] == {0x40EBC0, 0x40ECA0} for site in sites - {0x4E58EB})
    print(f"Important packets: {len(outputs)} cases and {sum(probe.visits.values())} sends. "
          "Both queue routes executed at each of the three dynamic send sites.")

    probe = instrument({0x474644})
    verify_floor_dispatch(probe)
    assert probe.visits == {0x474644: 3}
    probe = instrument(set(FLOOR_COPY_SITES))
    cases = verify_floor_stamps(probe)
    assert len(cases) == 12
    print(f"Floor stamps: indexed and packed selection in six cases, 57 stamps, "
          f"and {sum(probe.visits.values())} span copies through three indirect sites.")
    if options.floor_stamp_json is not None:
        with options.floor_stamp_json.open("x") as out:
            json.dump(cases, out)
            out.write("\n")

    probe = instrument({0x481297, 0x481356})
    verify_gradient_wall_dispatch(probe)
    assert probe.visits == {0x481297: 4, 0x481356: 12}
    print("Gradient walls: scalar and MMX spans at both sites, 16 calls with and without left clipping.")

    probe = instrument({0x50A1E4, 0x50A2E6, 0x50A792, 0x50A7B5})
    verify_monster_actions(probe)
    assert probe.visits == {0x50A1E4: 7, 0x50A2E6: 15, 0x50A792: 12, 0x50A7B5: 77}, probe.visits
    print("Monster action dispatch: 38 actions, 152 regular phase cases and one live head replacement.")

    probe = instrument({0x508BF2, 0x508C1A})
    cases = verify_classic_builtins(probe)
    assert probe.visits == {0x508BF2: 211, 0x508C1A: 211}, probe.visits
    print("Classic script builtin dispatch: 211 targets on both paths, temporary name and map contexts cleared.")
    if options.builtin_json is not None:
        with options.builtin_json.open("x") as out:
            json.dump(cases, out)
            out.write("\n")

    probe = instrument(MENU_SITES)
    verify_menu_continuations(probe)
    assert probe.visits == dict.fromkeys(MENU_SITES, 1), probe.visits
    print("Menu continuations: 26 start, arrival and cleanup cases at all 17 indirect call sites.")

    dialogs = {0x449A29: 1, 0x449D15: 1, 0x449D67: 1, 0x46BD07: 1, 0x46C395: 4,
               0x4A14E0: 1, 0x4BFED6: 3, 0x4C00BC: 1, 0x4C02A2: 3}
    probe = instrument(dialogs)
    verify_window_dialogs(probe)
    assert probe.visits == dialogs, probe.visits
    probe = instrument({0x4A0F38})
    verify_window_property_dispatch(probe)
    assert probe.visits == {0x4A0F38: 18}, probe.visits
    print("Window and dialog dispatch: 36 cases, including 18 registered property parsers.")

    probe = instrument(COMBAT_SITES)
    verify_combat_dispatch(probe)
    expected = dict.fromkeys(COMBAT_SITES, 1)
    expected.update({0x52E934: 2, 0x52EB4B: 2})
    assert probe.visits == expected, probe.visits
    print(f"Combat dispatch: {sum(probe.visits.values())} indirect transfers at {len(COMBAT_SITES)} damage, "
          "sound, collision and death call sites, plus two direct fallback sound cases.")

    probe = instrument(RENDER_SITES)
    verify_drawable_dispatch(probe)
    expected = dict.fromkeys(RENDER_SITES, 1)
    expected.update({0x49BDA3: 2, 0x49BDB8: 2})
    assert probe.visits == expected, probe.visits
    print("Drawable and particle dispatch: 32 transfers at 30 sites, including a replacement update callback.")

    sites = {0x4DAD39, 0x4DE010, 0x4EF771, 0x51B1AD, 0x51B1CF, 0x51B3E5}
    probe = instrument(sites)
    verify_object_lifecycle(probe)
    assert probe.visits == dict.fromkeys(sites, 1), probe.visits
    print("Object lifecycle: 23 cases at six initialization and world/missile update call sites.")

    if options.sites_json is not None:
        totals = Counter()
        for counts in visit_counts:
            totals.update(counts)
        receipt = {"sha256": catalog["file_sha256"], "visits": {f"0x{site:08X}": totals[site] for site in sorted(totals)}}
        with options.sites_json.open("x") as out:
            json.dump(receipt, out, indent=2)
            out.write("\n")


if __name__ == "__main__":
    main()
