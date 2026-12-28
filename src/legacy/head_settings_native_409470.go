package legacy

import (
	"runtime"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

const (
	currentMapFilenameOffset_84EAC0      = 0x84EAC0 - 0x5D4594 // GAME.EXE 00409B30 returns the full map filename.
	currentMapNameOffset_85B420          = 0x85B420 - 0x85B3FC // GAME.EXE 00409B40 returns the name without the extension.
	currentMapFilenameBufferBytes_409D88 = 80                  // GAME.EXE 00409D88 passes 0x50 to the filename copy.
	currentMapNameBufferBytes_85B420     = 0x85B470 - 0x85B420 // The next registered field starts at 0085B470.
	mapFilenameExtensionBytes_409DBC     = 4                   // GAME.EXE 00409DBC drops four bytes from the basename.

	serverPlayerLimitOffset_5D531C       = 0x5D531C - 0x5D4594             // GAME.EXE 00409F8E stores the player limit DWORD.
	gameModeScoreLimitTableOffset_5D5334 = 0x5D5334 - 0x5D4594             // GAME.EXE 0040A02A indexes the WORD table.
	lastGameSettingsFrameOffset_5D534C   = 0x5D534C - 0x5D4594             // GAME.EXE 0048F2AB rejects older or duplicate frames.
	serverNameOffset_5D4AC0              = 0x5D4AC0 - 0x5D4594             // GAME.EXE 0040A4C0 returns the server name buffer.
	serverNameBufferBytes_40A487         = server.ServerNameBufferSizePE32 // GAME.EXE 0040A487 terminates the name at byte 15.
	sysopPasswordOffset_5D5368           = 0x5D5368 - 0x5D4594             // GAME.EXE 0040A630 returns the UTF-16 password buffer.
	sysopPasswordBufferUnits_5D5368      = (0x5D537C - 0x5D5368) / 2       // The next legacy password starts at 005D537C.
	serverAutoRespawnOffset_5D5394       = 0x5D5394 - 0x5D4594             // GAME.EXE 0040A5E4 stores the auto-respawn rule DWORD.
)

func setServerSettingsDirty_5D5360(dirty int32) {
	setServerSettingsDirtyInWorld_5D5360(activeGameSettingsWorld(), dirty)
}
func setServerSettingsDirtyInWorld_5D5360(world *server.Server, dirty int32) {
	*serverRuleDirtyWordInWorld_5D5360(world) = dirty
}
func serverSettingsDirty_40A680() int32 {
	return *serverRuleDirtyWordInWorld_5D5360(activeGameSettingsWorld())
}
func currentMapFilenamePtr_409B30() unsafe.Pointer {
	return memmap.PtrOff(0x5D4594, currentMapFilenameOffset_84EAC0)
}
func currentMapNamePtr_409B40() unsafe.Pointer {
	return memmap.PtrOff(0x85B3FC, currentMapNameOffset_85B420)
}
func serverNamePtr_40A4C0() unsafe.Pointer {
	return unsafe.Pointer(serverNameBufferInWorld_5D4AC0(activeGameSettingsWorld()))
}

func serverNameBufferInWorld_5D4AC0(world *server.Server) *[serverNameBufferBytes_40A487]byte {
	if world != nil {
		if name := world.ServerNameBuffer_5D4AC0(); name != nil {
			return name
		}
	}
	return memmap.PtrT[[serverNameBufferBytes_40A487]byte](0x5D4594, serverNameOffset_5D4AC0)
}
func sysopPasswordPtr_40A630() unsafe.Pointer {
	return unsafe.Pointer(sysopPasswordRecord_5D5368())
}

func sysopPasswordRecord_5D5368() *[sysopPasswordBufferUnits_5D5368]uint16 {
	return memmap.PtrT[[sysopPasswordBufferUnits_5D5368]uint16](0x5D4594, sysopPasswordOffset_5D5368)
}

// The caller supplies the token buffer. EOF leaves any partial token without
// a terminator. GAME.EXE 0040949A checks the file status after each byte, and
// the previous byte survives whitespace and the comment-line skip.
func readLegacyTextToken_409470(file, token unsafe.Pointer) int32 {
	var fileByte uint32
	var currentByte uint32
	tokenLength := uintptr(0)
	atTokenStart := true
	for {
		previousByte := currentByte
		binfileRead408E40(unsafe.Pointer(&fileByte), 1, 1, file)
		if binfileLastErr409370(file) == -1 {
			runtime.KeepAlive(token)
			return 0
		}
		currentByte = fileByte
		if isLegacyTokenSpace(byte(fileByte)) {
			if atTokenStart {
				continue
			}
			*(*byte)(unsafe.Add(token, tokenLength)) = 0
			runtime.KeepAlive(file)
			runtime.KeepAlive(token)
			return 1
		}
		atTokenStart = false
		if currentByte != '/' || previousByte != '/' {
			*(*byte)(unsafe.Add(token, tokenLength)) = byte(currentByte)
			tokenLength++
		} else {
			skipBinfileLine_409520(file)
			tokenLength = 0
			currentByte = fileByte
			atTokenStart = true
		}
	}
}

func legacyMapPathCStringLength(p unsafe.Pointer) uintptr {
	var n uintptr
	for *(*byte)(unsafe.Add(p, n)) != 0 {
		n++
	}
	runtime.KeepAlive(p)
	return n
}
func copyPaddedSettingsCString_406780(dst, src unsafe.Pointer, n uintptr) {
	ended := false
	for i := uintptr(0); i < n; i++ {
		var b byte
		if !ended {
			b = *(*byte)(unsafe.Add(src, i))
			ended = b == 0
		}
		*(*byte)(unsafe.Add(dst, i)) = b
	}
	runtime.KeepAlive(src)
	runtime.KeepAlive(dst)
}

func setCurrentMapFilename_409D70(filename unsafe.Pointer) unsafe.Pointer {
	// The native entry accepts nil and clamps the extension-stripped name to
	// fit its buffer, including when the basename has fewer than four bytes.
	if filename == nil {
		return nil
	}
	storedFilename := currentMapFilenamePtr_409B30()
	if compareSettingsCStringsIgnoreCase_407B00(storedFilename, filename) == 0 {
		runtime.KeepAlive(filename)
		return nil
	}
	copyPaddedSettingsCString_406780(storedFilename, filename, currentMapFilenameBufferBytes_409D88)
	*(*byte)(unsafe.Add(storedFilename, currentMapFilenameBufferBytes_409D88-1)) = 0
	var basename unsafe.Pointer
	for offset := uintptr(0); ; offset++ {
		pathByte := *(*byte)(unsafe.Add(filename, offset))
		if pathByte == 0 {
			break
		}
		if pathByte == '\\' {
			basename = unsafe.Add(filename, offset+1)
		}
	}
	if basename == nil {
		basename = storedFilename
	}
	nameLength := legacyMapPathCStringLength(basename)
	if nameLength >= mapFilenameExtensionBytes_409DBC {
		nameLength -= mapFilenameExtensionBytes_409DBC
	} else {
		nameLength = 0
	}
	if nameLength > currentMapNameBufferBytes_85B420-1 {
		nameLength = currentMapNameBufferBytes_85B420 - 1
	}
	storedMapName := currentMapNamePtr_409B40()
	copyPaddedSettingsCString_406780(storedMapName, basename, nameLength)
	*(*byte)(unsafe.Add(storedMapName, nameLength)) = 0
	setServerSettingsDirty_5D5360(1)
	runtime.KeepAlive(filename)
	return storedMapName
}

func serverRuleFlags_409E60() int32 {
	return int32(ServerRuleFlagsInWorld_409E60(activeGameSettingsWorld()))
}

func serverPlayerLimitWordInWorld_5D531C(world *server.Server) *int32 {
	if world != nil {
		if limit := world.ServerPlayerLimitWord_5D531C(); limit != nil {
			return limit
		}
	}
	return memmap.PtrInt32(0x5D4594, serverPlayerLimitOffset_5D531C)
}

func setServerPlayerLimit_409F80(limit int32) int32 {
	return setServerPlayerLimitInWorld_409F80(activeGameSettingsWorld(), limit)
}
func setServerPlayerLimitInWorld_409F80(world *server.Server, limit int32) int32 {
	storedLimit := serverPlayerLimitWordInWorld_5D531C(world)
	if *storedLimit != limit {
		*storedLimit = limit
		setServerSettingsDirtyInWorld_5D5360(world, 1)
	}
	return limit
}
func serverPlayerLimit_409FA0() int32 {
	return *serverPlayerLimitWordInWorld_5D531C(activeGameSettingsWorld())
}
func GameModeScoreLimit_40A020(mode uint16) int {
	return int(gameModeScoreLimit_40A020(int16(mode)))
}

// GameModeScoreLimitInWorld_40A020 reads the selected mode's signed score-limit WORD.
func GameModeScoreLimitInWorld_40A020(world *server.Server, mode uint16) int {
	return int(gameModeScoreLimitInWorld_40A020(world, int16(mode)))
}

func gameModeScoreLimit_40A020(mode int16) int16 {
	return gameModeScoreLimitInWorld_40A020(activeGameSettingsWorld(), mode)
}

func gameModeScoreLimitInWorld_40A020(world *server.Server, mode int16) int16 {
	return int16(*gameModeScoreLimitSlotInWorld_5D5334(world, gameModeRuleIndex_409A70(mode)))
}

func gameModeScoreLimitSlotInWorld_5D5334(world *server.Server, index int32) *uint16 {
	if rules := world.ServerRuleWords(); rules != nil {
		return &rules.ScoreLimit_5D5334[index]
	}
	return memmap.PtrUint16(0x5D4594, uintptr(gameModeScoreLimitTableOffset_5D5334+2*index))
}
func activeGameSettingsWorld() *server.Server {
	if o := gameSettingsCurrent4161E0(); o != nil && o.World != nil {
		return o.World
	}
	if GetServer != nil {
		if host := GetServer(); host != nil {
			return host.S()
		}
	}
	return nil
}

func gameSettingsFrameWord_5D534C(world *server.Server) *uint32 {
	if world != nil {
		return &world.LastGameSettingsFrame_5D534C
	}
	return memmap.PtrUint32(0x5D4594, lastGameSettingsFrameOffset_5D534C)
}

func setLastGameSettingsFrame_40A340(frame int32) {
	*gameSettingsFrameWord_5D534C(activeGameSettingsWorld()) = uint32(frame)
}
func lastGameSettingsFrame_40A350() int32 {
	return int32(*gameSettingsFrameWord_5D534C(activeGameSettingsWorld()))
}

func setServerName_40A440(name unsafe.Pointer) unsafe.Pointer {
	return setServerNameInWorld_40A440(activeGameSettingsWorld(), name)
}

func setServerNameInWorld_40A440(world *server.Server, name unsafe.Pointer) unsafe.Pointer {
	storedName := unsafe.Pointer(serverNameBufferInWorld_5D4AC0(world))
	if name == nil {
		*(*byte)(storedName) = 0
		setServerSettingsDirtyInWorld_5D5360(world, 1)
		return nil
	}
	var boundedName [serverNameBufferBytes_40A487]byte
	copyPaddedSettingsCString_406780(unsafe.Pointer(&boundedName[0]), name, serverNameBufferBytes_40A487-1)
	if compareSettingsCStringsIgnoreCase_407B00(storedName, unsafe.Pointer(&boundedName[0])) == 0 {
		runtime.KeepAlive(name)
		return nil
	}
	copyPaddedSettingsCString_406780(storedName, unsafe.Pointer(&boundedName[0]), serverNameBufferBytes_40A487-1)
	*(*byte)(unsafe.Add(storedName, serverNameBufferBytes_40A487-1)) = 0
	setServerSettingsDirtyInWorld_5D5360(world, 1)
	runtime.KeepAlive(name)
	return storedName
}
func autoRespawnRuleWordInWorld_5D5394(world *server.Server) *int32 {
	if rules := world.ServerRuleWords(); rules != nil {
		return &rules.AutoRespawn_5D5394
	}
	return memmap.PtrInt32(0x5D4594, serverAutoRespawnOffset_5D5394)
}

func setAutoRespawnRule_40A5E0(value int32) int32 {
	return SetAutoRespawnRuleInWorld_40A5E0(activeGameSettingsWorld(), value)
}

// SetAutoRespawnRuleInWorld_40A5E0 stores and returns the entire DWORD.
func SetAutoRespawnRuleInWorld_40A5E0(world *server.Server, value int32) int32 {
	*autoRespawnRuleWordInWorld_5D5394(world) = value
	return value
}

func autoRespawnRule_40A5F0() int32 {
	return AutoRespawnRuleInWorld_40A5F0(activeGameSettingsWorld())
}

// AutoRespawnRuleInWorld_40A5F0 returns zero during Quest.
func AutoRespawnRuleInWorld_40A5F0(world *server.Server) int32 {
	quest := hasServerSettingsGameFlagsInWorld_40A5C0(world, uint32(noxflags.GameModeQuest))
	value := *autoRespawnRuleWordInWorld_5D5394(world)
	if quest {
		return 0
	}
	return value
}
func setSysopPassword_40A610(src unsafe.Pointer) unsafe.Pointer {
	dst := sysopPasswordPtr_40A630()
	// Public nox_wcscpy ABI has no capacity. Preserve its caller-capacity
	// contract and forward copy order; do not infer a new struct or widen it.
	for off := uintptr(0); ; off += 2 {
		v := *(*uint16)(unsafe.Add(src, off))
		*(*uint16)(unsafe.Add(dst, off)) = v
		if v == 0 {
			break
		}
	}
	runtime.KeepAlive(src)
	return dst
}

const initialServerUpdateRate_588278 = server.DefaultServerUpdateRate_588278

var serverUpdateRate_588278 uint32 = initialServerUpdateRate_588278

// ServerUpdateRate_40A6C0 reads the configured outgoing frame interval.
// GAME.EXE 0040A6C0 reads this DWORD and 0040A6FD stores it after notification.
func ServerUpdateRate_40A6C0() uint32 {
	return serverUpdateRate_588278
}

func serverUpdateRateWordInWorld_588278(world *server.Server) *uint32 {
	if usesSharedMapState(world) {
		return &serverUpdateRate_588278
	}
	return &world.ServerUpdateRate_588278
}

// ServerUpdateRateInWorld_40A6C0 reads the outgoing frame interval for world.
func ServerUpdateRateInWorld_40A6C0(world *server.Server) uint32 {
	return *serverUpdateRateWordInWorld_588278(world)
}

func setServerUpdateRate_40A6D0(rate int32) int32 {
	return setServerUpdateRateInWorld_40A6D0(nil, rate)
}

func setServerUpdateRateInWorld_40A6D0(world *server.Server, rate int32) int32 {
	interval := serverUpdateRateWordInWorld_588278(world)
	result := int32(*interval)
	if rate != result {
		result = 0
		if hasServerSettingsGameFlagsInWorld_40A5C0(world, uint32(noxflags.GameInitialMapLoaded)) {
			result = sendServerUpdateRatePacketInWorld_4D7F10(world, 159)
		}
	}
	// The original notification sees the previous interval. Store the
	// requested value after it returns, even if the callback changed it.
	*interval = uint32(rate)
	return result
}
