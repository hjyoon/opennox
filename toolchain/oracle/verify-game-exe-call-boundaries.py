#!/usr/bin/env python3
"""Replay original indirect call boundaries from a verified GAME.EXE call plan.

This suite checks target sources and the x86 call/return contract. The caller's
prior state and unmodeled services are supplied by the fixture. Gameplay and
platform scenarios in verify-game-exe-indirect-dispatch.py run enclosing code.
"""

import argparse
from collections import Counter
from hashlib import sha256
import json
from pathlib import Path

from unicorn.x86_const import (
    UC_X86_REG_EAX, UC_X86_REG_EBP, UC_X86_REG_EBX, UC_X86_REG_ECX, UC_X86_REG_EDI,
    UC_X86_REG_EDX, UC_X86_REG_EIP, UC_X86_REG_ESI, UC_X86_REG_ESP,
)

from game_exe_x86 import OriginalX86


REGISTERS = {
    "eax": UC_X86_REG_EAX, "ebx": UC_X86_REG_EBX,
    "ecx": UC_X86_REG_ECX, "edx": UC_X86_REG_EDX,
    "esi": UC_X86_REG_ESI, "edi": UC_X86_REG_EDI,
    "ebp": UC_X86_REG_EBP, "esp": UC_X86_REG_ESP,
}


def run_step(probe, instruction):
    entry = instruction["address"]
    end = entry + instruction["length"]
    probe.cpu.emu_start(entry, end, count=1)
    assert probe.cpu.reg_read(UC_X86_REG_EIP) == end, hex(entry)


def set_register(probe, name, value):
    probe.cpu.reg_write(REGISTERS[name], value & 0xffffffff)


def get_register(probe, name):
    return probe.cpu.reg_read(REGISTERS[name])


def seed_operand(probe, operand, value, trial):
    if register := operand.get("register"):
        set_register(probe, register, value)
        return
    base, index = operand["base"], operand["index"]
    displacement, scale = operand["displacement"], operand["scale"]
    if index:
        set_register(probe, index, 1 + trial)
    if base and base != "esp" and base != index:
        set_register(probe, base, probe.data + 0x5000 + trial * 0x1000 - displacement)
    address = displacement
    if base:
        address += get_register(probe, base)
    if index:
        address += get_register(probe, index) * scale
    address &= 0xffffffff
    previous = probe.read(address)[0]
    probe.write(address, value)
    return address, previous


def observe_call(probe, instruction, expected):
    site = instruction["address"]
    resume = site + instruction["length"]
    stack = get_register(probe, "esp")
    registers = {name: get_register(probe, name) for name in REGISTERS if name != "esp"}
    args = probe.read(stack, 4)
    probe.cpu.emu_start(site, expected, count=1)
    assert probe.cpu.reg_read(UC_X86_REG_EIP) == expected, (hex(site), hex(expected))
    assert get_register(probe, "esp") == stack - 4 and probe.read(stack - 4) == [resume], hex(site)
    assert all(get_register(probe, name) == value for name, value in registers.items()), hex(site)
    assert probe.read(stack, 4) == args, hex(site)
    result = 0x31500000 | (expected & 0xffff)

    def callback():
        assert [probe.arg(i) for i in range(len(args))] == args
        probe.ret(result)

    probe.callbacks[expected] = callback
    probe.cpu.emu_start(expected, resume, count=1)
    del probe.callbacks[expected]
    assert probe.cpu.reg_read(UC_X86_REG_EIP) == resume and get_register(probe, "esp") == stack, hex(site)
    assert get_register(probe, "eax") == result, hex(site)


def verify_installations(probe, installations):
    """Run every verified renderer store and collect the original target values."""
    initial_values = {slot: probe.read(int(slot, 16))[0] for slot in installations}
    recipes = {}
    for key, node in installations.items():
        slot = int(key, 16)
        choices = {}
        if "initial_target" in node:
            value = node["initial_target"]
            assert initial_values[key] == value, key
            choices[value] = {"initial": True}
        for store in node["stores"]:
            target = store["target"]
            if register := store.get("register"):
                set_register(probe, register, target)
            if initialize := store.get("initializer"):
                run_step(probe, initialize)
            probe.write(slot, 0)
            run_step(probe, store)
            assert probe.read(slot) == [target], (hex(slot), hex(store["address"]))
            choices[target] = store
        if temporary := node.get("temporary_reader"):
            for address in (temporary["install_call"], temporary["restore_call"]):
                data = bytes(probe.cpu.mem_read(address, 5))
                assert data[0] == 0xE8
                callee = address + 5 + int.from_bytes(data[1:], "little", signed=True)
                assert callee == 0x47D5B0
            target = temporary["target"]
            previous = initial_values[key] or next(iter(choices))
            probe.write(slot, previous)
            assert probe.run(0x47D5B0, target) == previous and probe.read(slot) == [target]
            assert probe.run(0x47D5B0, previous) == target and probe.read(slot) == [previous]
            choices[target] = {"temporary": True}
        assert set(choices) == set(node["targets"]), key
        recipes[key] = choices
    return recipes


def renderer_call(probe, node, recipes):
    checks = 0
    for key, load in node["renderer_slots"].items():
        slot = int(key, 16)
        for target, recipe in recipes[key].items():
            if recipe.get("initial"):
                probe.write(slot, target)
            elif recipe.get("temporary"):
                probe.run(0x47D5B0, target)
            else:
                if register := recipe.get("register"):
                    set_register(probe, register, target)
                if initialize := recipe.get("initializer"):
                    run_step(probe, initialize)
                run_step(probe, recipe)
            assert probe.read(slot) == [target]
            if load is not None:
                run_step(probe, load)
            probe.write(probe.stack, probe.data, 2, 13, 37)
            set_register(probe, "esp", probe.stack)
            observe_call(probe, node, target)
            checks += 1
    return checks


def boundary_call(probe, node, trial):
    target = probe.data + 0x1000 + 0x10 * trial
    caller = probe.data + 0x2000 + 0x100 * trial
    probe.write(probe.stack, caller, trial, 13, 37)
    set_register(probe, "esp", probe.stack)
    operand = node["operand"]
    restore = None
    if receiver := node.get("receiver"):
        table = probe.data + 0x3000 + 0x100 * trial
        restore = receiver["slot"], probe.read(receiver["slot"])[0]
        probe.write(receiver["slot"], caller)
        probe.write(caller, table)
        probe.write(table + node["vtable_offset"], target)
        run_step(probe, receiver["object"])
        run_step(probe, receiver["vtable"])
        assert get_register(probe, operand["base"]) == table
    elif load := node.get("source_load"):
        restore = seed_operand(probe, load["operand"], target, trial)
        run_step(probe, load)
    else:
        restore = seed_operand(probe, operand, target, trial)
    observe_call(probe, node, target)
    if restore is not None:
        probe.write(*restore)


def stock_table_calls(probe, node):
    load = node.get("source_load")
    operand = load["operand"] if load else node["operand"]
    base, index = operand["base"], operand["index"]
    displacement, scale = operand["displacement"], operand["scale"]
    assert not (base and index)
    checks, empty = 0, 0
    for row in node["stock_table"]:
        cell, target = row["cell"], row["target"]
        assert probe.read(cell) == [target], (hex(node["address"]), hex(cell))
        if not target:
            empty += 1
            continue
        probe.write(probe.stack, probe.data, 2, 13, 37)
        set_register(probe, "esp", probe.stack)
        offset = cell - displacement
        if base:
            set_register(probe, base, offset)
        elif index:
            assert offset % scale == 0
            set_register(probe, index, offset // scale)
        else:
            assert offset == 0
        if load:
            run_step(probe, load)
        observe_call(probe, node, target)
        checks += 1
    return checks, empty


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--exe", type=Path, required=True)
    parser.add_argument("--plan", type=Path, required=True)
    parser.add_argument("--manifest", type=Path, default=Path(__file__).with_name("game-exe-functions.json"))
    parser.add_argument("--only", nargs="+", help="select exact static context keys")
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if not __debug__:
        parser.error("the call replay requires Python assertions")
    image = args.exe.read_bytes()
    plan = json.loads(args.plan.read_bytes())
    catalog = args.manifest.read_bytes()
    if sha256(image).hexdigest() != plan["game_exe_sha256"] or sha256(catalog).hexdigest() != plan["manifest_sha256"]:
        parser.error("the replay plan must match the original executable and catalog")
    if json.loads(catalog)["file_sha256"] != plan["game_exe_sha256"]:
        parser.error("the catalog must match the original executable")
    selected = {name: node for name, node in plan["calls"].items()
                if not args.only or any(context in args.only for context in node["contexts"])}
    if not selected:
        parser.error("no verified call sites match the requested contexts")
    probe = OriginalX86(image, {node["address"] for node in selected.values()})
    recipes = verify_installations(probe, plan["renderer_installations"]) if any("renderer_slots" in n for n in selected.values()) else {}

    results, groups = {}, Counter()
    for name, node in selected.items():
        groups.update(node["contexts"])
        entries_checked, empty_entries = 0, 0
        try:
            if "renderer_slots" in node:
                checks = renderer_call(probe, node, recipes)
                evidence = "original_renderer_installations"
            else:
                for trial in range(2):
                    boundary_call(probe, node, trial)
                checks = 2
                evidence = ("original_com_receiver_load" if "receiver" in node else
                            "original_local_callback_load" if "source_load" in node else "seeded_call_operand")
                if "stock_table" in node:
                    entries_checked, empty_entries = stock_table_calls(probe, node)
                    checks += entries_checked
                    evidence = "original_registration_table"
        except Exception as error:
            raise RuntimeError(f"replay failed at {name} ({', '.join(node['contexts'])})") from error
        assert probe.visits[node["address"]] == checks, name
        results[name] = {"transfers": checks, "evidence": evidence, "contexts": node["contexts"]}
        if entries_checked or empty_entries:
            results[name].update(stock_entries_executed=entries_checked, empty_stock_entries=empty_entries)
    assert set(probe.visits) == {node["address"] for node in selected.values()}
    with args.output.open("x") as out:
        json.dump({"game_exe_sha256": plan["game_exe_sha256"], "manifest_sha256": plan["manifest_sha256"],
                   "context_memberships": dict(sorted(groups.items())), "sites": results}, out, indent=2)
        out.write("\n")
    print(f"Executed {sum(probe.visits.values())} original indirect transfers at {len(results)} call boundaries.")


if __name__ == "__main__":
    main()
