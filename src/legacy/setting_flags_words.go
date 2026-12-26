package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// The native ABI tests snapshot 16 bytes on either side of the dirty word.
var settingsDirtyStorage, _ = alloc.NewHigh(struct {
	before [16]byte
	dirty  int32
	after  [16]byte
}{})

// GAME.EXE 00409E53 marks the rule settings dirty through this PE32 DWORD.
var serverRuleFlagsDirty_5D5360 = &settingsDirtyStorage.dirty

func serverRuleFlagsWordInWorld_5D5330(world *server.Server) *uint32 {
	if rules := world.ServerRuleWords(); rules != nil {
		return &rules.Flags_5D5330
	}
	return &worldWordStorage.serverGameplayRules_5D5330
}

func serverRuleDirtyWordInWorld_5D5360(world *server.Server) *int32 {
	if rules := world.ServerRuleWords(); rules != nil {
		return &rules.Dirty_5D5360
	}
	return serverRuleFlagsDirty_5D5360
}

func settingFlagsCellInWorld409E40(world *server.Server, field int) unsafe.Pointer {
	switch field {
	case serverRuleFlagsCell_5D5330:
		return unsafe.Pointer(serverRuleFlagsWordInWorld_5D5330(world))
	case serverRuleDirtyCell_5D5360:
		return unsafe.Pointer(serverRuleDirtyWordInWorld_5D5360(world))
	default:
		panic("unknown setting flags field")
	}
}

// The C entry points and diagnostics resolve the active world's DWORDs.
func settingFlagsNativeCell409E40(field int) unsafe.Pointer {
	return settingFlagsCellInWorld409E40(activeGameSettingsWorld(), field)
}

func resetPlayerCampingForRuleChange_4D7EA0() int32 {
	GetServer().S().ResetAllPlayerCamping_4D7EA0()
	return 0
}
