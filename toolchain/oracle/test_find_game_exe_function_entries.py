from pathlib import Path
import runpy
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


if __name__ == "__main__":
    unittest.main()
