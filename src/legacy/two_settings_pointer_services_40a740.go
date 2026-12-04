package legacy

import (
	"runtime"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/server"
)

// The observer intercepts before this function and before any typed helper
// conversion. These are existing production services, not original helper
// bodies reconstructed from test input. No pointer is carried in a DWORD.
func twoSettingsPointerNativeServiceDefault40A740(site uint32, arguments []twoSettingsPointerNativeArg40A740) twoSettingsPointerNativeReply40A740 {
	defer func() { runtime.KeepAlive(arguments) }()
	switch site {
	case 0x40A741:
		return twoSettingsPointerNativeReply40A740{Pointer: activeGameSettingsRecord_4165B0()}
	case 0x40A74D:
		return twoSettingsPointerNativeReply40A740{Word: rawDefaultDamageGameFlagsNative4E0B30(arguments[0].Word)}
	case 0x40A778:
		return twoSettingsPointerNativeReply40A740{Word: rawDefaultDamageGameplayFlagsNative4E0B30(int32(arguments[0].Word))}
	case 0x40A784:
		return twoSettingsPointerNativeReply40A740{Pointer: unsafe.Pointer(GetServer().S().Teams.First())}
	case 0x40A79A:
		return twoSettingsPointerNativeReply40A740{Pointer: unsafe.Pointer(GetServer().S().Players.FirstUnit())}
	case 0x40A7C9:
		unit := (*server.Object)(arguments[0].Pointer)
		if unit == nil || !unit.ObjClass.Has(object.ClassPlayer) {
			return twoSettingsPointerNativeReply40A740{}
		}
		return twoSettingsPointerNativeReply40A740{Pointer: unsafe.Pointer(GetServer().S().NextPlayerUnit4DA7F0(unit))}
	case 0x40A7D9:
		return twoSettingsPointerNativeReply40A740{Pointer: unsafe.Pointer(GetServer().S().Teams.Next((*server.Team)(arguments[0].Pointer)))}
	case 0x40A7EE:
		return twoSettingsPointerNativeReply40A740{Pointer: unsafe.Pointer(GetServer().S().Players.First())}
	case 0x40A819:
		return twoSettingsPointerNativeReply40A740{Pointer: unsafe.Pointer(GetServer().S().Players.Next((*server.Player)(arguments[0].Pointer)))}
	default:
		panic("unknown two settings pointer service site")
	}
}
