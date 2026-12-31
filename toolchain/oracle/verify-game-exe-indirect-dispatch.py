#!/usr/bin/env python3
"""Execute selected indirect dispatch paths of the verified original GAME.EXE."""

import argparse
from collections import Counter
from hashlib import sha256
from itertools import product
import json
from pathlib import Path
import struct

from unicorn import Uc, UC_ARCH_X86, UC_HOOK_CODE, UC_MODE_32
from unicorn.x86_const import (
    UC_X86_REG_EAX, UC_X86_REG_EBP, UC_X86_REG_EBX, UC_X86_REG_ECX,
    UC_X86_REG_EDX, UC_X86_REG_EIP, UC_X86_REG_ESP, UC_X86_REG_FPCW,
    UC_X86_REG_FPSW, UC_X86_REG_FPTAG,
)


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



def main():
    args = argparse.ArgumentParser(description=__doc__)
    args.add_argument("--exe", type=Path, required=True, help="private original GAME.EXE")
    args.add_argument("--manifest", type=Path, default=Path(__file__).with_name("game-exe-functions.json"))
    options = args.parse_args()
    if not __debug__:
        args.error("the dispatch checks require Python assertions")
    image = options.exe.read_bytes()
    catalog = json.loads(options.manifest.read_bytes())
    if sha256(image).hexdigest() != catalog["file_sha256"]:
        args.error("the executable hash does not match the catalog")
    expected = {
        0x416BB0: 10, 0x4AD170: 8, 0x4B0605: 6, 0x4BDFC4: 3,
        0x5664D4: 1, 0x5664E2: 1, 0x5664E9: 1, 0x569EB5: 8, 0x569F41: 64,
    }
    probe = OriginalX86(image, expected)
    verify_clock(probe)
    verify_renderer(probe)
    verify_movie(probe)
    verify_advanced_tabs(probe)
    verify_exception_tails(probe)
    verify_x87(probe)
    assert probe.visits == expected, probe.visits
    print(f"Executed {sum(probe.visits.values())} transfers at {len(expected)} original indirect jump sites.")


if __name__ == "__main__":
    main()
