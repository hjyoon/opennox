import hashlib
from pathlib import Path
import runpy
import struct
import unittest

from capstone import Cs, CS_ARCH_X86, CS_MODE_32


finder = runpy.run_path(str(Path(__file__).with_name("find-game-exe-function-entries.py")))
callback_push = finder["immediate_callback_push"]


class SpatialCallbackArgumentTest(unittest.TestCase):
    def callback_site(self, code, argument, branch_targets=(), mapped_data=()):
        base = 0x00402000
        data = bytes.fromhex(code)
        disassembler = Cs(CS_ARCH_X86, CS_MODE_32)
        disassembler.detail = True
        previous = {
            insn.address + insn.size: insn
            for insn in disassembler.disasm(data, base)
        }
        push = callback_push(
            argument, base + len(data), previous, {base + offset for offset in branch_targets}, mapped_data,
        )
        return push.address - base if push is not None else None

    def test_uses_the_callback_argument_instead_of_the_context(self):
        # push context; push callback; lea eax, [ebp-16]; push eax
        self.assertEqual(self.callback_site("68 20 10 40 00 68 60 B3 53 00 8D 45 F0 50", 1), 5)

    def test_counts_the_reserved_x87_radius_slot(self):
        # push callback; fld [ebp+8]; sub esp, 4; fstp [esp]; push eax
        self.assertEqual(self.callback_site("68 60 B3 53 00 D9 45 08 83 EC 04 D9 1C 24 50", 2), 0)

    def test_does_not_use_an_overwritten_callback_slot(self):
        # push callback; fstp [esp]; push eax
        self.assertIsNone(self.callback_site("68 60 B3 53 00 D9 1C 24 50", 1))

    def test_does_not_cross_a_branch_into_the_argument_setup(self):
        self.assertIsNone(self.callback_site("68 60 B3 53 00 50", 1, (5,)))

    def test_does_not_follow_an_unrecognised_stack_adjustment(self):
        # push callback; add esp, 4; push eax
        self.assertIsNone(self.callback_site("68 60 B3 53 00 83 C4 04 50", 1))

    def test_allows_a_store_outside_the_callback_slot(self):
        # push callback; push eax; mov [esp+36], 2048
        self.assertEqual(self.callback_site("68 60 B3 53 00 50 C7 44 24 24 00 08 00 00", 1), 0)

    def test_does_not_skip_a_partial_store_to_the_callback_slot(self):
        # push callback; push eax; mov byte ptr [esp+5], 0
        self.assertIsNone(self.callback_site("68 60 B3 53 00 50 C6 44 24 05 00", 1))

    def test_allows_a_store_to_mapped_original_data(self):
        # push callback; push eax; mov dword ptr [0x833c48], 0
        code = "68 60 B3 53 00 50 C7 05 48 3C 83 00 00 00 00 00"
        self.assertEqual(self.callback_site(code, 1, mapped_data=((0x830000, 0x840000),)), 0)
        self.assertIsNone(self.callback_site(code, 1))


class CodeImage:
    def __init__(self, base, code):
        self.entry = base
        self.iat_start = self.iat_end = 0
        self.data = code.ljust(0x1000, b"\xcc")
        self.sections = [finder["Section"](".text", base, len(self.data), 0, True, len(self.data))]

    def section(self, start, size=1):
        return next((section for section in self.sections if section.contains(start, size)), None)

    def read(self, start, size):
        section = self.section(start, size)
        if section is None:
            return None
        offset = section.offset + start - section.start
        return self.data[offset:offset + size]


class FunctionPointerArgumentTest(unittest.TestCase):
    def callbacks(self, callee, args, source="comparison_callbacks"):
        base = 0x00566000
        code = b"".join(b"\x50" if value is None else b"\x68" + struct.pack("<I", value) for value in args)
        code += b"\xe8" + struct.pack("<i", callee - (base + len(code) + 5)) + b"\xc3"
        manifest = {
            "data": [],
            "functions": [{
                "name": "caller",
                "address": f"0x{base:08X}",
                "size": len(code),
                "sha256": hashlib.sha256(code).hexdigest(),
            }],
        }
        entries = finder["EntrySearch"](CodeImage(base, code), manifest).report()["entries"]
        return {
            row["address"]: row["references"][source]
            for row in entries if source in row["references"]
        }

    def test_uses_the_fourth_sort_and_fifth_search_arguments(self):
        comparator = 0x00566700
        records = 0x00566800
        key = 0x00566900
        want = {"0x00566700": ["0x00566000"]}
        self.assertEqual(self.callbacks(0x56624F, (comparator, 8, 3, records)), want)
        self.assertEqual(self.callbacks(0x56641D, (comparator, 8, 3, records, key)), want)

    def test_omits_a_comparator_passed_through_a_register(self):
        self.assertEqual(self.callbacks(0x56641D, (None, 8, 3, 0x00566800, 0x00566900)), {})

    def test_uses_only_the_last_argument_of_the_window_constructor(self):
        args = (0x00566700, 40, 200, 4, 12, 1, 0x00566800)
        self.assertEqual(self.callbacks(0x46C3E0, args, "window_constructor_callbacks"),
                         {"0x00566700": ["0x00566000"]})

    def test_uses_the_first_argument_of_the_sprite_data_reader_setter(self):
        self.assertEqual(self.callbacks(0x47D5B0, (0x00566700,), "render_source_callbacks"),
                         {"0x00566700": ["0x00566000"]})


class CRTFunctionRangeTest(unittest.TestCase):
    base = 0x00402000
    data = 0x00587000

    def scan(self, begin, end, imported=False):
        code = b"\x68" + struct.pack("<I", end)
        code += b"\x50" if begin is None else b"\x68" + struct.pack("<I", begin)
        code += b"\xe8" + struct.pack("<i", finder["CRT_FUNCTION_RANGE"] - (self.base + len(code) + 5)) + b"\xc3"
        image = CodeImage(self.base, code)
        raw = struct.pack("<5I", 0, self.base + 0x100, 0, self.base + 0x200, self.base + 0x300)
        image.sections.append(finder["Section"](".data", self.data, len(raw), len(image.data), False, len(raw)))
        image.data += raw
        if imported:
            image.iat_start, image.iat_end = self.data, self.data + 4
        manifest = {"data": [], "functions": [{"name": "initializer", "address": f"0x{self.base:08X}",
                                              "size": len(code), "sha256": hashlib.sha256(code).hexdigest()}]}
        report = finder["EntrySearch"](image, manifest).report()
        return {row["address"]: row["references"]["crt_range_callbacks"] for row in report["entries"]
                if "crt_range_callbacks" in row["references"]}

    def test_uses_the_half_open_data_range_and_skips_null_entries(self):
        self.assertEqual(self.scan(self.data, self.data + 16),
                         {"0x00402100": ["0x00587004"], "0x00402200": ["0x0058700C"]})

    def test_requires_two_immediate_bounded_data_addresses(self):
        for start, limit in ((None, self.data + 16), (self.data + 16, self.data),
                             (self.data, self.data + 24), (self.base, self.base + 16)):
            with self.subTest(start=start, limit=limit):
                self.assertEqual(self.scan(start, limit), {})
        self.assertEqual(self.scan(self.data, self.data + 16, imported=True), {})


class GlobalCallbackTest(unittest.TestCase):
    base = 0x00402000
    data = 0x00713000

    def store(self, slot, target):
        return b"\xc7\x05" + struct.pack("<II", slot, target)

    def scan(self, code, writable=True, imported=False, initialized=None, reference="global_callbacks"):
        image = CodeImage(self.base, code)
        raw = b"" if initialized is None else struct.pack("<I", initialized)
        image.sections.append(finder["Section"](".data", self.data, len(raw), len(image.data), False, 0x100, writable))
        image.data += raw
        if imported:
            image.iat_start, image.iat_end = self.data, self.data + 4
        manifest = {
            "data": [],
            "functions": [{
                "name": "callback_caller",
                "address": f"0x{self.base:08X}",
                "size": len(code),
                "sha256": hashlib.sha256(code).hexdigest(),
            }],
        }
        report = finder["EntrySearch"](image, manifest).report()
        callbacks = {
            row["address"]: row["references"][reference]
            for row in report["entries"] if reference in row["references"]
        }
        return callbacks, report["unresolved_indirect_sites"]

    def test_collects_alternatives_for_an_indirect_branch_slot(self):
        code = self.store(self.data, self.base + 0x100)
        code += self.store(self.data, self.base + 0x200)
        code += self.store(self.data + 4, self.base + 0x300)
        code += b"\xff\x15" + struct.pack("<I", self.data) + b"\xc3"
        callbacks, unresolved = self.scan(code)
        self.assertEqual(callbacks, {"0x00402100": ["0x00402000"], "0x00402200": ["0x0040200A"]})
        self.assertEqual(unresolved, {"0x0040201E": "call"})

    def test_omits_imports_and_read_only_data(self):
        code = self.store(self.data, self.base + 0x100)
        code += b"\xff\x25" + struct.pack("<I", self.data)
        self.assertEqual(self.scan(code, imported=True), ({}, {}))
        self.assertEqual(self.scan(code, writable=False), ({}, {"0x0040200A": "jmp"}))

    def test_follows_a_slot_loaded_and_copied_between_registers(self):
        code = self.store(self.data, self.base + 0x100)
        code += b"\x8b\x0d" + struct.pack("<I", self.data)
        code += b"\x89\xca\x6a\x01\xff\xd2\xc3"  # mov edx, ecx; push 1; call edx; ret
        self.assertEqual(self.scan(code), ({"0x00402100": ["0x00402000"]}, {"0x00402014": "call"}))

    def test_stops_when_a_partial_register_write_replaces_part_of_the_pointer(self):
        code = self.store(self.data, self.base + 0x100)
        code += b"\x8b\x0d" + struct.pack("<I", self.data)
        code += b"\xb5\x01\xff\xd1\xc3"  # mov ch, 1; call ecx; ret
        self.assertEqual(self.scan(code), ({}, {"0x00402012": "call"}))

    def test_stops_when_a_branch_can_bypass_the_load(self):
        code = self.store(self.data, self.base + 0x100)
        code += b"\x75\x06\x8b\x0d" + struct.pack("<I", self.data)
        code += b"\xff\xd1\xc3"  # call ecx; ret
        self.assertEqual(self.scan(code), ({}, {"0x00402012": "call"}))

    def test_collects_the_executable_pointer_initialized_in_the_file(self):
        code = b"\xff\x15" + struct.pack("<I", self.data) + b"\xc3"
        kwargs = {"initialized": self.base + 0x100, "reference": "initial_global_callbacks"}
        self.assertEqual(self.scan(code, **kwargs), ({"0x00402100": ["0x00713000"]}, {"0x00402000": "call"}))
        self.assertEqual(self.scan(code, imported=True, **kwargs), ({}, {}))


class SealedSwitchTest(unittest.TestCase):
    def test_uses_the_verified_first_index_of_copy_tables(self):
        decode = Cs(CS_ARCH_X86, CS_MODE_32)
        decode.detail = True
        targets = (0x405350, 0x40537C)
        for site, base, start in ((0x40532D, 0x405340, 0x405344), (0x4054A2, 0x405570, 0x405554)):
            with self.subTest(site=site):
                code = b"\xff\x24\x85" + struct.pack("<I", base)
                jump, = decode.disasm(code, site)
                resolved = finder["switch_destinations"](
                    CodeImage(site, code), jump, {}, {start: targets}, lambda dest: dest in targets,
                )
                self.assertEqual(resolved, targets)


if __name__ == "__main__":
    unittest.main()
