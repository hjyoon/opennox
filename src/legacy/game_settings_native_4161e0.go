package legacy

import (
	"runtime"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	activeGameSettingsServerNameOffset_62F051 = 371389 // GAME.EXE 0x416330 addresses the active record's server name.
	activeGameSettingsSpellMaskOffset_62F060  = 371404 // GAME.EXE 0x416438 compares the five spell allowance words.
	activeGameSettingsWeaponMaskOffset_62F074 = 371424 // GAME.EXE 0x4164A4 reads the copied weapon allowance bytes.
	activeGameSettingsArmorMaskOffset_62F078  = 371428 // GAME.EXE 0x416480 compares the armor allowance word.
	activeGameSettingsModeFlagsOffset_62F07C  = 371432 // GAME.EXE 0x41628E reads the enabled game modes.
	activeGameSettingsScoreLimitOffset_62F07E = 371434 // GAME.EXE 0x4162C1 reads the configured score limit.
	activeGameSettingsTimeLimitOffset_62F080  = 371436 // GAME.EXE 0x4162FB reads the configured time limit.
	publishedServerSettingsOffset_62F0D0      = 371516 // GAME.EXE 0x416640 returns the server settings record.
	publishedServerAccessFlagsOffset_62F134   = 371616 // GAME.EXE 0x416630 returns the access settings bytes.
	publishedServerResolutionOffset_62F136    = 371618 // GAME.EXE 0x41625C reads the advertised resolution and limit bit.
	publishedServerPlayerCountOffset_62F137   = 371619 // GAME.EXE 0x416230 stores the advertised player count.
	publishedServerPlayerLimitOffset_62F138   = 371620 // GAME.EXE 0x41624C stores the advertised player limit.
)

const GameSettingsRecordTableOffset_62F048 = uintptr(0x62F048 - 0x5D4594)
const GameSettingsRecordSizePE32 = uintptr(server.SettingsRecordSizePE32)

var activeGameSettingsIndex_62F17C int32

// GAME.EXE 00416262 (PE32 file offset 0x16262) masks bit 4 for the publication change check.
const publishedResolutionCompareMask_416262 = 0xEF

const (
	gameSettingsPlayerCount4161E0 = 1 + iota
	gameSettingsPlayerLimit4161E0
	gameSettingsHeadless4161E0
	gameSettingsVideo4161E0
	gameSettingsFlags4161E0
	gameSettingsGameData4161E0
	gameSettingsModeByte4161E0
	gameSettingsCheckFlag4161E0
	gameSettingsArmorMask4161E0
	gameSettingsSpellMask4161E0
	gameSettingsWeaponMask4161E0
	gameSettingsServerName4161E0
	gameSettingsMapName4161E0
	gameSettingsHostSlotActive4161E0
)

// Region addresses the settings table at 0062F048. Dirty can override the
// world's change flag. Overrides contain real allocated native storage.
type gameSettingsNativeObserver4161E0 struct {
	World         *server.Server
	Region, Dirty unsafe.Pointer
	Word          func(service int, argument int32) (uint32, bool)
	Fill          func(service int, output []byte) bool
	String        func(service int) (unsafe.Pointer, bool)
}
type gameSettingsObserverFrame4161E0 struct {
	value *gameSettingsNativeObserver4161E0
	prior *gameSettingsObserverFrame4161E0
}

var gameSettingsObserver4161E0 *gameSettingsObserverFrame4161E0

func pushGameSettingsNativeObserver4161E0(value *gameSettingsNativeObserver4161E0) func() {
	frame := &gameSettingsObserverFrame4161E0{value: value, prior: gameSettingsObserver4161E0}
	gameSettingsObserver4161E0 = frame
	return func() {
		if gameSettingsObserver4161E0 != frame {
			panic("game settings observer LIFO")
		}
		gameSettingsObserver4161E0 = frame.prior
	}
}
func gameSettingsCurrent4161E0() *gameSettingsNativeObserver4161E0 {
	if f := gameSettingsObserver4161E0; f != nil {
		return f.value
	}
	return nil
}
func gameSettingsAddress4161E0(off uintptr) unsafe.Pointer {
	return gameSettingsSpan4161E0(off, 1)
}

func gameSettingsSpan4161E0(off, size uintptr) unsafe.Pointer {
	if address := observedGameSettingsAddress4161E0(off); address != nil {
		return address
	}
	return gameSettingsAddressInWorld_62F048(activeGameSettingsWorld(), off, size)
}

func observedGameSettingsAddress4161E0(off uintptr) unsafe.Pointer {
	if o := gameSettingsCurrent4161E0(); o != nil && o.Region != nil {
		return unsafe.Add(o.Region, int64(off)-int64(GameSettingsRecordTableOffset_62F048))
	}
	return nil
}

func gameSettingsAddressInWorld_62F048(world *server.Server, off, size uintptr) unsafe.Pointer {
	if world != nil && off >= GameSettingsRecordTableOffset_62F048 {
		settings := world.PackedGameSettings_62F048()
		start := off - GameSettingsRecordTableOffset_62F048
		if end := uintptr(len(settings)); start < end && size <= end-start {
			return unsafe.Pointer(&settings[start])
		}
	}
	return memmap.PtrOff(0x5D4594, off)
}

func gameSettingsSpanInWorld4161E0(world *server.Server, off, size uintptr) unsafe.Pointer {
	if address := observedGameSettingsAddress4161E0(off); address != nil {
		return address
	}
	return gameSettingsAddressInWorld_62F048(world, off, size)
}
func gameSettingsDirtyCell4161E0() unsafe.Pointer {
	if o := gameSettingsCurrent4161E0(); o != nil && o.Dirty != nil {
		return o.Dirty
	}
	return gameSettingsActualDirtyCell4161E0()
}
func gameSettingsDirty4161E0() int32                  { return int32(*(*uint32)(gameSettingsDirtyCell4161E0())) }
func gameSettingsMark4161E0()                         { *(*uint32)(gameSettingsDirtyCell4161E0()) = 1 }
func gameSettingsByte4161E0(off uintptr) byte         { return *(*byte)(gameSettingsAddress4161E0(off)) }
func gameSettingsWord4161E0(off uintptr) uint16       { return *(*uint16)(gameSettingsAddress4161E0(off)) }
func gameSettingsDWORD4161E0(off uintptr) uint32      { return *(*uint32)(gameSettingsAddress4161E0(off)) }
func gameSettingsPutByte4161E0(off uintptr, v byte)   { *(*byte)(gameSettingsAddress4161E0(off)) = v }
func gameSettingsPutWord4161E0(off uintptr, v uint16) { *(*uint16)(gameSettingsAddress4161E0(off)) = v }
func gameSettingsPutDWORD4161E0(off uintptr, v uint32) {
	*(*uint32)(gameSettingsAddress4161E0(off)) = v
}
func gameSettingsServiceWord4161E0(service int, arg int32) uint32 {
	if o := gameSettingsCurrent4161E0(); o != nil && o.Word != nil {
		if v, ok := o.Word(service, arg); ok {
			return v
		}
	}
	return gameSettingsDefaultWord4161E0(service, arg)
}
func gameSettingsServiceFill4161E0(service int, out []byte) {
	if o := gameSettingsCurrent4161E0(); o != nil && o.Fill != nil && o.Fill(service, out) {
		return
	}
	gameSettingsDefaultFill4161E0(service, out)
	runtime.KeepAlive(out)
}
func gameSettingsServiceString4161E0(service int) unsafe.Pointer {
	if o := gameSettingsCurrent4161E0(); o != nil && o.String != nil {
		if v, ok := o.String(service); ok {
			return v
		}
	}
	return gameSettingsDefaultString4161E0(service)
}
func gameSettingsChar4161E0(v byte) int32 {
	if gameSettingsPlainCharSigned4161E0 {
		return int32(int8(v))
	}
	return int32(v)
}
func gameSettingsStrncpy4161E0(dst, src unsafe.Pointer, n int) {
	ended := false
	for i := 0; i < n; i++ {
		v := byte(0)
		if !ended {
			v = *(*byte)(unsafe.Add(src, i))
			ended = v == 0
		}
		*(*byte)(unsafe.Add(dst, i)) = v
	}
	runtime.KeepAlive(src)
	runtime.KeepAlive(dst)
}
func gameSettingsStrncmp4161E0(a, b unsafe.Pointer, n int) bool {
	for i := 0; i < n; i++ {
		x, y := *(*byte)(unsafe.Add(a, i)), *(*byte)(unsafe.Add(b, i))
		if x != y {
			return false
		}
		if x == 0 {
			return true
		}
	}
	runtime.KeepAlive(a)
	runtime.KeepAlive(b)
	return true
}

func refreshGameSettings_4161E0() int32 {
	var spell [5]uint32
	var weapons server.WeaponAllowanceMask
	gameSettingsServiceFill4161E0(gameSettingsSpellMask4161E0, unsafe.Slice((*byte)(unsafe.Pointer(&spell[0])), 20))
	gameSettingsServiceFill4161E0(gameSettingsWeaponMask4161E0, weapons[:])
	armor := gameSettingsServiceWord4161E0(gameSettingsArmorMask4161E0, 0)
	count := int32(gameSettingsServiceWord4161E0(gameSettingsPlayerCount4161E0, 0))
	limit := int32(gameSettingsServiceWord4161E0(gameSettingsPlayerLimit4161E0, 0))
	if gameSettingsServiceWord4161E0(gameSettingsHeadless4161E0, 1<<18) != 0 {
		hostActive := gameSettingsServiceWord4161E0(gameSettingsHostSlotActive4161E0, 0) != 0
		advertised, capacity := server.AdvertisedPlayerCounts(int(count), int(limit), true, hostActive)
		count, limit = int32(advertised), int32(capacity)
	}
	if int32(gameSettingsByte4161E0(publishedServerPlayerCountOffset_62F137)) != count {
		gameSettingsPutByte4161E0(publishedServerPlayerCountOffset_62F137, byte(count))
		gameSettingsMark4161E0()
	}
	if int32(gameSettingsByte4161E0(publishedServerPlayerLimitOffset_62F138)) != limit {
		gameSettingsPutByte4161E0(publishedServerPlayerLimitOffset_62F138, byte(limit))
		gameSettingsMark4161E0()
	}
	if int32(gameSettingsByte4161E0(publishedServerResolutionOffset_62F136)&publishedResolutionCompareMask_416262) != int32(gameSettingsServiceWord4161E0(gameSettingsVideo4161E0, 0)) {
		displayMode := byte(gameSettingsServiceWord4161E0(gameSettingsVideo4161E0, 0))
		gameSettingsMark4161E0()
		limitFlag := gameSettingsByte4161E0(publishedServerResolutionOffset_62F136) & byte(server.ServerLimitMaxRes)
		gameSettingsPutByte4161E0(publishedServerResolutionOffset_62F136, limitFlag|displayMode)
	}
	flags := uint16(gameSettingsServiceWord4161E0(gameSettingsFlags4161E0, 0))
	cached := gameSettingsWord4161E0(activeGameSettingsModeFlagsOffset_62F07C)
	if (cached^flags)&0xFFF0 != 0 {
		gameSettingsPutWord4161E0(activeGameSettingsModeFlagsOffset_62F07C, uint16(gameSettingsServiceWord4161E0(gameSettingsFlags4161E0, 0)))
		cached = gameSettingsWord4161E0(activeGameSettingsModeFlagsOffset_62F07C)
		gameSettingsMark4161E0()
	}
	// GAME.EXE 004162C1 compares just the low word after reading the configured score.
	score := uint16(gameSettingsServiceWord4161E0(gameSettingsGameData4161E0, int32(cached)))
	if gameSettingsWord4161E0(activeGameSettingsScoreLimitOffset_62F07E) != score {
		cached = gameSettingsWord4161E0(activeGameSettingsModeFlagsOffset_62F07C)
		gameSettingsPutWord4161E0(activeGameSettingsScoreLimitOffset_62F07E, uint16(gameSettingsServiceWord4161E0(gameSettingsGameData4161E0, int32(cached))))
		gameSettingsMark4161E0()
	}
	cached = gameSettingsWord4161E0(activeGameSettingsModeFlagsOffset_62F07C)
	minutes := byte(gameSettingsServiceWord4161E0(gameSettingsModeByte4161E0, int32(cached)))
	if gameSettingsByte4161E0(activeGameSettingsTimeLimitOffset_62F080) != minutes {
		cached = gameSettingsWord4161E0(activeGameSettingsModeFlagsOffset_62F07C)
		gameSettingsPutByte4161E0(activeGameSettingsTimeLimitOffset_62F080, byte(gameSettingsServiceWord4161E0(gameSettingsModeByte4161E0, int32(cached))))
		gameSettingsMark4161E0()
	}
	var serverName [16]byte
	gameSettingsStrncpy4161E0(unsafe.Pointer(&serverName[0]), gameSettingsAddress4161E0(activeGameSettingsServerNameOffset_62F051), 15)
	serverName[15] = 0
	if !gameSettingsStrncmp4161E0(unsafe.Pointer(&serverName[0]), gameSettingsServiceString4161E0(gameSettingsServerName4161E0), 15) {
		p := gameSettingsServiceString4161E0(gameSettingsServerName4161E0)
		gameSettingsStrncpy4161E0(gameSettingsAddress4161E0(activeGameSettingsServerNameOffset_62F051), p, 15)
		gameSettingsMark4161E0()
	}
	var mapname [server.SettingsMapNameSize]byte
	mapField := (*[server.SettingsMapNameSize]byte)(gameSettingsAddress4161E0(GameSettingsRecordTableOffset_62F048))
	gameSettingsStrncpy4161E0(unsafe.Pointer(&mapname[0]), unsafe.Pointer(mapField), len(mapname))
	if !gameSettingsStrncmp4161E0(unsafe.Pointer(&mapname[0]), gameSettingsServiceString4161E0(gameSettingsMapName4161E0), len(mapname)) {
		p := (*byte)(gameSettingsServiceString4161E0(gameSettingsMapName4161E0))
		// OpenNox map names can fill all nine bytes before the server name.
		alloc.StrCopyP(mapField[:], p)
		gameSettingsMark4161E0()
	}
	same := true
	for i := 0; i < 5; i++ {
		if gameSettingsDWORD4161E0(activeGameSettingsSpellMaskOffset_62F060+4*uintptr(i)) != spell[i] {
			same = false
			break
		}
	}
	if !same {
		gameSettingsMark4161E0()
		gameSettingsCopy4161E0(gameSettingsAddress4161E0(activeGameSettingsSpellMaskOffset_62F060), unsafe.Pointer(&spell[0]), 20)
	}
	if gameSettingsServiceWord4161E0(gameSettingsCheckFlag4161E0, 1) == 0 {
		return gameSettingsDirty4161E0()
	}
	if gameSettingsDWORD4161E0(activeGameSettingsArmorMaskOffset_62F078) != armor {
		gameSettingsPutDWORD4161E0(activeGameSettingsArmorMaskOffset_62F078, armor)
		gameSettingsMark4161E0()
	}
	publishedWeapons := (*server.WeaponAllowanceMask)(gameSettingsAddress4161E0(activeGameSettingsWeaponMaskOffset_62F074))
	if *publishedWeapons == weapons {
		return gameSettingsDirty4161E0()
	}
	*publishedWeapons = weapons
	gameSettingsMark4161E0()
	return 1
}
func clearGameSettingsDirty_4164F0() { *(*uint32)(gameSettingsDirtyCell4161E0()) = 0 }

func gameSettingsIndexWord_62F17C(world *server.Server) *int32 {
	if world != nil {
		if word := world.GameSettingsIndexWord_62F17C(); word != nil {
			return word
		}
	}
	return &activeGameSettingsIndex_62F17C
}

func ActiveGameSettingsIndex_416580() int32 {
	return *gameSettingsIndexWord_62F17C(activeGameSettingsWorld())
}

func SetActiveGameSettingsIndex_62F17C(index int32) {
	*gameSettingsIndexWord_62F17C(activeGameSettingsWorld()) = index
}

// GAME.EXE 00416590 multiplies the index by the 58-byte stride in 32 bits.
func gameSettingsRecordOffset_416590(index int32) uintptr {
	offset := uint32(GameSettingsRecordTableOffset_62F048) + server.SettingsRecordSizePE32*uint32(index)
	return uintptr(int64(int32(offset)))
}

func gameSettingsRecordPointer_416590(index int32) unsafe.Pointer {
	return gameSettingsRecordInWorld_416590(activeGameSettingsWorld(), index)
}

func gameSettingsRecordInWorld_416590(world *server.Server, index int32) unsafe.Pointer {
	return gameSettingsAddressInWorld_62F048(world, gameSettingsRecordOffset_416590(index), GameSettingsRecordSizePE32)
}

// GameSettingsRecord_416590 resolves a PE32 table index with native pointer width.
func GameSettingsRecord_416590(index int32) *server.GameSettingsRecord {
	return (*server.GameSettingsRecord)(gameSettingsRecordPointer_416590(index))
}

// GameSettingsRecordInWorld_416590 reads the packed record for an explicit world.
func GameSettingsRecordInWorld_416590(world *server.Server, index int32) *server.GameSettingsRecord {
	return (*server.GameSettingsRecord)(gameSettingsRecordInWorld_416590(world, index))
}

func activeGameSettingsRecord_4165B0() unsafe.Pointer {
	return unsafe.Pointer(ActiveGameSettingsRecordInWorld_4165B0(activeGameSettingsWorld()))
}

// ActiveGameSettingsRecordInWorld_4165B0 uses the world's selected 58-byte record index.
func ActiveGameSettingsRecordInWorld_4165B0(world *server.Server) *server.GameSettingsRecord {
	return (*server.GameSettingsRecord)(indexedGameSettingsRecordInWorld_416590(world, *gameSettingsIndexWord_62F17C(world)))
}
func indexedGameSettingsRecord_416590(index int32) unsafe.Pointer {
	return gameSettingsSpan4161E0(gameSettingsRecordOffset_416590(index), GameSettingsRecordSizePE32)
}
func indexedGameSettingsRecordInWorld_416590(world *server.Server, index int32) unsafe.Pointer {
	return gameSettingsSpanInWorld4161E0(world, gameSettingsRecordOffset_416590(index), GameSettingsRecordSizePE32)
}
func selectGameSettingsRecord_4165D0(index int32) unsafe.Pointer {
	world := activeGameSettingsWorld()
	*gameSettingsIndexWord_62F17C(world) = index
	return indexedGameSettingsRecordInWorld_416590(world, index)
}
func copyGameSettingsRecord_4165F0(sourceIndex, destinationIndex int32) int32 {
	return copyGameSettingsRecordInWorld_4165F0(activeGameSettingsWorld(), sourceIndex, destinationIndex)
}
func copyGameSettingsRecordInWorld_4165F0(world *server.Server, sourceIndex, destinationIndex int32) int32 {
	dst := indexedGameSettingsRecordInWorld_416590(world, destinationIndex)
	src := indexedGameSettingsRecordInWorld_416590(world, sourceIndex)
	gameSettingsCopy4161E0(dst, src, GameSettingsRecordSizePE32)
	return destinationIndex
}
func serverAccessFlagsAddress_416630() unsafe.Pointer {
	return gameSettingsAddress4161E0(publishedServerAccessFlagsOffset_62F134)
}

// PublishedServerSettings_416640 is the server record at PE32 address 0x62F0D0.
func PublishedServerSettings_416640() *server.Settings {
	return (*server.Settings)(gameSettingsAddress4161E0(publishedServerSettingsOffset_62F0D0))
}

func serverSettingsAddress_416640() unsafe.Pointer {
	return unsafe.Pointer(PublishedServerSettings_416640())
}
func clearServerClosed_4169F0() unsafe.Pointer {
	settings := PublishedServerSettings_416640()
	settings.AccessFlags &^= server.ServerClosed
	return unsafe.Pointer(settings)
}
