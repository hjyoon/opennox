package opennox

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/noxscript"
)

// awardScriptSpell_5131C0 resolves the case-sensitive spell name through
// 004243F0 before resolving the target. GAME.EXE PE32 file offset 0x1131C0.
func awardScriptSpell_5131C0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	spellName := script.PopString()
	targetHandle := int(script.PopI32())
	var granted int32
	if spellID := spell.ParseID(spellName); spellID.Valid() {
		if target := script.ScriptToObject(targetHandle); target != nil {
			granted = script.s.SpellGrantToPlayer4FB550(target, int32(spellID), 1, 0, 0)
		}
	}
	script.PushI32(granted)
	return 0
}

// awardScriptGroupSpell_513230 walks the raw group after resolving the spell.
// GAME.EXE PE32 file offset 0x113230.
func awardScriptGroupSpell_513230(vm noxscript.VM) int {
	script := vm.(*noxScript)
	spellName := script.PopString()
	groupIndex := int(script.PopI32())
	spellID := spell.ParseID(spellName)
	if !spellID.Valid() {
		return 0
	}
	group := script.s.MapGroups.GroupByIndex_57C0A0(groupIndex)
	return script.visitScriptGroupObjects_502670(group, func(target *server.Object) {
		script.s.awardSpellToGroupMember_513280(target, spellID)
	})
}

// awardSpellToGroupMember_513280 sets the shop-award argument on a player's
// first grant in co-op. GAME.EXE PE32 file offset 0x113280.
func (s *Server) awardSpellToGroupMember_513280(target *server.Object, spellID spell.ID) {
	var shopAward int32
	if noxflags.HasGame(noxflags.GameModeCoop) && target.Class().Has(object.ClassPlayer) &&
		target.UpdateDataPlayer().Player.SpellLvl[spellID] == 0 {
		shopAward = 1
	}
	s.SpellGrantToPlayer4FB550(target, int32(spellID), 1, shopAward, 0)
}

// enchantScriptObject_5132E0 applies the named enchantment to a resolved
// target. GAME.EXE PE32 file offset 0x1132E0.
func enchantScriptObject_5132E0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	durationSeconds := script.PopF32()
	if target, enchantment := script.resolveScriptEnchantTarget_513CB1(); target != nil {
		durationFrames := scriptEnchantFrames_51335E(script.s.TickRate(), durationSeconds)
		applyScriptEnchant_513390(target, enchantment, durationFrames)
	}
	return 0
}

// scriptEnchantFrames_51335E reproduces the FILD/FMUL and 00566DCC conversion
// used at PE32 file offsets 0x11335E and 0x11341D. The tick rate is an unsigned
// dword, passed to FILD as a zero-extended qword.
func scriptEnchantFrames_51335E(tickRate uint32, durationSeconds float32) int32 {
	durationFrames := legacycrt.Mul53TowardZero(float64(tickRate), float64(durationSeconds))
	return server.X87TruncateSignedQwordLow_566DCC(durationFrames)
}

// applyScriptEnchant_513390 dispatches 004FF380 with the script power of 5.
// GAME.EXE PE32 file offset 0x113390.
func applyScriptEnchant_513390(target *server.Object, enchantment server.EnchantID, durationFrames int32) {
	legacy.Nox_xxx_buffApplyTo_4FF380(target, enchantment, int(durationFrames), 5)
}

// enchantScriptGroup_5133B0 computes the duration once and applies it in the
// original group order. GAME.EXE PE32 file offset 0x1133B0.
func enchantScriptGroup_5133B0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	durationSeconds := script.PopF32()
	enchantName := script.PopString()
	groupIndex := int(script.PopI32())
	enchantment, ok := server.ParseEnchant(enchantName)
	if !ok {
		return 0
	}
	durationFrames := scriptEnchantFrames_51335E(script.s.TickRate(), durationSeconds)
	group := script.s.MapGroups.GroupByIndex_57C0A0(groupIndex)
	return script.visitScriptGroupObjects_502670(group, func(target *server.Object) {
		applyScriptEnchant_513390(target, enchantment, durationFrames)
	})
}

// hasScriptObjectEnchant_513C70 returns the original buff-test dword.
// GAME.EXE PE32 file offset 0x113C70.
func hasScriptObjectEnchant_513C70(vm noxscript.VM) int {
	script := vm.(*noxScript)
	var active int32
	if target, enchantment := script.resolveScriptEnchantTarget_513CB1(); target != nil {
		active = target.UnitBuffTest4FF350(int32(enchantment))
	}
	script.PushI32(active)
	return 0
}

// clearScriptObjectEnchant_513D00 removes the named buff through 004FF5B0.
// GAME.EXE PE32 file offset 0x113D00.
func clearScriptObjectEnchant_513D00(vm noxscript.VM) int {
	script := vm.(*noxScript)
	if target, enchantment := script.resolveScriptEnchantTarget_513CB1(); target != nil {
		legacy.Nox_xxx_spellBuffOff_4FF5B0(target, enchantment)
	}
	return 0
}

// GAME.EXE 00513CB1 (PE32 offset 0x113CB1) looks up the name before
// resolving the target handle. Enchant and EnchantOff use the same order.
func (s *noxScript) resolveScriptEnchantTarget_513CB1() (*server.Object, server.EnchantID) {
	nameSlot := s.PopU32()
	targetHandle := int(s.PopI32())
	enchantment, ok := server.ParseEnchant(s.GetString(nameSlot))
	if !ok {
		return nil, 0
	}
	return s.ScriptToObject(targetHandle), enchantment
}
