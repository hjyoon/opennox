"""PE32 mapping and x86 fixture helpers for the original GAME.EXE oracle."""

from collections import Counter
import struct

from unicorn import Uc, UC_ARCH_X86, UC_HOOK_CODE, UC_MODE_32
from unicorn.x86_const import UC_X86_REG_EAX, UC_X86_REG_ECX, UC_X86_REG_EFLAGS, UC_X86_REG_EIP, UC_X86_REG_ESP


def map_image(image):
    cpu = Uc(UC_ARCH_X86, UC_MODE_32)
    # The caller has verified the executable against the catalog hash.
    header, = struct.unpack_from("<I", image, 0x3C)
    optional = header + 24
    base, = struct.unpack_from("<I", image, optional + 28)
    image_size, = struct.unpack_from("<I", image, optional + 56)
    count, = struct.unpack_from("<H", image, header + 6)
    optional_size, = struct.unpack_from("<H", image, header + 20)
    cpu.mem_map(base, (image_size + 4095) & ~4095)
    for index in range(count):
        section = optional + optional_size + 40 * index
        _, virtual, size, source = struct.unpack_from("<IIII", image, section + 8)
        if size:
            cpu.mem_write(base + virtual, image[source:source + size])
    return cpu


class OriginalX86:
    def __init__(self, image, branches):
        self.cpu = map_image(image)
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

    def run(self, entry, *args, instruction_limit=4000):
        self.write(self.stack, self.stop, *args)
        self.cpu.reg_write(UC_X86_REG_ESP, self.stack)
        self.cpu.emu_start(entry, self.stop, count=instruction_limit)
        halted_at = self.cpu.reg_read(UC_X86_REG_EIP)
        assert halted_at == self.stop, f"{entry:08x} stopped at {halted_at:08x}"
        assert self.cpu.reg_read(UC_X86_REG_ESP) == self.stack + 4, hex(entry)
        return self.cpu.reg_read(UC_X86_REG_EAX)

    def run_fragment(self, entry, end, *, stack=None):
        self.cpu.reg_write(UC_X86_REG_ESP, self.stack if stack is None else stack)
        self.cpu.reg_write(UC_X86_REG_EFLAGS, 2)
        self.cpu.emu_start(entry, end, count=1000)
        assert self.cpu.reg_read(UC_X86_REG_EIP) == end, hex(entry)


class CallbackFixture:
    """Run PE32 code around callbacks with explicitly specified stack cleanup."""

    scratch = 0x02000000
    stop = scratch + 0xF000
    stack = scratch + 0xD000
    thread_head = 0x10203040

    def __init__(self, image, sites, visits, callbacks):
        self.uc = map_image(image)
        self.uc.mem_map(self.scratch, 0x10000)
        self.uc.mem_map(0, 0x1000)
        self.putwords(0, self.thread_head)
        self.callbacks = dict(callbacks)
        self.sites = sites
        self.visits = visits
        self.uc.hook_add(UC_HOOK_CODE, self.intercept)

    def intercept(self, uc, address, size, data):
        if address in self.sites:
            self.visits[address] += 1
        spec = self.callbacks.get(address)
        if spec is None:
            return
        callback, pop_bytes = spec
        stack = uc.reg_read(UC_X86_REG_ESP)
        resume, = self.words(stack, 1)
        result = callback(self, stack + 4)
        if result is not None:
            uc.reg_write(UC_X86_REG_EAX, result & 0xffffffff)
        uc.reg_write(UC_X86_REG_ESP, stack + 4 + pop_bytes)
        uc.reg_write(UC_X86_REG_EIP, resume)

    def read(self, address, size):
        return bytes(self.uc.mem_read(address, size))

    def put(self, address, data):
        self.uc.mem_write(address, data)

    def words(self, address, count):
        return struct.unpack(f"<{count}I", self.read(address, count * 4))

    def putwords(self, address, *values):
        self.put(address, struct.pack(f"<{len(values)}I", *(v & 0xffffffff for v in values)))

    def execute(self, entry, *args, ecx=0, until_callback=False):
        self.putwords(self.stack, self.stop, *args)
        self.uc.reg_write(UC_X86_REG_ECX, ecx)
        self.uc.reg_write(UC_X86_REG_ESP, self.stack)
        self.uc.reg_write(UC_X86_REG_EFLAGS, 2)
        self.uc.emu_start(entry, self.stop, count=100_000)
        if not until_callback:
            assert self.uc.reg_read(UC_X86_REG_EIP) == self.stop, hex(entry)
        return self.uc.reg_read(UC_X86_REG_EAX)


def replay_scenarios(image, expected, verify):
    """Check exact per-site counts across fresh fixtures used by one suite."""
    visits = Counter()

    def fixture(callbacks=()):
        return CallbackFixture(image, expected, visits, callbacks)

    verify(fixture)
    assert visits == expected, (verify.__name__, visits, expected)
    return visits
