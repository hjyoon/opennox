package legacy

import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

const (
	ServerRuleWeapons        = 1 << 0
	ServerRuleItemRespawn    = 1 << 1
	ServerRuleMonsters       = 1 << 2
	ServerRuleMonsterRespawn = 1 << 3
	ServerRuleStaffs         = 1 << 4
	ServerRuleCamperAlarm    = 1 << 13
)

const (
	serverRuleFlagsCell_5D5330 = iota
	serverRuleDirtyCell_5D5360
)

// The two operand fields identify the PE32 rule flags DWORD and dirty word.
// A before-read event has no loaded value. Observing it must not add a read.
type settingFlagsNativeOperand409E40 struct {
	Site       uint32
	Field      int
	Address    unsafe.Pointer
	Width      uint32
	Value      uint32
	Write      bool
	Complete   bool
	ValueValid bool
}

type settingFlagsNativeObserver409E40 struct {
	Operand func(settingFlagsNativeOperand409E40)
	Service func(site, mask uint32) (uint32, bool)
}

type settingFlagsNativeObserverFrame409E40 struct {
	observer *settingFlagsNativeObserver409E40
	previous *settingFlagsNativeObserverFrame409E40
}

// Serial diagnostic scopes only. Production has no observer. This is not a
// concurrency facility; reentrant diagnostics must restore scopes in LIFO order.
var settingFlagsNativeObserverStack409E40 *settingFlagsNativeObserverFrame409E40

func pushSettingFlagsNativeObserver409E40(observer *settingFlagsNativeObserver409E40) func() {
	frame := &settingFlagsNativeObserverFrame409E40{
		observer: observer,
		previous: settingFlagsNativeObserverStack409E40,
	}
	settingFlagsNativeObserverStack409E40 = frame
	return func() {
		if settingFlagsNativeObserverStack409E40 != frame {
			panic("setting flags observer scopes must be restored in LIFO order")
		}
		settingFlagsNativeObserverStack409E40 = frame.previous
	}
}

func settingFlagsNativeObserverCurrent409E40() *settingFlagsNativeObserver409E40 {
	if frame := settingFlagsNativeObserverStack409E40; frame != nil {
		return frame.observer
	}
	return nil
}

func settingFlagsNativeRead409E40(world *server.Server, site uint32, field int) uint32 {
	address := settingFlagsCellInWorld409E40(world, field)
	observer := settingFlagsNativeObserverCurrent409E40()
	if observer != nil && observer.Operand != nil {
		observer.Operand(settingFlagsNativeOperand409E40{
			Site: site, Field: field, Address: address, Width: 4,
		})
	}
	value := *(*uint32)(address)
	if observer != nil && observer.Operand != nil {
		observer.Operand(settingFlagsNativeOperand409E40{
			Site: site, Field: field, Address: address, Width: 4,
			Value: value, Complete: true, ValueValid: true,
		})
	}
	return value
}

func settingFlagsNativeWrite409E40(world *server.Server, site uint32, field int, value uint32) {
	address := settingFlagsCellInWorld409E40(world, field)
	observer := settingFlagsNativeObserverCurrent409E40()
	if observer != nil && observer.Operand != nil {
		observer.Operand(settingFlagsNativeOperand409E40{
			Site: site, Field: field, Address: address, Width: 4,
			Value: value, Write: true, ValueValid: true,
		})
	}
	*(*uint32)(address) = value
	if observer != nil && observer.Operand != nil {
		observer.Operand(settingFlagsNativeOperand409E40{
			Site: site, Field: field, Address: address, Width: 4,
			Value: value, Write: true, Complete: true, ValueValid: true,
		})
	}
}

func settingFlagsNativeService409E40(site, mask uint32) uint32 {
	if observer := settingFlagsNativeObserverCurrent409E40(); observer != nil && observer.Service != nil {
		if word, handled := observer.Service(site, mask); handled {
			return word
		}
	}
	switch site {
	case 0x409E90, 0x409F0A, 0x409F52:
		// C canonicalizes its own bool; handled observer DWORDs stay unmodified.
		return rawDefaultDamageGameFlagsNative4E0B30(mask)
	case 0x409EA4, 0x409F28:
		return uint32(resetPlayerCampingForRuleChange_4D7EA0())
	default:
		panic("unknown setting flags service site")
	}
}

// These bodies follow the complete sealed original instructions, including
// live rereads and raw full-EAX returns. They do not model external services.
func replaceServerRuleFlags_409E40(newFlags int32) int32 {
	return replaceServerRuleFlagsInWorld_409E40(activeGameSettingsWorld(), newFlags)
}

func replaceServerRuleFlagsInWorld_409E40(world *server.Server, newFlags int32) int32 {
	word := uint32(newFlags)
	if settingFlagsNativeRead409E40(world, 0x409E44, serverRuleFlagsCell_5D5330) != word {
		settingFlagsNativeWrite409E40(world, 0x409E4E, serverRuleFlagsCell_5D5330, word)
		settingFlagsNativeWrite409E40(world, 0x409E53, serverRuleDirtyCell_5D5360, 1)
	}
	return newFlags
}

func enableServerRuleFlags_409E70(flagMask int32) int32 {
	return enableServerRuleFlagsInWorld_409E70(activeGameSettingsWorld(), flagMask, settingFlagsNativeService409E40)
}

// EnableServerRuleFlagsInWorld_409E70 enables rules and marks the host's state dirty.
func EnableServerRuleFlagsInWorld_409E70(world *server.Server, flagMask int) {
	if usesSharedMapState(world) {
		enableServerRuleFlags_409E70(int32(flagMask))
		return
	}
	enableServerRuleFlagsInWorld_409E70(world, int32(flagMask), func(site, mask uint32) uint32 {
		switch site {
		case 0x409E90:
			return uint32(bool2int(GameFlagsInWorld_40A5B0(world).Has(noxflags.GameFlag(mask))))
		case 0x409EA4:
			world.ResetAllPlayerCamping_4D7EA0()
			return 0
		default:
			panic("unknown enable rule flags service site")
		}
	})
}

func enableServerRuleFlagsInWorld_409E70(world *server.Server, flagMask int32, service func(site, mask uint32) uint32) int32 {
	mask := uint32(flagMask)
	result := settingFlagsNativeRead409E40(world, 0x409E70, serverRuleFlagsCell_5D5330) & mask
	if result != mask {
		// The second original MOV reads the live cell again.
		flags := settingFlagsNativeRead409E40(world, 0x409E80, serverRuleFlagsCell_5D5330)
		settingFlagsNativeWrite409E40(world, 0x409E8A, serverRuleFlagsCell_5D5330, flags|mask)
		result = service(0x409E90, uint32(noxflags.GameHost))
		if result != 0 && mask&ServerRuleCamperAlarm != 0 {
			result = service(0x409EA4, 0)
		}
		settingFlagsNativeWrite409E40(world, 0x409EA9, serverRuleDirtyCell_5D5360, 1)
	}
	return int32(result)
}

func disableServerRuleFlags_409EC0(flagMask int32) int32 {
	return disableServerRuleFlagsInWorld_409EC0(activeGameSettingsWorld(), flagMask)
}

func DisableServerRuleFlagsInWorld_409EC0(world *server.Server, flagMask int) {
	disableServerRuleFlagsInWorld_409EC0(world, int32(flagMask))
}

func disableServerRuleFlagsInWorld_409EC0(world *server.Server, flagMask int32) int32 {
	mask := uint32(flagMask)
	flags := settingFlagsNativeRead409E40(world, 0x409EC4, serverRuleFlagsCell_5D5330)
	if mask&flags == 0 {
		return flagMask
	}
	result := ^mask
	flags &= result
	// ECX is already computed before the original dirty store. Do not reread
	// subflags if an observer changes it after that completed store.
	settingFlagsNativeWrite409E40(world, 0x409ED2, serverRuleDirtyCell_5D5360, 1)
	settingFlagsNativeWrite409E40(world, 0x409EDC, serverRuleFlagsCell_5D5330, flags)
	return int32(result)
}

func toggleServerRuleFlags_409EF0(flagMask int32) int32 {
	world := activeGameSettingsWorld()
	mask := uint32(flagMask)
	flags := settingFlagsNativeRead409E40(world, 0x409EF0, serverRuleFlagsCell_5D5330)
	settingFlagsNativeWrite409E40(world, 0x409F04, serverRuleFlagsCell_5D5330, flags^mask)
	result := settingFlagsNativeService409E40(0x409F0A, uint32(noxflags.GameHost))
	if result != 0 && mask&ServerRuleCamperAlarm != 0 {
		result = settingFlagsNativeRead409E40(world, 0x409F1E, serverRuleFlagsCell_5D5330)
		if result&ServerRuleCamperAlarm != 0 {
			result = settingFlagsNativeService409E40(0x409F28, 0)
		}
	}
	settingFlagsNativeWrite409E40(world, 0x409F2D, serverRuleDirtyCell_5D5360, 1)
	return int32(result)
}

// ServerSettingFlagEnabled_409F40 tests the rule word with the original mode override.
func ServerSettingFlagEnabled_409F40(mask int32) int32 {
	return ServerSettingFlagEnabledInWorld_409F40(nil, mask)
}

// ServerSettingFlagEnabledInWorld_409F40 uses the mode and rule word of world.
func ServerSettingFlagEnabledInWorld_409F40(world *server.Server, mask int32) int32 {
	word := uint32(mask)
	shared := usesSharedMapState(world)
	if word == ServerRuleCamperAlarm {
		const forcedModes = noxflags.GameModeElimination | noxflags.GameModeCTF
		if shared {
			if settingFlagsNativeService409E40(0x409F52, uint32(forcedModes)) != 0 {
				return 1
			}
		} else if GameFlagsInWorld_40A5B0(world).Has(forcedModes) {
			return 1
		}
	}
	if shared {
		world = activeGameSettingsWorld()
	}
	return int32(bool2int(settingFlagsNativeRead409E40(world, 0x409F65, serverRuleFlagsCell_5D5330)&word != 0))
}
