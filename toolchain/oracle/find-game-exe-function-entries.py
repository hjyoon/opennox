#!/usr/bin/env python3
"""Find potential GAME.EXE function entries from verified original code and data."""
import argparse
from bisect import bisect_left, bisect_right
from collections import defaultdict
from dataclasses import dataclass
from functools import lru_cache
import hashlib
import json
from pathlib import Path
import struct

from capstone import Cs, CS_ARCH_X86, CS_MODE_32, CS_GRP_CALL, CS_GRP_JUMP, CS_GRP_RET
from capstone.x86_const import X86_OP_IMM, X86_OP_MEM, X86_OP_REG, X86_REG_ESP

WINDOW_CALLBACK_COUNTS = {
    0x46B070: 1,
    0x46B2C0: 1,
    0x46B300: 1,
    0x46B340: 1,
    0x46B430: 3,
}
CRT_FUNCTION_RANGE = 0x40382A
# Each index is zero-based in the original cdecl argument list.
FUNCTION_POINTER_ARGUMENTS = {
    0x43DE40: ("main_loop_callbacks", 0),
    0x46C3E0: ("window_constructor_callbacks", 6),
    0x47D5B0: ("render_source_callbacks", 0),
    0x48A210: ("display_mode_callbacks", 0),
    0x4B0640: ("movie_completion_callbacks", 0),
    0x517B70: ("spatial_callbacks", 1),  # Single grid cell
    0x517C10: ("spatial_callbacks", 1),  # Objects in a rectangle
    0x517DC0: ("spatial_callbacks", 1),  # Missiles in a rectangle
    0x517ED0: ("spatial_callbacks", 1),  # Objects and missiles in a rectangle
    0x517F00: ("spatial_callbacks", 1),  # Secret walls in a rectangle
    0x517F90: ("spatial_callbacks", 2),  # Objects in a circle
    0x518040: ("spatial_callbacks", 2),  # Objects intersecting a circle
    0x518170: ("spatial_callbacks", 2),  # Missiles in a circle
    0x56624F: ("comparison_callbacks", 3),  # Sort fixed-width records
    0x56641D: ("comparison_callbacks", 4),  # Binary search of fixed-width records
}
REGISTER_OPERATIONS = {"add", "and", "dec", "inc", "lea", "mov", "movsx", "movzx", "or", "sub", "xor"}
NO_STACK_WRITES = {"fadd", "fdiv", "fild", "fld", "fmul", "fsub", "nop"}
LOW_BYTE_REGISTERS = {"eax": "al", "ebx": "bl", "ecx": "cl", "edx": "dl"}
REGISTER_PARTS = {
    "eax": {"eax", "ax", "al", "ah"},
    "ebx": {"ebx", "bx", "bl", "bh"},
    "ecx": {"ecx", "cx", "cl", "ch"},
    "edx": {"edx", "dx", "dl", "dh"},
    "esi": {"esi", "si"},
    "edi": {"edi", "di"},
    "ebp": {"ebp", "bp"},
    "esp": {"esp", "sp"},
}
# The verified byte-copy routine indexes some of its tables from a biased base.
SEALED_TABLE_FIRST_INDEX = {
    0x40532D: 1,
    0x405334: -4,
    0x4054A2: -7,
    0x4054BD: 1,
}


def address(value):
    return f"0x{value:08X}"


@dataclass(frozen=True)
class Section:
    name: str
    start: int
    size: int
    offset: int
    executable: bool
    mapped_size: int
    writable: bool = False

    def contains(self, start, size):
        return self.start <= start and start + size <= self.start + self.size


class PE32:
    def __init__(self, data):
        self.data = data
        header, = struct.unpack_from("<I", data, 0x3C)
        if data[:2] != b"MZ" or data[header:header + 4] != b"PE\0\0":
            raise ValueError("expected a PE image")
        machine, section_count, _, _, _, optional_size, _ = struct.unpack_from("<HHIIIHH", data, header + 4)
        optional = header + 24
        magic, = struct.unpack_from("<H", data, optional)
        if machine != 0x14C or magic != 0x10B or optional_size < 96:
            raise ValueError("expected an I386 PE32 image")

        self.base, = struct.unpack_from("<I", data, optional + 28)
        entry, = struct.unpack_from("<I", data, optional + 16)
        self.entry = self.base + entry
        count, = struct.unpack_from("<I", data, optional + 92)
        self.iat_start = self.iat_end = 0
        if count >= 13 and optional_size >= 96 + 8 * 13:
            rva, size = struct.unpack_from("<II", data, optional + 96 + 8 * 12)
            if rva and size:
                self.iat_start = self.base + rva
                self.iat_end = self.iat_start + size

        self.sections = []
        for index in range(section_count):
            start = optional + optional_size + 40 * index
            name, virtual_size, rva, raw_size, offset = struct.unpack_from("<8sIIII", data, start)
            flags, = struct.unpack_from("<I", data, start + 36)
            if offset + raw_size > len(data):
                raise ValueError("truncated PE section")
            mapped_size = virtual_size or raw_size
            self.sections.append(Section(
                name.rstrip(b"\0").decode("ascii"), self.base + rva,
                min(raw_size, mapped_size), offset, bool(flags & 0x20000000), mapped_size,
                bool(flags & 0x80000000),
            ))

    def section(self, start, size=1):
        return next((section for section in self.sections if section.contains(start, size)), None)

    def read(self, start, size):
        section = self.section(start, size)
        if section is None:
            return None
        offset = section.offset + start - section.start
        return self.data[offset:offset + size]


def merge_intervals(intervals):
    merged = []
    for start, end in sorted(intervals):
        if merged and start <= merged[-1][1]:
            merged[-1] = (merged[-1][0], max(merged[-1][1], end))
        else:
            merged.append((start, end))
    return merged


def immediate(insn):
    if insn.operands and insn.operands[0].type == X86_OP_IMM:
        return insn.operands[0].imm & 0xFFFFFFFF
    return None


def absolute_memory_address(operand):
    if operand.type != X86_OP_MEM:
        return None
    memory = operand.mem
    if memory.base or memory.index or memory.segment:
        return None
    return memory.disp & 0xFFFFFFFF


def register_loaded_slot(branch, previous, branch_targets):
    """Find the absolute slot loaded into a branch register on one path."""
    operand = branch.operands[0]
    if operand.type != X86_OP_REG or operand.size != 4:
        return None
    register, site = operand.reg, branch.address
    for _ in range(16):
        if site in branch_targets:
            return None
        prior = previous.get(site)
        if (prior is None or prior.group(CS_GRP_CALL) or prior.group(CS_GRP_RET) or
                prior.mnemonic in ("jmp", "int", "int3", "ud2")):
            return None
        site = prior.address
        if prior.mnemonic == "mov":
            dest, source = prior.operands
            if dest.type == X86_OP_REG and dest.reg == register and source.size == 4:
                if source.type == X86_OP_REG:
                    register = source.reg
                    continue
                return absolute_memory_address(source)
        parts = REGISTER_PARTS.get(branch.reg_name(register), ())
        if any(prior.reg_name(written) in parts for written in prior.regs_access()[1]):
            return None
    return None


def immediate_callback_push(argument, site, previous, branch_targets, mapped_data):
    """Find a callback argument pushed on one decoded path to a cdecl call."""
    for _ in range(16):
        if site in branch_targets:
            return None
        insn = previous.get(site)
        if insn is None:
            return None
        site = insn.address
        if insn.mnemonic == "push" and insn.operands[0].size == 4:
            if argument == 0:
                return insn if insn.bytes[0] == 0x68 else None
            argument -= 1
            continue
        if insn.mnemonic in NO_STACK_WRITES:
            continue

        dest = insn.operands[0] if insn.operands else None
        if insn.mnemonic in ("mov", "fst", "fstp") and dest.type == X86_OP_MEM:
            memory = dest.mem
            if memory.index or memory.segment:
                return None
            start, end = memory.disp, memory.disp + dest.size
            if memory.base == X86_REG_ESP:
                slot = argument * 4
                if start < slot + 4 and slot < end:
                    return None
            elif memory.base or not any(lo <= start and end <= hi for lo, hi in mapped_data):
                return None
            continue
        if insn.mnemonic not in REGISTER_OPERATIONS or dest.type != X86_OP_REG or dest.size != 4:
            return None
        if dest.reg != X86_REG_ESP:
            continue
        if insn.mnemonic != "sub":
            return None
        size = insn.operands[1]
        if size.type != X86_OP_IMM or size.imm != 4:
            return None
        # Some radius values are written by the x87 store into a reserved slot.
        if argument == 0:
            return None
        argument -= 1
    return None


def range_bytes(image, record, executable):
    start = int(record["address"], 16)
    size = record["size"]
    section = image.section(start, size)
    data = image.read(start, size)
    if size <= 0 or section is None or section.executable != executable:
        raise ValueError(f"{record['name']} is outside its expected PE section")
    if hashlib.sha256(data).hexdigest() != record["sha256"]:
        raise ValueError(f"{record['name']} at {address(start)} has a range hash mismatch")
    return start, data


def callback_sites(image, start, data, record):
    stride = record["callback_table_stride"]
    offsets = record.get("callback_table_offsets") or [4]
    if stride < 8 or stride % 4 or len(data) < 2 * stride or len(data) % stride or any(
        offset < 4 or offset % 4 or offset + 4 > stride for offset in offsets
    ):
        raise ValueError(f"{record['name']} has invalid callback table rows")
    terminator = data[-stride:]
    if record.get("callback_table_name_terminated"):
        if any(struct.unpack_from("<I", terminator, offset)[0] for offset in [0, *offsets]):
            raise ValueError(f"{record['name']} has an invalid null-name callback terminator")
    elif any(terminator):
        raise ValueError(f"{record['name']} is not a terminated original callback table")
    for row in range(0, len(data) - stride, stride):
        name, = struct.unpack_from("<I", data, row)
        section = image.section(name)
        if section is None or section.executable or image.read(name, 1) == b"\0":
            raise ValueError(f"{record['name']} has an invalid callback name pointer")
        for offset in offsets:
            callback, = struct.unpack_from("<I", data, row + offset)
            if callback:
                yield callback, start + row + offset


def switch_destinations(image, jump, previous, sealed_tables, inside_code):
    operand = jump.operands[0]
    if operand.type != X86_OP_MEM:
        return ()
    table = operand.mem
    if table.base or table.segment or not table.index or table.scale != 4:
        return ()
    first = SEALED_TABLE_FIRST_INDEX.get(jump.address, 0)
    table_start = (table.disp + 4 * first) & 0xFFFFFFFF
    destinations = sealed_tables.get(table_start, ())
    if destinations and all(inside_code(dest) for dest in destinations):
        return destinations

    index = table.index
    lookup = previous.get(jump.address)
    selector = None
    guard = lookup
    if lookup is not None and lookup.mnemonic in ("mov", "movzx"):
        dest, src = lookup.operands
        if (dest.type != X86_OP_REG or src.type != X86_OP_MEM or src.size != 1 or
                not src.mem.base or src.mem.index or src.mem.segment):
            return ()
        guard = previous.get(lookup.address)
        if lookup.mnemonic == "mov":
            if LOW_BYTE_REGISTERS.get(lookup.reg_name(index)) != lookup.reg_name(dest.reg):
                return ()
            if guard is None or guard.mnemonic != "xor" or any(
                op.type != X86_OP_REG or op.reg != index for op in guard.operands
            ):
                return ()
            guard = previous.get(guard.address)
        elif dest.reg != index:
            return ()
        index = src.mem.base
        selector = src.mem.disp

    if guard is None or guard.mnemonic not in ("ja", "jae"):
        return ()
    compare = previous.get(guard.address)
    if compare is None or compare.mnemonic != "cmp":
        return ()
    left, right = compare.operands
    if left.type != X86_OP_REG or left.reg != index or right.type != X86_OP_IMM:
        return ()
    count = right.imm + int(guard.mnemonic == "ja")
    if not 2 <= count <= 256:
        return ()

    if selector is not None:
        choices = image.read(selector, count)
        if choices is None:
            return ()
        table_count = max(choices) + 1
    else:
        table_count = count
    data = image.read(table.disp, 4 * table_count)
    if data is None:
        return ()

    destinations = struct.unpack(f"<{table_count}I", data)
    for dest in destinations:
        if (not inside_code(dest) or table.disp <= dest < table.disp + len(data) or
                (selector is not None and selector <= dest < selector + count)):
            return ()
    return destinations


class EntrySearch:
    def __init__(self, image, manifest):
        self.image = image
        self.disassembler = Cs(CS_ARCH_X86, CS_MODE_32)
        self.disassembler.detail = True
        self.entries = defaultdict(lambda: defaultdict(set))
        self.names = defaultdict(list)
        self.code = []
        self.sealed_tables = {}
        self.switches = set()
        self.indirect = {}
        self.indirect_slots = set()
        self.callback_stores = {}
        self.jumps = defaultdict(set)
        self.mapped_data = [
            (section.start, section.start + section.mapped_size)
            for section in image.sections if not section.executable
        ]
        self.writable_data = [
            (section.start, section.start + section.mapped_size)
            for section in image.sections if section.writable and not section.executable
        ]
        ranges, callback_tables = [], []
        for record in manifest["data"]:
            executable = record.get("executable_section", False)
            start, data = range_bytes(image, record, executable)
            if executable:
                ranges.append((start, start + len(data)))
                if len(data) % 4 == 0 and 8 <= len(data) <= 1024:
                    self.sealed_tables[start] = struct.unpack(f"<{len(data) // 4}I", data)
            if "callback_table_stride" in record:
                callback_tables.append((start, data, record))
        self.data_ranges = merge_intervals(ranges)
        self.data_starts = [start for start, _ in self.data_ranges]

        for record in manifest["functions"]:
            start, data = range_bytes(image, record, True)
            self.code.append((start, start + len(data)))
            self.names[start].append(record["name"])
            if site := record.get("direct_call_site"):
                call = self.instruction(int(site, 16))
                if (call is None or call.bytes[0] != 0xE8 or immediate(call) != start or
                        start == call.address + call.size or self.touches_data(call.address, call.address + call.size)):
                    raise ValueError(f"{record['name']} has an invalid declared call site")
                self.add_entry(start, "direct_calls", int(site, 16))
            if site := record.get("tail_jump_site"):
                jump = self.instruction(int(site, 16))
                if (jump is None or jump.bytes[0] != 0xE9 or immediate(jump) != start or
                        start == jump.address + jump.size or self.touches_data(jump.address, jump.address + jump.size)):
                    raise ValueError(f"{record['name']} has an invalid declared tail jump site")
                self.add_entry(start, "tail_jumps", int(site, 16))
            if registration := record.get("window_callback_registration"):
                if not self.verify_window_callback(start, registration):
                    raise ValueError(f"{record['name']} has an invalid declared window callback")
                self.add_entry(start, "window_callbacks", int(registration["push_site"], 16))
        for start, data, record in callback_tables:
            for destination, site in callback_sites(image, start, data, record):
                if not self.add_entry(destination, "table_callbacks", site):
                    raise ValueError(f"{record['name']} has a callback outside original code")
        if not self.add_entry(image.entry, "pe_entry", image.entry):
            raise ValueError("PE entry point is outside original code")

    def touches_data(self, start, end):
        index = bisect_left(self.data_starts, end) - 1
        return index >= 0 and start < self.data_ranges[index][1]

    def add_entry(self, destination, source, site):
        section = self.image.section(destination)
        if section is None or not section.executable or self.touches_data(destination, destination + 1):
            return False
        self.entries[destination][source].add(site)
        return True

    @lru_cache(maxsize=16384)
    def instruction(self, va):
        section = self.image.section(va)
        if section is None or not section.executable:
            return None
        size = min(15, section.start + section.size - va)
        return next(self.disassembler.disasm(self.image.read(va, size), va, count=1), None)

    def verify_window_callback(self, destination, registration):
        push_site = int(registration["push_site"], 16)
        call_site = int(registration["call_site"], 16)
        if not 6 <= call_site - push_site <= 20 or self.touches_data(push_site, call_site + 5):
            return False
        call = self.instruction(call_site)
        push = self.instruction(push_site)
        if (call is None or call.bytes[0] != 0xE8 or push is None or push.bytes[0] != 0x68 or
                immediate(push) != destination):
            return False
        limit = WINDOW_CALLBACK_COUNTS.get(immediate(call), 0)
        cursor = push_site + push.size
        count = 0
        while cursor < call_site and count < limit:
            arg = self.instruction(cursor)
            if arg is None or arg.mnemonic != "push":
                return False
            cursor += arg.size
            count += 1
        return count > 0 and cursor == call_site

    def add_window_callbacks(self, destination, site, previous, branch_targets):
        arguments = []
        for _ in range(WINDOW_CALLBACK_COUNTS[destination] + 1):
            push = previous.get(site)
            if push is None or push.mnemonic != "push":
                return
            arguments.append(push)
            site = push.address
        if any(push.address in branch_targets for push in arguments[:-1]):
            return
        for push in arguments[1:]:
            if push.bytes[0] == 0x68:
                self.add_entry(immediate(push), "window_callbacks", push.address)

    def add_crt_range_callbacks(self, site, previous, branch_targets):
        begin = immediate_callback_push(0, site, previous, branch_targets, self.mapped_data)
        end = immediate_callback_push(1, site, previous, branch_targets, self.mapped_data)
        if begin is None or end is None:
            return
        start, limit = immediate(begin), immediate(end)
        size = limit - start
        if size <= 0 or size % 4:
            return
        section = self.image.section(start, size)
        if (section is None or section.executable or
                (start < self.image.iat_end and self.image.iat_start < limit)):
            return
        slots = struct.iter_unpack("<I", self.image.read(start, size))
        for index, (destination,) in enumerate(slots):
            if destination:
                self.add_entry(destination, "crt_range_callbacks", start + index * 4)

    def indirect_site(self, insn, previous, branch_targets):
        operand = insn.operands[0]
        slot = absolute_memory_address(operand)
        if slot is None:
            slot = register_loaded_slot(insn, previous, branch_targets)
        if slot is not None:
            if self.image.iat_start <= slot < self.image.iat_end:
                return
            if operand.size == 4:
                self.indirect_slots.add(slot)
        self.indirect[insn.address] = insn.mnemonic

    def record_callback_store(self, insn):
        destination, value = insn.operands
        if destination.size != 4 or value.type != X86_OP_IMM:
            return
        slot = absolute_memory_address(destination)
        if slot is None or not any(lo <= slot and slot + 4 <= hi for lo, hi in self.writable_data):
            return
        self.callback_stores[insn.address] = (slot, value.imm & 0xFFFFFFFF)

    def walk(self, start, end):
        def inside_code(va):
            return start <= va < end and not self.touches_data(va, va + 1)

        pending, reached, previous = [start], {}, {}
        branch_targets = set()
        while pending:
            va = pending.pop()
            if va in reached or not inside_code(va):
                continue
            insn = self.instruction(va)
            if insn is None:
                continue
            following = va + insn.size
            if following > end or self.touches_data(va, following):
                continue
            reached[va] = insn
            previous[following] = None if following in previous else insn
            if insn.group(CS_GRP_RET) or insn.mnemonic in ("int3", "ud2"):
                continue
            if insn.group(CS_GRP_JUMP):
                dest = immediate(insn)
                if dest is not None:
                    if inside_code(dest):
                        pending.append(dest)
                        branch_targets.add(dest)
                    elif insn.mnemonic == "jmp":
                        section = self.image.section(dest)
                        if section is not None and section.executable and not self.touches_data(dest, dest + 1):
                            self.jumps[dest].add(va)
                elif insn.mnemonic == "jmp":
                    destinations = switch_destinations(self.image, insn, previous, self.sealed_tables, inside_code)
                    if destinations:
                        self.switches.add(va)
                        pending.extend(destinations)
                        branch_targets.update(destinations)
                if insn.mnemonic == "jmp":
                    continue
            pending.append(following)

        for va, insn in reached.items():
            if insn.mnemonic == "mov":
                self.record_callback_store(insn)
            if insn.mnemonic == "jmp" and immediate(insn) is None and va not in self.switches:
                self.indirect_site(insn, previous, branch_targets)
            if not insn.group(CS_GRP_CALL):
                continue
            dest = immediate(insn)
            if dest is None:
                self.indirect_site(insn, previous, branch_targets)
            elif insn.bytes[0] == 0xE8 and dest != va + insn.size:
                self.add_entry(dest, "direct_calls", va)
                if dest in WINDOW_CALLBACK_COUNTS:
                    self.add_window_callbacks(dest, va, previous, branch_targets)
                if dest == CRT_FUNCTION_RANGE:
                    self.add_crt_range_callbacks(va, previous, branch_targets)
                if pointer := FUNCTION_POINTER_ARGUMENTS.get(dest):
                    source, argument = pointer
                    push = immediate_callback_push(argument, va, previous, branch_targets, self.mapped_data)
                    if push is not None:
                        self.add_entry(immediate(push), source, push.address)

    def report(self):
        for start, end in self.code:
            self.walk(start, end)
        for slot in self.indirect_slots:
            section = self.image.section(slot, 4)
            if section is not None and not section.executable:
                destination, = struct.unpack("<I", self.image.read(slot, 4))
                self.add_entry(destination, "initial_global_callbacks", slot)
        for site, (slot, target) in self.callback_stores.items():
            if slot in self.indirect_slots:
                self.add_entry(target, "global_callbacks", site)
        code_and_data = merge_intervals(self.code + self.data_ranges)
        starts = [start for start, _ in code_and_data]
        entries = []
        for va, proofs in sorted(self.entries.items()):
            index = bisect_right(starts, va) - 1
            covered = index >= 0 and va < code_and_data[index][1]
            entries.append({
                "address": address(va),
                "registered_names": self.names.get(va, []),
                "in_registered_range": covered,
                "references": {kind: [address(site) for site in sorted(sites)] for kind, sites in sorted(proofs.items())},
            })
        return {
            "entries": entries,
            "possible_tail_entries": {
                address(dest): [address(site) for site in sorted(sites)]
                for dest, sites in sorted(self.jumps.items())
                if dest not in self.entries and dest not in self.names
            },
            "unresolved_indirect_sites": {
                address(site): kind for site, kind in sorted(self.indirect.items()) if site not in self.switches
            },
            "resolved_switches": [address(site) for site in sorted(self.switches)],
        }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--exe", required=True, type=Path, help="private original GAME.EXE")
    parser.add_argument("--manifest", type=Path, default=Path(__file__).with_name("game-exe-functions.json"))
    parser.add_argument("--json", type=Path, help="write the address report to this path")
    args = parser.parse_args()

    try:
        original, catalog = args.exe.read_bytes(), args.manifest.read_bytes()
        manifest = json.loads(catalog)
        digest = hashlib.sha256(original).hexdigest()
        if manifest["schema"] != "opennox-game-exe-code-v2" or digest != manifest["file_sha256"]:
            raise ValueError("manifest schema or original GAME.EXE SHA-256 mismatch")
        image = PE32(original)
        if int(manifest["image_base"], 16) != image.base:
            raise ValueError("manifest image base does not match GAME.EXE")
        report = EntrySearch(image, manifest).report()
        report["game_exe_sha256"] = digest
        report["manifest_sha256"] = hashlib.sha256(catalog).hexdigest()
        if args.json:
            with args.json.open("x") as output:
                json.dump(report, output, indent=2)
                output.write("\n")
    except (KeyError, ValueError, OSError, struct.error) as exc:
        parser.exit(1, f"{exc}\n")

    entries = report["entries"]
    unregistered = [row for row in entries if not row["registered_names"]]
    print(f"Referenced entry addresses: {len(entries)} ({len(unregistered)} with no registered start)")
    print(f"Referenced addresses with a registered start: {len(entries) - len(unregistered)}/{len(entries)}")
    print(f"Spatial callback addresses: {sum('spatial_callbacks' in row['references'] for row in entries)}")
    print(f"Comparator callback addresses: {sum('comparison_callbacks' in row['references'] for row in entries)}")
    print(f"Global callback addresses: {sum('global_callbacks' in row['references'] for row in entries)}")
    print(f"Initialized global callback addresses: {sum('initial_global_callbacks' in row['references'] for row in entries)}")
    print(f"CRT function range callbacks: {sum('crt_range_callbacks' in row['references'] for row in entries)}")
    print(f"Unregistered addresses within other verified ranges: {sum(r['in_registered_range'] for r in unregistered)}")
    print(f"Other jump destinations requiring entry review: {len(report['possible_tail_entries'])}")
    print(f"Resolved switches: {len(report['resolved_switches'])}")
    print(f"Indirect sites without a resolved target: {len(report['unresolved_indirect_sites'])}")


if __name__ == "__main__":
    main()
