package legacy

import (
	"strings"
	"unicode/utf16"
	"unicode/utf8"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func MarkServerSettingsDirty_40A670() { setServerSettingsDirty_5D5360(1) }

// MarkServerSettingsDirtyInWorld_40A670 queues one world's general settings for publication.
func MarkServerSettingsDirtyInWorld_40A670(world *server.Server) {
	setServerSettingsDirtyInWorld_5D5360(world, 1)
}

func ClearServerSettingsDirty_40A690() { setServerSettingsDirty_5D5360(0) }

// ClearServerSettingsDirtyInWorld_40A690 clears one world's pending change after publication.
func ClearServerSettingsDirtyInWorld_40A690(world *server.Server) {
	setServerSettingsDirtyInWorld_5D5360(world, 0)
}

func ServerSettingsDirty_40A680() int { return int(serverSettingsDirty_40A680()) }

func ResetInternetGameFlag_43AF50() { SetInternetGameFlag_85B7B0(0) }

func SetCurrentMapFilename_409D70(filename string) {
	setCurrentMapFilename_409D70(unsafe.Pointer(alloc.InternCString(filename)))
}

func CurrentMapFilename_409B30() string {
	return memmap.String(0x5D4594, currentMapFilenameOffset_84EAC0)
}

func CurrentMapName_409B40() string {
	return alloc.GoString((*byte)(currentMapNamePtr_409B40()))
}

func SetServerName_40A440(name string) {
	SetServerNameInWorld_40A440(activeGameSettingsWorld(), name)
}

func SetServerNameInWorld_40A440(world *server.Server, name string) {
	setServerNameInWorld_40A440(world, unsafe.Pointer(alloc.InternCString(name)))
}

func ClearServerName_40A440() {
	setServerName_40A440(nil)
}

func ServerName_40A4C0() string {
	return ServerNameInWorld_40A4C0(activeGameSettingsWorld())
}

// ServerNameInWorld_40A4C0 reads the host's original 16-byte name buffer.
func ServerNameInWorld_40A4C0(world *server.Server) string {
	return alloc.GoString(&serverNameBufferInWorld_5D4AC0(world)[0])
}

func SetSysopPassword_40A610(password string) bool {
	if !utf8.ValidString(password) || strings.ContainsRune(password, 0) {
		return false
	}
	encoded := utf16.Encode([]rune(password))
	stored := sysopPasswordRecord_5D5368()
	if len(encoded) >= len(stored) {
		return false
	}
	length := copy(stored[:], encoded)
	stored[length] = 0
	return true
}

func SysopPassword_40A630() string {
	return alloc.GoString16S(sysopPasswordRecord_5D5368()[:])
}

func SetLastGameSettingsFrame_40A340(frame int) { setLastGameSettingsFrame_40A340(int32(frame)) }

func SetServerPlayerLimit_409F80(limit int) { setServerPlayerLimit_409F80(int32(limit)) }

func ServerPlayerLimit_409FA0() int { return int(serverPlayerLimit_409FA0()) }

// ServerPlayerLimitInWorld_409FA0 reads the host's configured slot limit.
func ServerPlayerLimitInWorld_409FA0(world *server.Server) int {
	return int(*serverPlayerLimitWordInWorld_5D531C(world))
}

// SetServerNoRespawnRule_40A5E0 is the historical Go entry point for the auto-respawn rule.
func SetServerNoRespawnRule_40A5E0(value int) { setAutoRespawnRule_40A5E0(int32(value)) }

// ServerNoRespawnRule_40A5F0 is the historical Go getter for the auto-respawn rule.
func ServerNoRespawnRule_40A5F0() int { return int(autoRespawnRule_40A5F0()) }

func ServerRuleFlags_409E60() uint32 { return uint32(serverRuleFlags_409E60()) }

// ServerRuleFlagsInWorld_409E60 reads the host's complete rule flags DWORD.
func ServerRuleFlagsInWorld_409E60(world *server.Server) uint32 {
	return *serverRuleFlagsWordInWorld_5D5330(world)
}

func SetServerUpdateRate_40A6D0(value int) { setServerUpdateRate_40A6D0(int32(value)) }

func DisableServerRuleFlags_409EC0(value int) { disableServerRuleFlags_409EC0(int32(value)) }
