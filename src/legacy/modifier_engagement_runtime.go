package legacy

import (
	"encoding/binary"
	"math"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
)

const (
	modifierBrilliance = iota
	modifierSpeed
	modifierFire
	modifierLightning
	modifierPoison
	modifierRegeneration
)

type modifierEngagement struct {
	name      string
	flag      byte
	onSound   sound.ID
	offSound  sound.ID
	parse     server.ModifierParseFunc
	engage    unsafe.Pointer
	disengage unsafe.Pointer
}

var modifierEngagements = [...]modifierEngagement{
	{"Brilliance", 8, sound.SoundLightOn, sound.SoundLightOff, server.ModEffectParseInt, modifierEngagementIDs[0], modifierEngagementIDs[1]},
	{"Speed", 16, sound.SoundHasteOn, sound.SoundHasteOff, server.ModEffectParseFloat, modifierEngagementIDs[2], modifierEngagementIDs[3]},
	{"FireProtect", 1, sound.SoundProtectionFromFireOn, sound.SoundProtectionFromFireOff, server.ModEffectParseFloat, modifierEngagementIDs[4], modifierEngagementIDs[5]},
	{"LightningProtect", 4, sound.SoundProtectionFromElectricityOn, sound.SoundProtectionFromElectricityOff, server.ModEffectParseFloat, modifierEngagementIDs[6], modifierEngagementIDs[7]},
	{"PoisonProtect", 2, sound.SoundProtectionFromPoisonOn, sound.SoundProtectionFromPoisonOff, server.ModEffectParseFloat, modifierEngagementIDs[8], modifierEngagementIDs[9]},
	{"Regeneration", 32, sound.SoundRegenerationOn, sound.SoundRegenerationOff, nil, modifierEngagementIDs[10], modifierEngagementIDs[11]},
}

func init() {
	callbacks := [...]struct {
		engage, disengage func(*server.ModifierEff, *server.Object, *server.Object)
	}{
		{engageBrilliance_4DFB50, disengageBrilliance_4DFB80},
		{engageSpeed_4DFC30, disengageSpeed_4DFCA0},
		{engageFireProtection_4DFD10, disengageFireProtection_4DFD40},
		{engageLightningProtection_4DFD80, disengageLightningProtection_4DFDB0},
		{engagePoisonProtection_4DFDE0, disengagePoisonProtection_4DFE10},
		{engageRegeneration_4E0140, disengageRegeneration_4E0170},
	}
	for index, effect := range modifierEngagements {
		server.RegisterNativeModifEngageEffect(effect.name+"Engage", effect.engage, effect.parse, callbacks[index].engage)
		server.RegisterNativeModifEngageEffect(effect.name+"Disengage", effect.disengage, effect.parse, callbacks[index].disengage)
	}
}

func engageBrilliance_4DFB50(effect *server.ModifierEff, owner, item *server.Object) {
	applyModifierEngagement(modifierBrilliance, true, effect, owner, item)
}

func disengageBrilliance_4DFB80(effect *server.ModifierEff, owner, item *server.Object) {
	applyModifierEngagement(modifierBrilliance, false, effect, owner, item)
}

func engageSpeed_4DFC30(effect *server.ModifierEff, owner, item *server.Object) {
	applyModifierEngagement(modifierSpeed, true, effect, owner, item)
}

func disengageSpeed_4DFCA0(effect *server.ModifierEff, owner, item *server.Object) {
	applyModifierEngagement(modifierSpeed, false, effect, owner, item)
}

func engageFireProtection_4DFD10(effect *server.ModifierEff, owner, item *server.Object) {
	applyModifierEngagement(modifierFire, true, effect, owner, item)
}

func disengageFireProtection_4DFD40(effect *server.ModifierEff, owner, item *server.Object) {
	applyModifierEngagement(modifierFire, false, effect, owner, item)
}

func engageLightningProtection_4DFD80(effect *server.ModifierEff, owner, item *server.Object) {
	applyModifierEngagement(modifierLightning, true, effect, owner, item)
}

func disengageLightningProtection_4DFDB0(effect *server.ModifierEff, owner, item *server.Object) {
	applyModifierEngagement(modifierLightning, false, effect, owner, item)
}

func engagePoisonProtection_4DFDE0(effect *server.ModifierEff, owner, item *server.Object) {
	applyModifierEngagement(modifierPoison, true, effect, owner, item)
}

func disengagePoisonProtection_4DFE10(effect *server.ModifierEff, owner, item *server.Object) {
	applyModifierEngagement(modifierPoison, false, effect, owner, item)
}

func engageRegeneration_4E0140(effect *server.ModifierEff, owner, item *server.Object) {
	applyModifierEngagement(modifierRegeneration, true, effect, owner, item)
}

func disengageRegeneration_4E0170(effect *server.ModifierEff, owner, item *server.Object) {
	applyModifierEngagement(modifierRegeneration, false, effect, owner, item)
}

func modifierEngagePointerNative4DFBB0(flag byte) unsafe.Pointer {
	for _, effect := range modifierEngagements {
		if effect.flag == flag {
			return effect.engage
		}
	}
	return nil
}

func modifierDisengagePointerNative4DFBB0(flag byte) unsafe.Pointer {
	for _, effect := range modifierEngagements {
		if effect.flag == flag {
			return effect.disengage
		}
	}
	return nil
}

func PoisonProtectEffectPointer4DFDE0() unsafe.Pointer {
	return modifierEngagements[modifierPoison].engage
}

func applyModifierEngagement(index int, engage bool, effect *server.ModifierEff, owner, item *server.Object) {
	if owner == nil {
		return
	}
	rule := modifierEngagements[index]
	if index == modifierSpeed {
		applySpeedEngagement(engage, effect, owner, rule)
		return
	}
	if engage {
		activateModifierFlag(owner, rule.flag, rule.onSound)
		return
	}
	if (index == modifierFire && item == nil) || (index == modifierRegeneration && !owner.ObjClass.Has(object.ClassPlayer)) {
		return
	}
	deactivateModifierFlag(owner, rule.flag, rule.offSound)
}

func applySpeedEngagement(engage bool, effect *server.ModifierEff, owner *server.Object, rule modifierEngagement) {
	player := modifierSpeedPlayer(owner)
	if player == nil {
		return
	}
	var delta float32
	if effect != nil {
		delta = effect.EngageFloatArg
	}
	if engage {
		owner.EquipmentEnchantFlags |= uint32(rule.flag)
		applyModifierSpeed(owner, player, delta, rule.onSound)
		return
	}
	if !enchantItemTestInventoryNative4DFBB0(owner, rule.flag) {
		owner.EquipmentEnchantFlags &^= uint32(rule.flag)
	}
	applyModifierSpeed(owner, player, -delta, rule.offSound)
}

func creatureSpeedPacket4D9360(unit *server.Object, status byte, speedBits uint32) [8]byte {
	packet := [8]byte{0: byte(netmsg.MSG_REPORT_STAT_MODIFIER), 7: status}
	binary.LittleEndian.PutUint16(packet[1:3], uint16(server.ObjectNetCode(unit)))
	binary.LittleEndian.PutUint32(packet[3:7], speedBits)
	return packet
}

func applyModifierSpeed(owner *server.Object, player *server.Player, delta float32, audio sound.ID) {
	owner.MovementSpeedBonus = modifierSpeedAddChop32(owner.MovementSpeedBonus, delta)
	packet := creatureSpeedPacket4D9360(owner, 0, math.Float32bits(owner.MovementSpeedBonus))
	Nox_xxx_netSendPacket_4E5030(int(player.PlayerInd), packet[:], nil, 1, 0)
	GetServer().S().Audio.EventObj(audio, owner, 0, 0)
}

func fireProtectionCall4DFE40(s *server.Server, target *server.Object) float64 {
	return s.FireProtection4DFE40(target, server.FireProtectionRuntime4DFE40{
		FireProtectEngage: modifierEngagements[modifierFire].engage,
	})
}

func electricProtectionCall4DFF40(s *server.Server, target *server.Object) float64 {
	return s.ElectricProtection4DFF40(target, server.ElectricProtectionRuntime4DFF40{
		ElectricProtectEngage: modifierEngagements[modifierLightning].engage,
	})
}

func enchantItemTestInventoryNative4DFBB0(owner *server.Object, flag byte) bool {
	engage := modifierEngagePointerNative4DFBB0(flag)
	if engage == nil || owner == nil {
		return false
	}
	const modifiableClasses = object.ClassWand | object.ClassWeapon | object.ClassArmor | object.ClassFlag
	for item := owner.InvFirstItem; item != nil; item = item.InvNextItem {
		if !item.ObjFlags.Has(object.FlagEquipped) || !item.ObjClass.HasAny(modifiableClasses) || item.InitData == nil {
			continue
		}
		data := (*server.ModifierInitData)(item.InitData)
		for _, mod := range data.Modifiers {
			if mod != nil && mod.Engage == engage {
				return true
			}
		}
	}
	return false
}

func activateModifierFlag(owner *server.Object, flag byte, audio sound.ID) {
	if owner == nil {
		return
	}
	owner.EquipmentEnchantFlags |= uint32(flag)
	GetServer().S().Audio.EventObj(audio, owner, 0, 0)
}

func deactivateModifierFlag(owner *server.Object, flag byte, audio sound.ID) {
	if owner == nil {
		return
	}
	if !enchantItemTestInventoryNative4DFBB0(owner, flag) {
		owner.EquipmentEnchantFlags &^= uint32(flag)
	}
	GetServer().S().Audio.EventObj(audio, owner, 0, 0)
}

// The original adds two binary32 operands and stores the result toward zero.
// Recover the residual of the native binary32 addition to direct rounding.
func modifierSpeedAddChop32(left, right float32) float32 {
	sum := float32(left + right)
	if math.Abs(float64(left)) < math.Abs(float64(right)) {
		left, right = right, left
	}
	residual := float32(right - float32(sum-left))
	if sum > 0 && residual < 0 || sum < 0 && residual > 0 {
		return math.Nextafter32(sum, 0)
	}
	return sum
}

func modifierSpeedPlayer(owner *server.Object) *server.Player {
	if owner == nil || !owner.ObjClass.Has(object.ClassPlayer) || owner.UpdateData == nil {
		return nil
	}
	return (*server.PlayerUpdateData)(owner.UpdateData).Player
}
