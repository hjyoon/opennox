"""Exercise THNG callback lookup, argument forwarding and numeric conversion in GAME.EXE."""

import json

import hashlib
import sys
from pathlib import Path

from unicorn import UcError, UC_ERR_READ_UNMAPPED
from unicorn.x86_const import UC_X86_REG_EIP

from game_exe_x86 import OriginalX86


def read_string(vm, address):
    return bytes(vm.cpu.mem_read(address, 96)).split(b"\0")[0]


def check_numbers(vm):
    text, output = vm.data, vm.data + 1024
    cases = [
        (b"41", [41, 8, 9]),
        (b"18446744073709551616", [0, 8, 9]),
        (b" 1 -2 2147483648", [1, 0xFFFFFFFE, 0x80000000]),
        (b"4294967296 0 5", [0, 0, 5]),
        (b"\t-2147483649+3\f-4!", [0x7FFFFFFF, 3, 0xFFFFFFFC]),
        (b"1 2xxx 3", [1, 2, 9]),
        (b"x 2 3", [7, 8, 9]),
        (b"0x10 2", [0, 8, 9]),
    ]
    for raw, expected in cases:
        for address, n in ((0x536580, 3), (0x536600, 1)):
            vm.cpu.mem_write(text, raw + b"\0")
            vm.write(output, 7, 8, 9)
            assert vm.run(address, text, output) == 1
            got = vm.read(output, 3)
            assert got == expected[:n] + [7, 8, 9][n:], (hex(address), raw, got)


def check_arguments(vm):
    text, record, output = vm.data, vm.data + 1024, vm.data + 4096
    vm.write(record + 0xB0, output)
    for raw, expected in (
        (b"  12\t34  -9", [12, 0xFFFFFFF7]),
        (b"1\t -2x 3", [1, 0xFFFFFFFE]),
        (b"x 4294967297", [0, 1]),
        (b"\n15  \t-2", [15, 0xFFFFFFFE]),
    ):
        vm.cpu.mem_write(text, raw + b"\0")
        assert vm.run(0x5368C0, text, record) == 1
        assert vm.read(output, 2) == expected, raw

    def sound():
        tokens.append(read_string(vm, vm.arg(0)))
        vm.ret(len(tokens))

    vm.callbacks[0x40AF50] = sound
    for raw, expected in (
        (b"  A\tB  C D", [b"A\tB", b"C"]),
        (b"A\nB C\r", [b"A\nB", b"C\r"]),
        (b"A", [b"A"]),
        (b"   ", []),
    ):
        tokens = []
        vm.cpu.mem_write(text, raw + b"\0")
        vm.write(output + 0x24, 7, 8)
        assert vm.run(0x5365B0, text, output) == 1
        assert tokens == expected, (raw, tokens)
        assert vm.read(output + 0x24, 2) == [1, 2][:len(tokens)] + [7, 8][len(tokens):]


def check_callbacks(vm):
    text, record, allocated = vm.data, vm.data + 1024, vm.data + 4096
    table = {}
    allocations, parsed = [], []

    def allocate():
        allocations.append((vm.arg(0), vm.arg(1)))
        vm.ret(allocated)

    def capture():
        parsed.append((read_string(vm, vm.arg(0)), vm.arg(1)))
        vm.ret(1)

    vm.callbacks[0x4041D0] = allocate
    args = b" \talpha\tbeta  gamma\xc2\xa0delta "
    for kind, entry, base, stride, dest, count in (
        ("CREATE", 0x536830, 0x5C99A8, 12, 0xD8, 10),
        ("XFER", 0x5360A0, 0x5C8B48, 8, 0xD4, 28),
        ("INIT", 0x536930, 0x5C9AD8, 16, 0xAC, 21),
        ("UPDATE", 0x536620, 0x5C8FF8, 16, 0xBC, 58),
    ):
        names = table[kind] = {}
        slot = record + dest
        for i in range(count):
            row = base + i * stride
            ptr, handler = vm.read(row, 2)
            name = read_string(vm, ptr)
            names[name.decode("ascii")] = bool(handler)
            size, parser = vm.read(row + 8, 2) if stride == 16 else (0, 0)
            if parser:
                vm.callbacks[parser] = capture
            for token in (name, name.swapcase(), name + b"\xc2\xa0suffix"):
                allocations.clear()
                parsed.clear()
                vm.cpu.mem_write(text, b"\r\n " + token + b"\t" + args + b"\0")
                prior = [0xABC, 0xDEF, 0x123]
                vm.write(slot, *prior)
                result = vm.run(entry, record, 0, text)
                found = token == name
                assert result == int(found or kind != "XFER"), (token, result)
                want = prior.copy()
                if found:
                    want[0] = handler
                    if stride == 16:
                        want[2] = size
                        if size:
                            want[1] = allocated
                got = vm.read(slot, 3)
                assert got == want, (token, got, want)
                assert allocations == ([(1, size)] if found and size else []), (token, allocations)
                dest_arg = record if kind == "INIT" else allocated
                assert parsed == ([(args, dest_arg)] if found and size and parser else []), (token, parsed)
        assert vm.read(base + count * stride) == [0]
    return table


def check_empty_names(vm):
    for entry, comparison in (
        (0x536830, 0x53685D), (0x5360A0, 0x5360CD), (0x5363F0, 0x53642E),
        (0x536930, 0x53696E), (0x536620, 0x53665E),
    ):
        vm.cpu.mem_write(vm.data, b" \r\t\n\0")
        try:
            vm.run(entry, vm.data + 1024, 0, vm.data)
        except UcError as exc:
            assert exc.errno == UC_ERR_READ_UNMAPPED
            assert vm.cpu.reg_read(UC_X86_REG_EIP) == comparison, hex(entry)
        else:
            raise AssertionError(hex(entry))


def check(vm):
    # Supply CRT thread-local storage. The original strtok and sscanf run unmodified.
    vm.callbacks[0x4027FC] = lambda: vm.ret(vm.data + 0x2000)
    check_numbers(vm)
    check_arguments(vm)
    table = check_callbacks(vm)
    check_empty_names(vm)
    print(json.dumps(table, indent=2))


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    check(OriginalX86(image, {}))
