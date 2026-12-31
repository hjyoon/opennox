#!/usr/bin/env python3
"""Resolve original indirect call operands and verified callback sources for x86 replay."""

import argparse
from bisect import bisect_left
from hashlib import sha256
import json
from pathlib import Path
import runpy
import struct

from capstone import CS_GRP_CALL, CS_GRP_RET
from capstone.x86_const import X86_OP_IMM, X86_OP_MEM, X86_OP_REG


HERE = Path(__file__).resolve().parent


def operand_description(instruction, operand):
    if operand.type == X86_OP_MEM:
        memory = operand.mem
        assert not memory.segment and operand.size == 4, hex(instruction.address)
        return {
            "base": instruction.reg_name(memory.base) or "",
            "index": instruction.reg_name(memory.index) or "",
            "scale": memory.scale if memory.index else 0,
            "displacement": memory.disp,
        }
    assert operand.size == 4, hex(instruction.address)
    if operand.type == X86_OP_REG:
        return {"register": instruction.reg_name(operand.reg)}
    assert operand.type == X86_OP_IMM
    return {"value": operand.imm & 0xffffffff}


def absolute_slot(operand):
    if operand.type == X86_OP_MEM and not (operand.mem.base or operand.mem.index or operand.mem.segment):
        return operand.mem.disp & 0xffffffff
    return None


def step(instruction):
    return {"address": instruction.address, "length": instruction.size}


class ReplayPlan:
    def __init__(self, search, report):
        self.search = search
        self.report = report
        self.starts = sorted(search.decoded_instructions)

    def prior(self, site, distance):
        offset = bisect_left(self.starts, site)
        for address in reversed(self.starts[bisect_left(self.starts, site - distance):offset]):
            instruction = self.search.instruction(address)
            if instruction is not None:
                yield instruction

    def register_load(self, site, register):
        """Find the closest local move into a register within decoded fallthrough."""
        next_address = site
        for instruction in self.prior(site, 96):
            if (instruction.address + instruction.size != next_address or instruction.group(CS_GRP_CALL)
                    or instruction.group(CS_GRP_RET) or instruction.mnemonic == "jmp"):
                return None
            next_address = instruction.address
            if register not in instruction.regs_access()[1]:
                continue
            if instruction.mnemonic == "mov" and instruction.operands[0].type == X86_OP_REG:
                destination, source = instruction.operands
                if destination.reg == register and source.size == 4:
                    return instruction
            return None
        return None

    def renderer_load(self, site, register, slot, carried):
        if carried:
            # Those raster routines have a separately verified flow from
            # either renderer slot into the callee-saved target register.
            for load in self.prior(site, 0x1400):
                if load.mnemonic != "mov":
                    continue
                destination, source = load.operands
                if destination.type == X86_OP_REG and destination.reg == register and absolute_slot(source) == slot:
                    break
            else:
                raise ValueError(f"missing raster load at {site:#x} for slot {slot:#x}")
        else:
            load = self.register_load(site, register)
            if load is None or absolute_slot(load.operands[1]) != slot:
                raise ValueError(f"missing renderer load at {site:#x} for slot {slot:#x}")
        return step(load)

    def renderer_installations(self):
        result = {}
        for key, record in self.report["renderer_callback_installations"].items():
            slot = int(key, 16)
            stores = []
            for address, target_text in record["stores"].items():
                instruction = self.search.instruction(int(address, 16))
                destination, source = instruction.operands
                assert instruction.mnemonic == "mov" and absolute_slot(destination) == slot
                expected = int(target_text, 16)
                store = {**step(instruction), "target": expected}
                if source.type == X86_OP_IMM:
                    assert source.imm & 0xffffffff == expected
                else:
                    assert source.type == X86_OP_REG
                    register = instruction.reg_name(source.reg)
                    initializer = self.register_load(instruction.address, source.reg)
                    if initializer is not None and initializer.operands[1].type == X86_OP_IMM:
                        assert initializer.operands[1].imm & 0xffffffff == expected
                        store["initializer"] = step(initializer)
                    else:
                        store["register"] = register
                stores.append(store)
            details = {"stores": stores, "targets": [int(a, 16) for a in record["installed_targets"]]}
            if "initial_target" in record:
                details["initial_target"] = int(record["initial_target"], 16)
            if "temporary_reader" in record:
                details["temporary_reader"] = {
                    name: int(value, 16) for name, value in record["temporary_reader"].items()
                }
            result[key] = details
        return result

    def local_callback_source(self, instruction):
        operand = instruction.operands[0]
        if operand.type == X86_OP_REG:
            name = f"0x{instruction.address:08X}"
            for group in ("iterator_visitor_dispatches", "forwarded_callback_dispatches", "crt_comparison_dispatches"):
                context = self.report[group].get(name, {})
                if source := context.get("callback_load"):
                    origin = self.search.instruction(int(source, 16))
                    if (origin.mnemonic == "mov" and origin.operands[0].type == X86_OP_REG
                            and origin.operands[0].reg == operand.reg and origin.operands[1].type == X86_OP_MEM
                            and not origin.operands[1].mem.segment):
                        return {**step(origin), "operand": operand_description(origin, origin.operands[1])}
            load = self.register_load(instruction.address, operand.reg)
            if load is not None:
                origin = load.operands[1]
                if origin.type == X86_OP_MEM and not origin.mem.segment:
                    return {**step(load), "operand": operand_description(load, origin)}
        return None

    def westwood_receiver(self, instruction, context):
        """Trace the checked COM global through the object and its vtable."""
        table = self.register_load(instruction.address, instruction.operands[0].mem.base)
        if table is None:
            return None
        operand = table.operands[1]
        if operand.type != X86_OP_MEM or not operand.mem.base or operand.mem.index or operand.mem.disp:
            return None
        owner = self.register_load(table.address, operand.mem.base)
        if owner is None or absolute_slot(owner.operands[1]) != int(context["object_slot"], 16):
            return None
        return {"object": step(owner), "vtable": step(table), "slot": int(context["object_slot"], 16)}

    def table_cells(self, name):
        """Return the original four-byte cells for an independently verified table."""
        if table := self.report["indexed_callback_calls"].get(name):
            base = int(table["table"], 16) + table.get("field_offset", 0)
            stride = table.get("stride", 4)
            return [(base + stride * index, None) for index in range(table["slots"])]
        if table := self.report["section_transfer_dispatches"].get(name):
            field = table["record_size"] - 4
            return [(int(row["record"], 16) + field, int(row["stock_target"], 16)) for row in table["records"]]
        if table := self.report["audio_driver_methods"].get(name):
            return [(int(table["table"], 16) + table["table_offset"], int(table["stock_target"], 16))]
        return ()

    def stock_entries(self, name):
        entries = []
        for cell, known_target in self.table_cells(name):
            target, = struct.unpack("<I", self.search.image.read(cell, 4))
            assert known_target is None or target == known_target, (name, hex(cell), known_target, target)
            entries.append({"cell": cell, "target": target})
        return entries

    def calls(self):
        for name, kind in self.report["unresolved_indirect_sites"].items():
            if kind != "call":
                continue
            site = int(name, 16)
            instruction = self.search.instruction(site)
            operand = instruction.operands[0]
            assert instruction.mnemonic == "call" and operand.type in (X86_OP_MEM, X86_OP_REG)
            record = {**step(instruction), "operand": operand_description(instruction, operand),
                      "contexts": self.report["unresolved_indirect_contexts"][name]}
            if renderer := self.report["renderer_indirect_calls"].get(name):
                slots = {}
                for key in renderer["slots"]:
                    slot = int(key, 16)
                    if operand.type == X86_OP_MEM:
                        assert absolute_slot(operand) == slot
                        slots[key] = None
                    else:
                        slots[key] = self.renderer_load(site, operand.reg, slot,
                                                        name in self.report["raster_register_call_slots"])
                record["renderer_slots"] = slots
            elif source := self.local_callback_source(instruction):
                record["source_load"] = source

            if stock := self.stock_entries(name):
                assert operand.type == X86_OP_MEM or "source_load" in record, name
                record["stock_table"] = stock

            for group in ("display_directdraw_methods", "westwood_com_interface_calls", "directinput_methods",
                          "vqa_directx_methods", "westwood_connection_point_methods", "westwood_service_methods"):
                context = self.report[group].get(name)
                if context is None or "vtable_offset" not in context:
                    continue
                assert operand.type == X86_OP_MEM and operand.mem.disp == context["vtable_offset"]
                assert operand.mem.base and not operand.mem.index
                record["vtable_offset"] = context["vtable_offset"]
                if group == "westwood_com_interface_calls":
                    receiver = self.westwood_receiver(instruction, context)
                    if receiver is not None:
                        record["receiver"] = receiver
                break
            yield name, record


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--exe", type=Path, required=True)
    parser.add_argument("--manifest", type=Path, default=HERE / "game-exe-functions.json")
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if not __debug__:
        parser.error("the replay plan requires Python assertions")
    image = args.exe.read_bytes()
    manifest_bytes = args.manifest.read_bytes()
    catalog = json.loads(manifest_bytes)
    original_sha = sha256(image).hexdigest()
    if catalog["schema"] != "opennox-game-exe-code-v2" or original_sha != catalog["file_sha256"]:
        parser.error("the original GAME.EXE and catalog hashes must match")
    scanner = runpy.run_path(str(HERE / "find-game-exe-function-entries.py"))
    search = scanner["EntrySearch"](scanner["PE32"](image), catalog)
    report = search.report()
    if set(report["unresolved_indirect_contexts"]) != set(report["unresolved_indirect_sites"]):
        parser.error("every dynamic branch must have an accepted static context")
    planner = ReplayPlan(search, report)
    calls = dict(planner.calls())
    with args.output.open("x") as output:
        json.dump({"game_exe_sha256": original_sha, "manifest_sha256": sha256(manifest_bytes).hexdigest(),
                   "calls": calls, "renderer_installations": planner.renderer_installations()}, output, indent=2)
        output.write("\n")
    print(f"Planned {len(calls)} original dynamic calls with verified source contexts.")


if __name__ == "__main__":
    main()
