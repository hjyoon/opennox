import hashlib
import json
from pathlib import Path
import runpy
import struct
import unittest
from unittest.mock import patch

from capstone import Cs, CS_ARCH_X86, CS_MODE_32


finder = runpy.run_path(str(Path(__file__).with_name("find-game-exe-function-entries.py")))
callback_push = finder["immediate_callback_push"]


class CatalogNamingTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.catalog = json.loads(Path(__file__).with_name("game-exe-functions.json").read_bytes())

    def test_code_range_names_end_with_their_start_address(self):
        invalid = []
        for row in self.catalog["functions"] + self.catalog["jump_continuations"]:
            prefix, separator, suffix = row["name"].rpartition("_")
            expected = f"{int(row['address'], 16):X}"
            if not prefix or not separator or suffix.upper().removeprefix("0X").lstrip("0") != expected:
                invalid.append((row["address"], row["name"]))
        self.assertEqual(invalid, [])

    def test_repeated_verification_uses_the_same_range_record(self):
        for kind in ("functions", "data"):
            with self.subTest(kind=kind):
                seen = set()
                duplicates = []
                for row in self.catalog[kind]:
                    key = (row["address"], row["size"])
                    if key in seen:
                        duplicates.append((key, row["name"]))
                    seen.add(key)
                self.assertEqual(duplicates, [])


class SpatialCallbackArgumentTest(unittest.TestCase):
    def callback_site(self, code, argument, branch_targets=(), mapped_data=(), frame_local_size=0):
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
            frame_local_size,
        )
        return push.address - base if push is not None else None

    def test_uses_the_callback_argument_instead_of_the_context(self):
        # push context; push callback; lea eax, [ebp-16]; push eax
        self.assertEqual(self.callback_site("68 20 10 40 00 68 60 B3 53 00 8D 45 F0 50", 1), 5)

    def test_recovers_callback_across_long_rectangle_setup(self):
        # The callback is pushed before the rectangle and visitor state.
        setup = "68 60 B3 53 00 " + "8D 45 F0 " * 19 + "50"
        self.assertEqual(self.callback_site(setup, 1), 0)
        self.assertIsNone(self.callback_site(setup, 1, branch_targets=(8,)))
        self.assertIsNone(self.callback_site(setup + " C6 44 24 05 00", 1))

    def test_counts_the_reserved_x87_radius_slot(self):
        # push callback; fld [ebp+8]; sub esp, 4; fstp [esp]; push eax
        self.assertEqual(self.callback_site("68 60 B3 53 00 D9 45 08 83 EC 04 D9 1C 24 50", 2), 0)

    def test_reads_past_reverse_subtraction_in_viewport_setup(self):
        # The viewport width is loaded into CX before building the x87 bounds.
        setup = "DB 45 F8 D8 28 D9 5C 24 08 50"
        self.assertEqual(self.callback_site("68 60 B3 53 00 66 8B 48 0A " + setup, 1), 0)
        self.assertIsNone(self.callback_site("68 60 B3 53 00 66 89 C4 " + setup, 1))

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

    def test_follows_a_conditional_register_set_between_pushes(self):
        # push callback; sete dl; push edx; push 25
        self.assertEqual(self.callback_site("68 20 E0 44 00 0F 94 C2 52 6A 19", 2), 0)

    def test_does_not_follow_a_conditional_write_into_the_callback_slot(self):
        # push callback; sete [esp]; push edx; push 25
        self.assertIsNone(self.callback_site("68 20 E0 44 00 0F 94 04 24 52 6A 19", 2))

    def test_reads_past_a_store_to_a_verified_frame_local(self):
        # push callback; push eax; mov [ebp-36], edx
        code = "68 60 B3 53 00 50 89 55 DC"
        self.assertEqual(self.callback_site(code, 1, frame_local_size=36), 0)
        self.assertIsNone(self.callback_site(code, 1))

    def test_requires_a_store_wholly_inside_the_frame_locals(self):
        # The write starts inside the frame and ends in its saved EBP slot.
        code = "68 60 B3 53 00 50 89 55 FE"
        self.assertIsNone(self.callback_site(code, 1, frame_local_size=36))

    def test_does_not_follow_stores_across_a_frame_pointer_change(self):
        # push callback; push eax; mov ebp, esp; mov [ebp-4], edx
        code = "68 60 B3 53 00 50 89 E5 89 55 FC"
        self.assertIsNone(self.callback_site(code, 1, frame_local_size=36))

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


class OptionsAudioCheckboxDispatchTest(unittest.TestCase):
    def report(self, *, resource=b"Options.wnd", control=361, key=0x1C, field=0x174,
               cached=True, guarded=True, sealed=True):
        base, handler, file, slot = 0x410000, 0x410100, 0x410200, 0x7141B4
        registration = base + 15
        initializer = b"\x68" + struct.pack("<I", handler) + b"\x68" + struct.pack("<I", file)
        initializer += b"\xe8" + struct.pack("<i", 0x4A0AD0 - registration)
        initializer += b"\x68" + struct.pack("<I", control) + b"\x50"
        initializer += b"\xe8" + struct.pack("<i", 0x46B0C0 - (registration + 11))
        initializer += b"\x83\xc4\x08\xa3" + struct.pack("<I", slot) + b"\xc3"
        dispatch = b"\x8b\x0d" + struct.pack("<I", slot if cached else slot + 4)
        dispatch += b"\x8b\x81" + struct.pack("<I", field) + b"\x85\xc0"
        dispatch += (b"\x74\x0c" if guarded else b"\x75\x0c") + bytes((0x6A, 2, 0x6A, key))
        dispatch += b"\x6a\x15\x51\xff\xd0\x83\xc4\x10\xc3"
        code = (initializer.ljust(handler - base, b"\xcc") + dispatch).ljust(file - base, b"\xcc")
        image = CodeImage(base, code + resource + b"\0")
        ranges = [(start, start + len(payload), hashlib.sha256(payload).hexdigest())
                  for start, payload in ((base, initializer), (handler, dispatch))]
        manifest = {"data": [], "functions": [
            {"name": f"fixture_{start:X}", "address": f"0x{start:08X}", "size": end - start, "sha256": digest}
            for start, end, digest in ranges
        ]}
        init_window, handler_window = ranges
        if not sealed:
            handler_window = (handler, handler + len(dispatch), "0" * 64)
        windows = {"main_menu": (init_window, handler_window, base + 5, (registration,))}
        with patch.dict(finder["OPTIONS_AUDIO_CHECKBOX_SCREENS"], windows, clear=True):
            return finder["EntrySearch"](image, manifest).report()

    def test_connects_cached_checkbox_and_guarded_input_dispatch(self):
        site = "0x00410117"
        report = self.report()
        self.assertEqual(report["options_audio_checkbox_dispatches"], {site: {
            "screen": "main_menu", "resource": "Options.wnd", "control_id": 361,
            "window_slot": "0x007141B4", "child_lookup": "0x00410015", "slot_store": "0x0041001D",
            "window_field_offset": 0x174, "key_event": {"event": 0x15, "key": 0x1C, "press": 2},
        }})
        self.assertEqual(report["unresolved_indirect_contexts"][site], ["options_audio_checkbox_dispatches"])
        self.assertEqual(report["unresolved_indirect_sites"][site], "call")

    def test_requires_reviewed_window_lookup_and_enter_dispatch(self):
        for variant in ({"resource": b"Other.wnd"}, {"control": 364}, {"key": 0x39}, {"field": 0x178},
                        {"cached": False}, {"guarded": False}, {"sealed": False}):
            with self.subTest(variant=variant):
                self.assertEqual(self.report(**variant)["options_audio_checkbox_dispatches"], {})


class MenuAnimationDispatchTest(unittest.TestCase):
    def test_requires_the_reviewed_saved_continuation_field(self):
        start, slot = 0x410000, 0x69F0B8
        for field, valid in ((0x34, True), (0x38, False)):
            with self.subTest(field=field):
                code = b"\xa1" + struct.pack("<I", slot) + b"\x8b\x70" + bytes((field,)) + b"\xff\xd6\xc3"
                digest = hashlib.sha256(code).hexdigest()
                manifest = {"data": [], "functions": [{
                    "name": "finish_menu", "address": "0x00410000", "size": len(code), "sha256": digest,
                }]}
                window = (start, start + len(code), digest)
                proof = {start + 8: (window, 0x34, start + 5, slot)}
                with patch.dict(finder["MENU_ANIMATION_DISPATCH_PROOFS"], proof, clear=True):
                    report = finder["EntrySearch"](CodeImage(start, code), manifest).report()
                expected = {"0x00410008": {
                    "phase": "after_slide_out", "routine": "0x00410000", "animation_field_offset": 0x34,
                    "animation_slot": "0x0069F0B8", "callback_load": "0x00410005",
                }} if valid else {}
                self.assertEqual(report["menu_animation_dispatches"], expected)
                self.assertEqual(report["unresolved_indirect_contexts"], {site: ["menu_animation_dispatches"] for site in expected})


class IteratorVisitorDispatchTest(unittest.TestCase):
    def test_records_the_argument_origin_for_each_direct_caller(self):
        start, caller, callback = 0x410000, 0x410040, 0x410080
        iterator = b"\x53\x8b\x5c\x24\x08\x52\x51\xff\xd3\x83\xc4\x08\x5b\xc3"
        context = b"\x68" + struct.pack("<I", callback + 1)
        known_argument = b"\x68" + struct.pack("<I", callback)

        def call_iterator(site):
            return b"\xe8" + struct.pack("<i", start - site - 5) + b"\x83\xc4\x08"

        first = context + known_argument + call_iterator(caller + 10)
        second_site = caller + len(first) + len(context) + 1
        callers = first + context + b"\x50" + call_iterator(second_site) + b"\xc3"
        code = (iterator.ljust(caller - start, b"\xcc") + callers).ljust(callback - start, b"\xcc")
        image = CodeImage(start, code + b"\xc3\xc3")
        manifest = {"data": [], "functions": [
            {"name": name, "address": f"0x{address:08X}", "size": len(body), "sha256": hashlib.sha256(body).hexdigest()}
            for name, address, body in (("iterator", start, iterator), ("caller", caller, callers))
        ]}
        proof = {start: (
            start + len(iterator), hashlib.sha256(iterator).hexdigest(), 0,
            ((start + 7, start + 1, 4, "fixture_visitor"),),
        )}
        with patch.dict(finder["VISITOR_ARGUMENT_DISPATCHES"], proof, clear=True), \
                patch.dict(finder["FUNCTION_POINTER_ARGUMENTS"], {start: ("map_wall_callbacks", 0)}):
            report = finder["EntrySearch"](image, manifest).report()
        self.assertEqual(report["iterator_visitor_callers"], {
            "0x0041004A": {"iterator": "0x00410000", "callback_argument": 0, "origins": [
                {"push": "0x00410045", "target": "0x00410080"},
            ]},
            f"0x{second_site:08X}": {"iterator": "0x00410000", "callback_argument": 0, "origins": []},
        })

    def test_requires_the_reviewed_callback_argument_and_two_word_call(self):
        start, load, site = 0x410000, 0x410004, 0x41000A
        for offset, call_register, valid in ((0x14, 0xD3, True), (0x18, 0xD3, False), (0x14, 0xD5, False)):
            with self.subTest(offset=offset, call_register=call_register):
                code = b"\x83\xec\x08\x53\x8b\x5c\x24" + bytes((offset,))
                code += b"\x52\x51\xff" + bytes((call_register,)) + b"\x83\xc4\x08\x5b\x83\xc4\x08\xc3"
                digest = hashlib.sha256(code).hexdigest()
                manifest = {"data": [], "functions": [{
                    "name": "iterator", "address": f"0x{start:08X}", "size": len(code), "sha256": digest,
                }]}
                proof = {start: (start + len(code), digest, 1, ((site, load, 12, "fixture_visitor"),))}
                with patch.dict(finder["VISITOR_ARGUMENT_DISPATCHES"], proof, clear=True):
                    report = finder["EntrySearch"](CodeImage(start, code), manifest).report()
                expected = {"0x0041000A": {
                    "visitor": "fixture_visitor", "iterator": "0x00410000", "callback_argument": 1,
                    "callback_load": "0x00410004",
                }} if valid else {}
                self.assertEqual(report["iterator_visitor_dispatches"], expected)
                self.assertEqual(report["unresolved_indirect_contexts"], {
                    call: ["iterator_visitor_dispatches"] for call in expected
                })

    def script_group_report(self, stack_store, *, skip_visitor=False, sealed=True):
        start, visitor, lookup = 0x510000, 0x510200, 0x57C0A0
        code = b"\x75\x07" if skip_visitor else b""
        code += b"\x6a\x00\x68" + struct.pack("<I", visitor)  # Context and visitor.
        code += b"\x6a\x02\x50\x89\x74\x24" + bytes((stack_store,))  # Kind, lookup ID, and stack local.
        code += b"\xe8" + struct.pack("<i", lookup - (start + len(code) + 5)) + b"\x83\xc4\x04\x50"
        code += b"\xe8" + struct.pack("<i", 0x502670 - (start + len(code) + 5)) + b"\x83\xc4\x10\xc3"
        image = CodeImage(start, code)
        lookup_body = b"\x31\xc0\xc3"
        image.sections.append(finder["Section"](".text", lookup, len(lookup_body), len(image.data), True, len(lookup_body)))
        image.data += lookup_body
        lookup_window = (lookup, lookup + len(lookup_body), hashlib.sha256(lookup_body).hexdigest() if sealed else "0" * 64)
        manifest = {"data": [], "functions": [{
            "name": "visit_group", "address": f"0x{start:08X}", "size": len(code), "sha256": hashlib.sha256(code).hexdigest(),
        }]}
        config = finder["EntrySearch"].script_group_visitor_push.__globals__
        with patch.dict(config, {"SCRIPT_GROUP_LOOKUP_WINDOW": lookup_window}):
            report = finder["EntrySearch"](image, manifest).report()
        return {
            row["address"]: row["references"]["script_group_visitor_callbacks"]
            for row in report["entries"] if "script_group_visitor_callbacks" in row["references"]
        }

    def test_follows_only_preserved_group_visitors_across_the_lookup(self):
        self.assertEqual(self.script_group_report(0x1C), {"0x00510200": ["0x00510002"]})
        self.assertEqual(self.script_group_report(8), {})
        self.assertEqual(self.script_group_report(0x1C, skip_visitor=True), {})
        self.assertEqual(self.script_group_report(0x1C, sealed=False), {})


class IteratorCallbackArgumentTest(unittest.TestCase):
    def test_uses_the_callback_argument_instead_of_the_context(self):
        start = 0x00410000
        actual, context = start + 0x100, start + 0x200
        pushes = b"\x68" + struct.pack("<I", context) + b"\x68" + struct.pack("<I", actual)
        for iterator, source, extra in (
            (0x00410640, "map_wall_callbacks", b""),
            (0x0040F0F0, "world_update_packet_callbacks", b"\x6a\x03"),
        ):
            with self.subTest(source=source):
                code = pushes + extra
                code += b"\xe8" + struct.pack("<i", iterator - (start + len(code) + 5)) + b"\xc3"
                manifest = {"data": [], "functions": [{
                    "name": "call_iterator", "address": "0x00410000",
                    "size": len(code), "sha256": hashlib.sha256(code).hexdigest(),
                }]}
                report = finder["EntrySearch"](CodeImage(start, code), manifest).report()
                callbacks = {
                    row["address"]: row["references"][source]
                    for row in report["entries"] if source in row["references"]
                }
                self.assertEqual(callbacks, {"0x00410100": ["0x00410005"]})


class DirectDrawSurfaceCallbackTest(unittest.TestCase):
    def test_requires_the_reviewed_vtable_slot_and_live_callback_argument(self):
        start, site = 0x48AE80, 0x48AEBA
        callback = start + 0x80
        cases = (
            (b"\xff\x52\x24", b"", True),
            (b"\xff\x52\x28", b"", False),
            (b"\xff\x52\x24", b"\x89\x44\x24\x08", False),  # Overwrite the callback.
        )
        for call, store, found in cases:
            with self.subTest(call=call, store=store):
                setup = b"\x68" + struct.pack("<I", callback) + b"\x51\x50" + store
                code = b"\x90" * (site - start - len(setup)) + setup + call + b"\xc3"
                manifest = {"data": [], "functions": [{
                    "name": "enumerate_back_buffers",
                    "address": f"0x{start:08X}",
                    "size": len(code),
                    "sha256": hashlib.sha256(code).hexdigest(),
                }]}
                entries = finder["EntrySearch"](CodeImage(start, code), manifest).report()["entries"]
                targets = {r["address"] for r in entries if "directdraw_surface_callbacks" in r["references"]}
                self.assertEqual(targets, {f"0x{callback:08X}"} if found else set())


class IndexedCallbackTableTest(unittest.TestCase):
    def test_reads_both_indexed_slots_including_the_last_row(self):
        record = {"name": "lifecycle", "callback_table_stride": 8, "callback_table_indexed": True,
                  "callback_table_offsets": [0, 4]}
        data = struct.pack("<6I", 0, 0, 0x401000, 0, 0, 0x401010)
        entries = list(finder["callback_sites"](None, 0x595B78, data, record))
        self.assertEqual(entries, [(0x401000, 0x595B80), (0x401010, 0x595B8C)])
        with self.assertRaisesRegex(ValueError, "null-name terminator"):
            list(finder["callback_sites"](None, 0x595B78, data, {
                **record, "callback_table_name_terminated": True,
            }))

    def test_reports_calls_with_a_verified_table_base_and_four_byte_index(self):
        base, table = 0x402000, 0x5C308C
        content = struct.pack("<2I", base + 0x20, base + 0x24)
        record = {
            "name": "builtin_table", "address": f"0x{table:08X}", "size": len(content),
            "sha256": hashlib.sha256(content).hexdigest(),
            "callback_table_stride": 4, "callback_table_indexed": True,
        }
        cases = (
            ("ff 14 8d", table, True),        # call [ecx*4 + table]
            ("ff 14 8d", table + 4, False),   # a different base
            ("ff 14 cd", table, False),       # scale 8
            ("ff 24 8d", table, False),       # jmp
            ("64 ff 14 8d", table, False),    # fs override
        )
        for opcode, displacement, match in cases:
            with self.subTest(opcode=opcode, displacement=displacement):
                code = bytes.fromhex(opcode) + struct.pack("<I", displacement) + b"\xc3"
                image = CodeImage(base, code)
                image.sections.append(finder["Section"](
                    ".data", table, len(content), len(image.data), False, len(content), True,
                ))
                image.data += content
                caller = {
                    "name": "caller", "address": f"0x{base:08X}", "size": len(code),
                    "sha256": hashlib.sha256(code).hexdigest(),
                }
                manifest = {"functions": [caller], "data": [record]}
                report = finder["EntrySearch"](image, manifest).report()
                expected = {"0x00402000": {"table": "0x005C308C", "slots": 2}} if match else {}
                self.assertEqual(report["indexed_callback_calls"], expected)
                self.assertEqual(report["unresolved_indirect_sites"], {
                    "0x00402000": "jmp" if opcode.startswith("ff 24") else "call",
                })
                if match:
                    unregistered = finder["EntrySearch"](image, {**manifest, "data": []}).report()
                    self.assertEqual(unregistered["indexed_callback_calls"], {})

    def test_recognizes_shifted_index_for_direct_and_loaded_callback_fields(self):
        base, table = 0x402000, 0x5BFEC8
        content = struct.pack("<8I", base + 0x20, base + 0x24, 0, 0, base + 0x28, base + 0x2c, 0, 0)
        record = {
            "name": "actions", "address": f"0x{table:08X}", "size": len(content),
            "sha256": hashlib.sha256(content).hexdigest(), "callback_table_stride": 16,
            "callback_table_indexed": True, "callback_table_offsets": [0, 4],
        }
        direct = b"\x56\xff\x91" + struct.pack("<I", table + 4)
        loaded = b"\x8b\x81" + struct.pack("<I", table) + b"\x56\xff\xd0"
        for prefix, sequence, call_offset, field in (
            (b"\xc1\xe1\x04", direct, 1, 4),
            (b"\xc1\xe1\x04", loaded, 7, 0),
            (b"\xc1\xe1\x03", direct, 1, None),
            (b"\xc1\xe1\x04\x89\xd1", direct, 1, None),
            (b"\xc1\xe1\x04", direct[:3] + struct.pack("<I", table + 8), 1, None),
        ):
            with self.subTest(prefix=prefix, sequence=sequence):
                code = prefix + sequence + b"\xc3"
                image = CodeImage(base, code)
                image.sections.append(finder["Section"](
                    ".data", table, len(content), len(image.data), False, len(content), True,
                ))
                image.data += content
                caller = {
                    "name": "dispatch_action", "address": f"0x{base:08X}", "size": len(code),
                    "sha256": hashlib.sha256(code).hexdigest(),
                }
                report = finder["EntrySearch"](image, {"functions": [caller], "data": [record]}).report()
                site = f"0x{base + len(prefix) + call_offset:08X}"
                expected = {} if field is None else {
                    site: {"table": "0x005BFEC8", "slots": 2, "stride": 16, "field_offset": field},
                }
                self.assertEqual(report["indexed_callback_calls"], expected)
                self.assertEqual(report["unresolved_indirect_sites"], {site: "call"})

    def test_reports_monster_action_targets_only_for_the_reviewed_call_and_table_slot(self):
        base, table, rows = 0x402000, 0x5BFEC8, 3
        code = b"\xc1\xe1\x04\x56\xff\x91" + struct.pack("<I", table + 4) + b"\xc3"
        site = base + 4
        digest = hashlib.sha256(code).hexdigest()
        first_target, last_target = base + len(code), base + len(code) + 1
        content = struct.pack("<12I", 0, first_target, 0, 0, 0, 0, 0, 0, 0, last_target, 0, 0)
        image = CodeImage(base, code + b"\xc3\xc3")
        image.sections.append(finder["Section"](".data", table, len(content), len(image.data), False, len(content), True))
        image.data += content
        caller = {"name": "tick_action", "address": finder["address"](base), "size": len(code), "sha256": digest}
        record = {
            "name": "actions", "address": finder["address"](table), "size": len(content),
            "sha256": hashlib.sha256(content).hexdigest(), "callback_table_stride": 16,
            "callback_table_indexed": True, "callback_table_offsets": [0, 4, 8, 12],
        }
        search_class = finder["EntrySearch"]
        globals_ = search_class.report_monster_action_dispatches.__globals__
        expected = {finder["address"](site): {
            "table": finder["address"](table), "slots": rows, "stride": 16, "field_offset": 4,
            "phase": "update", "arguments": ["monster"],
            "targets_by_action": {"0": finder["address"](first_target), "2": finder["address"](last_target)},
        }}
        for field, window_digest, data, valid in (
            (4, digest, [record], True),
            (8, digest, [record], False),
            (4, "0" * 64, [record], False),
            (4, digest, [], False),
        ):
            with self.subTest(field=field, window_digest=window_digest, has_table=bool(data)), patch.dict(globals_, {
                "MONSTER_ACTION_TABLE": (table, 16, rows),
                "MONSTER_ACTION_DISPATCHES": {site: ("update", field, (base, base + len(code), window_digest))},
            }):
                report = search_class(image, {"functions": [caller], "data": data}).report()
                self.assertEqual(report["monster_action_dispatches"], expected if valid else {})
                self.assertEqual(report["unresolved_indirect_sites"], {finder["address"](site): "call"})

    def test_recognizes_named_twelve_byte_rows_through_lea_and_sib_scaling(self):
        base, table = 0x402000, 0x594A08
        labels = table + 36
        data = struct.pack("<9I", labels, 2, base + 0x30, labels + 2, 3, base + 0x34, 0, 0, 0)
        record = {
            "name": "save_sections", "address": finder["address"](table), "size": len(data),
            "sha256": hashlib.sha256(data).hexdigest(), "callback_table_stride": 12,
            "callback_table_offsets": [8],
        }
        multiply = b"\x8d\x0c\x49"  # lea ecx, [ecx + ecx*2]
        for prefix, matches in (
            (multiply, True),
            (b"", False),
            (b"\x8d\x0c\x52", False),  # lea ecx, [edx + edx*2]
            (b"\x74\x03" + multiply, False),  # A branch can bypass the LEA.
        ):
            with self.subTest(prefix=prefix):
                call = b"\xff\x14\x8d" + struct.pack("<I", table + 8)
                code = prefix + b"\x56" + call + b"\xc3"
                image = CodeImage(base, code)
                section = data + b"a\x00b\x00"
                image.sections.append(finder["Section"](
                    ".data", table, len(section), len(image.data), False, len(section), True,
                ))
                image.data += section
                caller = {
                    "name": "dispatch_save_section", "address": finder["address"](base), "size": len(code),
                    "sha256": hashlib.sha256(code).hexdigest(),
                }
                report = finder["EntrySearch"](image, {"functions": [caller], "data": [record]}).report()
                expected = {finder["address"](base + len(prefix) + 1): {
                    "table": finder["address"](table), "slots": 2, "stride": 12, "field_offset": 8,
                }} if matches else {}
                self.assertEqual(report["indexed_callback_calls"], expected)


class ConsoleCommandTableTest(unittest.TestCase):
    def setUp(self):
        self.base = 0x402000
        self.root = finder["CONSOLE_COMMAND_ROOT"]
        self.submenu = self.root + 0x60
        code = b"\xc3" * 0x40
        self.image = CodeImage(self.base, code)
        data = bytearray(0x100)
        root_rows = struct.pack("<18I", self.root + 0xB0, 0, 0, 0, self.submenu, 0,
                                self.root + 0xB4, 0, 0, 0, 0, self.base + 0x10, *([0] * 6))
        submenu_rows = struct.pack("<12I", self.root + 0xB8, 0, 0, 0, 0, self.base + 0x20, *([0] * 6))
        data[:len(root_rows)] = root_rows
        data[0x60:0x60 + len(submenu_rows)] = submenu_rows
        data[0xB0:0xBC] = "a\0b\0c\0".encode("utf-16-le")
        self.image.sections.append(finder["Section"](".data", self.root, len(data), len(self.image.data),
                                                     False, len(data), True))
        self.image.data += data
        self.records = [self.record("root", self.root, root_rows), self.record("submenu", self.submenu, submenu_rows)]
        self.proof = {self.base: (len(code), hashlib.sha256(code).hexdigest())}

    def record(self, name, start, data):
        return {"name": name, "address": f"0x{start:08X}", "size": len(data),
                "sha256": hashlib.sha256(data).hexdigest()}

    def test_collects_callbacks_without_registered_function_bodies(self):
        with patch.dict(finder["CONSOLE_COMMAND_PROOF_WINDOWS"], self.proof, clear=True):
            search = finder["EntrySearch"](self.image, {"data": self.records, "functions": []})
        self.assertEqual(search.entries[self.base + 0x10]["table_callbacks"], {self.root + 24 + 20})
        self.assertEqual(search.entries[self.base + 0x20]["table_callbacks"], {self.submenu + 20})
        self.assertNotIn(self.submenu, search.entries)
        self.assertEqual(dict(search.names), {})

    def test_requires_the_original_dispatcher(self):
        with self.assertRaisesRegex(ValueError, "original console dispatcher mismatch"):
            list(finder["console_command_callback_sites"](self.image, self.records))

    def test_requires_the_submenu_data_range(self):
        with patch.dict(finder["CONSOLE_COMMAND_PROOF_WINDOWS"], self.proof, clear=True):
            with self.assertRaisesRegex(ValueError, "unverified console command table"):
                list(finder["console_command_callback_sites"](self.image, self.records[:1]))


class SpellAcceptCallbackTest(unittest.TestCase):
    def test_requires_verified_switch_and_code_for_both_callback_routes(self):
        base = 0x402000
        immediate_effect, duration_effect = base + 0x100, base + 0x110
        code = (b"\xb8" + struct.pack("<I", immediate_effect) + b"\xeb\x06" +
                b"\x68" + struct.pack("<I", duration_effect) + b"\x90\xc3")
        expected = {
            immediate_effect: {"instant_spell_callbacks": {base}},
            duration_effect: {"duration_spell_callbacks": {base + 7}},
        }
        for scenario, effects in (
            ("verified", expected),
            ("unknown switch", {}),
            ("changed code", {}),
            ("other tail", {duration_effect: expected[duration_effect]}),
        ):
            with self.subTest(scenario=scenario):
                source = code if scenario != "changed code" else code[:-1] + b"\xcc"
                search = finder["EntrySearch"](CodeImage(base, source), {"functions": [], "data": []})
                destinations = (base,) * 78
                search.sealed_tables[base + 0x800] = destinations
                if scenario != "unknown switch":
                    search.switches[base - 4] = destinations
                proof = {
                    "SPELL_ACCEPT_START": base,
                    "SPELL_ACCEPT_END": base + len(code),
                    "SPELL_ACCEPT_HASH": hashlib.sha256(code).hexdigest(),
                    "SPELL_ACCEPT_SWITCH": base - 4,
                    "SPELL_ACCEPT_JUMP_TABLE": base + 0x800,
                    "SPELL_ACCEPT_INSTANT_SETUP": base + (12 if scenario == "other tail" else 13),
                    "SPELL_DURATION_CALLBACK_PUSHES": (base + 7,),
                }
                reached = {base + offset: search.instruction(base + offset) for offset in (0, 5, 7, 12, 13)}
                with patch.dict(search.record_spell_accept_callbacks.__func__.__globals__, proof):
                    search.record_spell_accept_callbacks(base, base + len(code), reached)
                self.assertEqual({va: dict(refs) for va, refs in search.entries.items() if va != base}, effects)

    def test_instant_dispatch_requires_the_verified_selector_and_register(self):
        base = 0x402000
        effect_case, other_case, target = base + 0x10, base + 0x20, base + 0x30
        destinations = (effect_case, other_case)
        selector = b"\x00\x01\x00"
        fmt = finder["address"]
        for scenario in ("verified", "changed selector", "invalid slot", "other register", "other table"):
            with self.subTest(scenario=scenario):
                slots = b"\x00\x01\x02" if scenario == "invalid slot" else selector
                digest = hashlib.sha256(slots if scenario != "changed selector" else b"\x00\x01\x01").hexdigest()
                call = b"\xff\xd1" if scenario == "other register" else b"\xff\xd0"
                search = finder["EntrySearch"](CodeImage(base, call + slots), {"functions": [], "data": []})
                search.indirect[base] = "call"
                search.sealed_tables[base + 0x90] = destinations
                search.switches[base + 0x80] = destinations if scenario != "other table" else destinations[::-1]
                search.entries[target]["instant_spell_callbacks"].add(effect_case)
                with patch.dict(search.report.__globals__, {
                    "SPELL_ACCEPT_INSTANT_CALL": base,
                    "SPELL_ACCEPT_SELECTOR_WINDOW": (base + 2, base + 5, digest),
                    "SPELL_ACCEPT_SWITCH": base + 0x80,
                    "SPELL_ACCEPT_JUMP_TABLE": base + 0x90,
                }):
                    report = search.report_instant_spell_dispatch()
                effect = {"case": fmt(effect_case), "target": fmt(target)}
                expected = {fmt(base): {
                    "callback": "apply_selected_instant_spell", "selector": fmt(base + 2),
                    "jump_table": fmt(base + 0x90), "spell_targets": {"1": effect, "3": effect},
                }}
                self.assertEqual(report, expected if scenario == "verified" else {})


class ExecutableSectionCoverageTest(unittest.TestCase):
    def test_overlapping_code_and_executable_data_count_once(self):
        base = 0x00402000
        image = CodeImage(base, bytes.fromhex("CC C3 90 90 90 90 90 90 90 90 AB 90 90 CC"))
        readonly = finder["Section"](".rdata", 0x00403000, 4, len(image.data), False, 4)
        image.sections.append(readonly)
        image.data += b"name"
        secondary = finder["Section"]("secondary", 0x00404000, 4, len(image.data), True, 16)
        image.sections.append(secondary)
        image.data += bytes.fromhex("C3 00 90 CC")

        def record(name, start, size, **fields):
            return {"name": name, "address": f"0x{start:08X}", "size": size,
                    "sha256": hashlib.sha256(image.read(start, size)).hexdigest(), **fields}

        view = record("instruction_data_view", base + 5, 5, executable_section=True)
        manifest = {
            "functions": [record("entry", base + 1, 5), record("overlap", base + 4, 4),
                          record("secondary_entry", secondary.start, 1)],
            "data": [view, record("table", base + 12, 2, executable_section=True),
                     record("readonly", readonly.start, readonly.size)],
        }
        read_views = {base + 5: (view["size"], view["sha256"])}
        with patch.dict(finder["EXECUTABLE_READ_VIEWS"], read_views, clear=True):
            sections = finder["EntrySearch"](image, manifest).report()["executable_section_coverage"]
        self.assertEqual(sections, [{
            "name": ".text", "start": "0x00402000", "end": "0x00403000",
            "bytes": 0x1000, "verified_bytes": 11,
            "gaps": [
                {"start": "0x00402000", "end": "0x00402001", "padding_bytes_only": True},
                {"start": "0x0040200A", "end": "0x0040200C", "padding_bytes_only": False},
                {"start": "0x0040200E", "end": "0x00403000", "padding_bytes_only": True},
            ],
        }, {
            "name": "secondary", "start": "0x00404000", "end": "0x00404004",
            "bytes": 4, "verified_bytes": 1,
            "gaps": [{"start": "0x00404001", "end": "0x00404004", "padding_bytes_only": True}],
        }])

    def test_missing_ranges_cover_the_whole_unregistered_section(self):
        image = CodeImage(0x00402000, b"\xc3")
        sections = finder["executable_section_coverage"](image, [])
        self.assertEqual(sections[0]["verified_bytes"], 0)
        self.assertEqual(sections[0]["gaps"], [{
            "start": "0x00402000", "end": "0x00403000", "padding_bytes_only": False,
        }])

    def test_registered_code_can_contain_undecoded_instructions(self):
        base = 0x00402000
        code = bytes.fromhex("EB 02 31 C0 C3")  # Jump over xor eax, eax to ret.
        manifest = {"functions": [{
            "name": "caller", "address": finder["address"](base), "size": len(code),
            "sha256": hashlib.sha256(code).hexdigest(),
        }], "data": []}
        report = finder["EntrySearch"](CodeImage(base, code), manifest).report()
        self.assertEqual(report["executable_section_coverage"][0]["verified_bytes"], 5)
        section = report["decoded_executable_section_coverage"][0]
        self.assertEqual(section["verified_bytes"], 3)
        self.assertEqual(section["gaps"][0], {
            "start": finder["address"](base + 2), "end": finder["address"](base + 4),
            "padding_bytes_only": False,
        })

    def test_conditional_target_is_reported_until_decoded_in_another_range(self):
        base = 0x00402000
        target = base + 4
        code = bytes.fromhex("74 02 C3 90 C3")
        caller = {"name": "caller", "address": finder["address"](base), "size": 3,
                  "sha256": hashlib.sha256(code[:3]).hexdigest()}
        continuation = {"name": "continuation", "address": finder["address"](target), "size": 1,
                        "sha256": hashlib.sha256(code[4:]).hexdigest()}
        image = CodeImage(base, code)
        for registered in (False, True):
            with self.subTest(registered=registered):
                manifest = {"functions": [caller, continuation] if registered else [caller], "data": []}
                report = finder["EntrySearch"](image, manifest).report()
                expected = {} if registered else {finder["address"](target): [finder["address"](base)]}
                self.assertEqual(report["undecoded_conditional_destinations"], expected)

    def test_alignment_uses_complete_identity_instructions(self):
        base = 0x00402000
        padding = bytes.fromhex("90 8B FF 8D 49 00 CC 8D 64 24 00 8D A4 24 00 00 00 00")
        for gap, expected in (
                (padding, True),
                (padding[:-1], False),
                (padding + b"\xc3", False),
                (bytes.fromhex("8D 49 04"), False),
                (bytes.fromhex("8D 64 24 04"), False),
                (bytes.fromhex("8B F8"), False)):
            with self.subTest(gap=gap):
                code = b"\xc3" + gap + b"\xc3"
                end = base + len(code)
                coverage = finder["executable_section_coverage"](CodeImage(base, code),
                                                                 [(base, base + 1), (end - 1, end)])
                entry = coverage[0]
                self.assertEqual(entry["verified_bytes"], 2)
                self.assertEqual(entry["gaps"][0], {
                    "start": f"0x{base + 1:08X}", "end": f"0x{end - 1:08X}",
                    "padding_bytes_only": expected,
                })


class FunctionPointerArgumentTest(unittest.TestCase):
    def call_report(self, callee, args):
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
        return finder["EntrySearch"](CodeImage(base, code), manifest).report()

    def callbacks(self, callee, args, source="comparison_callbacks"):
        return {
            row["address"]: row["references"][source]
            for row in self.call_report(callee, args)["entries"] if source in row["references"]
        }

    def test_window_loader_uses_only_the_window_procedure_argument(self):
        references = self.callbacks(0x4A0AD0, [0x00566200, 0x00566220], source="window_callbacks")
        self.assertEqual(references, {"0x00566200": ["0x00566000"]})

    def test_plasma_spline_uses_the_segment_emitter_and_not_its_context(self):
        pushed = [0x00566200 + 0x20 * i for i in range(8)]
        refs = self.callbacks(0x4BEDE0, pushed, source="plasma_segment_callbacks")
        self.assertEqual(refs, {"0x00566220": ["0x00566005"]})

    def test_quickbar_constructor_uses_only_the_event_and_draw_arguments(self):
        # Give the data and geometry arguments executable-looking values too.
        args = [0x00566200 + 0x20 * i for i in range(7)]
        references = self.callbacks(0x4601F0, args, source="window_callbacks")
        self.assertEqual(references, {
            "0x00566200": ["0x00566000"],
            "0x00566220": ["0x00566005"],
        })

    def test_uses_the_fourth_sort_and_fifth_search_arguments(self):
        comparator = 0x00566700
        records = 0x00566800
        key = 0x00566900
        want = {"0x00566700": ["0x00566000"]}
        self.assertEqual(self.callbacks(0x56624F, (comparator, 8, 3, records)), want)
        self.assertEqual(self.callbacks(0x56641D, (comparator, 8, 3, records, key)), want)

    def test_omits_a_comparator_passed_through_a_register(self):
        args = (None, 8, 3, 0x00566800, 0x00566900)
        self.assertEqual(self.callbacks(0x56641D, args), {})
        self.assertEqual(self.call_report(0x56641D, args)["crt_comparison_callers"], {
            "0x00566015": {"routine": "0x0056641D", "comparator_argument": 4, "origins": []},
        })

    def test_binds_the_comparator_to_its_original_call_site(self):
        args = (0x00566700, 8, 3, 0x00566800)
        self.assertEqual(self.call_report(0x56624F, args)["crt_comparison_callers"], {
            "0x00566014": {
                "routine": "0x0056624F",
                "comparator_argument": 3,
                "origins": [{"push": "0x00566000", "target": "0x00566700"}],
            },
        })

    def test_uses_the_hash_table_visitor_and_ignores_the_table_argument(self):
        source = "hash_table_visitor_callbacks"
        table, visitor = 0x00566800, 0x00566700
        self.assertEqual(self.callbacks(0x426600, (visitor, table), source), {"0x00566700": ["0x00566000"]})
        self.assertEqual(self.callbacks(0x426600, (None, table), source), {})

    def test_uses_the_crt_thread_start_routine(self):
        args = (0x00566800, 0, 0x00566700)
        self.assertEqual(self.callbacks(0x567C56, args, "crt_thread_callbacks"),
                         {"0x00566700": ["0x0056600A"]})

    def test_uses_the_crt_exit_callback_argument(self):
        self.assertEqual(self.callbacks(0x56777F, (0x00566700,), "crt_atexit_callbacks"),
                         {"0x00566700": ["0x00566000"]})

    def test_uses_only_the_last_argument_of_the_window_constructor(self):
        args = (0x00566700, 40, 200, 4, 12, 1, 0x00566800)
        self.assertEqual(self.callbacks(0x46C3E0, args, "window_constructor_callbacks"),
                         {"0x00566700": ["0x00566000"]})

    def test_uses_the_declared_idle_draw_and_particle_callback_arguments(self):
        callback = 0x00566700
        context = 0x00566800
        want = {"0x00566700": ["0x00566000"]}
        self.assertEqual(self.callbacks(0x43DE20, (callback,), "client_idle_draw_callbacks"), want)
        self.assertEqual(self.callbacks(0x49AB00, (context, callback, context), "drawable_rectangle_callbacks"),
                         {"0x00566700": ["0x00566005"]})
        self.assertEqual(self.callbacks(0x4AF690, (callback, context), "particle_sample_callbacks"), want)
        self.assertEqual(self.callbacks(0x4AFB60, (callback, context), "particle_update_callbacks"), want)
        self.assertEqual(self.callbacks(0x4AFB70, (callback, context), "particle_draw_callbacks"), want)
        self.assertEqual(self.callbacks(0x4AFCF0, (context, 1, context, callback), "particle_emitter_callbacks"),
                         {"0x00566700": ["0x0056600F"]})

    def test_uses_the_first_argument_of_the_sprite_data_reader_setter(self):
        self.assertEqual(self.callbacks(0x47D5B0, (0x00566700,), "render_source_callbacks"),
                         {"0x00566700": ["0x00566000"]})

    def test_uses_the_screenshot_callback_before_its_context(self):
        args = (0x00566800, 0x00566700, 0, 0, 1, 480, 640, 0, 0, 0x00566900)
        self.assertEqual(self.callbacks(0x46D750, args, "screenshot_capture_callbacks"),
                         {"0x00566700": ["0x00566005"]})


class CppExceptionCallbackTest(unittest.TestCase):
    base = 0x00566000
    handler = base + 0x100
    descriptor = 0x00584000
    table = descriptor + 32
    first = base + 0x200
    frame_chain = bytes.fromhex("64 A1 00 00 00 00 50 64 89 25 00 00 00 00")

    def callbacks(self, rows=None, magic=0x19930520, writable=False, handler_target=None, compact=False, inline=None):
        if rows is None:
            rows = ((-1, self.first), (0, self.first + 0x10))
        if handler_target is None:
            handler_target = finder["CRT_CPP_FRAME_HANDLER"]
        prefix, suffix = inline if inline is not None else (bytes.fromhex("55 8B EC 6A FF 68"), self.frame_chain)
        register = prefix + struct.pack("<I", self.handler) + suffix + bytes.fromhex("C3")
        if compact:
            register = bytes.fromhex("B8") + struct.pack("<I", self.handler)
            register += bytes.fromhex("E8") + struct.pack("<i", finder["CRT_REGISTER_EXCEPTION_FRAME"] - self.base - 10)
            register = register.ljust(24, bytes.fromhex("90")) + bytes.fromhex("C3")
        thunk = bytes.fromhex("B8") + struct.pack("<I", self.descriptor)
        thunk += bytes.fromhex("E9") + struct.pack("<i", handler_target - self.handler - 10)
        image = CodeImage(self.base, register.ljust(self.handler - self.base, bytes.fromhex("CC")) + thunk)
        info = struct.pack("<8I", magic, len(rows), self.table, 0, 0, 0, 0, 0)
        data = info + b"".join(struct.pack("<iI", *row) for row in rows)
        image.sections.append(
            finder["Section"](".rdata", self.descriptor, len(data), len(image.data), False, len(data), writable)
        )
        image.data += data
        manifest = {"data": [], "functions": [{"name": "cpp_caller", "address": f"0x{self.base:08X}",
                    "size": len(register), "sha256": hashlib.sha256(register).hexdigest()}]}
        entries = finder["EntrySearch"](image, manifest).report()["entries"]
        return {row["address"]: refs for row in entries
                if (refs := {k: sites for k, sites in row["references"].items() if k.startswith("cpp_")})}

    def test_links_handler_and_unwind_action_addresses(self):
        self.assertEqual(self.callbacks(), {
            "0x00566100": {"cpp_exception_handlers": ["0x00566005"]},
            "0x00566200": {"cpp_unwind_callbacks": ["0x00584024"]},
            "0x00566210": {"cpp_unwind_callbacks": ["0x0058402C"]},
        })

    def test_compact_frame_helper_registers_its_handler(self):
        entries = self.callbacks(compact=True)
        self.assertEqual(entries["0x00566100"], {"cpp_exception_handlers": ["0x00566000"]})
        self.assertEqual(entries["0x00566200"], {"cpp_unwind_callbacks": ["0x00584024"]})

    def test_inline_registration_without_an_ebp_prologue(self):
        entries = self.callbacks(inline=(bytes.fromhex("6A FF 68"), self.frame_chain))
        self.assertEqual(entries["0x00566100"], {"cpp_exception_handlers": ["0x00566002"]})
        self.assertEqual(entries["0x00566200"], {"cpp_unwind_callbacks": ["0x00584024"]})

    def test_inline_registration_with_an_early_frame_chain_load(self):
        prefix = bytes.fromhex("64 A1 00 00 00 00 6A FF 68")
        suffix = bytes.fromhex("50 8B 44 24 10 64 89 25 00 00 00 00")
        entries = self.callbacks(inline=(prefix, suffix))
        self.assertEqual(entries["0x00566100"], {"cpp_exception_handlers": ["0x00566008"]})
        self.assertEqual(entries["0x00566210"], {"cpp_unwind_callbacks": ["0x0058402C"]})

    def test_inline_handler_push_does_not_register_an_unrelated_frame(self):
        bad_chain = self.frame_chain[:-1] + bytes.fromhex("01")
        self.assertEqual(self.callbacks(inline=(bytes.fromhex("6A FF 68"), bad_chain)), {})

    def test_uses_the_throw_destructor_and_stops_at_the_throw(self):
        destructor = self.base + 0x200
        unreachable = self.base + 0x300
        code = bytes.fromhex("68") + struct.pack("<I", self.descriptor) + bytes.fromhex("50 E8")
        code += struct.pack("<i", finder["CRT_THROW_CPP_EXCEPTION"] - self.base - 11)
        code += bytes.fromhex("E8") + struct.pack("<i", unreachable - self.base - 16) + bytes.fromhex("C3")
        image = CodeImage(self.base, code)
        data = struct.pack("<4I", 0, destructor, 0, self.descriptor + 16) + bytes(4)
        image.sections.append(
            finder["Section"](".rdata", self.descriptor, len(data), len(image.data), False, len(data))
        )
        image.data += data
        manifest = {"data": [], "functions": [{"name": "throws", "address": f"0x{self.base:08X}",
                    "size": len(code), "sha256": hashlib.sha256(code).hexdigest()}]}
        report = finder["EntrySearch"](image, manifest).report()
        entries = {row["address"]: row["references"] for row in report["entries"]}
        self.assertEqual(entries[f"0x{destructor:08X}"], {"cpp_exception_destructors": ["0x00584004"]})
        self.assertNotIn(f"0x{unreachable:08X}", entries)

    def test_skips_empty_unwind_actions(self):
        self.assertEqual(self.callbacks(rows=((-1, 0),)),
                         {"0x00566100": {"cpp_exception_handlers": ["0x00566005"]}})

    def walk_local_catch(self, catch_high):
        catch = self.base + 0x20
        callee = self.base + 0x400
        register = bytes.fromhex("55 8B EC 6A FF 68") + struct.pack("<I", self.handler)
        register += bytes.fromhex("64 A1 00 00 00 00 50 64 89 25 00 00 00 00 C3")
        code = register.ljust(catch - self.base, bytes.fromhex("90"))
        code += bytes.fromhex("E8") + struct.pack("<i", callee - catch - 5) + bytes.fromhex("C3")
        thunk = bytes.fromhex("B8") + struct.pack("<I", self.descriptor)
        thunk += bytes.fromhex("E9") + struct.pack("<i", finder["CRT_CPP_FRAME_HANDLER"] - self.handler - 10)
        image = CodeImage(self.base, code.ljust(self.handler - self.base, bytes.fromhex("CC")) + thunk)
        try_table, handlers = self.table + 16, self.table + 36
        data = struct.pack("<8I", 0x19930520, 2, self.table, 1, try_table, 0, 0, 0)
        data += struct.pack("<iIiI", -1, 0, -1, 0)
        data += struct.pack("<iiiiI", 0, 0, catch_high, 1, handlers)
        data += struct.pack("<IIII", 0, 0, 0, catch)
        image.sections.append(
            finder["Section"](".rdata", self.descriptor, len(data), len(image.data), False, len(data))
        )
        image.data += data
        manifest = {"data": [], "functions": [{"name": "cpp_caller", "address": f"0x{self.base:08X}",
                    "size": len(code), "sha256": hashlib.sha256(code).hexdigest()}]}
        report = finder["EntrySearch"](image, manifest).report()
        return {row["address"]: row["references"] for row in report["entries"]}

    def test_traces_the_body_of_a_local_catch(self):
        entries = self.walk_local_catch(catch_high=1)
        self.assertEqual(entries["0x00566020"], {"cpp_catch_callbacks": ["0x00584050"]})
        self.assertEqual(entries["0x00566400"], {"direct_calls": ["0x00566020"]})

    def test_does_not_trace_an_invalid_catch_range(self):
        self.assertEqual(self.walk_local_catch(catch_high=2), {"0x00566000": {"pe_entry": ["0x00566000"]}})

    def test_rejects_invalid_exception_descriptors(self):
        for args in ({"magic": 0}, {"writable": True}, {"handler_target": self.base},
                     {"rows": ((0, self.first),)}, {"rows": ((-1, self.descriptor),)}):
            with self.subTest(args=args):
                self.assertEqual(self.callbacks(**args), {})


class ExecutableReadViewTest(unittest.TestCase):
    base = 0x00402000

    def scan(self, *, read_view):
        target = self.base + 0x100
        code = b"\xe8" + struct.pack("<i", target - self.base - 5) + bytes.fromhex("83 F8 01 C3")
        shared = code[:8]
        image = CodeImage(self.base, code)
        image.entry = self.base + len(shared)
        manifest = {
            "data": [{"name": "data_view", "address": f"0x{self.base:08X}", "size": len(shared),
                      "sha256": hashlib.sha256(shared).hexdigest(), "executable_section": True}],
            "functions": [{"name": "code", "address": f"0x{self.base:08X}", "size": len(code),
                           "sha256": hashlib.sha256(code).hexdigest()}],
        }
        with patch.dict(finder["EXECUTABLE_READ_VIEWS"], read_view, clear=True):
            report = finder["EntrySearch"](image, manifest).report()
        return {r["address"]: r["references"] for r in report["entries"]}

    def test_a_sealed_data_view_preserves_the_overlapping_code(self):
        shared = bytes.fromhex("E8 FB 00 00 00 83 F8 01")
        read_view = {self.base: (8, hashlib.sha256(shared).hexdigest())}
        self.assertEqual(self.scan(read_view=read_view)["0x00402100"], {"direct_calls": ["0x00402000"]})

    def test_other_executable_data_still_excludes_instruction_decoding(self):
        for view in ({}, {self.base: (8, "0" * 64)}):
            self.assertNotIn("0x00402100", self.scan(read_view=view))


class OverlappingJumpRangesTest(unittest.TestCase):
    base = 0x00404000

    def scan(self, prefix, continuations=(), *, named_join=False):
        code = bytes.fromhex(prefix + " EB 04 CC CC 40 90 48 C3 EB FC")
        functions = []
        ranges = [("whole", 0, 10), ("prefix", 0, 4), ("other", 10, 2)]
        if named_join:
            ranges.append(("shared_return", 8, 2))
        for name, offset, size in ranges:
            raw = code[offset:offset + size]
            functions.append({
                "name": name,
                "address": f"0x{self.base + offset:08X}",
                "size": size,
                "sha256": hashlib.sha256(raw).hexdigest(),
            })
        return finder["EntrySearch"](CodeImage(self.base, code), {
            "data": [], "functions": functions, "jump_continuations": continuations,
        }).report()

    def test_decoded_fallthrough_confirms_only_the_jump_in_the_same_range(self):
        report = self.scan("74 04")  # The conditional path falls through from 0x00404007.
        self.assertEqual(report["internal_jump_joins"], {"0x00404008": ["0x00404002"]})
        self.assertEqual(report["possible_tail_entries"], {"0x00404008": ["0x0040400A"]})

    def test_range_coverage_without_fallthrough_does_not_resolve_a_tail_candidate(self):
        report = self.scan("90 90")
        self.assertEqual(report["internal_jump_joins"], {})
        self.assertEqual(report["possible_tail_entries"], {"0x00404008": ["0x00404002", "0x0040400A"]})

    def test_reviewed_continuation_is_bound_to_one_source_without_creating_an_entry(self):
        review = {"name": "shared_return", "address": "0x00404008", "sites": ["0x0040400A"]}
        report = self.scan("90 90", (review,))
        self.assertEqual(report["internal_jump_joins"], {"0x00404008": ["0x0040400A"]})
        self.assertEqual(report["possible_tail_entries"], {"0x00404008": ["0x00404002"]})
        self.assertNotIn("0x00404008", [row["address"] for row in report["entries"]])

    def test_named_range_still_reports_its_reviewed_continuation(self):
        review = {"name": "shared_return", "address": "0x00404008", "sites": ["0x0040400A"]}
        report = self.scan("90 90", (review,), named_join=True)
        self.assertEqual(report["internal_jump_joins"], {"0x00404008": ["0x0040400A"]})
        self.assertEqual(report["possible_tail_entries"], {})
        self.assertNotIn("0x00404008", [row["address"] for row in report["entries"]])

    def test_reviewed_continuation_requires_the_actual_branch(self):
        review = {"name": "shared_return", "address": "0x00404006", "sites": ["0x0040400A"]}
        with self.assertRaisesRegex(ValueError, "invalid or duplicate jump continuation site"):
            self.scan("90 90", (review,))


class MenuAnimationCallbackTest(unittest.TestCase):
    base = 0x00403000
    start_out, done_out = 0x00403210, 0x00403220

    def callbacks(self, code, stores, *, digest=None):
        manifest = {"data": [], "functions": [{
            "name": "menu",
            "address": f"0x{self.base:08X}",
            "size": len(code),
            "sha256": hashlib.sha256(code).hexdigest(),
        }]}
        proof = (self.base + len(code), digest or manifest["functions"][0]["sha256"], stores)
        with patch.dict(finder["MENU_ANIMATION_CALLBACK_WINDOWS"], {self.base: proof}, clear=True):
            entries = finder["EntrySearch"](CodeImage(self.base, code), manifest).report()["entries"]
        return {row["address"]: row["references"]["menu_animation_callbacks"]
                for row in entries if "menu_animation_callbacks" in row["references"]}

    def test_reviewed_callback_stores_require_the_verified_bytes(self):
        call = b"\xe8" + struct.pack("<i", finder["MENU_SLIDE_ANIMATION"] - self.base - 5)
        stores = bytes.fromhex("C7 40 30") + struct.pack("<I", self.start_out)
        stores += bytes.fromhex("C7 40 38") + struct.pack("<I", self.done_out)
        code = call + stores + b"\xc3"
        sites = (self.base + 5, self.base + 12)
        self.assertEqual(self.callbacks(code, sites), {
            "0x00403210": ["0x00403005"],
            "0x00403220": ["0x0040300C"],
        })
        modified = code.replace(bytes.fromhex("C7 40 30"), bytes.fromhex("C7 40 34"))
        self.assertEqual(self.callbacks(modified, sites, digest=hashlib.sha256(code).hexdigest()), {})

    def test_an_unreachable_store_does_not_install_a_callback(self):
        call = b"\xe8" + struct.pack("<i", finder["MENU_SLIDE_ANIMATION"] - self.base - 5)
        stores = bytes.fromhex("C7 40 30") + struct.pack("<I", self.start_out)
        stores += bytes.fromhex("C7 40 38") + struct.pack("<I", self.done_out)
        code = call + b"\xeb\x07" + stores + b"\xc3"
        self.assertEqual(self.callbacks(code, (self.base + 7, self.base + 14)), {
            "0x00403220": ["0x0040300E"],
        })


class AudioVoiceCallbackTest(unittest.TestCase):
    def test_voice_reset_follows_the_three_verified_procedure_fields(self):
        base = 0x00404000
        stores = [(base + 10 * i, offset) for i, offset in enumerate((0x114, 0x118, 0x11C))]
        code = b"".join(
            b"\xc7\x86" + struct.pack("<II", offset, base + 0x100 + 0x10 * i)
            for i, offset in enumerate((0x114, 0x118, 0x11C, 0x120))
        ) + b"\xc3"
        digest = hashlib.sha256(code).hexdigest()
        manifest = {"data": [], "functions": [{
            "name": "reset_voice",
            "address": f"0x{base:08X}",
            "size": len(code),
            "sha256": digest,
        }]}
        proof = (base + len(code), digest, stores)
        with patch.dict(finder["AUDIO_VOICE_CALLBACK_WINDOWS"], {base: proof}, clear=True):
            report = finder["EntrySearch"](CodeImage(base, code), manifest).report()
        entries = {row["address"]: row["references"]["audio_voice_callbacks"]
                   for row in report["entries"] if "audio_voice_callbacks" in row["references"]}
        self.assertEqual(entries, {
            "0x00404100": ["0x00404000"],
            "0x00404110": ["0x0040400A"],
            "0x00404120": ["0x00404014"],
        })


class ParticleDefaultCallbackTest(unittest.TestCase):
    def test_reads_only_the_three_proven_particle_callback_fields(self):
        base = 0x00405000
        fields = (0x80, 0x7C, 0x84, 0x88)
        targets = tuple(base + 0x100 + 0x10 * i for i in range(len(fields)))
        code = b"".join(
            b"\xc7\x80" + struct.pack("<II", field, target)
            for field, target in zip(fields, targets)
        ) + b"\xc3"
        stores = tuple(zip(range(base, base + 30, 10), fields[:3]))
        proof = (base + len(code), hashlib.sha256(code).hexdigest(), stores)
        expected = {finder["address"](target): [finder["address"](store)]
                    for target, (store, _) in zip(targets, stores)}
        for actual, wanted in ((code, expected), (code[:-1] + b"\xcc", {})):
            with self.subTest(verified=actual == code):
                manifest = {"data": [], "functions": [{
                    "name": "create_particle",
                    "address": finder["address"](base),
                    "size": len(actual),
                    "sha256": hashlib.sha256(actual).hexdigest(),
                }]}
                with patch.dict(finder["PARTICLE_DEFAULT_CALLBACK_WINDOWS"], {base: proof}, clear=True):
                    report = finder["EntrySearch"](CodeImage(base, actual), manifest).report()
                entries = {row["address"]: row["references"]["particle_default_callbacks"]
                           for row in report["entries"] if "particle_default_callbacks" in row["references"]}
                self.assertEqual(entries, wanted)


class WindowDefaultCallbackTest(unittest.TestCase):
    def test_reads_only_defaults_from_the_verified_window_setup(self):
        base = 0x00405000
        targets = (base + 0x100, base + 0x110, base + 0x120)
        code = b"".join(
            b"\xc7\x80" + struct.pack("<II", field, target)
            for field, target in zip((0x174, 0x178, 0x174), targets)
        ) + b"\xc3"
        stores = ((base, 0x174), (base + 10, 0x178))
        proof = (base + len(code), hashlib.sha256(code).hexdigest(), stores)
        expected = {finder["address"](target): [finder["address"](site)]
                    for target, (site, _) in zip(targets, stores)}
        for actual, wanted in ((code, expected), (code[:-1] + b"\xcc", {})):
            with self.subTest(verified=actual == code):
                manifest = {"data": [], "functions": [{
                    "name": "create_window",
                    "address": finder["address"](base),
                    "size": len(actual),
                    "sha256": hashlib.sha256(actual).hexdigest(),
                }]}
                with patch.dict(finder["WINDOW_DEFAULT_CALLBACK_WINDOWS"], {base: proof}, clear=True):
                    report = finder["EntrySearch"](CodeImage(base, actual), manifest).report()
                defaults = {row["address"]: row["references"]["window_default_callbacks"]
                            for row in report["entries"] if "window_default_callbacks" in row["references"]}
                self.assertEqual(defaults, wanted)


class WestwoodCOMInterfaceCallTest(unittest.TestCase):
    base = 0x00405000
    load_chat = bytes.fromhex("A1 D0 57 5D 00")

    def scan(self, code):
        manifest = {"data": [], "functions": [{
            "name": "request",
            "address": f"0x{self.base:08X}",
            "size": len(code),
            "sha256": hashlib.sha256(code).hexdigest(),
        }]}
        return finder["EntrySearch"](CodeImage(self.base, code), manifest).report()

    def test_the_vtable_and_receiver_have_the_same_service_origin(self):
        code = self.load_chat + bytes.fromhex("8B 08 50 FF 51 10 C3")
        report = self.scan(code)
        self.assertEqual(report["westwood_com_interface_calls"], {
            "0x00405008": {"interface": "IChat", "object_slot": "0x005D57D0", "vtable_offset": 0x10},
        })
        self.assertEqual(report["unresolved_indirect_sites"], {"0x00405008": "call"})

    def test_register_copies_preserve_the_original_receiver(self):
        code = self.load_chat + bytes.fromhex("8B 08 8B D9 89 C2 52 FF 53 14 C3")
        report = self.scan(code)
        self.assertEqual(report["westwood_com_interface_calls"], {
            "0x0040500C": {"interface": "IChat", "object_slot": "0x005D57D0", "vtable_offset": 0x14},
        })

    def test_vtable_load_can_follow_the_verified_receiver_push(self):
        code = self.load_chat + bytes.fromhex("50 8B 08 FF 51 10 C3")
        self.assertEqual(self.scan(code)["westwood_com_interface_calls"], {
            "0x00405008": {"interface": "IChat", "object_slot": "0x005D57D0", "vtable_offset": 0x10},
        })
        bypass_push = self.load_chat + bytes.fromhex("74 01 50 8B 08 FF 51 10 C3")
        self.assertEqual(self.scan(bypass_push)["westwood_com_interface_calls"], {})

    def test_receiver_loaded_before_nine_ladder_arguments(self):
        load_netutil = bytes.fromhex("A1 60 70 5D 00")
        push_argument = bytes.fromhex("8B 54 24 24 52")
        setup_vtable = bytes.fromhex("8B 08")
        arguments = push_argument * 6 + setup_vtable + push_argument * 3
        call = bytes.fromhex("50 FF 51 10 C3")
        code = load_netutil + arguments + call
        site = f"0x{self.base + len(code) - 4:08X}"
        self.assertEqual(self.scan(code)["westwood_com_interface_calls"], {
            site: {"interface": "INetUtil", "object_slot": "0x005D7060", "vtable_offset": 0x10},
        })
        changed_receiver = load_netutil + arguments + bytes.fromhex("B0 00") + call
        self.assertEqual(self.scan(changed_receiver)["westwood_com_interface_calls"], {})

    def test_ambiguous_or_untyped_dispatch_remains_unclassified(self):
        tails = (
            "8B 08 52 FF 51 10 C3",  # A different receiver.
            "8B 48 04 50 FF 51 10 C3",  # A member other than the vtable.
            "8B 08 50 FF 91 0C 01 00 00 C3",  # A slot past the known interface.
        )
        for tail in tails:
            with self.subTest(tail=tail):
                self.assertEqual(self.scan(self.load_chat + bytes.fromhex(tail))["westwood_com_interface_calls"], {})
        bypass = bytes.fromhex("74 07") + self.load_chat + bytes.fromhex("8B 08 50 FF 51 10 C3")
        self.assertEqual(self.scan(bypass)["westwood_com_interface_calls"], {})


class StackExceptionFrameTest(unittest.TestCase):
    base = 0x00402000

    def scan(self, head_push, frame_store="64 89 25 00 00 00 00"):
        code = b"\x68" + struct.pack("<I", self.base + 0x100)
        code += bytes.fromhex(head_push + " " + frame_store + " C3")
        image = CodeImage(self.base, code)
        manifest = {"data": [], "functions": [{
            "name": "registers_stack_exception_frame", "address": f"0x{self.base:08X}", "size": len(code),
            "sha256": hashlib.sha256(code).hexdigest(),
        }]}
        report = finder["EntrySearch"](image, manifest).report()
        return {r["address"]: r["references"]["stack_exception_frame_callbacks"]
                for r in report["entries"] if "stack_exception_frame_callbacks" in r["references"]}

    def test_uses_the_callback_preceding_the_saved_fs_head(self):
        self.assertEqual(self.scan("64 FF 35 00 00 00 00"), {"0x00402100": ["0x00402000"]})

    def test_rejects_other_pushed_values_and_non_fs_destinations(self):
        self.assertEqual(self.scan("50"), {})
        self.assertEqual(self.scan("64 FF 35 00 00 00 00", "89 25 00 00 00 00"), {})


class ManualExceptionFrameTest(unittest.TestCase):
    base = 0x00402000

    def scan(self, *, extra="", save="89 45 E0", read="64 A1 00 00 00 00", locate="8D 45 E0"):
        code = bytes.fromhex("55 8B EC 83 EC 20 C7 45 E4") + struct.pack("<I", self.base + 0x100)
        code += bytes.fromhex(extra + " " + read + " " + save + " " + locate + " 64 A3 00 00 00 00 C3")
        image = CodeImage(self.base, code)
        manifest = {"data": [], "functions": [{
            "name": "manual_registration", "address": f"0x{self.base:08X}", "size": len(code),
            "sha256": hashlib.sha256(code).hexdigest(),
        }]}
        report = finder["EntrySearch"](image, manifest).report()
        return {r["address"]: r["references"]["manual_exception_frame_callbacks"]
                for r in report["entries"] if "manual_exception_frame_callbacks" in r["references"]}

    def test_links_the_handler_field_of_the_published_exception_frame(self):
        self.assertEqual(self.scan(extra="89 4D E8"), {"0x00402100": ["0x00402006"]})

    def test_omits_frames_without_the_matching_old_link(self):
        for options in (
            {"read": "A1 00 00 00 00"},
            {"save": "89 45 DC"},
            {"locate": "8D 45 DC"},
        ):
            self.assertEqual(self.scan(**options), {})

    def test_omits_a_partially_overwritten_handler_or_a_changed_frame_base(self):
        self.assertEqual(self.scan(extra="C6 45 E5 01"), {})
        self.assertEqual(self.scan(extra="89 C5"), {})


class MSVCVtableTest(unittest.TestCase):
    base = 0x00402000
    data = 0x00584000

    def scan(self, *, store_operand="C7 00", root_delta=0, sealed=True, valid_target=True):
        class_record = self.data + 0x60
        signatures = bytearray(0xC0)
        table = struct.pack("<3I", self.data + 0x40, self.base + 0x100,
                            self.base + 0x120 if valid_target else self.data + 0x10)
        signatures[:len(table)] = table
        struct.pack_into("<5I", signatures, 0x40, 0, 0, 0, class_record, self.data + 0x80)
        name = b".?AVexception@@\0"
        signatures[0x68:0x68 + len(name)] = name
        struct.pack_into("<5I", signatures, 0x80, 0, 0, 1, self.data + 0x90, self.data + 0xA0)
        struct.pack_into("<2I", signatures, 0xA0, class_record + root_delta, 0)
        code = bytes.fromhex(store_operand) + struct.pack("<I", self.data + 4) + b"\xc3"
        image = CodeImage(self.base, code)
        image.sections.append(finder["Section"](
            ".rdata", self.data, len(signatures), len(image.data), False, len(signatures),
        ))
        image.data += signatures
        manifest = {"data": [{
            "name": "vtable", "address": f"0x{self.data:08X}", "size": len(table),
            "sha256": hashlib.sha256(table).hexdigest(),
        }] if sealed else [], "functions": [{
            "name": "initializes_exception", "address": f"0x{self.base:08X}", "size": len(code),
            "sha256": hashlib.sha256(code).hexdigest(),
        }]}
        report = finder["EntrySearch"](image, manifest).report()
        return {r["address"]: r["references"]["msvc_vtable_callbacks"]
                for r in report["entries"] if "msvc_vtable_callbacks" in r["references"]}

    def test_discovers_the_methods_of_a_registered_vtable(self):
        self.assertEqual(self.scan(), {
            "0x00402100": ["0x00584004"], "0x00402120": ["0x00584008"],
        })

    def test_requires_a_vtable_store_and_a_verified_range(self):
        self.assertEqual(self.scan(store_operand="B8"), {})
        self.assertEqual(self.scan(sealed=False), {})

    def test_rejects_a_mismatching_class_or_non_code_method(self):
        self.assertEqual(self.scan(root_delta=4), {})
        self.assertEqual(self.scan(valid_target=False), {})


class SEH3ScopeTest(unittest.TestCase):
    base = 0x00402000
    table = 0x00584000

    def scan(self, rows, *, writable=False, sealed=True, register=True):
        filter_ = self.base + 0x40
        handler = self.base + 0x50
        finalizer = self.base + 0x60
        target = self.base + 0x80
        code = bytes.fromhex("55 8B EC 6A FF 68") + struct.pack("<I", self.table)
        code += b"\x68" + struct.pack("<I", finder["CRT_SEH3_HANDLER"])
        code += bytes.fromhex("64 A1 00 00 00 00 50 64 89 25 00 00 00 00 C3")
        if not register:
            code = code[:15] + b"\x90" + code[16:]
        code = code.ljust(0x40, b"\xcc") + bytes.fromhex("6A 01 58 C3")
        code = code.ljust(0x50, b"\xcc") + b"\xe8" + struct.pack("<i", target - handler - 5) + b"\xc3"
        code = code.ljust(0x60, b"\xcc") + b"\xc3"
        image = CodeImage(self.base, code)
        data = b"".join(struct.pack("<iII", level, filter_, action)
                        for level, filter_, action in rows(filter_, handler, finalizer))
        image.sections.append(finder["Section"](
            ".rdata", self.table, len(data), len(image.data), False, len(data), writable,
        ))
        image.data += data
        manifest = {
            "data": [{"name": "scopes", "address": f"0x{self.table:08X}", "size": len(data),
                      "sha256": hashlib.sha256(data).hexdigest()}] if sealed else [],
            "functions": [{"name": "owner", "address": f"0x{self.base:08X}", "size": len(code),
                           "sha256": hashlib.sha256(code).hexdigest()}],
        }
        entries = finder["EntrySearch"](image, manifest).report()["entries"]
        return {r["address"]: r["references"] for r in entries if r["address"] != "0x00402000"}

    def test_reaches_filters_handlers_and_finalizers(self):
        seen = self.scan(lambda f, h, c: [(-1, 0, c), (0, f, h)])
        self.assertEqual(seen, {
            "0x00402040": {"seh3_filters": ["0x00584010"]},
            "0x00402050": {"seh3_handlers": ["0x00584014"]},
            "0x00402060": {"seh3_finalizers": ["0x00584008"]},
            "0x00402080": {"direct_calls": ["0x00402050"]},
            "0x0040256C": {"seh3_runtime_handlers": ["0x0040200A"]},
        })

    def test_rejects_missing_registration_or_readonly_proof(self):
        scopes = lambda f, h, c: [(-1, f, h)]
        for options in ({"register": False}, {"writable": True}, {"sealed": False}):
            self.assertEqual(self.scan(scopes, **options), {})

    def test_rejects_invalid_parent_or_callback(self):
        for scopes in (
            lambda f, h, c: [(0, f, h)],
            lambda f, h, c: [(-1, self.table, h)],
            lambda f, h, c: [(-1, f, 0)],
        ):
            self.assertEqual(self.scan(scopes), {})


class DrawableUpdateInstallationTest(unittest.TestCase):
    def collect(self, register_encoding, review=True, *, offset=0x1CC, base_register="eax",
                kind="secondary_drawable_update_callbacks"):
        base = 0x00470000
        callback = 0x00470400
        code = bytes([0xC7, register_encoding]) + struct.pack("<II", offset, callback) + b"\xc3"
        manifest = {"data": [], "functions": [{
            "name": "drawable_update_installer", "address": f"0x{base:08X}", "size": len(code),
            "sha256": hashlib.sha256(code).hexdigest(),
        }]}
        spec = {base: (offset, base_register, kind)} if review else {}
        with patch.dict(finder["REVIEWED_UPDATE_CALLBACK_STORES"], spec, clear=True):
            return finder["EntrySearch"](CodeImage(base, code), manifest).report()

    def test_reports_only_the_reviewed_drawable_field_assignment(self):
        report = self.collect(0x80)
        self.assertEqual(report["drawable_update_installations"],
                         {"0x00470000": {"offset": 0x1CC, "target": "0x00470400"}})
        known = next(r for r in report["entries"] if r["address"] == "0x00470400")
        self.assertEqual(known["references"], {"secondary_drawable_update_callbacks": ["0x00470000"]})
        self.assertEqual(self.collect(0x80, review=False)["drawable_update_installations"], {})

    def test_rejects_the_same_offset_on_another_base_register(self):
        self.assertEqual(self.collect(0x86)["drawable_update_installations"], {})

    def test_keeps_the_glyph_update_separate_from_drawable_updates(self):
        kind = "server_object_update_callbacks"
        report = self.collect(0x86, offset=0x2E8, base_register="esi", kind=kind)
        self.assertEqual(report["drawable_update_installations"], {})
        known = next(r for r in report["entries"] if r["address"] == "0x00470400")
        self.assertEqual(known["references"], {kind: ["0x00470000"]})


class RasterRegisterCallsTest(unittest.TestCase):
    def analyze(self, middle):
        base = 0x004AE000
        # Load one raster slot on each arm, then merge at the calls.
        insns = bytes.fromhex("8B 3D 48 3C 97 00 75 06 8B 3D 54 3C 97 00")
        insns += middle + bytes.fromhex("FF D7 FF D7 C3")
        dis = Cs(CS_ARCH_X86, CS_MODE_32)
        dis.detail = True
        reached = {insn.address: insn for insn in dis.disasm(insns, base)}
        return finder["raster_register_calls"](base, reached, "edi")

    def test_preserves_both_slots_across_the_reviewed_raster_calls(self):
        slots = {0x973C48, 0x973C54}
        self.assertEqual(self.analyze(b""), {0x004AE00E: slots, 0x004AE010: slots})

    def test_omits_calls_after_an_unverified_register_write(self):
        self.assertEqual(self.analyze(bytes.fromhex("66 BF 20 00")), {})

    def test_omits_calls_after_an_unreviewed_call(self):
        self.assertEqual(self.analyze(bytes.fromhex("FF D0")), {})


class ReviewedCallbackChoicesTest(unittest.TestCase):
    base = 0x00482000

    def scan(self, kind="raster_stack", call_slot=0x18, stale_digest=False, sources=(0, 10)):
        start = self.base
        store = b"\xc7\x44\x24\x18"
        code = store + struct.pack("<I", start + 0x60)
        code += b"\x75\x08" + store + struct.pack("<I", start + 0x80)
        code += b"\xff\x54\x24\x18\xc3"
        digest = hashlib.sha256(code).hexdigest()
        manifest = {"functions": [{
            "name": "gradient_caller", "address": f"0x{start:08X}",
            "size": len(code), "sha256": digest,
        }], "data": []}
        if stale_digest:
            digest = hashlib.sha256(code + b"\x90").hexdigest()
        proof = (kind, start + len(code), digest, ((start, 0x18), (start + 10, 0x18)),
                 ((start + 18, call_slot, tuple(start + offset for offset in sources)),))
        with patch.dict(finder["REVIEWED_CALLBACK_CHOICES"], {start: proof}):
            return finder["EntrySearch"](CodeImage(start, code), manifest).report()

    def test_reports_both_reviewed_wall_span_targets(self):
        report = self.scan()
        self.assertEqual(report["raster_stack_call_targets"],
                         {"0x00482012": ["0x00482060", "0x00482080"]})
        self.assertEqual(report["unresolved_indirect_sites"], {"0x00482012": "call"})
        self.assertEqual(
            {row["address"]: row["references"]["raster_stack_callbacks"] for row in report["entries"]
             if "raster_stack_callbacks" in row["references"]},
            {"0x00482060": ["0x00482000"], "0x00482080": ["0x0048200A"]},
        )

    def test_reports_the_only_reviewed_queue_target(self):
        report = self.scan(kind="important_send_stack", sources=(10,))
        self.assertEqual(report["important_send_stack_call_targets"],
                         {"0x00482012": ["0x00482080"]})
        self.assertEqual(report["raster_stack_call_targets"], {})
        self.assertEqual(report["unresolved_indirect_sites"], {})
        for row in report["entries"]:
            self.assertNotIn("raster_stack_callbacks", row["references"])

    def test_rejects_a_mismatched_call_slot_or_unreviewed_body(self):
        for options in ({"call_slot": 0x2C}, {"stale_digest": True}, {"sources": (12,)}):
            with self.subTest(options=options):
                report = self.scan(**options)
                self.assertEqual(report["raster_stack_call_targets"], {})
                self.assertFalse(any("raster_stack_callbacks" in row["references"] for row in report["entries"]))

    def test_reports_only_reviewed_register_operand_choices(self):
        start = self.base
        code = b"\xbb" + struct.pack("<I", start + 0x60)
        code += b"\x74\x05\xbb" + struct.pack("<I", start + 0x80)
        code += b"\xff\xd3\xc3"
        digest = hashlib.sha256(code).hexdigest()
        manifest = {"functions": [{
            "name": "floor_stamp_caller", "address": f"0x{start:08X}",
            "size": len(code), "sha256": digest,
        }], "data": []}
        for register, expected in (
                ("ebx", {"0x0048200C": ["0x00482060", "0x00482080"]}),
                ("ecx", {})):
            with self.subTest(register=register):
                proof = ("floor_draw_register", start + len(code), digest,
                         ((start, "ebx"), (start + 7, "ebx")), ((start + 12, register, (start, start + 7)),))
                with patch.dict(finder["REVIEWED_CALLBACK_CHOICES"], {start: proof}):
                    report = finder["EntrySearch"](CodeImage(start, code), manifest).report()
                self.assertEqual(report["floor_draw_register_call_targets"], expected)


class WindowCallbackSetupTest(unittest.TestCase):
    def window_callbacks(self, store, *, declared=False):
        base = 0x00470000
        callbacks = (0x00470200, 0x00470220, 0x00470240)
        code = b"".join(b"\x68" + struct.pack("<I", value) for value in callbacks)
        code += b"\x50" + store
        call = base + len(code)
        code += b"\xe8" + struct.pack("<i", 0x46B430 - (call + 5)) + b"\xc3"
        image = CodeImage(base, code)
        image.sections.append(finder["Section"](".data", 0x00830000, 16, len(image.data), False, 0x1000, True))
        image.data += bytes(16)
        manifest = {"data": [], "functions": [{
            "name": "window_factory", "address": f"0x{base:08X}", "size": len(code),
            "sha256": hashlib.sha256(code).hexdigest(),
        }]}
        if declared:
            manifest["functions"].append({
                "name": "window_callback", "address": f"0x{callbacks[-1]:08X}", "size": 1,
                "sha256": hashlib.sha256(b"\xcc").hexdigest(),
                "window_callback_registration": {"push_site": f"0x{base + 10:08X}", "call_site": f"0x{call:08X}"},
            })
        entries = finder["EntrySearch"](image, manifest).report()["entries"]
        return {r["address"] for r in entries if "window_callbacks" in r["references"]}

    def test_reads_window_callbacks_across_a_store_to_mapped_data(self):
        self.assertEqual(self.window_callbacks(bytes.fromhex("A3 40 00 83 00")),
                         {"0x00470200", "0x00470220", "0x00470240"})

    def test_leaves_the_overwritten_window_callback_slot_unresolved(self):
        self.assertEqual(self.window_callbacks(bytes.fromhex("89 44 24 08")),
                         {"0x00470200", "0x00470240"})

    def test_declared_window_registration_allows_only_the_absolute_writable_store(self):
        self.assertEqual(self.window_callbacks(bytes.fromhex("A3 40 00 83 00"), declared=True),
                         {"0x00470200", "0x00470220", "0x00470240"})
        for store in ("A3 00 00 47 00", "89 44 24 08"):
            with self.subTest(store=store), self.assertRaisesRegex(ValueError, "invalid declared window callback"):
                self.window_callbacks(bytes.fromhex(store), declared=True)

    def registered_class_procedures(self, offset=8, *, reviewed=True, writable=True):
        base, class_address, callback = 0x00470000, 0x00830000, 0x00470200
        import_slot = finder["REGISTER_CLASS_EX_A_SLOT"]
        write = bytes.fromhex("C7 05") + struct.pack("<II", class_address + offset, callback)
        argument = b"\x68" + struct.pack("<I", class_address)
        call = b"\xff\x15" + struct.pack("<I", import_slot)
        registration = write + argument + call
        code = registration + b"\xc3"
        image = CodeImage(base, code)
        image.sections.append(finder["Section"](".data", class_address, 48, len(image.data), False, 48, writable))
        image.data += bytes(48)
        image.sections.append(finder["Section"](".idata", import_slot, 4, len(image.data), False, 4))
        image.data += struct.pack("<I", 1)
        image.iat_start, image.iat_end = import_slot, import_slot + 4
        manifest = {"data": [], "functions": [{
            "name": "class_setup", "address": f"0x{base:08X}", "size": len(code),
            "sha256": hashlib.sha256(code).hexdigest(),
        }]}
        digest = hashlib.sha256(registration).hexdigest() if reviewed else "0" * 64
        call_address = base + len(write) + len(argument)
        with patch.dict(finder["WINDOW_CLASS_PROCEDURE_STORES"], {call_address: (base, digest)}, clear=True):
            entries = finder["EntrySearch"](image, manifest).report()["entries"]
        return {r["address"]: r["references"]["native_window_procedure_callbacks"]
                for r in entries if "native_window_procedure_callbacks" in r["references"]}

    def test_reads_the_reviewed_wndclassex_procedure(self):
        self.assertEqual(self.registered_class_procedures(), {"0x00470200": ["0x00470000"]})

    def test_requires_the_reviewed_writable_wndclassex_field(self):
        for options in ({"offset": 12}, {"reviewed": False}, {"writable": False}):
            with self.subTest(options=options):
                self.assertEqual(self.registered_class_procedures(**options), {})


class ReviewedCallbackArgumentWindowTest(unittest.TestCase):
    base = 0x00566000
    target = 0x00566040

    def window_push(self, mutate=False, branch_targets=None, argument=1, reviewed_branches=()):
        prefix = b"\x56\x68" + struct.pack("<I", self.target) + b"\xf3\xab\xaa\x50"
        call = self.base + len(prefix)
        code = prefix + b"\xe8" + struct.pack("<i", 0x49AB00 - (call + 5))
        proof = (self.base, self.base + 1, hashlib.sha256(code).hexdigest(), *reviewed_branches)
        if mutate:
            code = code[:8] + b"\xab" + code[9:]
        search = finder["EntrySearch"](CodeImage(self.base, code), {"functions": [], "data": []})
        with patch.dict(finder["REVIEWED_CALLBACK_ARGUMENT_WINDOWS"], {(self.base, call, 1): proof}):
            return search.reviewed_callback_window_push(self.base, call, argument, branch_targets or {})

    def test_uses_only_a_push_in_the_reviewed_window(self):
        self.assertEqual(self.window_push().address, self.base + 1)
        self.assertIsNone(self.window_push(mutate=True))
        self.assertIsNone(self.window_push(argument=2))

    def test_does_not_use_a_window_that_can_be_entered_mid_setup(self):
        self.assertIsNone(self.window_push(branch_targets={self.base + 6: {self.base}}))

    def test_requires_the_exact_set_of_reviewed_branch_edges(self):
        first, second = self.base + 6, self.base + 8
        edges = ((self.base + 2, first), (first, second))
        incoming = {first: {self.base + 2}, second: {first}}
        self.assertEqual(self.window_push(branch_targets=incoming, reviewed_branches=edges).address, self.base + 1)
        self.assertIsNone(self.window_push(branch_targets={first: {self.base + 2}}, reviewed_branches=edges))
        incoming[second].add(self.base - 1)
        self.assertIsNone(self.window_push(branch_targets=incoming, reviewed_branches=edges))


class CRTCreateThreadCallbackTest(unittest.TestCase):
    def test_reads_the_wrapper_from_the_verified_create_thread_import(self):
        base = finder["CRT_BEGIN_THREAD"]
        call = finder["CRT_CREATE_THREAD_SITE"]
        slot = finder["CREATE_THREAD_SLOT"]
        setup = bytes.fromhex("56 6A 04 56 68 CD 7C 56 00 FF 74 24 20 89 46 48 8B 44 24 28 57 89 46 4C")
        prefix = b"\x90" * (call - base - len(setup)) + setup
        for imported in (True, False):
            with self.subTest(imported=imported):
                code = prefix + b"\xff\x15" + struct.pack("<I", slot) + b"\xc3"
                image = CodeImage(base, code)
                image.sections.append(finder["Section"](".idata", slot, 4, len(image.data), False, 4))
                image.data += struct.pack("<I", 0x1420)
                if imported:
                    image.iat_start, image.iat_end = slot, slot + 4
                manifest = {"data": [], "functions": [{
                    "name": "begin_thread",
                    "address": finder["address"](base),
                    "size": len(code),
                    "sha256": hashlib.sha256(code).hexdigest(),
                }]}
                report = finder["EntrySearch"](image, manifest).report()
                entries = {row["address"]: row["references"]["win32_thread_start_callbacks"]
                           for row in report["entries"] if "win32_thread_start_callbacks" in row["references"]}
                self.assertEqual(entries, {"0x00567CCD": ["0x00567C7A"]} if imported else {})


class CRTUnhandledExceptionFilterTest(unittest.TestCase):
    def test_requires_the_filter_registration_site_import_slot_and_immediate(self):
        base = finder["CRT_INSTALL_UNHANDLED_FILTER"]
        filter_slot = finder["SET_UNHANDLED_EXCEPTION_FILTER_SLOT"]
        callback = base + 0x40
        push_callback = b"\x68" + struct.pack("<I", callback)
        push_register = b"\x90" * 4 + b"\x50"
        for offset, slot, imported, push, expected in (
                (0, filter_slot, True, push_callback, {finder["address"](callback): [finder["address"](base)]}),
                (1, filter_slot, True, push_callback, {}),
                (0, filter_slot + 4, True, push_callback, {}),
                (0, filter_slot, False, push_callback, {}),
                (0, filter_slot, True, push_register, {})):
            with self.subTest(offset=offset, slot=slot, imported=imported, push=push):
                start = base + offset
                code = push + b"\xff\x15" + struct.pack("<I", slot) + b"\xc3"
                image = CodeImage(start, code)
                image.sections.append(finder["Section"](".idata", slot, 4, len(image.data), False, 4))
                image.data += struct.pack("<I", 0x1420)
                if imported:
                    image.iat_start, image.iat_end = slot, slot + 4
                manifest = {"data": [], "functions": [{
                    "name": "install_filter",
                    "address": finder["address"](start),
                    "size": len(code),
                    "sha256": hashlib.sha256(code).hexdigest(),
                }]}
                report = finder["EntrySearch"](image, manifest).report()
                kind = "win32_unhandled_exception_filters"
                entries = {row["address"]: row["references"][kind]
                           for row in report["entries"] if kind in row["references"]}
                self.assertEqual(entries, expected)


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

    def report(self, code, writable=True, imported=False, initialized=None):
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
        return finder["EntrySearch"](image, manifest).report()

    def scan(self, code, reference="global_callbacks", **options):
        report = self.report(code, **options)
        callbacks = {
            row["address"]: row["references"][reference]
            for row in report["entries"] if reference in row["references"]
        }
        return callbacks, report["unresolved_indirect_sites"]

    def test_reports_installed_render_targets_for_memory_and_register_calls(self):
        stores = {self.base: self.base + 0x100, self.base + 10: self.base + 0x200}
        slot = struct.pack("<I", self.data)
        code = b"".join(self.store(self.data, target) for target in stores.values())
        code += b"\xff\x15" + slot + b"\x8b\x0d" + slot + b"\x89\xca\xff\xd2\xc3"
        with patch.dict(finder["REVIEWED_RENDERER_SLOT_STORES"], {self.data: stores}):
            report = self.report(code)
        targets = ["0x00402100", "0x00402200"]
        self.assertEqual(report["renderer_callback_installations"], {
            "0x00713000": {
                "stores": {"0x00402000": targets[0], "0x0040200A": targets[1]}, "installed_targets": targets,
            },
        })
        self.assertEqual(report["renderer_indirect_calls"], {
            site: {"slots": ["0x00713000"], "installed_targets": targets}
            for site in ("0x00402014", "0x00402022")
        })
        self.assertEqual(report["unresolved_indirect_sites"], {
            site: "call" for site in report["renderer_indirect_calls"]
        })
        self.assertEqual(report["unresolved_indirect_contexts"], {
            site: ["renderer_indirect_calls"] for site in report["renderer_indirect_calls"]
        })

    def test_omits_render_slots_with_unreviewed_or_unverified_constant_writes(self):
        first, second = self.base + 0x100, self.base + 0x200
        install = self.store(self.data, first)
        call = b"\xff\x15" + struct.pack("<I", self.data) + b"\xc3"
        cases = (
            ({self.base: first, self.base + 10: second}, install + call, True),
            ({self.base: first}, install + self.store(self.data, second) + call, True),
            ({self.base: second}, install + call, True),
            ({self.base: self.data}, self.store(self.data, self.data) + call, True),
            ({self.base: first}, install + call, False),
        )
        for stores, code, writable in cases:
            with self.subTest(stores=stores, code=code, writable=writable):
                with patch.dict(finder["REVIEWED_RENDERER_SLOT_STORES"], {self.data: stores}):
                    report = self.report(code, writable=writable)
                self.assertEqual(report["renderer_callback_installations"], {})
                self.assertEqual(report["renderer_indirect_calls"], {})
                self.assertFalse(any("renderer_slot_callbacks" in row["references"] for row in report["entries"]))

    def test_sealed_selector_requires_the_original_window_and_all_slot_references(self):
        first, second = self.base + 0x100, self.base + 0x200
        selector = b"\x90" + self.store(self.data, first) + self.store(self.data, second)
        call = b"\xff\x15" + struct.pack("<I", self.data) + b"\xc3"
        window = (self.base, self.base + len(selector), hashlib.sha256(selector).hexdigest())
        references = (self.base + 3, self.base + 13, self.base + len(selector) + 2)
        with patch.dict(finder["REVIEWED_RENDERER_SELECTOR_REFERENCES"], {self.data: (window, references)}), \
                patch.dict(finder["REVIEWED_RENDERER_SLOT_STORES"], {self.data: {self.base + 1: first, self.base + 11: second}}):
            report = self.report(selector + call)
            self.assertIn("0x00402015", report["renderer_indirect_calls"])
            for code in (b"\x40" + selector[1:] + call, selector + call + b"\x68" + struct.pack("<I", self.data + 1)):
                with self.subTest(code=code.hex()):
                    report = self.report(code)
                    self.assertEqual(report["renderer_indirect_calls"], {})

    def test_register_held_renderer_target_is_published_into_two_slots(self):
        target = self.base + 0x100
        first, second = struct.pack("<I", self.data), struct.pack("<I", self.data + 4)
        load = b"\xb8" + struct.pack("<I", target)
        code = load + b"\xa3" + first + b"\xa3" + second + b"\xff\x15" + first + b"\xff\x15" + second + b"\xc3"
        stores = {self.data: {self.base + 5: target}, self.data + 4: {self.base + 10: target}}
        with patch.dict(finder["REVIEWED_RENDERER_SLOT_STORES"], stores):
            report = self.report(code)
        self.assertEqual(report["renderer_indirect_calls"], {
            "0x0040200F": {"slots": ["0x00713000"], "installed_targets": ["0x00402100"]},
            "0x00402015": {"slots": ["0x00713004"], "installed_targets": ["0x00402100"]},
        })

    def test_requires_reviewed_initial_renderer_and_rejects_other_writes(self):
        initial, selected = self.base + 0x100, self.base + 0x200
        install = self.store(self.data, selected)
        slot = struct.pack("<I", self.data)
        call = b"\xff\x15" + slot + b"\xc3"
        cases = (
            (initial, b"", True),
            (selected, b"", False),
            (initial, b"\x89\x05" + slot, False),
        )
        for value, extra, verified in cases:
            with self.subTest(value=value, extra=extra):
                scanner_globals = finder["EntrySearch"].report.__globals__
                proof = {
                    "REVIEWED_RENDERER_WRITE_SLOTS": (self.data,),
                    "REVIEWED_ABSOLUTE_WRITE_SPANS": ((self.data, 4),),
                }
                with patch.dict(finder["REVIEWED_RENDERER_SLOT_STORES"], {self.data: {self.base: selected}}), \
                        patch.dict(finder["RENDERER_INITIAL_TARGETS"], {self.data: initial}), \
                        patch.dict(scanner_globals, proof):
                    report = self.report(install + extra + call, initialized=value)
                if verified:
                    self.assertEqual(report["renderer_callback_installations"]["0x00713000"]["initial_target"],
                                     "0x00402100")
                    self.assertEqual(report["renderer_indirect_calls"]["0x0040200A"]["installed_targets"],
                                     ["0x00402100", "0x00402200"])
                else:
                    self.assertEqual(report["renderer_callback_installations"], {})
                    self.assertEqual(report["renderer_indirect_calls"], {})

    def test_omits_a_render_call_when_a_branch_can_bypass_the_slot_load(self):
        target = self.base + 0x100
        code = self.store(self.data, target) + b"\x75\x06\x8b\x0d" + struct.pack("<I", self.data)
        with patch.dict(finder["REVIEWED_RENDERER_SLOT_STORES"], {self.data: {self.base: target}}):
            report = self.report(code + b"\xff\xd1\xc3")
        self.assertIn("0x00713000", report["renderer_callback_installations"])
        self.assertEqual(report["renderer_indirect_calls"], {})
        self.assertEqual(report["unresolved_indirect_sites"], {"0x00402012": "call"})

    def test_reports_reviewed_render_targets_for_a_tail_dispatch(self):
        targets = (self.base + 0x100, self.base + 0x200)
        installed = {self.base: targets[0], self.base + 10: targets[1]}
        stores = b"".join(self.store(self.data, target) for target in targets)
        for slot, expected in ((self.data, [finder["address"](target) for target in targets]), (self.data + 4, [])):
            with self.subTest(slot=slot):
                code = stores + b"\xff\x25" + struct.pack("<I", slot)
                with patch.dict(finder["REVIEWED_RENDERER_SLOT_STORES"], {self.data: installed}):
                    report = self.report(code)
                tails = report["renderer_indirect_calls"]
                if expected:
                    self.assertEqual(tails, {"0x00402014": {
                        "slots": [finder["address"](slot)], "installed_targets": expected,
                    }})
                else:
                    self.assertEqual(tails, {})

    def test_collects_alternatives_for_an_indirect_branch_slot(self):
        code = self.store(self.data, self.base + 0x100)
        code += self.store(self.data, self.base + 0x200)
        code += self.store(self.data + 4, self.base + 0x300)
        code += b"\xff\x15" + struct.pack("<I", self.data) + b"\xc3"
        callbacks, unresolved = self.scan(code)
        self.assertEqual(callbacks, {"0x00402100": ["0x00402000"], "0x00402200": ["0x0040200A"]})
        self.assertEqual(unresolved, {"0x0040201E": "call"})


    def test_collects_reviewed_pixel_conversion_stores_without_a_decoded_call_site(self):
        code = self.store(self.data, self.base + 0x100)
        code += self.store(self.data + 4, self.base + 0x200) + b"\xc3"
        with patch.dict(finder["PIXEL_CONVERSION_CALLBACK_STORES"], {
            self.base: self.data,
            self.base + 10: self.data,
        }):
            self.assertEqual(self.scan(code, reference="pixel_conversion_callbacks"),
                             ({"0x00402100": ["0x00402000"]}, {}))

    def test_collects_reviewed_rectangle_callbacks_with_shared_register_load(self):
        code = b"\xb8" + struct.pack("<I", self.base + 0x100)
        code += b"\xa3" + struct.pack("<I", self.data)
        code += b"\xa3" + struct.pack("<I", self.data + 4)
        code += self.store(self.data + 8, self.base + 0x200)
        code += self.store(self.data + 12, self.base + 0x300) + b"\xc3"
        with patch.dict(finder["RECTANGLE_CALLBACK_STORES"], {
            self.base + 5: self.data,
            self.base + 10: self.data + 4,
            self.base + 15: self.data + 8,
            self.base + 25: self.data + 8,
        }):
            self.assertEqual(self.scan(code, reference="rectangle_drawing_callbacks"), ({
                "0x00402100": ["0x00402005", "0x0040200A"],
                "0x00402200": ["0x0040200F"],
            }, {}))

    def test_cursor_callbacks_require_a_reviewed_write_to_the_matching_slot(self):
        code = self.store(self.data, self.base + 0x100)
        code += b"\xb8" + struct.pack("<I", self.base + 0x200)
        code += b"\xa3" + struct.pack("<I", self.data + 4)
        code += b"\xa3" + struct.pack("<I", self.data + 8)
        code += b"\xa3" + struct.pack("<I", self.data + 12) + b"\xc3"
        with patch.dict(finder["CURSOR_RENDER_CALLBACK_STORES"], {
            self.base: self.data,
            self.base + 15: self.data + 4,
            self.base + 20: self.data + 8,
            self.base + 25: self.data + 8,
        }):
            self.assertEqual(self.scan(code, reference="cursor_render_callbacks"), ({
                "0x00402100": ["0x00402000"],
                "0x00402200": ["0x0040200F", "0x00402014"],
            }, {}))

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

    def test_collects_a_register_loaded_callback_stored_in_a_slot(self):
        code = bytes.fromhex("B8") + struct.pack("<I", self.base + 0x100)
        code += bytes.fromhex("89 C2 89 15") + struct.pack("<I", self.data)
        code += bytes.fromhex("FF 15") + struct.pack("<I", self.data) + bytes.fromhex("C3")
        self.assertEqual(self.scan(code, reference="register_global_callbacks"),
                         ({"0x00402100": ["0x00402007"]}, {"0x0040200D": "call"}))

    def test_does_not_guess_a_register_callback_after_an_overwrite(self):
        code = bytes.fromhex("B8") + struct.pack("<I", self.base + 0x100)
        code += bytes.fromhex("B0 01 89 05") + struct.pack("<I", self.data)
        code += bytes.fromhex("FF 15") + struct.pack("<I", self.data) + bytes.fromhex("C3")
        self.assertEqual(self.scan(code, reference="register_global_callbacks"),
                         ({}, {"0x0040200D": "call"}))

    def test_resolves_a_literal_register_branch(self):
        code = bytes.fromhex("B8") + struct.pack("<I", self.base + 0x100)
        code += bytes.fromhex("89 C2 FF D2 C3")
        self.assertEqual(self.scan(code, reference="register_branch_callbacks"),
                         ({"0x00402100": ["0x00402007"]}, {}))

    def test_identifies_only_native_window_procedure_replacements(self):
        self.data = finder["SET_WINDOW_LONG_A_SLOT"]
        args = dict(imported=True, reference="native_window_procedure_callbacks")
        prefix = bytes.fromhex("68") + struct.pack("<I", self.base + 0x100)
        call = bytes.fromhex("50 FF 15") + struct.pack("<I", self.data) + bytes.fromhex("C3")
        self.assertEqual(self.scan(prefix + bytes.fromhex("6A FC") + call, **args),
                         ({"0x00402100": ["0x00402000"]}, {}))
        self.assertEqual(self.scan(prefix + bytes.fromhex("6A EC") + call, **args), ({}, {}))

    def test_collects_the_winmm_timer_routine_only_in_function_callback_mode(self):
        self.data = finder["TIME_SET_EVENT_SLOT"]
        callback = self.base + 0x100
        arguments = bytes.fromhex("55 68") + struct.pack("<I", callback) + bytes.fromhex("6A 01 6A 10")
        imported_call = bytes.fromhex("FF 15") + struct.pack("<I", self.data) + b"\xc3"
        for flags, expected in ((0, {"0x00402100": ["0x00402003"]}),
                                (1, {"0x00402100": ["0x00402003"]}), (0x10, {}), (0x20, {})):
            with self.subTest(flags=flags):
                code = bytes([0x6A, flags]) + arguments + imported_call
                self.assertEqual(self.scan(code, imported=True, reference="winmm_timer_callbacks"), (expected, {}))
        bypass_flags = bytes.fromhex("75 02 6A 01") + arguments + imported_call
        self.assertEqual(self.scan(bypass_flags, imported=True, reference="winmm_timer_callbacks"), ({}, {}))

    def test_collects_miles_timer_and_sample_callbacks_from_their_own_arguments(self):
        target = b"\x68" + struct.pack("<I", self.base + 0x100)
        sample = b"\x68" + struct.pack("<I", self.base + 0x200)
        expected = {"0x00402100": ["0x00402000"]}
        for slot, arguments in ((0x581424, target), (0x5813AC, target + sample), (0x5813B0, target + sample)):
            with self.subTest(slot=slot):
                self.data = slot
                code = arguments + b"\xff\x15" + struct.pack("<I", slot) + b"\xc3"
                self.assertEqual(self.scan(code, imported=True, reference="miles_audio_callbacks"), (expected, {}))

    def test_does_not_treat_an_ordinary_slot_or_overwritten_argument_as_a_miles_callback(self):
        self.data = 0x581424
        target = b"\x68" + struct.pack("<I", self.base + 0x100)
        tail = b"\xff\x15" + struct.pack("<I", self.data) + b"\xc3"
        ref = "miles_audio_callbacks"
        callbacks, _ = self.scan(target + tail, reference=ref)
        self.assertEqual(callbacks, {})
        overwritten = target + b"\xc6\x44\x24\x01\x00" + tail
        self.assertEqual(self.scan(overwritten, imported=True, reference=ref), ({}, {}))

    def test_collects_registered_callbacks_from_direct_calls(self):
        target = b"\x68" + struct.pack("<I", self.base + 0x100)
        for routine, prefix, suffix, source in (
            (0x42EBB0, b"\x50\x50", b"\x6a\x01", "focus_callbacks"),
            (0x555000, b"", b"", "lobby_discovery_callbacks"),
            (0x567701, b"", b"", "crt_atexit_callbacks"),
        ):
            with self.subTest(routine=routine):
                args = prefix + target + suffix
                code = args + b"\xe8" + struct.pack("<i", routine - self.base - len(args) - 5) + b"\xc3"
                expected = {"0x00402100": [f"0x{self.base + len(prefix):08X}"]}
                self.assertEqual(self.scan(code, reference=source), (expected, {}))


    def test_collects_the_executable_pointer_initialized_in_the_file(self):
        code = b"\xff\x15" + struct.pack("<I", self.data) + b"\xc3"
        kwargs = {"initialized": self.base + 0x100, "reference": "initial_global_callbacks"}
        self.assertEqual(self.scan(code, **kwargs), ({"0x00402100": ["0x00713000"]}, {"0x00402000": "call"}))
        self.assertEqual(self.scan(code, imported=True, **kwargs), ({}, {}))


class ObjectDamageDispatchTest(unittest.TestCase):
    def test_direct_damage_call_requires_the_receiver_and_damage_field(self):
        base = 0x4E0500
        for push, offset, found in ((0x56, 0x2CC, True), (0x57, 0x2CC, False), (0x56, 0x2D0, False)):
            with self.subTest(push=push, offset=offset):
                # push esi or edi, call [esi + field], ret
                code = bytes((push, 0xFF, 0x96)) + struct.pack("<I", offset) + b"\xc3"
                manifest = {"data": [], "functions": [{
                    "name": "damage_call_test", "address": f"0x{base:08X}", "size": len(code),
                    "sha256": hashlib.sha256(code).hexdigest(),
                }]}
                search = finder["EntrySearch"](CodeImage(base, code), manifest)
                search.walk(base, base + len(code))
                self.assertEqual(search.calls_object_field(base + 1, 0x2CC), found)


class GameTailDispatchTest(unittest.TestCase):
    def store(self, address, value):
        return b"\xc7\x05" + struct.pack("<II", address, value)

    def report(self, base, body, slot, targets, table=b""):
        image = CodeImage(base, body)
        functions = [(base, len(body))]
        image.sections.append(finder["Section"](".bss", slot, 0, len(image.data), False, 4, True))
        for target in set(targets) - {0}:
            # Register the distant stub as a separate decoded destination.
            if image.section(target) is None:
                image.sections.append(finder["Section"](".text", target, 1, len(image.data), True, 1))
                image.data += b"\xc3"
            functions.append((target, 1))
        if table:
            address = finder["ADVANCED_SERVER_REFRESH_TABLE"]
            image.sections.append(finder["Section"](".data", address, len(table), len(image.data),
                                                    False, len(table), True))
            image.data += table
        manifest = {"data": [], "functions": [{
            "name": finder["address"](start), "address": finder["address"](start), "size": size,
            "sha256": hashlib.sha256(image.read(start, size)).hexdigest(),
        } for start, size in functions]}
        return finder["EntrySearch"](image, manifest).report()["game_tail_dispatches"]

    def test_clock_tail_requires_the_reviewed_writes(self):
        site, slot = finder["PLATFORM_CLOCK_TAIL"], finder["PLATFORM_CLOCK_SLOT"]
        base = site - 0x80
        stores = {base: base + 0x200, base + 10: base + 0x210}
        selection = b"".join(self.store(slot, target) for target in stores.values())
        proof = ((base, base + len(selection), hashlib.sha256(selection).hexdigest()),)
        expected = {"0x00416BB0": {
            "slot": finder["address"](slot),
            "stores": {finder["address"](s): finder["address"](t) for s, t in stores.items()},
            "targets": [finder["address"](t) for t in stores.values()],
        }}
        # An additional write outside the reviewed initializer also
        # invalidates the installed set, even when it is not a MOV.
        extra_write = b"\xff\x05" + struct.pack("<I", slot)
        for extra, wanted in ((b"", expected), (extra_write, {})):
            with self.subTest(extra=extra):
                body = (selection + extra).ljust(site - base, b"\x90") + b"\xff\x25" + struct.pack("<I", slot)
                with patch.dict(finder["PLATFORM_CLOCK_INSTALLS"], stores, clear=True), \
                        patch.dict(finder["GAME_TAIL_PROOF_WINDOWS"], {site: proof}):
                    self.assertEqual(self.report(base, body, slot, stores.values()), wanted)

    def test_server_refresh_tail_checks_tab_table_and_writes(self):
        site, slot = finder["ADVANCED_SERVER_REFRESH_TAIL"], finder["ADVANCED_SERVER_TAB_SLOT"]
        table, targets = finder["ADVANCED_SERVER_REFRESH_TABLE"], finder["ADVANCED_SERVER_REFRESH_TARGETS"]
        base = site - 0x50
        body = self.store(slot, 0)
        reads = b"\xa1" + struct.pack("<I", slot) + b"\x8b\x04\x85" + struct.pack("<I", table)
        body += reads.ljust(site - base - len(body), b"\x90") + b"\xff\xe0"
        proof = ((base, base + len(body), hashlib.sha256(body).hexdigest()),)
        expected = {finder["address"](site): {
            "selector_slot": finder["address"](slot),
            "selector_stores": {finder["address"](base): 0},
            "table": finder["address"](table),
            "targets_by_tab": [finder["address"](t) if t else None for t in targets],
        }}
        with patch.dict(finder["ADVANCED_SERVER_TAB_STORES"], {base: 0}, clear=True), \
                patch.dict(finder["GAME_TAIL_PROOF_WINDOWS"], {site: proof}):
            for entries, wanted in ((targets, expected), (targets[:3] + (0,), {})):
                with self.subTest(entries=entries):
                    raw = struct.pack("<4I", *entries)
                    self.assertEqual(self.report(base, body, slot, targets, table=raw), wanted)


class MovieCompletionDispatchTest(unittest.TestCase):
    def test_requires_the_reviewed_setter_and_an_immediate_for_every_caller(self):
        setter = finder["MOVIE_COMPLETION_SETTER"]
        site = finder["MOVIE_COMPLETION_DISPATCH"]
        slot = finder["MOVIE_COMPLETION_SLOT"]
        caller = setter + 0x20
        target = setter + 0x80
        case_setter = b"\x8b\x44\x24\x04\xa3" + struct.pack("<I", slot) + b"\xc3"
        good_call = b"\x68" + struct.pack("<I", target) + struct.pack("<Bi", 0xE8, setter - (caller + 10)) + b"\xc3"
        extra = caller + 0x20
        dynamic_call = b"\x50" + struct.pack("<Bi", 0xE8, setter - (extra + 6)) + b"\xc3"
        expected = {finder["address"](site): {
            "slot": finder["address"](slot), "setter": finder["address"](setter),
            "installing_calls": {finder["address"](caller + 5): finder["address"](target)},
            "installed_targets": [finder["address"](target)],
        }}
        for valid_setter, has_extra, wanted in ((True, False, expected), (False, False, {}), (True, True, {})):
            with self.subTest(valid_setter=valid_setter, has_extra=has_extra):
                bodies = {
                    site: b"\xff\x25" + struct.pack("<I", slot),
                    setter: case_setter if valid_setter else case_setter[:3] + b"\x08" + case_setter[4:],
                    caller: good_call,
                    target: b"\xc3",
                }
                if has_extra:
                    bodies[extra] = dynamic_call
                code = bytearray(b"\xcc" * (target + 1 - site))
                entries = []
                for entry, body in bodies.items():
                    code[entry - site:entry - site + len(body)] = body
                    entries.append({"name": finder["address"](entry), "address": finder["address"](entry),
                                    "size": len(body), "sha256": hashlib.sha256(body).hexdigest()})
                report = finder["EntrySearch"](CodeImage(site, bytes(code)), {"functions": entries, "data": []}).report()
                self.assertEqual(report["movie_completion_tail_dispatches"], wanted)

class UnresolvedIndirectContextsTest(unittest.TestCase):
    def test_counts_site_evidence_without_counting_callbacks_or_installer_addresses(self):
        callback, tail, unknown, fixed = ("0x00402000", "0x00402020", "0x00402040", "0x00402060")
        report = {
            "unresolved_indirect_sites": {callback: "call", tail: "jmp", unknown: "call"},
            "indexed_callback_calls": {callback: {"table": "0x00592000"}},
            "renderer_indirect_calls": {callback: {"installed_targets": [unknown]}, fixed: {"installed_targets": []}},
            "game_tail_dispatches": {tail: {"installing_calls": {unknown: callback}}},
            "object_transfer_dispatches": {"context_by_call": {callback: "transfer"}, "registered_targets": [unknown]},
            "object_creation_dispatches": {"create": {"call": callback, "registered_targets": [unknown]}},
            "floor_draw_register_call_targets": {callback: [unknown]},
        }
        self.assertEqual(finder["unresolved_indirect_contexts"](report, ("floor_draw_register",)), {
            callback: [
                "floor_draw_register_call_targets", "indexed_callback_calls", "object_creation_dispatches.create.call",
                "object_transfer_dispatches.context_by_call", "renderer_indirect_calls",
            ],
            tail: ["game_tail_dispatches"],
        })


class GameLoopCallbackDispatchTest(unittest.TestCase):
    def report(self, *, unknown_argument=False, additional_slot_write=False, changed_startup=False):
        setter = 0x43DDF0
        idle = finder["GAME_LOOP_IDLE_CALLBACK"]
        slot = 0x69BA98
        dispatch = 0x43E30C
        exit_site = finder["GAME_LOOP_CALLBACK_EXIT"]
        target = 0x43DF20
        startup = 0x43DE70
        slot_bytes = struct.pack("<I", slot)
        blank = bytearray(b"\xcc" * 0x1000)
        regions = []

        def region(va, data):
            offset = va - setter
            blank[offset:offset + len(data)] = data
            regions.append({"name": finder["address"](va), "address": hex(va), "size": len(data),
                            "sha256": hashlib.sha256(data).hexdigest()})

        def registration(va, argument):
            call = va + len(argument)
            return argument + b"\xe8" + struct.pack("<i", setter - (call + 5)) + b"\x83\xc4\x04\xc3"

        region(setter, (b"\x8b\x44\x24\x04\x85\xc0\xa3" + slot_bytes + b"\x75\x0a\xc7\x05" +
                        slot_bytes + struct.pack("<I", idle) + b"\xb8\x01\x00\x00\x00\xc3"))
        region(idle, b"\xb8\x01\x00\x00\x00\xc3")
        region(target, b"\x31\xc0\xc3")
        region(0x43DE90, registration(0x43DE90, b"\x50" if unknown_argument else b"\x6a\x00"))
        region(0x43DEA0, registration(0x43DEA0, b"\x68" + struct.pack("<I", target)))
        original_startup = registration(startup, b"\x31\xed\x55")
        region(startup, original_startup if not changed_startup else b"\x09" + original_startup[1:])
        if additional_slot_write:
            region(0x43DEB0, b"\x66\xa3" + struct.pack("<I", slot + 2) + b"\xc3")
        branch = b"\x85\xc0\x0f\x84" + struct.pack("<i", exit_site - (dispatch + 14))
        region(dispatch, b"\xff\x15" + slot_bytes + branch + b"\xc3")
        region(exit_site, b"\xc3")

        image = CodeImage(setter, bytes(blank))
        image.entry = startup
        startup_window = (startup, startup + len(original_startup), hashlib.sha256(original_startup).hexdigest())
        globals_ = finder["EntrySearch"].report_game_loop_callback_dispatches.__globals__
        proof = {"GAME_LOOP_STARTUP_WINDOW": startup_window, "GAME_LOOP_STARTUP_ZERO_PUSHES": {startup + 3: startup + 2}}
        with patch.dict(globals_, proof):
            return finder["EntrySearch"](image, {"functions": regions, "data": []}).report()

    def test_maps_registration_arguments_and_the_successful_default(self):
        report = self.report()
        site = report["game_loop_callback_dispatches"]["0x0043E30C"]
        self.assertEqual(site["installed_targets"], ["0x0043DE10", "0x0043DF20"])
        self.assertEqual(site["exit_on_zero"], "0x0043E898")
        self.assertEqual(site["installing_calls"], {
            "0x0043DE73": {"argument_push": "0x0043DE72", "target": "0x0043DE10", "uses_default": True},
            "0x0043DE92": {"argument_push": "0x0043DE90", "target": "0x0043DE10", "uses_default": True},
            "0x0043DEA5": {"argument_push": "0x0043DEA0", "target": "0x0043DF20", "uses_default": False},
        })
        self.assertEqual(report["unresolved_indirect_sites"]["0x0043E30C"], "call")

    def test_rejects_unknown_registrations_startup_and_alias_writes(self):
        for change in ("unknown_argument", "changed_startup", "additional_slot_write"):
            with self.subTest(change=change):
                self.assertEqual(self.report(**{change: True})["game_loop_callback_dispatches"], {})


class RegisterImportCallTest(unittest.TestCase):
    base = 0x00402000
    slot = 0x00581000

    def load_ebx(self, slot):
        return b"\x8b\x1d" + struct.pack("<I", slot)

    def report(self, code, thunk=None, imports=(0x80000001, 0x80000002)):
        image = CodeImage(self.base, code if thunk is None else code.ljust(0x80, b"\xcc") + thunk)
        data = struct.pack("<2I", *imports)
        image.iat_start, image.iat_end = self.slot, self.slot + len(data)
        image.sections.append(finder["Section"](".idata", self.slot, len(data), len(image.data), False, len(data)))
        image.data += data

        def body(start, data):
            return {"name": finder["address"](start), "address": hex(start), "size": len(data),
                    "sha256": hashlib.sha256(data).hexdigest()}

        functions = [body(self.base, code)]
        if thunk is not None:
            functions.append(body(self.base + 0x80, thunk))
        return finder["EntrySearch"](image, {"functions": functions, "data": []}).report()

    def test_tracks_the_same_import_slot_across_a_loop(self):
        code = self.load_ebx(self.slot) + bytes.fromhex("FF D3 4E 75 FB C3")
        report = self.report(code)
        self.assertEqual(report["register_import_calls"], {"0x00402006": "0x00581000"})
        self.assertEqual(report["unresolved_indirect_sites"], {})

    def test_tracks_a_nonvolatile_register_across_a_verified_import_thunk(self):
        second = self.slot + 4
        code = self.load_ebx(second) + bytes.fromhex("E8 75 00 00 00 FF D3 C3")
        thunk = b"\xff\x25" + struct.pack("<I", self.slot)
        report = self.report(code, thunk)
        self.assertEqual(report["register_import_calls"], {"0x0040200B": "0x00581004"})

    def test_local_callee_preservation_requires_the_reviewed_code_window(self):
        code = self.load_ebx(self.slot) + bytes.fromhex("E8 75 00 00 00 FF D3 90 C3")
        proof = {self.base: (self.base + len(code), hashlib.sha256(code).hexdigest(), (self.base + 6,))}
        with patch.dict(finder["REGISTER_IMPORT_PRESERVATION_WINDOWS"], proof):
            verified = self.report(code, b"\xc3")
            changed = self.report(code[:-2] + b"\x40\xc3", b"\xc3")
        self.assertEqual(verified["register_import_calls"], {"0x0040200B": "0x00581000"})
        self.assertEqual(changed["register_import_calls"], {})
        self.assertEqual(changed["unresolved_indirect_sites"], {"0x0040200B": "call"})

    def test_requires_the_same_slot_at_every_reaching_predecessor(self):
        setup = self.load_ebx(self.slot) + b"\x75\x06"
        for second, expected in ((self.slot, {"0x0040200E": "0x00581000"}), (self.slot + 4, {})):
            with self.subTest(second=hex(second)):
                report = self.report(setup + self.load_ebx(second) + bytes.fromhex("FF D3 C3"))
                self.assertEqual(report["register_import_calls"], expected)
                self.assertEqual(report["unresolved_indirect_sites"], {} if expected else {"0x0040200E": "call"})

    def test_drops_unknown_callees_and_overwritten_registers(self):
        cases = (
            (self.load_ebx(self.slot) + bytes.fromhex("E8 75 00 00 00 FF D3 C3"), "0x0040200B"),
            (self.load_ebx(self.slot) + bytes.fromhex("FF D3 B3 00 FF D3 C3"), "0x0040200A"),
            (b"\xa1" + struct.pack("<I", self.slot) + bytes.fromhex("FF D0 FF D0 C3"), "0x00402007"),
        )
        for code, site in cases:
            with self.subTest(site=site):
                report = self.report(code)
                self.assertEqual(report["register_import_calls"], {})
                self.assertEqual(report["unresolved_indirect_sites"], {site: "call"})

    def test_does_not_prove_a_null_import_table_entry(self):
        code = self.load_ebx(self.slot) + bytes.fromhex("FF D3 4E 75 FB C3")
        report = self.report(code, imports=(0, 0x80000002))
        self.assertEqual(report["register_import_calls"], {})
        self.assertEqual(report["unresolved_indirect_sites"], {"0x00402006": "call"})


class VQACallbackTest(unittest.TestCase):
    def report(self, start, code, image_code=None):
        manifest = {
            "data": [],
            "functions": [{
                "name": "vqa_setup",
                "address": f"0x{start:08X}",
                "size": len(code),
                "sha256": hashlib.sha256(code).hexdigest(),
            }],
        }
        return finder["EntrySearch"](CodeImage(start, code if image_code is None else image_code), manifest).report()

    def callbacks(self, start, code):
        entries = self.report(start, code)["entries"]
        return {
            row["address"]: row["references"]["vqa_frame_callbacks"]
            for row in entries if "vqa_frame_callbacks" in row["references"]
        }

    def test_collects_immediate_writes_to_vqa_decoder_callback_slots(self):
        setup = 0x0055FC50
        expected = {}
        code = b""
        for i, slot in enumerate((0x77C, 0x780, 0x784, 0x788)):
            target = setup + 0x100 + 16 * i
            expected[f"0x{target:08X}"] = [f"0x{setup + len(code):08X}"]
            code += b"\xc7\x86" + struct.pack("<II", slot, target)
        code += b"\xc7\x86" + struct.pack("<II", 0x78C, setup + 0x200)
        code += b"\xc7\x87" + struct.pack("<II", 0x784, setup + 0x210)
        code += b"\xc6\x86" + struct.pack("<I", 0x784) + b"\x90"
        code += b"\xc3"
        self.assertEqual(self.callbacks(setup, code), expected)
        self.assertEqual(self.callbacks(setup + 0x10, code), {})

    def test_collects_only_the_intact_movie_surface_callback_arguments(self):
        start = 0x555C40
        arguments = tuple(start + 0x100 + offset * 16 for offset in range(8))
        setup = b"".join(struct.pack("<BI", 0x68, value) for value in reversed(arguments))
        initializer = finder["VQA_MOVIE_INITIALIZE"]

        def scan(overwrite=b""):
            displacement = initializer - (start + len(setup) + len(overwrite) + 5)
            code = setup + overwrite + struct.pack("<Bi", 0xE8, displacement) + b"\xc3"
            report = self.report(start, code)
            return {row["address"]: row["references"]["vqa_surface_callbacks"]
                    for row in report["entries"] if "vqa_surface_callbacks" in row["references"]}

        expected = {f"0x{arguments[i]:08X}": [f"0x{start + (7 - i) * 5:08X}"] for i in (2, 3, 4, 5)}
        self.assertEqual(scan(), expected)
        del expected[f"0x{arguments[3]:08X}"]
        # mov dword ptr [esp+0xc], 0
        self.assertEqual(scan(bytes.fromhex("C7 44 24 0C 00 00 00 00")), expected)

    def test_resolves_only_the_reviewed_movie_surface_receivers(self):
        constructor = finder["VQA_MOVIE_INITIALIZE"]
        setup = finder["VQA_MOVIE_SURFACE_SETUP_CALL"]
        base = setup - 40
        arguments = tuple(base + 0x100 + offset * 16 for offset in range(8))
        pushes = b"".join(struct.pack("<BI", 0x68, arg) for arg in reversed(arguments))
        argument_sites = {i: base + (7 - i) * 5 for i in (2, 3, 4, 5)}
        caller = pushes + struct.pack("<Bi", 0xE8, constructor - (setup + 5)) + b"\xc3"
        branches = {
            0x5584B7: (bytes.fromhex("FF 16 C3"), 5, 0),
            0x558527: (bytes.fromhex("FF 96 0C 06 00 00 C3"), 4, 0x60C),
            0x558800: (bytes.fromhex("FF A1 04 06 00 00"), 2, 0x604),
            0x558810: (bytes.fromhex("FF A1 08 06 00 00"), 3, 0x608),
        }
        windows = {
            start: (start + len(body), hashlib.sha256(body).hexdigest())
            for start, body in ((base, caller), (constructor, b"\xc3"))
        }
        expected = {
            finder["address"](site): {
                "target": finder["address"](arguments[arg]), "field_offset": offset,
                "argument_index": arg, "installing_call": finder["address"](setup),
                "argument_push": finder["address"](argument_sites[arg]),
            }
            for site, (_, arg, offset) in branches.items()
        }
        for extra_caller, wanted in ((False, expected), (True, {})):
            with self.subTest(extra_caller=extra_caller):
                bodies = {base: caller, constructor: b"\xc3"}
                bodies.update({arg: b"\xc3" for arg in arguments[2:6]})
                bodies.update({site: body for site, (body, _, _) in branches.items()})
                if extra_caller:
                    address = base + 0x300
                    bodies[address] = struct.pack("<Bi", 0xE8, constructor - (address + 5)) + b"\xc3"
                code = bytearray(b"\xcc" * (max(bodies) + 16 - base))
                functions = []
                for address, body in bodies.items():
                    code[address - base:address - base + len(body)] = body
                    functions.append({"name": finder["address"](address), "address": finder["address"](address),
                                      "size": len(body), "sha256": hashlib.sha256(body).hexdigest()})
                with patch.dict(finder["VQA_MOVIE_SURFACE_PUSHES"], argument_sites, clear=True), \
                        patch.dict(finder["VQA_MOVIE_SURFACE_WINDOWS"], windows, clear=True):
                    image = CodeImage(base, bytes(code))
                    report = finder["EntrySearch"](image, {"data": [], "functions": functions}).report()
                self.assertEqual(report["vqa_movie_surface_dispatches"], wanted)
                self.assertEqual(set(report["unresolved_indirect_sites"]), set(expected) - set(wanted))

    def test_collects_frame_callback_pairs_at_a_reviewed_branch_merge(self):
        start = 0x558370
        targets = tuple(start + 0x100 + offset * 16 for offset in range(4))
        pushes = tuple(struct.pack("<BI", 0x68, target) for target in targets)
        # jnz second pair; push first pair; jmp receiver; push second pair; push receiver; call setter
        setup = b"\x75\x0c" + pushes[0] + pushes[1] + b"\xeb\x0a" + pushes[2] + pushes[3] + b"\x50"
        call = start + len(setup)
        setter = finder["VQA_SET_FRAME_CALLBACKS"]
        code = setup + struct.pack("<Bi", 0xE8, setter - (call + 5)) + b"\xc3"
        offsets = {start + 2: 0x788, start + 7: 0x784, start + 14: 0x788, start + 19: 0x784}
        proof = {(start, call): (start, start + len(code), hashlib.sha256(code).hexdigest(), offsets)}
        expected = {f"0x{site:08X}": {"offset": offset, "target": f"0x{target:08X}"}
                    for (site, offset), target in zip(offsets.items(), targets)}
        with patch.dict(finder["VQA_PLAYBACK_CALLBACK_WINDOWS"], proof):
            report = self.report(start, code)
            self.assertEqual(report["vqa_playback_callback_installations"], expected)
            mutated = self.report(start, b"\x74" + code[1:])
            self.assertEqual(mutated["vqa_playback_callback_installations"], {})

    def test_resolves_row_dispatch_only_in_the_verified_function_body(self):
        start = 0x558AA0
        code = bytes.fromhex("FF 65 F8") + b"\xc3" * 32
        end = start + len(code)
        digest = hashlib.sha256(code).hexdigest()
        for base, valid in ((end - 1, True), (end, False)):
            with self.subTest(base=f"{base:08X}"):
                proof = {start: (end, digest, {start: (base, 1)})}
                with patch.dict(finder["VQA_INDEXED_ROW_DISPATCHES"], proof):
                    report = self.report(start, code)
                    self.assertEqual(report["resolved_switches"], ["0x00558AA0"] if valid else [])
                    self.assertEqual(report["unresolved_indirect_sites"], {} if valid else {"0x00558AA0": "jmp"})
                    self.assertEqual([row["address"] for row in report["entries"]], ["0x00558AA0"])
                    changed = self.report(start, code[:-1] + b"\xcc")
                    self.assertEqual(changed["resolved_switches"], [])
                    self.assertEqual(changed["unresolved_indirect_sites"], {"0x00558AA0": "jmp"})

    def test_collects_the_verified_decoder_defaults(self):
        start = finder["VQA_DECODER_OPEN"]
        allocator_site, io_site = 0x55A875, 0x55A882
        allocator, io = 0x562770, 0x562930
        alloc_store = b"\xc7\x45\x04" + struct.pack("<I", allocator)
        io_store = b"\xc7\x45\x00" + struct.pack("<I", io)
        code = b"\x90" * (allocator_site - start) + alloc_store
        code += b"\x90" * (io_site - start - len(code)) + io_store + b"\xc3"
        image_code = code.ljust(io - start + 1, b"\xcc")
        report = self.report(start, code, image_code)
        self.assertEqual(report["vqa_default_callback_installations"], {
            "0x0055A875": {"offset": 0x44, "target": "0x00562770"},
            "0x0055A882": {"offset": 0x40, "target": "0x00562930"},
        })
        defaults = {row["address"]: row["references"]["vqa_default_callbacks"]
                    for row in report["entries"] if "vqa_default_callbacks" in row["references"]}
        self.assertEqual(defaults, {"0x00562770": ["0x0055A875"], "0x00562930": ["0x0055A882"]})

        wrong_register = code.replace(alloc_store, b"\xc7\x46\x04" + struct.pack("<I", allocator))
        wrong_target = wrong_register.replace(io_store, b"\xc7\x45\x00" + struct.pack("<I", io - 1))
        wrong_report = self.report(start, wrong_target, wrong_target.ljust(len(image_code), b"\xcc"))
        self.assertEqual(wrong_report["vqa_default_callback_installations"], {})
        self.assertEqual(self.report(start + 1, code, image_code)["vqa_default_callback_installations"], {})

    def test_records_only_reachable_movie_setting_stores_to_the_expected_receiver(self):
        start = 0x557C70
        cached_site, streamed_site, allocator_site = 0x557E30, 0x557E38, 0x557E40
        streamed_target, allocator_target = 0x558970, 0x5589B0
        code = bytearray(b"\x90" * (allocator_site - start + 11))
        # Jump over the cached-file branch and reach the streamed store.
        struct.pack_into("<Bi", code, 0, 0xE9, streamed_site - (start + 5))
        struct.pack_into("<BBI", code, cached_site - start, 0xC7, 0x07, 0x558990)
        struct.pack_into("<BBI", code, streamed_site - start, 0xC7, 0x07, streamed_target)
        struct.pack_into("<BBII", code, allocator_site - start, 0xC7, 0x85, 0x240, allocator_target)
        code[-1] = 0xC3
        length = allocator_target - start + 1
        report = self.report(start, bytes(code), bytes(code).ljust(length, b"\xcc"))
        self.assertEqual(report["vqa_movie_callback_installations"], {
            "0x00557E38": {"offset": 0x40, "target": "0x00558970"},
            "0x00557E40": {"offset": 0x44, "target": "0x005589B0"},
        })
        self.assertEqual(report["vqa_default_callback_installations"], {})
        code[streamed_site - start + 1] = 0x06  # [esi], with the same stored target
        code[allocator_site - start + 2] = 0x44  # [ebp+0x244], the display setting
        report = self.report(start, bytes(code), bytes(code).ljust(length, b"\xcc"))
        self.assertEqual(report["vqa_movie_callback_installations"], {})

    def test_collects_the_audio_command_write_to_the_live_decoder_clock_slot(self):
        start, site, target = 0x559DB0, 0x559DCC, 0x55A740
        code = b"\x90" * (site - start) + b"\xc7\x41\x50" + struct.pack("<I", target) + b"\xc3"
        report = self.report(start, code, code.ljust(target - start + 1, b"\xcc"))
        self.assertEqual(report["vqa_movie_callback_installations"], {
            "0x00559DCC": {"offset": 0x50, "target": "0x0055A740"},
        })
        row = next(row for row in report["entries"] if row["address"] == "0x0055A740")
        self.assertEqual(row["references"]["vqa_movie_callbacks"], ["0x00559DCC"])

    def test_records_the_reached_frame_cache_store_to_the_live_input_slot(self):
        start, site, target = 0x55CB20, 0x55CD5F, 0x562A90
        store = bytes.fromhex("C7 46 40") + struct.pack("<I", target)
        code = b"\x90" * (site - start) + store + b"\xc3"
        report = self.report(start, code, code.ljust(target - start + 1, b"\xcc"))
        self.assertEqual(report["vqa_frame_cache_callback_installations"], {
            "0x0055CD5F": {"offset": 0x40, "target": "0x00562A90"},
        })
        row = next(row for row in report["entries"] if row["address"] == "0x00562A90")
        self.assertEqual(row["references"]["vqa_frame_cache_callbacks"], ["0x0055CD5F"])
        wrong_field = code.replace(store, store[:2] + b"\x44" + store[3:])
        bypass_store = struct.pack("<Bi", 0xE9, site + len(store) - start - 5) + code[5:]
        for changed in (wrong_field, bypass_store):
            with self.subTest(prefix=changed[:5], store=changed[site-start:site-start+len(store)]):
                report = self.report(start, changed, changed.ljust(target - start + 1, b"\xcc"))
                self.assertEqual(report["vqa_frame_cache_callback_installations"], {})

    def test_audio_buffer_pair_requires_a_reached_unmodified_descriptor_and_call(self):
        start = finder["VQA_OPEN_AUDIO_OUTPUT"]
        first, submit, release, call = 0x561474, 0x561492, 0x56149A, 0x5614A2
        limit, submit_target, release_target = call + 3, 0x561760, 0x5618B0
        arguments = bytes.fromhex("8D 44 24 04 6A 10 50 6A 02 56")
        window = arguments.ljust(submit - first, b"\x90")
        window += bytes.fromhex("C7 44 24 1C") + struct.pack("<I", submit_target)
        window += bytes.fromhex("C7 44 24 20") + struct.pack("<I", release_target)
        window += bytes.fromhex("FF 56 58")
        self.assertEqual(len(window), limit - first)
        code = b"\x90" * (first - start) + window + b"\xc3"
        image = code.ljust(release_target - start + 1, b"\xcc")
        proof = (first, call, limit, hashlib.sha256(window).hexdigest())
        expected = {
            "0x00561492": {"offset": 8, "target": "0x00561760"},
            "0x0056149A": {"offset": 12, "target": "0x005618B0"},
        }
        with patch.dict(finder["VQA_CALLBACK_INSTALLATION_WINDOWS"], {start: proof}):
            report = self.report(start, code, image)
            self.assertEqual(report["vqa_audio_buffer_callback_installations"], expected)
            refs = {row["address"]: row["references"]["vqa_audio_buffer_callbacks"]
                    for row in report["entries"] if "vqa_audio_buffer_callbacks" in row["references"]}
            self.assertEqual(refs, {item["target"]: [site] for site, item in expected.items()})

            changed_argument = code.replace(arguments, arguments[:3] + b"\x08" + arguments[4:])
            short_scope = code[:call-start]
            branch_into_setup = bytes((0x75, release - start - 2)) + code[2:]
            for changed in (changed_argument, short_scope, branch_into_setup):
                with self.subTest(length=len(changed), prefix=changed[:2]):
                    report = self.report(start, changed, changed.ljust(len(image), b"\xcc"))
                    self.assertEqual(report["vqa_audio_buffer_callback_installations"], {})

    def test_records_only_verified_calls_through_the_decoder_allocator_slot(self):
        start = 0x00560000
        # call [esi+0x44]; call [edi+0x44]; call [esi+0x40]; ret
        code = bytes.fromhex("FF 56 44 FF 57 44 FF 56 40 C3")
        proof = {start: (start + len(code), hashlib.sha256(code).hexdigest())}
        with patch.dict(finder["VQA_BUFFER_ALLOCATOR_ROUTINES"], proof):
            report = self.report(start, code)
            self.assertEqual(report["vqa_buffer_allocator_calls"], ["0x00560000"])
            self.assertIn("0x00560000", report["unresolved_indirect_sites"])
            self.assertEqual(self.report(start, code[:-1] + b"\xcc")["vqa_buffer_allocator_calls"], [])
            self.assertEqual(self.report(start + 0x10, code)["vqa_buffer_allocator_calls"], [])

    def test_fixed_movie_allocator_requires_the_reviewed_decoder_callers(self):
        constructor, install = finder["VQA_MOVIE_INITIALIZE"], finder["VQA_MOVIE_BUFFER_INSTALL"]
        base, allocator, target = constructor - 0x20, 0x558740, 0x5589B0
        install_code = b"\xc7\x85" + struct.pack("<II", 0x240, target)
        allocator_call = install + len(install_code)

        def call(site, target):
            return struct.pack("<Bi", 0xE8, target - (site + 5)) + b"\xc3"

        setup = b"\x90" * (install - constructor) + install_code + call(allocator_call, allocator)
        # The second indirect call reads the file slot and keeps its own target.
        allocate = bytes.fromhex("FF 56 44 FF 56 40 C3")
        windows = {site: (site + len(body), hashlib.sha256(body).hexdigest())
                   for site, body in ((constructor, setup), (allocator, allocate))}
        callers = {constructor: (base,), allocator: (allocator_call,)}
        allocate_site = finder["address"](allocator)
        expected = {
            "target": finder["address"](target), "field_offset": 0x44,
            "installing_write": finder["address"](install), "calls": [allocate_site],
        }
        for extra_caller, wanted in ((False, expected), (True, {})):
            with self.subTest(extra_caller=extra_caller):
                bodies = {base: call(base, constructor), constructor: setup, allocator: allocate, target: b"\xc3"}
                if extra_caller:
                    bodies[base + 8] = call(base + 8, allocator)
                code = bytearray(b"\xcc" * (target + 1 - base))
                functions = []
                for address, body in bodies.items():
                    code[address - base:address - base + len(body)] = body
                    functions.append({"name": finder["address"](address), "address": finder["address"](address),
                                      "size": len(body), "sha256": hashlib.sha256(body).hexdigest()})
                with patch.dict(finder["VQA_MOVIE_BUFFER_CALLERS"], callers, clear=True), \
                        patch.dict(finder["VQA_MOVIE_BUFFER_WINDOWS"], windows, clear=True), \
                        patch.dict(finder["VQA_BUFFER_ALLOCATOR_ROUTINES"], {allocator: windows[allocator]}):
                    image = CodeImage(base, bytes(code))
                    report = finder["EntrySearch"](image, {"data": [], "functions": functions}).report()
                self.assertEqual(report["vqa_movie_buffer_dispatch"], wanted)
                self.assertEqual(allocate_site in report["unresolved_indirect_sites"], extra_caller)
                self.assertIn(finder["address"](allocator + 3), report["unresolved_indirect_sites"])

    def test_movie_allocator_operation_requires_an_unambiguous_argument_and_verified_switch(self):
        start = 0x560000
        target = finder["VQA_MOVIE_BUFFER_SELECTOR_WINDOW"][0]
        install = finder["VQA_MOVIE_BUFFER_INSTALL"]
        switch = finder["VQA_MOVIE_BUFFER_SWITCH"]
        table = finder["VQA_MOVIE_BUFFER_TABLE"]
        destinations = (target + 0x16, target + 0x27, target + 0x38, target + 0x38, target + 0x40)
        fmt = finder["address"]
        # Push size, buffer, selector, and decoder before calling the allocator.
        code = bytes.fromhex("6A 20 6A 00 6A 02 56 FF 56 44 C3")
        cases = (
            ("verified", code, 7, True),
            ("unknown selector", code[:4] + b"\xff\xf0" + code[6:], 7, True),
            ("skips selector push", b"\x75\x06" + code, 9, True),
            ("unverified switch", code, 7, False),
        )
        for name, body, call_offset, verified_switch in cases:
            with self.subTest(name=name):
                search = finder["EntrySearch"](CodeImage(start, body), {"data": [], "functions": []})
                proof = (start + len(body), hashlib.sha256(body).hexdigest())
                with patch.dict(finder["VQA_BUFFER_ALLOCATOR_ROUTINES"], {start: proof}):
                    search.walk(start, start + len(body))
                search.vqa_callback_installations["vqa_movie_callbacks"][install] = (0x44, target)
                search.decoded_instructions.update(dict.fromkeys((target, *destinations), 1))
                search.sealed_tables[table] = destinations
                if verified_switch:
                    search.switches[switch] = destinations
                with patch.dict(finder["VQA_MOVIE_BUFFER_CALLERS"], {}, clear=True), \
                        patch.object(search, "matches_code_windows", return_value=True):
                    report = search.report_vqa_movie_buffer_dispatch()
                site = fmt(start + call_offset)
                self.assertEqual(report["calls"], [site])
                if name == "verified":
                    self.assertEqual(report["operation_by_call"], {
                        site: {"selector": 2, "argument_push": fmt(start + 4), "handler": fmt(destinations[0])},
                    })
                else:
                    self.assertFalse(report.get("operation_by_call"))

    def test_movie_stream_route_requires_zero_fill_and_only_the_reviewed_option_references(self):
        slot = finder["VQA_PLAYBACK_OPTIONS"]
        frame_mode = finder["VQA_MOVIE_FRAME_CACHE_MODE"]
        setter = 0x556280
        fill_frame = 0x55CB20
        base = 0x555C80
        stream_call = finder["VQA_MOVIE_STREAM_CALLS"][0]
        frame_call = finder["VQA_MOVIE_FRAME_STREAM_CALLS"][0]
        cache_call = finder["VQA_MOVIE_CACHE_ONLY_INPUT_CALLS"][0]
        stream_install = finder["VQA_MOVIE_STREAM_INSTALL"]
        installer_call = 0x5554AE
        code = bytearray(b"\x90" * (setter + 0x40 - base))
        for value, references in (
            (slot, finder["VQA_PLAYBACK_OPTIONS_REFERENCES"]),
            (frame_mode, finder["VQA_MOVIE_FRAME_CACHE_MODE_REFERENCES"]),
        ):
            for reference in references:
                struct.pack_into("<I", code, reference - base, value)
        windows = {base: (base + len(code), hashlib.sha256(code).hexdigest())}
        callers = {setter: (installer_call,)}
        fill_call = 0x55B01D
        frame_callers = {fill_frame: (fill_call,)}

        cases = ("stock", "initialized option", "extra option reference", "extra setter caller",
                 "initialized frame mode", "extra frame mode reference", "extra frame caller")
        for case in cases:
            with self.subTest(case=case):
                image = CodeImage(base, bytes(code))
                for address, initialized in ((frame_mode, "initialized frame mode"), (slot, "initialized option")):
                    raw_storage = struct.pack("<I", 1) if case == initialized else b""
                    image.sections.append(finder["Section"](
                        ".data", address, len(raw_storage), len(image.data), False, 4, True,
                    ))
                    image.data += raw_storage
                if case in ("extra option reference", "extra frame mode reference"):
                    image.sections.append(finder["Section"](".rdata", 0x580000, 4, len(image.data), False, 4))
                    image.data += struct.pack("<I", slot if case == "extra option reference" else frame_mode)

                search = finder["EntrySearch"](image, {"data": [], "functions": []})
                search.entries[setter]["direct_calls"].add(installer_call)
                search.entries[fill_frame]["direct_calls"].add(fill_call)
                if case == "extra setter caller":
                    search.entries[setter]["direct_calls"].add(installer_call + 5)
                if case == "extra frame caller":
                    search.entries[fill_frame]["direct_calls"].add(fill_call + 5)
                search.decoded_instructions[setter] = 1
                search.indirect.update(dict.fromkeys((stream_call, frame_call, cache_call), "call"))
                search.vqa_callback_installations["vqa_movie_callbacks"][stream_install] = (0x40, setter)
                with patch.dict(finder["VQA_MOVIE_STREAM_CALLERS"], callers, clear=True), \
                        patch.dict(finder["VQA_MOVIE_STREAM_WINDOWS"], windows, clear=True), \
                        patch.dict(finder["VQA_MOVIE_FRAME_STREAM_CALLERS"], frame_callers, clear=True), \
                        patch.dict(finder["VQA_MOVIE_FRAME_STREAM_WINDOWS"], windows, clear=True):
                    dispatch, inactive = search.report_vqa_movie_input_dispatches()
                calls = ()
                if case == "stock":
                    calls = (stream_call, frame_call)
                elif case in ("initialized frame mode", "extra frame mode reference", "extra frame caller"):
                    calls = (stream_call, cache_call)
                expected = {finder["address"](site): finder["address"](setter) for site in calls}
                self.assertEqual(dispatch, expected)
                self.assertEqual(inactive, [finder["address"](cache_call)] if case == "stock" else [])

    def test_stock_movie_output_requires_reviewed_callbacks_and_untouched_defaults(self):
        display_call, clock_call, inactive_call = 0x55B999, 0x562BA6, 0x55AF84
        defaults = finder["VQA_DEFAULT_SETTINGS"]
        format_address = finder["address"]
        for case in ("stock", "unexpected defaults write", "changed display slot", "unverified options"):
            with self.subTest(case=case):
                search = finder["EntrySearch"](CodeImage(0x550000, b"\xc3"), {"data": [], "functions": []})
                installations = search.vqa_callback_installations["vqa_movie_callbacks"]
                installations.update(finder["VQA_MOVIE_OUTPUT_INSTALLATIONS"])
                if case == "changed display slot":
                    installations[0x557E4A] = (0x48, 0x558A24)
                if case == "unexpected defaults write":
                    search.reviewed_absolute_writes[defaults].add(0x555555)
                search.indirect.update(dict.fromkeys((display_call, clock_call, inactive_call), "call"))
                search.decoded_instructions.update(dict.fromkeys((0x558A20, 0x559C40, 0x55A740), 1))

                with patch.dict(finder["VQA_MOVIE_OUTPUT_CALLERS"], {}, clear=True), \
                        patch.dict(finder["VQA_MOVIE_OUTPUT_CALLBACK_REFERENCES"], {}, clear=True), \
                        patch.object(search, "matches_code_windows", return_value=True), \
                        patch.object(search, "matches_absolute_global_references", return_value=True), \
                        patch.object(search, "matches_vqa_zero_filled_global", return_value=case != "unverified options"):
                    dispatch = search.report_vqa_movie_output_dispatch()
                expected = {}
                if case == "stock":
                    expected = {
                        "fixed_calls": {format_address(display_call): "0x00558A20"},
                        "runtime_targets": {format_address(clock_call): ["0x00559C40", "0x0055A740"]},
                        "inactive_calls": [format_address(inactive_call)],
                    }
                self.assertEqual(dispatch, expected)

    def test_vqa_directx_method_requires_the_reviewed_vtable_offset(self):
        base = 0x550000
        call = finder["address"](base)
        methods = {"IDirectDrawSurface": {0x64: ("Lock", (base,))}}
        # Keep the numeric destination unresolved because the interface
        # implementation is supplied by the host rather than GAME.EXE.
        for offset in (0x64, 0x68):
            with self.subTest(offset=offset):
                code = bytes((0xFF, 0x51, offset, 0xC3))
                manifest = {"data": [], "functions": [{
                    "name": "call_surface_method", "address": call, "size": len(code),
                    "sha256": hashlib.sha256(code).hexdigest(),
                }]}
                search = finder["EntrySearch"](CodeImage(base, code), manifest)
                with patch.dict(finder["VQA_DIRECTX_METHOD_CALLS"], methods, clear=True), \
                        patch.dict(finder["VQA_DIRECTX_CREATION_THUNKS"], {}, clear=True), \
                        patch.object(search, "matches_code_windows", return_value=True):
                    report = search.report()
                expected = {}
                if offset == 0x64:
                    expected = {call: {"interface": "IDirectDrawSurface", "method": "Lock", "vtable_offset": 0x64}}
                self.assertEqual(report["vqa_directx_methods"], expected)
                self.assertEqual(report["unresolved_indirect_sites"], {call: "call"})

    def test_display_directdraw_call_requires_object_provenance(self):
        base = 0x480000
        thunk, slot = base + 0x10, base + 0x80
        call = finder["address"](base)
        code = b"\xff\x51\x2c\xc3"
        manifest = {"data": [], "functions": [{
            "name": "flip_display_surface", "address": call, "size": len(code),
            "sha256": hashlib.sha256(code).hexdigest(),
        }]}
        proof = base + 0x20
        windows = ((proof, proof + 1, hashlib.sha256(b"\x90").hexdigest()),)
        methods = {"IDirectDrawSurface": {0x2C: ("Flip", (base,))}}
        for valid_window, valid_thunk in ((True, True), (False, True), (True, False)):
            with self.subTest(valid_window=valid_window, valid_thunk=valid_thunk):
                operand = slot if valid_thunk else slot + 4
                creation = b"\xff\x25" + struct.pack("<I", operand)
                image_code = code.ljust(thunk - base, b"\x90") + creation
                instruction = b"\x90" if valid_window else b"\xcc"
                image = CodeImage(base, image_code.ljust(proof - base, b"\x90") + instruction)
                image.iat_start, image.iat_end = slot, slot + 4
                search = finder["EntrySearch"](image, manifest)
                with patch.dict(finder["DISPLAY_DIRECTDRAW_METHOD_CALLS"], methods, clear=True), \
                        patch.dict(finder["DIRECTDRAW_CREATION_THUNKS"], {thunk: slot}, clear=True), \
                        patch.dict(search.report.__globals__, {"DISPLAY_DIRECTDRAW_WINDOWS": windows}):
                    report = search.report()
                expected = {}
                if valid_window and valid_thunk:
                    expected = {call: {"interface": "IDirectDrawSurface", "method": "Flip", "vtable_offset": 0x2C}}
                self.assertEqual(report["display_directdraw_methods"], expected)
                self.assertEqual(report["unresolved_indirect_sites"], {call: "call"})

    def test_directinput_distinguishes_factory_and_device_with_the_same_offset(self):
        start, factory, device = 0x47D900, 0x6F7A2C, 0x6F7A34
        body = bytes.fromhex("8B 08 50 FF 51 0C C3")
        code = b"\xa1" + struct.pack("<I", factory) + body
        second = start + len(code)
        code += b"\xa1" + struct.pack("<I", device) + body
        calls = {finder["address"](site + 8): "call" for site in (start, second)}
        windows = ((start, start + len(code), hashlib.sha256(code).hexdigest()),)
        methods = {
            "IDirectInputA": {0x0C: ("CreateDevice", (start + 8,))},
            "IDirectInputDeviceA": {0x0C: ("GetCapabilities", (second + 8,))},
        }
        redirected = code[:second - start + 1] + struct.pack("<I", factory) + body
        for image_code, verified in ((code, True), (redirected, False)):
            with self.subTest(verified=verified):
                image = CodeImage(start, image_code)
                size = second - start
                manifest = {"data": [], "functions": [
                    {"name": name, "address": finder["address"](site), "size": size,
                     "sha256": hashlib.sha256(image.read(site, size)).hexdigest()}
                    for name, site in (("create_mouse_device", start), ("read_mouse_capabilities", second))
                ]}
                search = finder["EntrySearch"](image, manifest)
                with patch.dict(finder["DIRECTINPUT_METHOD_CALLS"], methods, clear=True), \
                        patch.dict(finder["DIRECTINPUT_CREATION_THUNKS"], {}, clear=True), \
                        patch.dict(search.report.__globals__, {"DIRECTINPUT_WINDOWS": windows}):
                    report = search.report()
                expected = {
                    finder["address"](site): {"interface": interface, "method": method, "vtable_offset": 0x0C}
                    for interface, offsets in methods.items()
                    for method, (site,) in offsets.values()
                } if verified else {}
                self.assertEqual(report["directinput_methods"], expected)
                self.assertEqual(report["unresolved_indirect_sites"], calls)
                self.assertEqual(report["unresolved_indirect_contexts"],
                                 {site: ["directinput_methods"] for site in expected})

    def test_audio_buffer_dispatch_requires_the_reviewed_descriptor_slot_write(self):
        base, slot = 0x0055A200, 0x83A9A0
        source = 0x561492
        target = base + 0x100
        store = b"\x89\x15" + struct.pack("<I", slot)
        window = (base + len(store), hashlib.sha256(store).hexdigest())
        unexpected = b"\xff\x05" + struct.pack("<I", slot)
        for extra in (b"", unexpected):
            with self.subTest(extra=extra):
                site = base + len(store) + len(extra)
                body = store + extra + b"\xff\x15" + struct.pack("<I", slot) + b"\xc3"
                image = CodeImage(base, body.ljust(target - base, b"\xcc") + b"\xc3")
                functions = [
                    {"name": finder["address"](start), "address": finder["address"](start),
                     "size": size, "sha256": hashlib.sha256(image.read(start, size)).hexdigest()}
                    for start, size in ((base, len(body)), (target, 1))
                ]
                search = finder["EntrySearch"](image, {"data": [], "functions": functions})
                # The independently checked movie and descriptor argument
                # stores are inputs to this callback routing check.
                movie_callbacks = search.vqa_callback_installations["vqa_movie_callbacks"]
                movie_callbacks[finder["VQA_MOVIE_AUDIO_INSTALL"]] = (0x58, target)
                search.vqa_callback_installations["vqa_audio_buffer_callbacks"][source] = (8, target)
                slots = {slot: (base, source, 8, (site,))}
                with patch.dict(finder["VQA_MOVIE_AUDIO_CALLERS"], {}, clear=True), \
                        patch.dict(finder["VQA_MOVIE_AUDIO_CALLBACK_REFERENCES"], {}, clear=True), \
                        patch.dict(finder["VQA_MOVIE_AUDIO_WINDOWS"], {base: window}, clear=True), \
                        patch.dict(finder["VQA_MOVIE_AUDIO_DESCRIPTOR_SLOTS"], slots, clear=True):
                    report = search.report()
                expected = {} if extra else {finder["address"](site): finder["address"](target)}
                self.assertEqual(report["vqa_movie_audio_dispatches"], expected)
                self.assertEqual(finder["address"](site) in report["unresolved_indirect_sites"], bool(extra))


class ObjectCollisionDispatchTest(unittest.TestCase):
    def test_requires_the_pushed_receiver_the_register_load_and_the_registration_table(self):
        start, table = 0x402000, 0x5C1000
        direct = bytes.fromhex("56 FF 96 B8 02 00 00")
        register = bytes.fromhex("8B 8E B8 02 00 00 56 FF D1")
        parser = bytes.fromhex("FF D2 C3")
        register_start = start + len(direct)
        direct_site, register_site = start + 1, register_start + 7
        parser_site = register_start + len(register)
        registration = struct.pack("<IIII", table + 32, start, 8, parser_site) + bytes(16)
        config = (0x2B8, ("object", "other", "normal"), table, 1, parser_site, (
            (table, table + len(registration), hashlib.sha256(registration).hexdigest()),
        ))
        register_window = register_start, parser_site, hashlib.sha256(register).hexdigest()

        cases = (
            (direct, register, [4, 12], [direct_site, register_site]),
            (b"\x50" + direct[1:], register, [4, 12], [register_site]),
            (direct, b"\x8b\x88" + register[2:], [4, 12], [direct_site]),
            (direct, register, [4], []),
        )
        for direct_code, register_code, offsets, expected in cases:
            with self.subTest(direct=direct_code.hex(), register=register_code.hex(), offsets=offsets):
                code = direct_code + register_code + parser
                image = CodeImage(start, code)
                data = registration + b"CollisionFixture\0"
                image.sections.append(finder["Section"](".rdata", table, len(data), len(image.data), False, len(data)))
                image.data += data
                manifest = {
                    "functions": [{"name": "fixture", "address": hex(start), "size": len(code),
                                   "sha256": hashlib.sha256(code).hexdigest()}],
                    "data": [{"name": "registration", "address": hex(table), "size": len(registration),
                              "sha256": hashlib.sha256(registration).hexdigest(), "callback_table_stride": 16,
                              "callback_table_offsets": offsets}],
                }
                with patch.dict(finder["OBJECT_COLLISION_DEATH_REGISTRATIONS"], {"collision": config}, clear=True), \
                        patch.dict(finder["OBJECT_COLLISION_DEATH_REGISTER_CALLS"],
                                   {"collision": {register_site: register_window}}, clear=True), \
                        patch.dict(finder["EntrySearch"].report_object_collision_death_dispatches.__globals__,
                                   {"OBJECT_COLLISION_FIELD_CALL_SITES": (direct_site,)}):
                    report = finder["EntrySearch"](image, manifest).report()
                dispatch = report["object_collision_death_dispatches"].get("collision", {})
                self.assertEqual(dispatch.get("calls", []), [finder["address"](site) for site in expected])
                if 12 not in offsets:
                    self.assertEqual(dispatch, {})
                    continue
                self.assertEqual(dispatch["registered_targets"], [finder["address"](start)])
                self.assertEqual(dispatch["parameter_parsers"], [finder["address"](parser_site)])
                self.assertEqual(dispatch["parameter_parser_call"], finder["address"](parser_site))
                for site in expected:
                    self.assertEqual(report["unresolved_indirect_sites"][finder["address"](site)], "call")


class ObjectTransferDispatchTest(unittest.TestCase):
    def test_classifies_only_verified_context_arguments(self):
        start, table = 0x402000, 0x5C1000
        plain = bytes.fromhex("6A 00 56 FF 96 C0 02 00 00")
        region = bytes.fromhex("8D 4C 24 48 51 56 FF 96 C0 02 00 00")
        plain_site, region_site = start + 3, start + len(plain) + 6
        region_window = (start + len(plain), start + len(plain) + len(region), hashlib.sha256(region).hexdigest())
        registration = struct.pack("<IIII", table + 16, start, 0, 0)
        table_window = (table, table + len(registration), hashlib.sha256(registration).hexdigest())
        registration_proof = (table, 1, (table_window,))
        definitions = finder["EntrySearch"].report_object_transfer_dispatches.__globals__
        cases = (
            (plain, region, True, {plain_site: "null", region_site: "region_bounds"}),
            (b"\x6a\x01" + plain[2:], region, True, {region_site: "region_bounds"}),
            (plain, region[:3] + b"\x4c" + region[4:], True, {plain_site: "null"}),
            (plain, region, False, {}),
        )
        for plain_code, region_code, verified_table, expected in cases:
            with self.subTest(plain=plain_code.hex(), region=region_code.hex(), verified=verified_table):
                code = plain_code + region_code + b"\xc3"
                image = CodeImage(start, code)
                data = registration + b"TransferFixture\0"
                image.sections.append(finder["Section"](".rdata", table, len(data), len(image.data), False, len(data)))
                image.data += data
                record = {"name": "xfer table", "address": hex(table), "size": len(registration),
                          "sha256": hashlib.sha256(registration).hexdigest()}
                if verified_table:
                    record["callback_table_stride"] = 8
                manifest = {
                    "functions": [{"name": "fixture", "address": hex(start), "size": len(code),
                                   "sha256": hashlib.sha256(code).hexdigest()}],
                    "data": [record],
                }
                with patch.dict(definitions, {
                    "OBJECT_TRANSFER_REGISTRATION": registration_proof,
                    "OBJECT_TRANSFER_NULL_PUSH_CALLS": (plain_site,),
                    "OBJECT_TRANSFER_CONTEXT_WINDOWS": {region_site: ("region_bounds", region_window)},
                }):
                    report = finder["EntrySearch"](image, manifest).report()
                dispatch = report["object_transfer_dispatches"]
                self.assertEqual(dispatch.get("context_by_call", {}),
                                 {finder["address"](site): context for site, context in expected.items()})
                if verified_table:
                    self.assertEqual(dispatch["registered_targets"], [finder["address"](start)])
                for site in (plain_site, region_site):
                    self.assertEqual(report["unresolved_indirect_sites"][finder["address"](site)], "call")


class ObjectUseDispatchTest(unittest.TestCase):
    def test_requires_verified_registration_and_item_as_second_argument(self):
        start, table = 0x402000, 0x5C1000
        dispatch = bytes.fromhex("56 57 FF 96 DC 02 00 00")
        parser_call = start + len(dispatch)
        parser_target = parser_call + 2
        registration = struct.pack("<IIII", table + 32, start, 4, parser_target) + bytes(16)
        table_hash = hashlib.sha256(registration).hexdigest()
        table_window = (table, table + len(registration), table_hash)
        data = registration + b"UseFixture\0"
        definitions = finder["EntrySearch"].report_object_use_dispatches.__globals__
        fmt = finder["address"]
        cases = (
            ("item then owner", dispatch, dispatch, [4, 12], True),
            ("owner then item", bytes.fromhex("57 56") + dispatch[2:], None, [4, 12], False),
            ("missing owner push", bytes.fromhex("56 90") + dispatch[2:], None, [4, 12], False),
            ("unverified window", b"\x56\x50" + dispatch[2:], dispatch, [4, 12], False),
            ("missing parser field", dispatch, dispatch, [4], False),
        )
        call = start + 2
        for name, body, proof, offsets, recognized in cases:
            with self.subTest(name=name):
                code = body + bytes.fromhex("FF D3 C3")
                image = CodeImage(start, code)
                image.sections.append(finder["Section"](".rdata", table, len(data), len(image.data), False, len(data)))
                image.data += data
                manifest = {
                    "functions": [{"name": "fixture", "address": fmt(start), "size": len(code),
                                   "sha256": hashlib.sha256(code).hexdigest()}],
                    "data": [{"name": "use table", "address": fmt(table), "size": len(registration),
                              "sha256": table_hash, "callback_table_stride": 16, "callback_table_offsets": offsets}],
                }
                window = (start, parser_call, hashlib.sha256(proof or body).hexdigest())
                with patch.dict(definitions, {
                    "OBJECT_USE_REGISTRATION": (table, 1, parser_call, (table_window,)),
                    "OBJECT_USE_DISPATCH_WINDOWS": {call: ("inventory_use", window)},
                }):
                    report = finder["EntrySearch"](image, manifest).report()["object_use_dispatches"]
                if offsets == [4]:
                    self.assertEqual(report, {})
                    continue
                self.assertEqual(report["parameter_parsers"], [fmt(parser_target)])
                self.assertEqual(report["parameter_parser_call"], fmt(parser_call))
                self.assertEqual(report["context_by_call"], {fmt(call): "inventory_use"} if recognized else {})


class ObjectPickupDropDispatchTest(unittest.TestCase):
    def test_register_call_requires_the_item_field_and_verified_window(self):
        start, table = 0x402000, 0x5C2000
        dispatch = bytes.fromhex("8B 86 C4 02 00 00 6A 01 6A 01 56 57 FF D0")
        call, parser_call = start + 12, start + len(dispatch)
        parser_target = parser_call + 2
        data = struct.pack("<III", table + 24, start, parser_target) + bytes(12)
        data_hash = hashlib.sha256(data).hexdigest()
        table_proof = (table, table + len(data), data_hash)
        arguments = ("owner", "item", "report_pickup", "report_equip")
        registration = {"pickup": (0x2C4, arguments, table, 1, parser_call, (table_proof,))}
        definitions = finder["EntrySearch"].report_object_pickup_drop_dispatches.__globals__
        fmt = finder["address"]
        cases = (
            ("item pickup field", dispatch, dispatch, True),
            ("owner pickup field", b"\x8b\x87" + dispatch[2:], None, False),
            ("item drop field", dispatch[:2] + b"\xc8" + dispatch[3:], None, False),
            ("unrelated call register", dispatch[:-1] + b"\xd1", None, False),
            ("mismatched instruction window", dispatch[:11] + b"\x53" + dispatch[12:], dispatch, False),
        )
        for name, body, original, recognized in cases:
            with self.subTest(name=name):
                code = body + bytes.fromhex("FF D3 C3")
                image = CodeImage(start, code)
                names = data + b"PickupFixture\0"
                image.sections.append(finder["Section"](".rdata", table, len(names), len(image.data), False, len(names)))
                image.data += names
                manifest = {
                    "functions": [{"name": "fixture", "address": fmt(start), "size": len(code),
                                   "sha256": hashlib.sha256(code).hexdigest()}],
                    "data": [{"name": "pickup table", "address": fmt(table), "size": len(data),
                              "sha256": data_hash, "callback_table_stride": 12, "callback_table_offsets": [4, 8]}],
                }
                window = (start, parser_call, hashlib.sha256(original or body).hexdigest())
                with patch.dict(definitions, {
                    "OBJECT_PICKUP_DROP_REGISTRATIONS": registration,
                    "OBJECT_PICKUP_DROP_DISPATCH_WINDOWS": {"pickup": {call: ("inventory_placement", start, window)}},
                }):
                    report = finder["EntrySearch"](image, manifest).report()["object_pickup_drop_dispatches"]["pickup"]
                self.assertEqual(report["registered_targets"], [fmt(start)])
                self.assertEqual(report["parameter_parsers"], [fmt(parser_target)])
                self.assertEqual(report["parameter_parser_call"], fmt(parser_call))
                expected = {fmt(call): "inventory_placement"} if recognized else {}
                self.assertEqual(report["context_by_call"], expected)


class ObjectCreationDispatchTest(unittest.TestCase):
    def test_create_targets_require_the_reviewed_call_and_registration(self):
        start, table = 0x402000, 0x5C3000
        fmt = finder["address"]
        dispatcher = bytes.fromhex("8B AD D8 00 00 00 85 ED 74 03 53 FF D5 C3")
        call, target = start + 11, start + len(dispatcher)
        rows = struct.pack("<IIIIII", table + 36, 0, 0, table + 45, target, 0) + bytes(12)
        data = rows + b"NoCreate\0CreateFixture\0"
        windows = (
            (start, target, hashlib.sha256(dispatcher).hexdigest()),
            (table, table + len(rows), hashlib.sha256(rows).hexdigest()),
        )
        for name in ("verified", "unregistered table", "changed argument"):
            with self.subTest(name=name):
                body = dispatcher if name != "changed argument" else dispatcher[:10] + b"\x51" + dispatcher[11:]
                code = body + b"\xc3"
                image = CodeImage(start, code)
                image.sections.append(finder["Section"](".rdata", table, len(data), len(image.data), False, len(data)))
                image.data += data
                record = {"name": "creation table", "address": fmt(table), "size": len(rows),
                          "sha256": hashlib.sha256(rows).hexdigest()}
                if name != "unregistered table":
                    record["callback_table_stride"] = 12
                manifest = {
                    "functions": [{"name": "creation fixture", "address": fmt(start), "size": len(code),
                                   "sha256": hashlib.sha256(code).hexdigest()}],
                    "data": [record],
                }
                proof = {"create": (call, table, 12, 2, ("object",), windows)}
                with patch.dict(finder["OBJECT_CREATION_DISPATCHES"], proof, clear=True):
                    report = finder["EntrySearch"](image, manifest).report()
                expected = {}
                if name == "verified":
                    expected = {"create": {"call": fmt(call), "arguments": ["object"],
                                           "registration_table": fmt(table), "registered_targets": [fmt(target)]}}
                self.assertEqual(report["object_creation_dispatches"], expected)
                self.assertIn(fmt(call), report["unresolved_indirect_sites"])


class ObjectInitUpdateDispatchTest(unittest.TestCase):
    def test_zero_size_row_cannot_supply_the_stock_init_parser_target(self):
        start, table = 0x402000, 0x5C3000
        dispatch = bytes.fromhex("8B 86 B0 02 00 00 6A 00 56 FF D0")
        call, parser_call = start + 9, start + len(dispatch)
        first_parser, second_parser = parser_call + 2, parser_call + 3
        code = dispatch + bytes.fromhex("FF D3 C3 C3")
        first_name, second_name = b"InitFixture\0", b"ZeroSizeFixture\0"
        fmt = finder["address"]
        definitions = finder["EntrySearch"].report_object_init_update_dispatches.__globals__
        window = (start, parser_call, hashlib.sha256(dispatch).hexdigest())
        for other_size in (0, 4):
            with self.subTest(other_size=other_size):
                registration = struct.pack("<IIIIIIII", table + 48, start, 8, first_parser,
                                           table + 48 + len(first_name), 0, other_size, second_parser) + bytes(16)
                table_hash = hashlib.sha256(registration).hexdigest()
                table_window = (table, table + len(registration), table_hash)
                data = registration + first_name + second_name
                image = CodeImage(start, code)
                image.sections.append(finder["Section"](".rdata", table, len(data), len(image.data), False, len(data)))
                image.data += data
                manifest = {
                    "functions": [{"name": "fixture", "address": fmt(start), "size": len(code),
                                   "sha256": hashlib.sha256(code).hexdigest()}],
                    "data": [{"name": "init table", "address": fmt(table), "size": len(registration),
                              "sha256": table_hash, "callback_table_stride": 16, "callback_table_offsets": [4, 12]}],
                }
                with patch.dict(definitions, {
                    "OBJECT_INIT_UPDATE_REGISTRATIONS": {"init": (0x2B0, table, 2, parser_call, (table_window,))},
                    "OBJECT_INIT_UPDATE_DISPATCH_WINDOWS": {"init": {call: ("pending_world_object", start, window)}},
                }):
                    report = finder["EntrySearch"](image, manifest).report()
                init = report["object_init_update_dispatches"]["init"]
                self.assertEqual(init["parameter_parsers"], [fmt(first_parser), fmt(second_parser)])
                self.assertEqual(init["context_by_call"], {fmt(call): "pending_world_object"})
                self.assertIn(fmt(call), report["unresolved_indirect_sites"])
                if other_size:
                    self.assertEqual(init["reachable_parameter_parsers"], [fmt(first_parser), fmt(second_parser)])
                    self.assertIn(fmt(parser_call), report["unresolved_indirect_sites"])
                    self.assertEqual(report["stock_object_parameter_parser_targets"], {})
                else:
                    self.assertEqual(init["reachable_parameter_parsers"], [fmt(first_parser)])
                    self.assertNotIn(fmt(parser_call), report["unresolved_indirect_sites"])
                    self.assertEqual(report["stock_object_parameter_parser_targets"], {fmt(parser_call): fmt(first_parser)})


class WestwoodEventSinkTableTest(unittest.TestCase):
    start = 0x402000
    table = 0x584000
    methods = (0x402100, 0x402110)

    def scan(self, code, content, proof, *, writable=False):
        image = CodeImage(self.start, code)
        image.sections.append(finder["Section"](
            ".rdata", self.table, len(content), len(image.data), False, len(content), writable,
        ))
        image.data += content
        manifest = {"functions": [{
            "name": "initialize_event_sink",
            "address": f"0x{self.start:08X}",
            "size": len(code),
            "sha256": hashlib.sha256(code).hexdigest(),
        }], "data": []}
        with patch.dict(finder["WESTWOOD_EVENT_SINK_TABLES"], {self.start: proof}):
            report = finder["EntrySearch"](image, manifest).report()
        return {row["address"]: row["references"]["westwood_event_sink_methods"]
                for row in report["entries"] if "westwood_event_sink_methods" in row["references"]}

    def test_discovers_unregistered_methods_from_a_reviewed_constructor_store(self):
        content = struct.pack("<II", *self.methods)
        code = b"\xc7\x06" + struct.pack("<I", self.table) + b"\xc3"
        proof = (self.start, self.table, len(self.methods), hashlib.sha256(content).hexdigest())
        self.assertEqual(self.scan(code, content, proof), {
            "0x00402100": ["0x00584000"],
            "0x00402110": ["0x00584004"],
        })

    def test_rejects_unrelated_stores_and_unverified_vtable_bytes(self):
        content = struct.pack("<II", *self.methods)
        store = b"\xc7\x06" + struct.pack("<I", self.table)
        code = b"\x90\x90" + store + b"\xc3"
        proof = (self.start + 2, self.table, len(self.methods), hashlib.sha256(content).hexdigest())
        self.assertEqual(self.scan(b"\xeb\x06" + code[2:], content, proof), {})
        self.assertEqual(self.scan(code.replace(store[:2], b"\xc7\x07"), content, proof), {})
        self.assertEqual(self.scan(code, content, proof, writable=True), {})
        altered = struct.pack("<II", self.methods[0], self.table)
        self.assertEqual(self.scan(code, altered, proof), {})
        invalid_target = (*proof[:3], hashlib.sha256(altered).hexdigest())
        self.assertEqual(self.scan(code, altered, invalid_target), {})

    def test_marks_custom_query_inactive_only_for_the_verified_read_only_interface_map(self):
        code = b"\xff\xd0\xc3"
        site = finder["address"](self.start)
        simple = struct.pack("<IIIIII", 0x584020, 0, 1, 0, 0, 0)
        custom = struct.pack("<IIIIII", 0x584020, 0, 0x402100, 0, 0, 0)
        proof = (self.table, self.table + len(simple), hashlib.sha256(simple).hexdigest())
        manifest = {"data": [], "functions": [{
            "name": "query_interface_map", "address": site, "size": len(code),
            "sha256": hashlib.sha256(code).hexdigest(),
        }]}
        for content, writable, expected in ((simple, False, [site]), (simple, True, []), (custom, False, [])):
            with self.subTest(content=content, writable=writable):
                image = CodeImage(self.start, code)
                image.sections.append(finder["Section"](
                    ".rdata", self.table, len(content), len(image.data), False, len(content), writable,
                ))
                image.data += content
                search = finder["EntrySearch"](image, manifest)
                with patch.dict(search.report.__globals__, {
                    "WESTWOOD_EVENT_SINK_INTERFACE_MAP": proof,
                    "WESTWOOD_EVENT_SINK_WINDOWS": (proof,),
                    "WESTWOOD_EVENT_SINK_QUERY_CALLBACKS": (self.start,),
                }):
                    report = search.report()
                self.assertEqual(report["westwood_event_sink_inactive_queries"], expected)
                self.assertEqual(report["unresolved_indirect_sites"], {site: "call"})


class CRTRuntimeDispatchTest(unittest.TestCase):
    def test_translator_resume_requires_the_verified_frame_registration(self):
        base, handler, site = 0x5665E9, 0x56669F, 0x566709
        registration = finder["CRT_TRANSLATOR_HANDLER_INSTALLATION"]
        continuation_store = finder["CRT_TRANSLATOR_CONTINUATION_STORE"]
        continuation = finder["CRT_TRANSLATOR_CONTINUATION"]
        fmt = finder["address"]
        for variation in ("stock", "other incoming call", "second stored address", "unnamed continuation"):
            with self.subTest(variation=variation):
                code = bytearray(b"\x90" * (site + 3 - base))
                if variation == "other incoming call":
                    code[:5] = b"\xe8" + struct.pack("<i", handler - (base + 5))
                code[registration - base:registration - base + 7] = b"\xc7\x45\xdc" + struct.pack("<I", handler)
                code[continuation_store - base:continuation_store - base + 7] = (
                    b"\xc7\x45\xf0" + struct.pack("<I", continuation))
                code[continuation - base] = 0xC3
                code[site - base:] = b"\xff\x63\x18"
                windows = [(base, handler), (handler, site + 3)]
                if variation != "unnamed continuation":
                    windows.append((continuation, continuation + 1))
                if variation == "second stored address":
                    code.extend(struct.pack("<I", continuation))
                ranges = [(start, end, hashlib.sha256(code[start - base:end - base]).hexdigest())
                          for start, end in windows]
                manifest = {"data": [], "functions": [
                    {"name": f"fixture_{start:X}", "address": fmt(start), "size": end - start, "sha256": digest}
                    for start, end, digest in ranges
                ]}
                search = finder["EntrySearch"](CodeImage(base, bytes(code)), manifest)
                search.add_entry(handler, "manual_exception_frame_callbacks", registration)
                with patch.dict(search.report.__globals__, {
                    "CRT_THREAD_RECORD_CALLBACKS": {0x566668: (0x68, "translate_structured_exception", ranges[0])},
                    "CRT_TRANSLATOR_FRAME_WINDOW": ranges[1],
                }):
                    report = search.report()
                dispatch = report["crt_runtime_dispatches"][fmt(site)]
                self.assertEqual(dispatch["stock_continuation"], fmt(continuation))
                if variation == "stock":
                    self.assertEqual(dispatch["fixed_stock_continuation"], fmt(continuation))
                    self.assertEqual(dispatch["handler_registration"], fmt(registration))
                    self.assertNotIn(fmt(site), report["unresolved_indirect_sites"])
                else:
                    self.assertNotIn("fixed_stock_continuation", dispatch)
                    self.assertEqual(report["unresolved_indirect_sites"][fmt(site)], "jmp")

    def test_global_callback_evidence_requires_the_verified_read_of_that_slot(self):
        base, slot = 0x402000, 0x404000
        fmt = finder["address"]
        for source, verified, expected in ((slot, True, True), (slot + 4, True, False), (slot, False, False)):
            with self.subTest(source=source, verified=verified):
                code = b"\xa1" + struct.pack("<I", source) + b"\xff\xd0\xc3\xc3"
                data = struct.pack("<2I", base + 8, 0)
                image = CodeImage(base, code)
                image.sections.append(finder["Section"](".data", slot, len(data), len(image.data), False, len(data), True))
                image.data += data
                digest = hashlib.sha256(code).hexdigest()
                manifest = {"data": [], "functions": [{
                    "name": "runtime_hook", "address": fmt(base), "size": len(code), "sha256": digest,
                }]}
                search = finder["EntrySearch"](image, manifest)
                site = base + 5
                window = (base, base + len(code), digest if verified else "0" * 64)
                with patch.dict(search.report.__globals__, {
                    "CRT_GLOBAL_CALLBACK_WINDOWS": {window: ((site, base, slot, "runtime_hook"),)},
                }):
                    report = search.report()
                self.assertEqual(report["crt_runtime_dispatches"], {fmt(site): {
                    "callback": "runtime_hook", "slot": fmt(slot), "initial_target": fmt(base + 8),
                }} if expected else {})
                self.assertEqual(fmt(site) in report["unresolved_indirect_contexts"], expected)

    def test_scope_dispatch_requires_the_verified_table_field(self):
        base = 0x402000
        fmt = finder["address"]
        for field, authentic, expected in ((4, True, True), (8, True, False), (4, False, False)):
            with self.subTest(field=field, authentic=authentic):
                code = b"\xff\x54\xb3" + bytes([field]) + b"\xc3"  # call [ebx + esi*4 + field]; ret
                digest = hashlib.sha256(code).hexdigest()
                manifest = {"data": [], "functions": [{
                    "name": "seh_scope_dispatch", "address": fmt(base), "size": len(code), "sha256": digest,
                }]}
                search = finder["EntrySearch"](CodeImage(base, code), manifest)
                window = (base, base + len(code), digest if authentic else "0" * 64)
                with patch.dict(search.report.__globals__, {"CRT_SEH3_SCOPE_DISPATCHES": {window: (
                    (base, finder["X86_REG_EBX"], finder["X86_REG_ESI"], 4, "evaluate_scope_filter"),
                )}}):
                    report = search.report()
                self.assertEqual(report["crt_runtime_dispatches"].get(fmt(base)), {
                    "callback": "evaluate_scope_filter", "scope_table_offset": 8, "scope_index_offset": 12,
                    "scope_row_size": 12, "callback_field_offset": 4,
                } if expected else None)
                self.assertEqual(fmt(base) in report["unresolved_indirect_contexts"], expected)


class SectionTransferDispatchTest(unittest.TestCase):
    def test_write_requires_the_registered_callback_column_and_advance_stride(self):
        base, table = 0x402000, 0x404000
        fmt = finder["address"]
        for field, stride, expected in ((4, 8, True), (0, 8, False), (4, 12, False)):
            with self.subTest(field=field, stride=stride):
                # mov ebx, table; mov esi, ebx; call [esi+field]; add esi, stride
                code = b"\xbb" + struct.pack("<I", table) + b"\x8b\xf3\xff\x56" + bytes([field])
                code += b"\x83\xc6" + bytes([stride]) + b"\xc3\xc3"
                rows = struct.pack("<4I", table + 16, base + 14, 0, 0)
                data = rows + b"MapInfo\0".ljust(64, b"\0")
                image = CodeImage(base, code)
                image.sections.append(finder["Section"](".data", table, len(data), len(image.data), False, len(data), True))
                image.data += data
                window = (base, base + len(code), hashlib.sha256(code).hexdigest())
                manifest = {
                    "functions": [{"name": "write", "address": fmt(base), "size": len(code), "sha256": window[2]}],
                    "data": [{"name": "sections", "address": fmt(table), "size": len(rows), "sha256": hashlib.sha256(rows).hexdigest(),
                              "callback_table_stride": 8}],
                }
                search = finder["EntrySearch"](image, manifest)
                call = base + 7
                with patch.dict(search.report.__globals__, {
                    "SECTION_TRANSFER_LOOPS": {call: ("write_map", window, base, base + 5, base + 10)},
                }):
                    report = search.report()
                self.assertEqual(report["section_transfer_dispatches"], {fmt(call): {
                    "transfer": "write_map", "table": fmt(table), "record_size": 8,
                    "records": [{"record": fmt(table), "name": "MapInfo", "stock_target": fmt(base + 14)}],
                }} if expected else {})
                self.assertEqual(fmt(call) in report["unresolved_indirect_contexts"], expected)


class PresentationDispatchTest(unittest.TestCase):
    def test_reports_the_record_field_only_from_the_verified_fade_slot(self):
        base = 0x404000
        fmt = finder["address"]
        for displacement, verified, expected in ((0x14, True, True), (0x18, True, False), (0x14, False, False)):
            with self.subTest(displacement=displacement, verified=verified):
                # EDI points at the countdown, four bytes into the fade slot.
                code = b"\xff\x57" + bytes([displacement]) + b"\xc3"
                digest = hashlib.sha256(code).hexdigest()
                manifest = {"data": [], "functions": [{
                    "name": "fade_slot", "address": fmt(base), "size": len(code), "sha256": digest,
                }]}
                window = (base, base + len(code), digest if verified else "0" * 64)
                search = finder["EntrySearch"](CodeImage(base, code), manifest)
                with patch.dict(search.report.__globals__, {
                    "PRESENTATION_RECORD_CALLBACK_WINDOWS": {
                        window: ((base, None, finder["X86_REG_EDI"], 0x14, 0x18, "draw_fade_slot"),),
                    },
                }):
                    report = search.report()
                records = {fmt(base): {"callback": "draw_fade_slot", "callback_field_offset": 0x18}}
                self.assertEqual(report["presentation_dispatches"], records if expected else {})
                self.assertEqual(fmt(base) in report["unresolved_indirect_contexts"], expected)


class RegisteredGameDispatchTest(unittest.TestCase):
    def test_reports_only_the_registered_column_in_the_verified_dispatcher(self):
        base, table = 0x402000, 0x405000
        fmt = finder["address"]
        rows = struct.pack("<3I", 0, 0, base + 8)
        for field, registered, expected in ((8, True, True), (4, True, False), (8, False, False)):
            with self.subTest(field=field, registered=registered):
                code = b"\xff\x14\x8d" + struct.pack("<I", table + field) + b"\xc3\xc3"
                digest = hashlib.sha256(code).hexdigest()
                manifest = {
                    "functions": [{"name": "dispatch", "address": fmt(base), "size": 8,
                                   "sha256": hashlib.sha256(code[:8]).hexdigest()}],
                    "data": [{"name": "menu_row", "address": fmt(table), "size": len(rows),
                              "sha256": hashlib.sha256(rows).hexdigest(), "callback_table_stride": 12,
                              "callback_table_offsets": [8], "callback_table_indexed": True}] if registered else [],
                }
                image = CodeImage(base, code)
                image.sections.append(finder["Section"](".data", table, len(rows), len(image.data), False, len(rows), True))
                image.data += rows
                window = (base, base + len(code), digest)
                proof = ("menu_action", table + 8, 0, finder["X86_REG_ECX"], 4, (window,))
                search = finder["EntrySearch"](image, manifest)
                with patch.dict(search.report.__globals__, {"GAME_INDEXED_DISPATCHES": {base: proof}}):
                    report = search.report()
                self.assertEqual(report["registered_game_dispatches"], {fmt(base): {
                    "callback": "menu_action", "table": fmt(table), "row_size": 12,
                    "callback_field_offset": 8, "registered_targets": {"0": fmt(base + 8)},
                }} if expected else {})


class PendingPacketDisposalDispatchTest(unittest.TestCase):
    def test_stock_inactivity_requires_a_zero_slot_and_only_stock_callers(self):
        slot, initializer, caller = 0x656EB4, 0x420890, 0x40EA10
        slot_bytes = struct.pack("<I", slot)
        call_sites = {0x420830: 0x42084F, 0x4208F0: 0x42090C}

        def branch(site, opcode):
            return opcode + struct.pack("<i", initializer - (site + 5))

        for case in ("stock", "initialized slot", "extra call", "extra tail jump", "address alias"):
            with self.subTest(case=case):
                prefix = b"\x6a\x00\x6a\x01"
                bodies = {
                    caller: prefix + branch(caller + len(prefix), b"\xe8") + b"\x83\xc4\x08\xc3",
                    initializer: b"\x8b\x4c\x24\x08".ljust(0x4208DE - initializer, b"\x90")
                    + b"\x89\x0d" + slot_bytes + b"\xc3",
                }
                for start, site in call_sites.items():
                    guard = b"\xa1" + slot_bytes + b"\x85\xc0\x74" + bytes([site + 6 - start - 9])
                    bodies[start] = guard.ljust(site - start, b"\x90") + b"\xff\x15" + slot_bytes + b"\xc3"
                if case in ("extra call", "extra tail jump"):
                    alternate = caller + 0x40
                    opcode = b"\xe8" if case == "extra call" else b"\xe9"
                    bodies[alternate] = branch(alternate, opcode) + b"\xc3"

                end = max(start + len(body) for start, body in bodies.items())
                code = bytearray(b"\xcc" * (end - caller))
                windows = {}
                for start, body in bodies.items():
                    code[start - caller:start - caller + len(body)] = body
                    windows[start] = (start, start + len(body), hashlib.sha256(body).hexdigest())
                image = CodeImage(caller, bytes(code))
                data = struct.pack("<I", initializer if case == "address alias" else 0)
                if case == "initialized slot":
                    data += struct.pack("<I", 1)
                image.sections.append(finder["Section"](".data", slot - 4, len(data), len(image.data), False, 8, True))
                image.data += data
                fmt = finder["address"]
                manifest = {"data": [], "functions": [
                    {"name": f"fixture_{start:X}", "address": fmt(start), "size": end - start, "sha256": digest}
                    for start, end, digest in windows.values()
                ]}
                search = finder["EntrySearch"](image, manifest)
                with patch.dict(search.report.__globals__, {
                    "PENDING_PACKET_QUEUE_INITIALIZER": windows[initializer],
                    "PLAYER_PACKET_QUEUE_ALLOCATIONS": windows[caller],
                    "PLAYER_PACKET_QUEUE_ALLOCATION_CALLS": (caller + len(prefix),),
                    "PENDING_PACKET_DISPOSAL_DISPATCHES": {
                        site: ("test_disposal", windows[start]) for start, site in call_sites.items()
                    },
                }):
                    report = search.report()

                for site in call_sites.values():
                    row = report["pending_packet_disposal_dispatches"][fmt(site)]
                    if case == "stock":
                        self.assertIsNone(row["stock_callback"])
                        self.assertEqual(row["stock_initializer_calls"], [fmt(caller + len(prefix))])
                        self.assertNotIn(fmt(site), report["unresolved_indirect_sites"])
                    else:
                        self.assertNotIn("stock_callback", row)
                        self.assertEqual(report["unresolved_indirect_sites"][fmt(site)], "call")


class MonsterDefinitionDispatchTest(unittest.TestCase):
    def test_callback_must_come_from_the_cached_monster_definition(self):
        base = 0x402000
        fmt = finder["address"]
        for definition, callback in ((0x1E4, 0xE4), (0x1E8, 0xE4), (0x1E4, 0xE8)):
            with self.subTest(definition=definition, callback=callback):
                code = (b"\x8b\x97" + struct.pack("<I", definition) +
                        b"\x8b\x82" + struct.pack("<I", callback) + b"\x56\xff\xd0\xc3")
                digest = hashlib.sha256(code).hexdigest()
                window = (base, base + len(code), digest)
                manifest = {"data": [], "functions": [{
                    "name": "action", "address": fmt(base), "size": len(code), "sha256": digest,
                }]}
                search = finder["EntrySearch"](CodeImage(base, code), manifest)
                site = base + 13
                with patch.dict(search.report.__globals__, {
                    "MONSTER_DEFINITION_CALLBACK_WINDOWS": {window: (
                        site, base + 6, base, finder["X86_REG_EDI"], finder["X86_REG_EDX"], 0xE4, "dying",
                    )},
                }):
                    report = search.report()
                if (definition, callback) == (0x1E4, 0xE4):
                    self.assertEqual(report["monster_definition_dispatches"][fmt(site)]["arguments"], ["monster"])
                    self.assertIn("monster_definition_dispatches", report["unresolved_indirect_contexts"][fmt(site)])
                else:
                    self.assertEqual(report["monster_definition_dispatches"], {})
                    self.assertNotIn(fmt(site), report["unresolved_indirect_contexts"])


class GameStreamCallbackDispatchTest(unittest.TestCase):
    def test_send_poll_requires_the_verified_stream_field_and_setup(self):
        base = 0x402000
        fmt = finder["address"]
        for scenario in ("verified", "receive field", "changed setup"):
            with self.subTest(scenario=scenario):
                offset = 0x90 if scenario == "receive field" else 0x8C
                code = b"\xff\x96" + struct.pack("<I", offset) + b"\xc3"
                digest = hashlib.sha256(code).hexdigest()
                window = (base, base + len(code), digest)
                setup_digest = hashlib.sha256(code + b"\x90").hexdigest() if scenario == "changed setup" else digest
                manifest = {"data": [], "functions": [{
                    "name": "flush", "address": fmt(base), "size": len(code), "sha256": digest,
                }]}
                search = finder["EntrySearch"](CodeImage(base, code), manifest)
                with patch.dict(search.report.__globals__, {
                    "GAME_STREAM_CALLBACK_SETUP": (base, base + len(code), setup_digest),
                    "GAME_STREAM_CALLBACK_WINDOWS": {window: ((base, finder["X86_REG_ESI"], 0x8C, "send_poll"),)},
                }):
                    report = search.report()
                self.assertEqual(report["game_stream_callbacks"], {fmt(base): {
                    "callback": "send_poll", "stream_offset": 0x8C, "options_offset": 0x20,
                    "default_target": fmt(0x553D60), "arguments": ["peer_slot", "writable_buffer", "capacity", "context"],
                }} if scenario == "verified" else {})
                self.assertEqual(fmt(base) in report["unresolved_indirect_contexts"], scenario == "verified")


class ForwardedCallbackDispatchTest(unittest.TestCase):
    def test_callback_argument_must_match_the_decoded_frame_slot(self):
        base = 0x402000
        fmt = finder["address"]
        cases = (
            ("55 8b ec ff 55 14 5d c3", 3, None, "ebp", 4, 3, True),
            ("55 8b ec ff 55 10 5d c3", 3, None, "ebp", 4, 3, False),
            ("53 8b 5c 24 0c ff d3 5b c3", 5, 1, "esp", 4, 1, True),
            ("53 8b 5c 24 10 ff d3 5b c3", 5, 1, "esp", 4, 1, False),
        )
        for code, call, load, register, depth, argument, expected in cases:
            with self.subTest(code=code, argument=argument):
                code = bytes.fromhex(code)
                window = (base, base + len(code), hashlib.sha256(code).hexdigest())
                manifest = {"data": [], "functions": [{
                    "name": "callback_caller", "address": fmt(base), "size": len(code), "sha256": window[2],
                }]}
                search = finder["EntrySearch"](CodeImage(base, code), manifest)
                frame = finder["X86_REG_" + register.upper()]
                site = base + call
                load = base + load if load is not None else None
                with patch.dict(search.report.__globals__, {
                    "FORWARDED_CALLBACK_WINDOWS": {window: ((site, load, frame, depth, argument, "callback"),)},
                }):
                    report = search.report()
                self.assertEqual(report["forwarded_callback_dispatches"], {fmt(site): {
                    "callback": "callback", "caller": fmt(base), "callback_argument": argument,
                    "callback_load": fmt(load if load is not None else site),
                    "frame_register": register, "frame_offset": depth + 4 * (argument + 1),
                }} if expected else {})
                self.assertEqual(fmt(site) in report["unresolved_indirect_contexts"], expected)


class ModifierDispatchTest(unittest.TestCase):
    def test_parameter_parser_uses_the_parser_column_of_a_verified_registration(self):
        base, table = 0x402000, 0x404000
        fmt = finder["address"]
        for column, verified in ((8, True), (4, True), (8, False)):
            with self.subTest(column=column, verified=verified):
                code = b"\xbd" + struct.pack("<I", table) + bytes((0x8B, 0x45, column)) + b"\xff\xd0\xc3\xc3\xc3"
                rows = struct.pack("<6I", table + 24, base + 11, base + 12, 0, 0, 0)
                data = rows + b"RegisteredEffect\0".ljust(64, b"\0")
                image = CodeImage(base, code)
                image.sections.append(finder["Section"](".data", table, len(data), len(image.data), False, len(data), True))
                image.data += data
                manifest = {
                    "functions": [{"name": "load", "address": fmt(base), "size": len(code), "sha256": hashlib.sha256(code).hexdigest()}],
                    "data": [{"name": "table", "address": fmt(table), "size": len(rows), "sha256": hashlib.sha256(rows).hexdigest(),
                              "callback_table_stride": 12, "callback_table_offsets": [4, 8]}],
                }
                search = finder["EntrySearch"](image, manifest)
                window = (base, base + len(code), hashlib.sha256(code).hexdigest() if verified else "0" * 64)
                site = base + 8
                with patch.dict(search.report.__globals__, {
                    "MODIFIER_PARSER_DISPATCHES": {site: (base, base + 5, window)},
                }):
                    report = search.report()
                expected = {} if column != 8 or not verified else {fmt(site): {
                    "table": fmt(table), "table_load": fmt(base), "row_size": 12,
                    "parser_offset": 8, "stock_parsers": {"RegisteredEffect": fmt(base + 12)},
                }}
                self.assertEqual(report["modifier_parser_dispatches"], expected)
                self.assertEqual(fmt(site) in report["unresolved_indirect_contexts"], bool(expected))

    def test_effect_target_is_fixed_only_with_equal_branch_and_verified_callee(self):
        base, target = 0x402000, 0x402020
        fmt = finder["address"]
        for compare_branch, pushed, verifies_callee, describes_effect, fixed in (
            (0x75, 0x50, True, True, True),
            (0x74, 0x50, True, True, False),
            (0x75, 0x50, False, True, False),
            (0x75, 0x52, True, False, False),
        ):
            with self.subTest(compare_branch=compare_branch, pushed=pushed, verifies_callee=verifies_callee):
                read_and_compare = b"\x8b\x48\x58\x81\xf9" + struct.pack("<I", target)
                code = read_and_compare + bytes((compare_branch, 3, pushed)) + b"\xff\xd1\xc3"
                body = code.ljust(target - base, b"\xcc") + b"\xc3"
                image = CodeImage(base, body)
                manifest = {"data": [], "functions": [{
                    "name": "apply", "address": fmt(base), "size": len(body), "sha256": hashlib.sha256(body).hexdigest(),
                }]}
                search = finder["EntrySearch"](image, manifest)
                root_window = (base, base + len(code), hashlib.sha256(code).hexdigest())
                callee_digest = hashlib.sha256(b"\xc3").hexdigest() if verifies_callee else "0" * 64
                site = base + 12
                with patch.dict(search.report.__globals__, {
                    "MODIFIER_EFFECT_DISPATCHES": {site: ("test", 0x58, base, None, root_window)},
                    "MODIFIER_EFFECT_TARGET_GUARDS": {site: (base, base + 3, target, ((target, target + 1, callee_digest),))},
                }):
                    report = search.report()
                entry = report["modifier_effect_dispatches"].get(fmt(site))
                self.assertEqual(entry is not None, describes_effect)
                if entry is not None:
                    self.assertEqual(entry.get("fixed_target"), fmt(target) if fixed else None)
                self.assertEqual(fmt(site) in report["unresolved_indirect_sites"], not fixed)


class DrawableRenderDispatchTest(unittest.TestCase):
    def test_accepts_immediate_viewport_and_position_store_after_drawable_push(self):
        base, viewport = 0x402000, 0x404000
        fmt = finder["address"]
        for pushed, field, expected in ((0x50, 0x12C, True), (0x51, 0x12C, False), (0x50, 0x130, False)):
            with self.subTest(pushed=pushed, field=field):
                code = bytes((pushed, 0x68)) + struct.pack("<I", viewport)
                code += b"\x89\x58\x0c\xff\x90" + struct.pack("<I", field) + b"\xc3"
                window = (base, base + len(code), hashlib.sha256(code).hexdigest())
                manifest = {"data": [], "functions": [{
                    "name": "preview", "address": fmt(base), "size": len(code), "sha256": window[2],
                }]}
                search = finder["EntrySearch"](CodeImage(base, code), manifest)
                site = base + 9
                with patch.dict(search.report.__globals__, {
                    "DRAWABLE_RENDER_WINDOWS": {window: ((site, base, "preview"),)},
                }):
                    report = search.report()
                self.assertEqual(report["drawable_render_dispatches"], {fmt(site): {
                    "render": "preview", "drawable_field_offset": 0x12C, "drawable_push": fmt(base),
                    "arguments": ["viewport", "drawable"],
                }} if expected else {})
                self.assertEqual(fmt(site) in report["unresolved_indirect_contexts"], expected)

    def test_npc_overlay_checks_field_alias_and_viewport_getter(self):
        base, getter, viewport = 0x402000, 0x402020, 0x404000
        fmt = finder["address"]
        for call_opcode, matches_getter, expected in ((0x13, True, True), (0x11, True, False), (0x13, False, False)):
            with self.subTest(call_opcode=call_opcode, matches_getter=matches_getter):
                code = b"\x50\x8d\x98\x2c\x01\x00\x00\xe8" + struct.pack("<i", getter - base - 12)
                code += bytes((0x50, 0xFF, call_opcode, 0xC3))
                viewport_code = b"\xb8" + struct.pack("<I", viewport) + b"\xc3"
                body = code.ljust(getter - base, b"\xcc") + viewport_code
                manifest = {"data": [], "functions": [{
                    "name": "npc", "address": fmt(base), "size": len(body), "sha256": hashlib.sha256(body).hexdigest(),
                }]}
                search = finder["EntrySearch"](CodeImage(base, body), manifest)
                proof = (
                    (base, base + len(code), hashlib.sha256(code).hexdigest()),
                    (getter, getter + len(viewport_code), hashlib.sha256(viewport_code).hexdigest() if matches_getter else "0" * 64),
                )
                site = base + 13
                with patch.dict(search.report.__globals__, {
                    "NPC_OVERLAY_DRAW_WINDOWS": proof,
                    "NPC_OVERLAY_DRAW_SITES": {site: (base, base + 1, "npc_overlay")},
                }):
                    report = search.report()
                self.assertEqual(report["drawable_render_dispatches"], {fmt(site): {
                    "render": "npc_overlay", "drawable_field_offset": 0x12C, "drawable_push": fmt(base),
                    "field_address_load": fmt(base + 1), "arguments": ["viewport", "drawable"],
                }} if expected else {})


class QuestPreviewDrawTest(unittest.TestCase):
    def test_links_verified_draw_to_the_cache_slot_used_after_placement(self):
        base, name_address, cache = 0x402000, 0x404000, 0x405000
        factory = b"\x68" + struct.pack("<I", name_address) + b"\xa3" + struct.pack("<I", cache) + b"\xc3"
        renderer = base + 0x20
        fmt = finder["address"]
        search_class = finder["EntrySearch"]
        definitions = search_class.report_quest_preview_draw_dispatches.__globals__
        for read_cache, offset, verified, expected in (
            (cache, 0x12C, True, True),
            (cache + 4, 0x12C, True, False),
            (cache, 0x130, True, False),
            (cache, 0x12C, False, False),
        ):
            with self.subTest(read_cache=read_cache, offset=offset, verified=verified):
                draw = b"\xe8\x00\x00\x00\x00\xa1" + struct.pack("<I", read_cache)
                draw += b"\x50\x53\xff\x90" + struct.pack("<I", offset) + b"\xc3"
                image = CodeImage(base, factory.ljust(renderer - base, b"\xcc") + draw)
                name = b"QuestGoldChest\0".ljust(64, b"\0")
                image.sections.append(finder["Section"](".rdata", name_address, len(name), len(image.data), False, len(name)))
                image.data += name
                manifest = {"data": [], "functions": [
                    {"name": label, "address": fmt(start), "size": len(code), "sha256": hashlib.sha256(code).hexdigest()}
                    for label, start, code in (("factory", base, factory), ("render", renderer, draw))
                ]}
                windows = (
                    (base, base + len(factory), hashlib.sha256(factory).hexdigest()),
                    (renderer, renderer + len(draw), hashlib.sha256(draw).hexdigest() if verified else "0" * 64),
                )
                site = renderer + 12
                with patch.dict(definitions, {
                    "QUEST_PREVIEW_WINDOWS": windows,
                    "QUEST_PREVIEW_CACHE_WRITES": ((base, base + 5),),
                    "QUEST_PREVIEW_DRAW_CALLS": {site: (renderer, renderer + 5)},
                }):
                    report = search_class(image, manifest).report()
                self.assertEqual(report["quest_preview_draw_dispatches"], {fmt(site): {
                    "thing": "QuestGoldChest", "cache": fmt(cache), "publication": fmt(base + 5),
                    "placement_call": fmt(renderer), "cache_reload": fmt(renderer + 5),
                    "drawable_field_offset": 0x12C, "arguments": ["viewport", "drawable"],
                }} if expected else {})
                self.assertEqual(report["unresolved_indirect_sites"], {fmt(site): "call"})

    def test_reads_named_client_draw_records_with_parser_and_draw_addresses(self):
        base, table = 0x402000, 0x404000
        parser_code = b"\xff\xd0\xc3\xc3\xc3"
        body = struct.pack("<12I", table + 48, base + 3, 2, base + 4, table + 56, 0, 0, 0, 0, 0, 0, 0)
        data = body + b"Sprite\0\0NoDraw\0".ljust(128, b"\0")
        image = CodeImage(base, parser_code)
        image.sections.append(finder["Section"](".rdata", table, len(data), len(image.data), False, len(data)))
        image.data += data
        fmt = finder["address"]
        manifest = {"data": [], "functions": [{
            "name": "parser", "address": fmt(base), "size": len(parser_code), "sha256": hashlib.sha256(parser_code).hexdigest(),
        }]}
        search_class = finder["EntrySearch"]
        definitions = search_class.report_client_thing_draw_registrations.__globals__
        windows = (
            (base, base + len(parser_code), hashlib.sha256(parser_code).hexdigest()),
            (table, table + len(body), hashlib.sha256(body).hexdigest()),
        )
        with patch.dict(definitions, {"CLIENT_THING_DRAW_PARSER": base, "CLIENT_THING_DRAW_WINDOWS": windows}):
            report = search_class(image, manifest).report()
        self.assertEqual(report["client_thing_draw_registrations"], {
            "table": fmt(table), "parser_call": fmt(base), "registrations": {
                "Sprite": {"record": fmt(table), "data_kind": 2, "draw": fmt(base + 3), "parse": fmt(base + 4)},
                "NoDraw": {"record": fmt(table + 16), "data_kind": 0, "draw": None, "parse": None},
            },
        })


class SealedSwitchTest(unittest.TestCase):
    def test_requires_the_verified_table_and_mask_for_x87_division(self):
        site = finder["CRT_X87_DIVIDE_BRANCH"]
        table = finder["CRT_X87_DIVIDE_TABLE"]
        start = site - 6
        for mask, rows, expected in ((0x3F, 64, True), (0x7F, 64, False), (0x3F, 63, False)):
            with self.subTest(mask=mask, rows=rows):
                code = bytes.fromhex("83 EC 2C 83 E0") + bytes([mask])
                code += bytes.fromhex("FF 24 85") + struct.pack("<I", table) + b"\xc3" * 64
                image = CodeImage(start, code)
                targets = tuple(range(site + 7, site + 7 + rows))
                targets = (targets[2], targets[0], *targets[2:])
                data = struct.pack(f"<{rows}I", *targets)
                image.sections.append(finder["Section"](".data", table, len(data), len(image.data),
                                                       False, len(data), True))
                image.data += data
                report = finder["EntrySearch"](image, {
                    "functions": [{"name": "x87 dispatcher", "address": hex(start), "size": len(code),
                                   "sha256": hashlib.sha256(code).hexdigest()}],
                    "data": [{"name": "x87 division table", "address": hex(table), "size": len(data),
                              "sha256": hashlib.sha256(data).hexdigest()}],
                }).report()
                self.assertEqual(report["resolved_switches"], [finder["address"](site)] if expected else [])
                self.assertEqual(report["resolved_switch_targets"], {
                    finder["address"](site): [finder["address"](target) for target in targets],
                } if expected else {})
                self.assertEqual(report["unresolved_indirect_sites"], {} if expected else {finder["address"](site): "jmp"})

    def test_uses_the_verified_first_index_of_copy_tables(self):
        decode = Cs(CS_ARCH_X86, CS_MODE_32)
        decode.detail = True
        targets = (0x405350, 0x40537C)
        for site, base, start in (
            (0x40532D, 0x405340, 0x405344), (0x4054A2, 0x405570, 0x405554),
            (0x406FED, 0x407000, 0x407004), (0x407162, 0x407230, 0x407214),
        ):
            with self.subTest(site=site):
                code = b"\xff\x24\x85" + struct.pack("<I", base)
                jump, = decode.disasm(code, site)
                resolved = finder["switch_destinations"](
                    CodeImage(site, code), jump, {}, {start: targets}, lambda dest: dest in targets,
                )
                self.assertEqual(resolved, targets)


if __name__ == "__main__":
    unittest.main()
